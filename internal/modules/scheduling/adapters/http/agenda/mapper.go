package agenda

import (
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/usecase"
)

const timeFormat = time.RFC3339

func parseTime(s string) (time.Time, error) {
	return time.Parse(timeFormat, s)
}

func toCreateInput(req CreateEventRequest) (usecase.CreateEventInput, error) {
	startsAt, err := parseTime(req.StartsAt)
	if err != nil {
		return usecase.CreateEventInput{}, err
	}
	endsAt, err := parseTime(req.EndsAt)
	if err != nil {
		return usecase.CreateEventInput{}, err
	}
	return usecase.CreateEventInput{
		// AcademyID é preenchido pelo handler a partir do token.
		LocationID:              req.LocationID,
		ResponsibleInstructorID: req.ResponsibleInstructorID,
		Type:                    entity.EventType(req.Type),
		Title:                   req.Title,
		Description:             req.Description,
		Category:                req.Category,
		CategoryAccent:          req.CategoryAccent,
		StartsAt:                startsAt,
		EndsAt:                  endsAt,
		Capacity:                req.Capacity,
		TrainingType:            req.TrainingType,
		TrainingLevel:           req.TrainingLevel,
		RecurrenceRule:          req.RecurrenceRule,
		RecurrenceLabel:         req.RecurrenceLabel,
		RecurrenceDates:         req.RecurrenceDates,
		ExternalLocationName:    req.ExternalLocationName,
		ExternalLocationDetails: req.ExternalLocationDetails,
		CreatedBy:               req.CreatedBy,
	}, nil
}

func wrapWithWarnings(data any, warnings []usecase.ConflictWarning) envelopeWithWarnings {
	out := make([]warningPayload, 0, len(warnings))
	for _, w := range warnings {
		out = append(out, warningPayload{
			Code:             w.Code,
			ConflictingId:    w.ConflictingID,
			ConflictingTitle: w.ConflictingTitle,
			StartsAt:         w.StartsAt.Format(timeFormat),
			EndsAt:           w.EndsAt.Format(timeFormat),
		})
	}
	return envelopeWithWarnings{Data: data, Warnings: out}
}

func toUpdateInput(req UpdateEventRequest) (usecase.UpdateEventInput, error) {
	in := usecase.UpdateEventInput{
		LocationID:              req.LocationID,
		ResponsibleInstructorID: req.ResponsibleInstructorID,
		Title:                   req.Title,
		Description:             req.Description,
		Category:                req.Category,
		CategoryAccent:          req.CategoryAccent,
		Capacity:                req.Capacity,
		TrainingType:            req.TrainingType,
		TrainingLevel:           req.TrainingLevel,
		RecurrenceRule:          req.RecurrenceRule,
		RecurrenceLabel:         req.RecurrenceLabel,
		RecurrenceDates:         req.RecurrenceDates,
		ExternalLocationName:    req.ExternalLocationName,
		ExternalLocationDetails: req.ExternalLocationDetails,
		UpdatedBy:               req.UpdatedBy,
	}
	if req.Type != nil {
		t := entity.EventType(*req.Type)
		in.Type = &t
	}
	if req.StartsAt != nil {
		t, err := parseTime(*req.StartsAt)
		if err != nil {
			return usecase.UpdateEventInput{}, err
		}
		in.StartsAt = &t
	}
	if req.EndsAt != nil {
		t, err := parseTime(*req.EndsAt)
		if err != nil {
			return usecase.UpdateEventInput{}, err
		}
		in.EndsAt = &t
	}
	return in, nil
}

func toEventResponse(e *entity.Event) eventResponse {
	resp := eventResponse{
		ID:                      e.ID,
		AcademyID:               e.AcademyID,
		LocationID:              e.LocationID,
		ResponsibleInstructorID: e.ResponsibleInstructorID,
		Type:                    string(e.Type),
		Status:                  string(e.Status),
		Title:                   e.Title,
		Description:             e.Description,
		Category:                e.Category,
		CategoryAccent:          e.CategoryAccent,
		StartsAt:                e.StartsAt.Format(timeFormat),
		EndsAt:                  e.EndsAt.Format(timeFormat),
		Capacity:                e.Capacity,
		TrainingType:            e.TrainingType,
		TrainingLevel:           e.TrainingLevel,
		RecurrenceRule:          e.RecurrenceRule,
		RecurrenceLabel:         e.RecurrenceLabel,
		RecurrenceDates:         e.RecurrenceDates,
		RecurrenceParentID:      e.RecurrenceParentID,
		IsRecurrenceException:   e.IsRecurrenceException,
		ExternalLocationName:    e.ExternalLocationName,
		ExternalLocationDetails: e.ExternalLocationDetails,
		CreatedAt:               e.CreatedAt.Format(timeFormat),
		UpdatedAt:               e.UpdatedAt.Format(timeFormat),
	}
	if e.RecurrenceOccurrenceAt != nil {
		s := e.RecurrenceOccurrenceAt.Format(timeFormat)
		resp.RecurrenceOccurrenceAt = &s
	}
	if e.PublishedAt != nil {
		s := e.PublishedAt.Format(timeFormat)
		resp.PublishedAt = &s
	}
	if e.CancelledAt != nil {
		s := e.CancelledAt.Format(timeFormat)
		resp.CancelledAt = &s
	}
	if e.FinalizedAt != nil {
		s := e.FinalizedAt.Format(timeFormat)
		resp.FinalizedAt = &s
	}
	return resp
}

func toEventsResponse(items []entity.Event) []eventResponse {
	out := make([]eventResponse, 0, len(items))
	for i := range items {
		out = append(out, toEventResponse(&items[i]))
	}
	return out
}

func toParticipantResponse(p *entity.EventParticipant) participantResponse {
	return participantResponse{
		ID:                     p.ID,
		EventID:                p.EventID,
		AthleteID:              p.AthleteID,
		InstructorID:           p.InstructorID,
		Role:                   string(p.Role),
		IsResponsibleProfessor: p.IsResponsibleProfessor,
		EligibilityStatus:      string(p.EligibilityStatus),
		CreatedAt:              p.CreatedAt.Format(timeFormat),
		UpdatedAt:              p.UpdatedAt.Format(timeFormat),
	}
}

func toParticipantsResponse(items []entity.EventParticipant) []participantResponse {
	out := make([]participantResponse, 0, len(items))
	for i := range items {
		out = append(out, toParticipantResponse(&items[i]))
	}
	return out
}

func toEventDetailResponse(detail *usecase.EventDetail) eventDetailResponse {
	return eventDetailResponse{
		Event:        toEventResponse(&detail.Event),
		Participants: toParticipantsResponse(detail.Participants),
	}
}
