package auth

import (
	"errors"

	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/gofiber/fiber/v3"
)

func handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, autherrors.ErrInvalidInput),
		errors.Is(err, autherrors.ErrPasswordTooWeak):
		return errResponse(c, fiber.StatusBadRequest, err)
	case errors.Is(err, autherrors.ErrCurrentPasswordInvalid):
		return errResponse(c, fiber.StatusUnprocessableEntity, err)
	case errors.Is(err, autherrors.ErrEmailAlreadyUsed):
		return errResponse(c, fiber.StatusConflict, err)
	case errors.Is(err, autherrors.ErrForbidden),
		errors.Is(err, autherrors.ErrForbiddenPlatform):
		return errResponse(c, fiber.StatusForbidden, err)
	case errors.Is(err, autherrors.ErrUserNotFound),
		errors.Is(err, autherrors.ErrInvitationNotFound),
		errors.Is(err, autherrors.ErrPlanNotFound),
		errors.Is(err, autherrors.ErrLocationNotFound),
		errors.Is(err, autherrors.ErrInstructorNotFound):
		return errResponse(c, fiber.StatusNotFound, err)
	case errors.Is(err, autherrors.ErrInvalidCredentials),
		errors.Is(err, autherrors.ErrUserNotActive):
		return errResponse(c, fiber.StatusUnauthorized, err)
	case errors.Is(err, autherrors.ErrInvalidOTP),
		errors.Is(err, autherrors.ErrOTPExpired),
		errors.Is(err, autherrors.ErrOTPMaxTries):
		return errResponse(c, fiber.StatusUnprocessableEntity, autherrors.ErrInvalidOTP)
	case errors.Is(err, autherrors.ErrSessionNotFound),
		errors.Is(err, autherrors.ErrSessionExpired),
		errors.Is(err, autherrors.ErrSessionRevoked),
		errors.Is(err, autherrors.ErrInvalidToken):
		return errResponse(c, fiber.StatusUnauthorized, autherrors.ErrSessionNotFound)
	case errors.Is(err, autherrors.ErrCSRFOrigin):
		return errResponse(c, fiber.StatusForbidden, err)
	case errors.Is(err, autherrors.ErrLoginThrottled):
		return errResponse(c, fiber.StatusTooManyRequests, err)
	case errors.Is(err, autherrors.ErrRateLimited):
		return errResponse(c, fiber.StatusTooManyRequests, err)
	default:
		return errResponse(c, fiber.StatusServiceUnavailable, autherrors.ErrUnavailable)
	}
}

func errResponse(c fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
