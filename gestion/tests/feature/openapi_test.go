package feature_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"app/tests"
)

type listedRoute struct {
	Methods []string `json:"methods"`
	URI     string   `json:"uri"`
}

func TestTheOpenAPISpecDescribesEveryAPIRoute(t *testing.T) {
	client, _ := newBox(t)

	spec := tests.NewBrowser(client).Get("/api/v1/openapi.json").AssertOK().JSON[struct {
		OpenAPI string                               `json:"openapi"`
		Paths   map[string]map[string]map[string]any `json:"paths"`
	}]()
	if !strings.HasPrefix(spec.OpenAPI, "3.1") {
		t.Fatalf("the spec is OpenAPI %q, want 3.1", spec.OpenAPI)
	}

	var routes []listedRoute
	listed := client.Command("route:list --json --path /api/v1").AssertSuccessful()
	if err := json.Unmarshal([]byte(listed.Stdout), &routes); err != nil {
		t.Fatal(err)
	}
	if len(routes) == 0 {
		t.Fatal("no route is registered under /api/v1")
	}
	for _, route := range routes {
		if strings.Contains(route.URI, "{fallback...}") {
			continue // the 404 of an unknown API path
		}
		path := strings.TrimPrefix(route.URI, "/api/v1")
		for _, method := range route.Methods {
			if method == http.MethodHead {
				continue
			}
			if _, ok := spec.Paths[path][strings.ToLower(method)]; !ok {
				t.Errorf("the spec does not describe %s %s", method, route.URI)
			}
		}
	}
}
