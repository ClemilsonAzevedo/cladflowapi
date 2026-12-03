package people

import (
	"errors"

	peopleerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/errors"
	"github.com/gofiber/fiber/v3"
)

func handleError(c fiber.Ctx, err error) error {
	switch {
	case err == nil:
		return errResponse(c, fiber.StatusBadRequest, peopleerrors.ErrInvalidInput)
	case errors.Is(err, peopleerrors.ErrInvalidInput):
		return errResponse(c, fiber.StatusBadRequest, err)
	case errors.Is(err, peopleerrors.ErrEmailAlreadyUsed):
		return errResponse(c, fiber.StatusConflict, err)
	case errors.Is(err, peopleerrors.ErrForbidden):
		return errResponse(c, fiber.StatusForbidden, err)
	case errors.Is(err, peopleerrors.ErrUserNotFound):
		return errResponse(c, fiber.StatusNotFound, err)
	case errors.Is(err, peopleerrors.ErrPlanNotFound),
		errors.Is(err, peopleerrors.ErrLocationNotFound),
		errors.Is(err, peopleerrors.ErrInstructorNotFound):
		return errResponse(c, fiber.StatusNotFound, err)
	default:
		return errResponse(c, fiber.StatusServiceUnavailable, peopleerrors.ErrUnavailable)
	}
}

func errResponse(c fiber.Ctx, status int, err error) error {
	if err == nil {
		err = peopleerrors.ErrInvalidInput
	}
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
