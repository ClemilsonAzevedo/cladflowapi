package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
)

type academyRepoStub struct {
	store        map[string]*entity.Academy
	bySlug       map[string]*entity.Academy
	nextID       int
	createErr    error
	updateErr    error
	findByIDErr  error
	findBySlugFn func(slug string) (*entity.Academy, error)
}

func newAcademyRepoStub() *academyRepoStub {
	return &academyRepoStub{
		store:  map[string]*entity.Academy{},
		bySlug: map[string]*entity.Academy{},
		nextID: 1,
	}
}

func (r *academyRepoStub) Create(_ context.Context, a *entity.Academy) error {
	if r.createErr != nil {
		return r.createErr
	}
	a.ID = "1"
	r.nextID++
	r.store[a.ID] = a
	if a.Slug != nil {
		r.bySlug[*a.Slug] = a
	}
	return nil
}

func (r *academyRepoStub) FindByID(_ context.Context, id string) (*entity.Academy, error) {
	if r.findByIDErr != nil {
		return nil, r.findByIDErr
	}
	if a, ok := r.store[id]; ok {
		return a, nil
	}
	return nil, academyerrors.ErrAcademyNotFound
}

func (r *academyRepoStub) FindBySlug(_ context.Context, slug string) (*entity.Academy, error) {
	if r.findBySlugFn != nil {
		return r.findBySlugFn(slug)
	}
	if a, ok := r.bySlug[slug]; ok {
		return a, nil
	}
	return nil, academyerrors.ErrAcademyNotFound
}

func (r *academyRepoStub) Update(_ context.Context, a *entity.Academy) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.store[a.ID] = a
	if a.Slug != nil {
		r.bySlug[*a.Slug] = a
	}
	return nil
}

func TestAcademyCreate_AutoSlug(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)

	a, err := uc.Create(context.Background(), CreateAcademyInput{Name: "Cladflow Academy"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.Slug == nil || *a.Slug != "cladflow-academy" {
		t.Fatalf("unexpected slug: %v", a.Slug)
	}
	if a.Timezone != defaultTimezone {
		t.Errorf("expected default timezone, got %s", a.Timezone)
	}
	if a.Country != defaultCountry {
		t.Errorf("expected default country, got %s", a.Country)
	}
	if a.Status != entity.AcademyStatusActive {
		t.Errorf("expected active status, got %s", a.Status)
	}
}

func TestAcademyCreate_SlugCollisionAutoSuffix(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)

	if _, err := uc.Create(context.Background(), CreateAcademyInput{Name: "Same Name"}); err != nil {
		t.Fatalf("first create failed: %v", err)
	}
	a, err := uc.Create(context.Background(), CreateAcademyInput{Name: "Same Name"})
	if err != nil {
		t.Fatalf("second create failed: %v", err)
	}
	if a.Slug == nil || *a.Slug != "same-name-2" {
		t.Fatalf("expected suffixed slug, got %v", a.Slug)
	}
}

func TestAcademyCreate_ExplicitSlugCollisionFails(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)

	taken := "taken"
	if _, err := uc.Create(context.Background(), CreateAcademyInput{Name: "First", Slug: &taken}); err != nil {
		t.Fatalf("seed create failed: %v", err)
	}
	_, err := uc.Create(context.Background(), CreateAcademyInput{Name: "Second", Slug: &taken})
	if !errors.Is(err, academyerrors.ErrSlugAlreadyUsed) {
		t.Fatalf("expected ErrSlugAlreadyUsed, got %v", err)
	}
}

func TestAcademyCreate_ShortNameFails(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)
	_, err := uc.Create(context.Background(), CreateAcademyInput{Name: "ab"})
	if !errors.Is(err, academyerrors.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestAcademyCreate_InvalidCoordinates(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)
	bad := 200.0
	_, err := uc.Create(context.Background(), CreateAcademyInput{Name: "Valid Name", Latitude: &bad})
	if !errors.Is(err, academyerrors.ErrInvalidCoordinate) {
		t.Fatalf("expected ErrInvalidCoordinate, got %v", err)
	}
}

func TestAcademyCreate_InvalidOpeningHours(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)
	_, err := uc.Create(context.Background(), CreateAcademyInput{
		Name: "Valid Name",
		OpeningHours: []entity.OpeningHour{{
			Weekday:  1,
			OpensAt:  "18:00",
			ClosesAt: "08:00",
		}},
	})
	if !errors.Is(err, academyerrors.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestAcademyUpdate_PartialPreservesUntouchedFields(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)

	a, err := uc.Create(context.Background(), CreateAcademyInput{
		Name:  "Original",
		Phone: ptr("+244 900 000 000"),
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	newDesc := "new description"
	updated, err := uc.Update(context.Background(), a.ID, UpdateAcademyInput{Description: &newDesc})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updated.Phone == nil || *updated.Phone != "+244 900 000 000" {
		t.Errorf("phone overwritten: %v", updated.Phone)
	}
	if updated.Description == nil || *updated.Description != "new description" {
		t.Errorf("description not applied: %v", updated.Description)
	}
}

func TestAcademyUpdate_NotFound(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)
	_, err := uc.Update(context.Background(), "999", UpdateAcademyInput{})
	if !errors.Is(err, academyerrors.ErrAcademyNotFound) {
		t.Fatalf("expected ErrAcademyNotFound, got %v", err)
	}
}

func TestAcademyGet_ZeroID(t *testing.T) {
	repo := newAcademyRepoStub()
	uc := New(repo)
	_, err := uc.Get(context.Background(), "")
	if !errors.Is(err, academyerrors.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func ptr(s string) *string { return &s }
