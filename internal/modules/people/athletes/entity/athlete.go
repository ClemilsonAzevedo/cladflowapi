package entity

import "time"

type AthleteStatus string

const (
	AthleteStatusActive   AthleteStatus = "active"
	AthleteStatusPaused   AthleteStatus = "paused"
	AthleteStatusInactive AthleteStatus = "inactive"
)

type AthleteBadge string

const (
	AthleteBadgeStudent   AthleteBadge = "student"
	AthleteBadgeProfessor AthleteBadge = "professor"
	AthleteBadgeMaster    AthleteBadge = "master"
)

type Athlete struct {
	ID                      string        `gorm:"primaryKey;type:text" json:"id"`
	AcademyID               string        `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	UserID                  *string       `gorm:"column:user_id;type:text" json:"user_id,omitempty"`
	PrimaryLocationID       *string       `gorm:"column:primary_location_id;type:text" json:"primary_location_id,omitempty"`
	ResponsibleInstructorID *string       `gorm:"column:responsible_instructor_id;type:text" json:"responsible_instructor_id,omitempty"`
	Code                    string        `gorm:"not null" json:"code"`
	Name                    string        `gorm:"not null" json:"name"`
	PhotoURL                *string       `gorm:"column:photo_url" json:"photo_url,omitempty"`
	Status                  AthleteStatus `gorm:"type:text;not null" json:"status"`
	Badge                   AthleteBadge  `gorm:"type:text;not null" json:"badge"`
	Belt                    string        `gorm:"not null" json:"belt"`
	Degree                  int           `gorm:"not null;default:0" json:"degree"`
	BirthDate               *time.Time    `gorm:"column:birth_date;type:date" json:"birth_date,omitempty"`
	JoinedAt                time.Time     `gorm:"column:joined_at;type:date;not null" json:"joined_at"`
	WeightKg                *float64      `gorm:"column:weight_kg;type:numeric(5,2)" json:"weight_kg,omitempty"`
	HeightCM                *int          `gorm:"column:height_cm" json:"height_cm,omitempty"`
	Email                   *string       `json:"email,omitempty"`
	Phone                   *string       `json:"phone,omitempty"`
	GuardianName            *string       `gorm:"column:guardian_name" json:"guardian_name,omitempty"`
	NationalIDNumber        *string       `gorm:"column:national_id_number" json:"national_id_number,omitempty"`
	Address                 *string       `gorm:"column:address" json:"address,omitempty"`
	Notes                   *string       `json:"notes,omitempty"`
	CreatedAt               time.Time     `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt               time.Time     `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (Athlete) TableName() string {
	return "athletes"
}
