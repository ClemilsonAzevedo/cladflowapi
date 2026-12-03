package usecase

import (
	"context"
	stderrors "errors"
	"strings"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/ports"
	attendanceentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
)

const minTitleLength = 2

type EventUseCase struct {
	events       ports.EventRepository
	participants ports.EventParticipantRepository
	attendance   ports.AttendanceQueryRepository
	expander     RecurrenceExpander
	now          func() time.Time

	RecurrenceHorizon        time.Duration
	RecurrenceMaxPerTemplate int
}

func NewEvent(
	events ports.EventRepository,
	participants ports.EventParticipantRepository,
	attendance ports.AttendanceQueryRepository,
	expander RecurrenceExpander,
) *EventUseCase {
	return &EventUseCase{
		events:                   events,
		participants:             participants,
		attendance:               attendance,
		expander:                 expander,
		now:                      time.Now,
		RecurrenceHorizon:        8 * 7 * 24 * time.Hour,
		RecurrenceMaxPerTemplate: 200,
	}
}

type EventDetail struct {
	Event        entity.Event
	Participants []entity.EventParticipant
}

type ConflictWarning struct {
	Code             string
	ConflictingID    string
	ConflictingTitle string
	StartsAt         time.Time
	EndsAt           time.Time
}

type CreateEventResult struct {
	Event    *entity.Event
	Warnings []ConflictWarning
}

type UpdateEventResult struct {
	Event    *entity.Event
	Warnings []ConflictWarning
}

const (
	WarningLocationConflict   = "LOCATION_CONFLICT"
	WarningInstructorConflict = "INSTRUCTOR_CONFLICT"
)

type CreateEventInput struct {
	AcademyID               string
	LocationID              *string
	ResponsibleInstructorID *string
	Type                    entity.EventType
	Title                   string
	Description             *string
	Category                *string
	CategoryAccent          *string
	StartsAt                time.Time
	EndsAt                  time.Time
	Capacity                *int
	TrainingType            *string
	TrainingLevel           *string
	RecurrenceRule          *string
	RecurrenceLabel         *string
	RecurrenceDates         *string
	ExternalLocationName    *string
	ExternalLocationDetails *string
	CreatedBy               *string
}

type UpdateEventInput struct {
	LocationID              *string
	ResponsibleInstructorID *string
	Type                    *entity.EventType
	Title                   *string
	Description             *string
	Category                *string
	CategoryAccent          *string
	StartsAt                *time.Time
	EndsAt                  *time.Time
	Capacity                *int
	TrainingType            *string
	TrainingLevel           *string
	RecurrenceRule          *string
	RecurrenceLabel         *string
	RecurrenceDates         *string
	ExternalLocationName    *string
	ExternalLocationDetails *string
	UpdatedBy               *string
}

func (uc *EventUseCase) Create(ctx context.Context, in CreateEventInput) (*CreateEventResult, error) {
	if in.AcademyID == "" {
		return nil, agendaerrors.ErrInvalidInput
	}

	title := strings.TrimSpace(in.Title)
	if len(title) < minTitleLength {
		return nil, agendaerrors.ErrInvalidInput
	}

	if !isValidEventType(in.Type) {
		return nil, agendaerrors.ErrInvalidInput
	}

	if !in.EndsAt.After(in.StartsAt) {
		return nil, agendaerrors.ErrEndBeforeStart
	}

	if in.Capacity != nil && *in.Capacity <= 0 {
		return nil, agendaerrors.ErrInvalidInput
	}

	if !hasLocation(in.Type, in.LocationID, in.ExternalLocationName) {
		return nil, agendaerrors.ErrLocationRequired
	}
	if err := uc.validateEventReferences(ctx, in.AcademyID, in.LocationID, in.ResponsibleInstructorID); err != nil {
		return nil, err
	}

	event := &entity.Event{
		AcademyID:               in.AcademyID,
		LocationID:              in.LocationID,
		ResponsibleInstructorID: in.ResponsibleInstructorID,
		Type:                    in.Type,
		Status:                  entity.EventStatusDraft,
		Title:                   title,
		Description:             trimPtr(in.Description),
		Category:                trimPtr(in.Category),
		CategoryAccent:          trimPtr(in.CategoryAccent),
		StartsAt:                in.StartsAt,
		EndsAt:                  in.EndsAt,
		Capacity:                in.Capacity,
		TrainingType:            trimPtr(in.TrainingType),
		TrainingLevel:           trimPtr(in.TrainingLevel),
		RecurrenceRule:          trimPtr(in.RecurrenceRule),
		RecurrenceLabel:         trimPtr(in.RecurrenceLabel),
		RecurrenceDates:         trimPtr(in.RecurrenceDates),
		ExternalLocationName:    trimPtr(in.ExternalLocationName),
		ExternalLocationDetails: trimPtr(in.ExternalLocationDetails),
		CreatedBy:               in.CreatedBy,
		UpdatedBy:               in.CreatedBy,
	}

	warnings, err := uc.detectConflicts(ctx, ports.ConflictFilter{
		AcademyID:    event.AcademyID,
		StartsAt:     event.StartsAt,
		EndsAt:       event.EndsAt,
		LocationID:   event.LocationID,
		InstructorID: event.ResponsibleInstructorID,
	})
	if err != nil {
		return nil, agendaerrors.ErrUnavailable
	}

	if err := uc.events.Create(ctx, event); err != nil {
		return nil, agendaerrors.ErrUnavailable
	}

	if event.RecurrenceRule != nil || event.RecurrenceDates != nil {
		_ = uc.materializeNow(ctx, event)
	}

	return &CreateEventResult{Event: event, Warnings: warnings}, nil
}

