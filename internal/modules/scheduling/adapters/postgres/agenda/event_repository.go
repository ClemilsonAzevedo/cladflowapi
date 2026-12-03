package agenda

import (
	"context"
	stderrors "errors"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/ports"
	attendanceentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, event *entity.Event) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *EventRepository) FindByID(ctx context.Context, id string) (*entity.Event, error) {
	var event entity.Event
	if err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		First(&event, "id = ?", id).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, agendaerrors.ErrEventNotFound
		}
		return nil, err
	}
	return &event, nil
}

func (r *EventRepository) LocationBelongsToAcademy(ctx context.Context, academyID, locationID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("locations").
		Where("id = ? AND academy_id = ? AND is_active = ?", locationID, academyID, true).
		Count(&count).Error
	return count > 0, err
}

func (r *EventRepository) InstructorBelongsToAcademy(ctx context.Context, academyID, instructorID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("instructors").
		Joins("INNER JOIN users ON users.id = instructors.user_id").
		Where("instructors.id = ? AND instructors.academy_id = ?", instructorID, academyID).
		Where("instructors.status = ?", "active").
		Where("users.status = ?", "active").
		Count(&count).Error
	return count > 0, err
}

func (r *EventRepository) AthleteBelongsToAcademy(ctx context.Context, academyID, athleteID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("athletes").
		Joins("INNER JOIN users ON users.id = athletes.user_id").
		Where("athletes.id = ? AND athletes.academy_id = ?", athleteID, academyID).
		Where("athletes.status = ?", "active").
		Where("users.status = ?", "active").
		Count(&count).Error
	return count > 0, err
}

func (r *EventRepository) List(ctx context.Context, filter ports.ListEventsFilter) ([]entity.Event, error) {
	q := r.db.WithContext(ctx).
		Where("academy_id = ? AND deleted_at IS NULL", filter.AcademyID).
		Where("recurrence_materialized_until IS NULL OR recurrence_parent_id IS NOT NULL")

	if filter.From != nil {
		q = q.Where("starts_at >= ?", *filter.From)
	}
	if filter.To != nil {
		q = q.Where("starts_at <= ?", *filter.To)
	}
	if filter.Type != nil {
		q = q.Where("type = ?", string(*filter.Type))
	}
	if filter.Status != nil {
		q = q.Where("status = ?", string(*filter.Status))
	}
	if filter.LocationID != nil {
		q = q.Where("location_id = ?", *filter.LocationID)
	}
	if filter.InstructorID != nil {
		q = q.Where("responsible_instructor_id = ?", *filter.InstructorID)
	}

	var events []entity.Event
	if err := q.Order("starts_at ASC").Find(&events).Error; err != nil {
		return nil, err
	}
	return events, nil
}

func (r *EventRepository) Update(ctx context.Context, event *entity.Event) error {
	return r.db.WithContext(ctx).Save(event).Error
}

func (r *EventRepository) OpenCheckInExclusive(ctx context.Context, event *entity.Event, pending []attendanceentity.AttendanceRecord) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "agenda_open_check_in:"+event.AcademyID).Error; err != nil {
			return err
		}

		if len(pending) > 0 {
			if err := tx.
				Clauses(clause.OnConflict{DoNothing: true}).
				Create(&pending).Error; err != nil {
				return err
			}
		}

		if err := tx.Model(&entity.Event{}).
			Where("academy_id = ? AND id <> ? AND deleted_at IS NULL", event.AcademyID, event.ID).
			Where("status IN ?", []string{
				string(entity.EventStatusOpenForCheckIn),
				string(entity.EventStatusInProgress),
			}).
			Updates(map[string]any{
				"status":     string(entity.EventStatusAwaitingConfirmation),
				"updated_at": time.Now(),
				"updated_by": event.UpdatedBy,
			}).Error; err != nil {
			return err
		}

		return tx.Save(event).Error
	})
}

