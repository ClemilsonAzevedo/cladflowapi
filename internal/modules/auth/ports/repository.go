package ports

import (
	"context"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	FindByID(ctx context.Context, id string) (*entity.User, error)
	TouchLastLogin(ctx context.Context, userID string) error
	UpdatePasswordHash(ctx context.Context, userID string, passwordHash string) error
	FindAcademyIDByUser(ctx context.Context, userID string) (string, error)
	FindRoleByUser(ctx context.Context, userID string) (string, error)
}

type LoginCodeRepository interface {
	Create(ctx context.Context, code *entity.LoginCode) error
	FindActive(ctx context.Context, userID string, purpose entity.LoginCodePurpose) (*entity.LoginCode, error)
	IncrementAttempts(ctx context.Context, codeID string) error
	Consume(ctx context.Context, codeID string) error
	InvalidatePrevious(ctx context.Context, userID string, purpose entity.LoginCodePurpose) error
}

type SessionRepository interface {
	Create(ctx context.Context, session *entity.DeviceSession) error
	FindByTokenHash(ctx context.Context, tokenHash string) (*entity.DeviceSession, error)
	Revoke(ctx context.Context, tokenHash string) error
	RevokeAllForUser(ctx context.Context, userID string, exceptTokenHash string) (int, error)
	ListActiveByUser(ctx context.Context, userID string) ([]entity.DeviceSession, error)
	TouchLastSeen(ctx context.Context, sessionID string) error
}

type AthleteInvitationProfile struct {
	PrimaryLocationID       string
	ResponsibleInstructorID string
	PlanID                  string
	Code                    string
	Name                    string
	Status                  string
	Belt                    string
	Degree                  int
	BirthDate               *time.Time
	JoinedAt                time.Time
	WeightKg                *float64
	HeightCM                *int
	Email                   string
	Phone                   *string
	GuardianName            *string
	NationalIDNumber        *string
	Address                 *string
	Notes                   *string
}

type InstructorInvitationProfile struct {
	Name             string
	Phone            *string
	BirthDate        *time.Time
	NationalIDNumber *string
	Address          *string
	Status           string
	Belt             string
	Degree           int
	LocationIDs      []string
}

type CreateAthleteInvitationParams struct {
	User       *entity.User
	Invitation *entity.UserInvitation
	Profile    AthleteInvitationProfile
}

type CreateInstructorInvitationParams struct {
	User       *entity.User
	Invitation *entity.UserInvitation
	Profile    InstructorInvitationProfile
}

type InvitationRepository interface {
	IsActiveStaff(ctx context.Context, academyID, userID string) (bool, error)
	CreateAthleteInvitation(ctx context.Context, in CreateAthleteInvitationParams) (*entity.UserInvitation, error)
	CreateInstructorInvitation(ctx context.Context, in CreateInstructorInvitationParams) (*entity.UserInvitation, error)
	ListByAcademy(ctx context.Context, academyID string, status *entity.InvitationStatus) ([]entity.UserInvitation, error)
	FindByIDForAcademy(ctx context.Context, academyID, invitationID string) (*entity.UserInvitation, error)
	FindPendingByEmail(ctx context.Context, email string) (*entity.UserInvitation, error)
	Resend(ctx context.Context, academyID, invitationID string, tokenHash, otpHash string, expiresAt time.Time) (*entity.UserInvitation, error)
	Revoke(ctx context.Context, academyID, invitationID string) (*entity.UserInvitation, error)
	IncrementOTPAttempts(ctx context.Context, invitationID string) error
	Accept(ctx context.Context, invitationID, userID string, passwordHash string) error
}
