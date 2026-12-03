package errors

import "errors"

var (
	ErrInvalidInput            = errors.New("VALIDATION_ERROR")
	ErrEventNotFound           = errors.New("EVENT_NOT_FOUND")
	ErrParticipantNotFound     = errors.New("PARTICIPANT_NOT_FOUND")
	ErrInvalidStatusTransition = errors.New("INVALID_STATUS_TRANSITION")
	ErrEndBeforeStart          = errors.New("END_BEFORE_START")
	ErrLocationRequired        = errors.New("LOCATION_REQUIRED")
	ErrCapacityExceeded        = errors.New("CAPACITY_EXCEEDED")
	ErrPendingAttendance       = errors.New("PENDING_ATTENDANCE")
	ErrUnavailable             = errors.New("SERVICE_UNAVAILABLE")
)
