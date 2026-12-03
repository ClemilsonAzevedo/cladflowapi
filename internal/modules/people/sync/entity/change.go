package entity

import (
	"encoding/json"
	"time"
)

type Operation string

const (
	OperationCreated Operation = "created"
	OperationUpdated Operation = "updated"
	OperationDeleted Operation = "deleted"
)

type SyncChange struct {
	Seq        uint64          `gorm:"column:seq;primaryKey;autoIncrement" json:"seq"`
	AcademyID  string          `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	Domain     string          `gorm:"not null" json:"domain"`
	EntityType string          `gorm:"column:entity_type;not null" json:"entity_type"`
	EntityID   string          `gorm:"column:entity_id;not null;type:text" json:"entity_id"`
	Operation  Operation       `gorm:"type:text;not null" json:"operation"`
	ChangedAt  time.Time       `gorm:"column:changed_at;not null" json:"changed_at"`
	Payload    json.RawMessage `gorm:"type:jsonb" json:"payload,omitempty"`
}

func (SyncChange) TableName() string {
	return "sync_changes"
}
