package academy

import (
	"encoding/json"
	"strconv"
	"strings"
)

type envelope struct {
	Data any `json:"data"`
}

func wrap(data any) envelope {
	return envelope{Data: data}
}

type addressPayload struct {
	Formatted    string  `json:"formatted"`
	Street       *string `json:"street,omitempty"`
	Neighborhood *string `json:"neighborhood,omitempty"`
	City         string  `json:"city"`
	Province     *string `json:"province,omitempty"`
	Country      string  `json:"country"`
	PostalCode   *string `json:"postalCode,omitempty"`
	PlaceID      *string `json:"placeId,omitempty"`
}

type openingHourPayload struct {
	Weekday  int    `json:"weekday"`
	OpensAt  string `json:"opensAt"`
	ClosesAt string `json:"closesAt"`
	Closed   bool   `json:"closed"`
}

func (p *openingHourPayload) UnmarshalJSON(data []byte) error {
	var raw struct {
		Weekday  any    `json:"weekday"`
		OpensAt  string `json:"opensAt"`
		ClosesAt string `json:"closesAt"`
		Opens    string `json:"opens"`
		Closes   string `json:"closes"`
		Closed   bool   `json:"closed"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	p.Weekday = parseWeekdayPayload(raw.Weekday)
	p.OpensAt = firstNonEmptyPayload(raw.OpensAt, raw.Opens)
	p.ClosesAt = firstNonEmptyPayload(raw.ClosesAt, raw.Closes)
	p.Closed = raw.Closed
	return nil
}

func parseWeekdayPayload(value any) int {
	switch v := value.(type) {
	case float64:
		return int(v)
	case string:
		text := strings.ToLower(strings.TrimSpace(v))
		if n, err := strconv.Atoi(text); err == nil {
			return n
		}
		switch text {
		case "sunday", "domingo":
			return 0
		case "monday", "segunda", "segunda-feira":
			return 1
		case "tuesday", "terça", "terca", "terça-feira", "terca-feira":
			return 2
		case "wednesday", "quarta", "quarta-feira":
			return 3
		case "thursday", "quinta", "quinta-feira":
			return 4
		case "friday", "sexta", "sexta-feira":
			return 5
		case "saturday", "sábado", "sabado":
			return 6
		}
	}
	return 0
}

func firstNonEmptyPayload(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

type CreateAcademyRequest struct {
	Name           string               `json:"name"`
	LegalName      *string              `json:"legalName,omitempty"`
	Slug           *string              `json:"slug,omitempty"`
	Description    *string              `json:"description,omitempty"`
	Email          *string              `json:"email,omitempty"`
	Phone          *string              `json:"phone,omitempty"`
	Timezone       *string              `json:"timezone,omitempty"`
	Address        *string              `json:"address,omitempty"`
	City           *string              `json:"city,omitempty"`
	Province       *string              `json:"province,omitempty"`
	Country        *string              `json:"country,omitempty"`
	Latitude       *float64             `json:"latitude,omitempty"`
	Longitude      *float64             `json:"longitude,omitempty"`
	AddressDetails *addressPayload      `json:"addressDetails,omitempty"`
	OpeningHours   []openingHourPayload `json:"openingHours,omitempty"`
}

type UpdateAcademyRequest struct {
	Name           *string               `json:"name,omitempty"`
	LegalName      *string               `json:"legalName,omitempty"`
	Slug           *string               `json:"slug,omitempty"`
	Description    *string               `json:"description,omitempty"`
	Email          *string               `json:"email,omitempty"`
	Phone          *string               `json:"phone,omitempty"`
	Timezone       *string               `json:"timezone,omitempty"`
	Status         *string               `json:"status,omitempty"`
	Address        *string               `json:"address,omitempty"`
	City           *string               `json:"city,omitempty"`
	Province       *string               `json:"province,omitempty"`
	Country        *string               `json:"country,omitempty"`
	Latitude       *float64              `json:"latitude,omitempty"`
	Longitude      *float64              `json:"longitude,omitempty"`
	AddressDetails *addressPayload       `json:"addressDetails,omitempty"`
	OpeningHours   *[]openingHourPayload `json:"openingHours,omitempty"`
}

type academyResponse struct {
	ID             string               `json:"id"`
	Name           string               `json:"name"`
	LegalName      *string              `json:"legalName,omitempty"`
	Slug           *string              `json:"slug,omitempty"`
	Description    *string              `json:"description,omitempty"`
	Email          *string              `json:"email,omitempty"`
	Phone          *string              `json:"phone,omitempty"`
	Timezone       string               `json:"timezone"`
	Status         string               `json:"status"`
	Address        *string              `json:"address,omitempty"`
	City           *string              `json:"city,omitempty"`
	Province       *string              `json:"province,omitempty"`
	Country        string               `json:"country"`
	Latitude       *float64             `json:"latitude,omitempty"`
	Longitude      *float64             `json:"longitude,omitempty"`
	AddressDetails *addressPayload      `json:"addressDetails,omitempty"`
	OpeningHours   []openingHourPayload `json:"openingHours"`
	CreatedAt      string               `json:"createdAt"`
	UpdatedAt      string               `json:"updatedAt"`
}
