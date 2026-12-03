package entity

import "time"

type AwardType string

const (
	AwardTypeBelt   AwardType = "faixa"
	AwardTypeDegree AwardType = "grau"
)

type GraduationRecord struct {
	ID                    string    `gorm:"primaryKey;type:text" json:"id"`
	AcademyID             string    `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	AthleteID             string    `gorm:"column:athlete_id;not null;type:text" json:"athlete_id"`
	AwardedByInstructorID *string   `gorm:"column:awarded_by_instructor_id;type:text" json:"awarded_by_instructor_id,omitempty"`
	AwardType             AwardType `gorm:"column:award_type;type:text;not null" json:"award_type"`
	Belt                  string    `gorm:"not null" json:"belt"`
	Degree                int       `gorm:"not null" json:"degree"`
	ProfessorNameSnapshot string    `gorm:"column:professor_name_snapshot;not null" json:"professor_name_snapshot"`
	AcademyNameSnapshot   string    `gorm:"column:academy_name_snapshot;not null" json:"academy_name_snapshot"`
	AwardedAt             time.Time `gorm:"column:awarded_at;type:date;not null" json:"awarded_at"`
	Notes                 *string   `json:"notes,omitempty"`
	CreatedAt             time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt             time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (GraduationRecord) TableName() string {
	return "graduation_records"
}
