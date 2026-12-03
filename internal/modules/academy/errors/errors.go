package errors

import "errors"

var (
	ErrInvalidInput      = errors.New("VALIDATION_ERROR")
	ErrAcademyNotFound   = errors.New("ACADEMY_NOT_FOUND")
	ErrLocationNotFound  = errors.New("LOCATION_NOT_FOUND")
	ErrSlugAlreadyUsed   = errors.New("SLUG_ALREADY_USED")
	ErrInvalidCoordinate = errors.New("INVALID_COORDINATE")
	ErrUnavailable       = errors.New("SERVICE_UNAVAILABLE")
)
