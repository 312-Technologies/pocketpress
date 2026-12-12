package http

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/pocketpress/pocketpress/internal/analytics"
	"github.com/pocketpress/pocketpress/internal/http/adminapi"
	"github.com/pocketpress/pocketpress/internal/http/publicapi"
	"go.yaml.in/yaml/v3"
)

type registeredPatterns map[string]bool

func (r registeredPatterns) Handle(pattern string, _ http.Handler) { r[pattern] = true }
func (r registeredPatterns) HandleFunc(pattern string, _ func(http.ResponseWriter, *http.Request)) {
	r[pattern] = true
}

func TestEveryAPIEndpointHasAnExample(t *testing.T) {
	routes := registeredPatterns{"GET /healthz": true}
	new(adminapi.Handler).Register(routes)
	new(publicapi.Handler).Register(routes)
	analytics.Register(routes, nil, nil, nil, func(h http.Handler) http.Handler { return h })
	// The static tracker and browser preflight are not API operations.
	delete(routes, "GET /analytics.js")
	delete(routes, "OPTIONS /api/v1/analytics/collect")
	var examples map[string]struct {
		Method   string
		Path     string
		Status   int
		Response json.RawMessage
	}
	data, err := os.ReadFile("../../api/examples.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]yaml.Node
	}
	data, err = os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err = yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	for key, e := range examples {
		path := strings.Replace(e.Path, "/api/files/{id}/{filename}", "/api/files/{id}/{name...}", 1)
		route := e.Method + " " + path
		if !routes[route] {
			t.Errorf("unregistered or duplicate example: %s", route)
		}
		delete(routes, route)
		specPath := e.Path
		if strings.HasPrefix(specPath, "/api/v1/redirects/") {
			specPath = "/api/v1/redirects/{collection}/{slug}"
		}
		node := spec.Paths[specPath][strings.ToLower(e.Method)]
		var op struct {
			Examples []string `yaml:"x-examples"`
		}
		if err := node.Decode(&op); err != nil {
			t.Fatalf("%s: %v", route, err)
		}
		refs := op.Examples
		found := false
		for _, ref := range refs {
			if ref == "examples.json#/"+key {
				found = true
			}
		}
		if !found {
			t.Errorf("%s missing from OpenAPI", route)
		}
		if e.Status < 200 || e.Status > 299 || (e.Status == 204 && len(e.Response) > 0) {
			t.Errorf("%s invalid success example", route)
		}
	}
	for route := range routes {
		t.Errorf("missing example for %s", route)
	}
}
