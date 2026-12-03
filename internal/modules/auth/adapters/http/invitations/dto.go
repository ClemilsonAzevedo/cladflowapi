package invitations

type envelope struct {
	Data any `json:"data"`
}

func wrap(data any) envelope {
	return envelope{Data: data}
}

type CreateInvitationRequest struct {
	TargetType string `json:"targetType"`
	Email      string `json:"email"`
	Name       string `json:"name"`

	PlanID                  string   `json:"planId,omitempty"`
	LocationID              string   `json:"locationId,omitempty"`
	ResponsibleInstructorID string   `json:"responsibleInstructorId,omitempty"`
	Code                    *string  `json:"code,omitempty"`
	Status                  string   `json:"status,omitempty"`
	Belt                    string   `json:"belt,omitempty"`
	Degree                  int      `json:"degree,omitempty"`
	BirthDate               *string  `json:"birthDate,omitempty"`
	JoinedAt                *string  `json:"joinedAt,omitempty"`
	WeightKg                *float64 `json:"weightKg,omitempty"`
	HeightCM                *int     `json:"heightCm,omitempty"`
	Phone                   *string  `json:"phone,omitempty"`
	GuardianName            *string  `json:"guardianName,omitempty"`
	NationalIDNumber        *string  `json:"nationalIdNumber,omitempty"`
	Address                 *string  `json:"address,omitempty"`
	Notes                   *string  `json:"notes,omitempty"`

	LocationIDs []string `json:"locationIds,omitempty"`
}

type invitationResponse struct {
	ID          string  `json:"id"`
	AcademyID   string  `json:"academyId"`
	UserID      string  `json:"userId"`
	TargetType  string  `json:"targetType"`
	TargetID    string  `json:"targetId"`
	Email       string  `json:"email"`
	Status      string  `json:"status"`
	ExpiresAt   string  `json:"expiresAt"`
	AcceptedAt  *string `json:"acceptedAt,omitempty"`
	RevokedAt   *string `json:"revokedAt,omitempty"`
	ResentAt    *string `json:"resentAt,omitempty"`
	ResendCount int     `json:"resendCount"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

type listInvitationsResponse struct {
	Invitations []invitationResponse `json:"invitations"`
}
