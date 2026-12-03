package entity

import "time"

type AcademyStatus string

const (
	AcademyStatusActive    AcademyStatus = "active"
	AcademyStatusSuspended AcademyStatus = "suspended"
)

type Academy struct {
	ID             string        `gorm:"primaryKey;type:text" json:"id"`
	Name           string        `gorm:"not null" json:"name"`
	LegalName      *string       `gorm:"column:legal_name" json:"legal_name,omitempty"`
	Slug           *string       `gorm:"uniqueIndex" json:"slug,omitempty"`
	Description    *string       `json:"description,omitempty"`
	Email          *string       `json:"email,omitempty"`
	Phone          *string       `json:"phone,omitempty"`
	Timezone       string        `gorm:"not null;default:'Africa/Luanda'" json:"timezone"`
	Status         AcademyStatus `gorm:"type:text;not null;default:'active'" json:"status"`
	Address        *string       `json:"address,omitempty"`
	City           *string       `json:"city,omitempty"`
	Province       *string       `json:"province,omitempty"`
	Country        string        `gorm:"not null;default:'AO'" json:"country"`
	Latitude       *float64      `gorm:"type:numeric(10,7)" json:"latitude,omitempty"`
	Longitude      *float64      `gorm:"type:numeric(10,7)" json:"longitude,omitempty"`
	AddressDetails *Address      `gorm:"column:address_details;type:jsonb;serializer:json" json:"address_details,omitempty"`
	OpeningHours   []OpeningHour `gorm:"column:opening_hours;type:jsonb;serializer:json;not null;default:'[]'" json:"opening_hours"`
	CreatedAt      time.Time     `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time     `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (Academy) TableName() string {
	return "academies"
}
