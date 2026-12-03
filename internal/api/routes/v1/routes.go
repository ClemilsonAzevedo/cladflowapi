package v1

import (
	"context"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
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
	Auth           *authhandler.Handler // app (instructor + athlete)
	AuthWeb        *authhandler.Handler // web (staff + master)
	AuthSuperAdmin *authhandler.Handler
	Invitations    *invitationhandler.Handler
	People         *peoplehandler.Handler
	Academy        *academyhandler.Handler
	Location       *locationhandler.Handler
	Agenda         *agendahandler.Handler
	Participants   *agendahandler.ParticipantsHandler
	Attendance     *attendancehandler.Handler
	SuperAdmin     *superadminhandler.Handler

	// FindRoleByUser é injectado aqui para o middleware RequireRole poder
	// verificar o papel sem dependência circular em infra.
	FindRoleByUser func(ctx context.Context, userID string) (string, error)
}

func Register(api fiber.Router, handlers Handlers, tokenVerifier middleware.TokenVerifier) {
	registerPublic(api, handlers)
	registerAuth(api, handlers, tokenVerifier)
	registerAdmin(api, handlers, tokenVerifier)
	registerSuperAdmin(api, handlers, tokenVerifier)
	registerApp(api, handlers, tokenVerifier)
	registerProfessor(api, handlers, tokenVerifier)
}

// registerPublic — rotas sem autenticação.
func registerPublic(api fiber.Router, handlers Handlers) {
	api.Get("/health", handlers.Health.Get)

	// Rotas de auth partilhadas (refresh, logout, recuperação de password).
	auth := api.Group("/auth")
	auth.Post("/refresh", handlers.Auth.Refresh)
	auth.Post("/logout", handlers.Auth.Logout)
	auth.Post("/forgot-password", handlers.Auth.ForgotPassword)
	auth.Post("/reset-password", handlers.Auth.ResetPassword)

	// Login do app — só instructor e athlete passam.
	auth.Post("/login", handlers.Auth.Login)
	auth.Post("/login/resend-code", handlers.Auth.ResendLoginCode)
	auth.Post("/login/verify", handlers.Auth.LoginVerify)
	auth.Post("/invitations/accept", handlers.Auth.AcceptInvitation)

	// Login do web — só staff e master passam.
	authWeb := api.Group("/auth/web")
	authWeb.Post("/login", handlers.AuthWeb.Login)
	authWeb.Post("/login/resend-code", handlers.AuthWeb.ResendLoginCode)
	authWeb.Post("/login/verify", handlers.AuthWeb.LoginVerify)
	authWeb.Post("/invitations/accept", handlers.AuthWeb.AcceptInvitation)
	authWeb.Post("/forgot-password", handlers.AuthWeb.ForgotPassword)
	authWeb.Post("/reset-password", handlers.AuthWeb.ResetPassword)

	// Login do painel interno — só superadmin passa.
	authSuperAdmin := api.Group("/auth/superadmin")
	authSuperAdmin.Post("/login", handlers.AuthSuperAdmin.Login)
	authSuperAdmin.Post("/login/resend-code", handlers.AuthSuperAdmin.ResendLoginCode)
	authSuperAdmin.Post("/login/verify", handlers.AuthSuperAdmin.LoginVerify)
	authSuperAdmin.Post("/forgot-password", handlers.AuthSuperAdmin.ForgotPassword)
	authSuperAdmin.Post("/reset-password", handlers.AuthSuperAdmin.ResetPassword)

}

// registerAuth — rotas de sessão que exigem autenticação mas não papel específico.
func registerAuth(api fiber.Router, handlers Handlers, tokenVerifier middleware.TokenVerifier) {
	protected := api.Group("", middleware.RequireAuth(tokenVerifier))

	auth := protected.Group("/auth")
	auth.Get("/session", handlers.Auth.GetSession)
	auth.Get("/sessions", handlers.Auth.ListSessions)
	auth.Post("/logout-all-devices", handlers.Auth.LogoutAll)
	auth.Patch("/password", handlers.Auth.ChangePassword)
}

