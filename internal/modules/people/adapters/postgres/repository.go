package people

import (
	"context"
	"database/sql"
	"strings"
	"time"

	peopleerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/ports"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/uid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

const (
	membershipDueDay        = 10
	membershipWeeklyLateFee = 5000
)

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListAthletes(ctx context.Context, academyID string) ([]ports.AthleteListItem, error) {
	type row struct {
		ID                      string
		UserID                  sql.NullString
		PrimaryLocationID       sql.NullString
		ResponsibleInstructorID sql.NullString
		Code                    string
		Name                    string
		Status                  string
		Belt                    string
		Degree                  int
		BirthDate               sql.NullTime
		JoinedAt                time.Time
		Email                   sql.NullString
		Phone                   sql.NullString
		GuardianName            sql.NullString
		NationalIDNumber        sql.NullString
		Address                 sql.NullString
		WeightKg                sql.NullFloat64
		HeightCm                sql.NullInt64
		MembershipStatus        sql.NullString
		MonthlyFee              sql.NullInt64
	}

	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			a.id,
			a.user_id,
			a.primary_location_id,
			a.responsible_instructor_id,
			a.code,
			a.name,
			a.status,
			COALESCE(gr.belt, a.belt) AS belt,
			COALESCE(gr.degree, a.degree) AS degree,
			a.birth_date,
			a.joined_at,
			a.email,
			a.phone,
			a.guardian_name,
			a.national_id_number,
			a.address,
			a.weight_kg,
			a.height_cm,
			COALESCE(ch.status, 'paid') AS membership_status,
			mp.amount AS monthly_fee
		FROM athletes a
		LEFT JOIN athlete_memberships am
			ON am.athlete_id = a.id AND am.status = 'active'
		LEFT JOIN membership_plans mp
			ON mp.id = am.plan_id
		LEFT JOIN LATERAL (
			SELECT status
			FROM membership_charges
			WHERE athlete_id = a.id
			ORDER BY due_date DESC, created_at DESC
			LIMIT 1
		) ch ON TRUE
		LEFT JOIN LATERAL (
			SELECT belt, degree
			FROM graduation_records
			WHERE athlete_id = a.id
			ORDER BY awarded_at DESC, created_at DESC
			LIMIT 1
		) gr ON TRUE
		WHERE a.academy_id = ?
		ORDER BY a.created_at DESC
	`, academyID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]ports.AthleteListItem, 0, len(rows))
	for _, row := range rows {
		item := ports.AthleteListItem{
			ID:                      row.ID,
			Code:                    row.Code,
			Name:                    row.Name,
			Status:                  row.Status,
			Belt:                    row.Belt,
			Degree:                  row.Degree,
			JoinedAt:                row.JoinedAt.Format(time.RFC3339),
			UserID:                  nullStringPtr(row.UserID),
			PrimaryLocationID:       nullStringPtr(row.PrimaryLocationID),
			ResponsibleInstructorID: nullStringPtr(row.ResponsibleInstructorID),
			Email:                   nullStringPtr(row.Email),
			Phone:                   nullStringPtr(row.Phone),
			GuardianName:            nullStringPtr(row.GuardianName),
			NationalIDNumber:        nullStringPtr(row.NationalIDNumber),
			Address:                 nullStringPtr(row.Address),
			WeightKg:                nullFloat64Ptr(row.WeightKg),
			HeightCm:                nullInt64ToIntPtr(row.HeightCm),
			MembershipStatus:        nullStringPtr(row.MembershipStatus),
			MonthlyFee:              intPtr(row.MonthlyFee),
		}
		if row.BirthDate.Valid {
			birthDate := row.BirthDate.Time.Format("2006-01-02")
			item.BirthDate = &birthDate
		}
		out = append(out, item)
	}
	return out, nil
}

func (r *Repository) ListInstructors(ctx context.Context, academyID string) ([]ports.InstructorListItem, error) {
	type row struct {
		ID               string
		UserID           sql.NullString
		Name             string
		Email            sql.NullString
		Phone            sql.NullString
		BirthDate        sql.NullTime
		NationalIDNumber sql.NullString
		Address          sql.NullString
		Status           string
		Belt             string
		Degree           int
		LocationIDs      sql.NullString
		AssignedEventIDs sql.NullString
		AthleteIDs       sql.NullString
	}

	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			i.id,
			i.user_id,
			i.name,
			u.email,
			i.phone,
			i.birth_date,
			i.national_id_number,
			i.address,
			i.status,
			i.belt,
			i.degree,
			COALESCE(string_agg(DISTINCT il.location_id::text, ','), '') AS location_ids,
			COALESCE(string_agg(DISTINCT ev.id::text, ','), '') AS assigned_event_ids,
			COALESCE(string_agg(DISTINCT ai.athlete_id::text, ','), '') AS athlete_ids
		FROM instructors i
		LEFT JOIN instructor_locations il ON il.instructor_id = i.id
		LEFT JOIN users u ON u.id = i.user_id
		LEFT JOIN agenda_events ev ON ev.responsible_instructor_id = i.id AND ev.deleted_at IS NULL AND ev.status <> 'cancelled'
		LEFT JOIN athlete_instructors ai ON ai.instructor_id = i.id
		WHERE i.academy_id = ?
		GROUP BY i.id, u.email
		ORDER BY i.created_at DESC
	`, academyID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]ports.InstructorListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, ports.InstructorListItem{
			ID:               row.ID,
			UserID:           nullStringPtr(row.UserID),
			Name:             row.Name,
			Email:            nullStringPtr(row.Email),
			Phone:            nullStringPtr(row.Phone),
			NationalIDNumber: nullStringPtr(row.NationalIDNumber),
			Address:          nullStringPtr(row.Address),
			Status:           row.Status,
			Belt:             row.Belt,
			Degree:           row.Degree,
			LocationIDs:      parseIDList(row.LocationIDs.String),
			AssignedEventIDs: parseIDList(row.AssignedEventIDs.String),
			AthleteIDs:       parseIDList(row.AthleteIDs.String),
		})
		if row.BirthDate.Valid {
			birthDate := row.BirthDate.Time.Format("2006-01-02")
			out[len(out)-1].BirthDate = &birthDate
		}
	}
	return out, nil
}

