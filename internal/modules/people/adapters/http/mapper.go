package people

import (
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/ports"
)

func toAthletesPayload(items []ports.AthleteListItem) []athletePayload {
	out := make([]athletePayload, 0, len(items))
	for _, item := range items {
		out = append(out, athletePayload{
			ID:                      item.ID,
			UserID:                  item.UserID,
			Name:                    item.Name,
			Code:                    item.Code,
			Status:                  item.Status,
			Belt:                    item.Belt,
			Degree:                  item.Degree,
			BirthDate:               stringValue(item.BirthDate),
			JoinedAt:                item.JoinedAt,
			Email:                   stringValue(item.Email),
			Phone:                   stringValue(item.Phone),
			GuardianName:            item.GuardianName,
			NationalIDNumber:        item.NationalIDNumber,
			Address:                 stringValue(item.Address),
			WeightKg:                item.WeightKg,
			HeightCm:                item.HeightCm,
			ResponsibleInstructorID: stringValue(item.ResponsibleInstructorID),
			LocationID:              stringValue(item.PrimaryLocationID),
			MembershipStatus:        membershipStatusValue(item.MembershipStatus),
			MonthlyFee:              intValue(item.MonthlyFee),
			AttendanceRate30d:       0,
			Absences30d:             0,
			Notes:                   []string{},
			Tags:                    []string{},
		})
	}
	return out
}

func toInstructorsPayload(items []ports.InstructorListItem) []instructorPayload {
	out := make([]instructorPayload, 0, len(items))
	for _, item := range items {
		out = append(out, instructorPayload{
			ID:               item.ID,
			UserID:           stringValue(item.UserID),
			Name:             item.Name,
			Email:            stringValue(item.Email),
			Phone:            stringValue(item.Phone),
			BirthDate:        stringValue(item.BirthDate),
			NationalIDNumber: stringValue(item.NationalIDNumber),
			Address:          stringValue(item.Address),
			Status:           item.Status,
			Belt:             item.Belt,
			Degree:           item.Degree,
			Specialties:      []string{},
			LocationIDs:      stringsValue(item.LocationIDs),
			AssignedEventIDs: stringsValue(item.AssignedEventIDs),
			AthleteIDs:       stringsValue(item.AthleteIDs),
		})
	}
	return out
}

func toStaffPayload(items []ports.StaffListItem) []staffPayload {
	out := make([]staffPayload, 0, len(items))
	for _, item := range items {
		out = append(out, staffPayload{
			ID:        item.ID,
			UserID:    item.UserID,
			Name:      item.Name,
			Role:      item.Role,
			Email:     item.Email,
			Phone:     item.Phone,
			Status:    item.Status,
			CreatedAt: item.CreatedAt,
		})
	}
	return out
}

func toPlansPayload(items []ports.MembershipPlanItem) []membershipPlanPayload {
	out := make([]membershipPlanPayload, 0, len(items))
	for _, item := range items {
		out = append(out, membershipPlanPayload{
			ID:         item.ID,
			Name:       item.Name,
			Amount:     item.Amount,
			Currency:   item.Currency,
			BillingDay: item.BillingDay,
		})
	}
	return out
}

func toBillingOverviewPayload(overview ports.BillingOverview) billingOverviewPayload {
	return billingOverviewPayload{
		Memberships: toMembershipsPayload(overview.Memberships),
		Payments:    toPaymentsPayload(overview.Payments),
		Athletes:    toAthletesPayload(overview.Athletes),
	}
}

func toMembershipsPayload(items []ports.MembershipItem) []membershipPayload {
	out := make([]membershipPayload, 0, len(items))
	for _, item := range items {
		out = append(out, membershipPayload{
			ID:                item.ID,
			AthleteID:         item.AthleteID,
			ChargeType:        item.ChargeType,
			PlanName:          item.PlanName,
			Amount:            item.Amount,
			Currency:          item.Currency,
			Status:            item.Status,
			DueDate:           item.DueDate,
			NextDueDate:       item.NextDueDate,
			LastPaymentAt:     item.LastPaymentAt,
			OutstandingAmount: item.OutstandingAmount,
		})
	}
	return out
}

