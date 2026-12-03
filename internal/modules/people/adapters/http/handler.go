package people

import (
	"context"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	peopleerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/ports"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/uid"
	"github.com/gofiber/fiber/v3"
)

const maxUploadSizeBytes = 10 * 1024 * 1024

type UseCase interface {
	ListAthletes(ctx context.Context, academyID string) ([]ports.AthleteListItem, error)
	ListInstructors(ctx context.Context, academyID string) ([]ports.InstructorListItem, error)
	ListStaff(ctx context.Context, academyID string) ([]ports.StaffListItem, error)
	ListActivePlans(ctx context.Context, academyID string) ([]ports.MembershipPlanItem, error)
	UpdateAthlete(ctx context.Context, academyID, athleteID string, patch map[string]any) error
	UpdateInstructor(ctx context.Context, academyID, instructorID string, patch map[string]any, locationIDs *[]string) error
	PromoteAthlete(ctx context.Context, academyID string, in ports.PromoteAthleteInput) error
	GetBillingOverview(ctx context.Context, academyID string) (ports.BillingOverview, error)
	GetAthleteBilling(ctx context.Context, academyID, athleteID string) (ports.BillingOverview, error)
	RegisterPayment(ctx context.Context, academyID string, in ports.RegisterPaymentInput) (*ports.PaymentItem, error)
	GetPaymentProof(ctx context.Context, academyID, paymentID string) (*ports.PaymentProofItem, error)
	ListGraduations(ctx context.Context, academyID string) ([]ports.GraduationItem, error)
	CreateGraduation(ctx context.Context, academyID string, in ports.CreateGraduationInput) (*ports.GraduationItem, error)
	ListCommunications(ctx context.Context, academyID string) ([]ports.CommunicationItem, error)
	CreateCommunication(ctx context.Context, academyID string, in ports.CreateCommunicationInput) (*ports.CommunicationItem, error)
	ListReportMetrics(ctx context.Context, academyID string) ([]ports.ReportMetricItem, error)
	GetAthleteProfile(ctx context.Context, userID string) (*ports.AthleteProfile, error)
	GetInstructorProfile(ctx context.Context, userID string) (*ports.InstructorProfile, error)
	ListAthleteMembershipCharges(ctx context.Context, userID string) ([]ports.PaymentItem, []ports.MembershipItem, error)
	SaveAthleteDocuments(ctx context.Context, academyID, athleteID string, docs []ports.AthleteDocumentInput) error
}

type Handler struct {
	useCase   UseCase
	uploadDir string
}

func New(useCase UseCase, uploadDir string) *Handler {
	return &Handler{useCase: useCase, uploadDir: uploadDir}
}

func (h *Handler) ListAthletes(c fiber.Ctx) error {
	items, err := h.useCase.ListAthletes(c.Context(), middleware.AcademyIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toAthletesPayload(items)))
}

func (h *Handler) ListInstructors(c fiber.Ctx) error {
	items, err := h.useCase.ListInstructors(c.Context(), middleware.AcademyIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toInstructorsPayload(items)))
}

func (h *Handler) ListStaff(c fiber.Ctx) error {
	items, err := h.useCase.ListStaff(c.Context(), middleware.AcademyIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toStaffPayload(items)))
}

func (h *Handler) ListPlans(c fiber.Ctx) error {
	items, err := h.useCase.ListActivePlans(c.Context(), middleware.AcademyIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toPlansPayload(items)))
}

