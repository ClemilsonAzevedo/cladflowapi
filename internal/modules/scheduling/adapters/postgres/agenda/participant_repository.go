package agenda

import (
	"context"
	stderrors "errors"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	agendaerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ParticipantRepository struct {
	db *gorm.DB
}

func NewParticipantRepository(db *gorm.DB) *ParticipantRepository {
	return &ParticipantRepository{db: db}
}

func (r *ParticipantRepository) Add(ctx context.Context, p *entity.EventParticipant) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(p).Error
}

func (r *ParticipantRepository) BulkAdd(ctx context.Context, ps []entity.EventParticipant) error {
	if len(ps) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&ps).Error
}

func (r *ParticipantRepository) FindByID(ctx context.Context, id string) (*entity.EventParticipant, error) {
	var p entity.EventParticipant
	if err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error; err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, agendaerrors.ErrParticipantNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *ParticipantRepository) ListByEvent(ctx context.Context, eventID string) ([]entity.EventParticipant, error) {
	var ps []entity.EventParticipant
	if err := r.db.WithContext(ctx).
		Where("event_id = ?", eventID).
		Order("created_at ASC").
		Find(&ps).Error; err != nil {
		return nil, err
	}
	return ps, nil
}

func (r *ParticipantRepository) Update(ctx context.Context, p *entity.EventParticipant) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *ParticipantRepository) Remove(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.EventParticipant{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return agendaerrors.ErrParticipantNotFound
	}
	return nil
}

func (r *ParticipantRepository) CountByEligibility(ctx context.Context, eventID string, status entity.EligibilityStatus) (int, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&entity.EventParticipant{}).
		Where("event_id = ? AND eligibility_status = ?", eventID, string(status)).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}
