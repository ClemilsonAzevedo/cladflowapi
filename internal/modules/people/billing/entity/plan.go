package entity

import "time"

type MembershipPlan struct {
	ID         string    `gorm:"primaryKey;type:text" json:"id"`
	AcademyID  string    `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	Name       string    `gorm:"not null" json:"name"`
	Amount     int       `gorm:"not null" json:"amount"`
	Currency   string    `gorm:"not null;default:'AOA'" json:"currency"`
	BillingDay int       `gorm:"column:billing_day;not null" json:"billing_day"`
	IsActive   bool      `gorm:"column:is_active;not null;default:true" json:"is_active"`
	CreatedAt  time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (MembershipPlan) TableName() string {
	return "membership_plans"
}
