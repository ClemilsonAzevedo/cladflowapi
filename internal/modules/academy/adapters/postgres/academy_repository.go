package academy

import (
	"context"
	"errors"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"gorm.io/gorm"
)

type AcademyRepository struct {
	db *gorm.DB
}

func NewAcademyRepository(db *gorm.DB) *AcademyRepository {
	return &AcademyRepository{db: db}
}

func (r *AcademyRepository) Create(ctx context.Context, academy *academyentity.Academy) error {
	return r.db.WithContext(ctx).Create(academy).Error
}

func (r *AcademyRepository) FindByID(ctx context.Context, id string) (*academyentity.Academy, error) {
	var academy academyentity.Academy
	if err := r.db.WithContext(ctx).First(&academy, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, academyerrors.ErrAcademyNotFound
		}
		return nil, err
	}
	return &academy, nil
}

func (r *AcademyRepository) FindBySlug(ctx context.Context, slug string) (*academyentity.Academy, error) {
	var academy academyentity.Academy
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&academy).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, academyerrors.ErrAcademyNotFound
		}
		return nil, err
	}
	return &academy, nil
}

func (r *AcademyRepository) Update(ctx context.Context, academy *academyentity.Academy) error {
	return r.db.WithContext(ctx).Save(academy).Error
}
