package agenda

import (
	"context"

	attendanceentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AttendanceQueryRepository struct {
	db *gorm.DB
}

func NewAttendanceQueryRepository(db *gorm.DB) *AttendanceQueryRepository {
	return &AttendanceQueryRepository{db: db}
}

func (r *AttendanceQueryRepository) HasUnresolvedForEvent(ctx context.Context, eventID string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&attendanceentity.AttendanceRecord{}).
		Where("event_id = ?", eventID).
		Where(`
			(role = ? AND status IN ?)
			OR (role = ? AND status IN ?)
			OR (role = ? AND status IN ?)
		`,
			string(attendanceentity.RecordRoleAthlete),
			[]string{string(attendanceentity.RecordStatusPending), string(attendanceentity.RecordStatusLocationValidated)},
			string(attendanceentity.RecordRoleProfessor),
			[]string{string(attendanceentity.RecordStatusPending), string(attendanceentity.RecordStatusLocationValidated)},
			string(attendanceentity.RecordRoleStaff),
			[]string{string(attendanceentity.RecordStatusPending), string(attendanceentity.RecordStatusLocationValidated)},
		).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *AttendanceQueryRepository) BulkCreatePending(ctx context.Context, records []attendanceentity.AttendanceRecord) error {
	if len(records) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&records).Error
}
