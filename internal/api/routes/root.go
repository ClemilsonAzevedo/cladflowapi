package routes

import (
	apiHandlers "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/handlers"
	"github.com/gofiber/fiber/v3"
)

func registerRootRoutes(app *fiber.App, docs *apiHandlers.SwaggerHandler) {
	app.Get("/", func(c fiber.Ctx) error {
		return c.Redirect().Status(fiber.StatusFound).To("/docs")
	})

	app.Get("/docs", docs.SwaggerUI)
	app.Get("/docs/doc.json", docs.SwaggerDoc)
}
