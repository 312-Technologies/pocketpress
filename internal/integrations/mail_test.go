package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/pocketpress/pocketpress/internal/forms"
	"github.com/pocketpress/pocketpress/internal/invitemail"
	"github.com/pocketpress/pocketpress/internal/store"
	"github.com/pocketpress/pocketpress/internal/webhook"
)

func TestFormMailRulesAndQueue(t *testing.T) {
	ctx := t.Context()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err = store.Up(ctx, st.DB()); err != nil {
		t.Fatal(err)
	}
	svc := New(st.DB(), webhook.NewCipher([32]byte{42}), invitemail.Config{}, "")
	fs := forms.NewService(st.DB())
	f, err := fs.Create(ctx, forms.Input{Name: "Contact", Fields: []forms.Field{
		{Key: "address", Label: "Email", Type: "email"},
		{Key: "note", Label: "Note", Type: "text"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	f, err = fs.Publish(ctx, f.ID)
	if err != nil {
		t.Fatal(err)
	}
	submit := func() {
		t.Helper()
		_, err := fs.Submit(ctx, f.Draft.Slug, map[string]json.RawMessage{"address": json.RawMessage(`"reader@example.org"`), "note": json.RawMessage(`"private response"`)})
		if err != nil {
			t.Fatal(err)
		}
	}
	assertPending := func(n int) {
		t.Helper()
		var count int
		if err := st.DB().QueryRow("SELECT COUNT(*) FROM form_email_queue").Scan(&count); err != nil || count != n {
			t.Fatalf("queue = %d, want %d, %v", count, n, err)
		}
	}
	submit()
	assertPending(0)
	for provider, addr := range map[string]string{"resend": "smtp.resend.com:465", "lettr": "smtp.lettr.com:465", "postmark": "smtp.postmarkapp.com:587", "sendgrid": "smtp.sendgrid.net:587"} {
		cfg := SMTP{Provider: provider, From: "sender@example.org", Token: "secret-token"}
		if err := svc.SaveSMTP(ctx, cfg); err != nil {
			t.Fatal(err)
		}
		relay, err := svc.relay(cfg)
		if err != nil || relay.Address != addr || relay.Password != cfg.Token {
			t.Fatalf("invalid %s relay", provider)
		}
		status, err := svc.Settings(ctx)
		if err != nil || status.SMTP.Token != "" || status.SMTP.Provider != provider {
			t.Fatal("invalid public settings", err)
		}
		var raw string
		if err := st.DB().QueryRow("SELECT sealed FROM integration_settings WHERE service='smtp'").Scan(&raw); err != nil || strings.Contains(raw, cfg.Token) {
			t.Fatal("credential was not sealed", err)
		}
	}
	if err := svc.SaveRules(ctx, f, Rules{EmailField: "note"}); !errors.Is(err, ErrInvalid) {
		t.Fatal("accepted non-email field")
	}
	const team = "team@example.org"
	both := Rules{Recipient: team, EmailField: "address"}
	if err := svc.SaveRules(ctx, f, both); err != nil {
		t.Fatal(err)
	}
	submit()
	assertPending(2)
	if err := svc.SaveRules(ctx, f, both); err != nil {
		t.Fatal(err)
	}
	assertPending(2)
	delivered := map[string]string{}
	send := func(_ context.Context, m message) error { delivered[m.to] = m.body; return nil }
	for range 2 {
		if more, err := svc.processOne(ctx, send); err != nil || !more {
			t.Fatal("delivery failed", err)
		}
	}
	if len(delivered) != 2 || !strings.Contains(delivered[team], "private response") || strings.Contains(delivered["reader@example.org"], "private response") {
		t.Fatal("incorrect recipients or content")
	}
	assertPending(0)
	if err := svc.SaveRules(ctx, f, Rules{Recipient: team}); err != nil {
		t.Fatal(err)
	}
	submit()
	assertPending(1)
	for range 3 {
		if _, err := svc.processOne(ctx, func(context.Context, message) error { return errors.New("offline") }); err == nil {
			t.Fatal("missed failure")
		}
		if _, err := st.DB().Exec("UPDATE form_email_queue SET due_at=0"); err != nil {
			t.Fatal(err)
		}
	}
	status, err := svc.Settings(ctx)
	if err != nil || status.Failed != 1 {
		t.Fatal("missing failed notification", err)
	}
	if err := svc.Retry(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.processOne(ctx, send); err != nil {
		t.Fatal(err)
	}
	assertPending(0)
	if err := svc.SaveRules(ctx, f, Rules{EmailField: "address"}); err != nil {
		t.Fatal(err)
	}
	submit()
	assertPending(1)
	if err := svc.Disconnect(ctx, "smtp"); err != nil {
		t.Fatal(err)
	}
	assertPending(0)
	submit()
	assertPending(0)
}
