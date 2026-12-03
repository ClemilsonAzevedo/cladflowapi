package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/ports"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	authports "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/ports"
	billingentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/billing/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/pkg/util/slug"
)

const (
	defaultTimezone = "Africa/Luanda"
	defaultCountry  = "AO"
	defaultCurrency = "AOA"
)

type UseCase struct {
	repo     ports.Repository
	password authports.PasswordService
	newID    func() string
}

func New(repo ports.Repository, password authports.PasswordService, newID func() string) *UseCase {
	return &UseCase{repo: repo, password: password, newID: newID}
}

type CreateAcademyInput struct {
	Name           string
	LegalName      *string
	Slug           *string
	Description    *string
	Email          *string
	Phone          *string
	Timezone       *string
	Status         *string
	Address        *string
	City           *string
	Province       *string
	Country        *string
	Latitude       *float64
	Longitude      *float64
	AddressDetails *academyentity.Address
	OpeningHours   []academyentity.OpeningHour
	OwnerName      string
	OwnerEmail     string
	OwnerPhone     *string
	OwnerPassword  string
	OwnerRole      string
}

type UpdateAcademyInput struct {
	Name           *string
	LegalName      *string
	Slug           *string
	Description    *string
	Email          *string
	Phone          *string
	Timezone       *string
	Address        *string
	City           *string
	Province       *string
	Country        *string
	Status         *string
	Latitude       *float64
	Longitude      *float64
	AddressDetails *academyentity.Address
	OpeningHours   *[]academyentity.OpeningHour
}

type CreateStaffInput struct {
	Name     string
	Email    string
	Phone    *string
	Role     string
	Password string
}

type CreateLocationInput struct {
	Name                   string
	Type                   string
	Address                string
	City                   *string
	Province               *string
	Latitude               *float64
	Longitude              *float64
	AttendanceRadiusMeters int
	Description            *string
}

type UpdateLocationInput struct {
	Name                   *string
	Type                   *string
	Address                *string
	City                   *string
	Province               *string
	Latitude               *float64
	Longitude              *float64
	AttendanceRadiusMeters *int
	Description            *string
	IsActive               *bool
}

type CreatePlanInput struct {
	Name       string
	Amount     int
	Currency   *string
	BillingDay int
	IsActive   *bool
}

type UpdatePlanInput struct {
	Name       *string
	Amount     *int
	Currency   *string
	BillingDay *int
	IsActive   *bool
}

func (u *UseCase) Overview(ctx context.Context) (ports.Overview, error) {
	return u.repo.Overview(ctx)
}

func (u *UseCase) ListAcademies(ctx context.Context, filter ports.ListAcademiesFilter) ([]ports.AcademyListItem, error) {
	return u.repo.ListAcademies(ctx, filter)
}

func (u *UseCase) GetAcademyDetail(ctx context.Context, academyID string) (*ports.AcademyDetail, error) {
	if strings.TrimSpace(academyID) == "" {
		return nil, autherrors.ErrInvalidInput
	}
	return u.repo.GetAcademyDetail(ctx, academyID)
}

