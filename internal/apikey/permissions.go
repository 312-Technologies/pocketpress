package apikey

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// Permission describes one selectable grant. A route listed under multiple
// grants needs all of them. Unlisted admin operations are session-only.
type Permission struct {
	Group       string   `json:"group"`
	Scope       string   `json:"scope"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Operations  []string `json:"operations"`
}

//go:embed permissions.json
var catalog []byte

var (
	permissions   []Permission
	allowedScopes = make(map[string]struct{})
	required      = make(map[string][]string)
)

func init() {
	if err := json.Unmarshal(catalog, &permissions); err != nil {
		panic(err)
	}
	for _, p := range permissions {
		if _, exists := allowedScopes[p.Scope]; exists || p.Scope == "" {
			panic("invalid API key scope: " + p.Scope)
		}
		allowedScopes[p.Scope] = struct{}{}
		for _, route := range p.Operations {
			method, path, ok := strings.Cut(route, " ")
			if !ok || path == "" {
				panic("invalid API key route: " + route)
			}
			pattern := method + " /api/admin/v1/" + path
			required[pattern] = append(required[pattern], p.Scope)
		}
	}
}

// Permissions returns the read-only catalog for the key creation form.
func Permissions() []Permission { return permissions }

// RequiredScopes accepts the matched ServeMux pattern, never a request URL.
func RequiredScopes(pattern string) []string { return required[pattern] }
