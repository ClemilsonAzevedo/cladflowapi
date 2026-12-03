package auth

// Requests
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginVerifyRequest struct {
	Email      string `json:"email"`
	Code       string `json:"code"`
	DeviceName string `json:"deviceName"`
	Platform   string `json:"platform"`
	RememberMe bool   `json:"rememberMe"`
}

type ResendLoginCodeRequest struct {
	Email string `json:"email"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type LogoutAllRequest struct {
	// IncludeCurrent: se true, revoga também a sessão actual (cliente terá
	// de fazer login de novo). Default: false (mantém a actual).
	IncludeCurrent bool `json:"includeCurrent"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"newPassword"`
}

type AcceptInvitationRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"newPassword"`
	DeviceName  string `json:"deviceName"`
	Platform    string `json:"platform"`
	RememberMe  bool   `json:"rememberMe"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type changePasswordResponseData struct {
	Changed bool `json:"changed"`
}

// Response envelope
type envelope struct {
	Data any `json:"data"`
}

func wrap(data any) envelope {
	return envelope{Data: data}
}

// Payloads
type userPayload struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Status string `json:"status"`
	Role   string `json:"role,omitempty"`
}

type academyPayload struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type sessionPayload struct {
	Platform   string `json:"platform"`
	RememberMe bool   `json:"rememberMe"`
}

type sessionItemPayload struct {
	ID         string  `json:"id"`
	DeviceName *string `json:"deviceName,omitempty"`
	Platform   string  `json:"platform"`
	IPAddress  *string `json:"ipAddress,omitempty"`
	UserAgent  *string `json:"userAgent,omitempty"`
	RememberMe bool    `json:"rememberMe"`
	LastSeenAt *string `json:"lastSeenAt,omitempty"`
	ExpiresAt  string  `json:"expiresAt"`
	CreatedAt  string  `json:"createdAt"`
	IsCurrent  bool    `json:"isCurrent"`
}

// Response bodies
type loginResponseData struct {
	Email        string `json:"email"`
	RequiresCode bool   `json:"requiresCode"`
}

type sessionResponseData struct {
	AccessToken  string          `json:"accessToken"`
	RefreshToken string          `json:"refreshToken,omitempty"` // omitido no web
	User         userPayload     `json:"user"`
	Academy      *academyPayload `json:"academy,omitempty"`
	ExpiresAt    *string         `json:"expiresAt,omitempty"`
	RememberMe   bool            `json:"rememberMe"`
}

type getSessionResponseData struct {
	User    userPayload     `json:"user"`
	Academy *academyPayload `json:"academy,omitempty"`
	Session sessionPayload  `json:"session"`
}

type refreshWebResponseData struct {
	AccessToken string `json:"accessToken"`
	ExpiresAt   string `json:"expiresAt"`
	RememberMe  bool   `json:"rememberMe"`
}

type refreshMobileResponseData struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type logoutResponseData struct {
	LoggedOut bool `json:"loggedOut"`
}

type logoutAllResponseData struct {
	Revoked int `json:"revoked"`
}

type forgotPasswordResponseData struct {
	Sent bool `json:"sent"`
}

type resetPasswordResponseData struct {
	Reset bool `json:"reset"`
}

type sessionListResponseData struct {
	Sessions []sessionItemPayload `json:"sessions"`
}
