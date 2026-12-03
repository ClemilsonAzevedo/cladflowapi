package auth

import (
	"context"
	"errors"
	"time"

	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"gorm.io/gorm"
)

type LoginCodeRepository struct {
	db *gorm.DB
}

func NewLoginCodeRepository(db *gorm.DB) *LoginCodeRepository {
	return &LoginCodeRepository{db: db}
}

func (r *LoginCodeRepository) Create(ctx context.Context, code *authentity.LoginCode) error {
	return r.db.WithContext(ctx).Create(code).Error
}

func (r *LoginCodeRepository) FindActive(ctx context.Context, userID string, purpose authentity.LoginCodePurpose) (*authentity.LoginCode, error) {
	var code authentity.LoginCode
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND purpose = ? AND consumed_at IS NULL AND expires_at > ?", userID, purpose, time.Now()).
		Order("created_at DESC").
		First(&code).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrInvalidOTP
		}
		return nil, err
	}
	return &code, nil
}

func (r *LoginCodeRepository) IncrementAttempts(ctx context.Context, codeID string) error {
	return r.db.WithContext(ctx).
		Model(&authentity.LoginCode{}).
		Where("id = ?", codeID).
		UpdateColumn("attempts", gorm.Expr("attempts + 1")).Error
}

func (r *LoginCodeRepository) Consume(ctx context.Context, codeID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&authentity.LoginCode{}).
		Where("id = ?", codeID).
		Update("consumed_at", &now).Error
}

func (r *LoginCodeRepository) InvalidatePrevious(ctx context.Context, userID string, purpose authentity.LoginCodePurpose) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&authentity.LoginCode{}).
		Where("user_id = ? AND purpose = ? AND consumed_at IS NULL", userID, purpose).
		Update("consumed_at", &now).Error
}
