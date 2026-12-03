package health

import (
	healthusecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/health/usecase"
	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	useCase *healthusecase.UseCase
}

func New(useCase *healthusecase.UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Get(c fiber.Ctx) error {
	result := h.useCase.Execute(c.Context())
	return c.JSON(Response{
		Status:  result.Status,
		Service: result.Service,
		Env:     result.Env,
		Version: result.Version,
		Time:    result.Time.Format("2006-01-02T15:04:05Z07:00"),
		Stack:   result.Stack,
	})
}