func (h *Handler) UpdateAthlete(c fiber.Ctx) error {
	athleteID := c.Params("id")
	if athleteID == "" {
		return errResponse(c, fiber.StatusBadRequest, peopleerrors.ErrInvalidInput)
	}
	var req UpdateAthleteRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, err)
	}
	if err := h.useCase.UpdateAthlete(c.Context(), middleware.AcademyIDFromLocals(c), athleteID, athletePatch(req)); err != nil {
		return handleError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) UpdateInstructor(c fiber.Ctx) error {
	instructorID := c.Params("id")
	if instructorID == "" {
		return errResponse(c, fiber.StatusBadRequest, peopleerrors.ErrInvalidInput)
	}
	var req UpdateInstructorRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, err)
	}
	locationIDs := stringsPtr(req.LocationIDs)
	if err := h.useCase.UpdateInstructor(c.Context(), middleware.AcademyIDFromLocals(c), instructorID, instructorPatch(req), locationIDs); err != nil {
		return handleError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) PromoteAthlete(c fiber.Ctx) error {
	var req PromoteAthleteRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, err)
	}
	if err := h.useCase.PromoteAthlete(c.Context(), middleware.AcademyIDFromLocals(c), ports.PromoteAthleteInput{
		AthleteID:   req.AthleteID,
		LocationIDs: req.LocationIDs,
	}); err != nil {
		return handleError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) GetBillingOverview(c fiber.Ctx) error {
	overview, err := h.useCase.GetBillingOverview(c.Context(), middleware.AcademyIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toBillingOverviewPayload(overview)))
}

func (h *Handler) GetAthleteBilling(c fiber.Ctx) error {
	overview, err := h.useCase.GetAthleteBilling(c.Context(), middleware.AcademyIDFromLocals(c), c.Params("id"))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toBillingOverviewPayload(overview)))
}

func (h *Handler) RegisterPayment(c fiber.Ctx) error {
	userID := middleware.UserIDFromLocals(c)
	var in ports.RegisterPaymentInput
	if strings.Contains(strings.ToLower(c.Get("Content-Type")), "multipart/form-data") {
		amount, err := strconv.Atoi(c.FormValue("amount"))
		if err != nil || amount <= 0 {
			return errResponse(c, fiber.StatusBadRequest, fmt.Errorf("valor inválido"))
		}
		in = ports.RegisterPaymentInput{
			AthleteID:      c.FormValue("athleteId"),
			MembershipID:   c.FormValue("membershipId"),
			PlanID:         c.FormValue("planId"),
			ReferenceMonth: c.FormValue("referenceMonth"),
			Amount:         amount,
			Currency:       c.FormValue("currency", "AOA"),
			Method:         c.FormValue("method"),
			Reference:      c.FormValue("reference"),
			PaidAt:         c.FormValue("paidAt"),
			RegisteredBy:   &userID,
		}
		if err := h.savePaymentProof(c, middleware.AcademyIDFromLocals(c), &in); err != nil {
			return err
		}
	} else {
		var req RegisterPaymentRequest
		if err := c.Bind().Body(&req); err != nil {
			return errResponse(c, fiber.StatusBadRequest, err)
		}
		in = ports.RegisterPaymentInput{
			AthleteID:      req.AthleteID,
			MembershipID:   req.MembershipID,
			PlanID:         req.PlanID,
			ReferenceMonth: req.ReferenceMonth,
			Amount:         req.Amount,
			Currency:       req.Currency,
			Method:         req.Method,
			Reference:      req.Reference,
			PaidAt:         req.PaidAt,
			RegisteredBy:   &userID,
		}
	}
	payment, err := h.useCase.RegisterPayment(c.Context(), middleware.AcademyIDFromLocals(c), in)
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrap(toPaymentPayload(*payment)))
}

func (h *Handler) ViewPaymentProof(c fiber.Ctx) error {
	return h.sendPaymentProof(c, false)
}

func (h *Handler) DownloadPaymentProof(c fiber.Ctx) error {
	return h.sendPaymentProof(c, true)
}

