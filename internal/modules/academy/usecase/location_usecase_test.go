package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
)

type locationRepoStub struct {
	store     map[string]*entity.Location
	nextID    int
	createErr error
	updateErr error
	deleteErr error
}

func newLocationRepoStub() *locationRepoStub {
	return &locationRepoStub{
		store:  map[string]*entity.Location{},
		nextID: 1,
	}
}

func (r *locationRepoStub) Create(_ context.Context, l *entity.Location) error {
	if r.createErr != nil {
		return r.createErr
	}
	l.ID = fmt.Sprintf("%d", r.nextID)
	r.nextID++
	r.store[l.ID] = l
	return nil
}

func (r *locationRepoStub) FindByID(_ context.Context, id string) (*entity.Location, error) {
	if l, ok := r.store[id]; ok {
		return l, nil
	}
	return nil, academyerrors.ErrLocationNotFound
}

func (r *locationRepoStub) ListByAcademy(_ context.Context, academyID string) ([]entity.Location, error) {
	var out []entity.Location
	for _, l := range r.store {
		if l.AcademyID == academyID {
			out = append(out, *l)
		}
	}
	return out, nil
}

func (r *locationRepoStub) Update(_ context.Context, l *entity.Location) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.store[l.ID] = l
	return nil
}

func (r *locationRepoStub) Delete(_ context.Context, id string) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	delete(r.store, id)
	return nil
}

func seededAcademyRepo(t *testing.T) (*academyRepoStub, string) {
	t.Helper()
	repo := newAcademyRepoStub()
	uc := New(repo)
	a, err := uc.Create(context.Background(), CreateAcademyInput{Name: "Host Academy"})
	if err != nil {
		t.Fatalf("seed academy failed: %v", err)
	}
	return repo, a.ID
}

func validLocationCreateInput(academyID string) CreateLocationInput {
	return CreateLocationInput{
		AcademyID:              academyID,
		Name:                   "Sede Principal",
		Type:                   entity.LocationTypeAcademy,
		Address:                "Rua X, Luanda",
		AttendanceRadiusMeters: 150,
	}
}

func TestLocationCreate_RequiresExistingAcademy(t *testing.T) {
	academyRepo := newAcademyRepoStub()
	locRepo := newLocationRepoStub()
	uc := NewLocation(locRepo, academyRepo)

	_, err := uc.Create(context.Background(), validLocationCreateInput("999"))
	if !errors.Is(err, academyerrors.ErrAcademyNotFound) {
		t.Fatalf("expected ErrAcademyNotFound, got %v", err)
	}
}

func TestLocationCreate_HappyPath(t *testing.T) {
	academyRepo, academyID := seededAcademyRepo(t)
	locRepo := newLocationRepoStub()
	uc := NewLocation(locRepo, academyRepo)

	loc, err := uc.Create(context.Background(), validLocationCreateInput(academyID))
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if loc.ID == "" || loc.AcademyID != academyID {
		t.Errorf("unexpected location: %+v", loc)
	}
	if !loc.IsActive {
		t.Error("expected IsActive=true on create")
	}
	if loc.Country != defaultCountry {
		t.Errorf("expected default country, got %s", loc.Country)
	}
}

func TestLocationCreate_InvalidType(t *testing.T) {
	academyRepo, academyID := seededAcademyRepo(t)
	locRepo := newLocationRepoStub()
	uc := NewLocation(locRepo, academyRepo)

	in := validLocationCreateInput(academyID)
	in.Type = entity.LocationType("garage")
	_, err := uc.Create(context.Background(), in)
	if !errors.Is(err, academyerrors.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestLocationCreate_RadiusOutOfRange(t *testing.T) {
	academyRepo, academyID := seededAcademyRepo(t)
	locRepo := newLocationRepoStub()
	uc := NewLocation(locRepo, academyRepo)

	in := validLocationCreateInput(academyID)
	in.AttendanceRadiusMeters = 5
	_, err := uc.Create(context.Background(), in)
	if !errors.Is(err, academyerrors.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestLocationUpdate_PartialPreservesUntouched(t *testing.T) {
	academyRepo, academyID := seededAcademyRepo(t)
	locRepo := newLocationRepoStub()
	uc := NewLocation(locRepo, academyRepo)

	loc, err := uc.Create(context.Background(), validLocationCreateInput(academyID))
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	newRadius := 250
	updated, err := uc.Update(context.Background(), academyID, loc.ID, UpdateLocationInput{AttendanceRadiusMeters: &newRadius})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updated.AttendanceRadiusMeters != 250 {
		t.Errorf("radius not applied: %d", updated.AttendanceRadiusMeters)
	}
	if updated.Name != "Sede Principal" {
		t.Errorf("name overwritten: %s", updated.Name)
	}
}

func TestLocationDelete_NotFound(t *testing.T) {
	academyRepo := newAcademyRepoStub()
	locRepo := newLocationRepoStub()
	uc := NewLocation(locRepo, academyRepo)

	err := uc.Delete(context.Background(), "1", "999")
	if !errors.Is(err, academyerrors.ErrLocationNotFound) {
		t.Fatalf("expected ErrLocationNotFound, got %v", err)
	}
}

func TestLocationListByAcademy_RequiresExistingAcademy(t *testing.T) {
	academyRepo := newAcademyRepoStub()
	locRepo := newLocationRepoStub()
	uc := NewLocation(locRepo, academyRepo)

	_, err := uc.ListByAcademy(context.Background(), "999")
	if !errors.Is(err, academyerrors.ErrAcademyNotFound) {
		t.Fatalf("expected ErrAcademyNotFound, got %v", err)
	}
}