func (u *UseCase) CreateAcademy(ctx context.Context, in CreateAcademyInput) (*academyentity.Academy, error) {
	name := strings.TrimSpace(in.Name)
	ownerName := strings.TrimSpace(in.OwnerName)
	ownerEmail := normalizeEmail(in.OwnerEmail)
	if len(name) < 3 || ownerName == "" || ownerEmail == "" || len(strings.TrimSpace(in.OwnerPassword)) < 8 {
		return nil, autherrors.ErrInvalidInput
	}
	if err := validateCoordinates(in.Latitude, in.Longitude); err != nil {
		return nil, err
	}
	if err := validateOpeningHours(in.OpeningHours); err != nil {
		return nil, err
	}
	if exists, err := u.repo.EmailExists(ctx, ownerEmail); err != nil {
		return nil, autherrors.ErrUnavailable
	} else if exists {
		return nil, autherrors.ErrEmailAlreadyUsed
	}

	resolvedSlug, err := u.resolveSlug(ctx, in.Slug, name, "")
	if err != nil {
		return nil, err
	}
	passwordHash, err := u.password.Hash(strings.TrimSpace(in.OwnerPassword))
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	role := academyentity.StaffRoleMaster
	if strings.TrimSpace(in.OwnerRole) == string(academyentity.StaffRoleStaff) {
		role = academyentity.StaffRoleStaff
	}
	timezone := defaultTimezone
	if in.Timezone != nil && strings.TrimSpace(*in.Timezone) != "" {
		timezone = strings.TrimSpace(*in.Timezone)
	}
	country := defaultCountry
	if in.Country != nil && strings.TrimSpace(*in.Country) != "" {
		country = strings.TrimSpace(*in.Country)
	}
	status := academyentity.AcademyStatusActive
	if in.Status != nil {
		nextStatus := academyentity.AcademyStatus(strings.TrimSpace(*in.Status))
		if nextStatus != academyentity.AcademyStatusActive && nextStatus != academyentity.AcademyStatusSuspended {
			return nil, autherrors.ErrInvalidInput
		}
		status = nextStatus
	}
	openingHours := in.OpeningHours
	if openingHours == nil {
		openingHours = []academyentity.OpeningHour{}
	}

	academyID := u.newID()
	userID := u.newID()
	academy := academyentity.Academy{
		ID:             academyID,
		Name:           name,
		LegalName:      trimPtr(in.LegalName),
		Slug:           &resolvedSlug,
		Description:    trimPtr(in.Description),
		Email:          trimPtr(in.Email),
		Phone:          trimPtr(in.Phone),
		Timezone:       timezone,
		Status:         status,
		Address:        trimPtr(in.Address),
		City:           trimPtr(in.City),
		Province:       trimPtr(in.Province),
		Country:        country,
		Latitude:       in.Latitude,
		Longitude:      in.Longitude,
		AddressDetails: in.AddressDetails,
		OpeningHours:   openingHours,
	}
	user := authentity.User{
		ID:              userID,
		Name:            ownerName,
		Email:           ownerEmail,
		PasswordHash:    passwordHash,
		Status:          authentity.UserStatusActive,
		PlatformRole:    authentity.UserPlatformRoleUser,
		EmailVerifiedAt: timePtr(time.Now()),
	}
	staff := academyentity.AcademyStaff{
		ID:          u.newID(),
		AcademyID:   academyID,
		UserID:      userID,
		Role:        role,
		DisplayName: ownerName,
		Phone:       trimPtr(in.OwnerPhone),
		Status:      academyentity.StaffStatusActive,
	}

	return u.repo.CreateAcademyWithOwner(ctx, ports.CreateAcademyWithOwnerParams{
		Academy: academy,
		User:    user,
		Staff:   staff,
	})
}

