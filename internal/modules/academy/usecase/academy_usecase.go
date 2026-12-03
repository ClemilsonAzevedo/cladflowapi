package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/ports"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/pkg/util/slug"
)

const (
	defaultTimezone   = "Africa/Luanda"
	defaultCountry    = "AO"
	maxSlugCollisions = 50
	minNameLength     = 3
)

type AcademyUseCase struct {
	repo ports.AcademyRepository
}

func New(repo ports.AcademyRepository) *AcademyUseCase {
	return &AcademyUseCase{repo: repo}
}

type CreateAcademyInput struct {
	Name           string
	LegalName      *string
	Slug           *string
	Description    *string
	Email          *string
	Phone          *string
	Timezone       *string
	Address        *string
	City           *string
	Province       *string
	Country        *string
	Latitude       *float64
	Longitude      *float64
	AddressDetails *entity.Address
	OpeningHours   []entity.OpeningHour
}

type UpdateAcademyInput struct {
	Name           *string
	LegalName      *string
	Slug           *string
	Description    *string
	Email          *string
	Phone          *string
	Timezone       *string
	Status         *entity.AcademyStatus
	Address        *string
	City           *string
	Province       *string
	Country        *string
	Latitude       *float64
	Longitude      *float64
	AddressDetails *entity.Address
	OpeningHours   *[]entity.OpeningHour
}

func (uc *AcademyUseCase) Create(ctx context.Context, in CreateAcademyInput) (*entity.Academy, error) {
	name := strings.TrimSpace(in.Name)
	if len(name) < minNameLength {
		return nil, academyerrors.ErrInvalidInput
	}

	if err := validateCoordinates(in.Latitude, in.Longitude); err != nil {
		return nil, err
	}
	if err := validateOpeningHours(in.OpeningHours); err != nil {
		return nil, err
	}

	resolvedSlug, err := uc.resolveSlug(ctx, in.Slug, name)
	if err != nil {
		return nil, err
	}

	timezone := defaultTimezone
	if in.Timezone != nil && strings.TrimSpace(*in.Timezone) != "" {
		timezone = strings.TrimSpace(*in.Timezone)
	}

	country := defaultCountry
	if in.Country != nil && strings.TrimSpace(*in.Country) != "" {
		country = strings.TrimSpace(*in.Country)
	}

	openingHours := in.OpeningHours
	if openingHours == nil {
		openingHours = []entity.OpeningHour{}
	}

	academy := &entity.Academy{
		Name:           name,
		LegalName:      trimPtr(in.LegalName),
		Slug:           &resolvedSlug,
		Description:    trimPtr(in.Description),
		Email:          trimPtr(in.Email),
		Phone:          trimPtr(in.Phone),
		Timezone:       timezone,
		Status:         entity.AcademyStatusActive,
		Address:        trimPtr(in.Address),
		City:           trimPtr(in.City),
		Province:       trimPtr(in.Province),
		Country:        country,
		Latitude:       in.Latitude,
		Longitude:      in.Longitude,
		AddressDetails: in.AddressDetails,
		OpeningHours:   openingHours,
	}

	if err := uc.repo.Create(ctx, academy); err != nil {
		return nil, academyerrors.ErrUnavailable
	}

	return academy, nil
}

func (uc *AcademyUseCase) Get(ctx context.Context, id string) (*entity.Academy, error) {
	if id == "" {
		return nil, academyerrors.ErrInvalidInput
	}
	academy, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, academyerrors.ErrAcademyNotFound) {
			return nil, err
		}
		return nil, academyerrors.ErrUnavailable
	}
	return academy, nil
}

