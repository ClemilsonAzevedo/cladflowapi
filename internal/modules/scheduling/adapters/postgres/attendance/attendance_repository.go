package attendance

import (
	"context"
	stderrors "errors"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
	attendanceerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/ports"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, rec *entity.AttendanceRecord) error {
	return r.db.WithContext(ctx).Create(rec).Error
}

func (r *Repository) FindByID(ctx context.Context, id string) (*entity.AttendanceRecord, error) {
	var rec entity.AttendanceRecord
	if err := r.db.WithContext(ctx).First(&rec, "id = ?", id).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, attendanceerrors.ErrRecordNotFound
		}
		return nil, err
	}
	return &rec, nil
}

func (r *Repository) FindActiveAthleteIDByUser(ctx context.Context, academyID, userID string) (string, error) {
	var id string
	if err := r.db.WithContext(ctx).
		Table("athletes").
		Select("athletes.id").
		Joins("INNER JOIN users ON users.id = athletes.user_id").
		Where("athletes.academy_id = ?", academyID).
		Where("athletes.user_id = ?", userID).
		Where("athletes.status = ?", "active").
		Where("users.status = ?", "active").
		Limit(1).
		Scan(&id).Error; err != nil {
		return "", err
	}
	if id == "" {
		return "", attendanceerrors.ErrRecordNotFound
	}
	return id, nil
}

func (r *Repository) FindActiveInstructorIDByUser(ctx context.Context, academyID, userID string) (string, error) {
	var id string
	if err := r.db.WithContext(ctx).
		Table("instructors").
		Select("instructors.id").
		Joins("INNER JOIN users ON users.id = instructors.user_id").
		Where("instructors.academy_id = ?", academyID).
		Where("instructors.user_id = ?", userID).
		Where("instructors.status = ?", "active").
		Where("users.status = ?", "active").
		Limit(1).
		Scan(&id).Error; err != nil {
		return "", err
	}
	if id == "" {
		return "", attendanceerrors.ErrRecordNotFound
	}
	return id, nil
}

func (r *Repository) FindByEventAndAthlete(ctx context.Context, eventID, athleteID string) (*entity.AttendanceRecord, error) {
	var rec entity.AttendanceRecord
	if err := r.db.WithContext(ctx).
		Where("event_id = ? AND athlete_id = ?", eventID, athleteID).
		First(&rec).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, attendanceerrors.ErrRecordNotFound
		}
		return nil, err
	}
	return &rec, nil
}

func (r *Repository) FindByEventAndInstructor(ctx context.Context, eventID, instructorID string) (*entity.AttendanceRecord, error) {
	var rec entity.AttendanceRecord
	if err := r.db.WithContext(ctx).
		Where("event_id = ? AND instructor_id = ?", eventID, instructorID).
		First(&rec).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, attendanceerrors.ErrRecordNotFound
		}
		return nil, err
	}
	return &rec, nil
}

func (r *Repository) FindByClientMutationID(ctx context.Context, eventID string, clientMutationID string) (*entity.AttendanceRecord, error) {
	var rec entity.AttendanceRecord
	if err := r.db.WithContext(ctx).
		Where("event_id = ? AND client_mutation_id = ?", eventID, clientMutationID).
		First(&rec).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, attendanceerrors.ErrRecordNotFound
		}
		return nil, err
	}
	return &rec, nil
}

func (r *Repository) Update(ctx context.Context, rec *entity.AttendanceRecord) error {
	return r.db.WithContext(ctx).Save(rec).Error
}

func (r *Repository) ListByEvent(ctx context.Context, eventID string) ([]entity.AttendanceRecord, error) {
	var rs []entity.AttendanceRecord
	if err := r.db.WithContext(ctx).
		Where("event_id = ?", eventID).
		Order("created_at ASC").
		Find(&rs).Error; err != nil {
		return nil, err
	}
	return rs, nil
}

func (r *Repository) ListByAthlete(ctx context.Context, academyID, athleteID string) ([]entity.AttendanceRecord, error) {
	var rs []entity.AttendanceRecord
	if err := r.db.WithContext(ctx).
		Joins("INNER JOIN agenda_events ON agenda_events.id = attendance_records.event_id").
		Where("agenda_events.academy_id = ?", academyID).
		Where("agenda_events.deleted_at IS NULL").
		Where("attendance_records.athlete_id = ?", athleteID).
		Order("agenda_events.starts_at DESC, attendance_records.created_at DESC").
		Find(&rs).Error; err != nil {
		return nil, err
	}
	return rs, nil
}

func (r *Repository) ListByInstructor(ctx context.Context, academyID, instructorID string) ([]entity.AttendanceRecord, error) {
	var rs []entity.AttendanceRecord
	if err := r.db.WithContext(ctx).
		Joins("INNER JOIN agenda_events ON agenda_events.id = attendance_records.event_id").
		Where("agenda_events.academy_id = ?", academyID).
		Where("agenda_events.deleted_at IS NULL").
		Where("attendance_records.instructor_id = ?", instructorID).
		Order("agenda_events.starts_at DESC, attendance_records.created_at DESC").
		Find(&rs).Error; err != nil {
		return nil, err
	}
	return rs, nil
}

