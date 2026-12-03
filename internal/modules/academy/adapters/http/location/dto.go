package location

type envelope struct {
	Data any `json:"data"`
}

func wrap(data any) envelope {
	return envelope{Data: data}
}

type addressPayload struct {
	Formatted    string  `json:"formatted"`
	Street       *string `json:"street,omitempty"`
	Neighborhood *string `json:"neighborhood,omitempty"`
	City         string  `json:"city"`
	Province     *string `json:"province,omitempty"`
	Country      string  `json:"country"`
	PostalCode   *string `json:"postalCode,omitempty"`
	PlaceID      *string `json:"placeId,omitempty"`
}

type CreateLocationRequest struct {
	// AcademyID é ignorado se enviado — o tenant é sempre o do JWT.
	Name                   string          `json:"name"`
	Type                   string          `json:"type"`
	Address                string          `json:"address"`
	City                   *string         `json:"city,omitempty"`
	Province               *string         `json:"province,omitempty"`
	Country                *string         `json:"country,omitempty"`
	Latitude               *float64        `json:"latitude,omitempty"`
	Longitude              *float64        `json:"longitude,omitempty"`
	AttendanceRadiusMeters int             `json:"attendanceRadiusMeters"`
	Description            *string         `json:"description,omitempty"`
	AddressDetails         *addressPayload `json:"addressDetails,omitempty"`
}

type UpdateLocationRequest struct {
	Name                   *string         `json:"name,omitempty"`
	Type                   *string         `json:"type,omitempty"`
	Address                *string         `json:"address,omitempty"`
	City                   *string         `json:"city,omitempty"`
	Province               *string         `json:"province,omitempty"`
	Country                *string         `json:"country,omitempty"`
	Latitude               *float64        `json:"latitude,omitempty"`
	Longitude              *float64        `json:"longitude,omitempty"`
	AttendanceRadiusMeters *int            `json:"attendanceRadiusMeters,omitempty"`
	Description            *string         `json:"description,omitempty"`
	AddressDetails         *addressPayload `json:"addressDetails,omitempty"`
	IsActive               *bool           `json:"isActive,omitempty"`
}

type locationResponse struct {
	ID                     string          `json:"id"`
	AcademyID              string          `json:"academyId"`
	Name                   string          `json:"name"`
	Type                   string          `json:"type"`
	Address                string          `json:"address"`
	City                   *string         `json:"city,omitempty"`
	Province               *string         `json:"province,omitempty"`
	Country                string          `json:"country"`
	Latitude               *float64        `json:"latitude,omitempty"`
	Longitude              *float64        `json:"longitude,omitempty"`
	AttendanceRadiusMeters int             `json:"attendanceRadiusMeters"`
	Description            *string         `json:"description,omitempty"`
	IsActive               bool            `json:"isActive"`
	AddressDetails         *addressPayload `json:"addressDetails,omitempty"`
	CreatedAt              string          `json:"createdAt"`
	UpdatedAt              string          `json:"updatedAt"`
}
