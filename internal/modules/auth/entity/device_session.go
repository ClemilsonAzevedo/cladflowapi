package entity

import "time"

type DevicePlatform string

const (
	DevicePlatformWeb     DevicePlatform = "web"
	DevicePlatformIOS     DevicePlatform = "ios"
	DevicePlatformAndroid DevicePlatform = "android"
)

type DeviceSession struct {
	ID               string         `gorm:"primaryKey;type:text" json:"id"`
	UserID           string         `gorm:"column:user_id;not null;type:text" json:"user_id"`
	RefreshTokenHash string         `gorm:"column:refresh_token_hash;not null" json:"-"`
	DeviceName       *string        `gorm:"column:device_name" json:"device_name,omitempty"`
	Platform         DevicePlatform `gorm:"type:text;not null" json:"platform"`
	IPAddress        *string        `gorm:"column:ip_address;type:inet" json:"ip_address,omitempty"`
	UserAgent        *string        `gorm:"column:user_agent" json:"user_agent,omitempty"`
	RememberMe       bool           `gorm:"column:remember_me;not null;default:false" json:"remember_me"`
	LastSeenAt       *time.Time     `gorm:"column:last_seen_at" json:"last_seen_at,omitempty"`
	ExpiresAt        time.Time      `gorm:"column:expires_at;not null" json:"expires_at"`
	RevokedAt        *time.Time     `gorm:"column:revoked_at" json:"revoked_at,omitempty"`
	CreatedAt        time.Time      `gorm:"column:created_at;not null" json:"created_at"`
}

func (DeviceSession) TableName() string {
	return "device_sessions"
}
