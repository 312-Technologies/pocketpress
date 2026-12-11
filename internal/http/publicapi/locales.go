package publicapi

import (
	"net/http"

	"github.com/pocketpress/pocketpress/internal/store"
)

func (h *Handler) locales(w http.ResponseWriter, r *http.Request) {
	s, err := store.GetSettings(r.Context(), h.db)
	if err != nil {
		h.serverError(w, err)
		return
	}
	codes := s.AvailableLocales
	if !s.MultilingualEnabled || len(codes) == 0 {
		codes = []string{s.Locale}
	}
	type language struct {
		Code string `json:"code"`
		store.LocaleProfile
	}
	languages := make([]language, 0, len(codes))
	for _, code := range codes {
		profile := s.LocaleProfiles[code]
		if profile.Label == "" {
			profile.Label = code
		}
		base := s.LocaleProfiles[s.Locale]
		if profile.Description == "" {
			profile.Description = base.Description
		}
		if profile.Direction == "" {
			profile.Direction = base.Direction
		}
		if profile.SiteTitle == "" {
			profile.SiteTitle = base.SiteTitle
		}
		if profile.SiteTitle == "" {
			profile.SiteTitle = s.SiteName
		}
		if profile.Direction == "" {
			profile.Direction = "auto"
		}
		languages = append(languages, language{code, profile})
	}
	h.writeData(w, r, http.StatusOK, listCacheControl, map[string]any{"multilingual_enabled": s.MultilingualEnabled, "default_locale": s.Locale, "languages": languages})
}
