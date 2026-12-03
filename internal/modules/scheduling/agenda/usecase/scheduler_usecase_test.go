package usecase

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/ports"
	attendanceentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
	attendanceports "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/ports"
)

type schedAttendanceRepo struct {
	store         map[string]*attendanceentity.AttendanceRecord
	nextID        int
	markedMissed  int
	markedEventID string
}

func newSchedAttendanceRepo() *schedAttendanceRepo {
	return &schedAttendanceRepo{store: map[string]*attendanceentity.AttendanceRecord{}, nextID: 1}
}

func (r *schedAttendanceRepo) Create(_ context.Context, rec *attendanceentity.AttendanceRecord) error {
	rec.ID = fmt.Sprintf("%d", r.nextID)
	r.nextID++
	clone := *rec
	r.store[rec.ID] = &clone
	return nil
}

func (r *schedAttendanceRepo) FindByID(_ context.Context, _ string) (*attendanceentity.AttendanceRecord, error) {
	return nil, nil
}

func (r *schedAttendanceRepo) FindActiveAthleteIDByUser(_ context.Context, _, _ string) (string, error) {
	return "", nil
}

func (r *schedAttendanceRepo) FindActiveInstructorIDByUser(_ context.Context, _, _ string) (string, error) {
	return "", nil
}

func (r *schedAttendanceRepo) FindByEventAndAthlete(_ context.Context, _, _ string) (*attendanceentity.AttendanceRecord, error) {
	return nil, nil
}

func (r *schedAttendanceRepo) FindByClientMutationID(_ context.Context, _ string, _ string) (*attendanceentity.AttendanceRecord, error) {
	return nil, nil
}

func (r *schedAttendanceRepo) Update(_ context.Context, _ *attendanceentity.AttendanceRecord) error {
	return nil
}

func (r *schedAttendanceRepo) ListByEvent(_ context.Context, _ string) ([]attendanceentity.AttendanceRecord, error) {
	return nil, nil
}

func (r *schedAttendanceRepo) FindByEventAndInstructor(_ context.Context, _, _ string) (*attendanceentity.AttendanceRecord, error) {
	return nil, nil
}

func (r *schedAttendanceRepo) ListByAthlete(_ context.Context, _, _ string) ([]attendanceentity.AttendanceRecord, error) {
	return nil, nil
}

func (r *schedAttendanceRepo) ListByInstructor(_ context.Context, _, _ string) ([]attendanceentity.AttendanceRecord, error) {
	return nil, nil
}

func (r *schedAttendanceRepo) ListQueue(_ context.Context, _ attendanceports.ListQueueFilter) ([]attendanceentity.AttendanceRecord, error) {
	return nil, nil
}

func (r *schedAttendanceRepo) MarkUnresolvedAsMissed(_ context.Context, eventID string, _ time.Time) (int, error) {
	count := 0
	for _, rec := range r.store {
		if rec.EventID == eventID && rec.Status == attendanceentity.RecordStatusPending {
			rec.Status = attendanceentity.RecordStatusMissed
			count++
		}
	}
	r.markedMissed = count
	r.markedEventID = eventID
	return count, nil
}

func (r *schedAttendanceRepo) EnsureResponsibleInstructorMissed(_ context.Context, eventID, instructorID string, at time.Time) (int, error) {
	for _, rec := range r.store {
		if rec.EventID == eventID && rec.InstructorID != nil && *rec.InstructorID == instructorID {
			return 0, nil
		}
	}
	_ = r.Create(context.Background(), &attendanceentity.AttendanceRecord{
		EventID: eventID, InstructorID: &instructorID, Role: attendanceentity.RecordRoleProfessor,
		Status: attendanceentity.RecordStatusMissed, Source: attendanceentity.RecordSourceSystem, PendingMarkedAt: &at,
	})
	return 1, nil
}

func (r *schedAttendanceRepo) SummaryForAthlete(_ context.Context, _, _ string, _, _ time.Time) (attendanceports.AthleteAttendanceSummary, error) {
	return attendanceports.AthleteAttendanceSummary{}, nil
}

