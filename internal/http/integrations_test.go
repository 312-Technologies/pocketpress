package http

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pocketpress/pocketpress/internal/media"
	"github.com/pocketpress/pocketpress/internal/store"
)

func TestIntegrationAccessAndStockImport(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := store.Up(t.Context(), st.DB()); err != nil {
		t.Fatal(err)
	}
	local, err := media.NewLocalDriver(dir)
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Config{DB: st.DB(), Logger: discardLogger(), MediaDriver: local, AppSecret: testAppSecret, PlunkBaseURL: "http://plunk:8080"})
	jar, _ := cookiejar.New(nil)
	request := func(method, path string, body any, code int) string {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, "https://cms.example.org/api/admin/v1/"+path, &buf)
		req.Header.Set("Content-Type", "application/json")
		for _, cookie := range jar.Cookies(req.URL) {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		jar.SetCookies(req.URL, rec.Result().Cookies())
		if rec.Code != code || strings.Contains(rec.Body.String(), "secret-token") {
			t.Fatalf("%s %s got %d want %d: %s", method, path, rec.Code, code, rec.Body.String())
		}
		return rec.Body.String()
	}
	request("GET", "integrations", nil, 401)
	request("POST", "setup", validSetupBody(), 201)
	if !strings.Contains(request("GET", "integrations", nil, 200), `"driver":"local"`) {
		t.Fatal("missing active storage")
	}
	request("GET", "integrations/pexels/photos", nil, 409)
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = challengeTransport(func(req *http.Request) (*http.Response, error) {
		var data []byte
		const photo = `{"id":42,"alt":"Lake","src":{"large2x":"https://images.pexels.com/photos/42/lake.png"}}`
		switch req.URL.Host {
		case "plunk:8080":
			if req.URL.Path != "/v1/send" || req.Header.Get("Authorization") != "Bearer secret-token" {
				t.Fatal("wrong Plunk endpoint or credentials")
			}
			data = []byte(`{"success":true,"data":{"emails":[{"status":"queued"}]}}`)
		case "api.pexels.com":
			if req.Header.Get("Authorization") != "secret-token" {
				t.Fatal("missing Pexels credentials")
			}
			data = []byte(`{"photos":[` + photo + `],"total_results":1}`)
			if req.URL.Path == "/v1/photos/42" {
				data = []byte(photo)
			}
		case "images.pexels.com":
			if req.Header.Get("Authorization") != "" {
				t.Fatal("leaked credential to CDN")
			}
			data = pngBytes(t)
		default:
			t.Fatal("unexpected external request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data)), Header: make(http.Header)}, nil
	})
	request("PUT", "integrations/pexels", map[string]string{"token": "secret-token"}, 204)
	request("PUT", "integrations/smtp", map[string]string{"provider": "resend", "from": "team@example.org", "token": "secret-token"}, 204)
	request("GET", "integrations", nil, 200)
	request("PUT", "integrations/smtp", map[string]string{"provider": "plunk", "from": "team@example.org", "base_url": "https://other.example.org", "token": "secret-token"}, 400)
	request("PUT", "integrations/smtp", map[string]string{"provider": "plunk", "from": "team@example.org", "token": "secret-token"}, 204)
	if !strings.Contains(request("GET", "integrations", nil, 200), `"plunk_base_url":"http://plunk:8080"`) {
		t.Fatal("missing server-provided Plunk URL")
	}
	request("POST", "integrations/smtp/test", nil, 204)
	if _, err := st.DB().Exec("UPDATE users SET role='editor'"); err != nil {
		t.Fatal(err)
	}
	request("GET", "integrations", nil, 403)
	request("DELETE", "integrations/smtp", nil, 403)
	request("POST", "integrations/smtp/test", nil, 403)
	request("GET", "integrations/pexels/photos?q=lake&page=1", nil, 200)
	result := request("POST", "integrations/pexels/import", map[string]int{"id": 42}, 201)
	if !strings.Contains(result, `"alt":"Lake"`) || !strings.Contains(result, "pexels-42.png") {
		t.Fatalf("missing image or alt: %s", result)
	}
}
