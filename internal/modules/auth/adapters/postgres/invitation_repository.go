package auth

import (
	"context"
	"errors"
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/ports"
	athleteentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/athletes/entity"
	billingentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/billing/entity"
	instructorentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/instructors/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/uid"
	"gorm.io/gorm"
)

type InvitationRepository struct {
	db *gorm.DB
}

const membershipDueDay = 10

func NewInvitationRepository(db *gorm.DB) *InvitationRepository {
	return &InvitationRepository{db: db}
}

func (r *InvitationRepository) IsActiveStaff(ctx context.Context, academyID, userID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("academy_staff").
		Joins("INNER JOIN users ON users.id = academy_staff.user_id").
		Where("academy_staff.academy_id = ? AND academy_staff.user_id = ? AND academy_staff.status = ? AND academy_staff.role IN ?", academyID, userID, academyentity.StaffStatusActive, []academyentity.StaffRole{
			academyentity.StaffRoleStaff,
			academyentity.StaffRoleMaster,
		}).
		Where("users.status = ?", authentity.UserStatusActive).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *InvitationRepository) CreateAthleteInvitation(ctx context.Context, in ports.CreateAthleteInvitationParams) (*authentity.UserInvitation, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureActivePlan(tx, in.Invitation.AcademyID, in.Profile.PlanID); err != nil {
			return err
		}
		if err := ensureLocation(tx, in.Invitation.AcademyID, in.Profile.PrimaryLocationID); err != nil {
			return err
		}
		if in.Profile.ResponsibleInstructorID != "" {
			if err := ensureInstructor(tx, in.Invitation.AcademyID, in.Profile.ResponsibleInstructorID); err != nil {
				return err
			}
		}

		if err := tx.Create(in.User).Error; err != nil {
			return err
		}

		userID := in.User.ID
		var responsibleInstructorID *string
		if in.Profile.ResponsibleInstructorID != "" {
			responsibleInstructorID = &in.Profile.ResponsibleInstructorID
		}
		athlete := &athleteentity.Athlete{
			AcademyID:               in.Invitation.AcademyID,
			UserID:                  &userID,
			PrimaryLocationID:       &in.Profile.PrimaryLocationID,
			ResponsibleInstructorID: responsibleInstructorID,
			Code:                    in.Profile.Code,
			Name:                    in.Profile.Name,
			Status:                  athleteentity.AthleteStatus(in.Profile.Status),
			Badge:                   athleteentity.AthleteBadgeStudent,
			Belt:                    in.Profile.Belt,
			Degree:                  in.Profile.Degree,
			BirthDate:               in.Profile.BirthDate,
			JoinedAt:                in.Profile.JoinedAt,
			WeightKg:                in.Profile.WeightKg,
			HeightCM:                in.Profile.HeightCM,
			Email:                   &in.Profile.Email,
			Phone:                   in.Profile.Phone,
			GuardianName:            in.Profile.GuardianName,
			NationalIDNumber:        in.Profile.NationalIDNumber,
			Address:                 in.Profile.Address,
			Notes:                   in.Profile.Notes,
		}
		if err := tx.Create(athlete).Error; err != nil {
			return err
		}

		var academyName string
		_ = tx.Raw("SELECT name FROM academies WHERE id = ?", in.Invitation.AcademyID).Scan(&academyName).Error
		if err := tx.Exec(`
			INSERT INTO graduation_records (
				id, academy_id, athlete_id, award_type, belt, degree,
				professor_name_snapshot, academy_name_snapshot, awarded_at
			) VALUES (?, ?, ?, 'faixa', 'branca', 0, '', ?, ?)
		`, uid.New(), in.Invitation.AcademyID, athlete.ID, academyName, in.Profile.JoinedAt.Format("2006-01-02")).Error; err != nil {
			return err
		}

		membership := &billingentity.AthleteMembership{
			ID:        uid.New(),
			AcademyID: in.Invitation.AcademyID,
			AthleteID: athlete.ID,
			PlanID:    &in.Profile.PlanID,
			Status:    billingentity.MembershipStatusActive,
			StartedAt: in.Profile.JoinedAt,
		}
		if err := tx.Create(membership).Error; err != nil {
			return err
		}
		if err := createInitialBillingCharges(tx, in.Invitation.AcademyID, athlete.ID, membership.ID, in.Profile.PlanID, in.Profile.JoinedAt); err != nil {
			return err
		}

		if in.Profile.ResponsibleInstructorID != "" {
			if err := tx.Exec(`
				INSERT INTO athlete_instructors (athlete_id, instructor_id, relationship_type)
				VALUES (?, ?, 'responsible')
				ON CONFLICT DO NOTHING
			`, athlete.ID, in.Profile.ResponsibleInstructorID).Error; err != nil {
				return err
			}
		}

		in.Invitation.UserID = in.User.ID
		in.Invitation.TargetID = athlete.ID
		if err := tx.Create(in.Invitation).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, mapReferenceError(err)
	}
	return in.Invitation, nil
}

