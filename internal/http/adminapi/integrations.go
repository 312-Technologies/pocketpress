package adminapi

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/pocketpress/pocketpress/internal/http/middleware"
	"github.com/pocketpress/pocketpress/internal/integrations"
	"github.com/pocketpress/pocketpress/internal/media"
	"github.com/pocketpress/pocketpress/internal/store"
)

func (h *Handler) SetIntegrations(s *integrations.Service) { h.integrations = s }

func (h *Handler) registerIntegrations(mux middleware.RouteRegistrar, owner, user func(http.HandlerFunc) http.Handler) {
	const path = "/api/admin/v1/integrations"
	guard := http.NewCrossOriginProtection()
	mux.Handle("GET "+path, owner(h.integrationSettings))
	mux.Handle("PUT "+path+"/smtp", guard.Handler(owner(h.saveSMTP)))
	mux.Handle("POST "+path+"/smtp/test", guard.Handler(owner(h.testSMTP)))
	mux.Handle("POST "+path+"/smtp/retry", guard.Handler(owner(h.retrySMTP)))
	mux.Handle("PUT "+path+"/forms/{id}", guard.Handler(owner(h.saveFormEmail)))
	mux.Handle("PUT "+path+"/unsplash", guard.Handler(owner(h.connectUnsplash)))
	mux.Handle("GET "+path+"/unsplash/photos", user(h.unsplashImages))
	mux.Handle("POST "+path+"/unsplash/import", guard.Handler(user(h.importUnsplash)))
	mux.Handle("PUT "+path+"/pexels", guard.Handler(owner(h.connectPexels)))
	mux.Handle("DELETE "+path+"/{service}", guard.Handler(owner(h.removeIntegration)))
	mux.Handle("GET "+path+"/pexels/photos", user(h.stockImages))
	mux.Handle("POST "+path+"/pexels/import", guard.Handler(user(h.importStockImage)))
}

func (h *Handler) integrationResult(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, integrations.ErrInvalid):
		middleware.WriteError(w, 400, "invalid_settings", "Check the provider, email addresses and form fields.")
	case errors.Is(err, integrations.ErrStockDisabled):
		middleware.WriteError(w, 409, "stock_disabled", err.Error())
	case errors.Is(err, integrations.ErrUnsplash):
		middleware.WriteError(w, 502, "unsplash_error", err.Error())
	case errors.Is(err, integrations.ErrStock):
		middleware.WriteError(w, 502, "pexels_error", err.Error())
	default:
		h.serverError(w, err)
	}
}

func (h *Handler) integrationSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	settings, err := h.integrations.Settings(r.Context())
	if err != nil {
		h.serverError(w, err)
		return
	}
	driver, err := h.media.ActiveStorage(r.Context())
	if err != nil {
		h.serverError(w, err)
		return
	}
	_, available := h.media.SetupStorageOptions()
	middleware.WriteJSON(w, 200, map[string]any{"settings": settings, "storage": map[string]any{
		"driver": driver, "available": slices.Contains(available, driver), "max_upload_mb": h.media.MaxUploadMB(),
	}})
}
func (h *Handler) saveSMTP(w http.ResponseWriter, r *http.Request) {
	var in integrations.SMTP
	if !h.decode(w, r, &in) {
		return
	}
	h.integrationResult(w, h.integrations.SaveSMTP(r.Context(), in))
}
func (h *Handler) testSMTP(w http.ResponseWriter, r *http.Request) {
	u, _ := middleware.UserFromContext(r.Context())
	if err := h.integrations.TestEmail(r.Context(), u.Email); err != nil {
		middleware.WriteError(w, 502, "smtp_failed", "Delivery failed. Check the provider settings, credentials and verified sender address.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) retrySMTP(w http.ResponseWriter, r *http.Request) {
	h.integrationResult(w, h.integrations.Retry(r.Context()))
}
func (h *Handler) saveFormEmail(w http.ResponseWriter, r *http.Request) {
	var input integrations.Rules
	if !h.decode(w, r, &input) {
		return
	}
	form, err := h.forms.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		h.formError(w, err)
		return
	}
	h.integrationResult(w, h.integrations.SaveRules(r.Context(), form, input))
}
func (h *Handler) removeIntegration(w http.ResponseWriter, r *http.Request) {
	h.integrationResult(w, h.integrations.Disconnect(r.Context(), r.PathValue("service")))
}
func (h *Handler) connectPexels(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !h.decode(w, r, &in) {
		return
	}
	h.integrationResult(w, h.integrations.ConnectPexels(r.Context(), in.Token))
}
func stockParams(r *http.Request) (string, int) {
	params := r.URL.Query()
	page := 1
	if params.Has("page") {
		page, _ = strconv.Atoi(params.Get("page"))
	}
	return strings.TrimSpace(params.Get("q")), page
}
func (h *Handler) connectUnsplash(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if h.decode(w, r, &in) {
		h.integrationResult(w, h.integrations.ConnectUnsplash(r.Context(), in.Token))
	}
}
func (h *Handler) unsplashImages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	query, page := stockParams(r)
	photos, err := h.integrations.SearchUnsplash(r.Context(), query, page)
	if err != nil {
		h.integrationResult(w, err)
		return
	}
	middleware.WriteJSON(w, 200, photos)
}
func (h *Handler) importUnsplash(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID       string `json:"id"`
		FolderID string `json:"folder_id"`
	}
	if !h.decode(w, r, &in) {
		return
	}
	u, _ := middleware.UserFromContext(r.Context())
	item, err := h.integrations.LinkUnsplash(r.Context(), in.ID, in.FolderID, u.ID)
	if errors.Is(err, store.ErrNotFound) {
		h.handleMediaError(w, err, "Upload folder not found.")
		return
	}
	if err != nil {
		h.integrationResult(w, err)
		return
	}
	h.writeMedia(w, http.StatusCreated, item)
}
func (h *Handler) stockImages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	query, page := stockParams(r)
	photos, err := h.integrations.Search(r.Context(), query, page)
	if err != nil {
		h.integrationResult(w, err)
		return
	}
	middleware.WriteJSON(w, 200, photos)
}
func (h *Handler) importStockImage(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID       int64  `json:"id"`
		FolderID string `json:"folder_id"`
	}
	if !h.decode(w, r, &input) {
		return
	}
	photo, data, err := h.integrations.Download(r.Context(), input.ID, h.media.MaxUploadBytes())
	if errors.Is(err, integrations.ErrInvalid) {
		middleware.WriteError(w, 400, "invalid_photo", "Choose a valid photo within the upload size limit.")
		return
	}
	if err != nil {
		h.integrationResult(w, err)
		return
	}
	ext := map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}[http.DetectContentType(data)]
	u, _ := middleware.UserFromContext(r.Context())
	item, err := h.media.Upload(r.Context(), media.UploadInput{
		Filename: fmt.Sprintf("pexels-%d.%s", photo.ID, ext), Alt: photo.Alt,
		Reader: bytes.NewReader(data), FolderID: input.FolderID, UploaderID: u.ID,
	})
	if err != nil {
		h.handleMediaError(w, err, "Upload folder not found.")
		return
	}
	h.writeMedia(w, http.StatusCreated, item)
}
