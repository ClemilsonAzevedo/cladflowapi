package agenda

import (
	"context"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/usecase"
	"github.com/gofiber/fiber/v3"
)

type ParticipantUseCase interface {
	Add(ctx context.Context, academyID string, in usecase.AddParticipantInput) (*entity.EventParticipant, error)
	ListByEvent(ctx context.Context, academyID, eventID string) ([]entity.EventParticipant, error)
	Update(ctx context.Context, academyID, id string, in usecase.UpdateParticipantInput) (*entity.EventParticipant, error)
	Remove(ctx context.Context, academyID, id string) error
}

type ParticipantsHandler struct {
	useCase ParticipantUseCase
}

func NewParticipants(useCase ParticipantUseCase) *ParticipantsHandler {
	return &ParticipantsHandler{useCase: useCase}
}

type AddParticipantRequest struct {
	AthleteID              *string `json:"athleteId,omitempty"`
	InstructorID           *string `json:"instructorId,omitempty"`
	Role                   string  `json:"role"`
	IsResponsibleProfessor bool    `json:"isResponsibleProfessor"`
	EligibilityStatus      string  `json:"eligibilityStatus"`
}

type UpdateParticipantRequest struct {
	EligibilityStatus      *string `json:"eligibilityStatus,omitempty"`
	IsResponsibleProfessor *bool   `json:"isResponsibleProfessor,omitempty"`
}

func (h *ParticipantsHandler) List(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	eventID := c.Params("id")
	if eventID == "" {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	ps, err := h.useCase.ListByEvent(c.Context(), academyID, eventID)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toParticipantsResponse(ps)))
}

func (h *ParticipantsHandler) Add(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	eventID := c.Params("id")
	if eventID == "" {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	var req AddParticipantRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	in := usecase.AddParticipantInput{
		EventID:                eventID,
		AthleteID:              req.AthleteID,
		InstructorID:           req.InstructorID,
		Role:                   entity.ParticipantRole(req.Role),
		IsResponsibleProfessor: req.IsResponsibleProfessor,
		EligibilityStatus:      entity.EligibilityStatus(req.EligibilityStatus),
	}
	p, err := h.useCase.Add(c.Context(), academyID, in)
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrap(toParticipantResponse(p)))
}

func (h *ParticipantsHandler) Update(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	pid := c.Params("participantID")
	if pid == "" {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	var req UpdateParticipantRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	in := usecase.UpdateParticipantInput{IsResponsibleProfessor: req.IsResponsibleProfessor}
	if req.EligibilityStatus != nil {
		s := entity.EligibilityStatus(*req.EligibilityStatus)
		in.EligibilityStatus = &s
	}
	p, err := h.useCase.Update(c.Context(), academyID, pid, in)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toParticipantResponse(p)))
}

func (h *ParticipantsHandler) Remove(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	pid := c.Params("participantID")
	if pid == "" {
		return errResponse(c, fiber.StatusBadRequest, agendaerrors.ErrInvalidInput)
	}
	if err := h.useCase.Remove(c.Context(), academyID, pid); err != nil {
		return handleError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
