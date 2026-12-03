package agendatasks

import (
	"context"

	agendausecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/usecase"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

const TaskAgendaSweep = "agenda:sweep"

func NewSweepTask() *asynq.Task {
	return asynq.NewTask(TaskAgendaSweep, nil, asynq.Queue("default"))
}

type SweepHandler struct {
	scheduler *agendausecase.SchedulerUseCase
	logger    *zap.Logger
}

func NewSweepHandler(scheduler *agendausecase.SchedulerUseCase, logger *zap.Logger) *SweepHandler {
	return &SweepHandler{scheduler: scheduler, logger: logger}
}

func (h *SweepHandler) ProcessTask(ctx context.Context, _ *asynq.Task) error {
	result, err := h.scheduler.Sweep(ctx)
	if err != nil {
		h.logger.Error("agenda sweep failed", zap.Error(err))
		return err
	}
	h.logger.Info("agenda sweep completed",
		zap.Int("opened", result.Opened),
		zap.Int("awaiting_confirmation", result.AwaitingConfirmation),
		zap.Int("auto_missed_records", result.AutoMissedRecords),
	)
	return nil
}
