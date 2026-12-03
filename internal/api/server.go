package api

import (
	"strings"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/routes"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func newServer(cfg config.Config, logger *zap.Logger, handlers routes.Handlers, tokenVerifier middleware.TokenVerifier, redisClient *redis.Client) *fiber.App {
	app := fiber.New(
		fiber.Config{
			AppName: cfg.App.Name,
		},
	)

	allowedOrigins := cfg.Auth.AllowedOrigins
	if allowedOrigins == "" {
		allowedOrigins = "*"
	}
	origins := strings.Split(allowedOrigins, ",")
	for i, o := range origins {
		origins[i] = strings.TrimSpace(o)
	}
	app.Use(
		cors.New(
			cors.Config{
				AllowOriginsFunc: func(origin string) bool {
					if allowedOrigins == "*" {
						return true
					}
					for _, o := range origins {
						if strings.EqualFold(o, origin) {
							return true
						}
					}
					return false
				},
				AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
				AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
				AllowCredentials: true,
				MaxAge:           86400,
			},
		),
	)

	app.Use(middleware.Logger(logger))
	routes.Register(app, handlers, tokenVerifier, middleware.RateLimit(redisClient, tokenVerifier))
	return app
}