func (uc *AcademyUseCase) Update(ctx context.Context, id string, in UpdateAcademyInput) (*entity.Academy, error) {
	if id == "" {
		return nil, academyerrors.ErrInvalidInput
	}

	academy, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, academyerrors.ErrAcademyNotFound) {
			return nil, err
		}
		return nil, academyerrors.ErrUnavailable
	}

	if err := validateCoordinates(in.Latitude, in.Longitude); err != nil {
		return nil, err
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if len(name) < minNameLength {
			return nil, academyerrors.ErrInvalidInput
		}
		academy.Name = name
	}

	if in.Slug != nil {
		desired := strings.TrimSpace(*in.Slug)
		if desired == "" {
			return nil, academyerrors.ErrInvalidInput
		}
		normalized := slug.Make(desired)
		if normalized == "" {
			return nil, academyerrors.ErrInvalidInput
		}
		if academy.Slug == nil || *academy.Slug != normalized {
			existing, err := uc.repo.FindBySlug(ctx, normalized)
			if err != nil && !errors.Is(err, academyerrors.ErrAcademyNotFound) {
				return nil, academyerrors.ErrUnavailable
			}
			if existing != nil && existing.ID != academy.ID {
				return nil, academyerrors.ErrSlugAlreadyUsed
			}
			academy.Slug = &normalized
		}
	}

	if in.LegalName != nil {
		academy.LegalName = trimPtr(in.LegalName)
	}
	if in.Description != nil {
		academy.Description = trimPtr(in.Description)
	}
	if in.Email != nil {
		academy.Email = trimPtr(in.Email)
	}
	if in.Phone != nil {
		academy.Phone = trimPtr(in.Phone)
	}
	if in.Timezone != nil && strings.TrimSpace(*in.Timezone) != "" {
		academy.Timezone = strings.TrimSpace(*in.Timezone)
	}
	if in.Status != nil {
		if !isValidAcademyStatus(*in.Status) {
			return nil, academyerrors.ErrInvalidInput
		}
		academy.Status = *in.Status
	}
	if in.Address != nil {
		academy.Address = trimPtr(in.Address)
	}
	if in.City != nil {
		academy.City = trimPtr(in.City)
	}
	if in.Province != nil {
		academy.Province = trimPtr(in.Province)
	}
	if in.Country != nil && strings.TrimSpace(*in.Country) != "" {
		academy.Country = strings.TrimSpace(*in.Country)
	}
	if in.Latitude != nil {
		academy.Latitude = in.Latitude
	}
	if in.Longitude != nil {
		academy.Longitude = in.Longitude
	}
	if in.AddressDetails != nil {
		academy.AddressDetails = in.AddressDetails
	}
	if in.OpeningHours != nil {
		if err := validateOpeningHours(*in.OpeningHours); err != nil {
			return nil, err
		}
		academy.OpeningHours = *in.OpeningHours
	}

	if err := uc.repo.Update(ctx, academy); err != nil {
		return nil, academyerrors.ErrUnavailable
	}

	return academy, nil
}

func isValidAcademyStatus(status entity.AcademyStatus) bool {
	switch status {
	case entity.AcademyStatusActive, entity.AcademyStatusSuspended:
		return true
	default:
		return false
	}
}

func validateOpeningHours(items []entity.OpeningHour) error {
	for _, item := range items {
		if item.Weekday < 0 || item.Weekday > 6 {
			return academyerrors.ErrInvalidInput
		}
		if item.Closed {
			continue
		}
		opens := strings.TrimSpace(item.OpensAt)
		closes := strings.TrimSpace(item.ClosesAt)
		if opens == "" || closes == "" {
			return academyerrors.ErrInvalidInput
		}
		openAt, err := time.Parse("15:04", opens)
		if err != nil {
			return academyerrors.ErrInvalidInput
		}
		closeAt, err := time.Parse("15:04", closes)
		if err != nil {
			return academyerrors.ErrInvalidInput
		}
		if !closeAt.After(openAt) {
			return academyerrors.ErrInvalidInput
		}
	}
	return nil
}

func (uc *AcademyUseCase) resolveSlug(ctx context.Context, requested *string, name string) (string, error) {
	base := ""
	if requested != nil {
		base = slug.Make(*requested)
	}
	if base == "" {
		base = slug.Make(name)
	}
	if base == "" {
		return "", academyerrors.ErrInvalidInput
	}

	for attempt := 1; attempt <= maxSlugCollisions; attempt++ {
		candidate := slug.Suffix(base, attempt)
		_, err := uc.repo.FindBySlug(ctx, candidate)
		if err == nil {
			if requested != nil {
				return "", academyerrors.ErrSlugAlreadyUsed
			}
			continue
		}
		if errors.Is(err, academyerrors.ErrAcademyNotFound) {
			return candidate, nil
		}
		return "", academyerrors.ErrUnavailable
	}

	return "", academyerrors.ErrSlugAlreadyUsed
}

func validateCoordinates(lat, long *float64) error {
	if lat != nil && (*lat < -90 || *lat > 90) {
		return academyerrors.ErrInvalidCoordinate
	}
	if long != nil && (*long < -180 || *long > 180) {
		return academyerrors.ErrInvalidCoordinate
	}
	return nil
}

func trimPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	if v == "" {
		return nil
	}
	return &v
}
