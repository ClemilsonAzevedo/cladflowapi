package entity

import (
	"encoding/json"
	"testing"
)

func TestOpeningHourUnmarshalAcceptsLegacyStringWeekday(t *testing.T) {
	var hour OpeningHour
	if err := json.Unmarshal([]byte(`{"weekday":"segunda-feira","opens":"06:00","closes":"08:00"}`), &hour); err != nil {
		t.Fatalf("unmarshal opening hour: %v", err)
	}
	if hour.Weekday != 1 {
		t.Fatalf("expected monday=1, got %d", hour.Weekday)
	}
	if hour.OpensAt != "06:00" || hour.ClosesAt != "08:00" {
		t.Fatalf("unexpected hours: %#v", hour)
	}
}
