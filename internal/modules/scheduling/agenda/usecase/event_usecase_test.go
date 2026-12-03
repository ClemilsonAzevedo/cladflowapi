package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/ports"
	attendanceentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
)

type eventRepoStub struct {
	store       map[string]*entity.Event
	nextID      int
	openPending []attendanceentity.AttendanceRecord
}

func newEventRepoStub() *eventRepoStub {
	return &eventRepoStub{store: map[string]*entity.Event{}, nextID: 1}
}

func (r *eventRepoStub) Create(_ context.Context, e *entity.Event) error {
	e.ID = fmt.Sprintf("%d", r.nextID)
	r.nextID++
	now := time.Now()
	e.CreatedAt = now
	e.UpdatedAt = now
	clone := *e
	r.store[e.ID] = &clone
	return nil
}

func (r *eventRepoStub) FindByID(_ context.Context, id string) (*entity.Event, error) {
	if e, ok := r.store[id]; ok {
		clone := *e
		return &clone, nil
	}
	return nil, agendaerrors.ErrEventNotFound
}

func (r *eventRepoStub) LocationBelongsToAcademy(_ context.Context, academyID, locationID string) (bool, error) {
	return academyID == "1" && (locationID == "10" || locationID == "20"), nil
}

func (r *eventRepoStub) InstructorBelongsToAcademy(_ context.Context, academyID, instructorID string) (bool, error) {
	return academyID == "1" && (instructorID == "99" || instructorID == "201" || instructorID == "202"), nil
}

func (r *eventRepoStub) AthleteBelongsToAcademy(_ context.Context, academyID, athleteID string) (bool, error) {
	return academyID == "1" && (athleteID == "101" || athleteID == "102"), nil
}

func (r *eventRepoStub) List(_ context.Context, filter ports.ListEventsFilter) ([]entity.Event, error) {
	var out []entity.Event
	for _, e := range r.store {
		if e.AcademyID != filter.AcademyID {
			continue
		}
		out = append(out, *e)
	}
	return out, nil
}

func (r *eventRepoStub) Update(_ context.Context, e *entity.Event) error {
	if _, ok := r.store[e.ID]; !ok {
		return agendaerrors.ErrEventNotFound
	}
	e.UpdatedAt = time.Now()
	clone := *e
	r.store[e.ID] = &clone
	return nil
}

func (r *eventRepoStub) OpenCheckInExclusive(_ context.Context, e *entity.Event, pending []attendanceentity.AttendanceRecord) error {
	r.openPending = append(r.openPending, pending...)
	for _, stored := range r.store {
		if stored.AcademyID == e.AcademyID && stored.ID != e.ID &&
			(stored.Status == entity.EventStatusOpenForCheckIn || stored.Status == entity.EventStatusInProgress) {
			stored.Status = entity.EventStatusAwaitingConfirmation
		}
	}
	if _, ok := r.store[e.ID]; !ok {
		return agendaerrors.ErrEventNotFound
	}
	e.UpdatedAt = time.Now()
	clone := *e
	r.store[e.ID] = &clone
	return nil
}

func (r *eventRepoStub) FindDueForCheckIn(_ context.Context, _ time.Duration, _ time.Time) ([]entity.Event, error) {
	return nil, nil
}

func (r *eventRepoStub) FindDueForConfirmation(_ context.Context, _ time.Time) ([]entity.Event, error) {
	return nil, nil
}

func (r *eventRepoStub) FindConflicts(_ context.Context, filter ports.ConflictFilter) (ports.ConflictResult, error) {
	var result ports.ConflictResult
	for _, e := range r.store {
		if e.AcademyID != filter.AcademyID {
			continue
		}
		if e.Status == entity.EventStatusCancelled {
			continue
		}
		if filter.ExcludeID != nil && e.ID == *filter.ExcludeID {
			continue
		}
		// overlap: starts_at < endsAt AND ends_at > startsAt
		if !(e.StartsAt.Before(filter.EndsAt) && e.EndsAt.After(filter.StartsAt)) {
			continue
		}
		if filter.LocationID != nil && e.LocationID != nil && *e.LocationID == *filter.LocationID {
			result.LocationConflicts = append(result.LocationConflicts, *e)
		}
		if filter.InstructorID != nil && e.ResponsibleInstructorID != nil && *e.ResponsibleInstructorID == *filter.InstructorID && e.Type != entity.EventTypeBlock {
			result.InstructorConflicts = append(result.InstructorConflicts, *e)
		}
	}
	return result, nil
}