func (r *Repository) ListStaff(ctx context.Context, academyID string) ([]ports.StaffListItem, error) {
	type row struct {
		ID        string
		UserID    string
		Name      string
		Role      string
		Email     string
		Phone     sql.NullString
		Status    string
		CreatedAt time.Time
	}

	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			s.id,
			s.user_id,
			s.display_name AS name,
			s.role,
			u.email,
			s.phone,
			s.status,
			s.created_at
		FROM academy_staff s
		JOIN users u ON u.id = s.user_id
		WHERE s.academy_id = ?
		ORDER BY s.created_at DESC
	`, academyID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]ports.StaffListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, ports.StaffListItem{
			ID:        row.ID,
			UserID:    row.UserID,
			Name:      row.Name,
			Role:      row.Role,
			Email:     row.Email,
			Phone:     nullStringPtr(row.Phone),
			Status:    row.Status,
			CreatedAt: row.CreatedAt.Format(time.RFC3339),
		})
	}
	return out, nil
}

func (r *Repository) ListActivePlans(ctx context.Context, academyID string) ([]ports.MembershipPlanItem, error) {
	var items []ports.MembershipPlanItem
	err := r.db.WithContext(ctx).Raw(`
		SELECT id, name, amount, currency, billing_day
		FROM membership_plans
		WHERE academy_id = ? AND is_active = TRUE
		ORDER BY amount ASC, name ASC
	`, academyID).Scan(&items).Error
	return items, err
}

func (r *Repository) UpdateAthlete(ctx context.Context, academyID, athleteID string, patch map[string]any) error {
	if len(patch) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		patch["updated_at"] = now
		result := tx.Table("athletes").
			Where("id = ? AND academy_id = ?", athleteID, academyID).
			Updates(patch)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return peopleerrors.ErrUserNotFound
		}

		userUpdates := map[string]any{}
		if name, ok := patch["name"].(string); ok {
			userUpdates["name"] = name
		}
		if email, ok := patch["email"].(string); ok {
			userUpdates["email"] = email
		}
		if status, ok := patch["status"].(string); ok {
			switch status {
			case "active", "paused":
				userUpdates["status"] = "active"
			case "inactive":
				userUpdates["status"] = "disabled"
			}
		}
		if len(userUpdates) == 0 {
			return nil
		}
		userUpdates["updated_at"] = now
		return tx.Exec(`
			UPDATE users
			SET
				name = COALESCE(?, name),
				email = COALESCE(?, email),
				status = COALESCE(?, status),
				updated_at = ?
			WHERE id = (
				SELECT user_id
				FROM athletes
				WHERE id = ? AND academy_id = ? AND user_id IS NOT NULL
				LIMIT 1
			)
		`, userUpdates["name"], userUpdates["email"], userUpdates["status"], now, athleteID, academyID).Error
	})
}

func (r *Repository) UpdateInstructor(ctx context.Context, academyID, instructorID string, patch map[string]any, locationIDs *[]string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var instructorExists int64
		if err := tx.Table("instructors").
			Where("id = ? AND academy_id = ?", instructorID, academyID).
			Count(&instructorExists).Error; err != nil {
			return err
		}
		if instructorExists == 0 {
			return peopleerrors.ErrUserNotFound
		}

		if len(patch) > 0 {
			patch["updated_at"] = time.Now()
			result := tx.Table("instructors").
				Where("id = ? AND academy_id = ?", instructorID, academyID).
				Updates(patch)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return peopleerrors.ErrUserNotFound
			}
		}
		if locationIDs != nil {
			if len(*locationIDs) > 0 {
				var validLocations int64
				if err := tx.Table("locations").
					Where("academy_id = ? AND is_active = ? AND id IN ?", academyID, true, *locationIDs).
					Count(&validLocations).Error; err != nil {
					return err
				}
				if validLocations != int64(len(*locationIDs)) {
					return peopleerrors.ErrLocationNotFound
				}
			}

			if err := tx.Exec(`
				DELETE FROM instructor_locations
				WHERE instructor_id = ?
					AND EXISTS (
						SELECT 1 FROM instructors
						WHERE instructors.id = instructor_locations.instructor_id
							AND instructors.academy_id = ?
					)
			`, instructorID, academyID).Error; err != nil {
				return err
			}
			for _, locationID := range *locationIDs {
				if err := tx.Exec(`
					INSERT INTO instructor_locations (instructor_id, location_id)
					SELECT ?, ?
					WHERE EXISTS (
						SELECT 1 FROM locations WHERE id = ? AND academy_id = ?
					)
					ON CONFLICT DO NOTHING
				`, instructorID, locationID, locationID, academyID).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *Repository) PromoteAthlete(ctx context.Context, academyID string, in ports.PromoteAthleteInput) error {
	type athleteRow struct {
		ID                string
		UserID            sql.NullString
		Name              string
		Phone             sql.NullString
		BirthDate         sql.NullTime
		NationalIDNumber  sql.NullString
		Address           sql.NullString
		Belt              string
		Degree            int
		PrimaryLocationID sql.NullString
	}
	var athlete athleteRow
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`
			SELECT id, user_id, name, phone, birth_date, national_id_number, address, belt, degree, primary_location_id
			FROM athletes
			WHERE id = ? AND academy_id = ?
			LIMIT 1
		`, in.AthleteID, academyID).Scan(&athlete).Error; err != nil {
			return err
		}
		if athlete.ID == "" {
			return peopleerrors.ErrUserNotFound
		}
		userID := nullStringPtr(athlete.UserID)
		var instructorID string
		if err := tx.Raw(`
			INSERT INTO instructors (
				academy_id,
				user_id,
				name,
				phone,
				birth_date,
				national_id_number,
				address,
				status,
				belt,
				degree
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'active', ?, ?)
			ON CONFLICT (academy_id, user_id) WHERE user_id IS NOT NULL
			DO UPDATE SET
				status = 'active',
				phone = EXCLUDED.phone,
				birth_date = EXCLUDED.birth_date,
				national_id_number = EXCLUDED.national_id_number,
				address = EXCLUDED.address,
				updated_at = NOW()
			RETURNING id
		`, academyID, userID, athlete.Name, nullStringPtr(athlete.Phone), nullTimePtr(athlete.BirthDate), nullStringPtr(athlete.NationalIDNumber), nullStringPtr(athlete.Address), athlete.Belt, athlete.Degree).
			Scan(&instructorID).Error; err != nil {
			return err
		}
		locationIDs := in.LocationIDs
		if len(locationIDs) == 0 && athlete.PrimaryLocationID.Valid {
			locationIDs = []string{athlete.PrimaryLocationID.String}
		}
		if len(locationIDs) > 0 {
			var validLocations int64
			if err := tx.Table("locations").
				Where("academy_id = ? AND is_active = ? AND id IN ?", academyID, true, locationIDs).
				Count(&validLocations).Error; err != nil {
				return err
			}
			if validLocations != int64(len(locationIDs)) {
				return peopleerrors.ErrLocationNotFound
			}
		}
		for _, locationID := range locationIDs {
			if err := tx.Exec(`
				INSERT INTO instructor_locations (instructor_id, location_id)
				SELECT ?, ?
				WHERE EXISTS (SELECT 1 FROM locations WHERE id = ? AND academy_id = ?)
				ON CONFLICT DO NOTHING
			`, instructorID, locationID, locationID, academyID).Error; err != nil {
				return err
			}
		}
		return tx.Exec(`
			UPDATE athletes
			SET badge = 'professor', updated_at = NOW()
			WHERE id = ? AND academy_id = ?
		`, in.AthleteID, academyID).Error
	})
}

func (r *Repository) GetBillingOverview(ctx context.Context, academyID string) (ports.BillingOverview, error) {
	if err := r.ensureCurrentMembershipCharges(ctx, academyID, nil); err != nil {
		return ports.BillingOverview{}, err
	}
	athletes, err := r.ListAthletes(ctx, academyID)
	if err != nil {
		return ports.BillingOverview{}, err
	}
	memberships, err := r.listMembershipItems(ctx, academyID, nil)
	if err != nil {
		return ports.BillingOverview{}, err
	}
	payments, err := r.listPaymentItems(ctx, academyID, nil)
	if err != nil {
		return ports.BillingOverview{}, err
	}
	return ports.BillingOverview{Memberships: memberships, Payments: payments, Athletes: athletes}, nil
}

func (r *Repository) GetAthleteBilling(ctx context.Context, academyID, athleteID string) (ports.BillingOverview, error) {
	if err := r.ensureCurrentMembershipCharges(ctx, academyID, &athleteID); err != nil {
		return ports.BillingOverview{}, err
	}
	memberships, err := r.listMembershipItems(ctx, academyID, &athleteID)
	if err != nil {
		return ports.BillingOverview{}, err
	}
	payments, err := r.listPaymentItems(ctx, academyID, nil, athleteID)
	if err != nil {
		return ports.BillingOverview{}, err
	}
	return ports.BillingOverview{Memberships: memberships, Payments: payments, Athletes: []ports.AthleteListItem{}}, nil
}

func (r *Repository) RegisterPayment(ctx context.Context, academyID string, in ports.RegisterPaymentInput) (*ports.PaymentItem, error) {
	method := apiPaymentMethod(in.Method)
	if !isValidPaymentMethod(method) || strings.TrimSpace(in.ProofFilePath) == "" {
		return nil, peopleerrors.ErrInvalidInput
	}
	currency := in.Currency
	if strings.TrimSpace(currency) == "" {
		currency = "AOA"
	}
	paidAt := time.Now()
	if in.PaidAt != "" {
		if parsed, err := time.Parse(time.RFC3339, in.PaidAt); err == nil {
			paidAt = parsed
		}
	}

	var paymentID string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		chargeID := in.MembershipID
		if strings.TrimSpace(chargeID) == "" {
			createdChargeID, err := r.ensurePaymentCharge(tx, academyID, in)
			if err != nil {
				return err
			}
			chargeID = createdChargeID
		}
		var chargeStatus string
		if err := tx.Raw(`
			SELECT status
			FROM membership_charges
			WHERE id = ? AND academy_id = ? AND athlete_id = ?
			LIMIT 1
		`, chargeID, academyID, in.AthleteID).Scan(&chargeStatus).Error; err != nil {
			return err
		}
		if chargeStatus == "" {
			return peopleerrors.ErrUserNotFound
		}
		if chargeStatus == "paid" {
			return peopleerrors.ErrInvalidInput
		}
		if err := tx.Raw(`
			INSERT INTO payments (
				id,
				academy_id,
				charge_id,
				athlete_id,
				amount,
				currency,
				method,
				reference,
				status,
				paid_at,
				proof_file_name,
				proof_file_path,
				proof_mime_type,
				proof_file_size,
				registered_by
			)
			SELECT ?, ?, id, athlete_id, ?, ?, ?, ?, 'paid', ?, ?, ?, ?, ?, ?
			FROM membership_charges
			WHERE id = ? AND academy_id = ? AND athlete_id = ?
			RETURNING id
		`, uid.New(), academyID, in.Amount, currency, method, in.Reference, paidAt, in.ProofFileName, in.ProofFilePath, in.ProofMimeType, in.ProofFileSize, in.RegisteredBy, chargeID, academyID, in.AthleteID).
			Scan(&paymentID).Error; err != nil {
			return err
		}
		if paymentID == "" {
			return peopleerrors.ErrUserNotFound
		}
		return tx.Exec(`
			UPDATE membership_charges
			SET status = 'paid', paid_at = ?, updated_at = NOW()
			WHERE id = ? AND academy_id = ?
		`, paidAt, chargeID, academyID).Error
	})
	if err != nil {
		return nil, err
	}

	payments, err := r.listPaymentItems(ctx, academyID, &paymentID)
	if err != nil || len(payments) == 0 {
		return nil, err
	}
	return &payments[0], nil
}

func (r *Repository) ensurePaymentCharge(tx *gorm.DB, academyID string, in ports.RegisterPaymentInput) (string, error) {
	referenceMonth, err := parseMembershipReferenceMonth(in.ReferenceMonth)
	if err != nil {
		return "", peopleerrors.ErrInvalidInput
	}

	type membershipRow struct {
		MembershipID string
		AthleteID    string
		PlanName     sql.NullString
		Amount       int
		Currency     sql.NullString
	}
	var membership membershipRow
	if err := tx.Raw(`
		SELECT
			am.id AS membership_id,
			am.athlete_id,
			mp.name AS plan_name,
			mp.amount,
			mp.currency
		FROM athlete_memberships am
		JOIN membership_plans mp ON mp.id = am.plan_id
		WHERE am.academy_id = ?
			AND am.athlete_id = ?
			AND am.status = 'active'
		ORDER BY am.created_at DESC
		LIMIT 1
	`, academyID, in.AthleteID).Scan(&membership).Error; err != nil {
		return "", err
	}
	if membership.MembershipID == "" {
		return "", peopleerrors.ErrUserNotFound
	}

	if strings.TrimSpace(in.PlanID) != "" {
		var plan struct {
			Name     sql.NullString
			Amount   int
			Currency sql.NullString
		}
		if err := tx.Raw(`
			SELECT name, amount, currency
			FROM membership_plans
			WHERE id = ? AND academy_id = ? AND is_active = TRUE
			LIMIT 1
		`, in.PlanID, academyID).Scan(&plan).Error; err != nil {
			return "", err
		}
		if plan.Amount <= 0 && !plan.Name.Valid {
			return "", peopleerrors.ErrPlanNotFound
		}
		membership.PlanName = plan.Name
		membership.Amount = plan.Amount
		membership.Currency = plan.Currency
	}

	amount := membership.Amount
	if amount <= 0 {
		amount = in.Amount
	}
	currency := stringValue(nullStringPtr(membership.Currency))
	if currency == "" {
		currency = "AOA"
	}
	dueDate := dueDateForMonth(referenceMonth)
	status := membershipStatusForDueDate("due_soon", dueDate)

	var chargeID string
	err = tx.Raw(`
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
		ON CONFLICT (athlete_id, reference_month, charge_type)
		DO UPDATE SET updated_at = membership_charges.updated_at
		RETURNING id
	`, uid.New(), academyID, membership.AthleteID, membership.MembershipID, referenceMonth.Format("2006-01-02"), amount, currency, status, dueDate.Format("2006-01-02"), stringValue(nullStringPtr(membership.PlanName))).
		Scan(&chargeID).Error
	if err != nil {
		return "", err
	}
	if chargeID == "" {
		return "", peopleerrors.ErrUserNotFound
	}
	return chargeID, nil
}

func (r *Repository) GetPaymentProof(ctx context.Context, academyID, paymentID string) (*ports.PaymentProofItem, error) {
	type row struct {
		ID            string
		ProofFileName sql.NullString
		ProofFilePath sql.NullString
		ProofMimeType sql.NullString
		ProofFileSize sql.NullInt64
	}
	var item row
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			id,
			proof_file_name,
			proof_file_path,
			proof_mime_type,
			proof_file_size
		FROM payments
		WHERE academy_id = ? AND id = ?
		LIMIT 1
	`, academyID, paymentID).Scan(&item).Error; err != nil {
		return nil, err
	}
	if item.ID == "" || !item.ProofFilePath.Valid || item.ProofFilePath.String == "" {
		return nil, peopleerrors.ErrUserNotFound
	}
	return &ports.PaymentProofItem{
		PaymentID: item.ID,
		FileName:  stringValue(nullStringPtr(item.ProofFileName)),
		FilePath:  item.ProofFilePath.String,
		MimeType:  stringValue(nullStringPtr(item.ProofMimeType)),
		FileSize:  item.ProofFileSize.Int64,
	}, nil
}

