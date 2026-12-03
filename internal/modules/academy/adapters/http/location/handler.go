package location

import (
	"context"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/usecase"
	"github.com/gofiber/fiber/v3"
)

type UseCase interface {
	Create(ctx context.Context, input usecase.CreateLocationInput) (*academyentity.Location, error)
	Get(ctx context.Context, academyID, id string) (*academyentity.Location, error)
	ListByAcademy(ctx context.Context, academyID string) ([]academyentity.Location, error)
	Update(ctx context.Context, academyID, id string, input usecase.UpdateLocationInput) (*academyentity.Location, error)
	Delete(ctx context.Context, academyID, id string) error
}

type Handler struct {
	useCase UseCase
}

func New(useCase UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Create(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)

	var req CreateLocationRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	in := toCreateLocationInput(req)
	in.AcademyID = academyID

	location, err := h.useCase.Create(c.Context(), in)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(wrap(toLocationResponse(location)))
}

func (h *Handler) Get(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	location, err := h.useCase.Get(c.Context(), academyID, id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(toLocationResponse(location)))
}

func (h *Handler) ListByAcademy(c fiber.Ctx) error {
	tenantID := middleware.AcademyIDFromLocals(c)
	pathID := c.Params("academyID")
	if pathID == "" {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}
	if pathID != tenantID {
		return errResponse(c, fiber.StatusNotFound, academyerrors.ErrAcademyNotFound)
	}

	locations, err := h.useCase.ListByAcademy(c.Context(), tenantID)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(toLocationsResponse(locations)))
}

func (h *Handler) ListForCurrentAcademy(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)

	locations, err := h.useCase.ListByAcademy(c.Context(), academyID)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(toLocationsResponse(locations)))
}

func (h *Handler) Update(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	var req UpdateLocationRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	location, err := h.useCase.Update(c.Context(), academyID, id, toUpdateLocationInput(req))
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(toLocationResponse(location)))
}

func (h *Handler) Delete(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	if err := h.useCase.Delete(c.Context(), academyID, id); err != nil {
		return handleError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
