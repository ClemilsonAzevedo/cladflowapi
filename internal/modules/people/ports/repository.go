package ports

import "context"

type AthleteListItem struct {
	ID                      string
	UserID                  *string
	PrimaryLocationID       *string
	ResponsibleInstructorID *string
	Code                    string
	Name                    string
	Status                  string
	Belt                    string
	Degree                  int
	BirthDate               *string
	JoinedAt                string
	Email                   *string
	Phone                   *string
	GuardianName            *string
	NationalIDNumber        *string
	Address                 *string
	WeightKg                *float64
	HeightCm                *int
	MembershipStatus        *string
	MonthlyFee              *int
}

type InstructorListItem struct {
	ID               string
	UserID           *string
	Name             string
	Email            *string
	Phone            *string
	BirthDate        *string
	NationalIDNumber *string
	Address          *string
	Status           string
	Belt             string
	Degree           int
	LocationIDs      []string
	AssignedEventIDs []string
	AthleteIDs       []string
}

type MembershipPlanItem struct {
	ID         string
	Name       string
	Amount     int
	Currency   string
	BillingDay int
}

type StaffListItem struct {
	ID        string
	UserID    string
	Name      string
	Role      string
	Email     string
	Phone     *string
	Status    string
	CreatedAt string
}

type MembershipItem struct {
	ID                string
	AthleteID         string
	ChargeType        string
	PlanName          string
	Amount            int
	Currency          string
	Status            string
	DueDate           string
	NextDueDate       string
	LastPaymentAt     *string
	OutstandingAmount int
}

type PaymentItem struct {
	ID            string
	AthleteID     string
	MembershipID  string
	Amount        int
	Currency      string
	Method        string
	Reference     string
	PaidAt        string
	Status        string
	ProofFileName string
	ProofFilePath string
	ProofMimeType string
	ProofFileSize int64
}

type PaymentProofItem struct {
	PaymentID string
	FileName  string
	FilePath  string
	MimeType  string
	FileSize  int64
}

type BillingOverview struct {
	Memberships []MembershipItem
	Payments    []PaymentItem
	Athletes    []AthleteListItem
}

type RegisterPaymentInput struct {
	AthleteID      string
	MembershipID   string
	PlanID         string
	ReferenceMonth string
	Amount         int
	Currency       string
	Method         string
	Reference      string
	PaidAt         string
	RegisteredBy   *string
	ProofFileName  string
	ProofFilePath  string
	ProofMimeType  string
	ProofFileSize  int64
}

type GraduationItem struct {
	ID            string
	AthleteID     string
	Belt          string
	Degree        int
	AwardType     string
	ProfessorName string
	AcademyName   string
	AwardedAt     string
	Notes         *string
}

type CreateGraduationInput struct {
	AthleteID     string
	Belt          string
	Degree        int
	AwardType     string
	ProfessorName string
	AcademyName   string
	AwardedAt     string
	Notes         *string
}

type CommunicationItem struct {
	ID           string
	Title        string
	Summary      string
	Channel      string
	Audience     string
	Status       string
	TemplateName string
	ScheduledAt  *string
	SentAt       *string
}

type CreateCommunicationInput struct {
	Title       string
	Summary     string
	Channel     string
	Audience    string
	Status      string
	ScheduledAt *string
	CreatedBy   *string
}

type PromoteAthleteInput struct {
	AthleteID   string
	LocationIDs []string
}

type ReportMetricItem struct {
	ID          string
	Title       string
	Description string
	Value       int
	Unit        string
	Trend       int
	Series      []ReportSeriesPoint
}

type ReportSeriesPoint struct {
	Label string
	Value int
}

type InstructorProfile struct {
	ID          string
	AcademyID   string
	AcademyName string
	Name        string
	Belt        string
	Degree      int
	Email       *string
	Phone       *string
	JoinedAt    string
	LocationIDs []string
}

type AthleteGraduationItem struct {
	ID            string
	Belt          string
	Degree        int
	AwardType     string
	ProfessorName string
	AcademyName   string
	AwardedAt     string
	Notes         *string
}

type AthleteProfile struct {
	ID                      string
	AcademyID               string
	AcademyName             string
	Name                    string
	Status                  string
	Badge                   string
	Belt                    string
	Degree                  int
	WeightKg                *float64
	HeightCM                *int
	JoinedAt                string
	Phone                   *string
	Email                   *string
	BirthDate               *string
	NationalIDNumber        *string
	MembershipStatus        *string
	LocationName            *string
	LocationAddress         *string
	LocationLatitude        *float64
	LocationLongitude       *float64
	LocationRadiusMeters    *int
	ResponsibleInstructorID *string
	Graduations             []AthleteGraduationItem
}

type Repository interface {
	ListAthletes(ctx context.Context, academyID string) ([]AthleteListItem, error)
	ListInstructors(ctx context.Context, academyID string) ([]InstructorListItem, error)
	ListStaff(ctx context.Context, academyID string) ([]StaffListItem, error)
	ListActivePlans(ctx context.Context, academyID string) ([]MembershipPlanItem, error)
	UpdateAthlete(ctx context.Context, academyID, athleteID string, patch map[string]any) error
	UpdateInstructor(ctx context.Context, academyID, instructorID string, patch map[string]any, locationIDs *[]string) error
	PromoteAthlete(ctx context.Context, academyID string, in PromoteAthleteInput) error
	GetBillingOverview(ctx context.Context, academyID string) (BillingOverview, error)
	GetAthleteBilling(ctx context.Context, academyID, athleteID string) (BillingOverview, error)
	RegisterPayment(ctx context.Context, academyID string, in RegisterPaymentInput) (*PaymentItem, error)
	GetPaymentProof(ctx context.Context, academyID, paymentID string) (*PaymentProofItem, error)
	ListGraduations(ctx context.Context, academyID string) ([]GraduationItem, error)
	CreateGraduation(ctx context.Context, academyID string, in CreateGraduationInput) (*GraduationItem, error)
	ListCommunications(ctx context.Context, academyID string) ([]CommunicationItem, error)
	CreateCommunication(ctx context.Context, academyID string, in CreateCommunicationInput) (*CommunicationItem, error)
	ListReportMetrics(ctx context.Context, academyID string) ([]ReportMetricItem, error)
	FindAthleteProfileByUser(ctx context.Context, userID string) (*AthleteProfile, error)
	FindInstructorProfileByUser(ctx context.Context, userID string) (*InstructorProfile, error)
	ListAthleteMembershipCharges(ctx context.Context, userID string) ([]PaymentItem, []MembershipItem, error)
	SaveAthleteDocuments(ctx context.Context, academyID, athleteID string, docs []AthleteDocumentInput) error
}

type AthleteDocumentInput struct {
	DocType  string
	FileName string
	FilePath string
	MimeType string
	FileSize int64
}
