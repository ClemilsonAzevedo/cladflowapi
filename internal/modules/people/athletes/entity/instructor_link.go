package entity

import "time"

type InstructorRelationshipType string

const (
	InstructorRelationshipTypeResponsible InstructorRelationshipType = "responsible"
	InstructorRelationshipTypeAssistant   InstructorRelationshipType = "assistant"
)

type AthleteInstructor struct {
	AthleteID        string                     `gorm:"column:athlete_id;primaryKey;type:text" json:"athlete_id"`
	InstructorID     string                     `gorm:"column:instructor_id;primaryKey;type:text" json:"instructor_id"`
	RelationshipType InstructorRelationshipType `gorm:"column:relationship_type;type:text;primaryKey" json:"relationship_type"`
	CreatedAt        time.Time                  `gorm:"column:created_at;not null" json:"created_at"`
}

func (AthleteInstructor) TableName() string {
	return "athlete_instructors"
}