func (u *UseCase) UpdateAcademy(ctx context.Context, academyID string, in UpdateAcademyInput) (*academyentity.Academy, error) {
	academy, err := u.repo.FindAcademyByID(ctx, academyID)
	if err != nil {
		return nil, err
	}
	if err := validateCoordinates(in.Latitude, in.Longitude); err != nil {
		return nil, err
	}
	if in.OpeningHours != nil {
		if err := validateOpeningHours(*in.OpeningHours); err != nil {
			return nil, err
		}
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if len(name) < 3 {
			return nil, autherrors.ErrInvalidInput
		}
		academy.Name = name
	}
	if in.Slug != nil {
		resolved, err := u.resolveSlug(ctx, in.Slug, academy.Name, academy.ID)
		if err != nil {
			return nil, err
		}
		academy.Slug = &resolved
	}
	if in.Status != nil {
		status := academyentity.AcademyStatus(strings.TrimSpace(*in.Status))
		if status != academyentity.AcademyStatusActive && status != academyentity.AcademyStatusSuspended {
			return nil, autherrors.ErrInvalidInput
		}
		academy.Status = status
	}
	if in.LegalName != nil {
		academy.LegalName = trimPtr(in.LegalName)
	}
	if in.Description != nil {
		academy.Description = trimPtr(in.Description)
	}
	if in.Email != nil {
		academy.Email = trimPtr(in.Email)
	}
	if in.Phone != nil {
		academy.Phone = trimPtr(in.Phone)
	}
	if in.Timezone != nil && strings.TrimSpace(*in.Timezone) != "" {
		academy.Timezone = strings.TrimSpace(*in.Timezone)
	}
	if in.Address != nil {
		academy.Address = trimPtr(in.Address)
	}
	if in.City != nil {
		academy.City = trimPtr(in.City)
	}
	if in.Province != nil {
		academy.Province = trimPtr(in.Province)
	}
	if in.Country != nil && strings.TrimSpace(*in.Country) != "" {
		academy.Country = strings.TrimSpace(*in.Country)
	}
	if in.Latitude != nil {
		academy.Latitude = in.Latitude
	}
	if in.Longitude != nil {
		academy.Longitude = in.Longitude
	}
	if in.AddressDetails != nil {
		academy.AddressDetails = in.AddressDetails
	}
	if in.OpeningHours != nil {
		academy.OpeningHours = *in.OpeningHours
	}
	if err := u.repo.UpdateAcademy(ctx, academy); err != nil {
		return nil, autherrors.ErrUnavailable
	}
	return academy, nil
}

func (u *UseCase) CreateStaff(ctx context.Context, academyID string, in CreateStaffInput) (*ports.StaffItem, error) {
	name := strings.TrimSpace(in.Name)
	email := normalizeEmail(in.Email)
	password := strings.TrimSpace(in.Password)
	if academyID == "" || name == "" || email == "" || len(password) < 8 {
		return nil, autherrors.ErrInvalidInput
	}
	role := academyentity.StaffRole(strings.TrimSpace(in.Role))
	if role != academyentity.StaffRoleStaff && role != academyentity.StaffRoleMaster {
		return nil, autherrors.ErrInvalidInput
	}
	if _, err := u.repo.FindAcademyByID(ctx, academyID); err != nil {
		return nil, err
	}
	if exists, err := u.repo.EmailExists(ctx, email); err != nil {
		return nil, autherrors.ErrUnavailable
	} else if exists {
		return nil, autherrors.ErrEmailAlreadyUsed
	}
	hash, err := u.password.Hash(password)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	userID := u.newID()
	now := time.Now()
	return u.repo.CreateStaff(ctx, academyID, ports.CreateStaffParams{
		User: authentity.User{
			ID:              userID,
			Name:            name,
			Email:           email,
			PasswordHash:    hash,
			Status:          authentity.UserStatusActive,
			PlatformRole:    authentity.UserPlatformRoleUser,
			EmailVerifiedAt: &now,
		},
		Staff: academyentity.AcademyStaff{
			ID:          u.newID(),
			AcademyID:   academyID,
			UserID:      userID,
			Role:        role,
			DisplayName: name,
			Phone:       trimPtr(in.Phone),
			Status:      academyentity.StaffStatusActive,
		},
	})
}

func (u *UseCase) UpdateStaffStatus(ctx context.Context, academyID, staffID, status string) (*ports.StaffItem, error) {
	next := academyentity.StaffStatus(strings.TrimSpace(status))
	if academyID == "" || staffID == "" || (next != academyentity.StaffStatusActive && next != academyentity.StaffStatusDisabled) {
		return nil, autherrors.ErrInvalidInput
	}
	return u.repo.UpdateStaffStatus(ctx, academyID, staffID, next)
}

