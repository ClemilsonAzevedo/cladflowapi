package entity

import "time"

type RecipientStatus string

const (
	RecipientStatusQueued RecipientStatus = "queued"
	RecipientStatusSent   RecipientStatus = "sent"
	RecipientStatusFailed RecipientStatus = "failed"
	RecipientStatusRead   RecipientStatus = "read"
)

type CommunicationRecipient struct {
	ID              string          `gorm:"primaryKey;type:text" json:"id"`
	CommunicationID string          `gorm:"column:communication_id;not null;type:text" json:"communication_id"`
	AthleteID       *string         `gorm:"column:athlete_id;type:text" json:"athlete_id,omitempty"`
	UserID          *string         `gorm:"column:user_id;type:text" json:"user_id,omitempty"`
	Status          RecipientStatus `gorm:"type:text;not null" json:"status"`
	SentAt          *time.Time      `gorm:"column:sent_at" json:"sent_at,omitempty"`
	ReadAt          *time.Time      `gorm:"column:read_at" json:"read_at,omitempty"`
	CreatedAt       time.Time       `gorm:"column:created_at;not null" json:"created_at"`
}

func (CommunicationRecipient) TableName() string {
	return "communication_recipients"
}
