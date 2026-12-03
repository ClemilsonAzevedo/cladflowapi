package entity

import "time"

type Channel string

const (
	ChannelPush     Channel = "push"
	ChannelEmail    Channel = "email"
	ChannelWhatsApp Channel = "whatsapp"
	ChannelInApp    Channel = "in_app"
)

type AudienceType string

const (
	AudienceTypeAll              AudienceType = "all"
	AudienceTypeLocation         AudienceType = "location"
	AudienceTypeBelt             AudienceType = "belt"
	AudienceTypeMembershipStatus AudienceType = "membership_status"
	AudienceTypeCustom           AudienceType = "custom"
)

type CommunicationStatus string

const (
	CommunicationStatusDraft     CommunicationStatus = "draft"
	CommunicationStatusScheduled CommunicationStatus = "scheduled"
	CommunicationStatusSent      CommunicationStatus = "sent"
	CommunicationStatusCancelled CommunicationStatus = "cancelled"
)

type Communication struct {
	ID           string              `gorm:"primaryKey;type:text" json:"id"`
	AcademyID    string              `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	Title        string              `gorm:"not null" json:"title"`
	Summary      *string             `json:"summary,omitempty"`
	Body         string              `gorm:"not null" json:"body"`
	Channel      Channel             `gorm:"type:text;not null" json:"channel"`
	AudienceType AudienceType        `gorm:"column:audience_type;type:text;not null" json:"audience_type"`
	Status       CommunicationStatus `gorm:"type:text;not null" json:"status"`
	ScheduledAt  *time.Time          `gorm:"column:scheduled_at" json:"scheduled_at,omitempty"`
	SentAt       *time.Time          `gorm:"column:sent_at" json:"sent_at,omitempty"`
	CreatedBy    *string             `gorm:"column:created_by;type:text" json:"created_by,omitempty"`
	CreatedAt    time.Time           `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt    time.Time           `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (Communication) TableName() string {
	return "communications"
}