func (h *Handler) sendPaymentProof(c fiber.Ctx, download bool) error {
	paymentID := c.Params("id")
	proof, err := h.useCase.GetPaymentProof(c.Context(), middleware.AcademyIDFromLocals(c), paymentID)
	if err != nil {
		return handleError(c, err)
	}
	if proof.FilePath == "" {
		return errResponse(c, fiber.StatusNotFound, peopleerrors.ErrUserNotFound)
	}
	if _, err := os.Stat(proof.FilePath); err != nil {
		return errResponse(c, fiber.StatusNotFound, err)
	}

	fileName := proof.FileName
	if fileName == "" {
		fileName = filepath.Base(proof.FilePath)
	}
	if proof.MimeType != "" {
		c.Set("Content-Type", proof.MimeType)
	}
	if download {
		return c.Download(proof.FilePath, fileName)
	}
	c.Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", fileName))
	return c.SendFile(proof.FilePath)
}

func (h *Handler) savePaymentProof(c fiber.Ctx, academyID string, in *ports.RegisterPaymentInput) error {
	fh, err := c.FormFile("proof")
	if err != nil || fh == nil {
		return errResponse(c, fiber.StatusBadRequest, fmt.Errorf("comprovativo obrigatório"))
	}
	mimeType, ext, err := validateUpload(fh, map[string]struct{}{
		".pdf":  {},
		".jpg":  {},
		".jpeg": {},
		".png":  {},
	})
	if err != nil {
		return errResponse(c, fiber.StatusBadRequest, fmt.Errorf("comprovativo deve ser PDF, JPG ou PNG"))
	}

	uploadDir := h.uploadDir
	if uploadDir == "" {
		uploadDir = "./uploads/documents"
	}
	paymentDir := filepath.Join(uploadDir, safePathSegment(academyID), safePathSegment(in.AthleteID), "payments")
	if err := os.MkdirAll(paymentDir, 0o755); err != nil {
		return errResponse(c, fiber.StatusInternalServerError, err)
	}
	destName := fmt.Sprintf("payment_proof_%s%s", uid.New(), ext)
	destPath := filepath.Join(paymentDir, destName)
	if err := c.SaveFile(fh, destPath); err != nil {
		return errResponse(c, fiber.StatusInternalServerError, err)
	}
	in.ProofFileName = fh.Filename
	in.ProofFilePath = destPath
	in.ProofMimeType = mimeType
	in.ProofFileSize = fh.Size
	return nil
}

func (h *Handler) ListGraduations(c fiber.Ctx) error {
	items, err := h.useCase.ListGraduations(c.Context(), middleware.AcademyIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toGraduationsPayload(items)))
}

func (h *Handler) CreateGraduation(c fiber.Ctx) error {
	var req CreateGraduationRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, err)
	}
	item, err := h.useCase.CreateGraduation(c.Context(), middleware.AcademyIDFromLocals(c), ports.CreateGraduationInput{
		AthleteID:     req.AthleteID,
		Belt:          req.Belt,
		Degree:        req.Degree,
		AwardType:     req.AwardType,
		ProfessorName: req.ProfessorName,
		AcademyName:   req.AcademyName,
		AwardedAt:     req.AwardedAt,
		Notes:         req.Notes,
	})
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrap(toGraduationPayload(*item)))
}

func (h *Handler) ListCommunications(c fiber.Ctx) error {
	items, err := h.useCase.ListCommunications(c.Context(), middleware.AcademyIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toCommunicationsPayload(items)))
}

func (h *Handler) CreateCommunication(c fiber.Ctx) error {
	var req CreateCommunicationRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, err)
	}
	userID := middleware.UserIDFromLocals(c)
	item, err := h.useCase.CreateCommunication(c.Context(), middleware.AcademyIDFromLocals(c), ports.CreateCommunicationInput{
		Title:       req.Title,
		Summary:     req.Summary,
		Channel:     req.Channel,
		Audience:    req.Audience,
		Status:      req.Status,
		ScheduledAt: req.ScheduledAt,
		CreatedBy:   &userID,
	})
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrap(toCommunicationPayload(*item)))
}

func (h *Handler) ListReportMetrics(c fiber.Ctx) error {
	items, err := h.useCase.ListReportMetrics(c.Context(), middleware.AcademyIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toReportMetricsPayload(items)))
}

