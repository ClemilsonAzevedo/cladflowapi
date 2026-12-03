package handlers

import (
	_ "github.com/clemilsonazevedo/cladflow/cladflowapi/docs"
	"github.com/gofiber/fiber/v3"
	"github.com/swaggo/swag"
)

type SwaggerHandler struct {
	basePath string
}

func NewSwaggerHandler(basePath string) *SwaggerHandler {
	return &SwaggerHandler{basePath: basePath}
}

func (h *SwaggerHandler) SwaggerDoc(c fiber.Ctx) error {
	doc, err := swag.ReadDoc("swagger")
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	c.Type("json")
	return c.SendString(doc)
}

func (h *SwaggerHandler) SwaggerUI(c fiber.Ctx) error {
	c.Type("html")
	return c.SendString(swaggerHTML(h.basePath))
}

func swaggerHTML(basePath string) string {
	return `<!doctype html>
<html>
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>CladFlow API Docs</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({ url: '` + basePath + `/doc.json', dom_id: '#swagger-ui' });
  </script>
</body>
</html>`
}
