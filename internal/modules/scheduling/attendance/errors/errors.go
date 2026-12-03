package errors

import "errors"

var (
	ErrInvalidInput        = errors.New("VALIDATION_ERROR")
	ErrRecordNotFound      = errors.New("ATTENDANCE_NOT_FOUND")
	ErrEventNotOpen        = errors.New("EVENT_NOT_OPEN_FOR_CHECK_IN")
	ErrLocationOutOfRange  = errors.New("LOCATION_OUT_OF_RANGE")
	ErrLocationUnavailable = errors.New("LOCATION_UNAVAILABLE")
	ErrAlreadyConfirmed    = errors.New("ALREADY_CONFIRMED")
	ErrInvalidTransition   = errors.New("INVALID_ATTENDANCE_TRANSITION")
	ErrUnavailable         = errors.New("SERVICE_UNAVAILABLE")
)
