package integrations

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/pocketpress/pocketpress/internal/invitemail"
	"github.com/pocketpress/pocketpress/internal/store"
	"github.com/pocketpress/pocketpress/internal/webhook"
)

type mailTransport func(*http.Request) (*http.Response, error)

func (fn mailTransport) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func newMailService(t *testing.T, pin string) *Service {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if _, err = store.Up(t.Context(), st.DB()); err != nil {
		t.Fatal(err)
	}
	return New(st.DB(), webhook.NewCipher([32]byte{42}), invitemail.Config{}, pin)
}

func TestPlunkSelfHosted(t *testing.T) {
	ctx := t.Context()
	s := newMailService(t, "http://plunk:8080/")
	cfg := SMTP{Provider: "plunk", From: "forms@example.org", Token: "sk_private"}
	if err := s.SaveSMTP(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	settings, err := s.Settings(ctx)
	if err != nil || settings.PlunkBaseURL != "http://plunk:8080" || settings.SMTP.BaseURL != settings.PlunkBaseURL || settings.SMTP.Token != "" {
		t.Fatal("unexpected settings", err)
	}
	cfg.Token = ""
	cfg.BaseURL = "http://plunk:8080/v1/send"
	if err := s.SaveSMTP(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	calls := 0
	s.client.Transport = mailTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != "POST" || req.URL.String() != "http://plunk:8080/v1/send" || req.Header.Get("Authorization") != "Bearer sk_private" {
			t.Fatal("wrong Plunk request")
		}
		var body map[string]string
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["from"] != cfg.From || body["to"] != "team@example.org" || body["subject"] != "Notice" || body["body"] != "&lt;tag&gt;<br>&#123;&#123;email&#125;&#125;" {
			t.Fatalf("invalid Plunk payload %#v", body)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"success":true,"data":{"emails":[{"status":"queued"}]}}`))}, nil
	})
	if err := s.send(ctx, message{"team@example.org", "Notice", "<tag>\n{{email}}"}); err != nil {
		t.Fatal(err)
	}
	s.plunkBaseURL = "http://other:8080"
	if err := s.TestEmail(ctx, "owner@example.org"); !errors.Is(err, ErrInvalid) || calls != 1 {
		t.Fatal("sent to changed URL")
	}
	cfg.Token = "sk_new"
	if err := s.SaveSMTP(ctx, cfg); !errors.Is(err, ErrInvalid) {
		t.Fatal("allowed override of operator pin")
	}
}

func TestPlunkEndpointIsolation(t *testing.T) {
	s := newMailService(t, "")
	cfg := SMTP{Provider: "plunk", From: "forms@example.org", Token: "sk_test"}
	for _, base := range []string{"", "http://plunk:8080", "https://127.0.0.1", "https://[::1]", "https://user:pass@example.org", "https://example.org?a=b", "https://example.org/#abc"} {
		cfg.BaseURL = base
		if err := s.SaveSMTP(t.Context(), cfg); !errors.Is(err, ErrInvalid) {
			t.Errorf("accepted %q", base)
		}
	}
	cfg.BaseURL = "https://api.example.org/plunk/v1/"
	if err := s.SaveSMTP(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	cfg.Token = ""
	cfg.BaseURL = "https://new.example.org"
	if err := s.SaveSMTP(t.Context(), cfg); !errors.Is(err, ErrInvalid) {
		t.Fatal("reused old token")
	}
	var calls int
	s.publicClient.Transport = mailTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() != "https://api.example.org/plunk/v1/send" {
			t.Fatal("wrong public URL")
		}
		return &http.Response{StatusCode: 307, Header: http.Header{"Location": {"https://new.example.org"}}, Body: http.NoBody}, nil
	})
	if err := s.TestEmail(t.Context(), "owner@example.org"); err == nil || calls != 1 {
		t.Fatal("expected blocked redirect")
	}
}

func TestFormEmailAPIs(t *testing.T) {
	s := newMailService(t, "")
	ctx := t.Context()
	const key = "AKIAEXAMPLE123456789"
	for _, tc := range []struct {
		provider, url, header, value, field string
		status                              int
		response                            string
	}{
		{"ses", "https://email.eu-central-1.amazonaws.com/v2/email/outbound-emails", "Authorization", "/eu-central-1/ses/aws4_request", "Content", 200, `{"MessageId":"abc"}`},
		{"brevo", "https://api.brevo.com/v3/smtp/email", "api-key", "credential", "textContent", 201, `{"messageId":"abc"}`},
		{"mailersend", "https://api.mailersend.com/v1/email", "Authorization", "Bearer credential", "text", 202, ""},
		{"smtp2go", "https://api.smtp2go.com/v3/email/send", "X-Smtp2go-Api-Key", "credential", "text_body", 200, `{"data":{"succeeded":1,"failed":0}}`},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			cfg := SMTP{Provider: tc.provider, From: "forms@example.org", Token: "credential"}
			if tc.provider == "ses" {
				cfg.Region = "eu-central-1"
				cfg.AccessKeyID = key
			}
			if err := s.SaveSMTP(ctx, cfg); err != nil {
				t.Fatal(err)
			}
			settings, err := s.Settings(ctx)
			if err != nil || settings.SMTP.Token != "" || settings.SMTP.AccessKeyID != "" {
				t.Fatal("exposed credentials", err)
			}
			if err := s.SaveSMTP(ctx, settings.SMTP); err != nil {
				t.Fatal("did not preserve credentials", err)
			}
			s.client.Transport = mailTransport(func(req *http.Request) (*http.Response, error) {
				if req.Method != "POST" || req.URL.String() != tc.url || !strings.Contains(req.Header.Get(tc.header), tc.value) {
					t.Fatal("wrong endpoint or auth")
				}
				if tc.provider == "ses" && (!strings.Contains(req.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential="+key+"/") || req.Header.Get("X-Amz-Date") == "") {
					t.Fatal("missing SES signature")
				}
				body, err := io.ReadAll(req.Body)
				if err != nil || !json.Valid(body) {
					t.Fatal("invalid body")
				}
				for _, part := range []string{tc.field, cfg.From, "owner@example.org", "PocketPress form email test", "Your form email connection is working."} {
					if !strings.Contains(string(body), part) {
						t.Fatalf("missing %s", part)
					}
				}
				return &http.Response{StatusCode: tc.status, Header: http.Header{"X-Message-Id": {"abc"}}, Body: io.NopCloser(strings.NewReader(tc.response))}, nil
			})
			if err := s.TestEmail(ctx, "owner@example.org"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAPIRejectsInvalidSettingsAndFailures(t *testing.T) {
	s := newMailService(t, "")
	for _, cfg := range []SMTP{
		{Provider: "plunk", BaseURL: "https://example.org", From: "sender@example.org", Token: "pk_public"},
		{Provider: "ses", Region: "us-east-1.evil.org/", From: "sender@example.org", Token: "secret", AccessKeyID: "AKIAEXAMPLE123456789"},
		{Provider: "ses", Region: "eu-central-1", From: "sender@example.org", Token: "secret"},
		{Provider: "brevo", From: "bad", Token: "token"},
		{Provider: "mailersend", From: "a@example.org", Token: "bad\nheader"},
	} {
		if err := s.SaveSMTP(t.Context(), cfg); !errors.Is(err, ErrInvalid) {
			t.Error("accepted invalid", cfg.Provider)
		}
	}
	if accepted("mailersend", &http.Response{StatusCode: 202, Body: http.NoBody}) {
		t.Error("accepted a suppressed MailerSend message")
	}
	for provider, body := range map[string]string{"plunk": `{"success":false}`, "smtp2go": `{"data":{"failed":1}}`, "ses": `{}`, "brevo": "<html>login</html>", "mailersend": ""} {
		if accepted(provider, &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}) {
			t.Errorf("%s false success", provider)
		}
	}
}
