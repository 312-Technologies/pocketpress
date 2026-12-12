// Package analytics collects page views independently of Content API requests.
package analytics

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/pocketpress/pocketpress/internal/http/middleware"
	"github.com/pocketpress/pocketpress/internal/store"
)

//go:embed analytics.js
var script []byte

type service struct {
	db      *sql.DB
	secret  []byte
	proxies []*net.IPNet
	limiter *middleware.RateLimiter
	now     func() time.Time
}
type settings struct {
	Enabled       bool   `json:"enabled"`
	Origin        string `json:"origin"`
	CountryHeader bool   `json:"country_header"`
}

func Register(mux middleware.RouteRegistrar, db *sql.DB, secret []byte, proxies []*net.IPNet, user func(http.Handler) http.Handler) {
	if len(secret) == 0 {
		secret = make([]byte, 32)
		rand.Read(secret)
	}
	s := &service{db, secret, proxies, middleware.NewRateLimiter(120, time.Minute), time.Now}
	mux.HandleFunc("GET /analytics.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Write(script)
	})
	mux.HandleFunc("POST /api/v1/analytics/collect", s.collect)
	mux.HandleFunc("OPTIONS /api/v1/analytics/collect", s.collect)
	mux.Handle("GET /api/admin/v1/analytics/settings", user(http.HandlerFunc(s.getSettings)))
	mux.Handle("PUT /api/admin/v1/analytics/settings", user(middleware.RequireOwner()(http.HandlerFunc(s.saveSettings))))
	mux.Handle("GET /api/admin/v1/analytics/overview", user(http.HandlerFunc(s.overview)))
	mux.Handle("GET /api/admin/v1/analytics/realtime", user(http.HandlerFunc(s.realtime)))
}

func (s *service) config(ctx context.Context) (settings, error) {
	var c settings
	err := s.db.QueryRowContext(ctx, "SELECT enabled,origin,country_header FROM analytics_settings WHERE id=1").Scan(&c.Enabled, &c.Origin, &c.CountryHeader)
	return c, err
}
func fail(w http.ResponseWriter) {
	middleware.WriteError(w, 500, "analytics_error", "Unable to process analytics right now.")
}
func (s *service) getSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	c, err := s.config(r.Context())
	if err != nil {
		fail(w)
		return
	}
	var last sql.NullInt64
	if err = s.db.QueryRowContext(r.Context(), "SELECT MAX(viewed_at) FROM analytics_views WHERE origin=?", c.Origin).Scan(&last); err != nil {
		fail(w)
		return
	}
	middleware.WriteJSON(w, 200, map[string]any{"settings": c, "last_view": last.Int64, "proxy_configured": len(s.proxies) > 0})
}

func normalizeOrigin(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 512 || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") || strings.ContainsAny(u.Host, "*%") {
		return ""
	}
	host := strings.ToLower(u.Host)
	if (u.Scheme == "http" && u.Port() == "80") || (u.Scheme == "https" && u.Port() == "443") {
		host = strings.TrimSuffix(host, ":"+u.Port())
	}
	return u.Scheme + "://" + host
}

func (s *service) saveSettings(w http.ResponseWriter, r *http.Request) {
	var c settings
	if !middleware.ReadJSON(w, r, &c, 2048) {
		return
	}
	origin := normalizeOrigin(c.Origin)
	if origin == "" && (c.Enabled || c.Origin != "") {
		middleware.WriteError(w, 400, "invalid_origin", "Enter a frontend origin such as https://example.com without a path.")
		return
	}
	if c.CountryHeader && len(s.proxies) == 0 {
		middleware.WriteError(w, 400, "invalid_proxy", "Configure trusted proxies before enabling country headers.")
		return
	}
	flag := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	if _, err := s.db.ExecContext(r.Context(), "UPDATE analytics_settings SET enabled=?,origin=?,country_header=? WHERE id=1", flag(c.Enabled), origin, flag(c.CountryHeader)); err != nil {
		fail(w)
		return
	}
	s.getSettings(w, r)
}

var (
	eventID     = regexp.MustCompile("^[a-f0-9]{32}$")
	contentID   = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
	hostname    = regexp.MustCompile("^[a-z0-9][a-z0-9.-]{0,252}$")
	countryCode = regexp.MustCompile("^[A-Z]{2}$")
	bots        = regexp.MustCompile("(?i)bot|crawler|spider|headless|lighthouse|preview|monitoring|curl/|wget/|python-requests")
	excluded    = regexp.MustCompile("(?i)^/(admin|api|preview|setup|login|invite|reset-password)(/|$)")
)

type viewInput struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Referrer  string `json:"referrer"`
	ContentID string `json:"content_id"`
}

func cleanPath(input string) string {
	path, _, _ := strings.Cut(input, "?")
	path, _, _ = strings.Cut(path, "#")
	decoded, err := url.PathUnescape(path)
	if err != nil || len(path) > 512 || !strings.HasPrefix(path, "/") || strings.HasPrefix(decoded, "//") || strings.ContainsAny(decoded, "\\@?#\r\n\t\x00") || excluded.MatchString(decoded) {
		return ""
	}
	if path = strings.TrimRight(path, "/"); path == "" {
		return "/"
	}
	return path
}

