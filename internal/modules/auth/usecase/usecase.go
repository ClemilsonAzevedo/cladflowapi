package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyports "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/ports"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/ports"
)

const (
	loginCodeTTL    = 10 * time.Minute
	loginCodeMaxTry = 5
	sessionTTLShort = 24 * time.Hour
	sessionTTLLong  = 7 * 24 * time.Hour
	otpExpiresLabel = "10 minutos"
	minPasswordLen  = 8
)

type UseCase struct {
	users       ports.UserRepository
	codes       ports.LoginCodeRepository
	sessions    ports.SessionRepository
	invitations ports.InvitationRepository
	academies   academyports.AcademyRepository
	password    ports.PasswordService
	token       ports.TokenService
	code        ports.CodeService
	notifier    ports.Notifier
	throttle    ports.LoginThrottler
}

func New(
	users ports.UserRepository,
	codes ports.LoginCodeRepository,
	sessions ports.SessionRepository,
	invitations ports.InvitationRepository,
	academies academyports.AcademyRepository,
	password ports.PasswordService,
	token ports.TokenService,
	code ports.CodeService,
	notifier ports.Notifier,
	throttle ports.LoginThrottler,
) *UseCase {
	return &UseCase{
		users:       users,
		codes:       codes,
		sessions:    sessions,
		invitations: invitations,
		academies:   academies,
		password:    password,
		token:       token,
		code:        code,
		notifier:    notifier,
		throttle:    throttle,
	}
}

// LoginResult é o resultado do Login — apenas indica que o código foi enviado.
type LoginResult struct {
	Email        string
	RequiresCode bool
}

type LoginInput struct {
	Email        string
	Password     string
	IP           string
	AllowedRoles []string // se preenchido, bloqueia antes de emitir OTP
}

// Login valida email + password, aplica throttle, emite OTP e envia por email.
func (u *UseCase) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	email := normalizeEmail(in.Email)
	password := strings.TrimSpace(in.Password)

	if email == "" || len(password) < 6 {
		return nil, autherrors.ErrInvalidInput
	}

	throttleKey := loginThrottleKey(email, in.IP)
	if _, err := u.throttle.Check(ctx, throttleKey); err != nil {
		return nil, err
	}

	user, err := u.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, autherrors.ErrUserNotFound) {
			_ = u.throttle.RegisterFailure(ctx, throttleKey)
			return nil, autherrors.ErrInvalidCredentials
		}
		return nil, autherrors.ErrUnavailable
	}

	if user.Status != authentity.UserStatusActive {
		return nil, autherrors.ErrUserNotActive
	}

	if !u.password.Verify(password, user.PasswordHash) {
		_ = u.throttle.RegisterFailure(ctx, throttleKey)
		return nil, autherrors.ErrInvalidCredentials
	}

	if len(in.AllowedRoles) > 0 {
		role, _ := u.users.FindRoleByUser(ctx, user.ID)
		if !containsRole(in.AllowedRoles, role) {
			return nil, autherrors.ErrForbiddenPlatform
		}
	}

	// Login válido — limpa o contador de falhas.
	_ = u.throttle.Reset(ctx, throttleKey)

	if err := u.issueOTP(ctx, user, authentity.LoginCodePurposeSignIn, "login"); err != nil {
		return nil, err
	}

	return &LoginResult{Email: email, RequiresCode: true}, nil
}

// ResendLoginCode emite um novo OTP de login para utilizadores activos.
func (u *UseCase) ResendLoginCode(ctx context.Context, email string, allowedRoles []string) error {
	email = normalizeEmail(email)
	if email == "" {
		return autherrors.ErrInvalidInput
	}

	user, err := u.users.FindByEmail(ctx, email)
	if err != nil {
		return autherrors.ErrInvalidCredentials
	}
	if user.Status != authentity.UserStatusActive {
		return autherrors.ErrUserNotActive
	}
	if len(allowedRoles) > 0 {
		role, _ := u.users.FindRoleByUser(ctx, user.ID)
		if !containsRole(allowedRoles, role) {
			return autherrors.ErrForbiddenPlatform
		}
	}

	return u.issueOTP(ctx, user, authentity.LoginCodePurposeSignIn, "login")
}

