package integrations

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/pocketpress/pocketpress/internal/webhook"
)

var (
	sesRegion = regexp.MustCompile("^[a-z]{2}(-[a-z]+)+-[0-9]+$")
	sesKeyID  = regexp.MustCompile("^[a-zA-Z0-9]{16,128}$")
)

func (cfg SMTP) usesAPI() bool {
	switch cfg.Provider {
	case "plunk", "ses", "brevo", "mailersend", "smtp2go":
		return true
	}
	return false
}

func (cfg SMTP) validAPI() bool {
	sender, err := mail.ParseAddress(cfg.From)
	if err != nil || sender.Address != cfg.From || len(cfg.From) > 320 || cfg.Token == "" || len(cfg.Token) > 4096 || strings.ContainsAny(cfg.Token, "\r\n\x00") {
		return false
	}
	switch cfg.Provider {
	case "ses":
		return len(cfg.Region) <= 32 && sesRegion.MatchString(cfg.Region) && sesKeyID.MatchString(cfg.AccessKeyID)
	case "plunk":
		return !strings.HasPrefix(cfg.Token, "pk_")
	}
	return true
}

func normalizePlunkURL(raw string, trusted bool) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	base = strings.TrimSuffix(strings.TrimSuffix(base, "/v1/send"), "/v1")
	if len(base) > 2048 || strings.ContainsAny(base, "?#") || webhook.ValidateWebhookURL(base, !trusted) != nil {
		return "", ErrInvalid
	}
	return base, nil
}

// Only the operator can opt into a private destination. Check the pin on every
// delivery so changing server configuration cannot reroute an existing key.
func (s *Service) plunkURL(raw string) (string, error) {
	if s.plunkBaseURL == "" {
		return normalizePlunkURL(raw, false)
	}
	pinned, err := normalizePlunkURL(s.plunkBaseURL, true)
	base, inputErr := normalizePlunkURL(raw, true)
	if err != nil || inputErr != nil || pinned != base {
		return "", ErrInvalid
	}
	return pinned, nil
}

func sesPayload(from string, m message) map[string]any {
	text := func(value string) map[string]string { return map[string]string{"Charset": "UTF-8", "Data": value} }
	return map[string]any{
		"FromEmailAddress": from,
		"Destination":      map[string][]string{"ToAddresses": {m.to}},
		"Content": map[string]any{"Simple": map[string]any{
			"Subject": text(m.subject), "Body": map[string]any{"Text": text(m.body)},
		}},
	}
}

func (s *Service) sendAPI(ctx context.Context, cfg SMTP, m message) error {
	if !cfg.validAPI() {
		return ErrInvalid
	}
	client := s.client
	var endpoint string
	var payload map[string]any
	switch cfg.Provider {
	case "plunk":
		base, err := s.plunkURL(cfg.BaseURL)
		if err != nil {
			return err
		}
		if s.plunkBaseURL == "" {
			client = s.publicClient
		}
		endpoint = base + "/v1/send"
		// Plunk renders inline HTML and Liquid, including values supplied by visitors.
		body := strings.NewReplacer("{", "&#123;", "}", "&#125;", "\n", "<br>").Replace(html.EscapeString(m.body))
		payload = map[string]any{"from": cfg.From, "to": m.to, "subject": m.subject, "body": body}
	case "ses":
		endpoint = "https://email." + cfg.Region + ".amazonaws.com/v2/email/outbound-emails"
		payload = sesPayload(cfg.From, m)
	case "brevo", "mailersend":
		payload = map[string]any{"to": []map[string]string{{"email": m.to}}, "subject": m.subject}
		sender := map[string]string{"email": cfg.From}
		if cfg.Provider == "brevo" {
			endpoint = "https://api.brevo.com/v3/smtp/email"
			payload["sender"], payload["textContent"] = sender, m.body
		} else {
			endpoint = "https://api.mailersend.com/v1/email"
			payload["from"], payload["text"] = sender, m.body
		}
	case "smtp2go":
		endpoint = "https://api.smtp2go.com/v3/email/send"
		payload = map[string]any{"sender": cfg.From, "to": []string{m.to}, "subject": m.subject, "text_body": m.body}
	default:
		return ErrInvalid
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return ErrInvalid
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	switch cfg.Provider {
	case "ses":
		digest := sha256.Sum256(body)
		creds := aws.Credentials{AccessKeyID: cfg.AccessKeyID, SecretAccessKey: cfg.Token}
		if err := v4.NewSigner().SignHTTP(ctx, creds, req, hex.EncodeToString(digest[:]), "ses", cfg.Region, time.Now().UTC()); err != nil {
			return errors.New("could not sign SES request")
		}
	case "brevo":
		req.Header.Set("api-key", cfg.Token)
	case "smtp2go":
		req.Header.Set("X-Smtp2go-Api-Key", cfg.Token)
	default:
		req.Header.Set("Authorization", "Bearer "+cfg.Token)
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s request failed", cfg.Provider)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 || !accepted(cfg.Provider, res) {
		// Response bodies can contain personal data and credentials.
		return fmt.Errorf("%s did not accept email (HTTP %d)", cfg.Provider, res.StatusCode)
	}
	return nil
}

func accepted(provider string, res *http.Response) bool {
	if provider == "mailersend" {
		return res.StatusCode == http.StatusAccepted && res.Header.Get("X-Message-Id") != ""
	}
	var result struct {
		MessageID string `json:"messageId"`
		Success   bool   `json:"success"`
		Data      struct {
			Succeeded int `json:"succeeded"`
			Failed    int `json:"failed"`
			Emails    []struct {
				Status string `json:"status"`
			} `json:"emails"`
		} `json:"data"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&result) != nil {
		return false
	}
	switch provider {
	case "plunk":
		for _, email := range result.Data.Emails {
			if strings.EqualFold(email.Status, "failed") || strings.EqualFold(email.Status, "throttled") {
				return false
			}
		}
		return result.Success
	case "smtp2go":
		return result.Data.Succeeded == 1 && result.Data.Failed == 0
	case "ses", "brevo":
		return result.MessageID != ""
	}
	return false
}
