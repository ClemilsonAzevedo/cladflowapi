package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	agendaentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
	attendanceerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/ports"
)

type recordRepoStub struct {
	store              map[string]*entity.AttendanceRecord
	byMutaton          map[string]string
	athleteIDByUser    map[string]string
	instructorIDByUser map[string]string
	nextID             int
}

func newRecordRepoStub() *recordRepoStub {
	return &recordRepoStub{
		store:              map[string]*entity.AttendanceRecord{},
		byMutaton:          map[string]string{},
		athleteIDByUser:    map[string]string{"user-athlete": "101"},
		instructorIDByUser: map[string]string{"user-professor": "201"},
		nextID:             1,
	}
}

func (r *recordRepoStub) Create(_ context.Context, rec *entity.AttendanceRecord) error {
	rec.ID = fmt.Sprintf("%d", r.nextID)
	r.nextID++
	now := time.Now()
	rec.CreatedAt = now
	rec.UpdatedAt = now
	clone := *rec
	r.store[rec.ID] = &clone
	if rec.ClientMutationID != nil {
		r.byMutaton[mutKey(rec.EventID, *rec.ClientMutationID)] = rec.ID
	}
	return nil
}

func (r *recordRepoStub) FindByID(_ context.Context, id string) (*entity.AttendanceRecord, error) {
	if rec, ok := r.store[id]; ok {
		clone := *rec
		return &clone, nil
	}
	return nil, attendanceerrors.ErrRecordNotFound
}

func (r *recordRepoStub) FindActiveAthleteIDByUser(_ context.Context, _, userID string) (string, error) {
	id := r.athleteIDByUser[userID]
	if id == "" {
		return "", attendanceerrors.ErrRecordNotFound
	}
	return id, nil
}

func (r *recordRepoStub) FindActiveInstructorIDByUser(_ context.Context, _, userID string) (string, error) {
	id := r.instructorIDByUser[userID]
	if id == "" {
		return "", attendanceerrors.ErrRecordNotFound
	}
	return id, nil
}

func (r *recordRepoStub) FindByEventAndAthlete(_ context.Context, eventID, athleteID string) (*entity.AttendanceRecord, error) {
	for _, rec := range r.store {
		if rec.EventID == eventID && rec.AthleteID != nil && *rec.AthleteID == athleteID {
			clone := *rec
			return &clone, nil
		}
	}
	return nil, attendanceerrors.ErrRecordNotFound
}

func (r *recordRepoStub) FindByEventAndInstructor(_ context.Context, eventID, instructorID string) (*entity.AttendanceRecord, error) {
	for _, rec := range r.store {
		if rec.EventID == eventID && rec.InstructorID != nil && *rec.InstructorID == instructorID {
			clone := *rec
			return &clone, nil
		}
	}
	return nil, attendanceerrors.ErrRecordNotFound
}

func (r *recordRepoStub) FindByClientMutationID(_ context.Context, eventID string, mut string) (*entity.AttendanceRecord, error) {
	id, ok := r.byMutaton[mutKey(eventID, mut)]
	if !ok {
		return nil, attendanceerrors.ErrRecordNotFound
	}
	clone := *r.store[id]
	return &clone, nil
}

func (r *recordRepoStub) Update(_ context.Context, rec *entity.AttendanceRecord) error {
	if _, ok := r.store[rec.ID]; !ok {
		return attendanceerrors.ErrRecordNotFound
	}
	rec.UpdatedAt = time.Now()
	clone := *rec
	r.store[rec.ID] = &clone
	return nil
}

func (r *recordRepoStub) ListByEvent(_ context.Context, eventID string) ([]entity.AttendanceRecord, error) {
	var out []entity.AttendanceRecord
	for _, rec := range r.store {
		if rec.EventID == eventID {
			out = append(out, *rec)
		}
	}
	return out, nil
}

func (r *recordRepoStub) ListByAthlete(_ context.Context, _, athleteID string) ([]entity.AttendanceRecord, error) {
	var out []entity.AttendanceRecord
	for _, rec := range r.store {
		if rec.AthleteID != nil && *rec.AthleteID == athleteID {
			out = append(out, *rec)
		}
	}
	return out, nil
}

func (r *recordRepoStub) ListByInstructor(_ context.Context, _, instructorID string) ([]entity.AttendanceRecord, error) {
	var out []entity.AttendanceRecord
	for _, rec := range r.store {
		if rec.InstructorID != nil && *rec.InstructorID == instructorID {
			out = append(out, *rec)
		}
	}
	return out, nil
}

func (r *recordRepoStub) ListQueue(_ context.Context, _ ports.ListQueueFilter) ([]entity.AttendanceRecord, error) {
	out := make([]entity.AttendanceRecord, 0, len(r.store))
	for _, rec := range r.store {
		out = append(out, *rec)
	}
	return out, nil
}