// issueOTP gera um código, persiste o hash e envia por email/notifier.
// purpose escolhe o template (sign_in vs forgot_password).
func (u *UseCase) issueOTP(ctx context.Context, user *authentity.User, purpose authentity.LoginCodePurpose, kind string) error {
	_ = u.codes.InvalidatePrevious(ctx, user.ID, purpose)

	plainCode, err := u.code.Generate()
	if err != nil {
		return autherrors.ErrUnavailable
	}

	loginCode := &authentity.LoginCode{
		UserID:    user.ID,
		CodeHash:  u.code.Hash(plainCode),
		Purpose:   purpose,
		ExpiresAt: time.Now().Add(loginCodeTTL),
	}
	if err := u.codes.Create(ctx, loginCode); err != nil {
		return autherrors.ErrUnavailable
	}

	switch kind {
	case "password_reset":
		_ = u.notifier.SendPasswordReset(ctx, ports.PasswordResetMessage{
			ToEmail:   user.Email,
			ToName:    user.Name,
			Code:      plainCode,
			ExpiresIn: otpExpiresLabel,
		})
	default:
		_ = u.notifier.SendLoginCode(ctx, ports.LoginCodeMessage{
			ToEmail:   user.Email,
			ToName:    user.Name,
			Code:      plainCode,
			ExpiresIn: otpExpiresLabel,
		})
	}
	return nil
}

// SessionPayload contém os dados devolvidos após autenticação completa.
type SessionPayload struct {
	AccessToken     string
	AccessExpiresAt time.Time
	RefreshToken    string
	User            *authentity.User
	Academy         *academyentity.Academy
	Role            string
	Platform        authentity.DevicePlatform
	RememberMe      bool
}

// LoginVerify valida o OTP, cria a sessão e emite os tokens.
func (u *UseCase) LoginVerify(
	ctx context.Context,
	email, code, deviceName string,
	platform authentity.DevicePlatform,
	rememberMe bool,
	ipAddress, userAgent *string,
) (*SessionPayload, error) {
	email = normalizeEmail(email)
	code = strings.TrimSpace(code)

	if email == "" || code == "" {
		return nil, autherrors.ErrInvalidInput
	}

	user, err := u.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, autherrors.ErrInvalidCredentials
	}
	if user.Status != authentity.UserStatusActive {
		return nil, autherrors.ErrUserNotActive
	}

	if err := u.consumeOTP(ctx, user.ID, code, authentity.LoginCodePurposeSignIn); err != nil {
		return nil, err
	}

	_ = u.users.TouchLastLogin(ctx, user.ID)

	return u.issueSession(ctx, user, platform, rememberMe, deviceName, ipAddress, userAgent)
}

// consumeOTP valida o código (incl. expiração e tentativas) e marca-o como consumido.
func (u *UseCase) consumeOTP(ctx context.Context, userID string, code string, purpose authentity.LoginCodePurpose) error {
	loginCode, err := u.codes.FindActive(ctx, userID, purpose)
	if err != nil {
		return autherrors.ErrInvalidOTP
	}

	if time.Now().After(loginCode.ExpiresAt) {
		_ = u.codes.Consume(ctx, loginCode.ID)
		return autherrors.ErrOTPExpired
	}

	if loginCode.Attempts >= loginCodeMaxTry {
		_ = u.codes.Consume(ctx, loginCode.ID)
		return autherrors.ErrOTPMaxTries
	}

	if loginCode.CodeHash != u.code.Hash(code) {
		_ = u.codes.IncrementAttempts(ctx, loginCode.ID)
		return autherrors.ErrInvalidOTP
	}

	_ = u.codes.Consume(ctx, loginCode.ID)
	return nil
}

// issueSession cria os tokens, persiste a session e devolve o payload.
func (u *UseCase) issueSession(
	ctx context.Context,
	user *authentity.User,
	platform authentity.DevicePlatform,
	rememberMe bool,
	deviceName string,
	ipAddress, userAgent *string,
) (*SessionPayload, error) {
	academyID, _ := u.users.FindAcademyIDByUser(ctx, user.ID)

	accessToken, err := u.token.GenerateAccess(user.ID, user.Email, academyID)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	refreshToken, err := u.token.GenerateRefresh()
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}

	ttl := sessionTTLShort
	if rememberMe {
		ttl = sessionTTLLong
	}

	dn := deviceName
	session := &authentity.DeviceSession{
		UserID:           user.ID,
		RefreshTokenHash: u.token.HashToken(refreshToken),
		DeviceName:       &dn,
		Platform:         platform,
		IPAddress:        ipAddress,
		UserAgent:        userAgent,
		RememberMe:       rememberMe,
		ExpiresAt:        time.Now().Add(ttl),
	}
	if err := u.sessions.Create(ctx, session); err != nil {
		return nil, autherrors.ErrUnavailable
	}

	var academy *academyentity.Academy
	if academyID != "" {
		academy, _ = u.academies.FindByID(ctx, academyID)
	}
	role, _ := u.users.FindRoleByUser(ctx, user.ID)

	return &SessionPayload{
		AccessToken:     accessToken,
		AccessExpiresAt: u.token.AccessExpiresAt(),
		RefreshToken:    refreshToken,
		User:            user,
		Academy:         academy,
		Role:            role,
		Platform:        platform,
		RememberMe:      rememberMe,
	}, nil
}