func (uc *EventUseCase) materializeNow(ctx context.Context, tpl *entity.Event) error {
	now := uc.now()
	horizon := now.Add(uc.RecurrenceHorizon)

	occurrences, err := uc.expander.Expand(tpl.RecurrenceRule, tpl.RecurrenceDates, tpl.StartsAt, tpl.StartsAt, horizon)
	if err != nil {
		return err
	}

	existing, err := uc.events.FindOccurrenceTimes(ctx, tpl.ID)
	if err != nil {
		return err
	}

	duration := tpl.EndsAt.Sub(tpl.StartsAt)
	created := 0
	for _, occ := range occurrences {
		if _, ok := existing[occ.Unix()]; ok {
			continue
		}
		if created >= uc.RecurrenceMaxPerTemplate {
			break
		}
		child := buildRecurrenceChild(tpl, occ, duration)
		if err := uc.events.Create(ctx, child); err != nil {
			return err
		}
		created++
	}

	tpl.RecurrenceMaterializedUntil = &horizon
	return uc.events.Update(ctx, tpl)
}

func (uc *EventUseCase) Get(ctx context.Context, academyID, id string) (*EventDetail, error) {
	event, err := uc.findScoped(ctx, academyID, id)
	if err != nil {
		return nil, err
	}

	participants, err := uc.participants.ListByEvent(ctx, event.ID)
	if err != nil {
		return nil, agendaerrors.ErrUnavailable
	}

	return &EventDetail{Event: *event, Participants: participants}, nil
}

