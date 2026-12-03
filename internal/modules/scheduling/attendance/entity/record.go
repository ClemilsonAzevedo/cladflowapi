package entity

import "time"

type RecordRole string

const (
	RecordRoleAthlete   RecordRole = "athlete"
	RecordRoleProfessor RecordRole = "professor"
	RecordRoleStaff     RecordRole = "staff"
)

type RecordStatus string

const (
	RecordStatusPending           RecordStatus = "pending"
	RecordStatusLocationValidated RecordStatus = "location_validated"
	RecordStatusConfirmed         RecordStatus = "confirmed"
	RecordStatusMissed            RecordStatus = "missed"
	RecordStatusJustifiedAbsence  RecordStatus = "justified_absence"
)

type RecordSource string

const (
	RecordSourceMobile RecordSource = "mobile"
	RecordSourceWeb    RecordSource = "web"
	RecordSourceSystem RecordSource = "system"
)

type AttendanceRecord struct {
	ID                      string       `gorm:"primaryKey;type:text" json:"id"`
	EventID                 string       `gorm:"column:event_id;not null;type:text" json:"event_id"`
	AthleteID               *string      `gorm:"column:athlete_id;type:text" json:"athlete_id,omitempty"`
	InstructorID            *string      `gorm:"column:instructor_id;type:text" json:"instructor_id,omitempty"`
	Role                    RecordRole   `gorm:"type:text;not null" json:"role"`
	Status                  RecordStatus `gorm:"type:text;not null" json:"status"`
	IsSelfRequest           bool         `gorm:"column:is_self_request;not null;default:false" json:"is_self_request"`
	PendingMarkedAt         *time.Time   `gorm:"column:pending_marked_at" json:"pending_marked_at,omitempty"`
	LocationValidatedAt     *time.Time   `gorm:"column:location_validated_at" json:"location_validated_at,omitempty"`
	ConfirmedAt             *time.Time   `gorm:"column:confirmed_at" json:"confirmed_at,omitempty"`
	ConfirmedByInstructorID *string      `gorm:"column:confirmed_by_instructor_id;type:text" json:"confirmed_by_instructor_id,omitempty"`
	JustifiedAt             *time.Time   `gorm:"column:justified_at" json:"justified_at,omitempty"`
	JustificationNote       *string      `gorm:"column:justification_note" json:"justification_note,omitempty"`
	LastValidatedLatitude   *float64     `gorm:"column:last_validated_latitude;type:numeric(10,7)" json:"last_validated_latitude,omitempty"`
	LastValidatedLongitude  *float64     `gorm:"column:last_validated_longitude;type:numeric(10,7)" json:"last_validated_longitude,omitempty"`
	DistanceMeters          *int         `gorm:"column:distance_meters" json:"distance_meters,omitempty"`
	Source                  RecordSource `gorm:"type:text;not null" json:"source"`
	ClientMutationID        *string      `gorm:"column:client_mutation_id" json:"client_mutation_id,omitempty"`
	CreatedAt               time.Time    `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt               time.Time    `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (AttendanceRecord) TableName() string {
	return "attendance_records"
}
