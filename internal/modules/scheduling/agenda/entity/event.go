package entity

import "time"

type EventType string

const (
	EventTypeTraining       EventType = "training"
	EventTypeCompetition    EventType = "competition"
	EventTypeSeminar        EventType = "seminar"
	EventTypeGraduationExam EventType = "graduation_exam"
	EventTypeGeneralEvent   EventType = "general_event"
	EventTypeBlock          EventType = "block"
)

type EventStatus string

const (
	EventStatusDraft                EventStatus = "draft"
	EventStatusScheduled            EventStatus = "scheduled"
	EventStatusOpenForCheckIn       EventStatus = "open_for_check_in"
	EventStatusInProgress           EventStatus = "in_progress"
	EventStatusAwaitingConfirmation EventStatus = "awaiting_confirmation"
	EventStatusFinalized            EventStatus = "finalized"
	EventStatusCancelled            EventStatus = "cancelled"
)

type Event struct {
	ID                      string      `gorm:"primaryKey;type:text" json:"id"`
	AcademyID               string      `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	LocationID              *string     `gorm:"column:location_id;type:text" json:"location_id,omitempty"`
	ResponsibleInstructorID *string     `gorm:"column:responsible_instructor_id;type:text" json:"responsible_instructor_id,omitempty"`
	Type                    EventType   `gorm:"type:text;not null" json:"type"`
	Status                  EventStatus `gorm:"type:text;not null" json:"status"`
	Title                   string      `gorm:"not null" json:"title"`
	Description             *string     `json:"description,omitempty"`
	Category                *string     `json:"category,omitempty"`
	CategoryAccent          *string     `gorm:"column:category_accent" json:"category_accent,omitempty"`
	StartsAt                time.Time   `gorm:"column:starts_at;not null" json:"starts_at"`
	EndsAt                  time.Time   `gorm:"column:ends_at;not null" json:"ends_at"`
	Capacity                *int        `json:"capacity,omitempty"`
	TrainingType            *string     `gorm:"column:training_type" json:"training_type,omitempty"`
	TrainingLevel           *string     `gorm:"column:training_level" json:"training_level,omitempty"`
	RecurrenceRule              *string    `gorm:"column:recurrence_rule" json:"recurrence_rule,omitempty"`
	RecurrenceLabel             *string    `gorm:"column:recurrence_label" json:"recurrence_label,omitempty"`
	RecurrenceDates             *string    `gorm:"column:recurrence_dates" json:"recurrence_dates,omitempty"`
	RecurrenceParentID          *string    `gorm:"column:recurrence_parent_id;type:text" json:"recurrence_parent_id,omitempty"`
	RecurrenceOccurrenceAt      *time.Time `gorm:"column:recurrence_occurrence_at" json:"recurrence_occurrence_at,omitempty"`
	IsRecurrenceException       bool       `gorm:"column:is_recurrence_exception;not null;default:false" json:"is_recurrence_exception"`
	RecurrenceMaterializedUntil *time.Time `gorm:"column:recurrence_materialized_until" json:"recurrence_materialized_until,omitempty"`
	ExternalLocationName    *string     `gorm:"column:external_location_name" json:"external_location_name,omitempty"`
	ExternalLocationDetails *string     `gorm:"column:external_location_details" json:"external_location_details,omitempty"`
	PublishedAt             *time.Time  `gorm:"column:published_at" json:"published_at,omitempty"`
	CancelledAt             *time.Time  `gorm:"column:cancelled_at" json:"cancelled_at,omitempty"`
	FinalizedAt             *time.Time  `gorm:"column:finalized_at" json:"finalized_at,omitempty"`
	CreatedBy               *string     `gorm:"column:created_by;type:text" json:"created_by,omitempty"`
	UpdatedBy               *string     `gorm:"column:updated_by;type:text" json:"updated_by,omitempty"`
	CreatedAt               time.Time   `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt               time.Time   `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt               *time.Time  `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}

func (Event) TableName() string {
	return "agenda_events"
}
