package publicapi

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
)

// Public lists and discovery documents share the same short cache lifetime.
const listCacheControl = "public, max-age=60"

// Hash the complete representation so edits to metadata, URLs, author names,
// publication state or selected feed entries also invalidate the ETag.
func writeDiscoveryXML(w http.ResponseWriter, r *http.Request, contentType string, body []byte) {
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:]) + `"`
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", resolveCacheControl(r.Context(), listCacheControl))
	w.Header().Set("ETag", etag)
	if matchesETag(r, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

// matchesETag performs weak comparison for GET and HEAD. Our validators
// are quoted hex digests. Consume whole quoted tags (which may contain commas).
func matchesETag(r *http.Request, etag string) bool {
	raw := strings.TrimSpace(strings.Join(r.Header.Values("If-None-Match"), ","))
	if raw == "*" {
		return true
	}
	for raw != "" {
		raw = strings.TrimSpace(raw)
		if strings.HasPrefix(raw, ",") {
			raw = raw[1:]
			continue
		}
		raw = strings.TrimPrefix(raw, "W/")
		if !strings.HasPrefix(raw, `"`) {
			return false
		}
		end := strings.IndexByte(raw[1:], '"')
		if end < 0 {
			return false
		}
		tag := raw[:end+2]
		raw = strings.TrimSpace(raw[end+2:])
		if raw != "" && raw[0] != ',' {
			return false
		}
		if tag == etag {
			return true
		}
	}
	return false
}
