package docs

import "github.com/swaggo/swag"

const swaggerJSON = `{
  "swagger": "2.0",
  "info": {
    "title": "CladFlow API",
    "version": "v1",
    "description": "CladFlow API — gestão de academias de BJJ."
  },
  "basePath": "/v1",
  "consumes": ["application/json"],
  "produces": ["application/json"],
  "tags": [
    { "name": "Health" },
    { "name": "Auth" },
    { "name": "Academies" },
    { "name": "Locations" },
    { "name": "Agenda", "description": "Eventos: treinos, competições, seminários, exames, eventos gerais e bloqueios." },
    { "name": "Participants", "description": "Elegibilidade e inscrição de participantes nos eventos." },
    { "name": "Attendance", "description": "Presenças com check-in GPS e validação por professor." }
  ],
  "security": [{ "Bearer": [] }],
  "paths": {
    "/health": {
      "get": {
        "tags": ["Health"],
        "summary": "Health check",
        "security": [],
        "responses": {
          "200": { "description": "OK" }
        }
      }
    },
    "/auth/login": {
      "post": {
        "tags": ["Auth"],
        "summary": "Inicia login (envia OTP)",
        "security": [],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/LoginRequest" } }
        ],
        "responses": {
          "200": { "description": "OTP gerado" },
          "401": { "description": "Credenciais inválidas" }
        }
      }
    },
    "/auth/login/verify": {
      "post": {
        "tags": ["Auth"],
        "summary": "Confirma OTP e cria sessão",
        "security": [],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/LoginVerifyRequest" } }
        ],
        "responses": {
          "200": { "description": "Sessão criada" },
          "422": { "description": "OTP inválido" }
        }
      }
    },
    "/auth/refresh": {
      "post": {
        "tags": ["Auth"],
        "summary": "Roda access + refresh token",
        "security": [],
        "responses": {
          "200": { "description": "Tokens renovados" },
          "401": { "description": "Sessão inválida" }
        }
      }
    },
    "/auth/logout": {
      "post": {
        "tags": ["Auth"],
        "summary": "Revoga sessão actual",
        "security": [],
        "responses": {
          "200": { "description": "OK" }
        }
      }
    },
    "/auth/forgot-password": {
      "post": {
        "tags": ["Auth"],
        "summary": "Inicia recuperação de palavra-passe (envia OTP por email)",
        "description": "Resposta é sempre 200 mesmo se o email não existir (anti-enumeration).",
        "security": [],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/ForgotPasswordRequest" } }
        ],
        "responses": {
          "200": { "description": "OTP enviado (ou silenciosamente ignorado)" }
        }
      }
    },
    "/auth/reset-password": {
      "post": {
        "tags": ["Auth"],
        "summary": "Confirma OTP de recuperação e define nova palavra-passe",
        "description": "Em sucesso, todas as sessões activas do utilizador são revogadas.",
        "security": [],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/ResetPasswordRequest" } }
        ],
        "responses": {
          "200": { "description": "Palavra-passe atualizada" },
          "400": { "description": "VALIDATION_ERROR | PASSWORD_TOO_WEAK" },
          "422": { "description": "INVALID_OTP" }
        }
      }
    },
    "/auth/sessions": {
      "get": {
        "tags": ["Auth"],
        "summary": "Lista dispositivos/sessões activas do utilizador autenticado",
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/SessionListEnvelope" } },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/auth/logout-all-devices": {
      "post": {
        "tags": ["Auth"],
        "summary": "Revoga todas as sessões do utilizador",
        "description": "Por defeito mantém a sessão actual. Para revogar tudo (incluindo a actual), enviar { \"includeCurrent\": true }.",
        "parameters": [
          { "in": "body", "name": "body", "schema": { "$ref": "#/definitions/LogoutAllRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/LogoutAllResponse" } },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/auth/session": {
      "get": {
        "tags": ["Auth"],
        "summary": "Devolve sessão actual",
        "security": [{ "Bearer": [] }],
        "responses": {
          "200": { "description": "OK" },
          "401": { "description": "Sessão expirada" }
        }
      }
    },
    "/academies": {
      "post": {
        "tags": ["Academies"],
        "summary": "Cria uma academia",
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CreateAcademyRequest" } }
        ],
        "responses": {
          "201": {
            "description": "Academia criada",
            "schema": { "$ref": "#/definitions/AcademyEnvelope" }
          },
          "400": { "description": "VALIDATION_ERROR ou INVALID_COORDINATE" },
          "409": { "description": "SLUG_ALREADY_USED" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/academies/{id}": {
      "get": {
        "tags": ["Academies"],
        "summary": "Devolve uma academia por ID",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/AcademyEnvelope" } },
          "400": { "description": "VALIDATION_ERROR" },
          "404": { "description": "ACADEMY_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      },
      "patch": {
        "tags": ["Academies"],
        "summary": "Actualiza campos de uma academia",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/UpdateAcademyRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/AcademyEnvelope" } },
          "400": { "description": "VALIDATION_ERROR" },
          "404": { "description": "ACADEMY_NOT_FOUND" },
          "409": { "description": "SLUG_ALREADY_USED" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/academies/{academyID}/locations": {
      "get": {
        "tags": ["Locations"],
        "summary": "Lista locais de uma academia",
        "parameters": [
          { "in": "path", "name": "academyID", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/LocationListEnvelope" } },
          "404": { "description": "ACADEMY_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/locations": {
      "post": {
        "tags": ["Locations"],
        "summary": "Cria um local vinculado a uma academia",
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CreateLocationRequest" } }
        ],
        "responses": {
          "201": { "description": "Local criado", "schema": { "$ref": "#/definitions/LocationEnvelope" } },
          "400": { "description": "VALIDATION_ERROR ou INVALID_COORDINATE" },
          "404": { "description": "ACADEMY_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/locations/{id}": {
      "get": {
        "tags": ["Locations"],
        "summary": "Devolve um local por ID",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/LocationEnvelope" } },
          "404": { "description": "LOCATION_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      },
      "patch": {
        "tags": ["Locations"],
        "summary": "Actualiza campos de um local",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/UpdateLocationRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/LocationEnvelope" } },
          "400": { "description": "VALIDATION_ERROR" },
          "404": { "description": "LOCATION_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      },
      "delete": {
        "tags": ["Locations"],
        "summary": "Elimina um local",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "204": { "description": "Local eliminado" },
          "404": { "description": "LOCATION_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events": {
      "post": {
        "tags": ["Agenda"],
        "summary": "Cria um evento (status=draft)",
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CreateEventRequest" } }
        ],
        "responses": {
          "201": { "description": "Criado", "schema": { "$ref": "#/definitions/EventEnvelope" } },
          "400": { "description": "VALIDATION_ERROR | END_BEFORE_START | LOCATION_REQUIRED" },
          "503": { "description": "SERVICE_UNAVAILABLE" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      },
      "get": {
        "tags": ["Agenda"],
        "summary": "Lista eventos com filtros (escopo: academia do JWT)",
        "parameters": [
          { "in": "query", "name": "from", "type": "string", "format": "date-time" },
          { "in": "query", "name": "to", "type": "string", "format": "date-time" },
          { "in": "query", "name": "type", "type": "string", "enum": ["training","competition","seminar","graduation_exam","general_event","block"] },
          { "in": "query", "name": "status", "type": "string", "enum": ["draft","scheduled","open_for_check_in","in_progress","awaiting_confirmation","finalized","cancelled"] },
          { "in": "query", "name": "location_id", "type": "integer", "format": "int64" },
          { "in": "query", "name": "instructor_id", "type": "integer", "format": "int64" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/EventListEnvelope" } },
          "400": { "description": "VALIDATION_ERROR" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}": {
      "get": {
        "tags": ["Agenda"],
        "summary": "Obtém detalhe de um evento (com participantes)",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/EventDetailEnvelope" } },
          "404": { "description": "EVENT_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      },
      "patch": {
        "tags": ["Agenda"],
        "summary": "Atualiza evento (bloqueado em finalized/cancelled)",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/UpdateEventRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/EventEnvelope" } },
          "400": { "description": "VALIDATION_ERROR | END_BEFORE_START | LOCATION_REQUIRED" },
          "404": { "description": "EVENT_NOT_FOUND" },
          "409": { "description": "INVALID_STATUS_TRANSITION" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      },
      "delete": {
        "tags": ["Agenda"],
        "summary": "Soft delete do evento",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "204": { "description": "Eliminado" },
          "404": { "description": "EVENT_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}/publish": {
      "post": {
        "tags": ["Agenda"],
        "summary": "Publica (draft → scheduled)",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "schema": { "$ref": "#/definitions/TransitionRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/EventEnvelope" } },
          "404": { "description": "EVENT_NOT_FOUND" },
          "409": { "description": "INVALID_STATUS_TRANSITION" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}/cancel": {
      "post": {
        "tags": ["Agenda"],
        "summary": "Cancela (qualquer estado não-final → cancelled)",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "schema": { "$ref": "#/definitions/TransitionRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/EventEnvelope" } },
          "404": { "description": "EVENT_NOT_FOUND" },
          "409": { "description": "INVALID_STATUS_TRANSITION" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}/finalize": {
      "post": {
        "tags": ["Agenda"],
        "summary": "Finaliza (awaiting_confirmation → finalized)",
        "description": "Falha com 409 PENDING_ATTENDANCE se houver presenças em pending ou location_validated.",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "schema": { "$ref": "#/definitions/TransitionRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/EventEnvelope" } },
          "404": { "description": "EVENT_NOT_FOUND" },
          "409": { "description": "INVALID_STATUS_TRANSITION | PENDING_ATTENDANCE" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}/open-check-in": {
      "post": {
        "tags": ["Agenda"],
        "summary": "Abre check-in manualmente (override do worker)",
        "description": "scheduled → open_for_check_in. Cria attendance_records pending para enrolled.",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "schema": { "$ref": "#/definitions/TransitionRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/EventEnvelope" } },
          "404": { "description": "EVENT_NOT_FOUND" },
          "409": { "description": "INVALID_STATUS_TRANSITION" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}/participants": {
      "get": {
        "tags": ["Participants"],
        "summary": "Lista participantes do evento",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/ParticipantListEnvelope" } },
          "404": { "description": "EVENT_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      },
      "post": {
        "tags": ["Participants"],
        "summary": "Adiciona participante",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/AddParticipantRequest" } }
        ],
        "responses": {
          "201": { "description": "Criado", "schema": { "$ref": "#/definitions/ParticipantEnvelope" } },
          "400": { "description": "VALIDATION_ERROR | CAPACITY_EXCEEDED" },
          "404": { "description": "EVENT_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}/participants/{participantID}": {
      "patch": {
        "tags": ["Participants"],
        "summary": "Atualiza eligibility/responsabilidade",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "path", "name": "participantID", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/UpdateParticipantRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/ParticipantEnvelope" } },
          "400": { "description": "VALIDATION_ERROR | CAPACITY_EXCEEDED" },
          "404": { "description": "PARTICIPANT_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      },
      "delete": {
        "tags": ["Participants"],
        "summary": "Remove participante",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "path", "name": "participantID", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "204": { "description": "Removido" },
          "404": { "description": "PARTICIPANT_NOT_FOUND" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}/attendance": {
      "get": {
        "tags": ["Attendance"],
        "summary": "Lista presenças do evento",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/AttendanceListEnvelope" } },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/events/{id}/attendance/check-in": {
      "post": {
        "tags": ["Attendance"],
        "summary": "Check-in GPS do atleta",
        "description": "Idempotente via clientMutationId. Dentro do raio retorna 201 com status location_validated. Fora do raio retorna 202 com warning LOCATION_OUT_OF_RANGE e registo gravado como pending.",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CheckInRequest" } }
        ],
        "responses": {
          "201": { "description": "Check-in validado", "schema": { "$ref": "#/definitions/CheckInResponse" } },
          "202": { "description": "Fora do raio (warning)", "schema": { "$ref": "#/definitions/CheckInResponse" } },
          "409": { "description": "EVENT_NOT_OPEN_FOR_CHECK_IN" },
          "422": { "description": "LOCATION_UNAVAILABLE" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/attendance/queue": {
      "get": {
        "tags": ["Attendance"],
        "summary": "Fila operacional (pending + location_validated). Escopo: academia do JWT.",
        "parameters": [
          { "in": "query", "name": "event_id", "type": "integer", "format": "int64" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/AttendanceListEnvelope" } },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/attendance/{id}/confirm": {
      "patch": {
        "tags": ["Attendance"],
        "summary": "Professor confirma presença",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "schema": { "$ref": "#/definitions/ConfirmRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/AttendanceEnvelope" } },
          "404": { "description": "ATTENDANCE_NOT_FOUND" },
          "409": { "description": "ALREADY_CONFIRMED | INVALID_ATTENDANCE_TRANSITION" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/attendance/{id}/justify": {
      "patch": {
        "tags": ["Attendance"],
        "summary": "Justifica falta",
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "integer", "format": "int64" },
          { "in": "body", "name": "body", "schema": { "$ref": "#/definitions/JustifyRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/AttendanceEnvelope" } },
          "404": { "description": "ATTENDANCE_NOT_FOUND" },
          "409": { "description": "INVALID_ATTENDANCE_TRANSITION" },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    },
    "/athletes/{athleteID}/attendance/summary": {
      "get": {
        "tags": ["Attendance"],
        "summary": "Resumo de presenças do atleta",
        "description": "Retorna agregados por status + attendanceRate (%). Default: últimos 30 dias.",
        "parameters": [
          { "in": "path", "name": "athleteID", "required": true, "type": "integer", "format": "int64" },
          { "in": "query", "name": "from", "type": "string", "format": "date-time" },
          { "in": "query", "name": "to", "type": "string", "format": "date-time" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/AthleteSummaryEnvelope" } },
          "401": { "description": "SESSION_EXPIRED" }
        }
      }
    }
  },
  "securityDefinitions": {
    "Bearer": {
      "type": "apiKey",
      "name": "Authorization",
      "in": "header",
      "description": "Formato: Bearer {accessToken}"
    }
  },
  "definitions": {
    "Address": {
      "type": "object",
      "required": ["formatted", "city", "country"],
      "properties": {
        "formatted":    { "type": "string", "example": "Rua Comandante Valódia, Morro Bento, Luanda" },
        "street":       { "type": "string" },
        "neighborhood": { "type": "string" },
        "city":         { "type": "string", "example": "Luanda" },
        "province":     { "type": "string", "example": "Luanda" },
        "country":      { "type": "string", "example": "AO" },
        "postalCode":   { "type": "string" },
        "placeId":      { "type": "string", "description": "ID do provedor de mapa (Nominatim/OSM)" }
      }
    },
    "OpeningHour": {
      "type": "object",
      "required": ["weekday", "opensAt", "closesAt", "closed"],
      "properties": {
        "weekday":  { "type": "integer", "minimum": 0, "maximum": 6, "description": "0=Domingo, 6=Sábado" },
        "opensAt":  { "type": "string", "example": "06:00" },
        "closesAt": { "type": "string", "example": "21:30" },
        "closed":   { "type": "boolean" }
      }
    },
    "LoginRequest": {
      "type": "object",
      "required": ["email", "password"],
      "properties": {
        "email":    { "type": "string" },
        "password": { "type": "string" }
      }
    },
    "LoginVerifyRequest": {
      "type": "object",
      "required": ["email", "code"],
      "properties": {
        "email":      { "type": "string" },
        "code":       { "type": "string" },
        "deviceName": { "type": "string" },
        "platform":   { "type": "string", "enum": ["web", "ios", "android"] },
        "rememberMe": { "type": "boolean" }
      }
    },
    "ForgotPasswordRequest": {
      "type": "object",
      "required": ["email"],
      "properties": {
        "email": { "type": "string" }
      }
    },
    "ResetPasswordRequest": {
      "type": "object",
      "required": ["email", "code", "newPassword"],
      "properties": {
        "email":       { "type": "string" },
        "code":        { "type": "string" },
        "newPassword": { "type": "string", "minLength": 8 }
      }
    },
    "LogoutAllRequest": {
      "type": "object",
      "properties": {
        "includeCurrent": { "type": "boolean", "description": "Se true, revoga também a sessão actual" }
      }
    },
    "LogoutAllResponse": {
      "type": "object",
      "properties": {
        "data": {
          "type": "object",
          "properties": {
            "revoked": { "type": "integer", "description": "Número de sessões revogadas" }
          }
        }
      }
    },
    "SessionItem": {
      "type": "object",
      "properties": {
        "id":         { "type": "integer", "format": "int64" },
        "deviceName": { "type": "string" },
        "platform":   { "type": "string", "enum": ["web", "ios", "android"] },
        "ipAddress":  { "type": "string" },
        "userAgent":  { "type": "string" },
        "rememberMe": { "type": "boolean" },
        "lastSeenAt": { "type": "string", "format": "date-time" },
        "expiresAt":  { "type": "string", "format": "date-time" },
        "createdAt":  { "type": "string", "format": "date-time" },
        "isCurrent":  { "type": "boolean" }
      }
    },
    "SessionListEnvelope": {
      "type": "object",
      "properties": {
        "data": {
          "type": "object",
          "properties": {
            "sessions": { "type": "array", "items": { "$ref": "#/definitions/SessionItem" } }
          }
        }
      }
    },
    "CreateAcademyRequest": {
      "type": "object",
      "required": ["name"],
      "properties": {
        "name":           { "type": "string", "example": "Cladflow Academy" },
        "legalName":      { "type": "string" },
        "slug":           { "type": "string", "description": "Opcional. Se vazio, gerado a partir do nome." },
        "description":    { "type": "string" },
        "email":          { "type": "string" },
        "phone":          { "type": "string" },
        "timezone":       { "type": "string", "default": "Africa/Luanda" },
        "address":        { "type": "string" },
        "city":           { "type": "string" },
        "province":       { "type": "string" },
        "country":        { "type": "string", "default": "AO" },
        "latitude":       { "type": "number", "format": "double" },
        "longitude":      { "type": "number", "format": "double" },
        "addressDetails": { "$ref": "#/definitions/Address" },
        "openingHours":   { "type": "array", "items": { "$ref": "#/definitions/OpeningHour" } }
      }
    },
    "UpdateAcademyRequest": {
      "type": "object",
      "description": "Todos os campos são opcionais. Apenas os enviados são actualizados.",
      "properties": {
        "name":           { "type": "string" },
        "legalName":      { "type": "string" },
        "slug":           { "type": "string" },
        "description":    { "type": "string" },
        "email":          { "type": "string" },
        "phone":          { "type": "string" },
        "timezone":       { "type": "string" },
        "status":         { "type": "string", "enum": ["active", "suspended"] },
        "address":        { "type": "string" },
        "city":           { "type": "string" },
        "province":       { "type": "string" },
        "country":        { "type": "string" },
        "latitude":       { "type": "number", "format": "double" },
        "longitude":      { "type": "number", "format": "double" },
        "addressDetails": { "$ref": "#/definitions/Address" },
        "openingHours":   { "type": "array", "items": { "$ref": "#/definitions/OpeningHour" } }
      }
    },
    "AcademyResponse": {
      "type": "object",
      "properties": {
        "id":             { "type": "integer", "format": "int64" },
        "name":           { "type": "string" },
        "legalName":      { "type": "string" },
        "slug":           { "type": "string" },
        "description":    { "type": "string" },
        "email":          { "type": "string" },
        "phone":          { "type": "string" },
        "timezone":       { "type": "string" },
        "status":         { "type": "string", "enum": ["active", "suspended"] },
        "address":        { "type": "string" },
        "city":           { "type": "string" },
        "province":       { "type": "string" },
        "country":        { "type": "string" },
        "latitude":       { "type": "number", "format": "double" },
        "longitude":      { "type": "number", "format": "double" },
        "addressDetails": { "$ref": "#/definitions/Address" },
        "openingHours":   { "type": "array", "items": { "$ref": "#/definitions/OpeningHour" } },
        "createdAt":      { "type": "string", "format": "date-time" },
        "updatedAt":      { "type": "string", "format": "date-time" }
      }
    },
    "AcademyEnvelope": {
      "type": "object",
      "properties": {
        "data": { "$ref": "#/definitions/AcademyResponse" }
      }
    },
    "CreateLocationRequest": {
      "type": "object",
      "description": "Tenant é derivado do JWT — não enviar academyId.",
      "required": ["name", "type", "address", "attendanceRadiusMeters"],
      "properties": {
        "name":                   { "type": "string" },
        "type":                   { "type": "string", "enum": ["academy", "event", "external", "park"] },
        "address":                { "type": "string" },
        "city":                   { "type": "string" },
        "province":               { "type": "string" },
        "country":                { "type": "string", "default": "AO" },
        "latitude":               { "type": "number", "format": "double" },
        "longitude":              { "type": "number", "format": "double" },
        "attendanceRadiusMeters": { "type": "integer", "minimum": 30, "maximum": 5000 },
        "description":            { "type": "string" },
        "addressDetails":         { "$ref": "#/definitions/Address" }
      }
    },
    "UpdateLocationRequest": {
      "type": "object",
      "description": "Todos os campos são opcionais. Apenas os enviados são actualizados.",
      "properties": {
        "name":                   { "type": "string" },
        "type":                   { "type": "string", "enum": ["academy", "event", "external", "park"] },
        "address":                { "type": "string" },
        "city":                   { "type": "string" },
        "province":               { "type": "string" },
        "country":                { "type": "string" },
        "latitude":               { "type": "number", "format": "double" },
        "longitude":              { "type": "number", "format": "double" },
        "attendanceRadiusMeters": { "type": "integer", "minimum": 30, "maximum": 5000 },
        "description":            { "type": "string" },
        "addressDetails":         { "$ref": "#/definitions/Address" },
        "isActive":               { "type": "boolean" }
      }
    },
    "LocationResponse": {
      "type": "object",
      "properties": {
        "id":                     { "type": "integer", "format": "int64" },
        "academyId":              { "type": "integer", "format": "int64" },
        "name":                   { "type": "string" },
        "type":                   { "type": "string", "enum": ["academy", "event", "external", "park"] },
        "address":                { "type": "string" },
        "city":                   { "type": "string" },
        "province":               { "type": "string" },
        "country":                { "type": "string" },
        "latitude":               { "type": "number", "format": "double" },
        "longitude":              { "type": "number", "format": "double" },
        "attendanceRadiusMeters": { "type": "integer" },
        "description":            { "type": "string" },
        "isActive":               { "type": "boolean" },
        "addressDetails":         { "$ref": "#/definitions/Address" },
        "createdAt":              { "type": "string", "format": "date-time" },
        "updatedAt":              { "type": "string", "format": "date-time" }
      }
    },
    "LocationEnvelope": {
      "type": "object",
      "properties": {
        "data": { "$ref": "#/definitions/LocationResponse" }
      }
    },
    "LocationListEnvelope": {
      "type": "object",
      "properties": {
        "data": { "type": "array", "items": { "$ref": "#/definitions/LocationResponse" } }
      }
    },
    "TransitionRequest": {
      "type": "object",
      "properties": {
        "actor": { "type": "integer", "format": "int64", "description": "ID do utilizador que dispara a transição (opcional)" }
      }
    },
    "CreateEventRequest": {
      "type": "object",
      "description": "Tenant é derivado do JWT — não enviar academyId.",
      "required": ["type", "title", "startsAt", "endsAt"],
      "properties": {
        "locationId":              { "type": "integer", "format": "int64" },
        "responsibleInstructorId": { "type": "integer", "format": "int64" },
        "type":                    { "type": "string", "enum": ["training","competition","seminar","graduation_exam","general_event","block"] },
        "title":                   { "type": "string", "minLength": 2 },
        "description":             { "type": "string" },
        "category":                { "type": "string" },
        "categoryAccent":          { "type": "string" },
        "startsAt":                { "type": "string", "format": "date-time" },
        "endsAt":                  { "type": "string", "format": "date-time" },
        "capacity":                { "type": "integer", "minimum": 1 },
        "trainingType":            { "type": "string" },
        "trainingLevel":           { "type": "string" },
        "recurrenceRule":          { "type": "string", "description": "RRULE (RFC 5545). Suporta FREQ=DAILY/WEEKLY/MONTHLY/YEARLY com BYDAY/INTERVAL/COUNT/UNTIL." },
        "recurrenceLabel":         { "type": "string" },
        "recurrenceDates":         { "type": "string", "description": "CSV de timestamps RFC3339 para datas avulsas" },
        "externalLocationName":    { "type": "string" },
        "externalLocationDetails": { "type": "string" },
        "createdBy":               { "type": "integer", "format": "int64" }
      }
    },
    "UpdateEventRequest": {
      "type": "object",
      "properties": {
        "locationId":              { "type": "integer", "format": "int64" },
        "responsibleInstructorId": { "type": "integer", "format": "int64" },
        "type":                    { "type": "string" },
        "title":                   { "type": "string" },
        "description":             { "type": "string" },
        "category":                { "type": "string" },
        "categoryAccent":          { "type": "string" },
        "startsAt":                { "type": "string", "format": "date-time" },
        "endsAt":                  { "type": "string", "format": "date-time" },
        "capacity":                { "type": "integer" },
        "trainingType":            { "type": "string" },
        "trainingLevel":           { "type": "string" },
        "recurrenceRule":          { "type": "string" },
        "recurrenceLabel":         { "type": "string" },
        "recurrenceDates":         { "type": "string" },
        "externalLocationName":    { "type": "string" },
        "externalLocationDetails": { "type": "string" },
        "updatedBy":               { "type": "integer", "format": "int64" }
      }
    },
    "EventResponse": {
      "type": "object",
      "properties": {
        "id":                      { "type": "integer", "format": "int64" },
        "academyId":               { "type": "integer", "format": "int64" },
        "locationId":              { "type": "integer", "format": "int64" },
        "responsibleInstructorId": { "type": "integer", "format": "int64" },
        "type":                    { "type": "string", "enum": ["training","competition","seminar","graduation_exam","general_event","block"] },
        "status":                  { "type": "string", "enum": ["draft","scheduled","open_for_check_in","in_progress","awaiting_confirmation","finalized","cancelled"] },
        "title":                   { "type": "string" },
        "description":             { "type": "string" },
        "category":                { "type": "string" },
        "categoryAccent":          { "type": "string" },
        "startsAt":                { "type": "string", "format": "date-time" },
        "endsAt":                  { "type": "string", "format": "date-time" },
        "capacity":                { "type": "integer" },
        "trainingType":            { "type": "string" },
        "trainingLevel":           { "type": "string" },
        "recurrenceRule":          { "type": "string" },
        "recurrenceLabel":         { "type": "string" },
        "recurrenceDates":         { "type": "string" },
        "recurrenceParentId":      { "type": "integer", "format": "int64", "description": "Presente em ocorrências materializadas; aponta para o template" },
        "recurrenceOccurrenceAt":  { "type": "string", "format": "date-time", "description": "Timestamp original da ocorrência (para idempotência)" },
        "isRecurrenceException":   { "type": "boolean", "description": "true se esta ocorrência foi editada e não deve ser re-materializada" },
        "externalLocationName":    { "type": "string" },
        "externalLocationDetails": { "type": "string" },
        "publishedAt":             { "type": "string", "format": "date-time" },
        "cancelledAt":             { "type": "string", "format": "date-time" },
        "finalizedAt":             { "type": "string", "format": "date-time" },
        "createdAt":               { "type": "string", "format": "date-time" },
        "updatedAt":               { "type": "string", "format": "date-time" }
      }
    },
    "ConflictWarning": {
      "type": "object",
      "properties": {
        "code":             { "type": "string", "enum": ["LOCATION_CONFLICT","INSTRUCTOR_CONFLICT"] },
        "conflictingId":    { "type": "integer", "format": "int64" },
        "conflictingTitle": { "type": "string" },
        "startsAt":         { "type": "string", "format": "date-time" },
        "endsAt":           { "type": "string", "format": "date-time" }
      }
    },
    "EventEnvelope": {
      "type": "object",
      "properties": {
        "data":     { "$ref": "#/definitions/EventResponse" },
        "warnings": { "type": "array", "items": { "$ref": "#/definitions/ConflictWarning" }, "description": "Conflitos detetados no Create/Update — informativo, não bloqueia." }
      }
    },
    "EventListEnvelope": {
      "type": "object",
      "properties": { "data": { "type": "array", "items": { "$ref": "#/definitions/EventResponse" } } }
    },
    "EventDetailEnvelope": {
      "type": "object",
      "properties": {
        "data": {
          "type": "object",
          "properties": {
            "event":        { "$ref": "#/definitions/EventResponse" },
            "participants": { "type": "array", "items": { "$ref": "#/definitions/ParticipantResponse" } }
          }
        }
      }
    },
    "AddParticipantRequest": {
      "type": "object",
      "required": ["role", "eligibilityStatus"],
      "properties": {
        "athleteId":              { "type": "integer", "format": "int64" },
        "instructorId":           { "type": "integer", "format": "int64" },
        "role":                   { "type": "string", "enum": ["athlete","professor","staff"] },
        "isResponsibleProfessor": { "type": "boolean" },
        "eligibilityStatus":      { "type": "string", "enum": ["eligible","invited","enrolled","removed"] }
      }
    },
    "UpdateParticipantRequest": {
      "type": "object",
      "properties": {
        "eligibilityStatus":      { "type": "string", "enum": ["eligible","invited","enrolled","removed"] },
        "isResponsibleProfessor": { "type": "boolean" }
      }
    },
    "ParticipantResponse": {
      "type": "object",
      "properties": {
        "id":                     { "type": "integer", "format": "int64" },
        "eventId":                { "type": "integer", "format": "int64" },
        "athleteId":              { "type": "integer", "format": "int64" },
        "instructorId":           { "type": "integer", "format": "int64" },
        "role":                   { "type": "string", "enum": ["athlete","professor","staff"] },
        "isResponsibleProfessor": { "type": "boolean" },
        "eligibilityStatus":      { "type": "string", "enum": ["eligible","invited","enrolled","removed"] },
        "createdAt":              { "type": "string", "format": "date-time" },
        "updatedAt":              { "type": "string", "format": "date-time" }
      }
    },
    "ParticipantEnvelope": {
      "type": "object",
      "properties": { "data": { "$ref": "#/definitions/ParticipantResponse" } }
    },
    "ParticipantListEnvelope": {
      "type": "object",
      "properties": { "data": { "type": "array", "items": { "$ref": "#/definitions/ParticipantResponse" } } }
    },
    "CheckInRequest": {
      "type": "object",
      "required": ["athleteId", "latitude", "longitude"],
      "properties": {
        "athleteId":        { "type": "integer", "format": "int64" },
        "latitude":         { "type": "number", "format": "double" },
        "longitude":        { "type": "number", "format": "double" },
        "source":           { "type": "string", "enum": ["mobile","web","system"], "default": "mobile" },
        "clientMutationId": { "type": "string", "description": "UUID gerado no cliente para idempotência" }
      }
    },
    "ConfirmRequest": {
      "type": "object",
      "properties": {
        "confirmedByInstructorId": { "type": "integer", "format": "int64" }
      }
    },
    "JustifyRequest": {
      "type": "object",
      "properties": {
        "note": { "type": "string" }
      }
    },
    "AttendanceRecordResponse": {
      "type": "object",
      "properties": {
        "id":                       { "type": "integer", "format": "int64" },
        "eventId":                  { "type": "integer", "format": "int64" },
        "athleteId":                { "type": "integer", "format": "int64" },
        "instructorId":             { "type": "integer", "format": "int64" },
        "role":                     { "type": "string", "enum": ["athlete","professor","staff"] },
        "status":                   { "type": "string", "enum": ["pending","location_validated","confirmed","missed","justified_absence"] },
        "isSelfRequest":            { "type": "boolean" },
        "pendingMarkedAt":          { "type": "string", "format": "date-time" },
        "locationValidatedAt":      { "type": "string", "format": "date-time" },
        "confirmedAt":              { "type": "string", "format": "date-time" },
        "confirmedByInstructorId":  { "type": "integer", "format": "int64" },
        "justifiedAt":              { "type": "string", "format": "date-time" },
        "justificationNote":        { "type": "string" },
        "lastValidatedLatitude":    { "type": "number", "format": "double" },
        "lastValidatedLongitude":   { "type": "number", "format": "double" },
        "distanceMeters":           { "type": "integer" },
        "source":                   { "type": "string", "enum": ["mobile","web","system"] },
        "clientMutationId":         { "type": "string" },
        "createdAt":                { "type": "string", "format": "date-time" },
        "updatedAt":                { "type": "string", "format": "date-time" }
      }
    },
    "AttendanceEnvelope": {
      "type": "object",
      "properties": { "data": { "$ref": "#/definitions/AttendanceRecordResponse" } }
    },
    "AttendanceListEnvelope": {
      "type": "object",
      "properties": { "data": { "type": "array", "items": { "$ref": "#/definitions/AttendanceRecordResponse" } } }
    },
    "CheckInResponse": {
      "type": "object",
      "properties": {
        "record":  { "$ref": "#/definitions/AttendanceRecordResponse" },
        "warning": { "type": "string", "description": "Presente quando o check-in está fora do raio (LOCATION_OUT_OF_RANGE)" }
      }
    },
    "AthleteAttendanceSummary": {
      "type": "object",
      "properties": {
        "athleteId":         { "type": "integer", "format": "int64" },
        "from":              { "type": "string", "format": "date-time" },
        "to":                { "type": "string", "format": "date-time" },
        "total":             { "type": "integer" },
        "confirmed":         { "type": "integer" },
        "locationValidated": { "type": "integer" },
        "pending":           { "type": "integer" },
        "missed":            { "type": "integer" },
        "justifiedAbsence":  { "type": "integer" },
        "attendanceRate":    { "type": "integer", "description": "Percentual confirmed/total (0–100)" }
      }
    },
    "AthleteSummaryEnvelope": {
      "type": "object",
      "properties": { "data": { "$ref": "#/definitions/AthleteAttendanceSummary" } }
    }
  }
}`

var SwaggerInfo = &swag.Spec{
	Version:          "v1",
	Title:            "CladFlow API",
	Description:      "CladFlow API — gestão de academias de BJJ.",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  currentSwaggerJSON(),
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