func (r *EventRepository) FindDueForCheckIn(ctx context.Context, leadTime time.Duration, now time.Time) ([]entity.Event, error) {
	threshold := now.Add(leadTime)
	startOfTomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	var events []entity.Event
	err := r.db.WithContext(ctx).
		Where("status = ? AND deleted_at IS NULL", string(entity.EventStatusScheduled)).
		Where("ends_at > ?", now).
		Where("type <> ?", string(entity.EventTypeBlock)).
		Where("starts_at <= ? OR starts_at < ?", threshold, startOfTomorrow).
		Order("starts_at ASC").
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (r *EventRepository) FindDueForConfirmation(ctx context.Context, now time.Time) ([]entity.Event, error) {
	var events []entity.Event
	err := r.db.WithContext(ctx).
		Where("status IN ? AND deleted_at IS NULL", []string{
			string(entity.EventStatusOpenForCheckIn),
			string(entity.EventStatusInProgress),
		}).
		Where("ends_at <= ?", now).
		Where("type <> ?", string(entity.EventTypeBlock)).
		Order("ends_at ASC").
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (r *EventRepository) FindConflicts(ctx context.Context, filter ports.ConflictFilter) (ports.ConflictResult, error) {
	var result ports.ConflictResult
	if filter.LocationID == nil && filter.InstructorID == nil {
		return result, nil
	}

	base := r.db.WithContext(ctx).
		Where("academy_id = ? AND deleted_at IS NULL", filter.AcademyID).
		Where("status <> ?", string(entity.EventStatusCancelled)).
		Where("starts_at < ? AND ends_at > ?", filter.EndsAt, filter.StartsAt)
	if filter.ExcludeID != nil {
		base = base.Where("id <> ?", *filter.ExcludeID)
	}

	if filter.LocationID != nil {
		var rows []entity.Event
		if err := base.Session(&gorm.Session{}).
			Where("location_id = ?", *filter.LocationID).
			Order("starts_at ASC").
			Find(&rows).Error; err != nil {
			return result, err
		}
		result.LocationConflicts = rows
	}

	if filter.InstructorID != nil {
		var rows []entity.Event
		if err := base.Session(&gorm.Session{}).
			Where("responsible_instructor_id = ?", *filter.InstructorID).
			Where("type <> ?", string(entity.EventTypeBlock)).
			Order("starts_at ASC").
			Find(&rows).Error; err != nil {
			return result, err
		}
		result.InstructorConflicts = rows
	}

	return result, nil
}

func (r *EventRepository) FindRecurrenceTemplatesNeedingMaterialization(ctx context.Context, filter ports.RecurrenceTemplateFilter) ([]entity.Event, error) {
	var events []entity.Event
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Where("recurrence_parent_id IS NULL").
		Where("(recurrence_rule IS NOT NULL AND recurrence_rule <> '') OR (recurrence_dates IS NOT NULL AND recurrence_dates <> '')").
		Where("recurrence_materialized_until IS NULL OR recurrence_materialized_until < ?", filter.Horizon).
		Where("status <> ?", string(entity.EventStatusCancelled)).
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (r *EventRepository) FindOccurrenceTimes(ctx context.Context, parentID string) (map[int64]struct{}, error) {
	type row struct {
		RecurrenceOccurrenceAt time.Time
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Model(&entity.Event{}).
		Select("recurrence_occurrence_at").
		Where("recurrence_parent_id = ? AND recurrence_occurrence_at IS NOT NULL", parentID).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[int64]struct{}, len(rows))
	for _, r := range rows {
		out[r.RecurrenceOccurrenceAt.Unix()] = struct{}{}
	}
	return out, nil
}

func (r *EventRepository) SoftDelete(ctx context.Context, id string) error {
	now := time.Now()
	result := r.db.WithContext(ctx).
		Model(&entity.Event{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", &now)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return agendaerrors.ErrEventNotFound
	}
	return nil
}
