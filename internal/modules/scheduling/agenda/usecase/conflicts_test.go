package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
)

func TestCreate_NoConflicts_ReturnsEmptyWarnings(t *testing.T) {
	uc, _, _, _ := newSUT()
	res, err := uc.Create(context.Background(), validCreateInput())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("expected no warnings, got %d", len(res.Warnings))
	}
}

func TestCreate_DetectsLocationConflict(t *testing.T) {
	uc, _, _, _ := newSUT()
	first, err := uc.Create(context.Background(), validCreateInput())
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	// Same location, overlapping time
	second := validCreateInput()
	second.StartsAt = first.Event.StartsAt.Add(15 * time.Minute)
	second.EndsAt = first.Event.EndsAt.Add(15 * time.Minute)
	second.Title = "Outro treino"
	res, err := uc.Create(context.Background(), second)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	if len(res.Warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d", len(res.Warnings))
	}
	if res.Warnings[0].Code != WarningLocationConflict {
		t.Errorf("expected LOCATION_CONFLICT, got %s", res.Warnings[0].Code)
	}
	if res.Warnings[0].ConflictingID != first.Event.ID {
		t.Errorf("expected conflicting id %s, got %s", first.Event.ID, res.Warnings[0].ConflictingID)
	}
}

func TestCreate_DetectsInstructorConflict(t *testing.T) {
	uc, _, _, _ := newSUT()
	instructorID := "99"
	loc1 := "10"
	loc2 := "20"

	in1 := validCreateInput()
	in1.LocationID = &loc1
	in1.ResponsibleInstructorID = &instructorID
	first, err := uc.Create(context.Background(), in1)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}

	// Different location, same instructor, overlapping time
	in2 := validCreateInput()
	in2.LocationID = &loc2
	in2.ResponsibleInstructorID = &instructorID
	in2.StartsAt = first.Event.StartsAt.Add(15 * time.Minute)
	in2.EndsAt = first.Event.EndsAt.Add(15 * time.Minute)
	res, err := uc.Create(context.Background(), in2)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	codes := map[string]bool{}
	for _, w := range res.Warnings {
		codes[w.Code] = true
	}
	if !codes[WarningInstructorConflict] {
		t.Errorf("expected INSTRUCTOR_CONFLICT, got %v", res.Warnings)
	}
}

func TestCreate_NoConflict_WhenAdjacent(t *testing.T) {
	uc, _, _, _ := newSUT()
	first, err := uc.Create(context.Background(), validCreateInput())
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	// Starts exactly when first ends — no overlap
	second := validCreateInput()
	second.StartsAt = first.Event.EndsAt
	second.EndsAt = first.Event.EndsAt.Add(time.Hour)
	res, err := uc.Create(context.Background(), second)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("expected no warnings (adjacent, not overlapping), got %d", len(res.Warnings))
	}
}

func TestCreate_BlockEventDoesNotTriggerInstructorConflict(t *testing.T) {
	uc, _, _, _ := newSUT()
	instructorID := "99"

	// First a block on the same instructor (block ignores instructor conflict)
	block := validCreateInput()
	block.Type = entity.EventTypeBlock
	block.LocationID = nil
	block.ResponsibleInstructorID = &instructorID
	if _, err := uc.Create(context.Background(), block); err != nil {
		t.Fatalf("block create: %v", err)
	}

	in := validCreateInput()
	in.ResponsibleInstructorID = &instructorID
	res, err := uc.Create(context.Background(), in)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, w := range res.Warnings {
		if w.Code == WarningInstructorConflict {
			t.Errorf("block events should not trigger instructor conflict")
		}
	}
}

func TestCreate_CancelledEventIgnored(t *testing.T) {
	uc, events, _, _ := newSUT()
	first, err := uc.Create(context.Background(), validCreateInput())
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	// Cancel it directly via store
	stored := events.store[first.Event.ID]
	stored.Status = entity.EventStatusCancelled

	second := validCreateInput()
	second.Title = "novo"
	res, err := uc.Create(context.Background(), second)
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("expected no warnings (cancelled ignored), got %d", len(res.Warnings))
	}
}