func (r *eventRepoStub) FindRecurrenceTemplatesNeedingMaterialization(_ context.Context, _ ports.RecurrenceTemplateFilter) ([]entity.Event, error) {
	return nil, nil
}

func (r *eventRepoStub) FindOccurrenceTimes(_ context.Context, parentID string) (map[int64]struct{}, error) {
	out := map[int64]struct{}{}
	for _, e := range r.store {
		if e.RecurrenceParentID != nil && *e.RecurrenceParentID == parentID && e.RecurrenceOccurrenceAt != nil {
			out[e.RecurrenceOccurrenceAt.Unix()] = struct{}{}
		}
	}
	return out, nil
}

func (r *eventRepoStub) SoftDelete(_ context.Context, id string) error {
	if _, ok := r.store[id]; !ok {
		return agendaerrors.ErrEventNotFound
	}
	delete(r.store, id)
	return nil
}

type participantRepoStub struct {
	store  map[string]*entity.EventParticipant
	nextID int
}

func newParticipantRepoStub() *participantRepoStub {
	return &participantRepoStub{store: map[string]*entity.EventParticipant{}, nextID: 1}
}

func (r *participantRepoStub) Add(_ context.Context, p *entity.EventParticipant) error {
	p.ID = fmt.Sprintf("%d", r.nextID)
	r.nextID++
	clone := *p
	r.store[p.ID] = &clone
	return nil
}

func (r *participantRepoStub) BulkAdd(_ context.Context, ps []entity.EventParticipant) error {
	for i := range ps {
		ps[i].ID = fmt.Sprintf("%d", r.nextID)
		r.nextID++
		clone := ps[i]
		r.store[clone.ID] = &clone
	}
	return nil
}

func (r *participantRepoStub) FindByID(_ context.Context, id string) (*entity.EventParticipant, error) {
	if p, ok := r.store[id]; ok {
		clone := *p
		return &clone, nil
	}
	return nil, agendaerrors.ErrParticipantNotFound
}

