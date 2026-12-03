package entity

import (
	"encoding/json"
	"time"
)

type AuditLog struct {
	ID          string          `gorm:"primaryKey;type:text" json:"id"`
	AcademyID   *string         `gorm:"column:academy_id;type:text" json:"academy_id,omitempty"`
	ActorUserID *string         `gorm:"column:actor_user_id;type:text" json:"actor_user_id,omitempty"`
	Action      string          `gorm:"not null" json:"action"`
	EntityType  string          `gorm:"column:entity_type;not null" json:"entity_type"`
	EntityID    *string         `gorm:"column:entity_id;type:text" json:"entity_id,omitempty"`
	Metadata    json.RawMessage `gorm:"type:jsonb;not null;default:'{}'" json:"metadata"`
	CreatedAt   time.Time       `gorm:"column:created_at;not null" json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}
