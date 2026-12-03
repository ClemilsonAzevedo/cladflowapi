package entity

import "time"

type LoginCodePurpose string

const (
	LoginCodePurposeSignIn           LoginCodePurpose = "sign_in"
	LoginCodePurposeInvitationAccept LoginCodePurpose = "invitation_accept"
	LoginCodePurposeForgotPassword   LoginCodePurpose = "forgot_password"
	LoginCodePurposeChangePassword   LoginCodePurpose = "change_password"
)

type LoginCode struct {
	ID         string           `gorm:"primaryKey;type:text" json:"id"`
	UserID     string           `gorm:"column:user_id;not null;type:text" json:"user_id"`
	CodeHash   string           `gorm:"column:code_hash;not null" json:"-"`
	Purpose    LoginCodePurpose `gorm:"type:text;not null" json:"purpose"`
	ExpiresAt  time.Time        `gorm:"column:expires_at;not null" json:"expires_at"`
	ConsumedAt *time.Time       `gorm:"column:consumed_at" json:"consumed_at,omitempty"`
	Attempts   int              `gorm:"not null;default:0" json:"attempts"`
	CreatedAt  time.Time        `gorm:"column:created_at;not null" json:"created_at"`
}

func (LoginCode) TableName() string {
	return "auth_login_codes"
}
