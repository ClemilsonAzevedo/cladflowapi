package ports

import (
	"context"
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	agendaentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
)

type ListQueueFilter struct {
	AcademyID  string
	EventID    *string
	Statuses   []entity.RecordStatus
	OnlyActive bool
}

type AttendanceRepository interface {
	Create(ctx context.Context, r *entity.AttendanceRecord) error
	FindByID(ctx context.Context, id string) (*entity.AttendanceRecord, error)
	FindActiveAthleteIDByUser(ctx context.Context, academyID, userID string) (string, error)
	FindActiveInstructorIDByUser(ctx context.Context, academyID, userID string) (string, error)
	FindByEventAndAthlete(ctx context.Context, eventID, athleteID string) (*entity.AttendanceRecord, error)
	FindByEventAndInstructor(ctx context.Context, eventID, instructorID string) (*entity.AttendanceRecord, error)
	FindByClientMutationID(ctx context.Context, eventID string, clientMutationID string) (*entity.AttendanceRecord, error)
	Update(ctx context.Context, r *entity.AttendanceRecord) error
	ListByEvent(ctx context.Context, eventID string) ([]entity.AttendanceRecord, error)
	ListByAthlete(ctx context.Context, academyID, athleteID string) ([]entity.AttendanceRecord, error)
	ListByInstructor(ctx context.Context, academyID, instructorID string) ([]entity.AttendanceRecord, error)
	ListQueue(ctx context.Context, filter ListQueueFilter) ([]entity.AttendanceRecord, error)
	MarkUnresolvedAsMissed(ctx context.Context, eventID string, at time.Time) (int, error)
	EnsureResponsibleInstructorMissed(ctx context.Context, eventID, instructorID string, at time.Time) (int, error)
	SummaryForAthlete(ctx context.Context, academyID, athleteID string, from, to time.Time) (AthleteAttendanceSummary, error)
}

type AthleteAttendanceSummary struct {
	Total             int
	Confirmed         int
	LocationValidated int
	Pending           int
	Missed            int
	JustifiedAbsence  int
}

type EventReader interface {
	FindByID(ctx context.Context, id string) (*agendaentity.Event, error)
}

type LocationReader interface {
	FindByID(ctx context.Context, id string) (*academyentity.Location, error)
}
