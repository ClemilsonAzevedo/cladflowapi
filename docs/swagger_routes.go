package docs

import (
	"encoding/json"
	"strings"
)

type swaggerRoute struct {
	method  string
	path    string
	tag     string
	summary string
	access  string
	status  string
}

var currentRoutes = []swaggerRoute{
	{"GET", "/health", "Health", "Health check", "Público", "200"},
	{"POST", "/auth/login", "Auth", "Iniciar login do app", "Público; athlete/instructor", "200"},
	{"POST", "/auth/login/resend-code", "Auth", "Reenviar código de login do app", "Público; athlete/instructor", "200"},
	{"POST", "/auth/login/verify", "Auth", "Confirmar código de login do app", "Público; athlete/instructor", "200"},
	{"POST", "/auth/invitations/accept", "Auth", "Aceitar convite no app", "Público; athlete/instructor", "200"},
	{"POST", "/auth/web/login", "Auth", "Iniciar login do painel web", "Público; staff/master", "200"},
	{"POST", "/auth/web/login/resend-code", "Auth", "Reenviar código do painel web", "Público; staff/master", "200"},
	{"POST", "/auth/web/login/verify", "Auth", "Confirmar código do painel web", "Público; staff/master", "200"},
	{"POST", "/auth/web/invitations/accept", "Auth", "Aceitar convite do painel web", "Público; staff/master", "200"},
	{"POST", "/auth/web/forgot-password", "Auth", "Solicitar recuperação de senha web", "Público; staff/master", "200"},
	{"POST", "/auth/web/reset-password", "Auth", "Redefinir senha web", "Público; staff/master", "200"},
	{"POST", "/auth/superadmin/login", "Auth", "Iniciar login do superadmin", "Público; superadmin", "200"},
	{"POST", "/auth/superadmin/login/resend-code", "Auth", "Reenviar código do superadmin", "Público; superadmin", "200"},
	{"POST", "/auth/superadmin/login/verify", "Auth", "Confirmar código do superadmin", "Público; superadmin", "200"},
	{"POST", "/auth/superadmin/forgot-password", "Auth", "Solicitar recuperação de senha do superadmin", "Público; superadmin", "200"},
	{"POST", "/auth/superadmin/reset-password", "Auth", "Redefinir senha do superadmin", "Público; superadmin", "200"},
	{"POST", "/auth/refresh", "Auth", "Renovar tokens", "Público; refresh token", "200"},
	{"POST", "/auth/logout", "Auth", "Terminar sessão", "Público; refresh token", "200"},
	{"POST", "/auth/forgot-password", "Auth", "Solicitar recuperação de senha do app", "Público", "200"},
	{"POST", "/auth/reset-password", "Auth", "Redefinir senha do app", "Público", "200"},
	{"GET", "/auth/session", "Auth", "Consultar sessão atual", "Autenticado", "200"},
	{"GET", "/auth/sessions", "Auth", "Listar sessões", "Autenticado", "200"},
	{"POST", "/auth/logout-all-devices", "Auth", "Terminar sessões em dispositivos", "Autenticado", "200"},
	{"PATCH", "/auth/password", "Auth", "Alterar senha", "Autenticado", "200"},
	{"GET", "/admin/academy", "Academy", "Consultar academia atual", "staff/master; academia", "200"},
	{"PATCH", "/admin/academy", "Academy", "Atualizar academia", "staff/master; academia", "200"},
	{"POST", "/admin/academy", "Academy", "Criar academia inicial", "staff/master", "201"},
	{"GET", "/admin/locations", "Locations", "Listar unidades", "staff/master; academia", "200"},
	{"POST", "/admin/locations", "Locations", "Criar unidade", "staff/master; academia", "201"},
	{"GET", "/admin/locations/:id", "Locations", "Consultar unidade", "staff/master; academia", "200"},
	{"PATCH", "/admin/locations/:id", "Locations", "Atualizar unidade", "staff/master; academia", "200"},
	{"DELETE", "/admin/locations/:id", "Locations", "Remover unidade", "staff/master; academia", "204"},
	{"GET", "/admin/events", "Agenda", "Listar eventos", "staff/master; academia", "200"},
	{"POST", "/admin/events", "Agenda", "Criar evento", "staff/master; academia", "201"},
	{"GET", "/admin/events/:id", "Agenda", "Consultar evento", "staff/master; academia", "200"},
	{"PATCH", "/admin/events/:id", "Agenda", "Atualizar evento", "staff/master; academia", "200"},
	{"DELETE", "/admin/events/:id", "Agenda", "Remover evento", "staff/master; academia", "204"},
	{"POST", "/admin/events/:id/publish", "Agenda", "Publicar evento", "staff/master; academia", "200"},
	{"POST", "/admin/events/:id/cancel", "Agenda", "Cancelar evento", "staff/master; academia", "200"},
	{"POST", "/admin/events/:id/finalize", "Agenda", "Finalizar evento", "staff/master; academia", "200"},
	{"POST", "/admin/events/:id/open-check-in", "Agenda", "Abrir check-in", "staff/master; academia", "200"},
	{"GET", "/admin/events/:id/participants", "Participants", "Listar participantes", "staff/master; academia", "200"},
	{"POST", "/admin/events/:id/participants", "Participants", "Adicionar participante", "staff/master; academia", "201"},
	{"PATCH", "/admin/events/:id/participants/:participantID", "Participants", "Atualizar participante", "staff/master; academia", "200"},
	{"DELETE", "/admin/events/:id/participants/:participantID", "Participants", "Remover participante", "staff/master; academia", "204"},
	{"GET", "/admin/events/:id/attendance", "Attendance", "Listar presenças do evento", "staff/master; academia", "200"},
	{"GET", "/admin/attendance", "Attendance", "Listar fila de presenças", "staff/master; academia", "200"},
	{"PATCH", "/admin/attendance/:id/confirm", "Attendance", "Confirmar presença", "staff/master; academia", "200"},
	{"PATCH", "/admin/attendance/:id/justify", "Attendance", "Justificar ausência", "staff/master; academia", "200"},
	{"POST", "/admin/invitations", "Invitations", "Criar convite", "staff/master; academia", "201"},
	{"GET", "/admin/invitations", "Invitations", "Listar convites", "staff/master; academia", "200"},
	{"POST", "/admin/invitations/:id/resend", "Invitations", "Reenviar convite", "staff/master; academia", "200"},
	{"DELETE", "/admin/invitations/:id", "Invitations", "Revogar convite", "staff/master; academia", "200"},
	{"GET", "/admin/athletes", "People", "Listar atletas", "staff/master; academia", "200"},
	{"GET", "/admin/athletes/:id/billing", "Billing", "Consultar cobrança de atleta", "staff/master; academia", "200"},
	{"GET", "/admin/athletes/:id/attendance", "Attendance", "Listar presenças do atleta", "staff/master; academia", "200"},
	{"PATCH", "/admin/athletes/:id", "People", "Atualizar atleta", "staff/master; academia", "204"},
	{"POST", "/admin/athletes/:id/documents", "People", "Enviar documentos do atleta", "staff/master; academia", "201"},
	{"GET", "/admin/athletes/:athleteID/attendance/summary", "Attendance", "Consultar resumo de presenças", "staff/master; academia", "200"},
	{"GET", "/admin/instructors", "People", "Listar professores", "staff/master; academia", "200"},
	{"GET", "/admin/instructors/:id/attendance", "Attendance", "Listar presenças do professor", "staff/master; academia", "200"},
	{"PATCH", "/admin/instructors/:id", "People", "Atualizar professor", "staff/master; academia", "204"},
	{"POST", "/admin/instructors/promote-athlete", "People", "Promover atleta a professor", "staff/master; academia", "204"},
	{"GET", "/admin/staff", "People", "Listar staff", "staff/master; academia", "200"},
	{"GET", "/admin/billing/plans", "Billing", "Listar planos", "staff/master; academia", "200"},
	{"GET", "/admin/billing/overview", "Billing", "Consultar visão geral de cobrança", "staff/master; academia", "200"},
	{"POST", "/admin/billing/payments", "Billing", "Registar pagamento", "staff/master; academia", "201"},
	{"GET", "/admin/billing/payments/:id/proof", "Billing", "Exibir comprovativo", "staff/master; academia", "200"},
	{"GET", "/admin/billing/payments/:id/proof/download", "Billing", "Transferir comprovativo", "staff/master; academia", "200"},
	{"GET", "/admin/graduations", "Graduations", "Listar graduações", "staff/master; academia", "200"},
	{"POST", "/admin/graduations", "Graduations", "Criar graduação", "staff/master; academia", "201"},
	{"GET", "/admin/communications", "Communications", "Listar comunicações", "staff/master; academia", "200"},
	{"POST", "/admin/communications", "Communications", "Criar comunicação", "staff/master; academia", "201"},
	{"GET", "/admin/reports/metrics", "Reports", "Consultar métricas", "staff/master; academia", "200"},

	{"GET", "/me", "Athlete app", "Consultar perfil do atleta", "athlete; academia", "200"},
	{"GET", "/me/membership", "Athlete app", "Consultar membership", "athlete; academia", "200"},
	{"GET", "/me/locations", "Athlete app", "Listar unidades", "athlete; academia", "200"},
	{"GET", "/me/agenda", "Athlete app", "Listar agenda", "athlete; academia", "200"},
	{"GET", "/me/training/:id", "Athlete app", "Consultar treino", "athlete; academia", "200"},
	{"GET", "/me/instructors", "Athlete app", "Listar professores", "athlete; academia", "200"},
	{"GET", "/me/training/:id/attendance", "Athlete app", "Consultar presenças", "athlete; academia", "200"},
	{"POST", "/me/training/:id/attendance/mark", "Athlete app", "Marcar presença", "athlete; academia", "201"},
	{"GET", "/professor/me", "Instructor app", "Consultar perfil do professor", "instructor; academia", "200"},
	{"GET", "/professor/locations", "Instructor app", "Listar unidades", "instructor; academia", "200"},
	{"GET", "/professor/events", "Instructor app", "Listar eventos", "instructor; academia", "200"},
	{"GET", "/professor/events/:id", "Instructor app", "Consultar evento", "instructor; academia", "200"},
	{"GET", "/professor/events/:id/attendance", "Instructor app", "Listar presenças", "instructor; academia", "200"},
	{"POST", "/professor/events/:id/attendance/check-in", "Instructor app", "Marcar presença", "instructor; academia", "201"},
	{"PATCH", "/professor/attendance/:id/confirm", "Instructor app", "Confirmar presença", "instructor; academia", "200"},
	{"GET", "/superadmin/overview", "Superadmin", "Consultar visão geral", "superadmin", "200"},
	{"GET", "/superadmin/academies", "Superadmin", "Listar academias", "superadmin", "200"},
	{"POST", "/superadmin/academies", "Superadmin", "Criar academia", "superadmin", "201"},
	{"GET", "/superadmin/academies/:id", "Superadmin", "Consultar academia", "superadmin", "200"},
	{"PATCH", "/superadmin/academies/:id", "Superadmin", "Atualizar academia", "superadmin", "200"},
	{"POST", "/superadmin/academies/:id/staff", "Superadmin", "Criar membro staff", "superadmin", "201"},
	{"PATCH", "/superadmin/academies/:id/staff/:staffID/status", "Superadmin", "Atualizar estado do staff", "superadmin", "200"},
	{"POST", "/superadmin/academies/:id/locations", "Superadmin", "Criar unidade", "superadmin", "201"},
	{"PATCH", "/superadmin/academies/:id/locations/:locationID", "Superadmin", "Atualizar unidade", "superadmin", "200"},
	{"POST", "/superadmin/academies/:id/plans", "Superadmin", "Criar plano", "superadmin", "201"},
	{"PATCH", "/superadmin/academies/:id/plans/:planID", "Superadmin", "Atualizar plano", "superadmin", "200"},
	{"GET", "/superadmin/users", "Superadmin", "Listar utilizadores", "superadmin", "200"},
	{"PATCH", "/superadmin/users/:id/status", "Superadmin", "Atualizar estado do utilizador", "superadmin", "200"},
}

