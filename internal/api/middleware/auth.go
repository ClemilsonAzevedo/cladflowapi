package middleware

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
)

const (
	LocalsUserID    = "userID"
	LocalsEmail     = "userEmail"
	LocalsAcademyID = "academyID"
)

type roleFinderFn func(ctx context.Context, userID string) (string, error)

func RequireAuth(tokenVerifier TokenVerifier) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "SESSION_EXPIRED",
			})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "SESSION_EXPIRED",
			})
		}

		userID, email, academyID, err := tokenVerifier.ParseAccess(parts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "SESSION_EXPIRED",
			})
		}

		c.Locals(LocalsUserID, userID)
		c.Locals(LocalsEmail, email)
		c.Locals(LocalsAcademyID, academyID)
		return c.Next()
	}
}

func AcademyIDFromLocals(c fiber.Ctx) string {
	v, _ := c.Locals(LocalsAcademyID).(string)
	return v
}

func UserIDFromLocals(c fiber.Ctx) string {
	v, _ := c.Locals(LocalsUserID).(string)
	return v
}

func RequireAcademy() fiber.Handler {
	return func(c fiber.Ctx) error {
		if AcademyIDFromLocals(c) == "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "USER_NOT_LINKED_TO_ACADEMY",
			})
		}
		return c.Next()
	}
}

// RequireRole verifica se o utilizador autenticado tem um dos papéis permitidos.
// A consulta ao repositório é feita via a função findRole injectada no registo de rotas,
// evitando dependência circular entre middleware e infra.
func RequireRole(findRole roleFinderFn, allowedRoles ...string) fiber.Handler {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, r := range allowedRoles {
		allowed[r] = struct{}{}
	}

	return func(c fiber.Ctx) error {
		userID := UserIDFromLocals(c)
		if userID == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "SESSION_EXPIRED",
			})
		}

		role, err := findRole(c.Context(), userID)
		if err != nil || role == "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "PLATFORM_NOT_ALLOWED",
			})
		}

		if _, ok := allowed[role]; !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "PLATFORM_NOT_ALLOWED",
			})
		}

		return c.Next()
	}
}
