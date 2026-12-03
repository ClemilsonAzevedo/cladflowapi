package entity

import "time"

type ContentPage struct {
	ID          string    `gorm:"primaryKey;type:text" json:"id"`
	AcademyID   string    `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	Key         string    `gorm:"not null" json:"key"`
	Title       string    `gorm:"not null" json:"title"`
	Body        string    `gorm:"not null" json:"body"`
	IsPublished bool      `gorm:"column:is_published;not null;default:true" json:"is_published"`
	UpdatedBy   *string   `gorm:"column:updated_by;type:text" json:"updated_by,omitempty"`
	CreatedAt   time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (ContentPage) TableName() string {
	return "content_pages"
}