func (r *recordRepoStub) MarkUnresolvedAsMissed(_ context.Context, eventID string, at time.Time) (int, error) {
	count := 0
	for _, rec := range r.store {
		if rec.EventID == eventID && rec.Status == entity.RecordStatusPending {
			rec.Status = entity.RecordStatusMissed
			rec.UpdatedAt = at
			count++
		}
	}
	return count, nil
}

func (r *recordRepoStub) EnsureResponsibleInstructorMissed(_ context.Context, eventID, instructorID string, at time.Time) (int, error) {
	for _, rec := range r.store {
		if rec.EventID == eventID && rec.InstructorID != nil && *rec.InstructorID == instructorID {
			return 0, nil
		}
	}
	if err := r.Create(context.Background(), &entity.AttendanceRecord{
		EventID: eventID, InstructorID: &instructorID, Role: entity.RecordRoleProfessor,
		Status: entity.RecordStatusMissed, Source: entity.RecordSourceSystem, PendingMarkedAt: &at,
	}); err != nil {
		return 0, err
	}
	return 1, nil
}

func (r *recordRepoStub) SummaryForAthlete(_ context.Context, _, _ string, _, _ time.Time) (ports.AthleteAttendanceSummary, error) {
	return ports.AthleteAttendanceSummary{}, nil
}

func mutKey(eventID string, mut string) string {
	return mut + ":" + eventID
}

type eventReaderStub struct {
	store map[string]*agendaentity.Event
}

func (r *eventReaderStub) FindByID(_ context.Context, id string) (*agendaentity.Event, error) {
	if e, ok := r.store[id]; ok {
		clone := *e
		return &clone, nil
	}
	return nil, agendaerrors.ErrEventNotFound
}

type locationReaderStub struct {
	store map[string]*academyentity.Location
}

func (r *locationReaderStub) FindByID(_ context.Context, id string) (*academyentity.Location, error) {
	if l, ok := r.store[id]; ok {
		clone := *l
		return &clone, nil
	}
	return nil, errors.New("not found")
}

type fakeGeo struct{ distance int }

func (f fakeGeo) HaversineMeters(_, _, _, _ float64) int { return f.distance }

func newAttendanceSUT(distance int, eventStatus agendaentity.EventStatus) (*AttendanceUseCase, *recordRepoStub, string) {
	records := newRecordRepoStub()
	locID := "10"
	radius := 100
	lat := -8.83
	lng := 13.23
	loc := &academyentity.Location{
		ID:                     locID,
		Latitude:               &lat,
		Longitude:              &lng,
		AttendanceRadiusMeters: radius,
	}
	event := &agendaentity.Event{
		ID:         "42",
		AcademyID:  "1",
		LocationID: &locID,
		Status:     eventStatus,
	}
	events := &eventReaderStub{store: map[string]*agendaentity.Event{"42": event}}
	locations := &locationReaderStub{store: map[string]*academyentity.Location{locID: loc}}
	uc := New(records, events, locations, fakeGeo{distance: distance})
	return uc, records, event.ID
}

