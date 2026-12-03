package entity

import "time"

type MembershipStatus string

const (
	MembershipStatusActive    MembershipStatus = "active"
	MembershipStatusPaused    MembershipStatus = "paused"
	MembershipStatusCancelled MembershipStatus = "cancelled"
)

type AthleteMembership struct {
	ID        string           `gorm:"primaryKey;type:text" json:"id"`
	AcademyID string           `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	AthleteID string           `gorm:"column:athlete_id;not null;type:text" json:"athlete_id"`
	PlanID    *string          `gorm:"column:plan_id;type:text" json:"plan_id,omitempty"`
	Status    MembershipStatus `gorm:"type:text;not null" json:"status"`
	StartedAt time.Time        `gorm:"column:started_at;type:date;not null" json:"started_at"`
	EndedAt   *time.Time       `gorm:"column:ended_at;type:date" json:"ended_at,omitempty"`
	CreatedAt time.Time        `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt time.Time        `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (AthleteMembership) TableName() string {
	return "athlete_memberships"
}
