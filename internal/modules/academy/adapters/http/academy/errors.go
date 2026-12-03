package academy

import (
	"errors"

	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"github.com/gofiber/fiber/v3"
)

func handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, academyerrors.ErrInvalidInput),
		errors.Is(err, academyerrors.ErrInvalidCoordinate):
		return errResponse(c, fiber.StatusBadRequest, err)
	case errors.Is(err, academyerrors.ErrAcademyNotFound),
		errors.Is(err, academyerrors.ErrLocationNotFound):
		return errResponse(c, fiber.StatusNotFound, err)
	case errors.Is(err, academyerrors.ErrSlugAlreadyUsed):
		return errResponse(c, fiber.StatusConflict, err)
	default:
		return errResponse(c, fiber.StatusServiceUnavailable, academyerrors.ErrUnavailable)
	}
}

func errResponse(c fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
