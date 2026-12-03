package superadmin

type envelope struct {
	Data any `json:"data"`
}

func wrap(data any) envelope {
	return envelope{Data: data}
}

type createAcademyRequest struct {
	Name           string                 `json:"name"`
	LegalName      *string                `json:"legalName,omitempty"`
	Slug           *string                `json:"slug,omitempty"`
	Description    *string                `json:"description,omitempty"`
	Email          *string                `json:"email,omitempty"`
	Phone          *string                `json:"phone,omitempty"`
	Timezone       *string                `json:"timezone,omitempty"`
	Status         *string                `json:"status,omitempty"`
	Address        *string                `json:"address,omitempty"`
	City           *string                `json:"city,omitempty"`
	Province       *string                `json:"province,omitempty"`
	Country        *string                `json:"country,omitempty"`
	Latitude       *float64               `json:"latitude,omitempty"`
	Longitude      *float64               `json:"longitude,omitempty"`
	AddressDetails *addressDetailsRequest `json:"addressDetails,omitempty"`
	OpeningHours   []openingHourRequest   `json:"openingHours,omitempty"`
	OwnerName      string                 `json:"ownerName"`
	OwnerEmail     string                 `json:"ownerEmail"`
	OwnerPhone     *string                `json:"ownerPhone,omitempty"`
	OwnerPassword  string                 `json:"ownerPassword"`
	OwnerRole      string                 `json:"ownerRole"`
}

type updateAcademyRequest struct {
	Name           *string                `json:"name,omitempty"`
	LegalName      *string                `json:"legalName,omitempty"`
	Slug           *string                `json:"slug,omitempty"`
	Description    *string                `json:"description,omitempty"`
	Email          *string                `json:"email,omitempty"`
	Phone          *string                `json:"phone,omitempty"`
	Timezone       *string                `json:"timezone,omitempty"`
	Status         *string                `json:"status,omitempty"`
	Address        *string                `json:"address,omitempty"`
	City           *string                `json:"city,omitempty"`
	Province       *string                `json:"province,omitempty"`
	Country        *string                `json:"country,omitempty"`
	Latitude       *float64               `json:"latitude,omitempty"`
	Longitude      *float64               `json:"longitude,omitempty"`
	AddressDetails *addressDetailsRequest `json:"addressDetails,omitempty"`
	OpeningHours   *[]openingHourRequest  `json:"openingHours,omitempty"`
}

type addressDetailsRequest struct {
	Formatted    string  `json:"formatted"`
	Street       *string `json:"street,omitempty"`
	Neighborhood *string `json:"neighborhood,omitempty"`
	City         string  `json:"city"`
	Province     *string `json:"province,omitempty"`
	Country      string  `json:"country"`
	PostalCode   *string `json:"postalCode,omitempty"`
	PlaceID      *string `json:"placeId,omitempty"`
}

type addressDetailsResponse struct {
	Formatted    string  `json:"formatted"`
	Street       *string `json:"street,omitempty"`
	Neighborhood *string `json:"neighborhood,omitempty"`
	City         string  `json:"city"`
	Province     *string `json:"province,omitempty"`
	Country      string  `json:"country"`
	PostalCode   *string `json:"postalCode,omitempty"`
	PlaceID      *string `json:"placeId,omitempty"`
}

type openingHourRequest struct {
	Weekday  int    `json:"weekday"`
	OpensAt  string `json:"opensAt"`
	ClosesAt string `json:"closesAt"`
	Closed   bool   `json:"closed"`
}

type openingHourResponse struct {
	Weekday  int    `json:"weekday"`
	OpensAt  string `json:"opensAt"`
	ClosesAt string `json:"closesAt"`
	Closed   bool   `json:"closed"`
}

type createStaffRequest struct {
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Phone    *string `json:"phone,omitempty"`
	Role     string  `json:"role"`
	Password string  `json:"password"`
}

type updateStaffStatusRequest struct {
	Status string `json:"status"`
}

type createLocationRequest struct {
	Name                   string   `json:"name"`
	Type                   string   `json:"type"`
	Address                string   `json:"address"`
	City                   *string  `json:"city,omitempty"`
	Province               *string  `json:"province,omitempty"`
	Latitude               *float64 `json:"latitude,omitempty"`
	Longitude              *float64 `json:"longitude,omitempty"`
	AttendanceRadiusMeters int      `json:"attendanceRadiusMeters"`
	Description            *string  `json:"description,omitempty"`
}

type updateLocationRequest struct {
	Name                   *string  `json:"name,omitempty"`
	Type                   *string  `json:"type,omitempty"`
	Address                *string  `json:"address,omitempty"`
	City                   *string  `json:"city,omitempty"`
	Province               *string  `json:"province,omitempty"`
	Latitude               *float64 `json:"latitude,omitempty"`
	Longitude              *float64 `json:"longitude,omitempty"`
	AttendanceRadiusMeters *int     `json:"attendanceRadiusMeters,omitempty"`
	Description            *string  `json:"description,omitempty"`
	IsActive               *bool    `json:"isActive,omitempty"`
}

type createPlanRequest struct {
	Name       string  `json:"name"`
	Amount     int     `json:"amount"`
	Currency   *string `json:"currency,omitempty"`
	BillingDay int     `json:"billingDay"`
	IsActive   *bool   `json:"isActive,omitempty"`
}

