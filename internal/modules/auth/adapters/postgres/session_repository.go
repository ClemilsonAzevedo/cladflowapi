package auth

import (
	"context"
	"errors"
	"time"

	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"gorm.io/gorm"
)

type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, session *authentity.DeviceSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *SessionRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*authentity.DeviceSession, error) {
	var session authentity.DeviceSession
	if err := r.db.WithContext(ctx).
		Where("refresh_token_hash = ?", tokenHash).
		First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrSessionNotFound
		}
		return nil, err
	}
	return &session, nil
}

func (r *SessionRepository) Revoke(ctx context.Context, tokenHash string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&authentity.DeviceSession{}).
		Where("refresh_token_hash = ?", tokenHash).
		Update("revoked_at", &now).Error
}

func (r *SessionRepository) TouchLastSeen(ctx context.Context, sessionID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&authentity.DeviceSession{}).
		Where("id = ?", sessionID).
		Update("last_seen_at", &now).Error
}

func (r *SessionRepository) RevokeAllForUser(ctx context.Context, userID string, exceptTokenHash string) (int, error) {
	now := time.Now()
	q := r.db.WithContext(ctx).
		Model(&authentity.DeviceSession{}).
		Where("user_id = ?", userID).
		Where("revoked_at IS NULL").
		Where("expires_at > ?", now)
	if exceptTokenHash != "" {
		q = q.Where("refresh_token_hash <> ?", exceptTokenHash)
	}
	result := q.Update("revoked_at", &now)
	if result.Error != nil {
		return 0, result.Error
	}
	return int(result.RowsAffected), nil
}

func (r *SessionRepository) ListActiveByUser(ctx context.Context, userID string) ([]authentity.DeviceSession, error) {
	now := time.Now()
	var sessions []authentity.DeviceSession
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Where("revoked_at IS NULL").
		Where("expires_at > ?", now).
		Order("last_seen_at DESC NULLS LAST, created_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, err
	}
	return sessions, nil
}
