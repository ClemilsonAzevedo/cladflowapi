package usecase

import (
	"context"
	stderrors "errors"
	"strings"
	"time"

	agendaentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
	attendanceerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/ports"
)

type DistanceCalculator interface {
	HaversineMeters(lat1, lon1, lat2, lon2 float64) int
}

type AttendanceUseCase struct {
	records   ports.AttendanceRepository
	events    ports.EventReader
	locations ports.LocationReader
	geo       DistanceCalculator
	now       func() time.Time
}

func New(
	records ports.AttendanceRepository,
	events ports.EventReader,
	locations ports.LocationReader,
	geo DistanceCalculator,
) *AttendanceUseCase {
	return &AttendanceUseCase{
		records:   records,
		events:    events,
		locations: locations,
		geo:       geo,
		now:       time.Now,
	}
}

// findEventScoped carrega o evento e garante que pertence à academia.
func (uc *AttendanceUseCase) findEventScoped(ctx context.Context, academyID, eventID string) (*agendaentity.Event, error) {
	if academyID == "" || eventID == "" {
		return nil, attendanceerrors.ErrInvalidInput
	}
	event, err := uc.events.FindByID(ctx, eventID)
	if err != nil {
		if stderrors.Is(err, agendaerrors.ErrEventNotFound) {
			return nil, attendanceerrors.ErrInvalidInput
		}
		return nil, attendanceerrors.ErrUnavailable
	}
	if event.AcademyID != academyID {
		return nil, attendanceerrors.ErrInvalidInput
	}
	return event, nil
}

// findRecordScoped carrega o record e valida que o evento pai pertence à academia.
func (uc *AttendanceUseCase) findRecordScoped(ctx context.Context, academyID, recordID string) (*entity.AttendanceRecord, error) {
	if academyID == "" || recordID == "" {
		return nil, attendanceerrors.ErrInvalidInput
	}
	r, err := uc.records.FindByID(ctx, recordID)
	if err != nil {
		if stderrors.Is(err, attendanceerrors.ErrRecordNotFound) {
			return nil, err
		}
		return nil, attendanceerrors.ErrUnavailable
	}
	event, err := uc.events.FindByID(ctx, r.EventID)
	if err != nil {
		return nil, attendanceerrors.ErrUnavailable
	}
	if event.AcademyID != academyID {
		return nil, attendanceerrors.ErrRecordNotFound
	}
	return r, nil
}

type CheckInInput struct {
	AcademyID        string
	EventID          string
	ActorUserID      string
	ActorRole        entity.RecordRole
	AthleteID        string
	InstructorID     string
	Latitude         float64
	Longitude        float64
	Source           entity.RecordSource
	ClientMutationID *string
}

