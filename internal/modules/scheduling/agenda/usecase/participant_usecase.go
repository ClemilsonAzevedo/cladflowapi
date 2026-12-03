package usecase

import (
	"context"
	stderrors "errors"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/ports"
)

type ParticipantUseCase struct {
	events       ports.EventRepository
	participants ports.EventParticipantRepository
}

func NewParticipant(
	events ports.EventRepository,
	participants ports.EventParticipantRepository,
) *ParticipantUseCase {
	return &ParticipantUseCase{events: events, participants: participants}
}

type AddParticipantInput struct {
	EventID                string
	AthleteID              *string
	InstructorID           *string
	Role                   entity.ParticipantRole
	IsResponsibleProfessor bool
	EligibilityStatus      entity.EligibilityStatus
}

type UpdateParticipantInput struct {
	EligibilityStatus      *entity.EligibilityStatus
	IsResponsibleProfessor *bool
}

// findEventScoped carrega o evento e verifica que pertence à academia.
// Retorna ErrEventNotFound se o evento for de outra academia.
func (uc *ParticipantUseCase) findEventScoped(ctx context.Context, academyID, eventID string) (*entity.Event, error) {
	if eventID == "" || academyID == "" {
		return nil, agendaerrors.ErrInvalidInput
	}
	event, err := uc.events.FindByID(ctx, eventID)
	if err != nil {
		if stderrors.Is(err, agendaerrors.ErrEventNotFound) {
			return nil, err
		}
		return nil, agendaerrors.ErrUnavailable
	}
	if event.AcademyID != academyID {
		return nil, agendaerrors.ErrEventNotFound
	}
	return event, nil
}

// findParticipantScoped carrega o participante e verifica que o evento pai
// pertence à academia indicada.
func (uc *ParticipantUseCase) findParticipantScoped(ctx context.Context, academyID, id string) (*entity.EventParticipant, error) {
	if id == "" || academyID == "" {
		return nil, agendaerrors.ErrInvalidInput
	}
	p, err := uc.participants.FindByID(ctx, id)
	if err != nil {
		if stderrors.Is(err, agendaerrors.ErrParticipantNotFound) {
			return nil, err
		}
		return nil, agendaerrors.ErrUnavailable
	}
	event, err := uc.events.FindByID(ctx, p.EventID)
	if err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	if event.AcademyID != academyID {
		return nil, agendaerrors.ErrParticipantNotFound
	}
	return p, nil
}

func (uc *ParticipantUseCase) Add(ctx context.Context, academyID string, in AddParticipantInput) (*entity.EventParticipant, error) {
	if !isValidRole(in.Role) {
		return nil, agendaerrors.ErrInvalidInput
	}
	if !isValidEligibility(in.EligibilityStatus) {
		return nil, agendaerrors.ErrInvalidInput
	}
	if in.Role == entity.ParticipantRoleAthlete && in.AthleteID == nil {
		return nil, agendaerrors.ErrInvalidInput
	}
	if in.Role == entity.ParticipantRoleProfessor && in.InstructorID == nil {
		return nil, agendaerrors.ErrInvalidInput
	}

	event, err := uc.findEventScoped(ctx, academyID, in.EventID)
	if err != nil {
		return nil, err
	}
	if err := uc.validateParticipantReference(ctx, academyID, in); err != nil {
		return nil, err
	}

	if in.EligibilityStatus == entity.EligibilityStatusEnrolled && event.Capacity != nil {
		count, err := uc.participants.CountByEligibility(ctx, event.ID, entity.EligibilityStatusEnrolled)
		if err != nil {
			return nil, agendaerrors.ErrUnavailable
		}
		if count >= *event.Capacity {
			return nil, agendaerrors.ErrCapacityExceeded
		}
	}

	p := &entity.EventParticipant{
		EventID:                in.EventID,
		AthleteID:              in.AthleteID,
		InstructorID:           in.InstructorID,
		Role:                   in.Role,
		IsResponsibleProfessor: in.IsResponsibleProfessor,
		EligibilityStatus:      in.EligibilityStatus,
	}
	if err := uc.participants.Add(ctx, p); err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	return p, nil
}

