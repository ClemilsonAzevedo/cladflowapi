package entity

type LocationLink struct {
	InstructorID string `gorm:"column:instructor_id;primaryKey;type:text" json:"instructor_id"`
	LocationID   string `gorm:"column:location_id;primaryKey;type:text" json:"location_id"`
}

func (LocationLink) TableName() string {
	return "instructor_locations"
}
