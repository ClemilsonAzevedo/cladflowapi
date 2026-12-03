package auth

import (
	"context"
	"net/url"
	"strings"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/usecase"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

type UseCase interface {
	Login(ctx context.Context, in usecase.LoginInput) (*usecase.LoginResult, error)
	ResendLoginCode(ctx context.Context, email string, allowedRoles []string) error
	LoginVerify(ctx context.Context, email, code, deviceName string, platform authentity.DevicePlatform, rememberMe bool, ipAddress, userAgent *string) (*usecase.SessionPayload, error)
	Refresh(ctx context.Context, refreshToken string) (*usecase.SessionPayload, error)
	GetSession(ctx context.Context, userID string, refreshTokenHash string) (*usecase.SessionPayload, error)
	Logout(ctx context.Context, refreshToken string) error
	LogoutAll(ctx context.Context, userID string, keepRefreshToken string) (int, error)
	ListSessions(ctx context.Context, userID string) ([]authentity.DeviceSession, error)
	ForgotPassword(ctx context.Context, email string, allowedRoles []string) error
	ResetPassword(ctx context.Context, in usecase.ResetPasswordInput) error
	AcceptInvitation(ctx context.Context, in usecase.AcceptInvitationInput) (*usecase.SessionPayload, error)
	ChangePassword(ctx context.Context, in usecase.ChangePasswordInput) error
}

type Handler struct {
	useCase           UseCase
	tokenHashFn       func(string) string
	logger            *zap.Logger
	allowedOrigins    []string // CSRF: lista de origens permitidas no /auth/refresh (web)
	allowedLoginRoles []string // se preenchido, bloqueia login por papel antes de emitir OTP
	secureCookie      bool
}

func New(useCase UseCase, tokenHashFn func(string) string, logger *zap.Logger, allowedOrigins string, secureCookie bool, allowedLoginRoles ...string) *Handler {
	return &Handler{
		useCase:           useCase,
		tokenHashFn:       tokenHashFn,
		logger:            logger,
		allowedOrigins:    parseOriginList(allowedOrigins),
		allowedLoginRoles: allowedLoginRoles,
		secureCookie:      secureCookie,
	}
}

func parseOriginList(csv string) []string {
	if strings.TrimSpace(csv) == "" {
		return nil
	}
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// Login POST /v1/auth/login
func (h *Handler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}

	result, err := h.useCase.Login(c.Context(), usecase.LoginInput{
		Email:        req.Email,
		Password:     req.Password,
		IP:           c.IP(),
		AllowedRoles: h.allowedLoginRoles,
	})
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(loginResponseData{
		Email:        result.Email,
		RequiresCode: result.RequiresCode,
	}))
}

// ResendLoginCode POST /v1/auth/login/resend-code
func (h *Handler) ResendLoginCode(c fiber.Ctx) error {
	var req ResendLoginCodeRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}
	if err := h.useCase.ResendLoginCode(c.Context(), req.Email, h.allowedLoginRoles); err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(loginResponseData{
		Email:        strings.ToLower(strings.TrimSpace(req.Email)),
		RequiresCode: true,
	}))
}

// LoginVerify POST /v1/auth/login/verify
func (h *Handler) LoginVerify(c fiber.Ctx) error {
	var req LoginVerifyRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}

	ip := c.IP()
	ua := c.Get("User-Agent")

	result, err := h.useCase.LoginVerify(
		c.Context(),
		req.Email,
		req.Code,
		req.DeviceName,
		authentity.DevicePlatform(req.Platform),
		req.RememberMe,
		&ip,
		&ua,
	)
	if err != nil {
		return handleError(c, err)
	}

	data := toSessionResponseData(result)

	if isWebPlatform(req.Platform) {
		ttl := refreshCookieTTLShort
		if req.RememberMe {
			ttl = refreshCookieTTLLong
		}
		h.setRefreshCookie(c, result.RefreshToken, ttl)
	} else {
		data.RefreshToken = result.RefreshToken
	}

	return c.JSON(wrap(data))
}

