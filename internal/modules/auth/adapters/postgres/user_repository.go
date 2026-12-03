package auth

import (
	"context"
	"errors"
	"time"

	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *authentity.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return autherrors.ErrEmailAlreadyUsed
		}
		return err
	}
	return nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*authentity.User, error) {
	var user authentity.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*authentity.User, error) {
	var user authentity.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) TouchLastLogin(ctx context.Context, userID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&authentity.User{}).
		Where("id = ?", userID).
		Update("last_login_at", &now).Error
}

func (r *UserRepository) UpdatePasswordHash(ctx context.Context, userID string, passwordHash string) error {
	return r.db.WithContext(ctx).
		Model(&authentity.User{}).
		Where("id = ?", userID).
		Update("password_hash", passwordHash).Error
}

func (r *UserRepository) FindAcademyIDByUser(ctx context.Context, userID string) (string, error) {
	type row struct {
		AcademyID string
	}
	var out row
	err := r.db.WithContext(ctx).Raw(`
		SELECT academy_id
		FROM (
			SELECT academy_staff.academy_id, 1 AS priority
			FROM academy_staff
			INNER JOIN users ON users.id = academy_staff.user_id
			WHERE academy_staff.user_id = ?
				AND academy_staff.status = 'active'
				AND users.status = 'active'
			UNION ALL
			SELECT instructors.academy_id, 2 AS priority
			FROM instructors
			INNER JOIN users ON users.id = instructors.user_id
			WHERE instructors.user_id = ?
				AND instructors.status = 'active'
				AND users.status = 'active'
			UNION ALL
			SELECT athletes.academy_id, 3 AS priority
			FROM athletes
			INNER JOIN users ON users.id = athletes.user_id
			WHERE athletes.user_id = ?
				AND athletes.status = 'active'
				AND users.status = 'active'
		) academy_roles
		ORDER BY priority ASC
		LIMIT 1
	`, userID, userID, userID).Scan(&out).Error
	if err != nil {
		return "", err
	}
	return out.AcademyID, nil
}

func (r *UserRepository) FindRoleByUser(ctx context.Context, userID string) (string, error) {
	type row struct {
		Role string
	}
	var out row
	err := r.db.WithContext(ctx).Raw(`
		SELECT role
		FROM (
			SELECT 'superadmin' AS role, 0 AS priority
			FROM users
			WHERE users.id = ?
				AND users.status = 'active'
				AND users.platform_role = 'superadmin'
			UNION ALL
			SELECT academy_staff.role, 1 AS priority
			FROM academy_staff
			INNER JOIN users ON users.id = academy_staff.user_id
			WHERE academy_staff.user_id = ?
				AND academy_staff.status = 'active'
				AND users.status = 'active'
			UNION ALL
			SELECT 'instructor' AS role, 2 AS priority
			FROM instructors
			INNER JOIN users ON users.id = instructors.user_id
			WHERE instructors.user_id = ?
				AND instructors.status = 'active'
				AND users.status = 'active'
			UNION ALL
			SELECT 'athlete' AS role, 3 AS priority
			FROM athletes
			INNER JOIN users ON users.id = athletes.user_id
			WHERE athletes.user_id = ?
				AND athletes.status = 'active'
				AND users.status = 'active'
		) user_roles
		ORDER BY priority ASC
		LIMIT 1
	`, userID, userID, userID, userID).Scan(&out).Error
	if err != nil {
		return "", err
	}
	return out.Role, nil
}
