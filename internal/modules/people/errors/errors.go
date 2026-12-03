package errors

import "errors"

var (
	ErrInvalidInput       = errors.New("VALIDATION_ERROR")
	ErrEmailAlreadyUsed   = errors.New("EMAIL_ALREADY_USED")
	ErrUserNotFound       = errors.New("USER_NOT_FOUND")
	ErrForbidden          = errors.New("FORBIDDEN")
	ErrPlanNotFound       = errors.New("PLAN_NOT_FOUND")
	ErrLocationNotFound   = errors.New("LOCATION_NOT_FOUND")
	ErrInstructorNotFound = errors.New("INSTRUCTOR_NOT_FOUND")
	ErrUnavailable        = errors.New("SERVICE_UNAVAILABLE")
)
