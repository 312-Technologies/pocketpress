package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pocketpress/pocketpress/internal/store"
)

func TestComparisonAndSessions(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	db := st.DB()
	if _, err := store.Up(ctx, db); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 16, 12, 25, 0, 0, time.UTC)
	s := service{db: db, now: func() time.Time { return now }}
	const origin = "https://example.com"
	if _, err := db.Exec("UPDATE analytics_settings SET origin=?", origin); err != nil {
		t.Fatal(err)
	}
	for i, event := range []struct {
		minutes       int
		visitor, path string
	}{
		{7*1440 + 1, "prior", "/"}, {7*1440 - 1, "afterCutoff", "/"},
		{92, "first", "/story"}, {62, "first", "/"}, {61, "first", "/story"},
		{5, "second", "/story"}, {1, "third", "/other"},
	} {
		_, err := db.Exec(`INSERT INTO analytics_views(event_key,viewed_at,visitor,origin,page_path,content_id,referrer,country,device,browser,platform)
 VALUES(?,?,?,?,?,'','','','Mobile','Safari','iOS')`, fmt.Sprintf("%032x", i), now.Add(-time.Duration(event.minutes)*time.Minute).UnixMilli(), event.visitor, origin, event.path)
		if err != nil {
			t.Fatal(err)
		}
	}
	get := func(q string) report {
		t.Helper()
		w := httptest.NewRecorder()
		s.overview(w, httptest.NewRequest("GET", "/overview?range=7d"+q, nil))
		var out report
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatalf("invalid report: %s", w.Body)
		}
		return out
	}
	r := get("")
	if r.Previous.Views != 1 || r.Current.Views != 5 || r.Current.Visitors != 3 || r.Current.Sessions != 4 || r.Current.Bounces != 3 || r.Online != 2 || r.Points[6].Visitors != 3 {
		t.Fatalf("report: %+v", r)
	}
	r = get("&path=%2Fstory")
	if r.Previous.Views != 0 || r.Current.Views != 3 || r.Current.Visitors != 2 || r.Current.Sessions != 3 || r.Current.Bounces != 2 || r.Online != 1 || len(r.Panels["path"]) != 1 || r.Panels["device"][0].Visitors != 2 {
		t.Fatalf("filtered report: %+v", r)
	}
}

func TestIgnoredPaths(t *testing.T) {
	for _, p := range []string{"//host", "/api/v1/posts", "/%61dmin/home", "/login", "/preview/secret", "/user%40mail.example", "/foo%0Abar", "https://example.com"} {
		if cleanPath(p) != "" {
			t.Errorf("unexpected path %s", p)
		}
	}
	if cleanPath("/blog/test/?secret=1#anchor") != "/blog/test" {
		t.Fatal("query or fragment retained")
	}
}
