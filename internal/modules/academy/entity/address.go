package entity

import (
	"encoding/json"
	"strings"
)

type Address struct {
	Formatted    string  `json:"formatted"`
	Street       *string `json:"street,omitempty"`
	Neighborhood *string `json:"neighborhood,omitempty"`
	City         string  `json:"city"`
	Province     *string `json:"province,omitempty"`
	Country      string  `json:"country"`
	PostalCode   *string `json:"postal_code,omitempty"`
	PlaceID      *string `json:"place_id,omitempty"`
}

type OpeningHour struct {
	Weekday  int    `json:"weekday"`
	OpensAt  string `json:"opens_at"`
	ClosesAt string `json:"closes_at"`
	Closed   bool   `json:"closed"`
}

func (h *OpeningHour) UnmarshalJSON(data []byte) error {
	var raw struct {
		WeekdayLegacy any    `json:"weekday"`
		OpensAt       string `json:"opens_at"`
		ClosesAt      string `json:"closes_at"`
		Closed        bool   `json:"closed"`
		OpensLegacy   string `json:"opens"`
		ClosesLegacy  string `json:"closes"`
		OpensAtCamel  string `json:"opensAt"`
		ClosesAtCamel string `json:"closesAt"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	h.Weekday = parseWeekday(raw.WeekdayLegacy)
	h.OpensAt = firstNonEmpty(raw.OpensAt, raw.OpensAtCamel, raw.OpensLegacy)
	h.ClosesAt = firstNonEmpty(raw.ClosesAt, raw.ClosesAtCamel, raw.ClosesLegacy)
	h.Closed = raw.Closed
	return nil
}

func parseWeekday(value any) int {
	switch v := value.(type) {
	case float64:
		return int(v)
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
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

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
