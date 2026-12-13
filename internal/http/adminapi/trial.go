package adminapi

import (
	"errors"
	"net/http"

	"github.com/pocketpress/pocketpress/internal/auth"
	"github.com/pocketpress/pocketpress/internal/http/middleware"
	"github.com/pocketpress/pocketpress/internal/store"
)

// claimTrialDatabase hands the owner a short-lived code for taking over the
// trial database this installation was created with.
//
// It is a POST because it mints a code and cancels the one before it, and
// because claiming has consequences the caller must mean: the provider
// revokes the database password during the transfer, so PocketPress stays
// down until PP_POSTGRES_URL carries the claimed project's new connection
// string. The response says so in warning, since nothing else in the product
// tells the operator yet.
func (h *Handler) claimTrialDatabase(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	trial, ok := h.setupDatabase.(auth.TrialDatabase)
	if !ok {
		middleware.WriteError(w, http.StatusConflict, "not_a_trial_database",
			"This installation does not run on a trial database.")
		return
	}
	claim, err := trial.TrialClaim(r.Context())
	switch {
	case errors.Is(err, auth.ErrNotTrialDatabase):
		middleware.WriteError(w, http.StatusConflict, "not_a_trial_database",
			"This installation does not run on a trial database.")
	case errors.Is(err, auth.ErrTrialGone):
		middleware.WriteError(w, http.StatusConflict, "trial_database_gone",
			"The trial database has already been claimed or has expired.")
	case errors.Is(err, auth.ErrTrialUnavailable):
		middleware.WriteError(w, http.StatusServiceUnavailable, "trial_provider_unavailable",
			"The trial database provider could not be reached. Try again in a moment.")
	case err != nil:
		h.serverError(w, err)
	default:
		middleware.WriteJSON(w, http.StatusOK, map[string]any{
			"claim": claim,
			"warning": "Claiming revokes this database's password. PocketPress will not start again " +
				"until PP_POSTGRES_URL carries the claimed project's new connection string.",
		})
	}
}

// databaseSettings reports the engine this installation runs on, and the
// trial database it was created with when it still runs on one.
//
// It never contacts the provider: opening a settings screen must not create
// or cancel anything, and the answer comes from local state alone.
func (h *Handler) databaseSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	database := map[string]any{"driver": store.Dialect(h.db)}
	if trial, ok := h.setupDatabase.(auth.TrialDatabase); ok {
		info, err := trial.TrialStatus(r.Context())
		switch {
		case err == nil:
			database["trial"] = info
		case errors.Is(err, auth.ErrNotTrialDatabase):
			// Not on a trial: the screen shows the engine alone.
		default:
			h.serverError(w, err)
			return
		}
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]any{"database": database})
}
