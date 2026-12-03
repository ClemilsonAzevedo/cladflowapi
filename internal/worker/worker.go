package worker

import (
	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	agendarepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/postgres/agenda"
	attendancerepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/postgres/attendance"
	agendatasks "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/tasks/agenda"
	recurrenceservice "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/recurrence"
	agendausecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/usecase"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/postgres"
	asynqworker "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/queue/asynq"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const AgendaSweepCron = "@every 1m"

type Worker struct {
	db        *gorm.DB
	server    *asynq.Server
	scheduler *asynq.Scheduler
	mux       *asynq.ServeMux
	logger    *zap.Logger
}

func New(cfg config.Config, logger *zap.Logger) (*Worker, error) {
	db, err := postgres.New(cfg)
	if err != nil {
		return nil, err
	}

	eventRepository := agendarepo.NewEventRepository(db)
	participantRepository := agendarepo.NewParticipantRepository(db)
	attendanceQueryRepository := agendarepo.NewAttendanceQueryRepository(db)
	attendanceRepository := attendancerepo.NewRepository(db)
	recurrenceService := recurrenceservice.New()

	server := asynqworker.NewServer(cfg)
	scheduler := asynqworker.NewScheduler(cfg)
	mux := asynq.NewServeMux()
	agendaScheduler := agendausecase.NewScheduler(
		eventRepository,
		participantRepository,
		attendanceRepository,
		attendanceQueryRepository,
		recurrenceService,
	)

	mux.Handle(
		agendatasks.TaskAgendaSweep,
		agendatasks.NewSweepHandler(agendaScheduler, logger),
	)

	return &Worker{
		db:        db,
		server:    server,
		scheduler: scheduler,
		mux:       mux,
		logger:    logger,
	}, nil
}

func (w *Worker) Run() error {
	sweep := agendatasks.NewSweepTask()
	if _, err := w.scheduler.Register(AgendaSweepCron, sweep); err != nil {
		return err
	}
	go func() {
		if err := w.scheduler.Run(); err != nil {
			w.logger.Error("asynq scheduler stopped", zap.Error(err))
		}
	}()
	return w.server.Run(w.mux)
}

func (w *Worker) Shutdown() {
	if w.scheduler != nil {
		w.scheduler.Shutdown()
	}
	if w.server != nil {
		w.server.Shutdown()
	}
	if w.db != nil {
		if sqlDB, err := w.db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}
}