func (r *InvitationRepository) CreateInstructorInvitation(ctx context.Context, in ports.CreateInstructorInvitationParams) (*authentity.UserInvitation, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureLocations(tx, in.Invitation.AcademyID, in.Profile.LocationIDs); err != nil {
			return err
		}

		if err := tx.Create(in.User).Error; err != nil {
			return err
		}

		userID := in.User.ID
		instructor := &instructorentity.Instructor{
			AcademyID:        in.Invitation.AcademyID,
			UserID:           &userID,
			Name:             in.Profile.Name,
			Phone:            in.Profile.Phone,
			BirthDate:        in.Profile.BirthDate,
			NationalIDNumber: in.Profile.NationalIDNumber,
			Address:          in.Profile.Address,
			Status:           instructorentity.InstructorStatus(in.Profile.Status),
			Belt:             in.Profile.Belt,
			Degree:           in.Profile.Degree,
		}
		if err := tx.Create(instructor).Error; err != nil {
			return err
		}
		for _, locationID := range in.Profile.LocationIDs {
			if err := tx.Exec(`
				INSERT INTO instructor_locations (instructor_id, location_id)
				VALUES (?, ?)
				ON CONFLICT DO NOTHING
			`, instructor.ID, locationID).Error; err != nil {
				return err
			}
		}

		in.Invitation.UserID = in.User.ID
		in.Invitation.TargetID = instructor.ID
		if err := tx.Create(in.Invitation).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, mapReferenceError(err)
	}
	return in.Invitation, nil
}

func (r *InvitationRepository) ListByAcademy(ctx context.Context, academyID string, status *authentity.InvitationStatus) ([]authentity.UserInvitation, error) {
	var invitations []authentity.UserInvitation
	q := r.db.WithContext(ctx).
		Where("academy_id = ?", academyID).
		Order("created_at DESC")
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	if err := q.Find(&invitations).Error; err != nil {
		return nil, err
	}
	return invitations, nil
}

func (r *InvitationRepository) FindByIDForAcademy(ctx context.Context, academyID, invitationID string) (*authentity.UserInvitation, error) {
	var invitation authentity.UserInvitation
	err := r.db.WithContext(ctx).
		Where("id = ? AND academy_id = ?", invitationID, academyID).
		First(&invitation).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrInvitationNotFound
		}
		return nil, err
	}
	return &invitation, nil
}

func (r *InvitationRepository) FindPendingByEmail(ctx context.Context, email string) (*authentity.UserInvitation, error) {
	var invitation authentity.UserInvitation
	err := r.db.WithContext(ctx).
		Where("email = ? AND status = ?", email, authentity.InvitationStatusPending).
		Order("created_at DESC").
		First(&invitation).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, autherrors.ErrInvitationNotFound
		}
		return nil, err
	}
	return &invitation, nil
}

