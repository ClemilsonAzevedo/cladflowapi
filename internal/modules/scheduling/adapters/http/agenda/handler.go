package agenda

import (
	"context"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/ports"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/usecase"
	"github.com/gofiber/fiber/v3"
)

type UseCase interface {
	Create(ctx context.Context, in usecase.CreateEventInput) (*usecase.CreateEventResult, error)
	Get(ctx context.Context, academyID, id string) (*usecase.EventDetail, error)
	List(ctx context.Context, filter ports.ListEventsFilter) ([]entity.Event, error)
	Update(ctx context.Context, academyID, id string, in usecase.UpdateEventInput) (*usecase.UpdateEventResult, error)
	Delete(ctx context.Context, academyID, id string) error
	Publish(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error)
	Cancel(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error)
	Finalize(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error)
	OpenCheckIn(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error)
}

type Handler struct {
	useCase UseCase
}

func New(useCase UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Create(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	userID := middleware.UserIDFromLocals(c)

	var req CreateEventRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	in, err := toCreateInput(req)
	if err != nil {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	in.AcademyID = academyID
	if userID != "" {
		in.CreatedBy = &userID
	}

	res, err := h.useCase.Create(c.Context(), in)
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrapWithWarnings(toEventResponse(res.Event), res.Warnings))
}

func (h *Handler) Get(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	detail, err := h.useCase.Get(c.Context(), academyID, id)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toEventDetailResponse(detail)))
}

func (h *Handler) List(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)

	filter := ports.ListEventsFilter{AcademyID: academyID}

	if v := c.Query("from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
		}
		filter.From = &t
	}
	if v := c.Query("to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
		}
		filter.To = &t
	}
	if v := c.Query("type"); v != "" {
		t := entity.EventType(v)
		filter.Type = &t
	}
	if v := c.Query("status"); v != "" {
		s := entity.EventStatus(v)
		filter.Status = &s
	}
	if v := c.Query("location_id"); v != "" {
		filter.LocationID = &v
	}
	if v := c.Query("instructor_id"); v != "" {
		filter.InstructorID = &v
	}

	events, err := h.useCase.List(c.Context(), filter)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toEventsResponse(events)))
}

func (h *Handler) Update(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	userID := middleware.UserIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	var req UpdateEventRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	in, err := toUpdateInput(req)
	if err != nil {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	if userID != "" {
		in.UpdatedBy = &userID
	}
	res, err := h.useCase.Update(c.Context(), academyID, id, in)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrapWithWarnings(toEventResponse(res.Event), res.Warnings))
}

func (h *Handler) Delete(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	if err := h.useCase.Delete(c.Context(), academyID, id); err != nil {
		return handleError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) Publish(c fiber.Ctx) error {
	return h.runTransition(c, h.useCase.Publish)
}

func (h *Handler) Cancel(c fiber.Ctx) error {
	return h.runTransition(c, h.useCase.Cancel)
}

func (h *Handler) Finalize(c fiber.Ctx) error {
	return h.runTransition(c, h.useCase.Finalize)
}

func (h *Handler) OpenCheckIn(c fiber.Ctx) error {
	return h.runTransition(c, h.useCase.OpenCheckIn)
}

type transitionFn func(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error)

func (h *Handler) runTransition(c fiber.Ctx, fn transitionFn) error {
	academyID := middleware.AcademyIDFromLocals(c)
	userID := middleware.UserIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	var actor *string
	if userID != "" {
		actor = &userID
	}
	event, err := fn(c.Context(), academyID, id, actor)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toEventResponse(event)))
}
