package academy

import (
	"context"
	"errors"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"gorm.io/gorm"
)

type LocationRepository struct {
	db *gorm.DB
}

func NewLocationRepository(db *gorm.DB) *LocationRepository {
	return &LocationRepository{db: db}
}

func (r *LocationRepository) Create(ctx context.Context, location *academyentity.Location) error {
	return r.db.WithContext(ctx).Create(location).Error
}

func (r *LocationRepository) FindByID(ctx context.Context, id string) (*academyentity.Location, error) {
	var location academyentity.Location
	if err := r.db.WithContext(ctx).First(&location, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, academyerrors.ErrLocationNotFound
		}
		return nil, err
	}
	return &location, nil
}

func (r *LocationRepository) ListByAcademy(ctx context.Context, academyID string) ([]academyentity.Location, error) {
	var locations []academyentity.Location
	if err := r.db.WithContext(ctx).
		Where("academy_id = ?", academyID).
		Order("created_at ASC").
		Find(&locations).Error; err != nil {
		return nil, err
	}
	return locations, nil
}

func (r *LocationRepository) Update(ctx context.Context, location *academyentity.Location) error {
	return r.db.WithContext(ctx).Save(location).Error
}

func (r *LocationRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).
		Model(&academyentity.Location{}).
		Where("id = ?", id).
		Updates(map[string]any{"is_active": false})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return academyerrors.ErrLocationNotFound
	}
	return nil
}