// Refresh valida o refresh token e roda os tokens.
func (u *UseCase) Refresh(ctx context.Context, refreshToken string) (*SessionPayload, error) {
	if refreshToken == "" {
		return nil, autherrors.ErrInvalidInput
	}

	tokenHash := u.token.HashToken(refreshToken)

	session, err := u.sessions.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, autherrors.ErrSessionNotFound
	}

	if session.RevokedAt != nil {
		return nil, autherrors.ErrSessionRevoked
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, autherrors.ErrSessionExpired
	}

	user, err := u.users.FindByID(ctx, session.UserID)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	if user.Status != authentity.UserStatusActive {
		_ = u.sessions.Revoke(ctx, tokenHash)
		return nil, autherrors.ErrSessionRevoked
	}

	// Rotação, ou seja, revoga o token antigo.
	_ = u.sessions.Revoke(ctx, tokenHash)

	academyID, _ := u.users.FindAcademyIDByUser(ctx, user.ID)

	newAccessToken, err := u.token.GenerateAccess(user.ID, user.Email, academyID)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	newRefreshToken, err := u.token.GenerateRefresh()
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}

	ttl := sessionTTLShort
	if session.RememberMe {
		ttl = sessionTTLLong
	}

	newSession := &authentity.DeviceSession{
		UserID:           user.ID,
		RefreshTokenHash: u.token.HashToken(newRefreshToken),
		DeviceName:       session.DeviceName,
		Platform:         session.Platform,
		IPAddress:        session.IPAddress,
		UserAgent:        session.UserAgent,
		RememberMe:       session.RememberMe,
		ExpiresAt:        time.Now().Add(ttl),
	}
	if err := u.sessions.Create(ctx, newSession); err != nil {
		return nil, autherrors.ErrUnavailable
	}
	// Marca esta nova sessão como vista — começou a ser usada agora mesmo.
	_ = u.sessions.TouchLastSeen(ctx, newSession.ID)

	var academy *academyentity.Academy
	if academyID != "" {
		academy, _ = u.academies.FindByID(ctx, academyID)
	}
	role, _ := u.users.FindRoleByUser(ctx, user.ID)

	return &SessionPayload{
		AccessToken:     newAccessToken,
		AccessExpiresAt: u.token.AccessExpiresAt(),
		RefreshToken:    newRefreshToken,
		User:            user,
		Academy:         academy,
		Role:            role,
		Platform:        session.Platform,
		RememberMe:      session.RememberMe,
	}, nil
}

// GetSession devolve os dados da sessão actual a partir do userID extraído do accessToken.
// O refreshTokenHash é opcional — se vazio (ex: cliente sem cookie), devolve
// igual os dados do user/academy mas sem detalhes de plataforma/RememberMe.
func (u *UseCase) GetSession(ctx context.Context, userID string, refreshTokenHash string) (*SessionPayload, error) {
	user, err := u.users.FindByID(ctx, userID)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	if user.Status != authentity.UserStatusActive {
		return nil, autherrors.ErrSessionRevoked
	}

	academyID, _ := u.users.FindAcademyIDByUser(ctx, user.ID)
	var academy *academyentity.Academy
	if academyID != "" {
		academy, _ = u.academies.FindByID(ctx, academyID)
	}

	payload := &SessionPayload{
		User:    user,
		Academy: academy,
	}
	payload.Role, _ = u.users.FindRoleByUser(ctx, user.ID)

	if refreshTokenHash != "" {
		session, err := u.sessions.FindByTokenHash(ctx, refreshTokenHash)
		if err == nil && session.RevokedAt == nil && time.Now().Before(session.ExpiresAt) {
			payload.Platform = session.Platform
			payload.RememberMe = session.RememberMe
			_ = u.sessions.TouchLastSeen(ctx, session.ID)
		}
	}

	return payload, nil
}

// Logout revoga a sessão actual.
func (u *UseCase) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return autherrors.ErrInvalidInput
	}
	tokenHash := u.token.HashToken(refreshToken)
	if err := u.sessions.Revoke(ctx, tokenHash); err != nil {
		return autherrors.ErrUnavailable
	}
	return nil
}