func (r *Repository) ListGraduations(ctx context.Context, academyID string) ([]ports.GraduationItem, error) {
	var rows []ports.GraduationItem
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			id,
			athlete_id,
			belt,
			degree,
			award_type,
			professor_name_snapshot AS professor_name,
			academy_name_snapshot AS academy_name,
			awarded_at::text AS awarded_at,
			notes
		FROM graduation_records
		WHERE academy_id = ?
		ORDER BY awarded_at DESC, created_at DESC
	`, academyID).Scan(&rows).Error
	return rows, err
}

func (r *Repository) CreateGraduation(ctx context.Context, academyID string, in ports.CreateGraduationInput) (*ports.GraduationItem, error) {
	awardedAt := normalizeDate(in.AwardedAt)
	degree := in.Degree
	if in.AwardType == "faixa" {
		degree = 0
	}
	academyName := in.AcademyName
	if strings.TrimSpace(academyName) == "" {
		var academy struct{ Name string }
		_ = r.db.WithContext(ctx).Raw("SELECT name FROM academies WHERE id = ?", academyID).Scan(&academy).Error
		academyName = academy.Name
	}
	var id string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`
			INSERT INTO graduation_records (
				id,
				academy_id,
				athlete_id,
				award_type,
				belt,
				degree,
				professor_name_snapshot,
				academy_name_snapshot,
				awarded_at,
				notes
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			RETURNING id
		`, uid.New(), academyID, in.AthleteID, in.AwardType, in.Belt, degree, in.ProfessorName, academyName, awardedAt, in.Notes).
			Scan(&id).Error; err != nil {
			return err
		}

		result := tx.Exec(`
			UPDATE athletes
			SET belt = ?, degree = ?, updated_at = NOW()
			WHERE id = ? AND academy_id = ?
		`, in.Belt, degree, in.AthleteID, academyID)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return peopleerrors.ErrUserNotFound
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	items, err := r.ListGraduations(ctx, academyID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			return &items[i], nil
		}
	}
	return nil, peopleerrors.ErrUserNotFound
}

func normalizeDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Now().Format("2006-01-02")
	}
	if parsed, err := time.Parse("2006-01-02", value); err == nil {
		return parsed.Format("2006-01-02")
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.Format("2006-01-02")
	}
	if len(value) >= len("2006-01-02") {
		return value[:len("2006-01-02")]
	}
	return value
}

func (r *Repository) ListCommunications(ctx context.Context, academyID string) ([]ports.CommunicationItem, error) {
	type row struct {
		ID          string
		Title       string
		Summary     sql.NullString
		Channel     string
		Audience    string
		Status      string
		ScheduledAt sql.NullTime
		SentAt      sql.NullTime
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			id,
			title,
			summary,
			channel,
			audience_type AS audience,
			status,
			scheduled_at,
			sent_at
		FROM communications
		WHERE academy_id = ?
		ORDER BY created_at DESC
	`, academyID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]ports.CommunicationItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, ports.CommunicationItem{
			ID:           row.ID,
			Title:        row.Title,
			Summary:      stringValue(nullStringPtr(row.Summary)),
			Channel:      row.Channel,
			Audience:     row.Audience,
			Status:       communicationStatus(row.Status),
			TemplateName: "Mensagem padrão",
			ScheduledAt:  timeStringPtr(row.ScheduledAt),
			SentAt:       timeStringPtr(row.SentAt),
		})
	}
	return out, nil
}