func (u *UseCase) CreateLocation(ctx context.Context, academyID string, in CreateLocationInput) (*academyentity.Location, error) {
	if academyID == "" || strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Address) == "" {
		return nil, autherrors.ErrInvalidInput
	}
	if err := validateLocationType(in.Type); err != nil {
		return nil, err
	}
	if err := validateCoordinates(in.Latitude, in.Longitude); err != nil {
		return nil, err
	}
	if in.AttendanceRadiusMeters < 30 || in.AttendanceRadiusMeters > 5000 {
		return nil, autherrors.ErrInvalidInput
	}
	location := academyentity.Location{
		ID:                     u.newID(),
		AcademyID:              academyID,
		Name:                   strings.TrimSpace(in.Name),
		Type:                   academyentity.LocationType(strings.TrimSpace(in.Type)),
		Address:                strings.TrimSpace(in.Address),
		City:                   trimPtr(in.City),
		Province:               trimPtr(in.Province),
		Country:                defaultCountry,
		Latitude:               in.Latitude,
		Longitude:              in.Longitude,
		AttendanceRadiusMeters: in.AttendanceRadiusMeters,
		Description:            trimPtr(in.Description),
		IsActive:               true,
	}
	return u.repo.CreateLocation(ctx, location)
}

func (u *UseCase) UpdateLocation(ctx context.Context, academyID, locationID string, in UpdateLocationInput) (*academyentity.Location, error) {
	location, err := u.repo.FindLocation(ctx, academyID, locationID)
	if err != nil {
		return nil, err
	}
	if in.Type != nil {
		if err := validateLocationType(*in.Type); err != nil {
			return nil, err
		}
		location.Type = academyentity.LocationType(strings.TrimSpace(*in.Type))
	}
	if err := validateCoordinates(in.Latitude, in.Longitude); err != nil {
		return nil, err
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, autherrors.ErrInvalidInput
		}
		location.Name = name
	}
	if in.Address != nil {
		address := strings.TrimSpace(*in.Address)
		if address == "" {
			return nil, autherrors.ErrInvalidInput
		}
		location.Address = address
	}
	if in.AttendanceRadiusMeters != nil {
		if *in.AttendanceRadiusMeters < 30 || *in.AttendanceRadiusMeters > 5000 {
			return nil, autherrors.ErrInvalidInput
		}
		location.AttendanceRadiusMeters = *in.AttendanceRadiusMeters
	}
	if in.City != nil {
		location.City = trimPtr(in.City)
	}
	if in.Province != nil {
		location.Province = trimPtr(in.Province)
	}
	if in.Latitude != nil {
		location.Latitude = in.Latitude
	}
	if in.Longitude != nil {
		location.Longitude = in.Longitude
	}
	if in.Description != nil {
		location.Description = trimPtr(in.Description)
	}
	if in.IsActive != nil {
		location.IsActive = *in.IsActive
	}
	if err := u.repo.UpdateLocation(ctx, location); err != nil {
		return nil, autherrors.ErrUnavailable
	}
	return location, nil
}

func (u *UseCase) CreatePlan(ctx context.Context, academyID string, in CreatePlanInput) (*billingentity.MembershipPlan, error) {
	if academyID == "" || strings.TrimSpace(in.Name) == "" || in.Amount <= 0 || in.BillingDay < 1 || in.BillingDay > 28 {
		return nil, autherrors.ErrInvalidInput
	}
	currency := defaultCurrency
	if in.Currency != nil && strings.TrimSpace(*in.Currency) != "" {
		currency = strings.ToUpper(strings.TrimSpace(*in.Currency))
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	return u.repo.CreatePlan(ctx, billingentity.MembershipPlan{
		ID:         u.newID(),
		AcademyID:  academyID,
		Name:       strings.TrimSpace(in.Name),
		Amount:     in.Amount,
		Currency:   currency,
		BillingDay: in.BillingDay,
		IsActive:   isActive,
	})
}

func (u *UseCase) UpdatePlan(ctx context.Context, academyID, planID string, in UpdatePlanInput) (*billingentity.MembershipPlan, error) {
	plan, err := u.repo.FindPlan(ctx, academyID, planID)
	if err != nil {
		return nil, err
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, autherrors.ErrInvalidInput
		}
		plan.Name = name
	}
	if in.Amount != nil {
		if *in.Amount <= 0 {
			return nil, autherrors.ErrInvalidInput
		}
		plan.Amount = *in.Amount
	}
	if in.Currency != nil && strings.TrimSpace(*in.Currency) != "" {
		plan.Currency = strings.ToUpper(strings.TrimSpace(*in.Currency))
	}
	if in.BillingDay != nil {
		if *in.BillingDay < 1 || *in.BillingDay > 28 {
			return nil, autherrors.ErrInvalidInput
		}
		plan.BillingDay = *in.BillingDay
	}
	if in.IsActive != nil {
		plan.IsActive = *in.IsActive
	}
	if err := u.repo.UpdatePlan(ctx, plan); err != nil {
		return nil, autherrors.ErrUnavailable
	}
	return plan, nil
}

