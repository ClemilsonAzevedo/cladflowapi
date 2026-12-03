package agenda

import (
	"errors"

	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/gofiber/fiber/v3"
)

func handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, agendaerrors.ErrInvalidInput),
		errors.Is(err, agendaerrors.ErrEndBeforeStart),
		errors.Is(err, agendaerrors.ErrLocationRequired),
		errors.Is(err, agendaerrors.ErrCapacityExceeded):
		return errResponse(c, fiber.StatusBadRequest, err)
	case errors.Is(err, agendaerrors.ErrEventNotFound),
		errors.Is(err, agendaerrors.ErrParticipantNotFound):
		return errResponse(c, fiber.StatusNotFound, err)
	case errors.Is(err, agendaerrors.ErrInvalidStatusTransition),
		errors.Is(err, agendaerrors.ErrPendingAttendance):
		return errResponse(c, fiber.StatusConflict, err)
	default:
		return errResponse(c, fiber.StatusServiceUnavailable, agendaerrors.ErrUnavailable)
	}
}

func errResponse(c fiber.Ctx, status int, err error) error {
	return c.Status(status).JSON(fiber.Map{"error": err.Error()})
}
