package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/ports"
)

const (
	invitationTTL          = 7 * 24 * time.Hour
	invitationExpiresLabel = "7 dias"
)

type CreateInvitationInput struct {
	AcademyID       string
	InvitedByUserID string
	TargetType      string
	Email           string
	Name            string

	PlanID                  string
	LocationID              string
	ResponsibleInstructorID string
	Code                    *string
	Status                  string
	Belt                    string
	Degree                  int
	BirthDate               *time.Time
	JoinedAt                *time.Time
	WeightKg                *float64
	HeightCM                *int
	Phone                   *string
	GuardianName            *string
	NationalIDNumber        *string
	Address                 *string
	Notes                   *string

	LocationIDs []string
}

type InvitationResult struct {
	Invitation authentity.UserInvitation
}

type AcceptInvitationInput struct {
	Email       string
	Code        string
	NewPassword string
	DeviceName  string
	Platform    authentity.DevicePlatform
	RememberMe  bool
	IPAddress   *string
	UserAgent   *string
}

func (u *UseCase) CreateInvitation(ctx context.Context, in CreateInvitationInput) (*InvitationResult, error) {
	if err := u.ensureCanManageInvitations(ctx, in.AcademyID, in.InvitedByUserID); err != nil {
		return nil, err
	}

	email := normalizeEmail(in.Email)
	name := strings.TrimSpace(in.Name)
	targetType := authentity.InvitationTargetType(strings.TrimSpace(in.TargetType))
	if !validEmail(email) || name == "" {
		return nil, autherrors.ErrInvalidInput
	}
	if targetType != authentity.InvitationTargetTypeAthlete && targetType != authentity.InvitationTargetTypeInstructor {
		return nil, autherrors.ErrInvalidInput
	}

	if existing, err := u.users.FindByEmail(ctx, email); err == nil && existing != nil {
		return nil, autherrors.ErrEmailAlreadyUsed
	} else if err != nil && !errors.Is(err, autherrors.ErrUserNotFound) {
		return nil, autherrors.ErrUnavailable
	}

	plainToken, err := u.token.GenerateRefresh()
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	plainCode, err := u.code.Generate()
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}

	invitedBy := in.InvitedByUserID
	invitation := &authentity.UserInvitation{
		AcademyID:       in.AcademyID,
		InvitedByUserID: &invitedBy,
		TargetType:      targetType,
		Email:           email,
		TokenHash:       u.token.HashToken(plainToken),
		OTPCodeHash:     u.code.Hash(plainCode),
		Status:          authentity.InvitationStatusPending,
		ExpiresAt:       time.Now().Add(invitationTTL),
	}
	user := &authentity.User{
		Name:         name,
		Email:        email,
		PasswordHash: "",
		Status:       authentity.UserStatusInvited,
	}

	var created *authentity.UserInvitation
	switch targetType {
	case authentity.InvitationTargetTypeAthlete:
		profile, err := u.toAthleteProfile(in, email, name)
		if err != nil {
			return nil, err
		}
		created, err = u.invitations.CreateAthleteInvitation(ctx, ports.CreateAthleteInvitationParams{
			User:       user,
			Invitation: invitation,
			Profile:    profile,
		})
		if err != nil {
			return nil, u.mapInvitationRepoError(err)
		}
	case authentity.InvitationTargetTypeInstructor:
		profile, err := u.toInstructorProfile(in, name)
		if err != nil {
			return nil, err
		}
		created, err = u.invitations.CreateInstructorInvitation(ctx, ports.CreateInstructorInvitationParams{
			User:       user,
			Invitation: invitation,
			Profile:    profile,
		})
		if err != nil {
			return nil, u.mapInvitationRepoError(err)
		}
	}

	u.sendInvitation(ctx, created, name, plainCode)
	return &InvitationResult{Invitation: *created}, nil
}

func (u *UseCase) ListInvitations(ctx context.Context, academyID, userID string, status string) ([]authentity.UserInvitation, error) {
	if err := u.ensureCanManageInvitations(ctx, academyID, userID); err != nil {
		return nil, err
	}

	var statusFilter *authentity.InvitationStatus
	if strings.TrimSpace(status) != "" {
		s := authentity.InvitationStatus(strings.TrimSpace(status))
		if !validInvitationStatus(s) {
			return nil, autherrors.ErrInvalidInput
		}
		statusFilter = &s
	}

	invitations, err := u.invitations.ListByAcademy(ctx, academyID, statusFilter)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	return invitations, nil
}

