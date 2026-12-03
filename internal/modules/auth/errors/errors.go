package errors

import "errors"

var (
	ErrInvalidInput = errors.New("VALIDATION_ERROR")

	ErrInvalidCredentials = errors.New("INVALID_CREDENTIALS")
	ErrEmailAlreadyUsed   = errors.New("EMAIL_ALREADY_USED")
	ErrUserNotFound       = errors.New("USER_NOT_FOUND")
	ErrUserNotActive      = errors.New("USER_NOT_ACTIVE")
	ErrForbidden         = errors.New("FORBIDDEN")
	ErrForbiddenPlatform = errors.New("PLATFORM_NOT_ALLOWED")

	ErrInvalidOTP  = errors.New("INVALID_OTP")
	ErrOTPExpired  = errors.New("INVALID_OTP")
	ErrOTPMaxTries = errors.New("INVALID_OTP")

	ErrInvitationNotFound = errors.New("INVITATION_NOT_FOUND")
	ErrPlanNotFound       = errors.New("PLAN_NOT_FOUND")
	ErrLocationNotFound   = errors.New("LOCATION_NOT_FOUND")
	ErrInstructorNotFound = errors.New("INSTRUCTOR_NOT_FOUND")

	ErrSessionNotFound = errors.New("SESSION_EXPIRED")
	ErrSessionExpired  = errors.New("SESSION_EXPIRED")
	ErrSessionRevoked  = errors.New("SESSION_EXPIRED")
	ErrInvalidToken    = errors.New("SESSION_EXPIRED")

	ErrRateLimited     = errors.New("RATE_LIMITED")
	ErrLoginThrottled  = errors.New("LOGIN_THROTTLED")
	ErrCSRFOrigin      = errors.New("CSRF_INVALID_ORIGIN")
	ErrPasswordTooWeak = errors.New("PASSWORD_TOO_WEAK")

	ErrUnavailable = errors.New("SERVICE_UNAVAILABLE")

	ErrCurrentPasswordInvalid = errors.New("CURRENT_PASSWORD_INVALID")
)