type filteredEventRepo struct {
	*eventRepoStub
	dueCheckIn []entity.Event
	dueConfirm []entity.Event
	templates  []entity.Event
}

type expanderStub struct {
	occurrences []time.Time
}

func (s *expanderStub) Expand(_, _ *string, _, _, _ time.Time) ([]time.Time, error) {
	return s.occurrences, nil
}

func (r *filteredEventRepo) FindDueForCheckIn(_ context.Context, _ time.Duration, _ time.Time) ([]entity.Event, error) {
	return r.dueCheckIn, nil
}

func (r *filteredEventRepo) FindDueForConfirmation(_ context.Context, _ time.Time) ([]entity.Event, error) {
	return r.dueConfirm, nil
}

func (r *filteredEventRepo) FindRecurrenceTemplatesNeedingMaterialization(_ context.Context, _ ports.RecurrenceTemplateFilter) ([]entity.Event, error) {
	return r.templates, nil
}

func TestSweep_OpensCheckInForDueScheduledEvents(t *testing.T) {
	events := newEventRepoStub()
	now := time.Date(2026, 5, 1, 17, 50, 0, 0, time.UTC)
	locID := "10"
	scheduled := &entity.Event{
		AcademyID: "1", LocationID: &locID, Type: entity.EventTypeTraining,
		Status:   entity.EventStatusScheduled,
		Title:    "treino",
		StartsAt: now.Add(15 * time.Minute),
		EndsAt:   now.Add(75 * time.Minute),
	}
	_ = events.Create(context.Background(), scheduled)
	wrapped := &filteredEventRepo{eventRepoStub: events, dueCheckIn: []entity.Event{*scheduled}}

	participants := newParticipantRepoStub()
	athleteID := "101"
	_ = participants.Add(context.Background(), &entity.EventParticipant{
		EventID: scheduled.ID, AthleteID: &athleteID,
		Role: entity.ParticipantRoleAthlete, EligibilityStatus: entity.EligibilityStatusEnrolled,
	})

	attendance := newSchedAttendanceRepo()
	bulkAttendance := &attendanceQueryStub{}

	uc := NewScheduler(wrapped, participants, attendance, bulkAttendance, &expanderStub{})
	uc.now = func() time.Time { return now }

	result, err := uc.Sweep(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Opened != 1 {
		t.Errorf("expected 1 opened, got %d", result.Opened)
	}
	if events.store[scheduled.ID].Status != entity.EventStatusOpenForCheckIn {
		t.Errorf("expected event to be open_for_check_in, got %s", events.store[scheduled.ID].Status)
	}
	if len(events.openPending) != 1 {
		t.Errorf("expected 1 pending record created, got %d", len(events.openPending))
	}
}

func TestSweep_OpensOnlyNearestDueEventPerAcademy(t *testing.T) {
	events := newEventRepoStub()
	now := time.Date(2026, 5, 1, 17, 50, 0, 0, time.UTC)
	locID := "10"
	nearest := &entity.Event{
		AcademyID: "1", LocationID: &locID, Type: entity.EventTypeTraining,
		Status:   entity.EventStatusScheduled,
		Title:    "treino mais proximo",
		StartsAt: now.Add(10 * time.Minute),
		EndsAt:   now.Add(70 * time.Minute),
	}
	later := &entity.Event{
		AcademyID: "1", LocationID: &locID, Type: entity.EventTypeTraining,
		Status:   entity.EventStatusScheduled,
		Title:    "treino seguinte",
		StartsAt: now.Add(25 * time.Minute),
		EndsAt:   now.Add(85 * time.Minute),
	}
	_ = events.Create(context.Background(), later)
	_ = events.Create(context.Background(), nearest)
	wrapped := &filteredEventRepo{eventRepoStub: events, dueCheckIn: []entity.Event{*later, *nearest}}

	uc := NewScheduler(wrapped, newParticipantRepoStub(), newSchedAttendanceRepo(), &attendanceQueryStub{}, &expanderStub{})
	uc.now = func() time.Time { return now }

	result, err := uc.Sweep(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Opened != 1 {
		t.Fatalf("expected 1 opened, got %d", result.Opened)
	}
	if events.store[nearest.ID].Status != entity.EventStatusOpenForCheckIn {
		t.Errorf("expected nearest open, got %s", events.store[nearest.ID].Status)
	}
	if events.store[later.ID].Status != entity.EventStatusScheduled {
		t.Errorf("expected later scheduled, got %s", events.store[later.ID].Status)
	}
}

func TestSweep_MovesToAwaitingConfirmationAfterEnd(t *testing.T) {
	events := newEventRepoStub()
	now := time.Date(2026, 5, 1, 19, 35, 0, 0, time.UTC)
	locID := "10"
	open := &entity.Event{
		AcademyID: "1", LocationID: &locID, Type: entity.EventTypeTraining,
		Status:   entity.EventStatusOpenForCheckIn,
		Title:    "treino",
		StartsAt: now.Add(-95 * time.Minute),
		EndsAt:   now.Add(-5 * time.Minute),
	}
	_ = events.Create(context.Background(), open)
	wrapped := &filteredEventRepo{eventRepoStub: events, dueConfirm: []entity.Event{*open}}

	participants := newParticipantRepoStub()
	attendance := newSchedAttendanceRepo()
	athleteID := "101"
	_ = attendance.Create(context.Background(), &attendanceentity.AttendanceRecord{
		EventID: open.ID, AthleteID: &athleteID,
		Role: attendanceentity.RecordRoleAthlete, Status: attendanceentity.RecordStatusPending,
	})

	bulkAttendance := &attendanceQueryStub{}
	uc := NewScheduler(wrapped, participants, attendance, bulkAttendance, &expanderStub{})
	uc.now = func() time.Time { return now }

	result, err := uc.Sweep(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.AwaitingConfirmation != 1 {
		t.Errorf("expected 1 awaiting, got %d", result.AwaitingConfirmation)
	}
	if events.store[open.ID].Status != entity.EventStatusAwaitingConfirmation {
		t.Errorf("expected awaiting_confirmation, got %s", events.store[open.ID].Status)
	}
	if result.AutoMissedRecords != 0 {
		t.Errorf("expected 0 missed (still within grace), got %d", result.AutoMissedRecords)
	}
}

func TestSweep_AutoMissedAfterGracePeriod(t *testing.T) {
	events := newEventRepoStub()
	now := time.Date(2026, 5, 1, 22, 0, 0, 0, time.UTC)
	locID := "10"
	open := &entity.Event{
		AcademyID: "1", LocationID: &locID, Type: entity.EventTypeTraining,
		Status:   entity.EventStatusOpenForCheckIn,
		Title:    "treino",
		StartsAt: now.Add(-200 * time.Minute),
		EndsAt:   now.Add(-150 * time.Minute),
	}
	_ = events.Create(context.Background(), open)
	wrapped := &filteredEventRepo{eventRepoStub: events, dueConfirm: []entity.Event{*open}}

	participants := newParticipantRepoStub()
	attendance := newSchedAttendanceRepo()
	athleteID := "101"
	_ = attendance.Create(context.Background(), &attendanceentity.AttendanceRecord{
		EventID: open.ID, AthleteID: &athleteID,
		Role: attendanceentity.RecordRoleAthlete, Status: attendanceentity.RecordStatusPending,
	})

	uc := NewScheduler(wrapped, participants, attendance, &attendanceQueryStub{}, &expanderStub{})
	uc.now = func() time.Time { return now }

	result, err := uc.Sweep(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.AutoMissedRecords != 1 {
		t.Errorf("expected 1 missed, got %d", result.AutoMissedRecords)
	}
	if events.store[open.ID].Status != entity.EventStatusAwaitingConfirmation {
		t.Errorf("expected awaiting_confirmation, got %s", events.store[open.ID].Status)
	}
}
