package routes

import (
	"context"

	apiHandlers "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/handlers"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	v1routes "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/routes/v1"
	academyhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/adapters/http/academy"
	locationhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/adapters/http/location"
	superadminhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/adapters/http"
	authhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/http/auth"
	invitationhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/http/invitations"
	healthhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/health/adapters/http"
	peoplehandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/adapters/http"
	agendahandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/http/agenda"
	attendancehandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/adapters/http/attendance"
	"github.com/gofiber/fiber/v3"
)

type Handlers struct {
	Health         *healthhandler.Handler
	Auth           *authhandler.Handler // app
	AuthWeb        *authhandler.Handler // web
	AuthSuperAdmin *authhandler.Handler
	Invitations    *invitationhandler.Handler
	People         *peoplehandler.Handler
	Academy        *academyhandler.Handler
	Location       *locationhandler.Handler
	Agenda         *agendahandler.Handler
	Participants   *agendahandler.ParticipantsHandler
	Attendance     *attendancehandler.Handler
	SuperAdmin     *superadminhandler.Handler
	Docs           *apiHandlers.SwaggerHandler
	FindRoleByUser func(ctx context.Context, userID string) (string, error)
}

func Register(app *fiber.App, handlers Handlers, tokenVerifier middleware.TokenVerifier, apiMiddleware ...fiber.Handler) {
	registerRootRoutes(app, handlers.Docs)

	v1 := app.Group("/v1")
	for _, handler := range apiMiddleware {
		v1.Use(handler)
	}

	v1routes.Register(v1, v1routes.Handlers{
		Health:         handlers.Health,
		Auth:           handlers.Auth,
		AuthWeb:        handlers.AuthWeb,
		AuthSuperAdmin: handlers.AuthSuperAdmin,
		Invitations:    handlers.Invitations,
		People:         handlers.People,
		Academy:        handlers.Academy,
		Location:       handlers.Location,
		Agenda:         handlers.Agenda,
		Participants:   handlers.Participants,
		Attendance:     handlers.Attendance,
		SuperAdmin:     handlers.SuperAdmin,
		FindRoleByUser: handlers.FindRoleByUser,
	}, tokenVerifier)
}
