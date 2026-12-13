package auth

import (
	"context"
	"errors"
	"time"
)

// Failures a trial database claim reports to the HTTP layer, which maps them
// onto statuses. They keep the admin API free of the provider's package.
var (
	// ErrNotTrialDatabase means this installation does not run on a trial
	// database, so there is nothing to claim.
	ErrNotTrialDatabase = errors.New("this installation does not run on a trial database")
	// ErrTrialGone means the trial database was already claimed or has
	// expired, so this installation's credential for it is dead.
	ErrTrialGone = errors.New("the trial database is already claimed or has expired")
	// ErrTrialUnavailable means the provider could not be reached or refused
	// the request.
	ErrTrialUnavailable = errors.New("the trial database provider is unavailable")
)

// TrialClaim is what an operator needs to take over this installation's trial
// database: a short-lived code and the page to enter it on.
type TrialClaim struct {
	Provider        string `json:"provider"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
}

// TrialInfo describes the trial database an installation runs on.
type TrialInfo struct {
	Provider  string    `json:"provider"`
	ExpiresAt time.Time `json:"expires_at"`
}

// TrialDatabase is the optional capability of a DatabaseSetup that runs on a
// trial database. TrialStatus reads only local state and contacts nothing;
// TrialClaim asks the provider for a code and invalidates the one before it.
// Both return ErrNotTrialDatabase when this installation is not on a trial.
type TrialDatabase interface {
	TrialStatus(ctx context.Context) (TrialInfo, error)
	TrialClaim(ctx context.Context) (TrialClaim, error)
}