// Refresh POST /v1/auth/refresh
//
// Web: lê refresh do cookie HttpOnly + valida Origin/Referer (CSRF).
// Mobile: lê refresh do body (sem CSRF check — mobile não usa cookies).
func (h *Handler) Refresh(c fiber.Ctx) error {
	refreshToken := c.Cookies(refreshCookieName)
	platform := "web"

	if refreshToken == "" {
		var req RefreshRequest
		_ = c.Bind().Body(&req)
		refreshToken = req.RefreshToken
		platform = "mobile"
	} else {
		// CSRF: valida Origin/Referer só para web (cookie path).
		if !h.checkOrigin(c) {
			return errResponse(c, fiber.StatusForbidden, autherrors.ErrCSRFOrigin)
		}
	}

	if refreshToken == "" {
		return errResponse(c, fiber.StatusUnauthorized, autherrors.ErrInvalidToken)
	}

	result, err := h.useCase.Refresh(c.Context(), refreshToken)
	if err != nil {
		return handleError(c, err)
	}

	if platform == "web" {
		ttl := refreshCookieTTLShort
		if result.RememberMe {
			ttl = refreshCookieTTLLong
		}
		h.setRefreshCookie(c, result.RefreshToken, ttl)
		return c.JSON(wrap(refreshWebResponseData{
			AccessToken: result.AccessToken,
			ExpiresAt:   result.AccessExpiresAt.Format(timeFormat),
			RememberMe:  result.RememberMe,
		}))
	}

	return c.JSON(wrap(refreshMobileResponseData{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
	}))
}

// checkOrigin valida que o pedido vem de uma origem permitida.
// Se a lista estiver vazia, aceita qualquer origem (deployments mobile-only
// ou single-origin atrás de proxy).
func (h *Handler) checkOrigin(c fiber.Ctx) bool {
	if len(h.allowedOrigins) == 0 {
		return true
	}
	origin := c.Get("Origin")
	if origin == "" {
		// Alguns browsers omitem Origin em GET, mas aqui é POST — sem Origin é suspeito.
		referer := c.Get("Referer")
		if referer == "" {
			return false
		}
		if u, err := url.Parse(referer); err == nil {
			origin = u.Scheme + "://" + u.Host
		}
	}
	for _, allowed := range h.allowedOrigins {
		if origin == allowed {
			return true
		}
	}
	return false
}

// GetSession GET /v1/auth/session
func (h *Handler) GetSession(c fiber.Ctx) error {
	userID, ok := c.Locals(middleware.LocalsUserID).(string)
	if !ok || userID == "" {
		return errResponse(c, fiber.StatusUnauthorized, autherrors.ErrInvalidToken)
	}

	// O refresh token vem do cookie (web) ou do header (mobile — convenção X-Refresh-Token).
	// Mas é opcional: se não estiver presente, devolve user/academy à mesma.
	refreshToken := c.Cookies(refreshCookieName)
	if refreshToken == "" {
		refreshToken = c.Get("X-Refresh-Token")
	}

	tokenHash := ""
	if refreshToken != "" {
		tokenHash = h.tokenHashFn(refreshToken)
	}

	result, err := h.useCase.GetSession(c.Context(), userID, tokenHash)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(getSessionResponseData{
		User:    toUserPayloadWithRole(result.User, result.Role),
		Academy: toAcademyPayload(result.Academy),
		Session: sessionPayload{
			Platform:   string(result.Platform),
			RememberMe: result.RememberMe,
		},
	}))
}

// Logout POST /v1/auth/logout
func (h *Handler) Logout(c fiber.Ctx) error {
	refreshToken := c.Cookies(refreshCookieName)

	if refreshToken == "" {
		var req RefreshRequest
		if err := c.Bind().Body(&req); err == nil {
			refreshToken = req.RefreshToken
		}
	}

	if refreshToken != "" {
		if err := h.useCase.Logout(c.Context(), refreshToken); err != nil {
			h.logger.Warn("logout failed", zap.Error(err))
		}
	}

	h.clearRefreshCookie(c)
	return c.JSON(wrap(logoutResponseData{LoggedOut: true}))
}

// LogoutAll POST /v1/auth/logout-all-devices
//
// Revoga todas as sessões activas do utilizador. Por defeito mantém a sessão
// actual; se o body tiver { "includeCurrent": true }, revoga também essa
// (e o cliente é forçado a re-login).
func (h *Handler) LogoutAll(c fiber.Ctx) error {
	userID, ok := c.Locals(middleware.LocalsUserID).(string)
	if !ok || userID == "" {
		return errResponse(c, fiber.StatusUnauthorized, autherrors.ErrInvalidToken)
	}

	var req LogoutAllRequest
	_ = c.Bind().Body(&req)

	keepToken := ""
	if !req.IncludeCurrent {
		keepToken = c.Cookies(refreshCookieName)
		if keepToken == "" {
			keepToken = c.Get("X-Refresh-Token")
		}
	}

	revoked, err := h.useCase.LogoutAll(c.Context(), userID, keepToken)
	if err != nil {
		return handleError(c, err)
	}

	if req.IncludeCurrent {
		h.clearRefreshCookie(c)
	}

	return c.JSON(wrap(logoutAllResponseData{Revoked: revoked}))
}