func (u *UseCase) ResendInvitation(ctx context.Context, academyID, userID, invitationID string) (*InvitationResult, error) {
	if invitationID == "" {
		return nil, autherrors.ErrInvalidInput
	}
	if err := u.ensureCanManageInvitations(ctx, academyID, userID); err != nil {
		return nil, err
	}

	plainToken, err := u.token.GenerateRefresh()
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	plainCode, err := u.code.Generate()
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}

	invitation, err := u.invitations.Resend(
		ctx,
		academyID,
		invitationID,
		u.token.HashToken(plainToken),
		u.code.Hash(plainCode),
		time.Now().Add(invitationTTL),
	)
	if err != nil {
		return nil, u.mapInvitationRepoError(err)
	}

	name := ""
	if user, err := u.users.FindByID(ctx, invitation.UserID); err == nil && user != nil {
		name = user.Name
	}
	u.sendInvitation(ctx, invitation, name, plainCode)
	return &InvitationResult{Invitation: *invitation}, nil
}

func (u *UseCase) RevokeInvitation(ctx context.Context, academyID, userID, invitationID string) (*InvitationResult, error) {
	if invitationID == "" {
		return nil, autherrors.ErrInvalidInput
	}
	if err := u.ensureCanManageInvitations(ctx, academyID, userID); err != nil {
		return nil, err
	}
	invitation, err := u.invitations.Revoke(ctx, academyID, invitationID)
	if err != nil {
		return nil, u.mapInvitationRepoError(err)
	}
	return &InvitationResult{Invitation: *invitation}, nil
}

func (u *UseCase) AcceptInvitation(ctx context.Context, in AcceptInvitationInput) (*SessionPayload, error) {
	email := normalizeEmail(in.Email)
	code := strings.TrimSpace(in.Code)
	if !validEmail(email) || code == "" {
		return nil, autherrors.ErrInvalidInput
	}
	if !isStrongPassword(in.NewPassword) {
		return nil, autherrors.ErrPasswordTooWeak
	}

	invitation, err := u.invitations.FindPendingByEmail(ctx, email)
	if err != nil {
		return nil, autherrors.ErrInvalidOTP
	}
	if time.Now().After(invitation.ExpiresAt) {
		return nil, autherrors.ErrInvalidOTP
	}
	if invitation.OTPAttempts >= loginCodeMaxTry {
		return nil, autherrors.ErrInvalidOTP
	}
	if invitation.OTPCodeHash != u.code.Hash(code) {
		_ = u.invitations.IncrementOTPAttempts(ctx, invitation.ID)
		return nil, autherrors.ErrInvalidOTP
	}

	user, err := u.users.FindByID(ctx, invitation.UserID)
	if err != nil || user.Email != email || user.Status != authentity.UserStatusInvited {
		return nil, autherrors.ErrInvalidOTP
	}

	passwordHash, err := u.password.Hash(in.NewPassword)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	if err := u.invitations.Accept(ctx, invitation.ID, user.ID, passwordHash); err != nil {
		if errors.Is(err, autherrors.ErrInvalidOTP) {
			return nil, autherrors.ErrInvalidOTP
		}
		return nil, autherrors.ErrUnavailable
	}

	activeUser, err := u.users.FindByID(ctx, user.ID)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	_ = u.users.TouchLastLogin(ctx, activeUser.ID)

	return u.issueSession(ctx, activeUser, in.Platform, in.RememberMe, in.DeviceName, in.IPAddress, in.UserAgent)
}

func (u *UseCase) ensureCanManageInvitations(ctx context.Context, academyID, userID string) error {
	if academyID == "" || userID == "" {
		return autherrors.ErrForbidden
	}
	ok, err := u.invitations.IsActiveStaff(ctx, academyID, userID)
	if err != nil {
		return autherrors.ErrUnavailable
	}
	if !ok {
		return autherrors.ErrForbidden
	}
	return nil
}

