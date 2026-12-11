package http

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestAnalyticsLifecycle(t *testing.T) {
	env := newTestEnv(t, false)
	env.setup(t)
	const base = "/api/admin/v1/analytics/"
	const origin = "https://example.com"
	const ua = "Mozilla/5.0 (Android) Chrome/131.0 Mobile"
	get := func(path string) map[string]any {
		t.Helper()
		return roadmapJSON(t, env.do(t, "GET", base+path, nil), 200)
	}
	if get("settings")["settings"].(map[string]any)["enabled"] != false {
		t.Fatal("enabled on new installation")
	}
	for _, path := range []string{"overview", "realtime", "settings"} {
		roadmapJSON(t, env.doWith(t, &http.Client{}, "GET", base+path, nil), 401)
	}
	cfg := map[string]any{"enabled": true, "origin": origin + "/"}
	editor := env.newEditorClient(t, "analytics-editor@example.com")
	roadmapJSON(t, env.doWith(t, editor, "PUT", base+"settings", cfg), 403)
	roadmapJSON(t, env.do(t, "PUT", base+"settings", map[string]any{"enabled": true, "origin": origin + "/anything"}), 400)
	send := func(site, agent, path, id string, n, want int) {
		t.Helper()
		body := fmt.Sprintf(`{"id":"%032x","path":%q,"referrer":"search.example","content_id":%q}`, n, path, id)
		req, err := http.NewRequest("POST", env.srv.URL+"/api/v1/analytics/collect", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", site)
		req.Header.Set("User-Agent", agent)
		req.Header.Set("CF-IPCountry", "DE")
		req.Header.Set("Content-Type", "text/plain;charset=UTF-8")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d want %d", site, path, res.StatusCode, want)
		}
		if got := res.Header.Get("Access-Control-Allow-Origin"); (want == 204 && got != origin) || (want == 403 && got != "") {
			t.Fatalf("CORS origin %q", got)
		}
	}
	send(origin, ua, "/", "", 1, 403)
	roadmapJSON(t, env.do(t, "PUT", base+"settings", cfg), 200)
	send("https://unrelated.example", ua, "/", "", 1, 403)
	send(origin, "Googlebot", "/", "", 2, 204)
	send(origin, ua, "/preview/test", "", 3, 400)
	if get("settings")["last_view"] != float64(0) {
		t.Fatal("recorded excluded views")
	}
	roadmapJSON(t, env.do(t, "PATCH", "/api/admin/v1/settings", map[string]any{
		"post_url_template": origin + "/blog/{slug}", "page_url_template": origin + "/{slug}",
	}), 200)
	post := env.createPost(t, map[string]any{"title": "Test", "content_html": "<p>Text</p>"})
	id := post["id"].(string)
	send(origin, ua, "/", id, 4, 204)
	env.publishPost(t, id, time.Now().Add(-time.Hour))
	send(origin, ua, "/blog/test/?key=unused", "", 5, 204)
	send(origin, ua, "/blog/test/?key=unused", "", 5, 204)
	send(origin, ua, "/custom", id, 6, 204)
	send(origin, "Mozilla/5.0 Firefox/116.0", "/", "", 7, 204)
	report := get("overview?range=7d")
	totals := report["current"].(map[string]any)
	if totals["views"] != float64(4) || totals["visitors"] != float64(2) || totals["bounces"] != float64(1) || len(report["points"].([]any)) != 7 {
		t.Fatalf("totals: %v", totals)
	}
	filtered := get("overview?range=24h&content=" + id + "&device=Mobile")
	current := filtered["current"].(map[string]any)
	if current["views"] != float64(2) || current["visitors"] != float64(1) || filtered["online"] != float64(1) {
		t.Fatalf("content totals: %v", current)
	}
	panels := filtered["panels"].(map[string]any)
	if panels["country"].([]any)[0].(map[string]any)["key"] != "Unknown" || strings.Contains(fmt.Sprint(panels), "unused") {
		t.Fatalf("unexpected report: %v", panels)
	}
	if get("realtime?content=" + id)["online"] != float64(1) {
		t.Fatal("wrong realtime count")
	}
	roadmapJSON(t, env.do(t, "GET", base+"overview?range=all", nil), 400)
	cfg["enabled"] = false
	roadmapJSON(t, env.do(t, "PUT", base+"settings", cfg), 200)
	send(origin, ua, "/", "", 8, 403)
	if get("overview")["current"].(map[string]any)["views"] != float64(4) {
		t.Fatal("disabling lost history or collected new views")
	}
}