func (u *UseCase) ListUsers(ctx context.Context, filter ports.ListUsersFilter) ([]ports.UserItem, error) {
	return u.repo.ListUsers(ctx, filter)
}

func (u *UseCase) UpdateUserStatus(ctx context.Context, userID, status string) (*ports.UserItem, error) {
	next := authentity.UserStatus(strings.TrimSpace(status))
	if userID == "" || (next != authentity.UserStatusActive && next != authentity.UserStatusDisabled) {
		return nil, autherrors.ErrInvalidInput
	}
	return u.repo.UpdateUserStatus(ctx, userID, next)
}

func (u *UseCase) resolveSlug(ctx context.Context, in *string, name string, currentAcademyID string) (string, error) {
	raw := name
	if in != nil && strings.TrimSpace(*in) != "" {
		raw = *in
	}
	resolved := slug.Make(raw)
	if resolved == "" {
		return "", autherrors.ErrInvalidInput
	}
	existing, err := u.repo.FindAcademyBySlug(ctx, resolved)
	if err != nil && !errors.Is(err, academyerrors.ErrAcademyNotFound) {
		return "", autherrors.ErrUnavailable
	}
	if existing != nil && existing.ID != currentAcademyID {
		return "", academyerrors.ErrSlugAlreadyUsed
	}
	return resolved, nil
}

func validateLocationType(value string) error {
	switch academyentity.LocationType(strings.TrimSpace(value)) {
	case academyentity.LocationTypeAcademy, academyentity.LocationTypeEvent, academyentity.LocationTypeExternal, academyentity.LocationTypePark:
		return nil
	default:
		return autherrors.ErrInvalidInput
	}
}

func validateCoordinates(lat, lng *float64) error {
	if lat == nil && lng == nil {
		return nil
	}
	if lat == nil || lng == nil {
		return autherrors.ErrInvalidInput
	}
	if *lat < -90 || *lat > 90 || *lng < -180 || *lng > 180 {
		return autherrors.ErrInvalidInput
	}
	return nil
}

func validateOpeningHours(items []academyentity.OpeningHour) error {
	for _, item := range items {
		if item.Weekday < 0 || item.Weekday > 6 {
			return autherrors.ErrInvalidInput
		}
		if item.Closed {
			continue
		}
		opens := strings.TrimSpace(item.OpensAt)
		closes := strings.TrimSpace(item.ClosesAt)
		if opens == "" || closes == "" {
			return autherrors.ErrInvalidInput
		}
		openAt, err := time.Parse("15:04", opens)
		if err != nil {
			return autherrors.ErrInvalidInput
		}
		closeAt, err := time.Parse("15:04", closes)
		if err != nil {
			return autherrors.ErrInvalidInput
		}
		if !closeAt.After(openAt) {
			return autherrors.ErrInvalidInput
		}
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func trimPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func timePtr(value time.Time) *time.Time {
	return &value
}
