package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	peopleerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/ports"
)

type UseCase struct {
	repo ports.Repository
}

func New(repo ports.Repository) *UseCase {
	return &UseCase{repo: repo}
}

func mapRepoError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, peopleerrors.ErrInvalidInput),
		errors.Is(err, peopleerrors.ErrForbidden),
		errors.Is(err, peopleerrors.ErrUserNotFound),
		errors.Is(err, peopleerrors.ErrEmailAlreadyUsed),
		errors.Is(err, peopleerrors.ErrLocationNotFound),
		errors.Is(err, peopleerrors.ErrInstructorNotFound),
		errors.Is(err, peopleerrors.ErrPlanNotFound):
		return err
	default:
		return peopleerrors.ErrUnavailable
	}
}

func (u *UseCase) ListAthletes(ctx context.Context, academyID string) ([]ports.AthleteListItem, error) {
	if academyID == "" {
		return nil, peopleerrors.ErrForbidden
	}
	items, err := u.repo.ListAthletes(ctx, academyID)
	if err != nil {
		return nil, peopleerrors.ErrUnavailable
	}
	return items, nil
}

func (u *UseCase) ListInstructors(ctx context.Context, academyID string) ([]ports.InstructorListItem, error) {
	if academyID == "" {
		return nil, peopleerrors.ErrForbidden
	}
	items, err := u.repo.ListInstructors(ctx, academyID)
	if err != nil {
		return nil, peopleerrors.ErrUnavailable
	}
	return items, nil
}

func (u *UseCase) ListStaff(ctx context.Context, academyID string) ([]ports.StaffListItem, error) {
	if academyID == "" {
		return nil, peopleerrors.ErrForbidden
	}
	items, err := u.repo.ListStaff(ctx, academyID)
	if err != nil {
		return nil, peopleerrors.ErrUnavailable
	}
	return items, nil
}

func (u *UseCase) ListActivePlans(ctx context.Context, academyID string) ([]ports.MembershipPlanItem, error) {
	if academyID == "" {
		return nil, peopleerrors.ErrForbidden
	}
	items, err := u.repo.ListActivePlans(ctx, academyID)
	if err != nil {
		return nil, peopleerrors.ErrUnavailable
	}
	return items, nil
}

func (u *UseCase) UpdateAthlete(ctx context.Context, academyID, athleteID string, patch map[string]any) error {
	if academyID == "" || athleteID == "" {
		return peopleerrors.ErrInvalidInput
	}
	if err := validateAthletePatch(patch); err != nil {
		return err
	}
	if err := u.repo.UpdateAthlete(ctx, academyID, athleteID, patch); err != nil {
		return mapRepoError(err)
	}
	return nil
}

func (u *UseCase) UpdateInstructor(ctx context.Context, academyID, instructorID string, patch map[string]any, locationIDs *[]string) error {
	if academyID == "" || instructorID == "" {
		return peopleerrors.ErrInvalidInput
	}
	if err := validateInstructorPatch(patch, locationIDs); err != nil {
		return err
	}
	if err := u.repo.UpdateInstructor(ctx, academyID, instructorID, patch, locationIDs); err != nil {
		return mapRepoError(err)
	}
	return nil
}

func (u *UseCase) PromoteAthlete(ctx context.Context, academyID string, in ports.PromoteAthleteInput) error {
	if academyID == "" || in.AthleteID == "" {
		return peopleerrors.ErrInvalidInput
	}
	if err := u.repo.PromoteAthlete(ctx, academyID, in); err != nil {
		return mapRepoError(err)
	}
	return nil
}

func (u *UseCase) GetBillingOverview(ctx context.Context, academyID string) (ports.BillingOverview, error) {
	if academyID == "" {
		return ports.BillingOverview{}, peopleerrors.ErrForbidden
	}
	overview, err := u.repo.GetBillingOverview(ctx, academyID)
	if err != nil {
		return ports.BillingOverview{}, peopleerrors.ErrUnavailable
	}
	return overview, nil
}

