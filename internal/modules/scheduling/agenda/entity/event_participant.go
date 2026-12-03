package entity

import "time"

type ParticipantRole string

const (
	ParticipantRoleAthlete   ParticipantRole = "athlete"
	ParticipantRoleProfessor ParticipantRole = "professor"
	ParticipantRoleStaff     ParticipantRole = "staff"
)

type EligibilityStatus string

const (
	EligibilityStatusEligible EligibilityStatus = "eligible"
	EligibilityStatusInvited  EligibilityStatus = "invited"
	EligibilityStatusEnrolled EligibilityStatus = "enrolled"
	EligibilityStatusRemoved  EligibilityStatus = "removed"
)

type EventParticipant struct {
	ID                     string            `gorm:"primaryKey;type:text" json:"id"`
	EventID                string            `gorm:"column:event_id;not null;type:text" json:"event_id"`
	AthleteID              *string           `gorm:"column:athlete_id;type:text" json:"athlete_id,omitempty"`
	InstructorID           *string           `gorm:"column:instructor_id;type:text" json:"instructor_id,omitempty"`
	Role                   ParticipantRole   `gorm:"type:text;not null" json:"role"`
	IsResponsibleProfessor bool              `gorm:"column:is_responsible_professor;not null;default:false" json:"is_responsible_professor"`
	EligibilityStatus      EligibilityStatus `gorm:"column:eligibility_status;type:text;not null" json:"eligibility_status"`
	CreatedAt              time.Time         `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt              time.Time         `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (EventParticipant) TableName() string {
	return "agenda_event_participants"
}