func (r *Repository) CreateCommunication(ctx context.Context, academyID string, in ports.CreateCommunicationInput) (*ports.CommunicationItem, error) {
	status := communicationStatus(in.Status)
	audience := audienceType(in.Audience)
	body := in.Summary
	if strings.TrimSpace(body) == "" {
		body = in.Title
	}
	var scheduledAt any
	if in.ScheduledAt != nil && strings.TrimSpace(*in.ScheduledAt) != "" {
		scheduledAt = *in.ScheduledAt
	}
	var sentAt any
	if status == "sent" {
		sentAt = time.Now()
	}
	var id string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`
			INSERT INTO communications (
				id,
				academy_id,
				title,
				summary,
				body,
				channel,
				audience_type,
				status,
				scheduled_at,
				sent_at,
				created_by
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			RETURNING id
		`, uid.New(), academyID, in.Title, in.Summary, body, in.Channel, audience, status, scheduledAt, sentAt, in.CreatedBy).Scan(&id).Error; err != nil {
			return err
		}
		return createCommunicationRecipients(tx, academyID, id, audience, status)
	})
	if err != nil {
		return nil, err
	}
	items, err := r.ListCommunications(ctx, academyID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			return &items[i], nil
		}
	}
	return nil, peopleerrors.ErrUserNotFound
}

