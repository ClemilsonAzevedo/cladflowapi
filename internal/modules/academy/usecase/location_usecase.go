package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/ports"
)

const (
	minRadiusMeters = 30
	maxRadiusMeters = 5000
)

type LocationUseCase struct {
	locations ports.LocationRepository
	academies ports.AcademyRepository
}

func NewLocation(locations ports.LocationRepository, academies ports.AcademyRepository) *LocationUseCase {
	return &LocationUseCase{
		locations: locations,
		academies: academies,
	}
}

type CreateLocationInput struct {
	AcademyID              string
	Name                   string
	Type                   entity.LocationType
	Address                string
	City                   *string
	Province               *string
	Country                *string
	Latitude               *float64
	Longitude              *float64
	AttendanceRadiusMeters int
	Description            *string
	AddressDetails         *entity.Address
}

type UpdateLocationInput struct {
	Name                   *string
	Type                   *entity.LocationType
	Address                *string
	City                   *string
	Province               *string
	Country                *string
	Latitude               *float64
	Longitude              *float64
	AttendanceRadiusMeters *int
	Description            *string
	AddressDetails         *entity.Address
	IsActive               *bool
}

func (uc *LocationUseCase) Create(ctx context.Context, in CreateLocationInput) (*entity.Location, error) {
	if in.AcademyID == "" {
		return nil, academyerrors.ErrInvalidInput
	}

	name := strings.TrimSpace(in.Name)
	address := strings.TrimSpace(in.Address)
	if len(name) < minNameLength || address == "" {
		return nil, academyerrors.ErrInvalidInput
	}

	if !isValidLocationType(in.Type) {
		return nil, academyerrors.ErrInvalidInput
	}

	if in.AttendanceRadiusMeters < minRadiusMeters || in.AttendanceRadiusMeters > maxRadiusMeters {
		return nil, academyerrors.ErrInvalidInput
	}

	if err := validateCoordinates(in.Latitude, in.Longitude); err != nil {
		return nil, err
	}

	if _, err := uc.academies.FindByID(ctx, in.AcademyID); err != nil {
		if errors.Is(err, academyerrors.ErrAcademyNotFound) {
			return nil, err
		}
		return nil, academyerrors.ErrUnavailable
	}

	country := defaultCountry
	if in.Country != nil && strings.TrimSpace(*in.Country) != "" {
		country = strings.TrimSpace(*in.Country)
	}

	location := &entity.Location{
		AcademyID:              in.AcademyID,
		Name:                   name,
		Type:                   in.Type,
		Address:                address,
		City:                   trimPtr(in.City),
		Province:               trimPtr(in.Province),
		Country:                country,
		Latitude:               in.Latitude,
		Longitude:              in.Longitude,
		AttendanceRadiusMeters: in.AttendanceRadiusMeters,
		Description:            trimPtr(in.Description),
		IsActive:               true,
		AddressDetails:         in.AddressDetails,
	}

	if err := uc.locations.Create(ctx, location); err != nil {
		return nil, academyerrors.ErrUnavailable
	}

	return location, nil
}

func (uc *LocationUseCase) Get(ctx context.Context, academyID, id string) (*entity.Location, error) {
	return uc.findScoped(ctx, academyID, id)
}

func (uc *LocationUseCase) findScoped(ctx context.Context, academyID, id string) (*entity.Location, error) {
	if academyID == "" || id == "" {
		return nil, academyerrors.ErrInvalidInput
	}
	location, err := uc.locations.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, academyerrors.ErrLocationNotFound) {
			return nil, err
		}
		return nil, academyerrors.ErrUnavailable
	}
	if location.AcademyID != academyID {
		return nil, academyerrors.ErrLocationNotFound
	}
	return location, nil
}

func (uc *LocationUseCase) ListByAcademy(ctx context.Context, academyID string) ([]entity.Location, error) {
	if academyID == "" {
		return nil, academyerrors.ErrInvalidInput
	}
	if _, err := uc.academies.FindByID(ctx, academyID); err != nil {
		if errors.Is(err, academyerrors.ErrAcademyNotFound) {
			return nil, err
		}
		return nil, academyerrors.ErrUnavailable
	}
	locations, err := uc.locations.ListByAcademy(ctx, academyID)
	if err != nil {
		return nil, academyerrors.ErrUnavailable
	}
	return locations, nil
}

func (uc *LocationUseCase) Update(ctx context.Context, academyID, id string, in UpdateLocationInput) (*entity.Location, error) {
	location, err := uc.findScoped(ctx, academyID, id)
	if err != nil {
		return nil, err
	}

	if err := validateCoordinates(in.Latitude, in.Longitude); err != nil {
		return nil, err
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if len(name) < minNameLength {
			return nil, academyerrors.ErrInvalidInput
		}
		location.Name = name
	}

	if in.Type != nil {
		if !isValidLocationType(*in.Type) {
			return nil, academyerrors.ErrInvalidInput
		}
		location.Type = *in.Type
	}

	if in.Address != nil {
		address := strings.TrimSpace(*in.Address)
		if address == "" {
			return nil, academyerrors.ErrInvalidInput
		}
		location.Address = address
	}

	if in.City != nil {
		location.City = trimPtr(in.City)
	}
	if in.Province != nil {
		location.Province = trimPtr(in.Province)
	}
	if in.Country != nil && strings.TrimSpace(*in.Country) != "" {
		location.Country = strings.TrimSpace(*in.Country)
	}
	if in.Latitude != nil {
		location.Latitude = in.Latitude
	}
	if in.Longitude != nil {
		location.Longitude = in.Longitude
	}
	if in.AttendanceRadiusMeters != nil {
		if *in.AttendanceRadiusMeters < minRadiusMeters || *in.AttendanceRadiusMeters > maxRadiusMeters {
			return nil, academyerrors.ErrInvalidInput
		}
		location.AttendanceRadiusMeters = *in.AttendanceRadiusMeters
	}
	if in.Description != nil {
		location.Description = trimPtr(in.Description)
	}
	if in.AddressDetails != nil {
		location.AddressDetails = in.AddressDetails
	}
	if in.IsActive != nil {
		location.IsActive = *in.IsActive
	}

	if err := uc.locations.Update(ctx, location); err != nil {
		return nil, academyerrors.ErrUnavailable
	}

	return location, nil
}

func (uc *LocationUseCase) Delete(ctx context.Context, academyID, id string) error {
	if _, err := uc.findScoped(ctx, academyID, id); err != nil {
		return err
	}
	if err := uc.locations.Delete(ctx, id); err != nil {
		if errors.Is(err, academyerrors.ErrLocationNotFound) {
			return err
		}
		return academyerrors.ErrUnavailable
	}
	return nil
}

func isValidLocationType(t entity.LocationType) bool {
	switch t {
	case entity.LocationTypeAcademy,
		entity.LocationTypeEvent,
		entity.LocationTypeExternal,
		entity.LocationTypePark:
		return true
	}
	return false
}
