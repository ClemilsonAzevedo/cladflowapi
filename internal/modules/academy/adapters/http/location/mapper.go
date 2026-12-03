package location

import (
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/usecase"
)

const timeFormat = time.RFC3339

func toAddressEntity(p *addressPayload) *academyentity.Address {
	if p == nil {
		return nil
	}
	return &academyentity.Address{
		Formatted:    p.Formatted,
		Street:       p.Street,
		Neighborhood: p.Neighborhood,
		City:         p.City,
		Province:     p.Province,
		Country:      p.Country,
		PostalCode:   p.PostalCode,
		PlaceID:      p.PlaceID,
	}
}

func toAddressPayload(a *academyentity.Address) *addressPayload {
	if a == nil {
		return nil
	}
	return &addressPayload{
		Formatted:    a.Formatted,
		Street:       a.Street,
		Neighborhood: a.Neighborhood,
		City:         a.City,
		Province:     a.Province,
		Country:      a.Country,
		PostalCode:   a.PostalCode,
		PlaceID:      a.PlaceID,
	}
}

func toCreateLocationInput(req CreateLocationRequest) usecase.CreateLocationInput {
	return usecase.CreateLocationInput{
		// AcademyID é preenchido pelo handler a partir do token.
		Name:                   req.Name,
		Type:                   academyentity.LocationType(req.Type),
		Address:                req.Address,
		City:                   req.City,
		Province:               req.Province,
		Country:                req.Country,
		Latitude:               req.Latitude,
		Longitude:              req.Longitude,
		AttendanceRadiusMeters: req.AttendanceRadiusMeters,
		Description:            req.Description,
		AddressDetails:         toAddressEntity(req.AddressDetails),
	}
}

func toUpdateLocationInput(req UpdateLocationRequest) usecase.UpdateLocationInput {
	in := usecase.UpdateLocationInput{
		Name:                   req.Name,
		Address:                req.Address,
		City:                   req.City,
		Province:               req.Province,
		Country:                req.Country,
		Latitude:               req.Latitude,
		Longitude:              req.Longitude,
		AttendanceRadiusMeters: req.AttendanceRadiusMeters,
		Description:            req.Description,
		AddressDetails:         toAddressEntity(req.AddressDetails),
		IsActive:               req.IsActive,
	}
	if req.Type != nil {
		t := academyentity.LocationType(*req.Type)
		in.Type = &t
	}
	return in
}

func toLocationResponse(l *academyentity.Location) locationResponse {
	return locationResponse{
		ID:                     l.ID,
		AcademyID:              l.AcademyID,
		Name:                   l.Name,
		Type:                   string(l.Type),
		Address:                l.Address,
		City:                   l.City,
		Province:               l.Province,
		Country:                l.Country,
		Latitude:               l.Latitude,
		Longitude:              l.Longitude,
		AttendanceRadiusMeters: l.AttendanceRadiusMeters,
		Description:            l.Description,
		IsActive:               l.IsActive,
		AddressDetails:         toAddressPayload(l.AddressDetails),
		CreatedAt:              l.CreatedAt.Format(timeFormat),
		UpdatedAt:              l.UpdatedAt.Format(timeFormat),
	}
}

func toLocationsResponse(items []academyentity.Location) []locationResponse {
	out := make([]locationResponse, 0, len(items))
	for i := range items {
		out = append(out, toLocationResponse(&items[i]))
	}
	return out
}
