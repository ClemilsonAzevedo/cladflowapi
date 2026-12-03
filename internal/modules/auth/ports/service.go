package ports

import (
	"context"
	"time"
)

type PasswordService interface {
	Hash(password string) (string, error)
	Verify(password, encoded string) bool
}

type TokenService interface {
	GenerateAccess(userID string, email string, academyID string) (string, error)
	AccessExpiresAt() time.Time
	GenerateRefresh() (string, error)
	HashToken(token string) string
	ParseAccess(tokenString string) (userID string, email string, academyID string, err error)
}

type CodeService interface {
	Generate() (string, error)
	Hash(code string) string
}

type Notifier interface {
	SendLoginCode(ctx context.Context, in LoginCodeMessage) error
	SendPasswordReset(ctx context.Context, in PasswordResetMessage) error
	SendInvitation(ctx context.Context, in InvitationMessage) error
}

type LoginCodeMessage struct {
	ToEmail   string
	ToName    string
	Code      string
	ExpiresIn string
}

type PasswordResetMessage struct {
	ToEmail   string
	ToName    string
	Code      string
	ExpiresIn string
}

type InvitationMessage struct {
	ToEmail     string
	ToName      string
	AcademyName string
	TargetType  string
	Code        string
	ExpiresIn   string
}

type LoginThrottler interface {
	Check(ctx context.Context, key string) (retryAfter time.Duration, err error)
	RegisterFailure(ctx context.Context, key string) error
	Reset(ctx context.Context, key string) error
}
