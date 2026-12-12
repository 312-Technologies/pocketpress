package integrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/pocketpress/pocketpress/internal/forms"
	"github.com/pocketpress/pocketpress/internal/invitemail"
)

type message struct{ to, subject, body string }

func formMessage(kind, destination string, sub forms.Submission) message {
	if kind == "visitor" {
		// Never reflect public input in confirmation messages.
		if !isEmail(sub.Schema, destination) {
			return message{}
		}
		var address string
		if json.Unmarshal(sub.Values[destination], &address) != nil || address == "" {
			return message{}
		}
		return message{address, "We received your response", "Thank you. Your form response has been received."}
	}
	var body strings.Builder
	fmt.Fprintf(&body, "New response to %s\n\n", sub.Schema.Name)
	for _, field := range sub.Schema.Fields {
		raw, ok := sub.Values[field.Key]
		if !ok {
			continue
		}
		var value any
		if json.Unmarshal(raw, &value) == nil && value != nil {
			fmt.Fprintf(&body, "%s: %v\n", field.Label, value)
		}
	}
	return message{destination, "New form response", body.String()}
}

func (s *Service) send(ctx context.Context, m message) error {
	var cfg SMTP
	if err := s.read(ctx, "smtp", &cfg); err != nil {
		return err
	}
	if cfg.usesAPI() {
		return s.sendAPI(ctx, cfg, m)
	}
	relay, err := s.relay(cfg)
	if err != nil {
		return err
	}
	sender, err := invitemail.NewRelay(relay)
	if err != nil {
		return err
	}
	return sender.SendText(ctx, m.to, m.subject, m.body)
}

func (s *Service) TestEmail(ctx context.Context, to string) error {
	return s.send(ctx, message{to, "PocketPress form email test", "Your form email connection is working."})
}

func (s *Service) Retry(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "UPDATE form_email_queue SET attempts=0,due_at=0 WHERE attempts>=3 AND due_at<=?", time.Now().Unix())
	return err
}

// Run processes durable notifications separately from visitor requests.
func (s *Service) Run(ctx context.Context, logger *slog.Logger) {
	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for range 20 {
				more, err := s.processOne(ctx, s.send)
				if err != nil && ctx.Err() == nil {
					logger.Warn("form email delivery failed", "error", err)
				}
				if !more || ctx.Err() != nil {
					break
				}
			}
		}
	}
}

func (s *Service) processOne(ctx context.Context, send func(context.Context, message) error) (bool, error) {
	now := time.Now().Unix()
	var submission, rule string
	var attempts int
	err := s.db.QueryRowContext(ctx, `SELECT submission_id,rule_id,attempts FROM form_email_queue
 WHERE due_at<=? AND attempts<3 ORDER BY due_at LIMIT 1`, now).Scan(&submission, &rule, &attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Lease covers a bounded delivery attempt. Another worker can recover an expired lease.
	lease := now + 60
	result, err := s.db.ExecContext(ctx, `UPDATE form_email_queue SET due_at=?
 WHERE submission_id=? AND rule_id=? AND attempts=? AND due_at<=?`, lease, submission, rule, attempts, now)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 0 {
		return false, err
	}
	var kind, dest, schema, values string
	err = s.db.QueryRowContext(ctx, `SELECT r.kind,r.destination,f.schema_snapshot,f.field_values
 FROM form_email_queue q JOIN form_email_rules r ON r.id=q.rule_id
 JOIN form_submissions f ON f.id=q.submission_id WHERE q.submission_id=? AND q.rule_id=?`, submission, rule).Scan(&kind, &dest, &schema, &values)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	var sub forms.Submission
	if err = json.Unmarshal([]byte(schema), &sub.Schema); err == nil {
		err = json.Unmarshal([]byte(values), &sub.Values)
	}
	if err == nil {
		msg := formMessage(kind, dest, sub)
		if msg.to != "" {
			err = send(ctx, msg)
		}
	}
	if err != nil {
		delay := []int64{60, 300, 0}[attempts]
		_, updateErr := s.db.ExecContext(ctx, `UPDATE form_email_queue SET attempts=attempts+1,due_at=?
 WHERE submission_id=? AND rule_id=? AND due_at=?`, now+delay, submission, rule, lease)
		return true, errors.Join(err, updateErr)
	}
	_, err = s.db.ExecContext(ctx, "DELETE FROM form_email_queue WHERE submission_id=? AND rule_id=? AND due_at=?", submission, rule, lease)
	return true, err
}
