package entity

import "time"

type PaymentMethod string

const (
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodCash         PaymentMethod = "cash"
	PaymentMethodTPA          PaymentMethod = "tpa"
	PaymentMethodReference    PaymentMethod = "reference"
)

type PaymentStatus string

const (
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusScheduled PaymentStatus = "scheduled"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusVoided    PaymentStatus = "voided"
)

type Payment struct {
	ID           string        `gorm:"primaryKey;type:text" json:"id"`
	AcademyID    string        `gorm:"column:academy_id;not null;type:text" json:"academy_id"`
	ChargeID     string        `gorm:"column:charge_id;not null;type:text" json:"charge_id"`
	AthleteID    string        `gorm:"column:athlete_id;not null;type:text" json:"athlete_id"`
	Amount       int           `gorm:"not null" json:"amount"`
	Currency     string        `gorm:"not null;default:'AOA'" json:"currency"`
	Method       PaymentMethod `gorm:"type:text;not null" json:"method"`
	Reference    *string       `json:"reference,omitempty"`
	Status       PaymentStatus `gorm:"type:text;not null" json:"status"`
	PaidAt       *time.Time    `gorm:"column:paid_at" json:"paid_at,omitempty"`
	RegisteredBy *string       `gorm:"column:registered_by;type:text" json:"registered_by,omitempty"`
	CreatedAt    time.Time     `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt    time.Time     `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (Payment) TableName() string {
	return "payments"
}
