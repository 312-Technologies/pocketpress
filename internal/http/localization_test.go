package http

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// TestLocalizationLocaleFilterAndTranslations covers the v0.3 localization
// slice: per-post locale, ?locale= filter, translation linking, and
// available_locales on settings.
func TestLocalizationLocaleFilterAndTranslations(t *testing.T) {
	env := newTestEnv(t, false)
	env.setup(t)
	now := time.Now().UTC()

	// Enable Turkish on the site.
	resp := env.do(t, http.MethodPatch, "/api/admin/v1/settings", map[string]any{
		"multilingual_enabled": true,
		"available_locales":    []string{"en", "tr"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH /settings status = %d, want 200", resp.StatusCode)
	}

	en := env.createPost(t, map[string]any{
		"title": "Hello", "slug": "hello-en", "locale": "en",
	})
	env.publishPost(t, en["id"].(string), now.Add(-time.Minute))

	tr := env.createPost(t, map[string]any{
		"title": "Merhaba", "slug": "hello-tr", "locale": "tr",
		"translate_of": en["id"].(string),
	})
	env.publishPost(t, tr["id"].(string), now.Add(-30*time.Second))

	// Public list filtered by locale.
	resp = env.do(t, http.MethodGet, "/api/v1/posts?locale=tr", nil)
	_, m := readJSON(t, resp)
	data, _ := m["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("GET /posts?locale=tr len = %d, want 1", len(data))
	}
	if data[0].(map[string]any)["slug"] != "hello-tr" {
		t.Fatalf("locale=tr slug = %v, want hello-tr", data[0])
	}

	resp = env.do(t, http.MethodGet, "/api/v1/posts?locale=en", nil)
	_, m = readJSON(t, resp)
	data, _ = m["data"].([]any)
	if len(data) != 1 || data[0].(map[string]any)["slug"] != "hello-en" {
		t.Fatalf("locale=en data = %v, want hello-en only", data)
	}

	// Detail includes locale + published translations.
	resp = env.do(t, http.MethodGet, "/api/v1/posts/hello-en", nil)
	_, m = readJSON(t, resp)
	post := dataObj(t, m)
	if post["locale"] != "en" {
		t.Fatalf("hello-en locale = %v, want en", post["locale"])
	}
	translations, _ := post["translations"].([]any)
	if len(translations) != 1 {
		t.Fatalf("hello-en translations = %v, want 1 sibling", translations)
	}
	sib := translations[0].(map[string]any)
	if sib["locale"] != "tr" || sib["slug"] != "hello-tr" {
		t.Fatalf("translation sibling = %v, want tr/hello-tr", sib)
	}

	// Reject unknown locale on create.
	resp = env.do(t, http.MethodPost, "/api/admin/v1/posts", map[string]any{
		"title": "Deutsch", "slug": "hello-de", "locale": "de",
	})
	if resp.StatusCode != http.StatusBadRequest {
		_, m := readJSON(t, resp)
		raw, _ := json.Marshal(m)
		t.Fatalf("POST locale=de status = %d body=%s, want 400", resp.StatusCode, raw)
	}
}

// TestNormalizeLocaleViaPublicFilter confirms a malformed locale filter
// returns an empty page rather than 500.
func TestLocalizationMalformedLocaleFilter(t *testing.T) {
	env := newTestEnv(t, false)
	env.setup(t)
	now := time.Now().UTC()
	p := env.createPost(t, map[string]any{"title": "X", "slug": "x"})
	env.publishPost(t, p["id"].(string), now.Add(-time.Minute))

	resp := env.do(t, http.MethodGet, "/api/v1/posts?locale=!!!", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	_, m := readJSON(t, resp)
	data, _ := m["data"].([]any)
	if len(data) != 0 {
		t.Fatalf("malformed locale filter returned %d posts, want 0", len(data))
	}
}

func TestMultilingualOptIn(t *testing.T) {
	env := newTestEnv(t, false)
	env.setup(t)
	patch := func(value map[string]any) {
		t.Helper()
		response := env.do(t, http.MethodPatch, "/api/admin/v1/settings", value)
		_, body := readJSON(t, response)
		if response.StatusCode != 200 {
			t.Fatalf("patch: %d %v", response.StatusCode, body)
		}
	}
	languages := func(enabled bool, count int) []any {
		t.Helper()
		resp := env.do(t, http.MethodGet, "/api/v1/locales", nil)
		_, body := readJSON(t, resp)
		data := dataObj(t, body)
		list := data["languages"].([]any)
		if data["multilingual_enabled"] != enabled || len(list) != count {
			t.Fatalf("languages: %v", data)
		}
		return list
	}
	languages(false, 1)
	patch(map[string]any{"available_locales": []string{"en", "tr"}})
	resp := env.do(t, http.MethodPost, "/api/admin/v1/posts", map[string]any{"title": "Test", "locale": "tr"})
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("disabled create: %d", resp.StatusCode)
	}
	patch(map[string]any{"multilingual_enabled": true, "locale_profiles": map[string]any{"tr": map[string]any{"label": "Türkçe", "site_title": "Günlük", "direction": "ltr"}}})
	languages(true, 2)
	p := env.createPost(t, map[string]any{"title": "Original"})
	tr := env.createPost(t, map[string]any{"title": "Başlık", "locale": "tr", "translate_of": p["id"]})
	patch(map[string]any{"multilingual_enabled": false})
	languages(false, 1)
	resp = env.do(t, http.MethodGet, "/api/admin/v1/posts/"+tr["id"].(string), nil)
	_, body := readJSON(t, resp)
	post := body["post"].(map[string]any)
	if post["locale"] != "tr" || post["status"] != "draft" {
		t.Fatalf("existing translation: %v", post)
	}
	patch(map[string]any{"multilingual_enabled": true})
	if languages(true, 2)[1].(map[string]any)["label"] != "Türkçe" {
		t.Fatal("language profile lost")
	}
}
