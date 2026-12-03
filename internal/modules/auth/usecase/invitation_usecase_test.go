package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/ports"
)

func TestCreateInvitationAthlete(t *testing.T) {
	uc, deps := newInvitationTestUseCase()
	birthDate := dateForTest("2000-01-02")
	phone := "+244900000000"

	result, err := uc.CreateInvitation(context.Background(), CreateInvitationInput{
		AcademyID:               "10",
		InvitedByUserID:         "1",
		TargetType:              "athlete",
		Email:                   " Aluno@Example.com ",
		Name:                    "Aluno Teste",
		PlanID:                  "5",
		LocationID:              "6",
		ResponsibleInstructorID: "7",
		Status:                  "active",
		Belt:                    "branca",
		Degree:                  1,
		BirthDate:               &birthDate,
		Phone:                   &phone,
	})
	if err != nil {
		t.Fatalf("create athlete invitation: %v", err)
	}

	if result.Invitation.TargetType != authentity.InvitationTargetTypeAthlete {
		t.Fatalf("expected athlete invitation, got %s", result.Invitation.TargetType)
	}
	if deps.invitations.athleteParams.User.Status != authentity.UserStatusInvited {
		t.Fatalf("expected invited user, got %s", deps.invitations.athleteParams.User.Status)
	}
	if deps.invitations.athleteParams.Profile.Email != "aluno@example.com" {
		t.Fatalf("expected normalized email, got %s", deps.invitations.athleteParams.Profile.Email)
	}
	if deps.invitations.athleteParams.Profile.PlanID != "5" {
		t.Fatalf("expected plan id 5, got %s", deps.invitations.athleteParams.Profile.PlanID)
	}
	if deps.notifier.lastInvitation.Code != "111111" {
		t.Fatalf("expected invitation code sent, got %s", deps.notifier.lastInvitation.Code)
	}
}

func TestCreateInvitationInstructor(t *testing.T) {
	uc, deps := newInvitationTestUseCase()

	result, err := uc.CreateInvitation(context.Background(), CreateInvitationInput{
		AcademyID:       "10",
		InvitedByUserID: "1",
		TargetType:      "instructor",
		Email:           "prof@example.com",
		Name:            "Professor Teste",
		Status:          "active",
		Belt:            "preta",
		Degree:          2,
		LocationIDs:     []string{"2", "3"},
	})
	if err != nil {
		t.Fatalf("create instructor invitation: %v", err)
	}

	if result.Invitation.TargetType != authentity.InvitationTargetTypeInstructor {
		t.Fatalf("expected instructor invitation, got %s", result.Invitation.TargetType)
	}
	if len(deps.invitations.instructorParams.Profile.LocationIDs) != 2 {
		t.Fatalf("expected instructor locations")
	}
}

