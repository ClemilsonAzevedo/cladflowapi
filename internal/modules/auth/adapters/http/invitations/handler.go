package invitations

import (
	"context"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/usecase"
	"github.com/gofiber/fiber/v3"
)

type UseCase interface {
	CreateInvitation(ctx context.Context, in usecase.CreateInvitationInput) (*usecase.InvitationResult, error)
	ListInvitations(ctx context.Context, academyID, userID string, status string) ([]authentity.UserInvitation, error)
	ResendInvitation(ctx context.Context, academyID, userID, invitationID string) (*usecase.InvitationResult, error)
	RevokeInvitation(ctx context.Context, academyID, userID, invitationID string) (*usecase.InvitationResult, error)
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

	var req CreateInvitationRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}

	input, err := toCreateInvitationInput(req, academyID, userID)
	if err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}

	result, err := h.useCase.CreateInvitation(c.Context(), input)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(wrap(toInvitationResponse(result.Invitation)))
}

func (h *Handler) List(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	userID := middleware.UserIDFromLocals(c)
	status := c.Query("status")

	invitations, err := h.useCase.ListInvitations(c.Context(), academyID, userID, status)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toListResponse(invitations)))
}

func (h *Handler) Resend(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	userID := middleware.UserIDFromLocals(c)
	invitationID := c.Params("id")
	if invitationID == "" {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}

	result, err := h.useCase.ResendInvitation(c.Context(), academyID, userID, invitationID)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toInvitationResponse(result.Invitation)))
}

func (h *Handler) Revoke(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	userID := middleware.UserIDFromLocals(c)
	invitationID := c.Params("id")
	if invitationID == "" {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}

	result, err := h.useCase.RevokeInvitation(c.Context(), academyID, userID, invitationID)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toInvitationResponse(result.Invitation)))
}
