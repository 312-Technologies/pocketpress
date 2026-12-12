// Package integrations manages site-owned connections and form email delivery.
package integrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/pocketpress/pocketpress/internal/forms"
	"github.com/pocketpress/pocketpress/internal/invitemail"
	"github.com/pocketpress/pocketpress/internal/store"
	"github.com/pocketpress/pocketpress/internal/webhook"
)

type Service struct {
	db           *sql.DB
	cipher       *webhook.Cipher
	system       invitemail.Config
	client       *http.Client
	publicClient *http.Client
	plunkBaseURL string
}

func New(db *sql.DB, cipher *webhook.Cipher, system invitemail.Config, plunkBaseURL string) *Service {
	return &Service{
		db: db, cipher: cipher, system: system,
		plunkBaseURL: plunkBaseURL,
		publicClient: webhook.NewDeliveryClient(true),
		client: &http.Client{
			Timeout:       12 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// SMTP retains the original settings key for both SMTP relays and API providers.
type SMTP struct {
	BaseURL     string `json:"base_url,omitempty"`
	Region      string `json:"region,omitempty"`
	AccessKeyID string `json:"access_key_id,omitempty"`
	Provider    string `json:"provider"`
	From        string `json:"from"`
	Token       string `json:"token,omitempty"`
}

type Rules struct {
	Recipient  string `json:"recipient"`
	EmailField string `json:"email_field"`
}

type Settings struct {
	PlunkBaseURL string           `json:"plunk_base_url,omitempty"`
	SMTP         SMTP             `json:"smtp"`
	SystemFrom   string           `json:"system_from"`
	Unsplash     bool             `json:"unsplash"`
	Pexels       bool             `json:"pexels"`
	Rules        map[string]Rules `json:"rules"`
	Failed       int              `json:"failed"`
}

var ErrInvalid = errors.New("invalid integration settings")

func (s *Service) read(ctx context.Context, key string, target any) error {
	var sealed string
	err := s.db.QueryRowContext(ctx, "SELECT sealed FROM integration_settings WHERE service=?", key).Scan(&sealed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	value, err := s.cipher.Decrypt(sealed)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(value), target)
}

func (s *Service) save(ctx context.Context, key string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	sealed, err := s.cipher.Encrypt(string(data))
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO integration_settings(service,sealed) VALUES(?,?)
 ON CONFLICT(service) DO UPDATE SET sealed=excluded.sealed`, key, sealed)
	return err
}

func (s *Service) Settings(ctx context.Context) (Settings, error) {
	out := Settings{SystemFrom: s.system.From, Rules: map[string]Rules{}}
	if err := s.read(ctx, "smtp", &out.SMTP); err != nil {
		return out, err
	}
	out.SMTP.Token, out.SMTP.AccessKeyID = "", ""
	if s.plunkBaseURL != "" {
		out.PlunkBaseURL, _ = normalizePlunkURL(s.plunkBaseURL, true)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM integration_settings WHERE service='pexels'").Scan(&count); err != nil {
		return out, err
	}
	out.Pexels = count > 0
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM integration_settings WHERE service='unsplash'").Scan(&count); err != nil {
		return out, err
	}
	out.Unsplash = count > 0
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM form_email_queue WHERE attempts>=3").Scan(&out.Failed); err != nil {
		return out, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT form_id,kind,destination FROM form_email_rules")
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, kind, dest string
		if err := rows.Scan(&id, &kind, &dest); err != nil {
			return out, err
		}
		rule := out.Rules[id]
		if kind == "team" {
			rule.Recipient = dest
		} else {
			rule.EmailField = dest
		}
		out.Rules[id] = rule
	}
	return out, rows.Err()
}

func (s *Service) relay(cfg SMTP) (invitemail.Config, error) {
	relay := invitemail.Config{From: cfg.From, Password: cfg.Token}
	switch cfg.Provider {
	case "system":
		if s.system.Address == "" {
			return relay, ErrInvalid
		}
		return s.system, nil
	case "resend":
		relay.Address, relay.Username = "smtp.resend.com:465", "resend"
	case "lettr":
		relay.Address, relay.Username = "smtp.lettr.com:465", "lettr"
	case "sendgrid":
		relay.Address, relay.Username = "smtp.sendgrid.net:587", "apikey"
	case "postmark":
		relay.Address, relay.Username = "smtp.postmarkapp.com:587", cfg.Token
	default:
		return relay, ErrInvalid
	}
	if cfg.Token == "" || len(cfg.Token) > 4096 || strings.ContainsAny(cfg.Token, "\r\n\x00") {
		return relay, ErrInvalid
	}
	return relay, nil
}

func (s *Service) SaveSMTP(ctx context.Context, cfg SMTP) error {
	cfg.From = strings.TrimSpace(cfg.From)
	cfg.Token = strings.TrimSpace(cfg.Token)
	if cfg.Provider != "ses" {
		cfg.Region, cfg.AccessKeyID = "", ""
	} else {
		cfg.Region = strings.TrimSpace(cfg.Region)
		cfg.AccessKeyID = strings.TrimSpace(cfg.AccessKeyID)
	}
	if cfg.Provider == "plunk" {
		if cfg.BaseURL == "" {
			cfg.BaseURL = s.plunkBaseURL
		}
		base, err := s.plunkURL(cfg.BaseURL)
		if err != nil {
			return err
		}
		cfg.BaseURL = base
	} else {
		cfg.BaseURL = ""
	}
	if cfg.Provider == "system" {
		cfg.From, cfg.Token = s.system.From, ""
	} else if cfg.Token == "" && cfg.AccessKeyID == "" {
		var saved SMTP
		if err := s.read(ctx, "smtp", &saved); err != nil {
			return err
		}
		// Never forward an existing secret to a different endpoint.
		if saved.Provider == cfg.Provider && saved.BaseURL == cfg.BaseURL && saved.Region == cfg.Region {
			cfg.Token, cfg.AccessKeyID = saved.Token, saved.AccessKeyID
		}
	}
	if cfg.usesAPI() {
		if !cfg.validAPI() {
			return ErrInvalid
		}
	} else {
		relay, err := s.relay(cfg)
		if err != nil {
			return err
		}
		if _, err := invitemail.NewRelay(relay); err != nil {
			return ErrInvalid
		}
	}
	return s.save(ctx, "smtp", cfg)
}

func (s *Service) Disconnect(ctx context.Context, key string) error {
	if key != "smtp" && key != "pexels" && key != "unsplash" {
		return ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "DELETE FROM integration_settings WHERE service=?", key); err != nil {
		return err
	}
	if key == "smtp" {
		if _, err = tx.ExecContext(ctx, "DELETE FROM form_email_rules"); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Service) SaveRules(ctx context.Context, f forms.Form, rule Rules) error {
	rule.Recipient = strings.TrimSpace(rule.Recipient)
	if rule.Recipient != "" {
		addr, err := mail.ParseAddress(rule.Recipient)
		if err != nil || addr.Address != rule.Recipient || len(rule.Recipient) > 320 || strings.ContainsAny(rule.Recipient, "\r\n") {
			return ErrInvalid
		}
	}
	if rule.EmailField != "" && !isEmail(f.Draft, rule.EmailField) && (f.Published == nil || !isEmail(*f.Published, rule.EmailField)) {
		return ErrInvalid
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var active int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM integration_settings WHERE service='smtp'").Scan(&active); err != nil {
		return err
	}
	if active == 0 {
		return ErrInvalid
	}
	for kind, dest := range map[string]string{"team": rule.Recipient, "visitor": rule.EmailField} {
		if _, err = tx.ExecContext(ctx, "DELETE FROM form_email_rules WHERE form_id=? AND kind=? AND destination<>?", f.ID, kind, dest); err != nil {
			return err
		}
		if dest == "" {
			continue
		}
		id, err := store.NewID()
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO form_email_rules(id,form_id,kind,destination)
 SELECT ?,?,?,? WHERE NOT EXISTS (SELECT 1 FROM form_email_rules WHERE form_id=? AND kind=?)`, id, f.ID, kind, dest, f.ID, kind)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func isEmail(d forms.Definition, key string) bool {
	for _, field := range d.Fields {
		if field.Key == key && field.Type == "email" {
			return true
		}
	}
	return false
}