// A daily, site-scoped pseudonym. The original IP and user agent are never persisted.
func (s *service) digest(fields ...string) string {
	m := hmac.New(sha256.New, s.secret)
	for _, f := range fields {
		m.Write([]byte{0})
		m.Write([]byte(f))
	}
	return hex.EncodeToString(m.Sum(nil)[:16])
}
func (s *service) country(r *http.Request, enabled bool) string {
	if !enabled {
		return ""
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	cc := r.Header.Get("CF-IPCountry")
	if !countryCode.MatchString(cc) || cc == "XX" {
		return ""
	}
	for _, p := range s.proxies {
		if p.Contains(net.ParseIP(host)) {
			return cc
		}
	}
	return ""
}
func classify(raw string) (string, string, string) {
	ua := strings.ToLower(raw)
	has := func(t string) bool { return strings.Contains(ua, t) }
	device, browser, platform := "Desktop", "Other", "Other"
	switch {
	case has("ipad") || has("tablet") || (has("android") && !has("mobile")):
		device = "Tablet"
	case has("mobile") || has("iphone") || has("android"):
		device = "Mobile"
	}
	switch {
	case has("edg/") || has("edgios") || has("edga/"):
		browser = "Edge"
	case has("opr/"):
		browser = "Opera"
	case has("firefox/") || has("fxios"):
		browser = "Firefox"
	case has("chrome/") || has("crios/"):
		browser = "Chrome"
	case has("safari/"):
		browser = "Safari"
	}
	switch {
	case has("iphone") || has("ipad"):
		platform = "iOS"
	case has("android"):
		platform = "Android"
	case has("windows"):
		platform = "Windows"
	case has("mac os"):
		platform = "macOS"
	case has("linux"):
		platform = "Linux"
	}
	return device, browser, platform
}

// Match published content only. Explicit IDs support custom frontend routing.
func (s *service) content(ctx context.Context, origin, path, id string) (string, error) {
	var match string
	if id != "" {
		err := s.db.QueryRowContext(ctx, "SELECT id FROM posts WHERE id=? AND status='published'", id).Scan(&match)
		if err == nil {
			return match, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
		return "", nil
	}
	if path == "/" {
		return "", nil
	}
	site, err := store.GetSettings(ctx, s.db)
	if err != nil {
		return "", err
	}
	for _, candidate := range []struct{ kind, pattern string }{{"post", site.PostURLTemplate}, {"page", site.PageURLTemplate}} {
		u, err := url.Parse(candidate.pattern)
		if err != nil || !strings.EqualFold(u.Scheme+"://"+u.Host, origin) {
			continue
		}
		prefix, suffix, ok := strings.Cut(strings.TrimRight(u.Path, "/"), "{slug}")
		if !ok {
			continue
		}
		decoded, _ := url.PathUnescape(path)
		slug, ok := strings.CutPrefix(decoded, prefix)
		if !ok {
			continue
		}
		slug, ok = strings.CutSuffix(slug, suffix)
		if !ok || slug == "" || strings.Contains(slug, "/") {
			continue
		}
		err = s.db.QueryRowContext(ctx, "SELECT id FROM posts WHERE slug=? AND kind=? AND status='published'", slug, candidate.kind).Scan(&match)
		if err == nil {
			return match, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
	}
	return "", nil
}

func (s *service) collect(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Add("Vary", "Origin")
	ip := middleware.ClientIP(r, s.proxies)
	if !s.limiter.AllowRequest(w, ip) {
		return
	}
	c, err := s.config(ctx)
	if err != nil {
		fail(w)
		return
	}
	if !c.Enabled || c.Origin == "" || r.Header.Get("Origin") != c.Origin {
		w.WriteHeader(403)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", c.Origin)
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	ua := r.UserAgent()
	if r.Method == "OPTIONS" || ua == "" || bots.MatchString(ua) || r.Header.Get("DNT") == "1" || r.Header.Get("Sec-GPC") == "1" || strings.Contains(r.Header.Get("Sec-Purpose"), "prefetch") {
		w.WriteHeader(204)
		return
	}
	var v viewInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	dec.DisallowUnknownFields()
	if dec.Decode(&v) != nil || dec.Decode(new(any)) != io.EOF || !eventID.MatchString(v.ID) || (v.ContentID != "" && !contentID.MatchString(v.ContentID)) {
		w.WriteHeader(400)
		return
	}
	path := cleanPath(v.Path)
	if path == "" {
		w.WriteHeader(400)
		return
	}
	ref := strings.ToLower(v.Referrer)
	u, _ := url.Parse(c.Origin)
	if !hostname.MatchString(ref) || ref == u.Hostname() {
		ref = ""
	}
	id, err := s.content(ctx, c.Origin, path, v.ContentID)
	if err != nil {
		fail(w)
		return
	}
	device, browser, platform := classify(ua)
	now := s.now().UTC()
	visitor := s.digest("analytics/visitor", c.Origin, now.Format(time.DateOnly), ip, ua)
	key := s.digest("analytics/event", c.Origin, v.ID)
	_, err = s.db.ExecContext(ctx, `INSERT INTO analytics_views(event_key,viewed_at,visitor,origin,page_path,content_id,referrer,country,device,browser,platform)
 VALUES(?,?,?,?,?,?,?,?,?,?,?)`, key, now.UnixMilli(), visitor, c.Origin, path, id, ref, s.country(r, c.CountryHeader), device, browser, platform)
	if err != nil {
		var exists int
		if s.db.QueryRowContext(ctx, "SELECT 1 FROM analytics_views WHERE event_key=?", key).Scan(&exists) != nil {
			fail(w)
			return
		}
	}
	w.WriteHeader(204)
}

// Prune even when tracking is disabled. Two 30-day windows support comparisons.
func Prune(ctx context.Context, db *sql.DB, logger *slog.Logger) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if _, err := db.ExecContext(ctx, "DELETE FROM analytics_views WHERE viewed_at < ?", time.Now().Add(-60*24*time.Hour).UnixMilli()); err != nil && ctx.Err() == nil {
			logger.Error("analytics cleanup failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