func createCommunicationRecipients(tx *gorm.DB, academyID, communicationID, audience, status string) error {
	if communicationID == "" || audience == "custom" || status == "draft" || status == "cancelled" {
		return nil
	}
	recipientStatus := "queued"
	if status == "sent" {
		recipientStatus = "sent"
	}
	sentAtExpr := "NULL"
	if status == "sent" {
		sentAtExpr = "NOW()"
	}
	if audience == "all" {
		return tx.Exec(`
			INSERT INTO communication_recipients (id, communication_id, athlete_id, user_id, status, sent_at)
			SELECT md5(? || ':' || user_id), ?, NULL, user_id, ?, `+sentAtExpr+`
			FROM (
				SELECT athletes.user_id
				FROM athletes
				JOIN users ON users.id = athletes.user_id
				WHERE athletes.academy_id = ?
					AND athletes.status = 'active'
					AND users.status = 'active'
				UNION
				SELECT instructors.user_id
				FROM instructors
				JOIN users ON users.id = instructors.user_id
				WHERE instructors.academy_id = ?
					AND instructors.status = 'active'
					AND users.status = 'active'
				UNION
				SELECT academy_staff.user_id
				FROM academy_staff
				JOIN users ON users.id = academy_staff.user_id
				WHERE academy_staff.academy_id = ?
					AND academy_staff.status = 'active'
					AND users.status = 'active'
			) recipients
			ON CONFLICT DO NOTHING
		`, communicationID, communicationID, recipientStatus, academyID, academyID, academyID).Error
	}
	return tx.Exec(`
		INSERT INTO communication_recipients (id, communication_id, athlete_id, user_id, status, sent_at)
		SELECT md5(? || ':' || athletes.id), ?, athletes.id, athletes.user_id, ?, `+sentAtExpr+`
		FROM athletes
		JOIN users ON users.id = athletes.user_id
		WHERE athletes.academy_id = ?
			AND athletes.status = 'active'
			AND users.status = 'active'
		ON CONFLICT DO NOTHING
	`, communicationID, communicationID, recipientStatus, academyID).Error
}

