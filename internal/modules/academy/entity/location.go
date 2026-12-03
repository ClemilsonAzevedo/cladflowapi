package entity

import "time"

type LocationType string

const (
	LocationTypeAcademy  LocationType = "academy"
	LocationTypeEvent    LocationType = "event"
	LocationTypeExternal LocationType = "external"
	LocationTypePark     LocationType = "park"
)

type Location struct {
	ID                     string       `gorm:"primaryKey;type:text" json:"id"`
	AcademyID              string       `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	Name                   string       `gorm:"not null" json:"name"`
	Type                   LocationType `gorm:"type:text;not null" json:"type"`
	Address                string       `gorm:"not null" json:"address"`
	City                   *string      `json:"city,omitempty"`
	Province               *string      `json:"province,omitempty"`
	Country                string       `gorm:"not null;default:'AO'" json:"country"`
	Latitude               *float64     `gorm:"type:numeric(10,7)" json:"latitude,omitempty"`
	Longitude              *float64     `gorm:"type:numeric(10,7)" json:"longitude,omitempty"`
	AttendanceRadiusMeters int          `gorm:"column:attendance_radius_meters;not null" json:"attendance_radius_meters"`
	Description            *string      `json:"description,omitempty"`
	IsActive               bool         `gorm:"column:is_active;not null;default:true" json:"is_active"`
	AddressDetails         *Address     `gorm:"column:address_details;type:jsonb;serializer:json" json:"address_details,omitempty"`
	CreatedAt              time.Time    `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt              time.Time    `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (Location) TableName() string {
	return "locations"
}