func (r *participantRepoStub) ListByEvent(_ context.Context, eventID string) ([]entity.EventParticipant, error) {
	var out []entity.EventParticipant
	for _, p := range r.store {
		if p.EventID == eventID {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (r *participantRepoStub) Update(_ context.Context, p *entity.EventParticipant) error {
	clone := *p
	r.store[p.ID] = &clone
	return nil
}

func (r *participantRepoStub) Remove(_ context.Context, id string) error {
	if _, ok := r.store[id]; !ok {
		return agendaerrors.ErrParticipantNotFound
	}
	delete(r.store, id)
	return nil
}

func (r *participantRepoStub) CountByEligibility(_ context.Context, eventID string, status entity.EligibilityStatus) (int, error) {
	count := 0
	for _, p := range r.store {
		if p.EventID == eventID && p.EligibilityStatus == status {
			count++
		}
	}
	return count, nil
}

type attendanceQueryStub struct {
	hasUnresolved bool
	bulkCreated   []attendanceentity.AttendanceRecord
}

func (s *attendanceQueryStub) HasUnresolvedForEvent(_ context.Context, _ string) (bool, error) {
	return s.hasUnresolved, nil
}

func (s *attendanceQueryStub) BulkCreatePending(_ context.Context, records []attendanceentity.AttendanceRecord) error {
	s.bulkCreated = append(s.bulkCreated, records...)
	return nil
}

type noopExpander struct{}

func (noopExpander) Expand(_, _ *string, _, _, _ time.Time) ([]time.Time, error) {
	return nil, nil
}

func newSUT() (*EventUseCase, *eventRepoStub, *participantRepoStub, *attendanceQueryStub) {
	events := newEventRepoStub()
	participants := newParticipantRepoStub()
	attendance := &attendanceQueryStub{}
	uc := NewEvent(events, participants, attendance, noopExpander{})
	return uc, events, participants, attendance
}

func validCreateInput() CreateEventInput {
	locID := "10"
	return CreateEventInput{
		AcademyID:  "1",
		LocationID: &locID,
		Type:       entity.EventTypeTraining,
		Title:      "Treino fundamental",
		StartsAt:   time.Date(2026, 5, 1, 18, 0, 0, 0, time.UTC),
		EndsAt:     time.Date(2026, 5, 1, 19, 30, 0, 0, time.UTC),
	}
}

func mustCreate(t *testing.T, uc *EventUseCase, in CreateEventInput) *entity.Event {
	t.Helper()
	res, err := uc.Create(context.Background(), in)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	return res.Event
}

func TestCreateEvent_HappyPath(t *testing.T) {
	uc, _, _, _ := newSUT()
	res, err := uc.Create(context.Background(), validCreateInput())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res.Event.Status != entity.EventStatusDraft {
		t.Errorf("expected draft, got %s", res.Event.Status)
	}
	if res.Event.ID == "" {
		t.Errorf("expected id to be set")
	}
}

func TestCreateEvent_InvalidEndBeforeStart(t *testing.T) {
	uc, _, _, _ := newSUT()
	in := validCreateInput()
	in.EndsAt = in.StartsAt.Add(-time.Hour)
	_, err := uc.Create(context.Background(), in)
	if !errors.Is(err, agendaerrors.ErrEndBeforeStart) {
		t.Fatalf("expected ErrEndBeforeStart, got %v", err)
	}
}

func TestCreateEvent_LocationRequired(t *testing.T) {
	uc, _, _, _ := newSUT()
	in := validCreateInput()
	in.LocationID = nil
	_, err := uc.Create(context.Background(), in)
	if !errors.Is(err, agendaerrors.ErrLocationRequired) {
		t.Fatalf("expected ErrLocationRequired, got %v", err)
	}
}

func TestCreateEvent_BlockTypeAllowsNoLocation(t *testing.T) {
	uc, _, _, _ := newSUT()
	in := validCreateInput()
	in.LocationID = nil
	in.Type = entity.EventTypeBlock
	if _, err := uc.Create(context.Background(), in); err != nil {
		t.Fatalf("expected block to be created without location, got %v", err)
	}
}

func TestCreateEvent_InvalidType(t *testing.T) {
	uc, _, _, _ := newSUT()
	in := validCreateInput()
	in.Type = entity.EventType("nonsense")
	_, err := uc.Create(context.Background(), in)
	if !errors.Is(err, agendaerrors.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateEvent_TitleTooShort(t *testing.T) {
	uc, _, _, _ := newSUT()
	in := validCreateInput()
	in.Title = "x"
	_, err := uc.Create(context.Background(), in)
	if !errors.Is(err, agendaerrors.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestPublish_FromDraft(t *testing.T) {
	uc, _, _, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	got, err := uc.Publish(context.Background(), "1", event.ID, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Status != entity.EventStatusScheduled {
		t.Errorf("expected scheduled, got %s", got.Status)
	}
	if got.PublishedAt == nil {
		t.Errorf("expected published_at to be set")
	}
}

func TestPublish_RejectsNonDraft(t *testing.T) {
	uc, _, _, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	_, _ = uc.Publish(context.Background(), "1", event.ID, nil)
	_, err := uc.Publish(context.Background(), "1", event.ID, nil)
	if !errors.Is(err, agendaerrors.ErrInvalidStatusTransition) {
		t.Fatalf("expected ErrInvalidStatusTransition, got %v", err)
	}
}

func TestCancel_AnyNonFinalStatus(t *testing.T) {
	uc, _, _, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	got, err := uc.Cancel(context.Background(), "1", event.ID, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Status != entity.EventStatusCancelled {
		t.Errorf("expected cancelled, got %s", got.Status)
	}
}

func TestCancel_AllowsFinalized(t *testing.T) {
	uc, events, _, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	stored := events.store[event.ID]
	stored.Status = entity.EventStatusFinalized
	got, err := uc.Cancel(context.Background(), "1", event.ID, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Status != entity.EventStatusCancelled {
		t.Errorf("expected cancelled, got %s", got.Status)
	}
}

func TestFinalize_HappyPath(t *testing.T) {
	uc, events, _, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	stored := events.store[event.ID]
	stored.Status = entity.EventStatusAwaitingConfirmation
	got, err := uc.Finalize(context.Background(), "1", event.ID, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Status != entity.EventStatusFinalized {
		t.Errorf("expected finalized, got %s", got.Status)
	}
	if got.FinalizedAt == nil {
		t.Errorf("expected finalized_at to be set")
	}
}

func TestFinalize_BlocksOnPendingAttendance(t *testing.T) {
	uc, events, _, attendance := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	stored := events.store[event.ID]
	stored.Status = entity.EventStatusAwaitingConfirmation
	attendance.hasUnresolved = true
	_, err := uc.Finalize(context.Background(), "1", event.ID, nil)
	if !errors.Is(err, agendaerrors.ErrPendingAttendance) {
		t.Fatalf("expected ErrPendingAttendance, got %v", err)
	}
}

func TestFinalize_RejectsWrongStatus(t *testing.T) {
	uc, _, _, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	_, err := uc.Finalize(context.Background(), "1", event.ID, nil)
	if !errors.Is(err, agendaerrors.ErrInvalidStatusTransition) {
		t.Fatalf("expected ErrInvalidStatusTransition, got %v", err)
	}
}

func TestOpenCheckIn_CreatesPendingForEnrolled(t *testing.T) {
	uc, events, participants, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	stored := events.store[event.ID]
	stored.Status = entity.EventStatusScheduled

	athleteID := "101"
	otherID := "102"
	_ = participants.Add(context.Background(), &entity.EventParticipant{
		EventID:           event.ID,
		AthleteID:         &athleteID,
		Role:              entity.ParticipantRoleAthlete,
		EligibilityStatus: entity.EligibilityStatusEnrolled,
	})
	_ = participants.Add(context.Background(), &entity.EventParticipant{
		EventID:           event.ID,
		AthleteID:         &otherID,
		Role:              entity.ParticipantRoleAthlete,
		EligibilityStatus: entity.EligibilityStatusEligible,
	})

	got, err := uc.OpenCheckIn(context.Background(), "1", event.ID, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Status != entity.EventStatusOpenForCheckIn {
		t.Errorf("expected open_for_check_in, got %s", got.Status)
	}
	if len(events.openPending) != 1 {
		t.Errorf("expected 1 pending record (only enrolled), got %d", len(events.openPending))
	}
	if len(events.openPending) > 0 && events.openPending[0].Status != attendanceentity.RecordStatusPending {
		t.Errorf("expected pending status, got %s", events.openPending[0].Status)
	}
}

func TestOpenCheckIn_ClosesOtherOpenEventsInSameAcademy(t *testing.T) {
	uc, events, _, _ := newSUT()
	first := mustCreate(t, uc, validCreateInput())
	second := mustCreate(t, uc, validCreateInput())
	events.store[first.ID].Status = entity.EventStatusOpenForCheckIn
	events.store[second.ID].Status = entity.EventStatusScheduled

	got, err := uc.OpenCheckIn(context.Background(), "1", second.ID, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Status != entity.EventStatusOpenForCheckIn {
		t.Errorf("expected second open, got %s", got.Status)
	}
	if events.store[first.ID].Status != entity.EventStatusAwaitingConfirmation {
		t.Errorf("expected first awaiting_confirmation, got %s", events.store[first.ID].Status)
	}
}

func TestOpenCheckIn_RejectsNonScheduled(t *testing.T) {
	uc, _, _, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	_, err := uc.OpenCheckIn(context.Background(), "1", event.ID, nil)
	if !errors.Is(err, agendaerrors.ErrInvalidStatusTransition) {
		t.Fatalf("expected ErrInvalidStatusTransition, got %v", err)
	}
}

func TestUpdate_AllowsFinalized(t *testing.T) {
	uc, events, _, _ := newSUT()
	event := mustCreate(t, uc, validCreateInput())
	stored := events.store[event.ID]
	stored.Status = entity.EventStatusFinalized
	newTitle := "novo título"
	got, err := uc.Update(context.Background(), "1", event.ID, UpdateEventInput{Title: &newTitle})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Event.Title != newTitle {
		t.Errorf("expected title %q, got %q", newTitle, got.Event.Title)
	}
}

func TestDelete_NotFound(t *testing.T) {
	uc, _, _, _ := newSUT()
	err := uc.Delete(context.Background(), "1", "999")
	if !errors.Is(err, agendaerrors.ErrEventNotFound) {
		t.Fatalf("expected ErrEventNotFound, got %v", err)
	}
}
