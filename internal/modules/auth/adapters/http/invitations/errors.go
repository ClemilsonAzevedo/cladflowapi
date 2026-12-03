package invitations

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
	case errors.Is(err, autherrors.ErrEmailAlreadyUsed):
		return errResponse(c, fiber.StatusConflict, err)
	case errors.Is(err, autherrors.ErrForbidden):
		return errResponse(c, fiber.StatusForbidden, err)
	case errors.Is(err, autherrors.ErrInvitationNotFound),
		errors.Is(err, autherrors.ErrPlanNotFound),
		errors.Is(err, autherrors.ErrLocationNotFound),
		errors.Is(err, autherrors.ErrInstructorNotFound):
		return errResponse(c, fiber.StatusNotFound, err)
	case errors.Is(err, autherrors.ErrInvalidOTP):
		return errResponse(c, fiber.StatusUnprocessableEntity, autherrors.ErrInvalidOTP)
	default:
		return errResponse(c, fiber.StatusServiceUnavailable, autherrors.ErrUnavailable)
	}
}

func errResponse(c fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