func (r *Repository) ListReportMetrics(ctx context.Context, academyID string) ([]ports.ReportMetricItem, error) {
	type counts struct {
		ActiveAthletes    int
		Instructors       int
		Events            int
		Overdue           int
		Revenue           int
		Graduations       int
		MembershipCharges int
		Payments          int
		Communications    int
	}
	var c counts
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT COUNT(*) FROM athletes WHERE academy_id = ? AND status = 'active') AS active_athletes,
			(SELECT COUNT(*) FROM instructors WHERE academy_id = ? AND status = 'active') AS instructors,
			(SELECT COUNT(*) FROM agenda_events WHERE academy_id = ? AND deleted_at IS NULL) AS events,
			(SELECT COUNT(*) FROM membership_charges WHERE academy_id = ? AND status = 'overdue') AS overdue,
			COALESCE((SELECT SUM(amount) FROM payments WHERE academy_id = ? AND status = 'paid'), 0) AS revenue,
			(SELECT COUNT(*) FROM graduation_records WHERE academy_id = ?) AS graduations,
			(SELECT COUNT(*) FROM membership_charges WHERE academy_id = ?) AS membership_charges,
			(SELECT COUNT(*) FROM payments WHERE academy_id = ?) AS payments,
			(SELECT COUNT(*) FROM communications WHERE academy_id = ? AND status != 'cancelled') AS communications
	`, academyID, academyID, academyID, academyID, academyID, academyID, academyID, academyID, academyID).Scan(&c).Error; err != nil {
		return nil, err
	}

	revenueSeries, err := r.monthlyReportSeries(ctx, academyID, `
		SELECT date_trunc('month', paid_at)::date AS month, COALESCE(SUM(amount), 0)::int AS value
		FROM payments
		WHERE academy_id = ? AND status = 'paid' AND paid_at >= ?
		GROUP BY 1
	`)
	if err != nil {
		return nil, err
	}
	eventsSeries, err := r.monthlyReportSeries(ctx, academyID, `
		SELECT date_trunc('month', starts_at)::date AS month, COUNT(*)::int AS value
		FROM agenda_events
		WHERE academy_id = ? AND deleted_at IS NULL AND starts_at >= ?
		GROUP BY 1
	`)
	if err != nil {
		return nil, err
	}
	graduationSeries, err := r.monthlyReportSeries(ctx, academyID, `
		SELECT date_trunc('month', awarded_at)::date AS month, COUNT(*)::int AS value
		FROM graduation_records
		WHERE academy_id = ? AND awarded_at >= ?
		GROUP BY 1
	`)
	if err != nil {
		return nil, err
	}
	paymentSeries, err := r.monthlyReportSeries(ctx, academyID, `
		SELECT date_trunc('month', created_at)::date AS month, COUNT(*)::int AS value
		FROM payments
		WHERE academy_id = ? AND created_at >= ?
		GROUP BY 1
	`)
	if err != nil {
		return nil, err
	}
	chargeSeries, err := r.monthlyReportSeries(ctx, academyID, `
		SELECT date_trunc('month', reference_month)::date AS month, COUNT(*)::int AS value
		FROM membership_charges
		WHERE academy_id = ? AND reference_month >= ?
		GROUP BY 1
	`)
	if err != nil {
		return nil, err
	}
	communicationSeries, err := r.monthlyReportSeries(ctx, academyID, `
		SELECT date_trunc('month', created_at)::date AS month, COUNT(*)::int AS value
		FROM communications
		WHERE academy_id = ? AND status != 'cancelled' AND created_at >= ?
		GROUP BY 1
	`)
	if err != nil {
		return nil, err
	}

	return []ports.ReportMetricItem{
		{ID: "active-athletes", Title: "Atletas ativos", Description: "Atletas ativos na academia", Value: c.ActiveAthletes, Unit: "count", Trend: 0, Series: []ports.ReportSeriesPoint{{Label: "Atual", Value: c.ActiveAthletes}}},
		{ID: "instructors", Title: "Professores ativos", Description: "Professores ativos na academia", Value: c.Instructors, Unit: "count", Trend: 0, Series: []ports.ReportSeriesPoint{{Label: "Atual", Value: c.Instructors}}},
		{ID: "events", Title: "Eventos", Description: "Eventos criados na agenda", Value: c.Events, Unit: "count", Trend: reportTrend(eventsSeries), Series: eventsSeries},
		{ID: "overdue", Title: "Mensalidades em atraso", Description: "Cobranças vencidas", Value: c.Overdue, Unit: "count", Trend: 0, Series: []ports.ReportSeriesPoint{{Label: "Atual", Value: c.Overdue}}},
		{ID: "revenue", Title: "Receita recebida", Description: "Pagamentos registados", Value: c.Revenue, Unit: "currency", Trend: reportTrend(revenueSeries), Series: revenueSeries},
		{ID: "graduations", Title: "Graduações", Description: "Graduações emitidas", Value: c.Graduations, Unit: "count", Trend: reportTrend(graduationSeries), Series: graduationSeries},
		{ID: "membership-charges", Title: "Cobranças", Description: "Cobranças de mensalidade", Value: c.MembershipCharges, Unit: "count", Trend: reportTrend(chargeSeries), Series: chargeSeries},
		{ID: "payments", Title: "Pagamentos", Description: "Pagamentos registados", Value: c.Payments, Unit: "count", Trend: reportTrend(paymentSeries), Series: paymentSeries},
		{ID: "communications", Title: "Comunicados", Description: "Comunicados criados", Value: c.Communications, Unit: "count", Trend: reportTrend(communicationSeries), Series: communicationSeries},
	}, nil
}

func (r *Repository) monthlyReportSeries(ctx context.Context, academyID, query string) ([]ports.ReportSeriesPoint, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month()-5, 1, 0, 0, 0, 0, now.Location())
	type row struct {
		Month time.Time
		Value int
	}
	var rows []row
	if err := r.db.WithContext(ctx).Raw(query, academyID, start).Scan(&rows).Error; err != nil {
		return nil, err
	}
	values := make(map[string]int, len(rows))
	for _, item := range rows {
		values[item.Month.Format("2006-01")] = item.Value
	}
	out := make([]ports.ReportSeriesPoint, 0, 6)
	for i := 0; i < 6; i++ {
		month := start.AddDate(0, i, 0)
		key := month.Format("2006-01")
		out = append(out, ports.ReportSeriesPoint{
			Label: key,
			Value: values[key],
		})
	}
	return out, nil
}

func reportTrend(series []ports.ReportSeriesPoint) int {
	if len(series) < 2 {
		return 0
	}
	current := series[len(series)-1].Value
	previous := series[len(series)-2].Value
	if previous == 0 {
		if current > 0 {
			return 100
		}
		return 0
	}
	return int(float64(current-previous) / float64(previous) * 100)
}

func (r *Repository) FindAthleteProfileByUser(ctx context.Context, userID string) (*ports.AthleteProfile, error) {
	type profileRow struct {
		ID                      string
		AcademyID               string
		AcademyName             string
		Name                    string
		Status                  string
		Badge                   string
		Belt                    string
		Degree                  int
		WeightKg                sql.NullFloat64
		HeightCM                sql.NullInt64
		JoinedAt                time.Time
		Phone                   sql.NullString
		Email                   sql.NullString
		BirthDate               sql.NullString
		MembershipStatus        sql.NullString
		LocationName            sql.NullString
		LocationAddress         sql.NullString
		LocationLatitude        sql.NullFloat64
		LocationLongitude       sql.NullFloat64
		LocationRadiusMeters    sql.NullInt64
		ResponsibleInstructorID sql.NullString
	}

	var row profileRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			a.id,
			a.academy_id,
			ac.name AS academy_name,
			a.name,
			a.status,
			a.badge,
			COALESCE(gr.belt, a.belt) AS belt,
			COALESCE(gr.degree, a.degree) AS degree,
			a.weight_kg,
			a.height_cm,
			a.joined_at,
			a.phone,
			a.email,
			a.birth_date::text AS birth_date,
			COALESCE(ch.status, 'paid') AS membership_status,
			l.name AS location_name,
			l.address AS location_address,
			l.latitude AS location_latitude,
			l.longitude AS location_longitude,
			l.attendance_radius_meters AS location_radius_meters,
			a.responsible_instructor_id
		FROM athletes a
		JOIN academies ac ON ac.id = a.academy_id
		JOIN users u ON u.id = a.user_id
		LEFT JOIN locations l ON l.id = a.primary_location_id
		LEFT JOIN LATERAL (
			SELECT status
			FROM membership_charges
			WHERE athlete_id = a.id
			ORDER BY due_date DESC, created_at DESC
			LIMIT 1
		) ch ON TRUE
		LEFT JOIN LATERAL (
			SELECT belt, degree
			FROM graduation_records
			WHERE athlete_id = a.id
			ORDER BY awarded_at DESC, created_at DESC
			LIMIT 1
		) gr ON TRUE
		WHERE a.user_id = ?
			AND a.status = 'active'
			AND u.status = 'active'
		LIMIT 1
	`, userID).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == "" {
		return nil, nil
	}

	type gradRow struct {
		ID            string
		Belt          string
		Degree        int
		AwardType     string
		ProfessorName string
		AcademyName   string
		AwardedAt     string
		Notes         sql.NullString
	}
	var gradRows []gradRow
	_ = r.db.WithContext(ctx).Raw(`
		SELECT
			id,
			belt,
			degree,
			award_type,
			professor_name_snapshot AS professor_name,
			academy_name_snapshot AS academy_name,
			awarded_at::text AS awarded_at,
			notes
		FROM graduation_records
		WHERE athlete_id = ?
		ORDER BY awarded_at DESC, created_at DESC
	`, row.ID).Scan(&gradRows).Error

	graduations := make([]ports.AthleteGraduationItem, 0, len(gradRows))
	for _, g := range gradRows {
		item := ports.AthleteGraduationItem{
			ID:            g.ID,
			Belt:          g.Belt,
			Degree:        g.Degree,
			AwardType:     g.AwardType,
			ProfessorName: g.ProfessorName,
			AcademyName:   g.AcademyName,
			AwardedAt:     g.AwardedAt,
		}
		if g.Notes.Valid {
			item.Notes = &g.Notes.String
		}
		graduations = append(graduations, item)
	}

	radius := intPtr(row.LocationRadiusMeters)
	return &ports.AthleteProfile{
		ID:                      row.ID,
		AcademyID:               row.AcademyID,
		AcademyName:             row.AcademyName,
		Name:                    row.Name,
		Status:                  row.Status,
		Badge:                   row.Badge,
		Belt:                    row.Belt,
		Degree:                  row.Degree,
		WeightKg:                floatPtr(row.WeightKg),
		HeightCM:                intPtr(row.HeightCM),
		JoinedAt:                row.JoinedAt.Format(time.RFC3339),
		Phone:                   nullStringPtr(row.Phone),
		Email:                   nullStringPtr(row.Email),
		BirthDate:               nullStringPtr(row.BirthDate),
		MembershipStatus:        nullStringPtr(row.MembershipStatus),
		LocationName:            nullStringPtr(row.LocationName),
		LocationAddress:         nullStringPtr(row.LocationAddress),
		LocationLatitude:        floatPtr(row.LocationLatitude),
		LocationLongitude:       floatPtr(row.LocationLongitude),
		LocationRadiusMeters:    radius,
		ResponsibleInstructorID: nullStringPtr(row.ResponsibleInstructorID),
		Graduations:             graduations,
	}, nil
}

