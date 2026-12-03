package entity

import "time"

type ChargeStatus string

const (
	ChargeStatusPaid      ChargeStatus = "paid"
	ChargeStatusDueSoon   ChargeStatus = "due_soon"
	ChargeStatusOverdue   ChargeStatus = "overdue"
	ChargeStatusCancelled ChargeStatus = "cancelled"
)

type MembershipCharge struct {
	ID             string       `gorm:"primaryKey;type:text" json:"id"`
	AcademyID      string       `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	AthleteID      string       `gorm:"column:athlete_id;not null;type:text" json:"athlete_id"`
	MembershipID   *string      `gorm:"column:membership_id;type:text" json:"membership_id,omitempty"`
	ReferenceMonth time.Time    `gorm:"column:reference_month;type:date;not null" json:"reference_month"`
	Amount         int          `gorm:"not null" json:"amount"`
	Currency       string       `gorm:"not null;default:'AOA'" json:"currency"`
	Status         ChargeStatus `gorm:"type:text;not null" json:"status"`
	DueDate        time.Time    `gorm:"column:due_date;type:date;not null" json:"due_date"`
	PaidAt         *time.Time   `gorm:"column:paid_at" json:"paid_at,omitempty"`
	Description    *string      `json:"description,omitempty"`
	CreatedAt      time.Time    `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time    `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (MembershipCharge) TableName() string {
	return "membership_charges"
}
