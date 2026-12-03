package ports

import (
	"context"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	attendanceentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
)

type ListEventsFilter struct {
	AcademyID    string
	From         *time.Time
	To           *time.Time
	Type         *entity.EventType
	Status       *entity.EventStatus
	LocationID   *string
	InstructorID *string
}

type ConflictFilter struct {
	AcademyID    string
	StartsAt     time.Time
	EndsAt       time.Time
	LocationID   *string
	InstructorID *string
	ExcludeID    *string
}

type ConflictResult struct {
	LocationConflicts   []entity.Event
	InstructorConflicts []entity.Event
}

type RecurrenceTemplateFilter struct {
	Now     time.Time
	Horizon time.Time
}

type EventRepository interface {
	Create(ctx context.Context, event *entity.Event) error
	FindByID(ctx context.Context, id string) (*entity.Event, error)
	LocationBelongsToAcademy(ctx context.Context, academyID, locationID string) (bool, error)
	InstructorBelongsToAcademy(ctx context.Context, academyID, instructorID string) (bool, error)
	AthleteBelongsToAcademy(ctx context.Context, academyID, athleteID string) (bool, error)
	List(ctx context.Context, filter ListEventsFilter) ([]entity.Event, error)
	Update(ctx context.Context, event *entity.Event) error
	OpenCheckInExclusive(ctx context.Context, event *entity.Event, pending []attendanceentity.AttendanceRecord) error
	SoftDelete(ctx context.Context, id string) error

	FindDueForCheckIn(ctx context.Context, leadTime time.Duration, now time.Time) ([]entity.Event, error)
	FindDueForConfirmation(ctx context.Context, now time.Time) ([]entity.Event, error)

	FindConflicts(ctx context.Context, filter ConflictFilter) (ConflictResult, error)
	FindRecurrenceTemplatesNeedingMaterialization(ctx context.Context, filter RecurrenceTemplateFilter) ([]entity.Event, error)
	FindOccurrenceTimes(ctx context.Context, parentID string) (map[int64]struct{}, error)
}

type EventParticipantRepository interface {
	Add(ctx context.Context, p *entity.EventParticipant) error
	BulkAdd(ctx context.Context, ps []entity.EventParticipant) error
	FindByID(ctx context.Context, id string) (*entity.EventParticipant, error)
	ListByEvent(ctx context.Context, eventID string) ([]entity.EventParticipant, error)
	Update(ctx context.Context, p *entity.EventParticipant) error
	Remove(ctx context.Context, id string) error
	CountByEligibility(ctx context.Context, eventID string, status entity.EligibilityStatus) (int, error)
}

type AttendanceQueryRepository interface {
	HasUnresolvedForEvent(ctx context.Context, eventID string) (bool, error)
	BulkCreatePending(ctx context.Context, records []attendanceentity.AttendanceRecord) error
}