func (r *InvitationRepository) Resend(ctx context.Context, academyID, invitationID string, tokenHash, otpHash string, expiresAt time.Time) (*authentity.UserInvitation, error) {
	var invitation authentity.UserInvitation
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND academy_id = ? AND status = ?", invitationID, academyID, authentity.InvitationStatusPending).
			First(&invitation).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return autherrors.ErrInvitationNotFound
			}
			return err
		}

		now := time.Now()
		if err := tx.Model(&authentity.UserInvitation{}).
			Where("id = ?", invitation.ID).
			Updates(map[string]any{
				"token_hash":    tokenHash,
				"otp_code_hash": otpHash,
				"otp_attempts":  0,
				"expires_at":    expiresAt,
				"resent_at":     &now,
				"resend_count":  gorm.Expr("resend_count + 1"),
				"updated_at":    now,
			}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", invitation.ID).First(&invitation).Error
	})
	if err != nil {
		return nil, err
	}
	return &invitation, nil
}

func (r *InvitationRepository) Revoke(ctx context.Context, academyID, invitationID string) (*authentity.UserInvitation, error) {
	var invitation authentity.UserInvitation
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND academy_id = ? AND status = ?", invitationID, academyID, authentity.InvitationStatusPending).
			First(&invitation).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return autherrors.ErrInvitationNotFound
			}
			return err
		}

		now := time.Now()
		if err := tx.Model(&authentity.UserInvitation{}).
			Where("id = ?", invitation.ID).
			Updates(map[string]any{
				"status":     authentity.InvitationStatusRevoked,
				"revoked_at": &now,
				"updated_at": now,
			}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", invitation.ID).First(&invitation).Error
	})
	if err != nil {
		return nil, err
	}
	return &invitation, nil
}

func (r *InvitationRepository) IncrementOTPAttempts(ctx context.Context, invitationID string) error {
	return r.db.WithContext(ctx).
		Model(&authentity.UserInvitation{}).
		Where("id = ?", invitationID).
		UpdateColumn("otp_attempts", gorm.Expr("otp_attempts + 1")).Error
}

func (r *InvitationRepository) Accept(ctx context.Context, invitationID, userID string, passwordHash string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		userResult := tx.Model(&authentity.User{}).
			Where("id = ? AND status = ?", userID, authentity.UserStatusInvited).
			Updates(map[string]any{
				"password_hash":     passwordHash,
				"status":            authentity.UserStatusActive,
				"email_verified_at": &now,
				"updated_at":        now,
			})
		if userResult.Error != nil {
			return userResult.Error
		}
		if userResult.RowsAffected == 0 {
			return autherrors.ErrInvalidOTP
		}
		invitationResult := tx.Model(&authentity.UserInvitation{}).
			Where("id = ? AND status = ?", invitationID, authentity.InvitationStatusPending).
			Updates(map[string]any{
				"status":      authentity.InvitationStatusAccepted,
				"accepted_at": &now,
				"updated_at":  now,
			})
		if invitationResult.Error != nil {
			return invitationResult.Error
		}
		if invitationResult.RowsAffected == 0 {
			return autherrors.ErrInvalidOTP
		}
		return nil
	})
}

func ensureActivePlan(tx *gorm.DB, academyID, planID string) error {
	var count int64
	err := tx.Model(&billingentity.MembershipPlan{}).
		Where("id = ? AND academy_id = ? AND is_active = TRUE", planID, academyID).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return autherrors.ErrPlanNotFound
	}
	return nil
}