func (h *Handler) GetAthleteProfile(c fiber.Ctx) error {
	profile, err := h.useCase.GetAthleteProfile(c.Context(), middleware.UserIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toAthleteProfilePayload(profile)))
}

func (h *Handler) GetInstructorProfile(c fiber.Ctx) error {
	profile, err := h.useCase.GetInstructorProfile(c.Context(), middleware.UserIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toInstructorProfilePayload(profile)))
}

func (h *Handler) GetAthleteMembership(c fiber.Ctx) error {
	payments, memberships, err := h.useCase.ListAthleteMembershipCharges(c.Context(), middleware.UserIDFromLocals(c))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(map[string]any{
		"payments":    toPaymentsPayload(payments),
		"memberships": toMembershipsPayload(memberships),
	}))
}

func (h *Handler) UploadAthleteDocuments(c fiber.Ctx) error {
	athleteID := c.Params("id")
	if athleteID == "" {
		return errResponse(c, fiber.StatusBadRequest, peopleerrors.ErrInvalidInput)
	}
	academyID := middleware.AcademyIDFromLocals(c)

	uploadDir := h.uploadDir
	if uploadDir == "" {
		uploadDir = "./uploads/documents"
	}
	athleteDir := filepath.Join(uploadDir, safePathSegment(academyID), safePathSegment(athleteID))
	if err := os.MkdirAll(athleteDir, 0o755); err != nil {
		return errResponse(c, fiber.StatusInternalServerError, err)
	}

	docTypes := map[string]string{
		"enrollmentProof": "enrollment_proof",
		"paymentProof":    "payment_proof",
		"nationalId":      "national_id",
	}

	var docs []ports.AthleteDocumentInput
	for field, docType := range docTypes {
		fh, err := c.FormFile(field)
		if err != nil || fh == nil {
			return errResponse(c, fiber.StatusBadRequest, fmt.Errorf("ficheiro %s obrigatório", field))
		}
		mimeType, _, err := validateUpload(fh, map[string]struct{}{".pdf": {}})
		if err != nil || mimeType != "application/pdf" {
			return errResponse(c, fiber.StatusBadRequest, fmt.Errorf("%s deve ser PDF", field))
		}
		destName := fmt.Sprintf("%s_%s.pdf", docType, uid.New())
		destPath := filepath.Join(athleteDir, destName)
		if err := c.SaveFile(fh, destPath); err != nil {
			return errResponse(c, fiber.StatusInternalServerError, err)
		}
		docs = append(docs, ports.AthleteDocumentInput{
			DocType:  docType,
			FileName: fh.Filename,
			FilePath: destPath,
			MimeType: mimeType,
			FileSize: fh.Size,
		})
	}

	if err := h.useCase.SaveAthleteDocuments(c.Context(), academyID, athleteID, docs); err != nil {
		return handleError(c, err)
	}
	return c.SendStatus(fiber.StatusCreated)
}

func validateUpload(fh *multipart.FileHeader, allowedExts map[string]struct{}) (string, string, error) {
	if fh == nil || fh.Size <= 0 || fh.Size > maxUploadSizeBytes {
		return "", "", fmt.Errorf("ficheiro inválido")
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if _, ok := allowedExts[ext]; !ok {
		return "", "", fmt.Errorf("extensão inválida")
	}
	mimeType := fh.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	switch ext {
	case ".pdf":
		if mimeType != "application/pdf" {
			return "", "", fmt.Errorf("mime inválido")
		}
	case ".jpg", ".jpeg":
		if mimeType != "image/jpeg" {
			return "", "", fmt.Errorf("mime inválido")
		}
	case ".png":
		if mimeType != "image/png" {
			return "", "", fmt.Errorf("mime inválido")
		}
	}
	return mimeType, ext, nil
}

func safePathSegment(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, string(filepath.Separator), "_")
	value = strings.ReplaceAll(value, "..", "_")
	if value == "" {
		return "unknown"
	}
	return value
}

func stringsPtr(values *[]string) *[]string {
	return values
}