func (uc *AttendanceUseCase) CheckIn(ctx context.Context, in CheckInInput) (*entity.AttendanceRecord, error) {
	if in.EventID == "" || in.AcademyID == "" {
		return nil, attendanceerrors.ErrInvalidInput
	}
	if in.Source == "" {
		in.Source = entity.RecordSourceMobile
	}

	if in.Source == entity.RecordSourceMobile {
		if in.ActorUserID == "" {
			return nil, attendanceerrors.ErrInvalidInput
		}
		switch in.ActorRole {
		case entity.RecordRoleProfessor:
			instructorID, err := uc.records.FindActiveInstructorIDByUser(ctx, in.AcademyID, in.ActorUserID)
			if err != nil {
				if stderrors.Is(err, attendanceerrors.ErrRecordNotFound) {
					return nil, attendanceerrors.ErrInvalidInput
				}
				return nil, attendanceerrors.ErrUnavailable
			}
			in.InstructorID = instructorID
			in.AthleteID = ""
		case entity.RecordRoleAthlete:
			athleteID, err := uc.records.FindActiveAthleteIDByUser(ctx, in.AcademyID, in.ActorUserID)
			if err != nil {
				if stderrors.Is(err, attendanceerrors.ErrRecordNotFound) {
					return nil, attendanceerrors.ErrInvalidInput
				}
				return nil, attendanceerrors.ErrUnavailable
			}
			in.AthleteID = athleteID
			in.InstructorID = ""
		default:
			return nil, attendanceerrors.ErrInvalidInput
		}
	}

	if in.AthleteID == "" && in.InstructorID == "" {
		return nil, attendanceerrors.ErrInvalidInput
	}

	if in.ClientMutationID != nil && strings.TrimSpace(*in.ClientMutationID) != "" {
		existing, err := uc.records.FindByClientMutationID(ctx, in.EventID, *in.ClientMutationID)
		if err != nil && !stderrors.Is(err, attendanceerrors.ErrRecordNotFound) {
			return nil, attendanceerrors.ErrUnavailable
		}
		if existing != nil {
			return existing, nil
		}
	}

	event, err := uc.findEventScoped(ctx, in.AcademyID, in.EventID)
	if err != nil {
		return nil, err
	}

	allowedForCheckIn := event.Status == agendaentity.EventStatusOpenForCheckIn ||
		event.Status == agendaentity.EventStatusInProgress ||
		event.Status == agendaentity.EventStatusScheduled
	if !allowedForCheckIn {
		return nil, attendanceerrors.ErrEventNotOpen
	}

	if event.LocationID == nil {
		return nil, attendanceerrors.ErrLocationUnavailable
	}
	loc, err := uc.locations.FindByID(ctx, *event.LocationID)
	if err != nil {
		return nil, attendanceerrors.ErrLocationUnavailable
	}
	if loc.Latitude == nil || loc.Longitude == nil {
		return nil, attendanceerrors.ErrLocationUnavailable
	}

	distance := uc.geo.HaversineMeters(*loc.Latitude, *loc.Longitude, in.Latitude, in.Longitude)
	withinRange := distance <= loc.AttendanceRadiusMeters

	now := uc.now()
	var record *entity.AttendanceRecord
	if in.InstructorID != "" {
		record, err = uc.records.FindByEventAndInstructor(ctx, in.EventID, in.InstructorID)
	} else {
		record, err = uc.records.FindByEventAndAthlete(ctx, in.EventID, in.AthleteID)
	}
	if err != nil && !stderrors.Is(err, attendanceerrors.ErrRecordNotFound) {
		return nil, attendanceerrors.ErrUnavailable
	}

	if record == nil {
		role := entity.RecordRoleAthlete
		var athleteID *string
		var instructorID *string
		if in.InstructorID != "" {
			role = entity.RecordRoleProfessor
			instructorID = &in.InstructorID
		} else {
			athleteID = &in.AthleteID
		}
		record = &entity.AttendanceRecord{
			EventID:          in.EventID,
			AthleteID:        athleteID,
			InstructorID:     instructorID,
			Role:             role,
			Status:           entity.RecordStatusPending,
			IsSelfRequest:    in.Source == entity.RecordSourceMobile,
			PendingMarkedAt:  &now,
			Source:           in.Source,
			ClientMutationID: in.ClientMutationID,
		}
		if err := uc.records.Create(ctx, record); err != nil {
			return nil, attendanceerrors.ErrUnavailable
		}
	}

	record.LastValidatedLatitude = ptrFloat(in.Latitude)
	record.LastValidatedLongitude = ptrFloat(in.Longitude)
	record.DistanceMeters = ptrInt(distance)
	record.Source = in.Source
	if record.PendingMarkedAt == nil {
		record.PendingMarkedAt = &now
	}

	if !withinRange {
		if record.Status == entity.RecordStatusPending {
			if err := uc.records.Update(ctx, record); err != nil {
				return nil, attendanceerrors.ErrUnavailable
			}
		}
		return record, attendanceerrors.ErrLocationOutOfRange
	}

	if record.Status == entity.RecordStatusPending {
		record.Status = entity.RecordStatusLocationValidated
		record.LocationValidatedAt = &now
	}

	if err := uc.records.Update(ctx, record); err != nil {
		return nil, attendanceerrors.ErrUnavailable
	}
	return record, nil
}

type ConfirmInput struct {
	AcademyID               string
	RecordID                string
	ActorUserID             string
	RequireInstructorActor  bool
	ConfirmedByInstructorID *string
}

