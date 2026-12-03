package routes

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apiHandlers "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/handlers"
	"github.com/gofiber/fiber/v3"
)

func TestRegisterRootRoutesRedirectsRootToDocsAndServesDocs(t *testing.T) {
	app := fiber.New()
	registerRootRoutes(app, apiHandlers.NewSwaggerHandler("/docs"))

	rootResponse, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatalf("request root route: %v", err)
	}
	defer rootResponse.Body.Close()
	if rootResponse.StatusCode != http.StatusFound {
		t.Fatalf("root status = %d, want %d", rootResponse.StatusCode, http.StatusFound)
	}
	if location := rootResponse.Header.Get("Location"); location != "/docs" {
		t.Fatalf("root redirect location = %q, want %q", location, "/docs")
	}

	docsResponse, err := app.Test(httptest.NewRequest(http.MethodGet, "/docs", nil))
	if err != nil {
		t.Fatalf("request docs route: %v", err)
	}
	defer docsResponse.Body.Close()
	if docsResponse.StatusCode != http.StatusOK {
		t.Fatalf("docs status = %d, want %d", docsResponse.StatusCode, http.StatusOK)
	}
	docsHTML, err := io.ReadAll(docsResponse.Body)
	if err != nil {
		t.Fatalf("read docs response: %v", err)
	}
	if !strings.Contains(string(docsHTML), "/docs/doc.json") {
		t.Fatalf("docs UI does not load the spec from /docs/doc.json")
	}

	specResponse, err := app.Test(httptest.NewRequest(http.MethodGet, "/docs/doc.json", nil))
	if err != nil {
		t.Fatalf("request docs spec: %v", err)
	}
	defer specResponse.Body.Close()
	if specResponse.StatusCode != http.StatusOK {
		t.Fatalf("docs spec status = %d, want %d", specResponse.StatusCode, http.StatusOK)
	}
	spec, err := io.ReadAll(specResponse.Body)
	if err != nil {
		t.Fatalf("read docs spec: %v", err)
	}
	if !json.Valid(spec) {
		t.Fatal("docs spec response is not valid JSON")
	}
}
