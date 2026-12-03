package api

import (
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/cmd/config"
	apiHandlers "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/handlers"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/routes"
	academyhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/adapters/http/academy"
	locationhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/adapters/http/location"
	academyrepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/adapters/postgres"
	academyusecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/usecase"
	superadminhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/adapters/http"
	superadminrepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/adapters/postgres"
	superadminusecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/usecase"
	authhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/http/auth"
	invitationhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/http/invitations"
	authrepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/postgres"
	codeservice "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/services/code"
	notifierservice "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/services/notifier"
	passwordservice "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/services/password"
	throttleservice "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/services/throttle"
	tokenservice "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/services/token"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/usecase"
	healthhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/health/adapters/http"
	healthrepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/health/adapters/postgres"
	healthusecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/health/usecase"
	peoplehandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/adapters/http"
	peoplerepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/adapters/postgres"
	peopleusecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/usecase"
	agendahandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/http/agenda"
	attendancehandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/http/attendance"
	agendarepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/postgres/agenda"
	attendancerepo "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/postgres/attendance"
	recurrenceservice "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/recurrence"
	agendausecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/usecase"
	geoservice "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/geo"
	attendanceusecase "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/usecase"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/postgres"
	asynqworker "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/queue/asynq"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/redis"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/uid"
	"github.com/gofiber/fiber/v3"
	"github.com/hibiken/asynq"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type API struct {
	app         *fiber.App
	db          *gorm.DB
	redis       *goredis.Client
	asynqClient *asynq.Client
}

func New(cfg config.Config, logger *zap.Logger) *API {
	db, dbErr := postgres.New(cfg)
	if dbErr != nil {
		logger.Warn("database unavailable at startup", zap.Error(dbErr))
	}

	redisClient, redisErr := redis.New(cfg)
	if redisErr != nil {
		logger.Warn("redis unavailable at startup", zap.Error(redisErr))
	}

	asynqClient := asynqworker.NewClient(cfg)

	healthRepository := healthrepo.NewRepository(db, redisClient)

	userRepository := authrepo.NewUserRepository(db)
	loginCodeRepository := authrepo.NewLoginCodeRepository(db)
	sessionRepository := authrepo.NewSessionRepository(db)
	invitationRepository := authrepo.NewInvitationRepository(db)

	academyRepository := academyrepo.NewAcademyRepository(db)
	locationRepository := academyrepo.NewLocationRepository(db)

	eventRepository := agendarepo.NewEventRepository(db)
	participantRepository := agendarepo.NewParticipantRepository(db)
	attendanceQueryRepository := agendarepo.NewAttendanceQueryRepository(db)

	attendanceRepository := attendancerepo.NewRepository(db)
	peopleRepository := peoplerepo.NewRepository(db)
	superAdminRepository := superadminrepo.NewRepository(db)

	passwordSvc := passwordservice.New()
	tokenSvc := tokenservice.New(cfg.JWT.Secret, cfg.JWT.Expiration)
	codeSvc := codeservice.New()
	geoSvc := geoservice.New()
	recurrenceSvc := recurrenceservice.New()
	notifierSvc := notifierservice.New(
		notifierservice.Config{
			Host:      cfg.SMTP.Host,
			Port:      cfg.SMTP.Port,
			User:      cfg.SMTP.User,
			Password:  cfg.SMTP.Password,
			FromEmail: cfg.SMTP.FromEmail,
			FromName:  cfg.SMTP.FromName,
			UseTLS:    cfg.SMTP.UseTLS,
		}, logger,
	)
	throttleSvc := throttleservice.NewLoginThrottler(
		redisClient,
		cfg.Auth.LoginMaxAttemptsOrDefault(),
		time.Duration(cfg.Auth.LoginBlockMinutesOrDefault())*time.Minute,
	)

	healthUC := healthusecase.New(
		healthusecase.Metadata{
			Service: cfg.App.Name,
			Env:     cfg.App.Env,
			Version: cfg.App.Version,
		}, healthRepository, asynqClient,
	)

	authUC := usecase.New(
		userRepository,
		loginCodeRepository,
		sessionRepository,
		invitationRepository,
		academyRepository,
		passwordSvc,
		tokenSvc,
		codeSvc,
		notifierSvc,
		throttleSvc,
	)

	academyUC := academyusecase.New(academyRepository)
	locationUC := academyusecase.NewLocation(locationRepository, academyRepository)
	eventUC := agendausecase.NewEvent(eventRepository, participantRepository, attendanceQueryRepository, recurrenceSvc)
	participantUC := agendausecase.NewParticipant(eventRepository, participantRepository)
	attendanceUC := attendanceusecase.New(attendanceRepository, eventRepository, locationRepository, geoSvc)
	peopleUC := peopleusecase.New(peopleRepository)
	superAdminUC := superadminusecase.New(superAdminRepository, passwordSvc, uid.New)
	server := newServer(
		cfg, logger, routes.Handlers{
			Health: healthhandler.New(healthUC),
			Auth: authhandler.New(
				authUC,
				tokenSvc.HashToken,
				logger,
				cfg.Auth.AllowedOrigins,
				cfg.App.Env != "development",
				"instructor",
				"athlete",
			),
			AuthWeb: authhandler.New(
				authUC,
				tokenSvc.HashToken,
				logger,
				cfg.Auth.AllowedOrigins,
				cfg.App.Env != "development",
				"staff",
				"master",
			),
			AuthSuperAdmin: authhandler.New(
				authUC,
				tokenSvc.HashToken,
				logger,
				cfg.Auth.AllowedOrigins,
				cfg.App.Env != "development",
				"superadmin",
			),
			Invitations:    invitationhandler.New(authUC),
			People:         peoplehandler.New(peopleUC, cfg.App.UploadDir),
			Academy:        academyhandler.New(academyUC),
			Location:       locationhandler.New(locationUC),
			Agenda:         agendahandler.New(eventUC),
			Participants:   agendahandler.NewParticipants(participantUC),
			Attendance:     attendancehandler.New(attendanceUC),
			SuperAdmin:     superadminhandler.New(superAdminUC),
			Docs:           apiHandlers.NewSwaggerHandler("/docs"),
			FindRoleByUser: userRepository.FindRoleByUser,
		}, tokenSvc, redisClient,
	)

	return &API{
		app:         server,
		db:          db,
		redis:       redisClient,
		asynqClient: asynqClient,
	}
}

func (a *API) Listen(address string) error {
	return a.app.Listen(address)
}

func (a *API) Close() {
	if a.db != nil {
		if sqlDB, err := a.db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}
	if a.redis != nil {
		_ = a.redis.Close()
	}
	if a.asynqClient != nil {
		_ = a.asynqClient.Close()
	}
}