// findScoped carrega o evento e garante que pertence à academia indicada.
// Retorna ErrEventNotFound se não existir OU se for de outra academia
// (não vazamos a existência cross-tenant).
func (uc *EventUseCase) findScoped(ctx context.Context, academyID, id string) (*entity.Event, error) {
	if id == "" || academyID == "" {
		return nil, agendaerrors.ErrInvalidInput
	}
	event, err := uc.events.FindByID(ctx, id)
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

func (uc *EventUseCase) List(ctx context.Context, filter ports.ListEventsFilter) ([]entity.Event, error) {
	if filter.AcademyID == "" {
		return nil, agendaerrors.ErrInvalidInput
	}
	events, err := uc.events.List(ctx, filter)
	if err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	return events, nil
}

func (uc *EventUseCase) Update(ctx context.Context, academyID, id string, in UpdateEventInput) (*UpdateEventResult, error) {
	event, err := uc.findScoped(ctx, academyID, id)
	if err != nil {
		return nil, err
	}

	if event.Status == entity.EventStatusCancelled {
		return nil, agendaerrors.ErrInvalidStatusTransition
	}

	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if len(title) < minTitleLength {
			return nil, agendaerrors.ErrInvalidInput
		}
		event.Title = title
	}

	if in.Type != nil {
		if !isValidEventType(*in.Type) {
			return nil, agendaerrors.ErrInvalidInput
		}
		event.Type = *in.Type
	}

	startsAt := event.StartsAt
	endsAt := event.EndsAt
	if in.StartsAt != nil {
		startsAt = *in.StartsAt
	}
	if in.EndsAt != nil {
		endsAt = *in.EndsAt
	}
	if !endsAt.After(startsAt) {
		return nil, agendaerrors.ErrEndBeforeStart
	}
	event.StartsAt = startsAt
	event.EndsAt = endsAt

	if in.Capacity != nil {
		if *in.Capacity <= 0 {
			return nil, agendaerrors.ErrInvalidInput
		}
		event.Capacity = in.Capacity
	}

	if in.LocationID != nil {
		event.LocationID = in.LocationID
	}
	if in.ResponsibleInstructorID != nil {
		event.ResponsibleInstructorID = in.ResponsibleInstructorID
	}
	if in.Description != nil {
		event.Description = trimPtr(in.Description)
	}
	if in.Category != nil {
		event.Category = trimPtr(in.Category)
	}
	if in.CategoryAccent != nil {
		event.CategoryAccent = trimPtr(in.CategoryAccent)
	}
	if in.TrainingType != nil {
		event.TrainingType = trimPtr(in.TrainingType)
	}
	if in.TrainingLevel != nil {
		event.TrainingLevel = trimPtr(in.TrainingLevel)
	}
	if in.RecurrenceRule != nil {
		event.RecurrenceRule = trimPtr(in.RecurrenceRule)
	}
	if in.RecurrenceLabel != nil {
		event.RecurrenceLabel = trimPtr(in.RecurrenceLabel)
	}
	if in.RecurrenceDates != nil {
		event.RecurrenceDates = trimPtr(in.RecurrenceDates)
	}
	if in.ExternalLocationName != nil {
		event.ExternalLocationName = trimPtr(in.ExternalLocationName)
	}
	if in.ExternalLocationDetails != nil {
		event.ExternalLocationDetails = trimPtr(in.ExternalLocationDetails)
	}
	if in.UpdatedBy != nil {
		event.UpdatedBy = in.UpdatedBy
	}

	if !hasLocation(event.Type, event.LocationID, event.ExternalLocationName) {
		return nil, agendaerrors.ErrLocationRequired
	}
	if err := uc.validateEventReferences(ctx, academyID, event.LocationID, event.ResponsibleInstructorID); err != nil {
		return nil, err
	}

	excludeID := event.ID
	warnings, err := uc.detectConflicts(ctx, ports.ConflictFilter{
		AcademyID:    event.AcademyID,
		StartsAt:     event.StartsAt,
		EndsAt:       event.EndsAt,
		LocationID:   event.LocationID,
		InstructorID: event.ResponsibleInstructorID,
		ExcludeID:    &excludeID,
	})
	if err != nil {
		return nil, agendaerrors.ErrUnavailable
	}

	if err := uc.events.Update(ctx, event); err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	return &UpdateEventResult{Event: event, Warnings: warnings}, nil
}

func (uc *EventUseCase) validateEventReferences(ctx context.Context, academyID string, locationID, instructorID *string) error {
	if locationID != nil && strings.TrimSpace(*locationID) != "" {
		ok, err := uc.events.LocationBelongsToAcademy(ctx, academyID, strings.TrimSpace(*locationID))
		if err != nil {
			return agendaerrors.ErrUnavailable
		}
		if !ok {
			return agendaerrors.ErrInvalidInput
		}
	}

	if instructorID != nil && strings.TrimSpace(*instructorID) != "" {
		ok, err := uc.events.InstructorBelongsToAcademy(ctx, academyID, strings.TrimSpace(*instructorID))
		if err != nil {
			return agendaerrors.ErrUnavailable
		}
		if !ok {
			return agendaerrors.ErrInvalidInput
		}
	}

	return nil
}

func (uc *EventUseCase) detectConflicts(ctx context.Context, filter ports.ConflictFilter) ([]ConflictWarning, error) {
	if filter.LocationID == nil && filter.InstructorID == nil {
		return nil, nil
	}
	res, err := uc.events.FindConflicts(ctx, filter)
	if err != nil {
		return nil, err
	}
	warnings := make([]ConflictWarning, 0, len(res.LocationConflicts)+len(res.InstructorConflicts))
	for i := range res.LocationConflicts {
		c := &res.LocationConflicts[i]
		warnings = append(warnings, ConflictWarning{
			Code: WarningLocationConflict, ConflictingID: c.ID, ConflictingTitle: c.Title,
			StartsAt: c.StartsAt, EndsAt: c.EndsAt,
		})
	}
	for i := range res.InstructorConflicts {
		c := &res.InstructorConflicts[i]
		warnings = append(warnings, ConflictWarning{
			Code: WarningInstructorConflict, ConflictingID: c.ID, ConflictingTitle: c.Title,
			StartsAt: c.StartsAt, EndsAt: c.EndsAt,
		})
	}
	return warnings, nil
}

func (uc *EventUseCase) Delete(ctx context.Context, academyID, id string) error {
	if _, err := uc.findScoped(ctx, academyID, id); err != nil {
		return err
	}
	if err := uc.events.SoftDelete(ctx, id); err != nil {
		return agendaerrors.ErrUnavailable
	}
	return nil
}

