package superadmin

import (
	"context"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/ports"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/usecase"
	billingentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/billing/entity"
	"github.com/gofiber/fiber/v3"
)

type UseCase interface {
	Overview(ctx context.Context) (ports.Overview, error)
	ListAcademies(ctx context.Context, filter ports.ListAcademiesFilter) ([]ports.AcademyListItem, error)
	GetAcademyDetail(ctx context.Context, academyID string) (*ports.AcademyDetail, error)
	CreateAcademy(ctx context.Context, in usecase.CreateAcademyInput) (*academyentity.Academy, error)
	UpdateAcademy(ctx context.Context, academyID string, in usecase.UpdateAcademyInput) (*academyentity.Academy, error)
	CreateStaff(ctx context.Context, academyID string, in usecase.CreateStaffInput) (*ports.StaffItem, error)
	UpdateStaffStatus(ctx context.Context, academyID, staffID, status string) (*ports.StaffItem, error)
	CreateLocation(ctx context.Context, academyID string, in usecase.CreateLocationInput) (*academyentity.Location, error)
	UpdateLocation(ctx context.Context, academyID, locationID string, in usecase.UpdateLocationInput) (*academyentity.Location, error)
	CreatePlan(ctx context.Context, academyID string, in usecase.CreatePlanInput) (*billingentity.MembershipPlan, error)
	UpdatePlan(ctx context.Context, academyID, planID string, in usecase.UpdatePlanInput) (*billingentity.MembershipPlan, error)
	ListUsers(ctx context.Context, filter ports.ListUsersFilter) ([]ports.UserItem, error)
	UpdateUserStatus(ctx context.Context, userID, status string) (*ports.UserItem, error)
}

type Handler struct {
	useCase UseCase
}

func New(useCase UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Overview(c fiber.Ctx) error {
	overview, err := h.useCase.Overview(c.Context())
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toOverviewResponse(overview)))
}

func (h *Handler) ListAcademies(c fiber.Ctx) error {
	items, err := h.useCase.ListAcademies(c.Context(), ports.ListAcademiesFilter{
		Search: c.Query("q"),
		Status: c.Query("status"),
	})
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toAcademyListResponse(items)))
}

func (h *Handler) CreateAcademy(c fiber.Ctx) error {
	var req createAcademyRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	academy, err := h.useCase.CreateAcademy(c.Context(), toCreateAcademyInput(req))
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrap(toAcademyResponse(*academy)))
}

func (h *Handler) GetAcademy(c fiber.Ctx) error {
	detail, err := h.useCase.GetAcademyDetail(c.Context(), c.Params("id"))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toAcademyDetailResponse(detail)))
}

func (h *Handler) UpdateAcademy(c fiber.Ctx) error {
	var req updateAcademyRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	academy, err := h.useCase.UpdateAcademy(c.Context(), c.Params("id"), toUpdateAcademyInput(req))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toAcademyResponse(*academy)))
}

func (h *Handler) CreateStaff(c fiber.Ctx) error {
	var req createStaffRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	staff, err := h.useCase.CreateStaff(c.Context(), c.Params("id"), toCreateStaffInput(req))
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrap(toStaffResponse(*staff)))
}

func (h *Handler) UpdateStaffStatus(c fiber.Ctx) error {
	var req updateStaffStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	staff, err := h.useCase.UpdateStaffStatus(c.Context(), c.Params("id"), c.Params("staffID"), req.Status)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toStaffResponse(*staff)))
}

func (h *Handler) CreateLocation(c fiber.Ctx) error {
	var req createLocationRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	location, err := h.useCase.CreateLocation(c.Context(), c.Params("id"), toCreateLocationInput(req))
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrap(toLocationResponse(*location)))
}

func (h *Handler) UpdateLocation(c fiber.Ctx) error {
	var req updateLocationRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	location, err := h.useCase.UpdateLocation(c.Context(), c.Params("id"), c.Params("locationID"), toUpdateLocationInput(req))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toLocationResponse(*location)))
}

func (h *Handler) CreatePlan(c fiber.Ctx) error {
	var req createPlanRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	plan, err := h.useCase.CreatePlan(c.Context(), c.Params("id"), toCreatePlanInput(req))
	if err != nil {
		return handleError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(wrap(toPlanResponse(*plan)))
}

func (h *Handler) UpdatePlan(c fiber.Ctx) error {
	var req updatePlanRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	plan, err := h.useCase.UpdatePlan(c.Context(), c.Params("id"), c.Params("planID"), toUpdatePlanInput(req))
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toPlanResponse(*plan)))
}

func (h *Handler) ListUsers(c fiber.Ctx) error {
	items, err := h.useCase.ListUsers(c.Context(), ports.ListUsersFilter{
		Search: c.Query("q"),
		Role:   c.Query("role"),
		Status: c.Query("status"),
	})
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toUserListResponse(items)))
}

func (h *Handler) UpdateUserStatus(c fiber.Ctx) error {
	var req updateUserStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return errResponse(c, fiber.StatusBadRequest, nil)
	}
	user, err := h.useCase.UpdateUserStatus(c.Context(), c.Params("id"), req.Status)
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(wrap(toUserResponse(*user)))
}