func (uc *AttendanceUseCase) Confirm(ctx context.Context, in ConfirmInput) (*entity.AttendanceRecord, error) {
	if in.RequireInstructorActor {
		if in.ActorUserID == "" {
			return nil, attendanceerrors.ErrInvalidInput
		}
		instructorID, err := uc.records.FindActiveInstructorIDByUser(ctx, in.AcademyID, in.ActorUserID)
		if err != nil {
			if stderrors.Is(err, attendanceerrors.ErrRecordNotFound) {
				return nil, attendanceerrors.ErrInvalidInput
			}
			return nil, attendanceerrors.ErrUnavailable
		}
		in.ConfirmedByInstructorID = &instructorID
	}

	r, err := uc.findRecordScoped(ctx, in.AcademyID, in.RecordID)
	if err != nil {
		return nil, err
	}
	if r.Status == entity.RecordStatusConfirmed {
		return nil, attendanceerrors.ErrAlreadyConfirmed
	}
	if r.Status != entity.RecordStatusPending && r.Status != entity.RecordStatusLocationValidated {
		return nil, attendanceerrors.ErrInvalidTransition
	}
	now := uc.now()
	r.Status = entity.RecordStatusConfirmed
	r.ConfirmedAt = &now
	r.ConfirmedByInstructorID = in.ConfirmedByInstructorID
	if err := uc.records.Update(ctx, r); err != nil {
		return nil, attendanceerrors.ErrUnavailable
	}
	return r, nil
}

type JustifyInput struct {
	AcademyID string
	RecordID  string
	Note      *string
}

func (uc *AttendanceUseCase) Justify(ctx context.Context, in JustifyInput) (*entity.AttendanceRecord, error) {
	r, err := uc.findRecordScoped(ctx, in.AcademyID, in.RecordID)
	if err != nil {
		return nil, err
	}
	if r.Status == entity.RecordStatusConfirmed {
		return nil, attendanceerrors.ErrInvalidTransition
	}
	now := uc.now()
	r.Status = entity.RecordStatusJustifiedAbsence
	r.JustifiedAt = &now
	if in.Note != nil {
		note := strings.TrimSpace(*in.Note)
		if note != "" {
			r.JustificationNote = &note
		}
	}
	if err := uc.records.Update(ctx, r); err != nil {
		return nil, attendanceerrors.ErrUnavailable
	}
	return r, nil
}

func (uc *AttendanceUseCase) ListByEvent(ctx context.Context, academyID, eventID string) ([]entity.AttendanceRecord, error) {
	if _, err := uc.findEventScoped(ctx, academyID, eventID); err != nil {
		return nil, err
	}
	rs, err := uc.records.ListByEvent(ctx, eventID)
	if err != nil {
		return nil, attendanceerrors.ErrUnavailable
	}
	return rs, nil
}

func (uc *AttendanceUseCase) ListByAthlete(ctx context.Context, academyID, athleteID string) ([]entity.AttendanceRecord, error) {
	if academyID == "" || athleteID == "" {
		return nil, attendanceerrors.ErrInvalidInput
	}
	rs, err := uc.records.ListByAthlete(ctx, academyID, athleteID)
	if err != nil {
		return nil, attendanceerrors.ErrUnavailable
	}
	return rs, nil
}

func (uc *AttendanceUseCase) ListByInstructor(ctx context.Context, academyID, instructorID string) ([]entity.AttendanceRecord, error) {
	if academyID == "" || instructorID == "" {
		return nil, attendanceerrors.ErrInvalidInput
	}
	rs, err := uc.records.ListByInstructor(ctx, academyID, instructorID)
	if err != nil {
		return nil, attendanceerrors.ErrUnavailable
	}
	return rs, nil
}

// AthleteSummary devolve o resumo de presenças do atleta.
// Filtra por eventos da academia indicada — se o atleta pertencer a outra
// academia, o resultado será zero (não vaza dados).
func (uc *AttendanceUseCase) AthleteSummary(ctx context.Context, academyID, athleteID string, from, to time.Time) (ports.AthleteAttendanceSummary, error) {
	if academyID == "" || athleteID == "" || !to.After(from) {
		return ports.AthleteAttendanceSummary{}, attendanceerrors.ErrInvalidInput
	}
	s, err := uc.records.SummaryForAthlete(ctx, academyID, athleteID, from, to)
	if err != nil {
		return ports.AthleteAttendanceSummary{}, attendanceerrors.ErrUnavailable
	}
	return s, nil
}

func (uc *AttendanceUseCase) ListQueue(ctx context.Context, filter ports.ListQueueFilter) ([]entity.AttendanceRecord, error) {
	if filter.AcademyID == "" {
		return nil, attendanceerrors.ErrInvalidInput
	}
	if len(filter.Statuses) == 0 {
		filter.Statuses = []entity.RecordStatus{
			entity.RecordStatusPending,
			entity.RecordStatusLocationValidated,
		}
	}
	rs, err := uc.records.ListQueue(ctx, filter)
	if err != nil {
		return nil, attendanceerrors.ErrUnavailable
	}
	return rs, nil
}

func ptrFloat(v float64) *float64 { return &v }
func ptrInt(v int) *int           { return &v }
