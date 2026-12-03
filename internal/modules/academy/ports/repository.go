package ports

import (
	"context"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
)

type AcademyRepository interface {
	Create(ctx context.Context, academy *entity.Academy) error
	FindByID(ctx context.Context, id string) (*entity.Academy, error)
	FindBySlug(ctx context.Context, slug string) (*entity.Academy, error)
	Update(ctx context.Context, academy *entity.Academy) error
}

type LocationRepository interface {
	Create(ctx context.Context, location *entity.Location) error
	FindByID(ctx context.Context, id string) (*entity.Location, error)
	ListByAcademy(ctx context.Context, academyID string) ([]entity.Location, error)
	Update(ctx context.Context, location *entity.Location) error
	Delete(ctx context.Context, id string) error
}
