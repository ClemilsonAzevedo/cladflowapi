package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
)

func TestSweep_MaterializesNewOccurrences(t *testing.T) {
	events := newEventRepoStub()
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	locID := "10"

	tplStarts := time.Date(2026, 5, 4, 18, 0, 0, 0, time.UTC)
	tplEnds := tplStarts.Add(90 * time.Minute)
	rule := "FREQ=WEEKLY;BYDAY=MO"
	tpl := &entity.Event{
		AcademyID:      "1",
		LocationID:     &locID,
		Type:           entity.EventTypeTraining,
		Status:         entity.EventStatusScheduled,
		Title:          "Treino semanal",
		StartsAt:       tplStarts,
		EndsAt:         tplEnds,
		RecurrenceRule: &rule,
	}
	_ = events.Create(context.Background(), tpl)

	wrapped := &filteredEventRepo{eventRepoStub: events, templates: []entity.Event{*tpl}}

	// Expander returns 4 next mondays after tplStarts
	occs := []time.Time{
		tplStarts.AddDate(0, 0, 7),
		tplStarts.AddDate(0, 0, 14),
		tplStarts.AddDate(0, 0, 21),
		tplStarts.AddDate(0, 0, 28),
	}
	exp := &expanderStub{occurrences: occs}

	uc := NewScheduler(wrapped, newParticipantRepoStub(), newSchedAttendanceRepo(), &attendanceQueryStub{}, exp)
	uc.now = func() time.Time { return now }

	result, err := uc.Sweep(context.Background())
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if result.MaterializedOccurrences != 4 {
		t.Errorf("expected 4 occurrences, got %d", result.MaterializedOccurrences)
	}
	if result.MaterializedTemplates != 1 {
		t.Errorf("expected 1 template processed, got %d", result.MaterializedTemplates)
	}

	// Children should be in the store with parent ID set
	parentChildren := 0
	for _, e := range events.store {
		if e.RecurrenceParentID != nil && *e.RecurrenceParentID == tpl.ID {
			parentChildren++
			if e.RecurrenceOccurrenceAt == nil {
				t.Errorf("child missing recurrence_occurrence_at")
			}
			if e.EndsAt.Sub(e.StartsAt) != tplEnds.Sub(tplStarts) {
				t.Errorf("child duration mismatch")
			}
		}
	}
	if parentChildren != 4 {
		t.Errorf("expected 4 children in store, got %d", parentChildren)
	}

	// Template should have RecurrenceMaterializedUntil set
	storedTpl := events.store[tpl.ID]
	if storedTpl.RecurrenceMaterializedUntil == nil {
		t.Errorf("expected template materialized_until to be set")
	}
}

func TestSweep_DoesNotDuplicateExistingOccurrences(t *testing.T) {
	events := newEventRepoStub()
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	locID := "10"

	tplStarts := time.Date(2026, 5, 4, 18, 0, 0, 0, time.UTC)
	tplEnds := tplStarts.Add(90 * time.Minute)
	rule := "FREQ=WEEKLY;BYDAY=MO"
	tpl := &entity.Event{
		AcademyID: "1", LocationID: &locID, Type: entity.EventTypeTraining,
		Status: entity.EventStatusScheduled, Title: "x",
		StartsAt: tplStarts, EndsAt: tplEnds, RecurrenceRule: &rule,
	}
	_ = events.Create(context.Background(), tpl)

	// Already-materialized child
	occ := tplStarts.AddDate(0, 0, 7)
	parentID := tpl.ID
	existing := &entity.Event{
		AcademyID: "1", LocationID: &locID, Type: entity.EventTypeTraining,
		Status: entity.EventStatusScheduled, Title: "x",
		StartsAt: occ, EndsAt: occ.Add(90 * time.Minute),
		RecurrenceParentID: &parentID, RecurrenceOccurrenceAt: &occ,
	}
	_ = events.Create(context.Background(), existing)

	wrapped := &filteredEventRepo{eventRepoStub: events, templates: []entity.Event{*tpl}}
	exp := &expanderStub{occurrences: []time.Time{occ, occ.AddDate(0, 0, 7)}}

	uc := NewScheduler(wrapped, newParticipantRepoStub(), newSchedAttendanceRepo(), &attendanceQueryStub{}, exp)
	uc.now = func() time.Time { return now }

	result, err := uc.Sweep(context.Background())
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if result.MaterializedOccurrences != 1 {
		t.Errorf("expected 1 new (other already exists), got %d", result.MaterializedOccurrences)
	}
}