func (r *Repository) ListQueue(ctx context.Context, filter ports.ListQueueFilter) ([]entity.AttendanceRecord, error) {
	statuses := make([]string, 0, len(filter.Statuses))
	for _, s := range filter.Statuses {
		statuses = append(statuses, string(s))
	}

	q := r.db.WithContext(ctx).
		Joins("INNER JOIN agenda_events ON agenda_events.id = attendance_records.event_id").
		Where("agenda_events.academy_id = ?", filter.AcademyID).
		Where("agenda_events.deleted_at IS NULL")

	if len(statuses) > 0 {
		q = q.Where("attendance_records.status IN ?", statuses)
	}
	if filter.EventID != nil {
		q = q.Where("attendance_records.event_id = ?", *filter.EventID)
	}

	var rs []entity.AttendanceRecord
	if err := q.Order("attendance_records.created_at DESC").Find(&rs).Error; err != nil {
		return nil, err
	}
	return rs, nil
}

func (r *Repository) MarkUnresolvedAsMissed(ctx context.Context, eventID string, at time.Time) (int, error) {
	result := r.db.WithContext(ctx).
		Model(&entity.AttendanceRecord{}).
		Where("event_id = ?", eventID).
		Where(`
			(role = ? AND status IN ?)
			OR (role = ? AND status IN ?)
			OR (role = ? AND status IN ?)
		`,
			string(entity.RecordRoleAthlete),
			[]string{string(entity.RecordStatusPending), string(entity.RecordStatusLocationValidated)},
			string(entity.RecordRoleProfessor),
			[]string{string(entity.RecordStatusPending), string(entity.RecordStatusLocationValidated)},
			string(entity.RecordRoleStaff),
			[]string{string(entity.RecordStatusPending), string(entity.RecordStatusLocationValidated)},
		).
		Updates(map[string]any{
			"status":     string(entity.RecordStatusMissed),
			"updated_at": at,
		})
	if result.Error != nil {
		return 0, result.Error
	}
	return int(result.RowsAffected), nil
}

func (r *Repository) EnsureResponsibleInstructorMissed(ctx context.Context, eventID, instructorID string, at time.Time) (int, error) {
	update := r.db.WithContext(ctx).
		Model(&entity.AttendanceRecord{}).
		Where("event_id = ? AND instructor_id = ? AND role = ?", eventID, instructorID, string(entity.RecordRoleProfessor)).
		Where("status IN ?", []string{string(entity.RecordStatusPending), string(entity.RecordStatusLocationValidated)}).
		Updates(map[string]any{
			"status":            string(entity.RecordStatusMissed),
			"pending_marked_at": at,
			"updated_at":        at,
		})
	if update.Error != nil {
		return 0, update.Error
	}
	if update.RowsAffected > 0 {
		return int(update.RowsAffected), nil
	}

	record := &entity.AttendanceRecord{
		EventID:         eventID,
		InstructorID:    &instructorID,
		Role:            entity.RecordRoleProfessor,
		Status:          entity.RecordStatusMissed,
		Source:          entity.RecordSourceSystem,
		PendingMarkedAt: &at,
	}
	result := r.db.WithContext(ctx).
		Where("event_id = ? AND instructor_id = ?", eventID, instructorID).
		FirstOrCreate(record)
	if result.Error != nil {
		return 0, result.Error
	}
	return int(result.RowsAffected), nil
}

func (r *Repository) SummaryForAthlete(ctx context.Context, academyID, athleteID string, from, to time.Time) (ports.AthleteAttendanceSummary, error) {
	var possible int64
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT e.id)
		FROM agenda_events e
		WHERE e.academy_id = ?
			AND e.type = 'training'
			AND e.status != 'cancelled'
			AND e.deleted_at IS NULL
			AND e.starts_at >= ?
			AND e.starts_at <= ?
	`, academyID, from, to).Scan(&possible).Error; err != nil {
		return ports.AthleteAttendanceSummary{}, err
	}

	type row struct {
		Status string
		Count  int64
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Model(&entity.AttendanceRecord{}).
		Select("status, COUNT(*) AS count").
		Joins("INNER JOIN agenda_events ON agenda_events.id = attendance_records.event_id").
		Where("agenda_events.academy_id = ?", academyID).
		Where("attendance_records.athlete_id = ?", athleteID).
		Where("agenda_events.type = ?", "training").
		Where("agenda_events.deleted_at IS NULL").
		Where("agenda_events.starts_at >= ?", from).
		Where("agenda_events.starts_at <= ?", to).
		Group("status").
		Scan(&rows).Error
	if err != nil {
		return ports.AthleteAttendanceSummary{}, err
	}
	summary := ports.AthleteAttendanceSummary{Total: int(possible)}
	for _, r := range rows {
		switch entity.RecordStatus(r.Status) {
		case entity.RecordStatusConfirmed:
			summary.Confirmed = int(r.Count)
		case entity.RecordStatusLocationValidated:
			summary.LocationValidated = int(r.Count)
		case entity.RecordStatusPending:
			summary.Pending = int(r.Count)
		case entity.RecordStatusMissed:
			summary.Missed = int(r.Count)
		case entity.RecordStatusJustifiedAbsence:
			summary.JustifiedAbsence = int(r.Count)
		}
	}
	return summary, nil
}