func (u *UseCase) GetAthleteBilling(ctx context.Context, academyID, athleteID string) (ports.BillingOverview, error) {
	if academyID == "" || athleteID == "" {
		return ports.BillingOverview{}, peopleerrors.ErrInvalidInput
	}
	overview, err := u.repo.GetAthleteBilling(ctx, academyID, athleteID)
	if err != nil {
		return ports.BillingOverview{}, mapRepoError(err)
	}
	return overview, nil
}

func (u *UseCase) RegisterPayment(ctx context.Context, academyID string, in ports.RegisterPaymentInput) (*ports.PaymentItem, error) {
	if academyID == "" || in.AthleteID == "" || (in.MembershipID == "" && in.ReferenceMonth == "") || in.Amount <= 0 {
		return nil, peopleerrors.ErrInvalidInput
	}
	item, err := u.repo.RegisterPayment(ctx, academyID, in)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return item, nil
}

func (u *UseCase) GetPaymentProof(ctx context.Context, academyID, paymentID string) (*ports.PaymentProofItem, error) {
	if academyID == "" || paymentID == "" {
		return nil, peopleerrors.ErrInvalidInput
	}
	item, err := u.repo.GetPaymentProof(ctx, academyID, paymentID)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return item, nil
}

func (u *UseCase) ListGraduations(ctx context.Context, academyID string) ([]ports.GraduationItem, error) {
	if academyID == "" {
		return nil, peopleerrors.ErrForbidden
	}
	items, err := u.repo.ListGraduations(ctx, academyID)
	if err != nil {
		return nil, peopleerrors.ErrUnavailable
	}
	return items, nil
}

func (u *UseCase) CreateGraduation(ctx context.Context, academyID string, in ports.CreateGraduationInput) (*ports.GraduationItem, error) {
	if academyID == "" || in.AthleteID == "" || in.Belt == "" || in.AwardType == "" {
		return nil, peopleerrors.ErrInvalidInput
	}
	if in.AwardType != "faixa" && in.AwardType != "grau" {
		return nil, peopleerrors.ErrInvalidInput
	}
	if in.AwardType == "grau" && (in.Degree < 1 || in.Degree > 4) {
		return nil, peopleerrors.ErrInvalidInput
	}
	if strings.TrimSpace(in.AwardedAt) != "" && !isValidDateInput(in.AwardedAt) {
		return nil, peopleerrors.ErrInvalidInput
	}
	item, err := u.repo.CreateGraduation(ctx, academyID, in)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return item, nil
}

func (u *UseCase) ListCommunications(ctx context.Context, academyID string) ([]ports.CommunicationItem, error) {
	if academyID == "" {
		return nil, peopleerrors.ErrForbidden
	}
	items, err := u.repo.ListCommunications(ctx, academyID)
	if err != nil {
		return nil, peopleerrors.ErrUnavailable
	}
	return items, nil
}

func (u *UseCase) CreateCommunication(ctx context.Context, academyID string, in ports.CreateCommunicationInput) (*ports.CommunicationItem, error) {
	if academyID == "" || in.Title == "" || in.Channel == "" {
		return nil, peopleerrors.ErrInvalidInput
	}
	if !isAllowedCommunicationChannel(in.Channel) {
		return nil, peopleerrors.ErrInvalidInput
	}
	if in.ScheduledAt != nil && strings.TrimSpace(*in.ScheduledAt) != "" {
		if _, err := time.Parse(time.RFC3339, strings.TrimSpace(*in.ScheduledAt)); err != nil {
			return nil, peopleerrors.ErrInvalidInput
		}
	}
	item, err := u.repo.CreateCommunication(ctx, academyID, in)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return item, nil
}

