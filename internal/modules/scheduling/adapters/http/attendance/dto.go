package attendance

type envelope struct {
	Data    any  `json:"data"`
	Warning *any `json:"warning,omitempty"`
}

func wrap(data any) envelope {
	return envelope{Data: data}
}

type CheckInRequest struct {
	AthleteID        string  `json:"athleteId"`
	InstructorID     string  `json:"instructorId,omitempty"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	Source           *string `json:"source,omitempty"`
	ClientMutationID *string `json:"clientMutationId,omitempty"`
}

type ConfirmRequest struct {
	ConfirmedByInstructorID *string `json:"confirmedByInstructorId,omitempty"`
}

type JustifyRequest struct {
	Note *string `json:"note,omitempty"`
}

type recordResponse struct {
	ID                      string   `json:"id"`
	EventID                 string   `json:"eventId"`
	AthleteID               *string  `json:"athleteId,omitempty"`
	InstructorID            *string  `json:"instructorId,omitempty"`
	Role                    string   `json:"role"`
	Status                  string   `json:"status"`
	IsSelfRequest           bool     `json:"isSelfRequest"`
	PendingMarkedAt         *string  `json:"pendingMarkedAt,omitempty"`
	LocationValidatedAt     *string  `json:"locationValidatedAt,omitempty"`
	ConfirmedAt             *string  `json:"confirmedAt,omitempty"`
	ConfirmedByInstructorID *string  `json:"confirmedByInstructorId,omitempty"`
	JustifiedAt             *string  `json:"justifiedAt,omitempty"`
	JustificationNote       *string  `json:"justificationNote,omitempty"`
	LastValidatedLatitude   *float64 `json:"lastValidatedLatitude,omitempty"`
	LastValidatedLongitude  *float64 `json:"lastValidatedLongitude,omitempty"`
	DistanceMeters          *int     `json:"distanceMeters,omitempty"`
	Source                  string   `json:"source"`
	ClientMutationID        *string  `json:"clientMutationId,omitempty"`
	CreatedAt               string   `json:"createdAt"`
	UpdatedAt               string   `json:"updatedAt"`
}

type checkInResponse struct {
	Record  recordResponse `json:"record"`
	Warning *string        `json:"warning,omitempty"`
}

type athleteSummaryResponse struct {
	AthleteID         string `json:"athleteId"`
	From              string `json:"from"`
	To                string `json:"to"`
	Total             int    `json:"total"`
	Confirmed         int    `json:"confirmed"`
	LocationValidated int    `json:"locationValidated"`
	Pending           int    `json:"pending"`
	Missed            int    `json:"missed"`
	JustifiedAbsence  int    `json:"justifiedAbsence"`
	AttendanceRate    int    `json:"attendanceRate"`
}
