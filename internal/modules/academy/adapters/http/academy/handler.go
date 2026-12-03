package academy

import (
	"context"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/usecase"
	"github.com/gofiber/fiber/v3"
)

type UseCase interface {
	Create(ctx context.Context, input usecase.CreateAcademyInput) (*academyentity.Academy, error)
	Get(ctx context.Context, id string) (*academyentity.Academy, error)
	Update(ctx context.Context, id string, input usecase.UpdateAcademyInput) (*academyentity.Academy, error)
}

type Handler struct {
	useCase UseCase
}

func New(useCase UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Create(c fiber.Ctx) error {
	var req CreateAcademyRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	academy, err := h.useCase.Create(c.Context(), toCreateAcademyInput(req))
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(wrap(toAcademyResponse(academy)))
}

func (h *Handler) Get(c fiber.Ctx) error {
	id := middleware.AcademyIDFromLocals(c)
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	academy, err := h.useCase.Get(c.Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(toAcademyResponse(academy)))
}

func (h *Handler) Update(c fiber.Ctx) error {
	id := middleware.AcademyIDFromLocals(c)
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	var req UpdateAcademyRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, academyerrors.ErrInvalidInput)
	}

	academy, err := h.useCase.Update(c.Context(), id, toUpdateAcademyInput(req))
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(toAcademyResponse(academy)))
}
