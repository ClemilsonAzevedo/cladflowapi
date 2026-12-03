package agenda

type envelope struct {
	Data any `json:"data"`
}

func wrap(data any) envelope {
	return envelope{Data: data}
}

type warningPayload struct {
	Code             string `json:"code"`
	ConflictingId    string `json:"conflictingId"`
	ConflictingTitle string `json:"conflictingTitle"`
	StartsAt         string `json:"startsAt"`
	EndsAt           string `json:"endsAt"`
}

type envelopeWithWarnings struct {
	Data     any              `json:"data"`
	Warnings []warningPayload `json:"warnings,omitempty"`
}

type CreateEventRequest struct {
	// AcademyID é ignorado se enviado no body — o tenant é sempre derivado do
	// JWT (academyID em Locals).
	LocationID              *string `json:"locationId,omitempty"`
	ResponsibleInstructorID *string `json:"responsibleInstructorId,omitempty"`
	Type                    string  `json:"type"`
	Title                   string  `json:"title"`
	Description             *string `json:"description,omitempty"`
	Category                *string `json:"category,omitempty"`
	CategoryAccent          *string `json:"categoryAccent,omitempty"`
	StartsAt                string  `json:"startsAt"`
	EndsAt                  string  `json:"endsAt"`
	Capacity                *int    `json:"capacity,omitempty"`
	TrainingType            *string `json:"trainingType,omitempty"`
	TrainingLevel           *string `json:"trainingLevel,omitempty"`
	RecurrenceRule          *string `json:"recurrenceRule,omitempty"`
	RecurrenceLabel         *string `json:"recurrenceLabel,omitempty"`
	RecurrenceDates         *string `json:"recurrenceDates,omitempty"`
	ExternalLocationName    *string `json:"externalLocationName,omitempty"`
	ExternalLocationDetails *string `json:"externalLocationDetails,omitempty"`
	CreatedBy               *string `json:"createdBy,omitempty"`
}

type UpdateEventRequest struct {
	LocationID              *string `json:"locationId,omitempty"`
	ResponsibleInstructorID *string `json:"responsibleInstructorId,omitempty"`
	Type                    *string `json:"type,omitempty"`
	Title                   *string `json:"title,omitempty"`
	Description             *string `json:"description,omitempty"`
	Category                *string `json:"category,omitempty"`
	CategoryAccent          *string `json:"categoryAccent,omitempty"`
	StartsAt                *string `json:"startsAt,omitempty"`
	EndsAt                  *string `json:"endsAt,omitempty"`
	Capacity                *int    `json:"capacity,omitempty"`
	TrainingType            *string `json:"trainingType,omitempty"`
	TrainingLevel           *string `json:"trainingLevel,omitempty"`
	RecurrenceRule          *string `json:"recurrenceRule,omitempty"`
	RecurrenceLabel         *string `json:"recurrenceLabel,omitempty"`
	RecurrenceDates         *string `json:"recurrenceDates,omitempty"`
	ExternalLocationName    *string `json:"externalLocationName,omitempty"`
	ExternalLocationDetails *string `json:"externalLocationDetails,omitempty"`
	UpdatedBy               *string `json:"updatedBy,omitempty"`
}

type TransitionRequest struct {
	Actor *string `json:"actor,omitempty"`
}

type eventResponse struct {
	ID                      string  `json:"id"`
	AcademyID               string  `json:"academyId"`
	LocationID              *string `json:"locationId,omitempty"`
	ResponsibleInstructorID *string `json:"responsibleInstructorId,omitempty"`
	Type                    string  `json:"type"`
	Status                  string  `json:"status"`
	Title                   string  `json:"title"`
	Description             *string `json:"description,omitempty"`
	Category                *string `json:"category,omitempty"`
	CategoryAccent          *string `json:"categoryAccent,omitempty"`
	StartsAt                string  `json:"startsAt"`
	EndsAt                  string  `json:"endsAt"`
	Capacity                *int    `json:"capacity,omitempty"`
	TrainingType            *string `json:"trainingType,omitempty"`
	TrainingLevel           *string `json:"trainingLevel,omitempty"`
	RecurrenceRule          *string `json:"recurrenceRule,omitempty"`
	RecurrenceLabel         *string `json:"recurrenceLabel,omitempty"`
	RecurrenceDates         *string `json:"recurrenceDates,omitempty"`
	RecurrenceParentID      *string `json:"recurrenceParentId,omitempty"`
	RecurrenceOccurrenceAt  *string `json:"recurrenceOccurrenceAt,omitempty"`
	IsRecurrenceException   bool    `json:"isRecurrenceException"`
	ExternalLocationName    *string `json:"externalLocationName,omitempty"`
	ExternalLocationDetails *string `json:"externalLocationDetails,omitempty"`
	PublishedAt             *string `json:"publishedAt,omitempty"`
	CancelledAt             *string `json:"cancelledAt,omitempty"`
	FinalizedAt             *string `json:"finalizedAt,omitempty"`
	CreatedAt               string  `json:"createdAt"`
	UpdatedAt               string  `json:"updatedAt"`
}

type participantResponse struct {
	ID                     string  `json:"id"`
	EventID                string  `json:"eventId"`
	AthleteID              *string `json:"athleteId,omitempty"`
	InstructorID           *string `json:"instructorId,omitempty"`
	Role                   string  `json:"role"`
	IsResponsibleProfessor bool    `json:"isResponsibleProfessor"`
	EligibilityStatus      string  `json:"eligibilityStatus"`
	CreatedAt              string  `json:"createdAt"`
	UpdatedAt              string  `json:"updatedAt"`
}

type eventDetailResponse struct {
	Event        eventResponse         `json:"event"`
	Participants []participantResponse `json:"participants"`
}
