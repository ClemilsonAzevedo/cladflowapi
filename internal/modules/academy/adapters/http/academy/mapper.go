package academy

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

func toOpeningHoursEntity(items []openingHourPayload) []academyentity.OpeningHour {
	if items == nil {
		return nil
	}
	out := make([]academyentity.OpeningHour, 0, len(items))
	for _, item := range items {
		out = append(out, academyentity.OpeningHour{
			Weekday:  item.Weekday,
			OpensAt:  item.OpensAt,
			ClosesAt: item.ClosesAt,
			Closed:   item.Closed,
		})
	}
	return out
}

func toOpeningHoursPayload(items []academyentity.OpeningHour) []openingHourPayload {
	out := make([]openingHourPayload, 0, len(items))
	for _, item := range items {
		out = append(out, openingHourPayload{
			Weekday:  item.Weekday,
			OpensAt:  item.OpensAt,
			ClosesAt: item.ClosesAt,
			Closed:   item.Closed,
		})
	}
	return out
}

func toCreateAcademyInput(req CreateAcademyRequest) usecase.CreateAcademyInput {
	return usecase.CreateAcademyInput{
		Name:           req.Name,
		LegalName:      req.LegalName,
		Slug:           req.Slug,
		Description:    req.Description,
		Email:          req.Email,
		Phone:          req.Phone,
		Timezone:       req.Timezone,
		Address:        req.Address,
		City:           req.City,
		Province:       req.Province,
		Country:        req.Country,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		AddressDetails: toAddressEntity(req.AddressDetails),
		OpeningHours:   toOpeningHoursEntity(req.OpeningHours),
	}
}

func toUpdateAcademyInput(req UpdateAcademyRequest) usecase.UpdateAcademyInput {
	in := usecase.UpdateAcademyInput{
		Name:           req.Name,
		LegalName:      req.LegalName,
		Slug:           req.Slug,
		Description:    req.Description,
		Email:          req.Email,
		Phone:          req.Phone,
		Timezone:       req.Timezone,
		Address:        req.Address,
		City:           req.City,
		Province:       req.Province,
		Country:        req.Country,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		AddressDetails: toAddressEntity(req.AddressDetails),
	}
	if req.Status != nil {
		status := academyentity.AcademyStatus(*req.Status)
		in.Status = &status
	}
	if req.OpeningHours != nil {
		hours := toOpeningHoursEntity(*req.OpeningHours)
		in.OpeningHours = &hours
	}
	return in
}

func toAcademyResponse(a *academyentity.Academy) academyResponse {
	return academyResponse{
		ID:             a.ID,
		Name:           a.Name,
		LegalName:      a.LegalName,
		Slug:           a.Slug,
		Description:    a.Description,
		Email:          a.Email,
		Phone:          a.Phone,
		Timezone:       a.Timezone,
		Status:         string(a.Status),
		Address:        a.Address,
		City:           a.City,
		Province:       a.Province,
		Country:        a.Country,
		Latitude:       a.Latitude,
		Longitude:      a.Longitude,
		AddressDetails: toAddressPayload(a.AddressDetails),
		OpeningHours:   toOpeningHoursPayload(a.OpeningHours),
		CreatedAt:      a.CreatedAt.Format(timeFormat),
		UpdatedAt:      a.UpdatedAt.Format(timeFormat),
	}
}
