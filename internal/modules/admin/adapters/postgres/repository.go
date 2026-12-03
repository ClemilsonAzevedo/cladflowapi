package superadmin

import (
	"context"
	"errors"
	"strings"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	academyerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/ports"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	billingentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/billing/entity"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Overview(ctx context.Context) (ports.Overview, error) {
	var out ports.Overview
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM academies) AS academies,
			(SELECT COUNT(*) FROM academies WHERE status = 'active') AS active_academies,
			(SELECT COUNT(*) FROM academies WHERE status = 'suspended') AS suspended_academies,
			(SELECT COUNT(*) FROM users) AS users,
			(SELECT COUNT(*) FROM athletes) AS athletes,
			(SELECT COUNT(*) FROM instructors) AS instructors,
			(SELECT COUNT(*) FROM academy_staff) AS staff,
			(SELECT COUNT(*) FROM user_invitations WHERE status = 'pending') AS pending_invitations,
			(SELECT COUNT(*) FROM agenda_events WHERE status IN ('open_for_check_in', 'in_progress') AND deleted_at IS NULL) AS open_events,
			(SELECT COUNT(*) FROM membership_charges WHERE status = 'overdue') AS overdue_charges
	`).Scan(&out).Error
	return out, err
}

func (r *Repository) ListAcademies(ctx context.Context, filter ports.ListAcademiesFilter) ([]ports.AcademyListItem, error) {
	query := r.db.WithContext(ctx).Table("academies a").Select(`
		a.id,
		a.name,
		a.slug,
		a.status,
		a.city,
		a.province,
		a.email,
		a.phone,
		(SELECT COUNT(*) FROM athletes WHERE academy_id = a.id) AS athletes,
		(SELECT COUNT(*) FROM instructors WHERE academy_id = a.id) AS instructors,
		(SELECT COUNT(*) FROM academy_staff WHERE academy_id = a.id) AS staff,
		(SELECT COUNT(*) FROM locations WHERE academy_id = a.id) AS locations,
		(SELECT COUNT(*) FROM user_invitations WHERE academy_id = a.id AND status = 'pending') AS pending_invitations,
		(SELECT COUNT(*) FROM agenda_events WHERE academy_id = a.id AND status IN ('open_for_check_in', 'in_progress') AND deleted_at IS NULL) AS open_events,
		(SELECT COUNT(*) FROM membership_charges WHERE academy_id = a.id AND status = 'overdue') AS overdue_charges,
		a.created_at,
		a.updated_at
	`)

	if status := strings.TrimSpace(filter.Status); status != "" && status != "all" {
		query = query.Where("a.status = ?", status)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(a.name) LIKE ? OR LOWER(COALESCE(a.slug, '')) LIKE ? OR LOWER(COALESCE(a.city, '')) LIKE ?", like, like, like)
	}

	var items []ports.AcademyListItem
	if err := query.Order("a.created_at DESC").Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *Repository) GetAcademyDetail(ctx context.Context, academyID string) (*ports.AcademyDetail, error) {
	academy, err := r.FindAcademyByID(ctx, academyID)
	if err != nil {
		return nil, err
	}
	counts, err := r.counts(ctx, academyID)
	if err != nil {
		return nil, err
	}

	var locations []academyentity.Location
	if err := r.db.WithContext(ctx).Where("academy_id = ?", academyID).Order("is_active DESC, name ASC").Find(&locations).Error; err != nil {
		return nil, err
	}

	staff, err := r.listStaff(ctx, academyID)
	if err != nil {
		return nil, err
	}

	var plans []billingentity.MembershipPlan
	if err := r.db.WithContext(ctx).Where("academy_id = ?", academyID).Order("is_active DESC, amount ASC").Find(&plans).Error; err != nil {
		return nil, err
	}

	var invitations []ports.InvitationItem
	if err := r.db.WithContext(ctx).Table("user_invitations").
		Select("id, email, target_type, status, expires_at, created_at").
		Where("academy_id = ?", academyID).
		Order("created_at DESC").
		Limit(20).
		Scan(&invitations).Error; err != nil {
		return nil, err
	}

	return &ports.AcademyDetail{
		Academy:     *academy,
		Counts:      counts,
		Locations:   locations,
		Staff:       staff,
		Plans:       plans,
		Invitations: invitations,
	}, nil
}

func (r *Repository) CreateAcademyWithOwner(ctx context.Context, in ports.CreateAcademyWithOwnerParams) (*academyentity.Academy, error) {
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&in.Academy).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return academyerrors.ErrSlugAlreadyUsed
			}
			return err
		}
		if err := tx.Create(&in.User).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return autherrors.ErrEmailAlreadyUsed
			}
			return err
		}
		if err := tx.Create(&in.Staff).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return &in.Academy, nil
}

func (r *Repository) UpdateAcademy(ctx context.Context, academy *academyentity.Academy) error {
	return r.db.WithContext(ctx).Save(academy).Error
}

func (r *Repository) CreateStaff(ctx context.Context, academyID string, in ports.CreateStaffParams) (*ports.StaffItem, error) {
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&in.User).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return autherrors.ErrEmailAlreadyUsed
			}
			return err
		}
		if err := tx.Create(&in.Staff).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return r.staffByID(ctx, academyID, in.Staff.ID)
}

func (r *Repository) UpdateStaffStatus(ctx context.Context, academyID, staffID string, status academyentity.StaffStatus) (*ports.StaffItem, error) {
	res := r.db.WithContext(ctx).Model(&academyentity.AcademyStaff{}).
		Where("academy_id = ? AND id = ?", academyID, staffID).
		Update("status", status)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, autherrors.ErrUserNotFound
	}
	return r.staffByID(ctx, academyID, staffID)
}

func (r *Repository) CreateLocation(ctx context.Context, location academyentity.Location) (*academyentity.Location, error) {
	if err := r.db.WithContext(ctx).Create(&location).Error; err != nil {
		return nil, err
	}
	return &location, nil
}

func (r *Repository) UpdateLocation(ctx context.Context, location *academyentity.Location) error {
	return r.db.WithContext(ctx).Save(location).Error
}

func (r *Repository) FindLocation(ctx context.Context, academyID, locationID string) (*academyentity.Location, error) {
	var location academyentity.Location
	if err := r.db.WithContext(ctx).Where("academy_id = ? AND id = ?", academyID, locationID).First(&location).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrLocationNotFound
		}
		return nil, err
	}
	return &location, nil
}

func (r *Repository) CreatePlan(ctx context.Context, plan billingentity.MembershipPlan) (*billingentity.MembershipPlan, error) {
	if err := r.db.WithContext(ctx).Create(&plan).Error; err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *Repository) UpdatePlan(ctx context.Context, plan *billingentity.MembershipPlan) error {
	return r.db.WithContext(ctx).Save(plan).Error
}

func (r *Repository) FindPlan(ctx context.Context, academyID, planID string) (*billingentity.MembershipPlan, error) {
	var plan billingentity.MembershipPlan
	if err := r.db.WithContext(ctx).Where("academy_id = ? AND id = ?", academyID, planID).First(&plan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrPlanNotFound
		}
		return nil, err
	}
	return &plan, nil
}

func (r *Repository) ListUsers(ctx context.Context, filter ports.ListUsersFilter) ([]ports.UserItem, error) {
	query := r.db.WithContext(ctx).Table("users u").Select(`
		u.id,
		u.name,
		u.email,
		u.status,
		CASE
			WHEN u.platform_role = 'superadmin' THEN 'superadmin'
			WHEN s.id IS NOT NULL THEN s.role
			WHEN i.id IS NOT NULL THEN 'instructor'
			WHEN ath.id IS NOT NULL THEN 'athlete'
			ELSE 'unlinked'
		END AS role,
		COALESCE(s.academy_id, i.academy_id, ath.academy_id) AS academy_id,
		ac.name AS academy_name,
		u.last_login_at,
		u.created_at
	`).
		Joins("LEFT JOIN academy_staff s ON s.user_id = u.id").
		Joins("LEFT JOIN instructors i ON i.user_id = u.id").
		Joins("LEFT JOIN athletes ath ON ath.user_id = u.id").
		Joins("LEFT JOIN academies ac ON ac.id = COALESCE(s.academy_id, i.academy_id, ath.academy_id)")

	if status := strings.TrimSpace(filter.Status); status != "" && status != "all" {
		query = query.Where("u.status = ?", status)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(u.id) LIKE ? OR LOWER(u.name) LIKE ? OR LOWER(u.email) LIKE ? OR LOWER(COALESCE(ac.name, '')) LIKE ?", like, like, like, like)
	}

	var all []ports.UserItem
	if err := query.Order("u.created_at DESC").Scan(&all).Error; err != nil {
		return nil, err
	}
	role := strings.TrimSpace(filter.Role)
	if role == "" || role == "all" {
		return all, nil
	}
	items := make([]ports.UserItem, 0, len(all))
	for _, item := range all {
		if item.Role == role {
			items = append(items, item)
		}
	}
	return items, nil
}

func (r *Repository) UpdateUserStatus(ctx context.Context, userID string, status authentity.UserStatus) (*ports.UserItem, error) {
	res := r.db.WithContext(ctx).Model(&authentity.User{}).Where("id = ?", userID).Update("status", status)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, autherrors.ErrUserNotFound
	}
	users, err := r.ListUsers(ctx, ports.ListUsersFilter{Search: userID})
	if err != nil {
		return nil, err
	}
	for _, user := range users {
		if user.ID == userID {
			return &user, nil
		}
	}
	return nil, autherrors.ErrUserNotFound
}

func (r *Repository) FindAcademyByID(ctx context.Context, academyID string) (*academyentity.Academy, error) {
	var academy academyentity.Academy
	if err := r.db.WithContext(ctx).Where("id = ?", academyID).First(&academy).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, academyerrors.ErrAcademyNotFound
		}
		return nil, err
	}
	return &academy, nil
}

func (r *Repository) FindAcademyBySlug(ctx context.Context, slug string) (*academyentity.Academy, error) {
	var academy academyentity.Academy
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&academy).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, academyerrors.ErrAcademyNotFound
		}
		return nil, err
	}
	return &academy, nil
}

func (r *Repository) EmailExists(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&authentity.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repository) counts(ctx context.Context, academyID string) (ports.AcademyCounts, error) {
	var out ports.AcademyCounts
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM athletes WHERE academy_id = ?) AS athletes,
			(SELECT COUNT(*) FROM instructors WHERE academy_id = ?) AS instructors,
			(SELECT COUNT(*) FROM academy_staff WHERE academy_id = ?) AS staff,
			(SELECT COUNT(*) FROM locations WHERE academy_id = ?) AS locations,
			(SELECT COUNT(*) FROM membership_plans WHERE academy_id = ? AND is_active = TRUE) AS active_plans,
			(SELECT COUNT(*) FROM user_invitations WHERE academy_id = ? AND status = 'pending') AS pending_invitations,
			(SELECT COUNT(*) FROM agenda_events WHERE academy_id = ? AND status IN ('open_for_check_in', 'in_progress') AND deleted_at IS NULL) AS open_events,
			(SELECT COUNT(*) FROM membership_charges WHERE academy_id = ? AND status = 'overdue') AS overdue_charges
	`, academyID, academyID, academyID, academyID, academyID, academyID, academyID, academyID).Scan(&out).Error
	return out, err
}

func (r *Repository) listStaff(ctx context.Context, academyID string) ([]ports.StaffItem, error) {
	var staff []ports.StaffItem
	err := r.db.WithContext(ctx).Table("academy_staff s").
		Select("s.id, s.user_id, s.display_name AS name, u.email, s.role, s.phone, s.status, s.created_at").
		Joins("INNER JOIN users u ON u.id = s.user_id").
		Where("s.academy_id = ?", academyID).
		Order("s.created_at ASC").
		Scan(&staff).Error
	return staff, err
}

func (r *Repository) staffByID(ctx context.Context, academyID, staffID string) (*ports.StaffItem, error) {
	var staff ports.StaffItem
	err := r.db.WithContext(ctx).Table("academy_staff s").
		Select("s.id, s.user_id, s.display_name AS name, u.email, s.role, s.phone, s.status, s.created_at").
		Joins("INNER JOIN users u ON u.id = s.user_id").
		Where("s.academy_id = ? AND s.id = ?", academyID, staffID).
		First(&staff).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrUserNotFound
		}
		return nil, err
	}
	return &staff, nil
}
