package docs

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCurrentSwaggerJSONIncludesCurrentRoutes(t *testing.T) {
	var document struct {
		BasePath    string                                `json:"basePath"`
		Paths       map[string]map[string]json.RawMessage `json:"paths"`
		Definitions map[string]json.RawMessage            `json:"definitions"`
	}
	if err := json.Unmarshal([]byte(currentSwaggerJSON()), &document); err != nil {
		t.Fatalf("current Swagger document is not valid JSON: %v", err)
	}
	if document.BasePath != "/v1" {
		t.Fatalf("Swagger basePath = %q, want /v1", document.BasePath)
	}
	if len(document.Paths) < 70 {
		t.Fatalf("Swagger contains %d paths, want the complete route inventory", len(document.Paths))
	}
	if len(document.Definitions) != 0 {
		t.Fatalf("Swagger should not expose the stale generated schemas: found %d", len(document.Definitions))
	}

	seen := make(map[string]struct{}, len(currentRoutes))
	for _, route := range currentRoutes {
		path := swaggerPath(route.path)
		key := strings.ToLower(route.method) + " " + path
		if _, ok := seen[key]; ok {
			t.Errorf("duplicate Swagger operation %s", key)
			continue
		}
		seen[key] = struct{}{}

		operations, ok := document.Paths[path]
		if !ok {
			t.Errorf("Swagger is missing path %s", path)
			continue
		}
		if _, ok := operations[strings.ToLower(route.method)]; !ok {
			t.Errorf("Swagger is missing operation %s", key)
		}
	}
	if _, ok := document.Paths["/events"]; ok {
		t.Error("Swagger contains a stale event path without the /admin prefix")
	}
}