func createInitialBillingCharges(tx *gorm.DB, academyID, athleteID, membershipID, planID string, joinedAt time.Time) error {
	type planRow struct {
		Name     string
		Amount   int
		Currency string
	}
	var plan planRow
	if err := tx.Raw(`
		SELECT name, amount, currency
		FROM membership_plans
		WHERE id = ? AND academy_id = ? AND is_active = TRUE
		LIMIT 1
	`, planID, academyID).Scan(&plan).Error; err != nil {
		return err
	}
	if plan.Name == "" {
		return autherrors.ErrPlanNotFound
	}
	referenceMonth := time.Date(joinedAt.Year(), joinedAt.Month(), 1, 0, 0, 0, 0, joinedAt.Location())
	dueDate := dueDateForMonth(referenceMonth)
	status := chargeStatusForDueDate(dueDate, time.Now())

	if err := tx.Exec(`
		INSERT INTO membership_charges (
			id,
			academy_id,
			athlete_id,
			membership_id,
			charge_type,
			reference_month,
			amount,
			currency,
			status,
			due_date,
			description
		)
		VALUES (?, ?, ?, ?, 'enrollment', ?, 0, ?, 'paid', ?, 'Matrícula')
		ON CONFLICT (athlete_id, reference_month, charge_type) DO NOTHING
	`, uid.New(), academyID, athleteID, membershipID, referenceMonth.Format("2006-01-02"), plan.Currency, joinedAt.Format("2006-01-02")).Error; err != nil {
		return err
	}

	return tx.Exec(`
		INSERT INTO membership_charges (
			id,
			academy_id,
			athlete_id,
			membership_id,
			charge_type,
			reference_month,
			amount,
			currency,
			status,
			due_date,
			description
		)
		VALUES (?, ?, ?, ?, 'monthly', ?, ?, ?, ?, ?, ?)
		ON CONFLICT (athlete_id, reference_month, charge_type) DO NOTHING
	`, uid.New(), academyID, athleteID, membershipID, referenceMonth.Format("2006-01-02"), plan.Amount, plan.Currency, status, dueDate.Format("2006-01-02"), plan.Name).Error
}

func dueDateForMonth(referenceMonth time.Time) time.Time {
	billingDay := membershipDueDay
	lastDay := time.Date(referenceMonth.Year(), referenceMonth.Month()+1, 0, 0, 0, 0, 0, referenceMonth.Location()).Day()
	if billingDay > lastDay {
		billingDay = lastDay
	}
	return time.Date(referenceMonth.Year(), referenceMonth.Month(), billingDay, 0, 0, 0, 0, referenceMonth.Location())
}

func chargeStatusForDueDate(dueDate, now time.Time) string {
	due := time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 0, 0, 0, 0, dueDate.Location())
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, dueDate.Location())
	if due.Before(today) {
		return "overdue"
	}
	return "due_soon"
}

func ensureLocation(tx *gorm.DB, academyID, locationID string) error {
	var count int64
	err := tx.Model(&academyentity.Location{}).
		Where("id = ? AND academy_id = ? AND is_active = TRUE", locationID, academyID).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return autherrors.ErrLocationNotFound
	}
	return nil
}

func ensureLocations(tx *gorm.DB, academyID string, locationIDs []string) error {
	if len(locationIDs) == 0 {
		return autherrors.ErrLocationNotFound
	}
	var count int64
	err := tx.Model(&academyentity.Location{}).
		Where("academy_id = ? AND is_active = TRUE AND id IN ?", academyID, locationIDs).
		Count(&count).Error
	if err != nil {
		return err
	}
	if int(count) != len(uniqueStrings(locationIDs)) {
		return autherrors.ErrLocationNotFound
	}
	return nil
}

func ensureInstructor(tx *gorm.DB, academyID, instructorID string) error {
	var count int64
	err := tx.Table("instructors").
		Joins("INNER JOIN users ON users.id = instructors.user_id").
		Where("instructors.id = ? AND instructors.academy_id = ?", instructorID, academyID).
		Where("instructors.status = ? AND users.status = ?", "active", "active").
		Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return autherrors.ErrInstructorNotFound
	}
	return nil
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

func mapReferenceError(err error) error {
	if errors.Is(err, autherrors.ErrPlanNotFound) ||
		errors.Is(err, autherrors.ErrLocationNotFound) ||
		errors.Is(err, autherrors.ErrInstructorNotFound) {
		return err
	}
	return err
}
