package attendance

import (
	"errors"

	attendanceerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/errors"
	"github.com/gofiber/fiber/v3"
)

func handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, attendanceerrors.ErrInvalidInput):
		return errResponse(c, fiber.StatusBadRequest, err)
	case errors.Is(err, attendanceerrors.ErrRecordNotFound):
		return errResponse(c, fiber.StatusNotFound, err)
	case errors.Is(err, attendanceerrors.ErrEventNotOpen),
		errors.Is(err, attendanceerrors.ErrAlreadyConfirmed),
		errors.Is(err, attendanceerrors.ErrInvalidTransition):
		return errResponse(c, fiber.StatusConflict, err)
	case errors.Is(err, attendanceerrors.ErrLocationUnavailable):
		return errResponse(c, fiber.StatusUnprocessableEntity, err)
	default:
		return errResponse(c, fiber.StatusServiceUnavailable, attendanceerrors.ErrUnavailable)
	}
}

func errResponse(c fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