func TestCheckIn_HappyPath_WithinRange(t *testing.T) {
	uc, records, eventID := newAttendanceSUT(50, agendaentity.EventStatusOpenForCheckIn)
	rec, err := uc.CheckIn(context.Background(), CheckInInput{
		AcademyID: "1", EventID: eventID, ActorUserID: "user-athlete", ActorRole: entity.RecordRoleAthlete, AthleteID: "999", Latitude: -8.83, Longitude: 13.23,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rec.Status != entity.RecordStatusLocationValidated {
		t.Errorf("expected location_validated, got %s", rec.Status)
	}
	if rec.DistanceMeters == nil || *rec.DistanceMeters != 50 {
		t.Errorf("expected distance 50, got %v", rec.DistanceMeters)
	}
	if len(records.store) != 1 {
		t.Errorf("expected 1 stored record, got %d", len(records.store))
	}
}

func TestCheckIn_OutOfRange(t *testing.T) {
	uc, _, eventID := newAttendanceSUT(500, agendaentity.EventStatusOpenForCheckIn)
	rec, err := uc.CheckIn(context.Background(), CheckInInput{
		AcademyID: "1", EventID: eventID, ActorUserID: "user-athlete", ActorRole: entity.RecordRoleAthlete, AthleteID: "999", Latitude: -8.9, Longitude: 13.4,
	})
	if !errors.Is(err, attendanceerrors.ErrLocationOutOfRange) {
		t.Fatalf("expected ErrLocationOutOfRange, got %v", err)
	}
	if rec == nil || rec.Status != entity.RecordStatusPending {
		t.Errorf("expected record persisted as pending, got %v", rec)
	}
}

func TestCheckIn_RejectsClosedEvent(t *testing.T) {
	uc, _, eventID := newAttendanceSUT(50, agendaentity.EventStatusCancelled)
	_, err := uc.CheckIn(context.Background(), CheckInInput{
		AcademyID: "1", EventID: eventID, ActorUserID: "user-athlete", ActorRole: entity.RecordRoleAthlete, AthleteID: "999", Latitude: -8.83, Longitude: 13.23,
	})
	if !errors.Is(err, attendanceerrors.ErrEventNotOpen) {
		t.Fatalf("expected ErrEventNotOpen, got %v", err)
	}
}

func TestCheckIn_IdempotentByMutationID(t *testing.T) {
	uc, records, eventID := newAttendanceSUT(50, agendaentity.EventStatusOpenForCheckIn)
	mut := "mut-123"
	first, err := uc.CheckIn(context.Background(), CheckInInput{
		AcademyID: "1", EventID: eventID, ActorUserID: "user-athlete", ActorRole: entity.RecordRoleAthlete, AthleteID: "999", Latitude: -8.83, Longitude: 13.23,
		ClientMutationID: &mut,
	})
	if err != nil {
		t.Fatalf("first check-in: %v", err)
	}
	second, err := uc.CheckIn(context.Background(), CheckInInput{
		AcademyID: "1", EventID: eventID, ActorUserID: "user-athlete", ActorRole: entity.RecordRoleAthlete, AthleteID: "999", Latitude: -8.83, Longitude: 13.23,
		ClientMutationID: &mut,
	})
	if err != nil {
		t.Fatalf("second check-in: %v", err)
	}
	if first.ID != second.ID {
		t.Errorf("expected same record id, got %s vs %s", first.ID, second.ID)
	}
	if len(records.store) != 1 {
		t.Errorf("expected 1 record, got %d", len(records.store))
	}
}

func TestConfirm_FromLocationValidated(t *testing.T) {
	uc, _, eventID := newAttendanceSUT(50, agendaentity.EventStatusOpenForCheckIn)
	rec, _ := uc.CheckIn(context.Background(), CheckInInput{
		AcademyID: "1", EventID: eventID, ActorUserID: "user-athlete", ActorRole: entity.RecordRoleAthlete, AthleteID: "999", Latitude: -8.83, Longitude: 13.23,
	})
	got, err := uc.Confirm(context.Background(), ConfirmInput{AcademyID: "1", RecordID: rec.ID})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Status != entity.RecordStatusConfirmed {
		t.Errorf("expected confirmed, got %s", got.Status)
	}
	if got.ConfirmedAt == nil {
		t.Errorf("expected confirmed_at set")
	}
}

func TestConfirm_AlreadyConfirmed(t *testing.T) {
	uc, _, eventID := newAttendanceSUT(50, agendaentity.EventStatusOpenForCheckIn)
	rec, _ := uc.CheckIn(context.Background(), CheckInInput{
		AcademyID: "1", EventID: eventID, ActorUserID: "user-athlete", ActorRole: entity.RecordRoleAthlete, AthleteID: "999", Latitude: -8.83, Longitude: 13.23,
	})
	_, _ = uc.Confirm(context.Background(), ConfirmInput{AcademyID: "1", RecordID: rec.ID})
	_, err := uc.Confirm(context.Background(), ConfirmInput{AcademyID: "1", RecordID: rec.ID})
	if !errors.Is(err, attendanceerrors.ErrAlreadyConfirmed) {
		t.Fatalf("expected ErrAlreadyConfirmed, got %v", err)
	}
}

func TestJustify_FromPending(t *testing.T) {
	uc, records, eventID := newAttendanceSUT(50, agendaentity.EventStatusOpenForCheckIn)
	athleteID := "101"
	now := time.Now()
	rec := &entity.AttendanceRecord{
		EventID: eventID, AthleteID: &athleteID,
		Role: entity.RecordRoleAthlete, Status: entity.RecordStatusPending,
		PendingMarkedAt: &now, Source: entity.RecordSourceSystem,
	}
	_ = records.Create(context.Background(), rec)
	note := "doente"
	got, err := uc.Justify(context.Background(), JustifyInput{AcademyID: "1", RecordID: rec.ID, Note: &note})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.Status != entity.RecordStatusJustifiedAbsence {
		t.Errorf("expected justified_absence, got %s", got.Status)
	}
	if got.JustificationNote == nil || *got.JustificationNote != "doente" {
		t.Errorf("expected note set")
	}
}

func TestJustify_RejectsConfirmed(t *testing.T) {
	uc, _, eventID := newAttendanceSUT(50, agendaentity.EventStatusOpenForCheckIn)
	rec, _ := uc.CheckIn(context.Background(), CheckInInput{
		AcademyID: "1", EventID: eventID, ActorUserID: "user-athlete", ActorRole: entity.RecordRoleAthlete, AthleteID: "999", Latitude: -8.83, Longitude: 13.23,
	})
	_, _ = uc.Confirm(context.Background(), ConfirmInput{AcademyID: "1", RecordID: rec.ID})
	_, err := uc.Justify(context.Background(), JustifyInput{AcademyID: "1", RecordID: rec.ID})
	if !errors.Is(err, attendanceerrors.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
}
