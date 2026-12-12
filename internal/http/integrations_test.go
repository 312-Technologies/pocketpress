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
	request("GET", "integrations/unsplash/photos", nil, 409)
	downloads := 0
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
		case "api.unsplash.com":
			if req.Header.Get("Authorization") != "Client-ID secret-token" || req.Header.Get("Accept-Version") != "v1" {
				t.Fatal("missing Unsplash credentials")
			}
			const entry = `{"id":"aX-24","width":1200,"height":800,"alt_description":"Night sky","urls":{"regular":"https://images.unsplash.com/photo-sky?ixid=abc&w=1080","small":"https://images.unsplash.com/photo-sky?ixid=abc&w=400"},"user":{"name":"Sam","username":"sam"},"links":{"download_location":"https://api.unsplash.com/photos/aX-24/download?ixid=abc"}}`
			switch req.URL.Path {
			case "/photos":
				data = []byte("[" + entry + "]")
			case "/search/photos":
				if req.URL.Query().Get("query") != "night sky" || req.URL.Query().Get("page") != "2" {
					t.Fatal("incorrect search")
				}
				data = []byte(`{"total":18,"results":[` + entry + `]}`)
			case "/photos/aX-24":
				data = []byte(entry)
			case "/photos/aX-24/download":
				if req.URL.Query().Get("ixid") != "abc" {
					t.Fatal("tracking parameter was lost")
				}
				downloads++
				data = []byte(`{}`)
			default:
				t.Fatalf("unexpected Unsplash path %s", req.URL.Path)
			}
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
	request("PUT", "integrations/unsplash", map[string]string{"token": "secret-token"}, 204)
	if settings := request("GET", "integrations", nil, 200); !strings.Contains(settings, `"unsplash":true`) || !strings.Contains(settings, `"pexels":true`) {
		t.Fatal("stock providers not independent")
	}
	request("DELETE", "integrations/unsplash", nil, 204)
	request("GET", "integrations/unsplash/photos", nil, 409)
	request("PUT", "integrations/unsplash", map[string]string{"token": "secret-token"}, 204)
	if _, err := st.DB().Exec("UPDATE users SET role='editor'"); err != nil {
		t.Fatal(err)
	}
	request("GET", "integrations", nil, 403)
	request("DELETE", "integrations/smtp", nil, 403)
	request("POST", "integrations/smtp/test", nil, 403)
	request("PUT", "integrations/unsplash", map[string]string{"token": "secret-token"}, 403)
	request("DELETE", "integrations/unsplash", nil, 403)
	request("GET", "integrations/unsplash/photos", nil, 200)
	photos := request("GET", "integrations/unsplash/photos?q=night+sky&page=2", nil, 200)
	if downloads != 0 || !strings.Contains(photos, "unsplash.com/@sam?utm_source=pocketpress") || !strings.Contains(photos, `"total_results":18`) {
		t.Fatal("incorrect search or attribution")
	}
	request("POST", "integrations/unsplash/import", map[string]string{"id": "../unsafe"}, 400)
	linked := request("POST", "integrations/unsplash/import", map[string]string{"id": "aX-24"}, 201)
	var item struct {
		Media struct {
			ID, URL  string
			Unsplash *store.UnsplashPhoto
		}
	}
	if err := json.Unmarshal([]byte(linked), &item); err != nil || downloads != 1 || item.Media.Unsplash == nil || item.Media.Unsplash.Photographer != "Sam" || item.Media.URL != "https://images.unsplash.com/photo-sky?ixid=abc&w=1080" {
		t.Fatal("invalid linked photo", err)
	}
	m, err := store.GetMediaByID(t.Context(), st.DB(), item.Media.ID)
	if err != nil || m.Storage != "unsplash" || m.PublicURL() != item.Media.URL || m.Alt != "Night sky" {
		t.Fatal("link was not preserved", err)
	}
	if !strings.Contains(request("GET", "media", nil, 200), "images.unsplash.com/photo-sky") {
		t.Fatal("media library lost Unsplash URL")
	}
	request("DELETE", "media/"+item.Media.ID, nil, 204)
	request("GET", "integrations/pexels/photos?q=lake&page=1", nil, 200)
	result := request("POST", "integrations/pexels/import", map[string]int{"id": 42}, 201)
	if !strings.Contains(result, `"alt":"Lake"`) || !strings.Contains(result, "pexels-42.png") {
		t.Fatalf("missing image or alt: %s", result)
	}
}
