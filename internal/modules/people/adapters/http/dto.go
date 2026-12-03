package people

type envelope struct {
	Data any `json:"data"`
}

func wrap(data any) envelope {
	return envelope{Data: data}
}

type athletePayload struct {
	ID                      string   `json:"id"`
	UserID                  *string  `json:"userId,omitempty"`
	Name                    string   `json:"name"`
	Code                    string   `json:"code"`
	Status                  string   `json:"status"`
	Belt                    string   `json:"belt"`
	Degree                  int      `json:"degree"`
	BirthDate               string   `json:"birthDate"`
	JoinedAt                string   `json:"joinedAt"`
	Email                   string   `json:"email"`
	Phone                   string   `json:"phone"`
	GuardianName            *string  `json:"guardianName,omitempty"`
	NationalIDNumber        *string  `json:"nationalIdNumber,omitempty"`
	Address                 string   `json:"address"`
	WeightKg                *float64 `json:"weightKg,omitempty"`
	HeightCm                *int     `json:"heightCm,omitempty"`
	ResponsibleInstructorID string   `json:"responsibleInstructorId"`
	LocationID              string   `json:"locationId"`
	MembershipStatus        string   `json:"membershipStatus"`
	MonthlyFee              int      `json:"monthlyFee"`
	AttendanceRate30d       int      `json:"attendanceRate30d"`
	Absences30d             int      `json:"absences30d"`
	Notes                   []string `json:"notes"`
	Tags                    []string `json:"tags"`
}

type instructorPayload struct {
	ID               string   `json:"id"`
	UserID           string   `json:"userId"`
	Name             string   `json:"name"`
	Email            string   `json:"email"`
	Phone            string   `json:"phone"`
	BirthDate        string   `json:"birthDate"`
	NationalIDNumber string   `json:"nationalIdNumber"`
	Address          string   `json:"address"`
	Status           string   `json:"status"`
	Belt             string   `json:"belt"`
	Degree           int      `json:"degree"`
	Specialties      []string `json:"specialties"`
	LocationIDs      []string `json:"locationIds"`
	AssignedEventIDs []string `json:"assignedEventIds"`
	AthleteIDs       []string `json:"athleteIds"`
}

type membershipPlanPayload struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Amount     int    `json:"amount"`
	Currency   string `json:"currency"`
	BillingDay int    `json:"billingDay"`
}

type staffPayload struct {
	ID        string  `json:"id"`
	UserID    string  `json:"userId"`
	Name      string  `json:"name"`
	Role      string  `json:"role"`
	Email     string  `json:"email"`
	Phone     *string `json:"phone,omitempty"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"createdAt"`
}

type membershipPayload struct {
	ID                string  `json:"id"`
	AthleteID         string  `json:"athleteId"`
	ChargeType        string  `json:"chargeType"`
	PlanName          string  `json:"planName"`
	Amount            int     `json:"amount"`
	Currency          string  `json:"currency"`
	Status            string  `json:"status"`
	DueDate           string  `json:"dueDate"`
	NextDueDate       string  `json:"nextDueDate"`
	LastPaymentAt     *string `json:"lastPaymentAt,omitempty"`
	OutstandingAmount int     `json:"outstandingAmount"`
}

type paymentPayload struct {
	ID               string `json:"id"`
	AthleteID        string `json:"athleteId"`
	MembershipID     string `json:"membershipId"`
	Amount           int    `json:"amount"`
	Currency         string `json:"currency"`
	Method           string `json:"method"`
	Reference        string `json:"reference"`
	PaidAt           string `json:"paidAt"`
	Status           string `json:"status"`
	ProofFileName    string `json:"proofFileName,omitempty"`
	ProofViewURL     string `json:"proofViewUrl,omitempty"`
	ProofDownloadURL string `json:"proofDownloadUrl,omitempty"`
}

type billingOverviewPayload struct {
	Memberships []membershipPayload `json:"memberships"`
	Payments    []paymentPayload    `json:"payments"`
	Athletes    []athletePayload    `json:"athletes"`
}

type RegisterPaymentRequest struct {
	AthleteID      string `json:"athleteId"`
	MembershipID   string `json:"membershipId"`
	PlanID         string `json:"planId"`
	ReferenceMonth string `json:"referenceMonth"`
	Amount         int    `json:"amount"`
	Currency       string `json:"currency"`
	Method         string `json:"method"`
	Reference      string `json:"reference"`
	PaidAt         string `json:"paidAt"`
}

type graduationPayload struct {
	ID            string  `json:"id"`
	AthleteID     string  `json:"athleteId"`
	Belt          string  `json:"belt"`
	Degree        int     `json:"degree"`
	AwardType     string  `json:"awardType"`
	ProfessorName string  `json:"professorName"`
	AcademyName   string  `json:"academyName"`
	AwardedAt     string  `json:"awardedAt"`
	Notes         *string `json:"notes,omitempty"`
}

