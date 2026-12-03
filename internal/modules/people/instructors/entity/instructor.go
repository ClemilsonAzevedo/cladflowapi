package entity

import "time"

type InstructorStatus string

const (
	InstructorStatusActive    InstructorStatus = "active"
	InstructorStatusTraveling InstructorStatus = "traveling"
	InstructorStatusInactive  InstructorStatus = "inactive"
)

type Instructor struct {
	ID               string           `gorm:"primaryKey;type:text" json:"id"`
	AcademyID        string           `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	UserID           *string          `gorm:"column:user_id;type:text" json:"user_id,omitempty"`
	Name             string           `gorm:"not null" json:"name"`
	PhotoURL         *string          `gorm:"column:photo_url" json:"photo_url,omitempty"`
	Phone            *string          `json:"phone,omitempty"`
	BirthDate        *time.Time       `gorm:"column:birth_date" json:"birth_date,omitempty"`
	NationalIDNumber *string          `gorm:"column:national_id_number" json:"national_id_number,omitempty"`
	Address          *string          `gorm:"column:address" json:"address,omitempty"`
	Status           InstructorStatus `gorm:"type:text;not null" json:"status"`
	Belt             string           `gorm:"not null" json:"belt"`
	Degree           int              `gorm:"not null;default:0" json:"degree"`
	CreatedAt        time.Time        `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt        time.Time        `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (Instructor) TableName() string {
	return "instructors"
}
