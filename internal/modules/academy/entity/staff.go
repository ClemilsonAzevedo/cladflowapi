package entity

import "time"

type StaffRole string

const (
	StaffRoleStaff  StaffRole = "staff"
	StaffRoleMaster StaffRole = "master"
)

type StaffStatus string

const (
	StaffStatusActive   StaffStatus = "active"
	StaffStatusDisabled StaffStatus = "disabled"
)

type AcademyStaff struct {
	ID          string      `gorm:"primaryKey;type:text" json:"id"`
	AcademyID   string      `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	UserID      string      `gorm:"column:user_id;not null;type:text" json:"user_id"`
	Role        StaffRole   `gorm:"type:text;not null" json:"role"`
	DisplayName string      `gorm:"column:display_name;not null" json:"display_name"`
	Phone       *string     `json:"phone,omitempty"`
	Status      StaffStatus `gorm:"type:text;not null;default:'active'" json:"status"`
	CreatedAt   time.Time   `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt   time.Time   `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (AcademyStaff) TableName() string {
	return "academy_staff"
}