// registerAdmin — rotas do painel web. Exigem papel staff ou master.
func registerAdmin(api fiber.Router, handlers Handlers, tokenVerifier middleware.TokenVerifier) {
	admin := api.Group("/admin",
		middleware.RequireAuth(tokenVerifier),
		middleware.RequireRole(handlers.FindRoleByUser, "staff", "master"),
		middleware.RequireAcademy(),
	)

	admin.Get("/academy", handlers.Academy.Get)
	admin.Patch("/academy", handlers.Academy.Update)

	admin.Get("/locations", handlers.Location.ListForCurrentAcademy)
	admin.Post("/locations", handlers.Location.Create)
	admin.Get("/locations/:id", handlers.Location.Get)
	admin.Patch("/locations/:id", handlers.Location.Update)
	admin.Delete("/locations/:id", handlers.Location.Delete)

	admin.Get("/events", handlers.Agenda.List)
	admin.Post("/events", handlers.Agenda.Create)
	admin.Get("/events/:id", handlers.Agenda.Get)
	admin.Patch("/events/:id", handlers.Agenda.Update)
	admin.Delete("/events/:id", handlers.Agenda.Delete)
	admin.Post("/events/:id/publish", handlers.Agenda.Publish)
	admin.Post("/events/:id/cancel", handlers.Agenda.Cancel)
	admin.Post("/events/:id/finalize", handlers.Agenda.Finalize)
	admin.Post("/events/:id/open-check-in", handlers.Agenda.OpenCheckIn)
	admin.Get("/events/:id/participants", handlers.Participants.List)
	admin.Post("/events/:id/participants", handlers.Participants.Add)
	admin.Patch("/events/:id/participants/:participantID", handlers.Participants.Update)
	admin.Delete("/events/:id/participants/:participantID", handlers.Participants.Remove)
	admin.Get("/events/:id/attendance", handlers.Attendance.ListByEvent)

	admin.Get("/attendance", handlers.Attendance.ListQueue)
	admin.Patch("/attendance/:id/confirm", handlers.Attendance.Confirm)
	admin.Patch("/attendance/:id/justify", handlers.Attendance.Justify)

	admin.Post("/invitations", handlers.Invitations.Create)
	admin.Get("/invitations", handlers.Invitations.List)
	admin.Post("/invitations/:id/resend", handlers.Invitations.Resend)
	admin.Delete("/invitations/:id", handlers.Invitations.Revoke)

	admin.Get("/athletes", handlers.People.ListAthletes)
	admin.Get("/athletes/:id/billing", handlers.People.GetAthleteBilling)
	admin.Get("/athletes/:id/attendance", handlers.Attendance.ListByAthlete)
	admin.Patch("/athletes/:id", handlers.People.UpdateAthlete)
	admin.Post("/athletes/:id/documents", handlers.People.UploadAthleteDocuments)
	admin.Get("/athletes/:athleteID/attendance/summary", handlers.Attendance.AthleteSummary)

	admin.Get("/instructors", handlers.People.ListInstructors)
	admin.Get("/instructors/:id/attendance", handlers.Attendance.ListByInstructor)
	admin.Patch("/instructors/:id", handlers.People.UpdateInstructor)
	admin.Post("/instructors/promote-athlete", handlers.People.PromoteAthlete)

	admin.Get("/staff", handlers.People.ListStaff)

	admin.Get("/billing/plans", handlers.People.ListPlans)
	admin.Get("/billing/overview", handlers.People.GetBillingOverview)
	admin.Post("/billing/payments", handlers.People.RegisterPayment)
	admin.Get("/billing/payments/:id/proof", handlers.People.ViewPaymentProof)
	admin.Get("/billing/payments/:id/proof/download", handlers.People.DownloadPaymentProof)

	admin.Get("/graduations", handlers.People.ListGraduations)
	admin.Post("/graduations", handlers.People.CreateGraduation)

	admin.Get("/communications", handlers.People.ListCommunications)
	admin.Post("/communications", handlers.People.CreateCommunication)

	admin.Get("/reports/metrics", handlers.People.ListReportMetrics)

	// Bootstrap: criar academia (ainda não tem academia, não passa RequireAcademy).
	// Registado separadamente sem o middleware de tenant.
	apiBootstrap := api.Group("/admin",
		middleware.RequireAuth(tokenVerifier),
		middleware.RequireRole(handlers.FindRoleByUser, "staff", "master"),
	)
	apiBootstrap.Post("/academy", handlers.Academy.Create)
}