func (uc *ParticipantUseCase) ListByEvent(ctx context.Context, academyID, eventID string) ([]entity.EventParticipant, error) {
	if _, err := uc.findEventScoped(ctx, academyID, eventID); err != nil {
		return nil, err
	}
	ps, err := uc.participants.ListByEvent(ctx, eventID)
	if err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	return ps, nil
}

func (uc *ParticipantUseCase) Update(ctx context.Context, academyID, id string, in UpdateParticipantInput) (*entity.EventParticipant, error) {
	p, err := uc.findParticipantScoped(ctx, academyID, id)
	if err != nil {
		return nil, err
	}

	if in.EligibilityStatus != nil {
		if !isValidEligibility(*in.EligibilityStatus) {
			return nil, agendaerrors.ErrInvalidInput
		}
		if *in.EligibilityStatus == entity.EligibilityStatusEnrolled && p.EligibilityStatus != entity.EligibilityStatusEnrolled {
			event, err := uc.events.FindByID(ctx, p.EventID)
			if err != nil {
				return nil, agendaerrors.ErrUnavailable
			}
			if event.Capacity != nil {
				count, err := uc.participants.CountByEligibility(ctx, event.ID, entity.EligibilityStatusEnrolled)
				if err != nil {
					return nil, agendaerrors.ErrUnavailable
				}
				if count >= *event.Capacity {
					return nil, agendaerrors.ErrCapacityExceeded
				}
			}
		}
		p.EligibilityStatus = *in.EligibilityStatus
	}
	if in.IsResponsibleProfessor != nil {
		p.IsResponsibleProfessor = *in.IsResponsibleProfessor
	}

	if err := uc.participants.Update(ctx, p); err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	return p, nil
}

func (uc *ParticipantUseCase) Remove(ctx context.Context, academyID, id string) error {
	if _, err := uc.findParticipantScoped(ctx, academyID, id); err != nil {
		return err
	}
	if err := uc.participants.Remove(ctx, id); err != nil {
		if stderrors.Is(err, agendaerrors.ErrParticipantNotFound) {
			return err
		}
		return agendaerrors.ErrUnavailable
	}
	return nil
}

func isValidRole(r entity.ParticipantRole) bool {
	switch r {
	case entity.ParticipantRoleAthlete, entity.ParticipantRoleProfessor:
		return true
	}
	return false
}

func (uc *ParticipantUseCase) validateParticipantReference(ctx context.Context, academyID string, in AddParticipantInput) error {
	switch in.Role {
	case entity.ParticipantRoleAthlete:
		if in.AthleteID == nil || *in.AthleteID == "" {
			return agendaerrors.ErrInvalidInput
		}
		ok, err := uc.events.AthleteBelongsToAcademy(ctx, academyID, *in.AthleteID)
		if err != nil {
			return agendaerrors.ErrUnavailable
		}
		if !ok {
			return agendaerrors.ErrInvalidInput
		}
	case entity.ParticipantRoleProfessor:
		if in.InstructorID == nil || *in.InstructorID == "" {
			return agendaerrors.ErrInvalidInput
		}
		ok, err := uc.events.InstructorBelongsToAcademy(ctx, academyID, *in.InstructorID)
		if err != nil {
			return agendaerrors.ErrUnavailable
		}
		if !ok {
			return agendaerrors.ErrInvalidInput
		}
	default:
		return agendaerrors.ErrInvalidInput
	}
	return nil
}

func isValidEligibility(s entity.EligibilityStatus) bool {
	switch s {
	case entity.EligibilityStatusEligible,
		entity.EligibilityStatusInvited,
		entity.EligibilityStatusEnrolled,
		entity.EligibilityStatusRemoved:
		return true
	}
	return false
}
