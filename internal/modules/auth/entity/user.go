package entity

import "time"

type UserStatus string
type UserPlatformRole string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInvited  UserStatus = "invited"
	UserStatusDisabled UserStatus = "disabled"

	UserPlatformRoleUser       UserPlatformRole = "user"
	UserPlatformRoleSuperAdmin UserPlatformRole = "superadmin"
)

type User struct {
	ID              string           `gorm:"primaryKey;type:text" json:"id"`
	Name            string           `gorm:"not null" json:"name"`
	Email           string           `gorm:"not null;uniqueIndex" json:"email"`
	PasswordHash    string           `gorm:"column:password_hash;not null" json:"-"`
	Status          UserStatus       `gorm:"type:text;not null;default:'active'" json:"status"`
	PlatformRole    UserPlatformRole `gorm:"column:platform_role;type:text;not null;default:'user'" json:"platform_role"`
	EmailVerifiedAt *time.Time       `gorm:"column:email_verified_at" json:"email_verified_at,omitempty"`
	LastLoginAt     *time.Time       `gorm:"column:last_login_at" json:"last_login_at,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