type CreateGraduationRequest struct {
	AthleteID     string  `json:"athleteId"`
	Belt          string  `json:"belt"`
	Degree        int     `json:"degree"`
	AwardType     string  `json:"awardType"`
	ProfessorName string  `json:"professorName"`
	AcademyName   string  `json:"academyName"`
	AwardedAt     string  `json:"awardedAt"`
	Notes         *string `json:"notes,omitempty"`
}

type communicationPayload struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Summary      string  `json:"summary"`
	Channel      string  `json:"channel"`
	Audience     string  `json:"audience"`
	Status       string  `json:"status"`
	TemplateName string  `json:"templateName"`
	ScheduledAt  *string `json:"scheduledAt,omitempty"`
	SentAt       *string `json:"sentAt,omitempty"`
}

type CreateCommunicationRequest struct {
	Title       string  `json:"title"`
	Summary     string  `json:"summary"`
	Channel     string  `json:"channel"`
	Audience    string  `json:"audience"`
	Status      string  `json:"status"`
	ScheduledAt *string `json:"scheduledAt,omitempty"`
}

type reportMetricPayload struct {
	ID          string              `json:"id"`
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Value       int                 `json:"value"`
	Unit        string              `json:"unit"`
	Trend       int                 `json:"trend"`
	Series      []reportSeriesPoint `json:"series"`
}

type reportSeriesPoint struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

type UpdateAthleteRequest struct {
	Name                    *string  `json:"name,omitempty"`
	Status                  *string  `json:"status,omitempty"`
	Belt                    *string  `json:"belt,omitempty"`
	Degree                  *int     `json:"degree,omitempty"`
	BirthDate               *string  `json:"birthDate,omitempty"`
	Email                   *string  `json:"email,omitempty"`
	Phone                   *string  `json:"phone,omitempty"`
	GuardianName            *string  `json:"guardianName,omitempty"`
	NationalIDNumber        *string  `json:"nationalIdNumber,omitempty"`
	Address                 *string  `json:"address,omitempty"`
	WeightKg                *float64 `json:"weightKg,omitempty"`
	HeightCm                *int     `json:"heightCm,omitempty"`
	LocationID              *string  `json:"locationId,omitempty"`
	ResponsibleInstructorID *string  `json:"responsibleInstructorId,omitempty"`
}

type UpdateInstructorRequest struct {
	Name        *string   `json:"name,omitempty"`
	Status      *string   `json:"status,omitempty"`
	Belt        *string   `json:"belt,omitempty"`
	Degree      *int      `json:"degree,omitempty"`
	LocationIDs *[]string `json:"locationIds,omitempty"`
}

type PromoteAthleteRequest struct {
	AthleteID   string   `json:"athleteId"`
	LocationIDs []string `json:"locationIds"`
}

type athleteProfileGraduationPayload struct {
	ID            string  `json:"id"`
	Belt          string  `json:"belt"`
	Degree        int     `json:"degree"`
	AwardType     string  `json:"awardType"`
	ProfessorName string  `json:"professorName"`
	AcademyName   string  `json:"academyName"`
	AwardedAt     string  `json:"awardedAt"`
	Notes         *string `json:"notes,omitempty"`
}

type athleteProfilePayload struct {
	ID                   string                            `json:"id"`
	AcademyID            string                            `json:"academyId"`
	Name                 string                            `json:"name"`
	Status               string                            `json:"status"`
	Badge                string                            `json:"badge"`
	Belt                 string                            `json:"belt"`
	Degree               int                               `json:"degree"`
	Weight               int                               `json:"weight"`
	Height               int                               `json:"height"`
	JoinDate             string                            `json:"joinDate"`
	Academy              string                            `json:"academy"`
	Phone                *string                           `json:"phone,omitempty"`
	Email                *string                           `json:"email,omitempty"`
	BirthDate            *string                           `json:"birthDate,omitempty"`
	MonthlyPaymentStatus string                            `json:"monthlyPaymentStatus"`
	AcademyLocation      *academyLocationPayload           `json:"academyLocation,omitempty"`
	Graduations          []athleteProfileGraduationPayload `json:"graduations"`
}

type instructorProfilePayload struct {
	ID          string   `json:"id"`
	AcademyID   string   `json:"academyId"`
	AcademyName string   `json:"academyName"`
	Name        string   `json:"name"`
	Badge       string   `json:"badge"`
	Belt        string   `json:"belt"`
	Degree      int      `json:"degree"`
	Email       *string  `json:"email,omitempty"`
	Phone       *string  `json:"phone,omitempty"`
	JoinDate    string   `json:"joinDate"`
	LocationIDs []string `json:"locationIds"`
}

type academyLocationPayload struct {
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	RadiusMeters int     `json:"radiusMeters"`
	Address      string  `json:"address"`
}
