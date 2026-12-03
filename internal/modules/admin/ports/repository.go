package ports

import (
	"context"
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	billingentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/billing/entity"
)

type AcademyCounts struct {
	Athletes           int
	Instructors        int
	Staff              int
	Locations          int
	ActivePlans        int
	PendingInvitations int
	OpenEvents         int
	OverdueCharges     int
}

type Overview struct {
	Academies          int
	ActiveAcademies    int
	SuspendedAcademies int
	Users              int
	Athletes           int
	Instructors        int
	Staff              int
	PendingInvitations int
	OpenEvents         int
	OverdueCharges     int
}

type AcademyListItem struct {
	ID                 string
	Name               string
	Slug               *string
	Status             string
	City               *string
	Province           *string
	Email              *string
	Phone              *string
	Athletes           int
	Instructors        int
	Staff              int
	Locations          int
	PendingInvitations int
	OpenEvents         int
	OverdueCharges     int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type StaffItem struct {
	ID        string
	UserID    string
	Name      string
	Email     string
	Role      string
	Phone     *string
	Status    string
	CreatedAt time.Time
}

type UserItem struct {
	ID          string
	Name        string
	Email       string
	Status      string
	Role        string
	AcademyID   *string
	AcademyName *string
	LastLoginAt *time.Time
	CreatedAt   time.Time
}

type InvitationItem struct {
	ID         string
	Email      string
	TargetType string
	Status     string
	ExpiresAt  time.Time
	CreatedAt  time.Time
}

type AcademyDetail struct {
	Academy     academyentity.Academy
	Counts      AcademyCounts
	Locations   []academyentity.Location
	Staff       []StaffItem
	Plans       []billingentity.MembershipPlan
	Invitations []InvitationItem
}

type ListAcademiesFilter struct {
	Search string
	Status string
}

type ListUsersFilter struct {
	Search string
	Role   string
	Status string
}

type CreateAcademyWithOwnerParams struct {
	Academy academyentity.Academy
	User    authentity.User
	Staff   academyentity.AcademyStaff
}

type CreateStaffParams struct {
	User  authentity.User
	Staff academyentity.AcademyStaff
}

type Repository interface {
	Overview(ctx context.Context) (Overview, error)
	ListAcademies(ctx context.Context, filter ListAcademiesFilter) ([]AcademyListItem, error)
	GetAcademyDetail(ctx context.Context, academyID string) (*AcademyDetail, error)
	CreateAcademyWithOwner(ctx context.Context, in CreateAcademyWithOwnerParams) (*academyentity.Academy, error)
	UpdateAcademy(ctx context.Context, academy *academyentity.Academy) error
	CreateStaff(ctx context.Context, academyID string, in CreateStaffParams) (*StaffItem, error)
	UpdateStaffStatus(ctx context.Context, academyID, staffID string, status academyentity.StaffStatus) (*StaffItem, error)
	CreateLocation(ctx context.Context, location academyentity.Location) (*academyentity.Location, error)
	UpdateLocation(ctx context.Context, location *academyentity.Location) error
	FindLocation(ctx context.Context, academyID, locationID string) (*academyentity.Location, error)
	CreatePlan(ctx context.Context, plan billingentity.MembershipPlan) (*billingentity.MembershipPlan, error)
	UpdatePlan(ctx context.Context, plan *billingentity.MembershipPlan) error
	FindPlan(ctx context.Context, academyID, planID string) (*billingentity.MembershipPlan, error)
	ListUsers(ctx context.Context, filter ListUsersFilter) ([]UserItem, error)
	UpdateUserStatus(ctx context.Context, userID string, status authentity.UserStatus) (*UserItem, error)
	FindAcademyByID(ctx context.Context, academyID string) (*academyentity.Academy, error)
	FindAcademyBySlug(ctx context.Context, slug string) (*academyentity.Academy, error)
	EmailExists(ctx context.Context, email string) (bool, error)
}