func (u *UseCase) toAthleteProfile(in CreateInvitationInput, email, name string) (ports.AthleteInvitationProfile, error) {
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "active"
	}
	if !validAthleteStatus(status) ||
		in.PlanID == "" ||
		in.LocationID == "" ||
		in.ResponsibleInstructorID == "" ||
		strings.TrimSpace(in.Belt) == "" ||
		in.Degree < 0 ||
		in.Degree > 4 ||
		in.BirthDate == nil ||
		trimValue(in.Phone) == "" {
		return ports.AthleteInvitationProfile{}, autherrors.ErrInvalidInput
	}

	code := trimValue(in.Code)
	if code == "" {
		generated, err := randomCode("ATH")
		if err != nil {
			return ports.AthleteInvitationProfile{}, autherrors.ErrUnavailable
		}
		code = generated
	}

	joinedAt := time.Now()
	if in.JoinedAt != nil {
		joinedAt = *in.JoinedAt
	}

	return ports.AthleteInvitationProfile{
		PrimaryLocationID:       in.LocationID,
		ResponsibleInstructorID: in.ResponsibleInstructorID,
		PlanID:                  in.PlanID,
		Code:                    code,
		Name:                    name,
		Status:                  status,
		Belt:                    strings.TrimSpace(in.Belt),
		Degree:                  in.Degree,
		BirthDate:               in.BirthDate,
		JoinedAt:                joinedAt,
		WeightKg:                in.WeightKg,
		HeightCM:                in.HeightCM,
		Email:                   email,
		Phone:                   trimPtr(in.Phone),
		GuardianName:            trimPtr(in.GuardianName),
		NationalIDNumber:        trimPtr(in.NationalIDNumber),
		Address:                 trimPtr(in.Address),
		Notes:                   trimPtr(in.Notes),
	}, nil
}

func (u *UseCase) toInstructorProfile(in CreateInvitationInput, name string) (ports.InstructorInvitationProfile, error) {
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "active"
	}
	if !validInstructorStatus(status) ||
		strings.TrimSpace(in.Belt) == "" ||
		in.Degree < 0 ||
		in.Degree > 4 ||
		len(in.LocationIDs) == 0 {
		return ports.InstructorInvitationProfile{}, autherrors.ErrInvalidInput
	}

	return ports.InstructorInvitationProfile{
		Name:             name,
		Phone:            trimPtr(in.Phone),
		BirthDate:        in.BirthDate,
		NationalIDNumber: trimPtr(in.NationalIDNumber),
		Address:          trimPtr(in.Address),
		Status:           status,
		Belt:             strings.TrimSpace(in.Belt),
		Degree:           in.Degree,
		LocationIDs:      in.LocationIDs,
	}, nil
}

func (u *UseCase) sendInvitation(ctx context.Context, invitation *authentity.UserInvitation, name, code string) {
	if invitation == nil {
		return
	}
	academyName := ""
	if academy, err := u.academies.FindByID(ctx, invitation.AcademyID); err == nil && academy != nil {
		academyName = academy.Name
	}
	_ = u.notifier.SendInvitation(ctx, ports.InvitationMessage{
		ToEmail:     invitation.Email,
		ToName:      name,
		AcademyName: academyName,
		TargetType:  string(invitation.TargetType),
		Code:        code,
		ExpiresIn:   invitationExpiresLabel,
	})
}

func (u *UseCase) mapInvitationRepoError(err error) error {
	switch {
	case errors.Is(err, autherrors.ErrEmailAlreadyUsed):
		return autherrors.ErrEmailAlreadyUsed
	case errors.Is(err, autherrors.ErrInvitationNotFound):
		return autherrors.ErrInvitationNotFound
	case errors.Is(err, autherrors.ErrPlanNotFound):
		return autherrors.ErrPlanNotFound
	case errors.Is(err, autherrors.ErrLocationNotFound):
		return autherrors.ErrLocationNotFound
	case errors.Is(err, autherrors.ErrInstructorNotFound):
		return autherrors.ErrInstructorNotFound
	default:
		return autherrors.ErrUnavailable
	}
}

func validEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

func validInvitationStatus(status authentity.InvitationStatus) bool {
	switch status {
	case authentity.InvitationStatusPending,
		authentity.InvitationStatusAccepted,
		authentity.InvitationStatusExpired,
		authentity.InvitationStatusRevoked:
		return true
	default:
		return false
	}
}

func validAthleteStatus(status string) bool {
	switch status {
	case "active", "paused", "inactive":
		return true
	default:
		return false
	}
}

func validInstructorStatus(status string) bool {
	switch status {
	case "active", "traveling", "inactive":
		return true
	default:
		return false
	}
}

func trimPtr(value *string) *string {
	if value == nil {
		return nil
	}
	v := strings.TrimSpace(*value)
	if v == "" {
		return nil
	}
	return &v
}

func trimValue(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func randomCode(prefix string) (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + "-" + strings.ToUpper(hex.EncodeToString(b)), nil
}