func currentSwaggerJSON() string {
	var document map[string]any
	if err := json.Unmarshal([]byte(swaggerJSON), &document); err != nil {
		return swaggerJSON
	}

	paths := make(map[string]any)
	tags := make(map[string]struct{})
	for _, route := range currentRoutes {
		path := swaggerPath(route.path)
		operations, ok := paths[path].(map[string]any)
		if !ok {
			operations = make(map[string]any)
			paths[path] = operations
		}

		parameters := make([]any, 0)
		for _, segment := range strings.Split(route.path, "/") {
			if strings.HasPrefix(segment, ":") {
				parameters = append(parameters, map[string]any{
					"in": "path", "name": strings.TrimPrefix(segment, ":"), "required": true, "type": "string",
				})
			}
		}
		if route.method == "POST" || route.method == "PATCH" {
			parameters = append(parameters, map[string]any{
				"in": "body", "name": "body", "required": false, "schema": map[string]any{"type": "object"},
			})
		}

		operation := map[string]any{
			"tags":        []string{route.tag},
			"summary":     route.summary,
			"description": "Acesso: " + route.access + ". Consulte a seção Rotas do README.md para a referência da API.",
			"parameters":  parameters,
			"responses": map[string]any{
				route.status: map[string]any{"description": "Operação concluída."},
				"400":        map[string]any{"description": "Entrada inválida ou regra de validação."},
				"401":        map[string]any{"description": "Sessão ausente, inválida ou expirada."},
				"403":        map[string]any{"description": "Papel ou origem não autorizado."},
			},
		}
		if strings.HasPrefix(route.access, "Público") {
			operation["security"] = []any{}
		}
		operations[strings.ToLower(route.method)] = operation
		tags[route.tag] = struct{}{}
	}

	document["paths"] = paths
	document["definitions"] = map[string]any{}
	document["tags"] = make([]map[string]string, 0, len(tags))
	for _, route := range currentRoutes {
		if _, ok := tags[route.tag]; ok {
			document["tags"] = append(document["tags"].([]map[string]string), map[string]string{"name": route.tag})
			delete(tags, route.tag)
		}
	}

	encoded, err := json.Marshal(document)
	if err != nil {
		return swaggerJSON
	}
	return string(encoded)
}

func swaggerPath(path string) string {
	parts := strings.Split(path, "/")
	for index, part := range parts {
		if strings.HasPrefix(part, ":") {
			parts[index] = "{" + strings.TrimPrefix(part, ":") + "}"
		}
	}
	return strings.Join(parts, "/")
}