// LogoutAll revoga todas as sessões activas do user. Se keepRefreshToken
// não for vazio, mantém essa sessão activa (ex: "sair de todos os outros
// dispositivos" mantém a actual).
func (u *UseCase) LogoutAll(ctx context.Context, userID string, keepRefreshToken string) (int, error) {
	if userID == "" {
		return 0, autherrors.ErrInvalidInput
	}
	exceptHash := ""
	if keepRefreshToken != "" {
		exceptHash = u.token.HashToken(keepRefreshToken)
	}
	revoked, err := u.sessions.RevokeAllForUser(ctx, userID, exceptHash)
	if err != nil {
		return 0, autherrors.ErrUnavailable
	}
	return revoked, nil
}

// ListSessions devolve as sessões activas do utilizador (para "dispositivos
// ligados" no perfil).
func (u *UseCase) ListSessions(ctx context.Context, userID string) ([]authentity.DeviceSession, error) {
	if userID == "" {
		return nil, autherrors.ErrInvalidInput
	}
	sessions, err := u.sessions.ListActiveByUser(ctx, userID)
	if err != nil {
		return nil, autherrors.ErrUnavailable
	}
	return sessions, nil
}

// ForgotPassword inicia o flow de recuperação. Por design, devolve o mesmo
// resultado para emails inexistentes, inactivos ou não permitidos na plataforma.
func (u *UseCase) ForgotPassword(ctx context.Context, email string, allowedRoles []string) error {
	email = normalizeEmail(email)
	if email == "" {
		return autherrors.ErrInvalidInput
	}

	user, err := u.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, autherrors.ErrUserNotFound) {
			return nil
		}
		return autherrors.ErrUnavailable
	}
	if user.Status != authentity.UserStatusActive {
		return nil
	}

	if len(allowedRoles) > 0 {
		role, _ := u.users.FindRoleByUser(ctx, user.ID)
		if !containsRole(allowedRoles, role) {
			return nil
		}
	}

	return u.issueOTP(ctx, user, authentity.LoginCodePurposeForgotPassword, "password_reset")
}

type ResetPasswordInput struct {
	Email       string
	Code        string
	NewPassword string
}

// ResetPassword valida o OTP de forgot_password e define a nova palavra-passe.
// Em sucesso, revoga todas as sessões activas (forçando re-login em todos
// os dispositivos).
func (u *UseCase) ResetPassword(ctx context.Context, in ResetPasswordInput) error {
	email := normalizeEmail(in.Email)
	code := strings.TrimSpace(in.Code)
	if email == "" || code == "" {
		return autherrors.ErrInvalidInput
	}
	if !isStrongPassword(in.NewPassword) {
		return autherrors.ErrPasswordTooWeak
	}

	user, err := u.users.FindByEmail(ctx, email)
	if err != nil {
		return autherrors.ErrInvalidOTP
	}

	if err := u.consumeOTP(ctx, user.ID, code, authentity.LoginCodePurposeForgotPassword); err != nil {
		return err
	}

	hash, err := u.password.Hash(in.NewPassword)
	if err != nil {
		return autherrors.ErrUnavailable
	}
	if err := u.users.UpdatePasswordHash(ctx, user.ID, hash); err != nil {
		return autherrors.ErrUnavailable
	}

	// Por segurança: revoga todas as sessões; o utilizador faz login de novo.
	_, _ = u.sessions.RevokeAllForUser(ctx, user.ID, "")

	return nil
}

type ChangePasswordInput struct {
	UserID          string
	CurrentPassword string
	NewPassword     string
}

func (u *UseCase) ChangePassword(ctx context.Context, in ChangePasswordInput) error {
	if in.UserID == "" || strings.TrimSpace(in.CurrentPassword) == "" {
		return autherrors.ErrInvalidInput
	}
	if !isStrongPassword(in.NewPassword) {
		return autherrors.ErrPasswordTooWeak
	}

	user, err := u.users.FindByID(ctx, in.UserID)
	if err != nil {
		return autherrors.ErrUnavailable
	}

	if !u.password.Verify(in.CurrentPassword, user.PasswordHash) {
		return autherrors.ErrCurrentPasswordInvalid
	}

	hash, err := u.password.Hash(in.NewPassword)
	if err != nil {
		return autherrors.ErrUnavailable
	}
	return u.users.UpdatePasswordHash(ctx, user.ID, hash)
}

func isStrongPassword(p string) bool {
	if len(p) < minPasswordLen {
		return false
	}
	return true
}

func loginThrottleKey(email, ip string) string {
	if ip == "" {
		return email
	}
	return email + "|" + ip
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func containsRole(allowed []string, role string) bool {
	for _, r := range allowed {
		if r == role {
			return true
		}
	}
	return false
}
