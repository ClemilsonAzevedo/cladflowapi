package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
)

func newParticipantSUT() (*ParticipantUseCase, *eventRepoStub, *participantRepoStub) {
	events := newEventRepoStub()
	participants := newParticipantRepoStub()
	uc := NewParticipant(events, participants)
	return uc, events, participants
}

func seedEvent(t *testing.T, events *eventRepoStub, capacity *int) *entity.Event {
	t.Helper()
	locID := "10"
	e := &entity.Event{
		AcademyID:  "1",
		LocationID: &locID,
		Type:       entity.EventTypeTraining,
		Status:     entity.EventStatusScheduled,
		Title:      "treino",
		StartsAt:   time.Now(),
		EndsAt:     time.Now().Add(time.Hour),
		Capacity:   capacity,
	}
	if err := events.Create(context.Background(), e); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	return e
}

func TestAddParticipant_HappyPath(t *testing.T) {
	uc, events, _ := newParticipantSUT()
	e := seedEvent(t, events, nil)
	athleteID := "101"
	p, err := uc.Add(context.Background(), "1", AddParticipantInput{
		EventID:           e.ID,
		AthleteID:         &athleteID,
		Role:              entity.ParticipantRoleAthlete,
		EligibilityStatus: entity.EligibilityStatusEnrolled,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.ID == "" {
		t.Errorf("expected id set")
	}
}

func TestAddParticipant_AthleteRequiresAthleteID(t *testing.T) {
	uc, events, _ := newParticipantSUT()
	e := seedEvent(t, events, nil)
	_, err := uc.Add(context.Background(), "1", AddParticipantInput{
		EventID:           e.ID,
		Role:              entity.ParticipantRoleAthlete,
		EligibilityStatus: entity.EligibilityStatusEnrolled,
	})
	if !errors.Is(err, agendaerrors.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestAddParticipant_CapacityExceeded(t *testing.T) {
	uc, events, _ := newParticipantSUT()
	cap := 1
	e := seedEvent(t, events, &cap)
	first := "101"
	second := "102"
	if _, err := uc.Add(context.Background(), "1", AddParticipantInput{
		EventID: e.ID, AthleteID: &first,
		Role: entity.ParticipantRoleAthlete, EligibilityStatus: entity.EligibilityStatusEnrolled,
	}); err != nil {
		t.Fatalf("first add failed: %v", err)
	}
	_, err := uc.Add(context.Background(), "1", AddParticipantInput{
		EventID: e.ID, AthleteID: &second,
		Role: entity.ParticipantRoleAthlete, EligibilityStatus: entity.EligibilityStatusEnrolled,
	})
	if !errors.Is(err, agendaerrors.ErrCapacityExceeded) {
		t.Fatalf("expected ErrCapacityExceeded, got %v", err)
	}
}

func TestAddParticipant_EligibleDoesNotCountAgainstCapacity(t *testing.T) {
	uc, events, _ := newParticipantSUT()
	cap := 1
	e := seedEvent(t, events, &cap)
	a := "101"
	b := "102"
	if _, err := uc.Add(context.Background(), "1", AddParticipantInput{
		EventID: e.ID, AthleteID: &a,
		Role: entity.ParticipantRoleAthlete, EligibilityStatus: entity.EligibilityStatusEligible,
	}); err != nil {
		t.Fatalf("first add: %v", err)
	}
	if _, err := uc.Add(context.Background(), "1", AddParticipantInput{
		EventID: e.ID, AthleteID: &b,
		Role: entity.ParticipantRoleAthlete, EligibilityStatus: entity.EligibilityStatusEligible,
	}); err != nil {
		t.Fatalf("second add: %v", err)
	}
}

func TestUpdateParticipant_PromoteToEnrolledRespectsCapacity(t *testing.T) {
	uc, events, _ := newParticipantSUT()
	cap := 1
	e := seedEvent(t, events, &cap)
	a := "101"
	b := "102"
	enrolled, _ := uc.Add(context.Background(), "1", AddParticipantInput{
		EventID: e.ID, AthleteID: &a,
		Role: entity.ParticipantRoleAthlete, EligibilityStatus: entity.EligibilityStatusEnrolled,
	})
	eligible, _ := uc.Add(context.Background(), "1", AddParticipantInput{
		EventID: e.ID, AthleteID: &b,
		Role: entity.ParticipantRoleAthlete, EligibilityStatus: entity.EligibilityStatusEligible,
	})
	target := entity.EligibilityStatusEnrolled
	_, err := uc.Update(context.Background(), "1", eligible.ID, UpdateParticipantInput{EligibilityStatus: &target})
	if !errors.Is(err, agendaerrors.ErrCapacityExceeded) {
		t.Fatalf("expected ErrCapacityExceeded, got %v", err)
	}
	if enrolled.EligibilityStatus != entity.EligibilityStatusEnrolled {
		t.Errorf("expected first to remain enrolled")
	}
}

func TestRemoveParticipant_NotFound(t *testing.T) {
	uc, _, _ := newParticipantSUT()
	err := uc.Remove(context.Background(), "1", "999")
	if !errors.Is(err, agendaerrors.ErrParticipantNotFound) {
		t.Fatalf("expected ErrParticipantNotFound, got %v", err)
	}
}