func (uc *EventUseCase) Publish(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error) {
	return uc.transition(ctx, academyID, id, actor, func(e *entity.Event) error {
		if e.Status != entity.EventStatusDraft {
			return agendaerrors.ErrInvalidStatusTransition
		}
		now := uc.now()
		e.Status = entity.EventStatusScheduled
		e.PublishedAt = &now
		return nil
	})
}

func (uc *EventUseCase) Cancel(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error) {
	return uc.transition(ctx, academyID, id, actor, func(e *entity.Event) error {
		if e.Status == entity.EventStatusCancelled {
			return agendaerrors.ErrInvalidStatusTransition
		}
		now := uc.now()
		e.Status = entity.EventStatusCancelled
		e.CancelledAt = &now
		return nil
	})
}

func (uc *EventUseCase) Finalize(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error) {
	event, err := uc.findScoped(ctx, academyID, id)
	if err != nil {
		return nil, err
	}

	if event.Status != entity.EventStatusAwaitingConfirmation && event.Status != entity.EventStatusInProgress {
		return nil, agendaerrors.ErrInvalidStatusTransition
	}

	hasUnresolved, err := uc.attendance.HasUnresolvedForEvent(ctx, event.ID)
	if err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	if hasUnresolved {
		return nil, agendaerrors.ErrPendingAttendance
	}

	now := uc.now()
	event.Status = entity.EventStatusFinalized
	event.FinalizedAt = &now
	event.UpdatedBy = actor

	if err := uc.events.Update(ctx, event); err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	return event, nil
}

func (uc *EventUseCase) OpenCheckIn(ctx context.Context, academyID, id string, actor *string) (*entity.Event, error) {
	event, err := uc.findScoped(ctx, academyID, id)
	if err != nil {
		return nil, err
	}

	if event.Status != entity.EventStatusScheduled {
		return nil, agendaerrors.ErrInvalidStatusTransition
	}

	enrolled, err := uc.participants.ListByEvent(ctx, event.ID)
	if err != nil {
		return nil, agendaerrors.ErrUnavailable
	}

	now := uc.now()
	pending := buildPendingRecords(event.ID, enrolled, now)

	event.Status = entity.EventStatusOpenForCheckIn
	event.UpdatedBy = actor
	if err := uc.events.OpenCheckInExclusive(ctx, event, pending); err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	return event, nil
}

func (uc *EventUseCase) transition(
	ctx context.Context,
	academyID, id string,
	actor *string,
	mutate func(*entity.Event) error,
) (*entity.Event, error) {
	event, err := uc.findScoped(ctx, academyID, id)
	if err != nil {
		return nil, err
	}
	if err := mutate(event); err != nil {
		return nil, err
	}
	event.UpdatedBy = actor
	if err := uc.events.Update(ctx, event); err != nil {
		return nil, agendaerrors.ErrUnavailable
	}
	return event, nil
}

func isValidEventType(t entity.EventType) bool {
	switch t {
	case entity.EventTypeTraining,
		entity.EventTypeCompetition,
		entity.EventTypeSeminar,
		entity.EventTypeGraduationExam,
		entity.EventTypeGeneralEvent,
		entity.EventTypeBlock:
		return true
	}
	return false
}

func hasLocation(t entity.EventType, locationID *string, externalName *string) bool {
	if t == entity.EventTypeBlock {
		return true
	}
	if locationID != nil && *locationID != "" {
		return true
	}
	if externalName != nil && strings.TrimSpace(*externalName) != "" {
		return true
	}
	return false
}

func buildPendingRecords(eventID string, participants []entity.EventParticipant, now time.Time) []attendanceentity.AttendanceRecord {
	out := make([]attendanceentity.AttendanceRecord, 0, len(participants))
	for _, p := range participants {
		if p.EligibilityStatus != entity.EligibilityStatusEnrolled {
			continue
		}
		out = append(out, attendanceentity.AttendanceRecord{
			EventID:         eventID,
			AthleteID:       p.AthleteID,
			InstructorID:    p.InstructorID,
			Role:            participantRoleToAttendanceRole(p.Role),
			Status:          attendanceentity.RecordStatusPending,
			PendingMarkedAt: &now,
			Source:          attendanceentity.RecordSourceSystem,
		})
	}
	return out
}

func participantRoleToAttendanceRole(r entity.ParticipantRole) attendanceentity.RecordRole {
	switch r {
	case entity.ParticipantRoleProfessor:
		return attendanceentity.RecordRoleProfessor
	case entity.ParticipantRoleStaff:
		return attendanceentity.RecordRoleStaff
	default:
		return attendanceentity.RecordRoleAthlete
	}
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}