type updatePlanRequest struct {
	Name       *string `json:"name,omitempty"`
	Amount     *int    `json:"amount,omitempty"`
	Currency   *string `json:"currency,omitempty"`
	BillingDay *int    `json:"billingDay,omitempty"`
	IsActive   *bool   `json:"isActive,omitempty"`
}

type updateUserStatusRequest struct {
	Status string `json:"status"`
}

type overviewResponse struct {
	Academies          int `json:"academies"`
	ActiveAcademies    int `json:"activeAcademies"`
	SuspendedAcademies int `json:"suspendedAcademies"`
	Users              int `json:"users"`
	Athletes           int `json:"athletes"`
	Instructors        int `json:"instructors"`
	Staff              int `json:"staff"`
	PendingInvitations int `json:"pendingInvitations"`
	OpenEvents         int `json:"openEvents"`
	OverdueCharges     int `json:"overdueCharges"`
}

type countsResponse struct {
	Athletes           int `json:"athletes"`
	Instructors        int `json:"instructors"`
	Staff              int `json:"staff"`
	Locations          int `json:"locations"`
	ActivePlans        int `json:"activePlans"`
	PendingInvitations int `json:"pendingInvitations"`
	OpenEvents         int `json:"openEvents"`
	OverdueCharges     int `json:"overdueCharges"`
}

type academyListItemResponse struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Slug               *string `json:"slug,omitempty"`
	Status             string  `json:"status"`
	City               *string `json:"city,omitempty"`
	Province           *string `json:"province,omitempty"`
	Email              *string `json:"email,omitempty"`
	Phone              *string `json:"phone,omitempty"`
	Athletes           int     `json:"athletes"`
	Instructors        int     `json:"instructors"`
	Staff              int     `json:"staff"`
	Locations          int     `json:"locations"`
	PendingInvitations int     `json:"pendingInvitations"`
	OpenEvents         int     `json:"openEvents"`
	OverdueCharges     int     `json:"overdueCharges"`
	CreatedAt          string  `json:"createdAt"`
	UpdatedAt          string  `json:"updatedAt"`
}

type academyResponse struct {
	ID             string                  `json:"id"`
	Name           string                  `json:"name"`
	LegalName      *string                 `json:"legalName,omitempty"`
	Slug           *string                 `json:"slug,omitempty"`
	Description    *string                 `json:"description,omitempty"`
	Email          *string                 `json:"email,omitempty"`
	Phone          *string                 `json:"phone,omitempty"`
	Timezone       string                  `json:"timezone"`
	Status         string                  `json:"status"`
	Address        *string                 `json:"address,omitempty"`
	City           *string                 `json:"city,omitempty"`
	Province       *string                 `json:"province,omitempty"`
	Country        string                  `json:"country"`
	Latitude       *float64                `json:"latitude,omitempty"`
	Longitude      *float64                `json:"longitude,omitempty"`
	AddressDetails *addressDetailsResponse `json:"addressDetails,omitempty"`
	OpeningHours   []openingHourResponse   `json:"openingHours"`
	CreatedAt      string                  `json:"createdAt"`
	UpdatedAt      string                  `json:"updatedAt"`
}

type staffResponse struct {
	ID        string  `json:"id"`
	UserID    string  `json:"userId"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Role      string  `json:"role"`
	Phone     *string `json:"phone,omitempty"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"createdAt"`
}

type locationResponse struct {
	ID                     string   `json:"id"`
	AcademyID              string   `json:"academyId"`
	Name                   string   `json:"name"`
	Type                   string   `json:"type"`
	Address                string   `json:"address"`
	City                   *string  `json:"city,omitempty"`
	Province               *string  `json:"province,omitempty"`
	Country                string   `json:"country"`
	Latitude               *float64 `json:"latitude,omitempty"`
	Longitude              *float64 `json:"longitude,omitempty"`
	AttendanceRadiusMeters int      `json:"attendanceRadiusMeters"`
	Description            *string  `json:"description,omitempty"`
	IsActive               bool     `json:"isActive"`
	CreatedAt              string   `json:"createdAt"`
	UpdatedAt              string   `json:"updatedAt"`
}

type planResponse struct {
	ID         string `json:"id"`
	AcademyID  string `json:"academyId"`
	Name       string `json:"name"`
	Amount     int    `json:"amount"`
	Currency   string `json:"currency"`
	BillingDay int    `json:"billingDay"`
	IsActive   bool   `json:"isActive"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type invitationResponse struct {
	ID         string `json:"id"`
	Email      string `json:"email"`
	TargetType string `json:"targetType"`
	Status     string `json:"status"`
	ExpiresAt  string `json:"expiresAt"`
	CreatedAt  string `json:"createdAt"`
}

type academyDetailResponse struct {
	Academy     academyResponse      `json:"academy"`
	Counts      countsResponse       `json:"counts"`
	Locations   []locationResponse   `json:"locations"`
	Staff       []staffResponse      `json:"staff"`
	Plans       []planResponse       `json:"plans"`
	Invitations []invitationResponse `json:"invitations"`
}

type userResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Email       string  `json:"email"`
	Status      string  `json:"status"`
	Role        string  `json:"role"`
	AcademyID   *string `json:"academyId,omitempty"`
	AcademyName *string `json:"academyName,omitempty"`
	LastLoginAt *string `json:"lastLoginAt,omitempty"`
	CreatedAt   string  `json:"createdAt"`
}
