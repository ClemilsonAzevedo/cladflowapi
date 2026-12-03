package entity

import "time"

type InvitationTargetType string

const (
	InvitationTargetTypeAthlete    InvitationTargetType = "athlete"
	InvitationTargetTypeInstructor InvitationTargetType = "instructor"
)

type InvitationStatus string

const (
	InvitationStatusPending  InvitationStatus = "pending"
	InvitationStatusAccepted InvitationStatus = "accepted"
	InvitationStatusExpired  InvitationStatus = "expired"
	InvitationStatusRevoked  InvitationStatus = "revoked"
)

type UserInvitation struct {
	ID              string               `gorm:"primaryKey;type:text" json:"id"`
	AcademyID       string               `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	UserID          string               `gorm:"column:user_id;not null;type:text" json:"user_id"`
	InvitedByUserID *string              `gorm:"column:invited_by_user_id;type:text" json:"invited_by_user_id,omitempty"`
	TargetType      InvitationTargetType `gorm:"column:target_type;type:text;not null" json:"target_type"`
	TargetID        string               `gorm:"column:target_id;not null;type:text" json:"target_id"`
	Email           string               `gorm:"not null" json:"email"`
	TokenHash       string               `gorm:"column:token_hash;not null" json:"-"`
	OTPCodeHash     string               `gorm:"column:otp_code_hash;not null" json:"-"`
	OTPAttempts     int                  `gorm:"column:otp_attempts;not null;default:0" json:"otp_attempts"`
	Status          InvitationStatus     `gorm:"type:text;not null" json:"status"`
	ExpiresAt       time.Time            `gorm:"column:expires_at;not null" json:"expires_at"`
	AcceptedAt      *time.Time           `gorm:"column:accepted_at" json:"accepted_at,omitempty"`
	RevokedAt       *time.Time           `gorm:"column:revoked_at" json:"revoked_at,omitempty"`
	ResentAt        *time.Time           `gorm:"column:resent_at" json:"resent_at,omitempty"`
	ResendCount     int                  `gorm:"column:resend_count;not null;default:0" json:"resend_count"`
	CreatedAt       time.Time            `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt       time.Time            `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (UserInvitation) TableName() string {
	return "user_invitations"
}