func toPaymentsPayload(items []ports.PaymentItem) []paymentPayload {
	out := make([]paymentPayload, 0, len(items))
	for _, item := range items {
		out = append(out, toPaymentPayload(item))
	}
	return out
}

func toPaymentPayload(item ports.PaymentItem) paymentPayload {
	proofViewURL := ""
	proofDownloadURL := ""
	if item.ProofFileName != "" {
		proofViewURL = "/admin/billing/payments/" + item.ID + "/proof"
		proofDownloadURL = "/admin/billing/payments/" + item.ID + "/proof/download"
	}
	return paymentPayload{
		ID:               item.ID,
		AthleteID:        item.AthleteID,
		MembershipID:     item.MembershipID,
		Amount:           item.Amount,
		Currency:         item.Currency,
		Method:           item.Method,
		Reference:        item.Reference,
		PaidAt:           item.PaidAt,
		Status:           item.Status,
		ProofFileName:    item.ProofFileName,
		ProofViewURL:     proofViewURL,
		ProofDownloadURL: proofDownloadURL,
	}
}

func toGraduationsPayload(items []ports.GraduationItem) []graduationPayload {
	out := make([]graduationPayload, 0, len(items))
	for _, item := range items {
		out = append(out, toGraduationPayload(item))
	}
	return out
}

func toGraduationPayload(item ports.GraduationItem) graduationPayload {
	return graduationPayload{
		ID:            item.ID,
		AthleteID:     item.AthleteID,
		Belt:          item.Belt,
		Degree:        item.Degree,
		AwardType:     item.AwardType,
		ProfessorName: item.ProfessorName,
		AcademyName:   item.AcademyName,
		AwardedAt:     item.AwardedAt,
		Notes:         item.Notes,
	}
}

func toCommunicationsPayload(items []ports.CommunicationItem) []communicationPayload {
	out := make([]communicationPayload, 0, len(items))
	for _, item := range items {
		out = append(out, toCommunicationPayload(item))
	}
	return out
}

func toCommunicationPayload(item ports.CommunicationItem) communicationPayload {
	return communicationPayload{
		ID:           item.ID,
		Title:        item.Title,
		Summary:      item.Summary,
		Channel:      item.Channel,
		Audience:     item.Audience,
		Status:       item.Status,
		TemplateName: item.TemplateName,
		ScheduledAt:  item.ScheduledAt,
		SentAt:       item.SentAt,
	}
}

func toReportMetricsPayload(items []ports.ReportMetricItem) []reportMetricPayload {
	out := make([]reportMetricPayload, 0, len(items))
	for _, item := range items {
		series := make([]reportSeriesPoint, 0, len(item.Series))
		for _, point := range item.Series {
			series = append(series, reportSeriesPoint{Label: point.Label, Value: point.Value})
		}
		out = append(out, reportMetricPayload{
			ID:          item.ID,
			Title:       item.Title,
			Description: item.Description,
			Value:       item.Value,
			Unit:        item.Unit,
			Trend:       item.Trend,
			Series:      series,
		})
	}
	return out
}

func normalizeBadge(badge string) string {
	switch badge {
	case "professor":
		return "professor"
	case "master":
		return "mestre"
	default:
		return "aluno"
	}
}

func normalizeBelt(belt string) string {
	switch belt {
	case "blue":
		return "azul"
	case "purple":
		return "roxa"
	case "brown":
		return "marrom"
	case "black":
		return "preta"
	default:
		return "branca"
	}
}

