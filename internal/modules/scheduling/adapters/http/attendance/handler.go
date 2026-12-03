package attendance

import (
	"context"
	stderrors "errors"
	"strings"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
	attendanceerrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/ports"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/usecase"
	"github.com/gofiber/fiber/v3"
)

type UseCase interface {
	CheckIn(ctx context.Context, in usecase.CheckInInput) (*entity.AttendanceRecord, error)
	Confirm(ctx context.Context, in usecase.ConfirmInput) (*entity.AttendanceRecord, error)
	Justify(ctx context.Context, in usecase.JustifyInput) (*entity.AttendanceRecord, error)
	ListByEvent(ctx context.Context, academyID, eventID string) ([]entity.AttendanceRecord, error)
	ListByAthlete(ctx context.Context, academyID, athleteID string) ([]entity.AttendanceRecord, error)
	ListByInstructor(ctx context.Context, academyID, instructorID string) ([]entity.AttendanceRecord, error)
	ListQueue(ctx context.Context, filter ports.ListQueueFilter) ([]entity.AttendanceRecord, error)
	AthleteSummary(ctx context.Context, academyID, athleteID string, from, to time.Time) (ports.AthleteAttendanceSummary, error)
}

type Handler struct {
	useCase UseCase
}

func New(useCase UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) CheckIn(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	userID := middleware.UserIDFromLocals(c)
	eventID := c.Params("id")
	if eventID == "" {
		return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
	}
	var req CheckInRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
	}
	source := entity.RecordSourceMobile
	if req.Source != nil {
		source = entity.RecordSource(*req.Source)
	}
	actorRole := entity.RecordRoleAthlete
	if strings.HasPrefix(c.Path(), "/v1/professor/") {
		actorRole = entity.RecordRoleProfessor
	}
	in := usecase.CheckInInput{
		AcademyID:        academyID,
		EventID:          eventID,
		ActorUserID:      userID,
		ActorRole:        actorRole,
		AthleteID:        req.AthleteID,
		InstructorID:     req.InstructorID,
		Latitude:         req.Latitude,
		Longitude:        req.Longitude,
		Source:           source,
		ClientMutationID: req.ClientMutationID,
	}
	record, err := h.useCase.CheckIn(c.Context(), in)
	if stderrors.Is(err, attendanceerrors.ErrLocationOutOfRange) {
		warning := attendanceerrors.ErrLocationOutOfRange.Error()
		return c.Status(fiber.StatusAccepted).JSON(checkInResponse{
			Record:  toRecordResponse(record),
			Warning: &warning,
		})
	}
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(checkInResponse{Record: toRecordResponse(record)})
}

func (h *Handler) Confirm(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	userID := middleware.UserIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
	}
	var req ConfirmRequest
	_ = c.Bind().Body(&req)
	r, err := h.useCase.Confirm(c.Context(), usecase.ConfirmInput{
		AcademyID:               academyID,
		RecordID:                id,
		ActorUserID:             userID,
		RequireInstructorActor:  strings.HasPrefix(c.Path(), "/v1/professor/"),
		ConfirmedByInstructorID: req.ConfirmedByInstructorID,
	})
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toRecordResponse(r)))
}

func (h *Handler) Justify(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	id := c.Params("id")
	if id == "" {
		return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
	}
	var req JustifyRequest
	_ = c.Bind().Body(&req)
	r, err := h.useCase.Justify(c.Context(), usecase.JustifyInput{AcademyID: academyID, RecordID: id, Note: req.Note})
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toRecordResponse(r)))
}

func (h *Handler) ListByEvent(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	eventID := c.Params("id")
	if eventID == "" {
		return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
	}
	rs, err := h.useCase.ListByEvent(c.Context(), academyID, eventID)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toRecordsResponse(rs)))
}

func (h *Handler) ListByAthlete(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	athleteID := c.Params("id")
	if athleteID == "" {
		return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
	}
	rs, err := h.useCase.ListByAthlete(c.Context(), academyID, athleteID)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toRecordsResponse(rs)))
}

func (h *Handler) ListByInstructor(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	instructorID := c.Params("id")
	if instructorID == "" {
		return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
	}
	rs, err := h.useCase.ListByInstructor(c.Context(), academyID, instructorID)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toRecordsResponse(rs)))
}

func (h *Handler) AthleteSummary(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	athleteID := c.Params("athleteID")
	if athleteID == "" {
		return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
	}
	to := time.Now()
	from := to.AddDate(0, 0, -30)
	if v := c.Query("from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
		}
		from = t
	}
	if v := c.Query("to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return errResponse(c, fiber.StatusBadRequest, attendanceerrors.ErrInvalidInput)
		}
		to = t
	}
	s, err := h.useCase.AthleteSummary(c.Context(), academyID, athleteID, from, to)
	if err != nil {
		return handleError(c, err)
	}
	rate := 0
	if s.Total > 0 {
		rate = (s.Confirmed * 100) / s.Total
	}
	return c.JSON(wrap(athleteSummaryResponse{
		AthleteID:         athleteID,
		From:              from.Format(time.RFC3339),
		To:                to.Format(time.RFC3339),
		Total:             s.Total,
		Confirmed:         s.Confirmed,
		LocationValidated: s.LocationValidated,
		Pending:           s.Pending,
		Missed:            s.Missed,
		JustifiedAbsence:  s.JustifiedAbsence,
		AttendanceRate:    rate,
	}))
}

func (h *Handler) ListQueue(c fiber.Ctx) error {
	academyID := middleware.AcademyIDFromLocals(c)
	filter := ports.ListQueueFilter{AcademyID: academyID}
	if v := c.Query("event_id"); v != "" {
		filter.EventID = &v
	}
	rs, err := h.useCase.ListQueue(c.Context(), filter)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toRecordsResponse(rs)))
}