func (r *Repository) FindInstructorProfileByUser(ctx context.Context, userID string) (*ports.InstructorProfile, error) {
	type row struct {
		ID          string
		AcademyID   string
		AcademyName string
		Name        string
		Belt        string
		Degree      int
		Email       sql.NullString
		Phone       sql.NullString
		JoinedAt    time.Time
		LocationIDs sql.NullString
	}

	var r2 row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			i.id,
			i.academy_id,
			ac.name AS academy_name,
			i.name,
			i.belt,
			i.degree,
			u.email,
			i.phone,
			i.created_at AS joined_at,
			COALESCE(string_agg(DISTINCT il.location_id::text, ','), '') AS location_ids
		FROM instructors i
		JOIN academies ac ON ac.id = i.academy_id
		JOIN users u ON u.id = i.user_id
		LEFT JOIN instructor_locations il ON il.instructor_id = i.id
		WHERE i.user_id = ?
			AND i.status = 'active'
			AND u.status = 'active'
		GROUP BY i.id, ac.name, u.email
		LIMIT 1
	`, userID).Scan(&r2).Error
	if err != nil {
		return nil, err
	}
	if r2.ID == "" {
		return nil, nil
	}

	return &ports.InstructorProfile{
		ID:          r2.ID,
		AcademyID:   r2.AcademyID,
		AcademyName: r2.AcademyName,
		Name:        r2.Name,
		Belt:        r2.Belt,
		Degree:      r2.Degree,
		Email:       nullStringPtr(r2.Email),
		Phone:       nullStringPtr(r2.Phone),
		JoinedAt:    r2.JoinedAt.Format(time.RFC3339),
		LocationIDs: parseIDList(r2.LocationIDs.String),
	}, nil
}

func (r *Repository) ListAthleteMembershipCharges(ctx context.Context, userID string) ([]ports.PaymentItem, []ports.MembershipItem, error) {
	var athlete struct {
		ID        string
		AcademyID string
	}
	if err := r.db.WithContext(ctx).Raw(`
		SELECT athletes.id, athletes.academy_id
		FROM athletes
		INNER JOIN users ON users.id = athletes.user_id
		WHERE athletes.user_id = ?
			AND athletes.status = 'active'
			AND users.status = 'active'
		LIMIT 1
	`, userID).Scan(&athlete).Error; err != nil {
		return nil, nil, err
	}
	if athlete.ID == "" {
		return []ports.PaymentItem{}, []ports.MembershipItem{}, nil
	}
	if err := r.ensureCurrentMembershipCharges(ctx, athlete.AcademyID, &athlete.ID); err != nil {
		return nil, nil, err
	}
	payments, err := r.listPaymentItems(ctx, athlete.AcademyID, nil, athlete.ID)
	if err != nil {
		return nil, nil, err
	}
	memberships, err := r.listMembershipItems(ctx, athlete.AcademyID, &athlete.ID)
	if err != nil {
		return nil, nil, err
	}
	return payments, memberships, nil
}

func (r *Repository) ensureCurrentMembershipCharges(ctx context.Context, academyID string, athleteID *string) error {
	type row struct {
		MembershipID string
		AthleteID    string
		PlanName     string
		Amount       int
		Currency     string
	}

	now := time.Now()
	referenceMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	query := `
		SELECT
			am.id AS membership_id,
			am.athlete_id,
			mp.name AS plan_name,
			mp.amount,
			mp.currency
		FROM athlete_memberships am
		JOIN membership_plans mp ON mp.id = am.plan_id
		WHERE am.academy_id = ?
			AND am.status = 'active'
			AND mp.is_active = TRUE
			AND NOT EXISTS (
				SELECT 1
				FROM membership_charges ch
				WHERE ch.membership_id = am.id
					AND ch.reference_month = ?
					AND ch.charge_type = 'monthly'
			)
	`
	args := []any{academyID, referenceMonth.Format("2006-01-02")}
	if athleteID != nil {
		query += " AND am.athlete_id = ?"
		args = append(args, *athleteID)
	}

	var rows []row
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return err
	}
	for _, item := range rows {
		dueDate := dueDateForMonth(referenceMonth)
		status := membershipStatusForDueDate("due_soon", dueDate)
		if err := r.db.WithContext(ctx).Exec(`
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
		`, uid.New(), academyID, item.AthleteID, item.MembershipID, referenceMonth.Format("2006-01-02"), item.Amount, item.Currency, status, dueDate.Format("2006-01-02"), item.PlanName).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) listMembershipItems(ctx context.Context, academyID string, athleteID *string) ([]ports.MembershipItem, error) {
	type row struct {
		ID            string
		AthleteID     string
		ChargeType    string
		PlanName      sql.NullString
		Amount        int
		Currency      string
		Status        string
		DueDate       time.Time
		PaidAt        sql.NullTime
		LastPaymentAt sql.NullTime
	}
	var rows []row
	query := `
		SELECT
			ch.id,
			ch.athlete_id,
			ch.charge_type,
			CASE
				WHEN ch.charge_type = 'enrollment' THEN COALESCE(ch.description, 'Matrícula')
				ELSE COALESCE(mp.name, ch.description, 'Mensalidade')
			END AS plan_name,
			ch.amount,
			ch.currency,
			ch.status,
			ch.due_date,
			ch.paid_at,
			(
				SELECT paid_at
				FROM payments p
				WHERE p.charge_id = ch.id AND p.status = 'paid'
				ORDER BY paid_at DESC NULLS LAST, created_at DESC
				LIMIT 1
			) AS last_payment_at
		FROM membership_charges ch
		LEFT JOIN athlete_memberships am ON am.id = ch.membership_id
		LEFT JOIN membership_plans mp ON mp.id = am.plan_id
		WHERE ch.academy_id = ?
	`
	args := []any{academyID}
	if athleteID != nil {
		query += " AND ch.athlete_id = ?"
		args = append(args, *athleteID)
	}
	query += " ORDER BY ch.due_date DESC, ch.created_at DESC"
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ports.MembershipItem, 0, len(rows))
	for _, row := range rows {
		lastPayment := timeStringPtr(row.LastPaymentAt)
		if lastPayment == nil {
			lastPayment = timeStringPtr(row.PaidAt)
		}
		status := membershipStatusForDueDate(row.Status, row.DueDate)
		outstanding := 0
		if status != "paid" {
			outstanding = row.Amount + lateFeeForDueDate(row.DueDate)
		}
		out = append(out, ports.MembershipItem{
			ID:                row.ID,
			AthleteID:         row.AthleteID,
			ChargeType:        row.ChargeType,
			PlanName:          stringValue(nullStringPtr(row.PlanName)),
			Amount:            row.Amount,
			Currency:          row.Currency,
			Status:            status,
			DueDate:           row.DueDate.Format("2006-01-02"),
			NextDueDate:       row.DueDate.Format("2006-01-02"),
			LastPaymentAt:     lastPayment,
			OutstandingAmount: outstanding,
		})
	}
	return out, nil
}

func (r *Repository) listPaymentItems(ctx context.Context, academyID string, paymentID *string, athleteIDs ...string) ([]ports.PaymentItem, error) {
	type row struct {
		ID            string
		AthleteID     string
		MembershipID  string
		Amount        int
		Currency      string
		Method        string
		Reference     sql.NullString
		PaidAt        sql.NullTime
		CreatedAt     time.Time
		Status        string
		ProofFileName sql.NullString
		ProofFilePath sql.NullString
		ProofMimeType sql.NullString
		ProofFileSize sql.NullInt64
	}
	var rows []row
	query := `
		SELECT
			id,
			athlete_id,
			charge_id AS membership_id,
			amount,
			currency,
			method,
			reference,
			paid_at,
			created_at,
			status,
			proof_file_name,
			proof_file_path,
			proof_mime_type,
			proof_file_size
		FROM payments
		WHERE academy_id = ?
	`
	args := []any{academyID}
	if paymentID != nil {
		query += " AND id = ?"
		args = append(args, *paymentID)
	}
	if len(athleteIDs) > 0 {
		query += " AND athlete_id = ?"
		args = append(args, athleteIDs[0])
	}
	query += " ORDER BY paid_at DESC NULLS LAST, created_at DESC"
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ports.PaymentItem, 0, len(rows))
	for _, row := range rows {
		paidAt := row.CreatedAt.Format(time.RFC3339)
		if row.PaidAt.Valid {
			paidAt = row.PaidAt.Time.Format(time.RFC3339)
		}
		out = append(out, ports.PaymentItem{
			ID:            row.ID,
			AthleteID:     row.AthleteID,
			MembershipID:  row.MembershipID,
			Amount:        row.Amount,
			Currency:      row.Currency,
			Method:        webPaymentMethod(row.Method),
			Reference:     stringValue(nullStringPtr(row.Reference)),
			PaidAt:        paidAt,
			Status:        paymentStatus(row.Status),
			ProofFileName: stringValue(nullStringPtr(row.ProofFileName)),
			ProofFilePath: stringValue(nullStringPtr(row.ProofFilePath)),
			ProofMimeType: stringValue(nullStringPtr(row.ProofMimeType)),
			ProofFileSize: row.ProofFileSize.Int64,
		})
	}
	return out, nil
}

func nullStringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func nullTimePtr(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func timeStringPtr(value sql.NullTime) *string {
	if !value.Valid {
		return nil
	}
	formatted := value.Time.Format(time.RFC3339)
	return &formatted
}

func intPtr(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	v := int(value.Int64)
	return &v
}

func nullFloat64Ptr(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	return &value.Float64
}

func nullInt64ToIntPtr(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	v := int(value.Int64)
	return &v
}

func floatPtr(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	return &value.Float64
}

func parseIDList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func membershipStatus(status string) string {
	switch status {
	case "paid", "due_soon", "overdue":
		return status
	default:
		return "paid"
	}
}

func membershipStatusForDueDate(status string, dueDate time.Time) string {
	status = membershipStatus(status)
	if status == "paid" {
		return status
	}
	today := time.Now().Truncate(24 * time.Hour)
	due := dueDate.Truncate(24 * time.Hour)
	if due.Before(today) {
		return "overdue"
	}
	return "due_soon"
}

func dueDateForMonth(referenceMonth time.Time) time.Time {
	billingDay := membershipDueDay
	lastDay := time.Date(referenceMonth.Year(), referenceMonth.Month()+1, 0, 0, 0, 0, 0, referenceMonth.Location()).Day()
	if billingDay > lastDay {
		billingDay = lastDay
	}
	return time.Date(referenceMonth.Year(), referenceMonth.Month(), billingDay, 0, 0, 0, 0, referenceMonth.Location())
}

func parseMembershipReferenceMonth(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, gorm.ErrRecordNotFound
	}
	var parsed time.Time
	var err error
	if len(value) == len("2006-01") {
		parsed, err = time.Parse("2006-01", value)
	} else if len(value) >= len("2006-01-02") {
		parsed, err = time.Parse("2006-01-02", value[:len("2006-01-02")])
	} else {
		parsed, err = time.Parse(time.RFC3339, value)
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, parsed.Location()), nil
}

func lateFeeForDueDate(dueDate time.Time) int {
	today := time.Now().Truncate(24 * time.Hour)
	due := dueDate.Truncate(24 * time.Hour)
	if !today.After(due) {
		return 0
	}
	daysLate := int(today.Sub(due).Hours() / 24)
	weeksLate := (daysLate + 6) / 7
	return weeksLate * membershipWeeklyLateFee
}

func paymentStatus(status string) string {
	switch status {
	case "paid", "scheduled", "failed":
		return status
	default:
		return "paid"
	}
}

func webPaymentMethod(method string) string {
	switch method {
	case "bank_transfer":
		return "Transferência"
	case "cash":
		return "Numerário"
	case "tpa":
		return "TPA"
	case "reference":
		return "Referência"
	default:
		return method
	}
}

func apiPaymentMethod(method string) string {
	switch method {
	case "Transferência":
		return "bank_transfer"
	case "Numerário":
		return "cash"
	case "TPA":
		return "tpa"
	case "Referência":
		return "reference"
	default:
		return method
	}
}

func isValidPaymentMethod(method string) bool {
	switch strings.TrimSpace(method) {
	case "bank_transfer", "cash", "tpa", "reference":
		return true
	default:
		return false
	}
}

func communicationStatus(status string) string {
	switch status {
	case "sent", "scheduled", "draft":
		return status
	default:
		return "draft"
	}
}

func audienceType(audience string) string {
	switch audience {
	case "all", "location", "belt", "membership_status", "custom":
		return audience
	default:
		return "custom"
	}
}

func (r *Repository) SaveAthleteDocuments(ctx context.Context, academyID, athleteID string, docs []ports.AthleteDocumentInput) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists int64
		if err := tx.Table("athletes").
			Where("id = ? AND academy_id = ?", athleteID, academyID).
			Count(&exists).Error; err != nil {
			return err
		}
		if exists == 0 {
			return peopleerrors.ErrUserNotFound
		}
		for _, doc := range docs {
			if strings.TrimSpace(doc.DocType) == "" || strings.TrimSpace(doc.FilePath) == "" {
				return peopleerrors.ErrInvalidInput
			}
			if err := tx.Exec(`
				INSERT INTO athlete_documents (id, academy_id, athlete_id, doc_type, file_name, file_path, mime_type, file_size)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			`, uid.New(), academyID, athleteID, doc.DocType, doc.FileName, doc.FilePath, doc.MimeType, doc.FileSize).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