func registerSuperAdmin(api fiber.Router, handlers Handlers, tokenVerifier middleware.TokenVerifier) {
	superAdmin := api.Group("/superadmin",
		middleware.RequireAuth(tokenVerifier),
		middleware.RequireRole(handlers.FindRoleByUser, "superadmin"),
	)

	superAdmin.Get("/overview", handlers.SuperAdmin.Overview)
	superAdmin.Get("/academies", handlers.SuperAdmin.ListAcademies)
	superAdmin.Post("/academies", handlers.SuperAdmin.CreateAcademy)
	superAdmin.Get("/academies/:id", handlers.SuperAdmin.GetAcademy)
	superAdmin.Patch("/academies/:id", handlers.SuperAdmin.UpdateAcademy)

	superAdmin.Post("/academies/:id/staff", handlers.SuperAdmin.CreateStaff)
	superAdmin.Patch("/academies/:id/staff/:staffID/status", handlers.SuperAdmin.UpdateStaffStatus)

	superAdmin.Post("/academies/:id/locations", handlers.SuperAdmin.CreateLocation)
	superAdmin.Patch("/academies/:id/locations/:locationID", handlers.SuperAdmin.UpdateLocation)

	superAdmin.Post("/academies/:id/plans", handlers.SuperAdmin.CreatePlan)
	superAdmin.Patch("/academies/:id/plans/:planID", handlers.SuperAdmin.UpdatePlan)

	superAdmin.Get("/users", handlers.SuperAdmin.ListUsers)
	superAdmin.Patch("/users/:id/status", handlers.SuperAdmin.UpdateUserStatus)
}

// registerApp — rotas do app mobile para atletas. Exigem papel athlete.
func registerApp(api fiber.Router, handlers Handlers, tokenVerifier middleware.TokenVerifier) {
	me := api.Group("/me",
		middleware.RequireAuth(tokenVerifier),
		middleware.RequireRole(handlers.FindRoleByUser, "athlete"),
		middleware.RequireAcademy(),
	)

	me.Get("", handlers.People.GetAthleteProfile)
	me.Get("/membership", handlers.People.GetAthleteMembership)
	me.Get("/locations", handlers.Location.ListForCurrentAcademy)
	me.Get("/agenda", handlers.Agenda.List)
	me.Get("/training/:id", handlers.Agenda.Get)
	me.Get("/instructors", handlers.People.ListInstructors)
	me.Get("/training/:id/attendance", handlers.Attendance.ListByEvent)
	me.Post("/training/:id/attendance/mark", handlers.Attendance.CheckIn)
}

// registerProfessor — rotas do app mobile para professores. Exigem papel instructor.
func registerProfessor(api fiber.Router, handlers Handlers, tokenVerifier middleware.TokenVerifier) {
	professor := api.Group("/professor",
		middleware.RequireAuth(tokenVerifier),
		middleware.RequireRole(handlers.FindRoleByUser, "instructor"),
		middleware.RequireAcademy(),
	)

	professor.Get("/me", handlers.People.GetInstructorProfile)
	professor.Get("/locations", handlers.Location.ListForCurrentAcademy)
	professor.Get("/events", handlers.Agenda.List)
	professor.Get("/events/:id", handlers.Agenda.Get)
	professor.Get("/events/:id/attendance", handlers.Attendance.ListByEvent)
	professor.Post("/events/:id/attendance/check-in", handlers.Attendance.CheckIn)
	professor.Patch("/attendance/:id/confirm", handlers.Attendance.Confirm)
}