// ListSessions GET /v1/auth/sessions
func (h *Handler) ListSessions(c fiber.Ctx) error {
	userID, ok := c.Locals(middleware.LocalsUserID).(string)
	if !ok || userID == "" {
		return errResponse(c, fiber.StatusUnauthorized, autherrors.ErrInvalidToken)
	}
	sessions, err := h.useCase.ListSessions(c.Context(), userID)
	if err != nil {
		return handleError(c, err)
	}

	currentHash := ""
	if t := c.Cookies(refreshCookieName); t != "" {
		currentHash = h.tokenHashFn(t)
	} else if t := c.Get("X-Refresh-Token"); t != "" {
		currentHash = h.tokenHashFn(t)
	}

	return c.JSON(wrap(toSessionListResponse(sessions, currentHash)))
}

// ForgotPassword POST /v1/auth/forgot-password
func (h *Handler) ForgotPassword(c fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}
	if err := h.useCase.ForgotPassword(c.Context(), req.Email, h.allowedLoginRoles); err != nil {
		return handleError(c, err)
	}
	// Resposta genérica — não confirma se o email existe (anti-enumeration).
	return c.JSON(wrap(forgotPasswordResponseData{Sent: true}))
}

// ResetPassword POST /v1/auth/reset-password
func (h *Handler) ResetPassword(c fiber.Ctx) error {
	var req ResetPasswordRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}
	if err := h.useCase.ResetPassword(c.Context(), usecase.ResetPasswordInput{
		Email:       req.Email,
		Code:        req.Code,
		NewPassword: req.NewPassword,
	}); err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(resetPasswordResponseData{Reset: true}))
}

// ChangePassword PATCH /v1/auth/password
func (h *Handler) ChangePassword(c fiber.Ctx) error {
	userID, ok := c.Locals(middleware.LocalsUserID).(string)
	if !ok || userID == "" {
		return errResponse(c, fiber.StatusUnauthorized, autherrors.ErrInvalidToken)
	}

	var req ChangePasswordRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}

	if err := h.useCase.ChangePassword(c.Context(), usecase.ChangePasswordInput{
		UserID:          userID,
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
	}); err != nil {
		return handleError(c, err)
	}

	return c.JSON(wrap(changePasswordResponseData{Changed: true}))
}

// AcceptInvitation POST /v1/auth/invitations/accept
func (h *Handler) AcceptInvitation(c fiber.Ctx) error {
	var req AcceptInvitationRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, autherrors.ErrInvalidInput)
	}

	ip := c.IP()
	ua := c.Get("User-Agent")
	result, err := h.useCase.AcceptInvitation(c.Context(), usecase.AcceptInvitationInput{
		Email:       req.Email,
		Code:        req.Code,
		NewPassword: req.NewPassword,
		DeviceName:  req.DeviceName,
		Platform:    authentity.DevicePlatform(req.Platform),
		RememberMe:  req.RememberMe,
		IPAddress:   &ip,
		UserAgent:   &ua,
	})
	if err != nil {
		return handleError(c, err)
	}

	data := toSessionResponseData(result)
	if isWebPlatform(req.Platform) {
		ttl := refreshCookieTTLShort
		if req.RememberMe {
			ttl = refreshCookieTTLLong
		}
		h.setRefreshCookie(c, result.RefreshToken, ttl)
	} else {
		data.RefreshToken = result.RefreshToken
	}

	return c.JSON(wrap(data))
}

// ----------------------------------------------------------------------
// helpers
// ----------------------------------------------------------------------

func (h *Handler) setRefreshCookie(c fiber.Ctx, value string, maxAge int) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookieName,
		Value:    value,
		HTTPOnly: true,
		Secure:   h.secureCookie,
		SameSite: "Lax",
		MaxAge:   maxAge,
		Path:     "/",
	})
}

func (h *Handler) clearRefreshCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		HTTPOnly: true,
		Secure:   h.secureCookie,
		SameSite: "Lax",
		MaxAge:   -1,
		Path:     "/",
	})
}
