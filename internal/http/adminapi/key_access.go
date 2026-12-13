package adminapi

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/pocketpress/pocketpress/internal/apikey"
	"github.com/pocketpress/pocketpress/internal/content"
	"github.com/pocketpress/pocketpress/internal/http/middleware"
	"github.com/pocketpress/pocketpress/internal/store"
)

// RequireUser accepts a session or an explicitly scoped management key.
// An Authorization header always takes precedence, including on failure.
func (h *Handler) RequireUser(next http.Handler) http.Handler {
	session := middleware.RequireUser(h.svc)(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers := r.Header.Values("Authorization")
		if len(headers) == 0 {
			session.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		unauthorized := func() {
			w.Header().Set("WWW-Authenticate", "Bearer")
			middleware.WriteError(w, 401, "unauthorized", "An active API key is required.")
		}
		parts := strings.Fields(headers[0])
		if len(headers) != 1 || len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || h.keys == nil {
			unauthorized()
			return
		}
		key, err := h.keys.Authenticate(r.Context(), parts[1])
		if errors.Is(err, apikey.ErrInvalidKey) {
			unauthorized()
			return
		}
		if err != nil {
			h.serverError(w, err)
			return
		}
		required := apikey.RequiredScopes(r.Pattern)
		if len(required) == 0 {
			middleware.WriteError(w, 403, "forbidden", "This action requires an admin session.")
			return
		}
		for _, scope := range required {
			if !apikey.HasScope(key, scope) {
				middleware.WriteError(w, 403, "insufficient_scope", "Required API key permissions: "+strings.Join(required, ", ")+".")
				return
			}
		}
		if key.IssuedBy == "" {
			unauthorized()
			return
		}
		owner, err := store.GetUserByID(r.Context(), h.db, key.IssuedBy)
		if errors.Is(err, store.ErrNotFound) {
			unauthorized()
			return
		}
		if err != nil {
			h.serverError(w, err)
			return
		}
		if !owner.Active || owner.Role != store.RoleOwner {
			unauthorized()
			return
		}
		ctx := middleware.WithAuthenticatedUser(r.Context(), owner)
		// Reuse the same transactional draft protections and activity log as agents.
		ctx = content.WithAgent(ctx, store.AgentKey{ID: key.ID, ExpiresAt: key.ExpiresAt, Name: key.Name, Prefix: key.Prefix, Scopes: key.Scopes, IssuedBy: key.IssuedBy})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// A delegated key may not mint another key. Agent permissions have different
// semantics, so map them to the full set of required admin permissions.
func delegateKey(w http.ResponseWriter, r *http.Request, scopes []string, expiry **time.Time, agentKey bool) (string, bool) {
	parent, ok := content.AgentFromContext(r.Context())
	if !ok {
		return "", true
	}
	deny := func() (string, bool) {
		middleware.WriteError(w, http.StatusForbidden, "insufficient_scope", "Choose explicit permissions and an expiration within the issuing key's grants. Delegated keys cannot issue keys.")
		return "", false
	}
	if len(scopes) == 0 {
		return deny()
	}
	for _, s := range scopes {
		s = strings.TrimSpace(s)
		if s == "keys:create" || !slices.Contains(parent.Scopes, s) {
			return deny()
		}
		if agentKey {
			switch s {
			case "content:read":
				for _, extra := range []string{"draft:read", "templates:read", "taxonomy:read"} {
					if !slices.Contains(parent.Scopes, extra) {
						return deny()
					}
				}
			case "preview:read":
				if !slices.Contains(parent.Scopes, "draft:read") {
					return deny()
				}
			case "content:publish", "draft:write", "media:read", "media:write":
			default:
				return deny()
			}
		}
	}
	if parent.ExpiresAt != nil {
		if *expiry == nil {
			*expiry = parent.ExpiresAt
		}
		if (*expiry).After(*parent.ExpiresAt) {
			return deny()
		}
	}
	return parent.ID, true
}

func keyRequest(r *http.Request) bool {
	_, ok := content.AgentFromContext(r.Context())
	return ok
}

func editorOnly(w http.ResponseWriter, r *http.Request, role string) bool {
	if !keyRequest(r) || role == store.RoleEditor {
		return true
	}
	middleware.WriteError(w, http.StatusForbidden, "forbidden", "Only editor accounts can be managed with API keys.")
	return false
}

func (h *Handler) allowInvitation(w http.ResponseWriter, r *http.Request) bool {
	if !keyRequest(r) {
		return true
	}
	var role string
	err := h.db.QueryRowContext(r.Context(), "SELECT role FROM user_invitations WHERE id=?", r.PathValue("id")).Scan(&role)
	if err != nil {
		middleware.WriteError(w, 404, "not_found", "Invitation not found.")
		return false
	}
	return editorOnly(w, r, role)
}