func (u *UseCase) ListReportMetrics(ctx context.Context, academyID string) ([]ports.ReportMetricItem, error) {
	if academyID == "" {
		return nil, peopleerrors.ErrForbidden
	}
	items, err := u.repo.ListReportMetrics(ctx, academyID)
	if err != nil {
		return nil, peopleerrors.ErrUnavailable
	}
	return items, nil
}

func (u *UseCase) GetAthleteProfile(ctx context.Context, userID string) (*ports.AthleteProfile, error) {
	if userID == "" {
		return nil, peopleerrors.ErrInvalidInput
	}
	profile, err := u.repo.FindAthleteProfileByUser(ctx, userID)
	if err != nil {
		return nil, mapRepoError(err)
	}
	if profile == nil {
		return nil, peopleerrors.ErrUserNotFound
	}
	return profile, nil
}

func (u *UseCase) GetInstructorProfile(ctx context.Context, userID string) (*ports.InstructorProfile, error) {
	if userID == "" {
		return nil, peopleerrors.ErrInvalidInput
	}
	profile, err := u.repo.FindInstructorProfileByUser(ctx, userID)
	if err != nil {
		return nil, mapRepoError(err)
	}
	if profile == nil {
		return nil, peopleerrors.ErrUserNotFound
	}
	return profile, nil
}

func (u *UseCase) ListAthleteMembershipCharges(ctx context.Context, userID string) ([]ports.PaymentItem, []ports.MembershipItem, error) {
	if userID == "" {
		return nil, nil, peopleerrors.ErrInvalidInput
	}
	payments, memberships, err := u.repo.ListAthleteMembershipCharges(ctx, userID)
	if err != nil {
		return nil, nil, mapRepoError(err)
	}
	return payments, memberships, nil
}

func isAllowedCommunicationChannel(channel string) bool {
	switch channel {
	case "push", "email", "whatsapp", "in_app":
		return true
	default:
		return false
	}
}

func validateAthletePatch(patch map[string]any) error {
	if value, ok := patch["name"].(string); ok && strings.TrimSpace(value) == "" {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["status"].(string); ok && !isAllowedAthleteStatus(value) {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["belt"].(string); ok && strings.TrimSpace(value) == "" {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["degree"].(int); ok && (value < 0 || value > 4) {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["birth_date"].(string); ok && strings.TrimSpace(value) != "" && !isValidDateInput(value) {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["weight_kg"].(float64); ok && value < 0 {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["height_cm"].(int); ok && value < 0 {
		return peopleerrors.ErrInvalidInput
	}
	return nil
}

func validateInstructorPatch(patch map[string]any, locationIDs *[]string) error {
	if value, ok := patch["name"].(string); ok && strings.TrimSpace(value) == "" {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["status"].(string); ok && !isAllowedInstructorStatus(value) {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["belt"].(string); ok && strings.TrimSpace(value) == "" {
		return peopleerrors.ErrInvalidInput
	}
	if value, ok := patch["degree"].(int); ok && (value < 0 || value > 4) {
		return peopleerrors.ErrInvalidInput
	}
	if locationIDs != nil && len(*locationIDs) == 0 {
		return peopleerrors.ErrInvalidInput
	}
	return nil
}

func isAllowedAthleteStatus(status string) bool {
	switch status {
	case "active", "paused", "inactive":
		return true
	default:
		return false
	}
}

func isAllowedInstructorStatus(status string) bool {
	switch status {
	case "active", "traveling", "inactive":
		return true
	default:
		return false
	}
}

func isValidDateInput(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}
	if _, err := time.Parse("2006-01-02", value); err == nil {
		return true
	}
	_, err := time.Parse(time.RFC3339, value)
	return err == nil
}

func (u *UseCase) SaveAthleteDocuments(ctx context.Context, academyID, athleteID string, docs []ports.AthleteDocumentInput) error {
	if academyID == "" || athleteID == "" || len(docs) == 0 {
		return peopleerrors.ErrInvalidInput
	}
	return mapRepoError(u.repo.SaveAthleteDocuments(ctx, academyID, athleteID, docs))
}
