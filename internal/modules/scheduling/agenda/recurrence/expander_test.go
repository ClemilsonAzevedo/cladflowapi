package recurrence

import (
	"testing"
	"time"
)

func TestExpand_WeeklyByDay(t *testing.T) {
	exp := New()
	rule := "FREQ=WEEKLY;BYDAY=MO,WE"
	dtstart := time.Date(2026, 5, 4, 18, 0, 0, 0, time.UTC) // segunda
	from := dtstart
	to := dtstart.AddDate(0, 0, 13) // não inclui o MO seguinte
	occs, err := exp.Expand(&rule, nil, dtstart, from, to)
	if err != nil {
		t.Fatalf("expand: %v", err)
	}
	// MO 4, WE 6, MO 11, WE 13 → 4 occurrences
	if len(occs) != 4 {
		t.Errorf("expected 4, got %d (%v)", len(occs), occs)
	}
}

func TestExpand_DailyWithCount(t *testing.T) {
	exp := New()
	rule := "FREQ=DAILY;COUNT=5"
	dtstart := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	from := dtstart
	to := dtstart.AddDate(0, 0, 30)
	occs, err := exp.Expand(&rule, nil, dtstart, from, to)
	if err != nil {
		t.Fatalf("expand: %v", err)
	}
	if len(occs) != 5 {
		t.Errorf("expected 5, got %d", len(occs))
	}
}

func TestExpand_RDates(t *testing.T) {
	exp := New()
	dates := "2026-05-10T09:00:00Z,2026-05-15T09:00:00Z,2026-05-20T09:00:00Z"
	dtstart := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	from := dtstart
	to := dtstart.AddDate(0, 1, 0)
	occs, err := exp.Expand(nil, &dates, dtstart, from, to)
	if err != nil {
		t.Fatalf("expand: %v", err)
	}
	if len(occs) != 3 {
		t.Errorf("expected 3, got %d", len(occs))
	}
}

func TestExpand_RDatesOutsideWindowSkipped(t *testing.T) {
	exp := New()
	dates := "2026-05-10T09:00:00Z,2027-01-01T09:00:00Z"
	dtstart := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	from := dtstart
	to := dtstart.AddDate(0, 1, 0)
	occs, _ := exp.Expand(nil, &dates, dtstart, from, to)
	if len(occs) != 1 {
		t.Errorf("expected 1 (other outside window), got %d", len(occs))
	}
}

func TestExpand_RuleAndDatesCombined_Deduped(t *testing.T) {
	exp := New()
	rule := "FREQ=WEEKLY;BYDAY=MO;COUNT=2"
	dtstart := time.Date(2026, 5, 4, 18, 0, 0, 0, time.UTC)
	// One of the RDATEs equals the RRULE second occurrence
	dates := "2026-05-11T18:00:00Z"
	occs, err := exp.Expand(&rule, &dates, dtstart, dtstart, dtstart.AddDate(0, 1, 0))
	if err != nil {
		t.Fatalf("expand: %v", err)
	}
	if len(occs) != 2 {
		t.Errorf("expected 2 (dedupe), got %d", len(occs))
	}
}

func TestExpand_InvalidRule_ReturnsError(t *testing.T) {
	exp := New()
	rule := "GARBAGE"
	dtstart := time.Now()
	_, err := exp.Expand(&rule, nil, dtstart, dtstart, dtstart.AddDate(0, 1, 0))
	if err == nil {
		t.Errorf("expected error on invalid rule")
	}
}
