package analytics

import (
	"context"
	"database/sql"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/pocketpress/pocketpress/internal/http/middleware"
)

type metrics struct {
	Views    int `json:"views"`
	Visitors int `json:"visitors"`
	Sessions int `json:"sessions"`
	Bounces  int `json:"bounces"`
	last     string
}
type bucket struct {
	At int64 `json:"at"`
	metrics
}
type item struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Kind     string `json:"kind,omitempty"`
	Views    int    `json:"views"`
	Visitors int    `json:"visitors"`
	last     string
}
type report struct {
	Current  metrics            `json:"current"`
	Previous metrics            `json:"previous"`
	Online   int                `json:"online"`
	Points   []bucket           `json:"points"`
	Panels   map[string][]*item `json:"panels"`
}

var dimensions = []string{"path", "referrer", "country", "device", "browser", "os", "content", "kind", "language"}

type view struct {
	visitor string
	at      int64
	title   string
	values  [9]string
}

func (m *metrics) count(v view) {
	m.Views++
	if v.visitor != m.last {
		m.Visitors++
		m.last = v.visitor
	}
}
func (m *metrics) session(single bool) {
	m.Sessions++
	if single {
		m.Bounces++
	}
}
func (v view) matches(filters map[int]string) bool {
	for i, value := range filters {
		if v.values[i] != value {
			return false
		}
	}
	return true
}
func parseFilters(r *http.Request) map[int]string {
	filters := map[int]string{}
	q := r.URL.Query()
	for i, name := range dimensions {
		if value := q.Get(name); value != "" {
			filters[i] = value
		}
	}
	return filters
}
func (s *service) rows(ctx context.Context, origin string, start, end int64) (*sql.Rows, error) {
	return s.db.QueryContext(ctx, `SELECT v.visitor,v.viewed_at,v.page_path,v.referrer,v.country,v.device,v.browser,v.platform,
 COALESCE(p.id,''),COALESCE(p.kind,''),COALESCE(p.locale,''),COALESCE(p.title,'')
 FROM analytics_views v LEFT JOIN posts p ON p.id=v.content_id AND p.status='published'
 WHERE v.origin=? AND v.viewed_at>=? AND v.viewed_at<=? ORDER BY v.visitor,v.viewed_at,v.event_key`, origin, start, end)
}
func scan(rows *sql.Rows) (view, error) {
	var v view
	a := &v.values
	err := rows.Scan(&v.visitor, &v.at, &a[0], &a[1], &a[2], &a[3], &a[4], &a[5], &a[6], &a[7], &a[8], &v.title)
	if a[1] == "" {
		a[1] = "Direct"
	}
	if a[2] == "" {
		a[2] = "Unknown"
	}
	return v, err
}

func (s *service) overview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var step time.Duration
	var n int
	switch r.URL.Query().Get("range") {
	case "24h":
		step, n = time.Hour, 24
	case "", "7d":
		step, n = 24*time.Hour, 7
	case "30d":
		step, n = 24*time.Hour, 30
	default:
		middleware.WriteError(w, 400, "invalid_range", "Choose 24h, 7d or 30d.")
		return
	}
	c, err := s.config(r.Context())
	if err != nil {
		fail(w)
		return
	}
	now := s.now().UTC()
	start := now.Truncate(step).Add(-time.Duration(n-1) * step)
	duration := time.Duration(n) * step
	startMS := start.UnixMilli()
	previousEnd := now.Add(-duration).UnixMilli()
	onlineFrom := now.Add(-5 * time.Minute).UnixMilli()
	filters := parseFilters(r)
	out := report{Points: make([]bucket, n), Panels: make(map[string][]*item)}
	for i := range out.Points {
		out.Points[i].At = start.Add(time.Duration(i) * step).UnixMilli()
	}
	groups := make([]map[string]*item, len(dimensions))
	for i := range dimensions {
		groups[i] = make(map[string]*item)
	}
	// Read chronologically per daily visitor. Keep only the current session and
	// counters, and calculate bounce before filtering out other pages in it.
	rows, err := s.rows(r.Context(), c.Origin, start.Add(-duration).UnixMilli(), now.UnixMilli())
	if err != nil {
		fail(w)
		return
	}
	defer rows.Close()
	var prev view
	var sessionSize int
	var matched *metrics
	var firstPoint *bucket
	var onlineVisitor string
	finish := func() {
		if matched != nil {
			matched.session(sessionSize == 1)
		}
		if firstPoint != nil {
			firstPoint.session(sessionSize == 1)
		}
		sessionSize = 0
		matched = nil
		firstPoint = nil
	}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			fail(w)
			return
		}
		if prev.visitor != v.visitor || v.at-prev.at >= 1800000 || (v.at >= startMS && prev.at < startMS) {
			finish()
		}
		prev = v
		if v.at < startMS && v.at > previousEnd {
			continue
		}
		sessionSize++
		if !v.matches(filters) {
			continue
		}
		if v.at < startMS {
			out.Previous.count(v)
			matched = &out.Previous
			continue
		}
		out.Current.count(v)
		matched = &out.Current
		point := &out.Points[(v.at-startMS)/step.Milliseconds()]
		point.count(v)
		if firstPoint == nil {
			firstPoint = point
		}
		if v.at >= onlineFrom && v.visitor != onlineVisitor {
			out.Online++
			onlineVisitor = v.visitor
		}
		for i, key := range v.values {
			if key == "" {
				continue
			}
			group := groups[i]
			entry := group[key]
			if entry == nil {
				entry = &item{Key: key, Label: key}
				if dimensions[i] == "content" {
					entry.Label = v.title
					entry.Kind = v.values[7]
				}
				group[key] = entry
			}
			entry.Views++
			if entry.last != v.visitor {
				entry.Visitors++
				entry.last = v.visitor
			}
		}
	}
	if rows.Err() != nil {
		fail(w)
		return
	}
	finish()
	for i, group := range groups {
		list := make([]*item, 0, len(group))
		for _, row := range group {
			list = append(list, row)
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].Views != list[j].Views {
				return list[i].Views > list[j].Views
			}
			return strings.Compare(list[i].Key, list[j].Key) < 0
		})
		out.Panels[dimensions[i]] = list[:min(100, len(list))]
	}
	middleware.WriteJSON(w, 200, out)
}
func (s *service) realtime(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	c, err := s.config(r.Context())
	if err != nil {
		fail(w)
		return
	}
	now := s.now()
	rows, err := s.rows(r.Context(), c.Origin, now.Add(-5*time.Minute).UnixMilli(), now.UnixMilli())
	if err != nil {
		fail(w)
		return
	}
	defer rows.Close()
	filters := parseFilters(r)
	var m metrics
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			fail(w)
			return
		}
		if v.matches(filters) {
			m.count(v)
		}
	}
	if rows.Err() != nil {
		fail(w)
		return
	}
	middleware.WriteJSON(w, 200, map[string]int{"online": m.Visitors})
}