func TestCreateInvitationRejectsUnauthorizedInviter(t *testing.T) {
	uc, deps := newInvitationTestUseCase()
	deps.invitations.allowStaff = false
	birthDate := dateForTest("2000-01-02")
	phone := "+244900000000"

	_, err := uc.CreateInvitation(context.Background(), CreateInvitationInput{
		AcademyID:               "10",
		InvitedByUserID:         "1",
		TargetType:              "athlete",
		Email:                   "aluno@example.com",
		Name:                    "Aluno Teste",
		PlanID:                  "5",
		LocationID:              "6",
		ResponsibleInstructorID: "7",
		Status:                  "active",
		Belt:                    "branca",
		BirthDate:               &birthDate,
		Phone:                   &phone,
	})
	if !errors.Is(err, autherrors.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if deps.invitations.athleteParams.User != nil {
		t.Fatalf("did not expect invitation creation")
	}
}

func TestCreateInvitationRejectsExistingEmail(t *testing.T) {
	uc, deps := newInvitationTestUseCase()
	deps.users.byEmail["aluno@example.com"] = &authentity.User{
		ID:     "90",
		Email:  "aluno@example.com",
		Status: authentity.UserStatusActive,
	}
	birthDate := dateForTest("2000-01-02")
	phone := "+244900000000"

	_, err := uc.CreateInvitation(context.Background(), CreateInvitationInput{
		AcademyID:               "10",
		InvitedByUserID:         "1",
		TargetType:              "athlete",
		Email:                   "aluno@example.com",
		Name:                    "Aluno Teste",
		PlanID:                  "5",
		LocationID:              "6",
		ResponsibleInstructorID: "7",
		Status:                  "active",
		Belt:                    "branca",
		BirthDate:               &birthDate,
		Phone:                   &phone,
	})
	if !errors.Is(err, autherrors.ErrEmailAlreadyUsed) {
		t.Fatalf("expected email conflict, got %v", err)
	}
}

func TestResendInvitationRotatesOTPAndToken(t *testing.T) {
	uc, deps := newInvitationTestUseCase()
	deps.codes.values = []string{"222222"}
	deps.tokens.refreshValues = []string{"new-token"}
	deps.users.byID["20"] = &authentity.User{ID: "20", Name: "Aluno", Email: "aluno@example.com"}
	deps.invitations.items["30"] = authentity.UserInvitation{
		ID:          "30",
		AcademyID:   "10",
		UserID:      "20",
		TargetType:  authentity.InvitationTargetTypeAthlete,
		Email:       "aluno@example.com",
		TokenHash:   "old-token-hash",
		OTPCodeHash: "hash:111111",
		Status:      authentity.InvitationStatusPending,
		ExpiresAt:   time.Now().Add(time.Hour),
	}

	result, err := uc.ResendInvitation(context.Background(), "10", "1", "30")
	if err != nil {
		t.Fatalf("resend invitation: %v", err)
	}

	if result.Invitation.TokenHash != "token:new-token" {
		t.Fatalf("expected rotated token, got %s", result.Invitation.TokenHash)
	}
	if result.Invitation.OTPCodeHash != "hash:222222" {
		t.Fatalf("expected rotated otp, got %s", result.Invitation.OTPCodeHash)
	}
	if result.Invitation.ResendCount != 1 {
		t.Fatalf("expected resend count 1, got %d", result.Invitation.ResendCount)
	}
	if deps.notifier.lastInvitation.Code != "222222" {
		t.Fatalf("expected resent code, got %s", deps.notifier.lastInvitation.Code)
	}
}

func TestAcceptInvitationActivatesUserAndIssuesSession(t *testing.T) {
	uc, deps := newInvitationTestUseCase()
	deps.users.byID["20"] = &authentity.User{ID: "20", Name: "Aluno", Email: "aluno@example.com", Status: authentity.UserStatusInvited}
	deps.users.academyByUser["20"] = "10"
	deps.invitations.items["30"] = authentity.UserInvitation{
		ID:          "30",
		AcademyID:   "10",
		UserID:      "20",
		TargetType:  authentity.InvitationTargetTypeAthlete,
		Email:       "aluno@example.com",
		OTPCodeHash: "hash:111111",
		Status:      authentity.InvitationStatusPending,
		ExpiresAt:   time.Now().Add(time.Hour),
	}

	session, err := uc.AcceptInvitation(context.Background(), AcceptInvitationInput{
		Email:       "aluno@example.com",
		Code:        "111111",
		NewPassword: "password123",
		DeviceName:  "iPhone",
		Platform:    authentity.DevicePlatformIOS,
	})
	if err != nil {
		t.Fatalf("accept invitation: %v", err)
	}

	if deps.users.byID["20"].Status != authentity.UserStatusActive {
		t.Fatalf("expected active user, got %s", deps.users.byID["20"].Status)
	}
	if deps.invitations.items["30"].Status != authentity.InvitationStatusAccepted {
		t.Fatalf("expected accepted invitation, got %s", deps.invitations.items["30"].Status)
	}
	if session.AccessToken != "access:20:10" || session.RefreshToken == "" {
		t.Fatalf("expected issued session, got %#v", session)
	}
}

func TestAcceptInvitationInvalidOTPIncrementsAttempts(t *testing.T) {
	uc, deps := newInvitationTestUseCase()
	deps.users.byID["20"] = &authentity.User{ID: "20", Name: "Aluno", Email: "aluno@example.com", Status: authentity.UserStatusInvited}
	deps.invitations.items["30"] = authentity.UserInvitation{
		ID:          "30",
		AcademyID:   "10",
		UserID:      "20",
		Email:       "aluno@example.com",
		OTPCodeHash: "hash:111111",
		Status:      authentity.InvitationStatusPending,
		ExpiresAt:   time.Now().Add(time.Hour),
	}

	_, err := uc.AcceptInvitation(context.Background(), AcceptInvitationInput{
		Email:       "aluno@example.com",
		Code:        "999999",
		NewPassword: "password123",
		Platform:    authentity.DevicePlatformAndroid,
	})
	if !errors.Is(err, autherrors.ErrInvalidOTP) {
		t.Fatalf("expected invalid otp, got %v", err)
	}
	if deps.invitations.items["30"].OTPAttempts != 1 {
		t.Fatalf("expected attempts increment, got %d", deps.invitations.items["30"].OTPAttempts)
	}
}

// =============================================================
// Infra de testes
// =============================================================

type invitationTestDeps struct {
	users       *invitationUserRepoStub
	codes       *invitationCodeServiceStub
	sessions    *invitationSessionRepoStub
	invitations *invitationRepoStub
	academies   *invitationAcademyRepoStub
	passwords   *invitationPasswordServiceStub
	tokens      *invitationTokenServiceStub
	notifier    *invitationNotifierStub
	throttle    *invitationThrottlerStub
}

func newInvitationTestUseCase() (*UseCase, *invitationTestDeps) {
	deps := &invitationTestDeps{
		users: &invitationUserRepoStub{
			byEmail:       map[string]*authentity.User{},
			byID:          map[string]*authentity.User{},
			academyByUser: map[string]string{},
		},
		codes:       &invitationCodeServiceStub{values: []string{"111111"}},
		sessions:    &invitationSessionRepoStub{},
		invitations: &invitationRepoStub{allowStaff: true, items: map[string]authentity.UserInvitation{}},
		academies:   &invitationAcademyRepoStub{academy: &academyentity.Academy{ID: "10", Name: "Cladflow Academy"}},
		passwords:   &invitationPasswordServiceStub{},
		tokens:      &invitationTokenServiceStub{refreshValues: []string{"token-1"}},
		notifier:    &invitationNotifierStub{},
		throttle:    &invitationThrottlerStub{},
	}
	uc := New(
		deps.users,
		&invitationLoginCodeRepoStub{},
		deps.sessions,
		deps.invitations,
		deps.academies,
		deps.passwords,
		deps.tokens,
		deps.codes,
		deps.notifier,
		deps.throttle,
	)
	deps.invitations.users = deps.users
	return uc, deps
}

// --- UserRepository stub ---

type invitationUserRepoStub struct {
	byEmail       map[string]*authentity.User
	byID          map[string]*authentity.User
	academyByUser map[string]string
	touchedUserID string
}

func (r *invitationUserRepoStub) Create(_ context.Context, user *authentity.User) error {
	user.ID = "1"
	r.byID[user.ID] = user
	r.byEmail[user.Email] = user
	return nil
}
func (r *invitationUserRepoStub) FindByEmail(_ context.Context, email string) (*authentity.User, error) {
	if user, ok := r.byEmail[email]; ok {
		return user, nil
	}
	return nil, autherrors.ErrUserNotFound
}
func (r *invitationUserRepoStub) FindByID(_ context.Context, id string) (*authentity.User, error) {
	if user, ok := r.byID[id]; ok {
		return user, nil
	}
	return nil, autherrors.ErrUserNotFound
}
func (r *invitationUserRepoStub) TouchLastLogin(_ context.Context, userID string) error {
	r.touchedUserID = userID
	return nil
}
func (r *invitationUserRepoStub) UpdatePasswordHash(_ context.Context, userID string, passwordHash string) error {
	if user, ok := r.byID[userID]; ok {
		user.PasswordHash = passwordHash
		return nil
	}
	return autherrors.ErrUserNotFound
}
func (r *invitationUserRepoStub) FindAcademyIDByUser(_ context.Context, userID string) (string, error) {
	return r.academyByUser[userID], nil
}
func (r *invitationUserRepoStub) FindRoleByUser(_ context.Context, userID string) (string, error) {
	if _, ok := r.academyByUser[userID]; ok {
		return "athlete", nil
	}
	return "", nil
}

// --- LoginCodeRepository stub ---

type invitationLoginCodeRepoStub struct{}

func (r *invitationLoginCodeRepoStub) Create(context.Context, *authentity.LoginCode) error {
	return nil
}
func (r *invitationLoginCodeRepoStub) FindActive(context.Context, string, authentity.LoginCodePurpose) (*authentity.LoginCode, error) {
	return nil, autherrors.ErrInvalidOTP
}
func (r *invitationLoginCodeRepoStub) IncrementAttempts(context.Context, string) error { return nil }
func (r *invitationLoginCodeRepoStub) Consume(context.Context, string) error           { return nil }
func (r *invitationLoginCodeRepoStub) InvalidatePrevious(context.Context, string, authentity.LoginCodePurpose) error {
	return nil
}

// --- SessionRepository stub ---

type invitationSessionRepoStub struct {
	created []*authentity.DeviceSession
}

func (r *invitationSessionRepoStub) Create(_ context.Context, session *authentity.DeviceSession) error {
	session.ID = "1"
	r.created = append(r.created, session)
	return nil
}
func (r *invitationSessionRepoStub) FindByTokenHash(context.Context, string) (*authentity.DeviceSession, error) {
	return nil, autherrors.ErrSessionNotFound
}
func (r *invitationSessionRepoStub) Revoke(context.Context, string) error { return nil }
func (r *invitationSessionRepoStub) RevokeAllForUser(context.Context, string, string) (int, error) {
	return 0, nil
}
func (r *invitationSessionRepoStub) ListActiveByUser(context.Context, string) ([]authentity.DeviceSession, error) {
	return nil, nil
}
func (r *invitationSessionRepoStub) TouchLastSeen(context.Context, string) error { return nil }

// --- InvitationRepository stub ---

type invitationRepoStub struct {
	allowStaff       bool
	items            map[string]authentity.UserInvitation
	users            *invitationUserRepoStub
	athleteParams    ports.CreateAthleteInvitationParams
	instructorParams ports.CreateInstructorInvitationParams
}

func (r *invitationRepoStub) IsActiveStaff(context.Context, string, string) (bool, error) {
	return r.allowStaff, nil
}

func (r *invitationRepoStub) CreateAthleteInvitation(_ context.Context, in ports.CreateAthleteInvitationParams) (*authentity.UserInvitation, error) {
	r.athleteParams = in
	in.User.ID = "20"
	in.Invitation.ID = "30"
	in.Invitation.UserID = "20"
	in.Invitation.TargetID = "40"
	r.items[in.Invitation.ID] = *in.Invitation
	return in.Invitation, nil
}

func (r *invitationRepoStub) CreateInstructorInvitation(_ context.Context, in ports.CreateInstructorInvitationParams) (*authentity.UserInvitation, error) {
	r.instructorParams = in
	in.User.ID = "21"
	in.Invitation.ID = "31"
	in.Invitation.UserID = "21"
	in.Invitation.TargetID = "41"
	r.items[in.Invitation.ID] = *in.Invitation
	return in.Invitation, nil
}

func (r *invitationRepoStub) ListByAcademy(_ context.Context, academyID string, status *authentity.InvitationStatus) ([]authentity.UserInvitation, error) {
	out := []authentity.UserInvitation{}
	for _, item := range r.items {
		if item.AcademyID != academyID {
			continue
		}
		if status != nil && item.Status != *status {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

func (r *invitationRepoStub) FindByIDForAcademy(_ context.Context, academyID, invitationID string) (*authentity.UserInvitation, error) {
	item, ok := r.items[invitationID]
	if !ok || item.AcademyID != academyID {
		return nil, autherrors.ErrInvitationNotFound
	}
	return &item, nil
}

func (r *invitationRepoStub) FindPendingByEmail(_ context.Context, email string) (*authentity.UserInvitation, error) {
	for _, item := range r.items {
		if item.Email == email && item.Status == authentity.InvitationStatusPending {
			copy := item
			return &copy, nil
		}
	}
	return nil, autherrors.ErrInvitationNotFound
}

func (r *invitationRepoStub) Resend(_ context.Context, academyID, invitationID string, tokenHash, otpHash string, expiresAt time.Time) (*authentity.UserInvitation, error) {
	item, ok := r.items[invitationID]
	if !ok || item.AcademyID != academyID || item.Status != authentity.InvitationStatusPending {
		return nil, autherrors.ErrInvitationNotFound
	}
	now := time.Now()
	item.TokenHash = tokenHash
	item.OTPCodeHash = otpHash
	item.OTPAttempts = 0
	item.ExpiresAt = expiresAt
	item.ResentAt = &now
	item.ResendCount++
	r.items[invitationID] = item
	return &item, nil
}

func (r *invitationRepoStub) Revoke(_ context.Context, academyID, invitationID string) (*authentity.UserInvitation, error) {
	item, ok := r.items[invitationID]
	if !ok || item.AcademyID != academyID || item.Status != authentity.InvitationStatusPending {
		return nil, autherrors.ErrInvitationNotFound
	}
	now := time.Now()
	item.Status = authentity.InvitationStatusRevoked
	item.RevokedAt = &now
	r.items[invitationID] = item
	return &item, nil
}

func (r *invitationRepoStub) IncrementOTPAttempts(_ context.Context, invitationID string) error {
	item := r.items[invitationID]
	item.OTPAttempts++
	r.items[invitationID] = item
	return nil
}

func (r *invitationRepoStub) Accept(_ context.Context, invitationID, userID string, passwordHash string) error {
	item := r.items[invitationID]
	item.Status = authentity.InvitationStatusAccepted
	now := time.Now()
	item.AcceptedAt = &now
	r.items[invitationID] = item
	if r.users != nil {
		if user, ok := r.users.byID[userID]; ok {
			user.PasswordHash = passwordHash
			user.Status = authentity.UserStatusActive
			user.EmailVerifiedAt = &now
		}
	}
	return nil
}

// --- AcademyRepository stub ---

type invitationAcademyRepoStub struct {
	academy *academyentity.Academy
}

func (r *invitationAcademyRepoStub) Create(context.Context, *academyentity.Academy) error { return nil }
func (r *invitationAcademyRepoStub) FindByID(context.Context, string) (*academyentity.Academy, error) {
	if r.academy == nil {
		return nil, academyerrors.ErrAcademyNotFound
	}
	return r.academy, nil
}
func (r *invitationAcademyRepoStub) FindBySlug(context.Context, string) (*academyentity.Academy, error) {
	return nil, academyerrors.ErrAcademyNotFound
}
func (r *invitationAcademyRepoStub) Update(context.Context, *academyentity.Academy) error { return nil }

// --- PasswordService stub ---

type invitationPasswordServiceStub struct{}

func (s *invitationPasswordServiceStub) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}
func (s *invitationPasswordServiceStub) Verify(string, string) bool { return true }

// --- TokenService stub ---

type invitationTokenServiceStub struct {
	refreshValues []string
}

func (s *invitationTokenServiceStub) GenerateAccess(userID string, _ string, academyID string) (string, error) {
	return "access:" + userID + ":" + academyID, nil
}
func (s *invitationTokenServiceStub) AccessExpiresAt() time.Time { return time.Now().Add(time.Hour) }
func (s *invitationTokenServiceStub) GenerateRefresh() (string, error) {
	if len(s.refreshValues) == 0 {
		return "refresh", nil
	}
	value := s.refreshValues[0]
	s.refreshValues = s.refreshValues[1:]
	return value, nil
}
func (s *invitationTokenServiceStub) HashToken(token string) string { return "token:" + token }
func (s *invitationTokenServiceStub) ParseAccess(string) (string, string, string, error) {
	return "", "", "", autherrors.ErrInvalidToken
}

// --- CodeService stub ---

type invitationCodeServiceStub struct {
	values []string
}

func (s *invitationCodeServiceStub) Generate() (string, error) {
	if len(s.values) == 0 {
		return "111111", nil
	}
	value := s.values[0]
	s.values = s.values[1:]
	return value, nil
}
func (s *invitationCodeServiceStub) Hash(code string) string { return "hash:" + code }

// --- Notifier stub ---

type invitationNotifierStub struct {
	lastInvitation ports.InvitationMessage
}

func (n *invitationNotifierStub) SendLoginCode(context.Context, ports.LoginCodeMessage) error {
	return nil
}
func (n *invitationNotifierStub) SendPasswordReset(context.Context, ports.PasswordResetMessage) error {
	return nil
}
func (n *invitationNotifierStub) SendInvitation(_ context.Context, in ports.InvitationMessage) error {
	n.lastInvitation = in
	return nil
}

// --- LoginThrottler stub ---

type invitationThrottlerStub struct{}

func (t *invitationThrottlerStub) Check(context.Context, string) (time.Duration, error) {
	return 0, nil
}
func (t *invitationThrottlerStub) RegisterFailure(context.Context, string) error { return nil }
func (t *invitationThrottlerStub) Reset(context.Context, string) error           { return nil }

// --- helpers ---

func dateForTest(value string) time.Time {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}