func toAthleteProfilePayload(profile *ports.AthleteProfile) athleteProfilePayload {
	weight := 0
	if profile.WeightKg != nil {
		weight = int(*profile.WeightKg)
	}
	height := 0
	if profile.HeightCM != nil {
		height = *profile.HeightCM
	}

	grads := make([]athleteProfileGraduationPayload, 0, len(profile.Graduations))
	for _, g := range profile.Graduations {
		grads = append(grads, athleteProfileGraduationPayload{
			ID:            g.ID,
			Belt:          normalizeBelt(g.Belt),
			Degree:        g.Degree,
			AwardType:     g.AwardType,
			ProfessorName: g.ProfessorName,
			AcademyName:   g.AcademyName,
			AwardedAt:     g.AwardedAt,
			Notes:         g.Notes,
		})
	}

	payload := athleteProfilePayload{
		ID:                   profile.ID,
		AcademyID:            profile.AcademyID,
		Name:                 profile.Name,
		Status:               profile.Status,
		Badge:                normalizeBadge(profile.Badge),
		Belt:                 normalizeBelt(profile.Belt),
		Degree:               profile.Degree,
		Weight:               weight,
		Height:               height,
		JoinDate:             dateOnly(profile.JoinedAt),
		Academy:              profile.AcademyName,
		Phone:                profile.Phone,
		Email:                profile.Email,
		BirthDate:            profile.BirthDate,
		MonthlyPaymentStatus: membershipStatusValue(profile.MembershipStatus),
		Graduations:          grads,
	}
	if profile.LocationLatitude != nil &&
		profile.LocationLongitude != nil &&
		profile.LocationRadiusMeters != nil &&
		profile.LocationAddress != nil {
		payload.AcademyLocation = &academyLocationPayload{
			Latitude:     *profile.LocationLatitude,
			Longitude:    *profile.LocationLongitude,
			RadiusMeters: *profile.LocationRadiusMeters,
			Address:      *profile.LocationAddress,
		}
	}
	return payload
}

func toInstructorProfilePayload(profile *ports.InstructorProfile) instructorProfilePayload {
	return instructorProfilePayload{
		ID:          profile.ID,
		AcademyID:   profile.AcademyID,
		AcademyName: profile.AcademyName,
		Name:        profile.Name,
		Badge:       "professor",
		Belt:        normalizeBelt(profile.Belt),
		Degree:      profile.Degree,
		Email:       profile.Email,
		Phone:       profile.Phone,
		JoinDate:    dateOnly(profile.JoinedAt),
		LocationIDs: stringsValue(profile.LocationIDs),
	}
}

func athletePatch(req UpdateAthleteRequest) map[string]any {
	patch := map[string]any{}
	if req.Name != nil {
		patch["name"] = *req.Name
	}
	if req.Status != nil {
		patch["status"] = *req.Status
	}
	if req.Belt != nil {
		patch["belt"] = *req.Belt
	}
	if req.Degree != nil {
		patch["degree"] = *req.Degree
	}
	if req.BirthDate != nil {
		patch["birth_date"] = *req.BirthDate
	}
	if req.Email != nil {
		patch["email"] = *req.Email
	}
	if req.Phone != nil {
		patch["phone"] = *req.Phone
	}
	if req.GuardianName != nil {
		patch["guardian_name"] = *req.GuardianName
	}
	if req.NationalIDNumber != nil {
		patch["national_id_number"] = *req.NationalIDNumber
	}
	if req.Address != nil {
		patch["address"] = *req.Address
	}
	if req.WeightKg != nil {
		patch["weight_kg"] = *req.WeightKg
	}
	if req.HeightCm != nil {
		patch["height_cm"] = *req.HeightCm
	}
	if req.LocationID != nil {
		patch["primary_location_id"] = *req.LocationID
	}
	if req.ResponsibleInstructorID != nil {
		patch["responsible_instructor_id"] = *req.ResponsibleInstructorID
	}
	return patch
}

func instructorPatch(req UpdateInstructorRequest) map[string]any {
	patch := map[string]any{}
	if req.Name != nil {
		patch["name"] = *req.Name
	}
	if req.Status != nil {
		patch["status"] = *req.Status
	}
	if req.Belt != nil {
		patch["belt"] = *req.Belt
	}
	if req.Degree != nil {
		patch["degree"] = *req.Degree
	}
	return patch
}

func stringsValue(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func intValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func membershipStatusValue(value *string) string {
	switch stringValue(value) {
	case "paid", "due_soon", "overdue":
		return stringValue(value)
	default:
		return "paid"
	}
}

func dateOnly(value string) string {
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.Format("2006-01-02")
	}
	return value
}
