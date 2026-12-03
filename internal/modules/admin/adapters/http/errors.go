package superadmin

import (
	"errors"

	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/gofiber/fiber/v3"
)

func handleError(c fiber.Ctx, err error) error {
	switch {
	case err == nil:
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	case errors.Is(err, autherrors.ErrInvalidInput),
		errors.Is(err, academyerrors.ErrInvalidCoordinate):
		return errResponse(c, fiber.StatusBadRequest, err)
	case errors.Is(err, autherrors.ErrEmailAlreadyUsed),
		errors.Is(err, academyerrors.ErrSlugAlreadyUsed):
		return errResponse(c, fiber.StatusConflict, err)
	case errors.Is(err, academyerrors.ErrAcademyNotFound),
		errors.Is(err, autherrors.ErrLocationNotFound),
		errors.Is(err, autherrors.ErrPlanNotFound),
		errors.Is(err, autherrors.ErrUserNotFound):
		return errResponse(c, fiber.StatusNotFound, err)
	default:
		return errResponse(c, fiber.StatusServiceUnavailable, autherrors.ErrUnavailable)
	}
}

func errResponse(c fiber.Ctx, status int, err error) error {
	if err == nil {
		err = autherrors.ErrInvalidInput
	}
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
