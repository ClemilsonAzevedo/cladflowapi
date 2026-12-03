package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	authhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/http/auth"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/usecase"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

// =============================================================
// Stub do UseCase
// =============================================================

type useCaseStub struct {
	loginResult       *usecase.LoginResult
	loginErr          error
	loginVerifyResult *usecase.SessionPayload
	loginVerifyErr    error
	refreshResult     *usecase.SessionPayload
	refreshErr        error
	getSessionResult  *usecase.SessionPayload
	getSessionErr     error
	logoutErr         error
	acceptResult      *usecase.SessionPayload
	acceptErr         error
}

func (s *useCaseStub) Login(_ context.Context, _ usecase.LoginInput) (*usecase.LoginResult, error) {
	return s.loginResult, s.loginErr
}
func (s *useCaseStub) ResendLoginCode(_ context.Context, _ string, _ []string) error { return nil }
func (s *useCaseStub) LoginVerify(_ context.Context, _, _, _ string, _ authentity.DevicePlatform, _ bool, _, _ *string) (*usecase.SessionPayload, error) {
	return s.loginVerifyResult, s.loginVerifyErr
}
func (s *useCaseStub) Refresh(_ context.Context, _ string) (*usecase.SessionPayload, error) {
	return s.refreshResult, s.refreshErr
}
func (s *useCaseStub) GetSession(_ context.Context, _ string, _ string) (*usecase.SessionPayload, error) {
	return s.getSessionResult, s.getSessionErr
}
func (s *useCaseStub) Logout(_ context.Context, _ string) error {
	return s.logoutErr
}
func (s *useCaseStub) LogoutAll(_ context.Context, _ string, _ string) (int, error) {
	return 0, nil
}
func (s *useCaseStub) ListSessions(_ context.Context, _ string) ([]authentity.DeviceSession, error) {
	return nil, nil
}
func (s *useCaseStub) ForgotPassword(_ context.Context, _ string, _ []string) error { return nil }
func (s *useCaseStub) ResetPassword(_ context.Context, _ usecase.ResetPasswordInput) error {
	return nil
}
func (s *useCaseStub) AcceptInvitation(_ context.Context, _ usecase.AcceptInvitationInput) (*usecase.SessionPayload, error) {
	return s.acceptResult, s.acceptErr
}
func (s *useCaseStub) ChangePassword(_ context.Context, _ usecase.ChangePasswordInput) error {
	return nil
}

// =============================================================
// Helpers
// =============================================================

func newApp(uc *useCaseStub) *fiber.App {
	app := fiber.New(fiber.Config{
		// Não expõe stack trace no body de erro
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		},
	})

	h := authhandler.New(uc, func(token string) string { return "hashed-" + token }, zap.NewNop(), "", false)

	app.Post("/v1/auth/login", h.Login)
	app.Post("/v1/auth/login/verify", h.LoginVerify)
	app.Post("/v1/auth/refresh", h.Refresh)
	app.Post("/v1/auth/logout", h.Logout)
	app.Post("/v1/auth/invitations/accept", h.AcceptInvitation)

	// Rota protegida — injeta userID nos Locals manualmente (sem JWT real)
	app.Get("/v1/auth/session", func(c fiber.Ctx) error {
		c.Locals(middleware.LocalsUserID, "1")
		c.Locals(middleware.LocalsEmail, "carlos@cladflow.ao")
		return c.Next()
	}, h.GetSession)

	return app
}

func activeUser() *authentity.User {
	return &authentity.User{
		ID:     "1",
		Email:  "carlos@cladflow.ao",
		Status: authentity.UserStatusActive,
	}
}

func doRequest(app *fiber.App, method, path, body string, headers map[string]string) *http.Response {
	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, _ := app.Test(req, fiber.TestConfig{Timeout: -1})
	return resp
}

func parseBody(resp *http.Response) map[string]any {
	var result map[string]any
	body, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(body, &result)
	return result
}

func marshalBody(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// =============================================================
// Login
// =============================================================

func TestHandlerLogin_Success(t *testing.T) {
	uc := &useCaseStub{
		loginResult: &usecase.LoginResult{Email: "carlos@cladflow.ao", RequiresCode: true},
	}
	app := newApp(uc)

	body := marshalBody(map[string]string{"email": "carlos@cladflow.ao", "password": "password"})
	resp := doRequest(app, "POST", "/v1/auth/login", body, nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	if inner["email"] != "carlos@cladflow.ao" {
		t.Errorf("expected email in response, got %v", inner["email"])
	}
	if inner["requiresCode"] != true {
		t.Errorf("expected requiresCode true, got %v", inner["requiresCode"])
	}
}

func TestHandlerLogin_InvalidCredentials(t *testing.T) {
	uc := &useCaseStub{loginErr: autherrors.ErrInvalidCredentials}
	app := newApp(uc)

	body := marshalBody(map[string]string{"email": "wrong@cladflow.ao", "password": "wrongpass"})
	resp := doRequest(app, "POST", "/v1/auth/login", body, nil)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestHandlerLogin_UserNotActive(t *testing.T) {
	uc := &useCaseStub{loginErr: autherrors.ErrUserNotActive}
	app := newApp(uc)

	body := marshalBody(map[string]string{"email": "invited@cladflow.ao", "password": "password"})
	resp := doRequest(app, "POST", "/v1/auth/login", body, nil)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestHandlerLogin_ServiceUnavailable(t *testing.T) {
	uc := &useCaseStub{loginErr: autherrors.ErrUnavailable}
	app := newApp(uc)

	body := marshalBody(map[string]string{"email": "carlos@cladflow.ao", "password": "password"})
	resp := doRequest(app, "POST", "/v1/auth/login", body, nil)

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", resp.StatusCode)
	}
}

func TestHandlerLogin_InvalidBody(t *testing.T) {
	uc := &useCaseStub{}
	app := newApp(uc)

	resp := doRequest(app, "POST", "/v1/auth/login", "not-json{{{", nil)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

// =============================================================
// LoginVerify
// =============================================================

func TestHandlerLoginVerify_Success_Mobile(t *testing.T) {
	uc := &useCaseStub{
		loginVerifyResult: &usecase.SessionPayload{
			AccessToken:  "access-jwt",
			RefreshToken: "refresh-token",
			User:         activeUser(),
			Platform:     authentity.DevicePlatformAndroid,
		},
	}
	app := newApp(uc)

	body := marshalBody(map[string]any{
		"email":      "carlos@cladflow.ao",
		"code":       "123456",
		"deviceName": "Postman",
		"platform":   "android",
		"rememberMe": false,
	})
	resp := doRequest(app, "POST", "/v1/auth/login/verify", body, nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)

	if inner["accessToken"] != "access-jwt" {
		t.Errorf("expected accessToken, got %v", inner["accessToken"])
	}
	if inner["refreshToken"] != "refresh-token" {
		t.Errorf("expected refreshToken in body for mobile, got %v", inner["refreshToken"])
	}
}

func TestHandlerLoginVerify_Success_Web_SetsCookie(t *testing.T) {
	uc := &useCaseStub{
		loginVerifyResult: &usecase.SessionPayload{
			AccessToken:  "access-jwt",
			RefreshToken: "refresh-token",
			User:         activeUser(),
			Platform:     authentity.DevicePlatformWeb,
		},
	}
	app := newApp(uc)

	body := marshalBody(map[string]any{
		"email":      "carlos@cladflow.ao",
		"code":       "123456",
		"deviceName": "Chrome",
		"platform":   "web",
		"rememberMe": false,
	})
	resp := doRequest(app, "POST", "/v1/auth/login/verify", body, nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	// Web não deve ter refreshToken no body
	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	if inner["refreshToken"] != nil {
		t.Errorf("expected no refreshToken in body for web, got %v", inner["refreshToken"])
	}

	// Deve ter cookie
	cookieFound := false
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "cladflow_refresh" {
			cookieFound = true
			if !cookie.HttpOnly {
				t.Error("expected HttpOnly cookie")
			}
		}
	}
	if !cookieFound {
		t.Error("expected cladflow_refresh cookie to be set")
	}
}

func TestHandlerLoginVerify_InvalidOTP(t *testing.T) {
	uc := &useCaseStub{loginVerifyErr: autherrors.ErrInvalidOTP}
	app := newApp(uc)

	body := marshalBody(map[string]any{
		"email":    "carlos@cladflow.ao",
		"code":     "000000",
		"platform": "android",
	})
	resp := doRequest(app, "POST", "/v1/auth/login/verify", body, nil)

	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", resp.StatusCode)
	}
}

func TestHandlerLoginVerify_WithAcademy(t *testing.T) {
	uc := &useCaseStub{
		loginVerifyResult: &usecase.SessionPayload{
			AccessToken:  "access-jwt",
			RefreshToken: "refresh-token",
			User:         activeUser(),
			Academy:      &academyentity.Academy{ID: "10", Name: "CladFlow Academy"},
			Platform:     authentity.DevicePlatformAndroid,
		},
	}
	app := newApp(uc)

	body := marshalBody(map[string]any{
		"email":    "carlos@cladflow.ao",
		"code":     "123456",
		"platform": "android",
	})
	resp := doRequest(app, "POST", "/v1/auth/login/verify", body, nil)

	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	academy, _ := inner["academy"].(map[string]any)

	if academy == nil {
		t.Fatal("expected academy in response")
	}
	if academy["name"] != "CladFlow Academy" {
		t.Errorf("expected academy name CladFlow Academy, got %v", academy["name"])
	}
}

// =============================================================
// Refresh
// =============================================================

func TestHandlerRefresh_Mobile_Success(t *testing.T) {
	uc := &useCaseStub{
		refreshResult: &usecase.SessionPayload{
			AccessToken:  "new-access",
			RefreshToken: "new-refresh",
			User:         activeUser(),
			Platform:     authentity.DevicePlatformAndroid,
			RememberMe:   false,
		},
	}
	app := newApp(uc)

	body := marshalBody(map[string]string{"refreshToken": "old-refresh"})
	resp := doRequest(app, "POST", "/v1/auth/refresh", body, nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)

	if inner["accessToken"] != "new-access" {
		t.Errorf("expected new-access, got %v", inner["accessToken"])
	}
	if inner["refreshToken"] != "new-refresh" {
		t.Errorf("expected new-refresh in body for mobile, got %v", inner["refreshToken"])
	}
}

func TestHandlerRefresh_Web_ReturnsOnlyAccessToken(t *testing.T) {
	uc := &useCaseStub{
		refreshResult: &usecase.SessionPayload{
			AccessToken:  "new-access",
			RefreshToken: "new-refresh",
			User:         activeUser(),
			RememberMe:   false,
		},
	}
	app := newApp(uc)

	// Web envia o refresh token via cookie
	req := httptest.NewRequest("POST", "/v1/auth/refresh", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "cladflow_refresh", Value: "old-refresh"})

	resp, _ := app.Test(req, fiber.TestConfig{Timeout: -1})

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)

	if inner["accessToken"] != "new-access" {
		t.Errorf("expected new-access, got %v", inner["accessToken"])
	}
	// Web não deve ter refreshToken no body
	if inner["refreshToken"] != nil {
		t.Errorf("expected no refreshToken in body for web, got %v", inner["refreshToken"])
	}
}

func TestHandlerRefresh_NoToken(t *testing.T) {
	uc := &useCaseStub{}
	app := newApp(uc)

	body := marshalBody(map[string]string{"refreshToken": ""})
	resp := doRequest(app, "POST", "/v1/auth/refresh", body, nil)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestHandlerRefresh_SessionExpired(t *testing.T) {
	uc := &useCaseStub{refreshErr: autherrors.ErrSessionExpired}
	app := newApp(uc)

	body := marshalBody(map[string]string{"refreshToken": "expired-token"})
	resp := doRequest(app, "POST", "/v1/auth/refresh", body, nil)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

// =============================================================
// GetSession
// =============================================================

func TestHandlerGetSession_Success(t *testing.T) {
	uc := &useCaseStub{
		getSessionResult: &usecase.SessionPayload{
			User:       activeUser(),
			Platform:   authentity.DevicePlatformAndroid,
			RememberMe: false,
		},
	}
	app := newApp(uc)

	resp := doRequest(app, "GET", "/v1/auth/session", "", map[string]string{
		"X-Refresh-Token": "refresh-token",
	})

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	user, _ := inner["user"].(map[string]any)

	if user["email"] != "carlos@cladflow.ao" {
		t.Errorf("expected email in user, got %v", user["email"])
	}

	session, _ := inner["session"].(map[string]any)
	if session["platform"] != "android" {
		t.Errorf("expected android platform, got %v", session["platform"])
	}
}

func TestHandlerGetSession_WithoutRefreshToken(t *testing.T) {
	uc := &useCaseStub{
		getSessionResult: &usecase.SessionPayload{
			User: activeUser(),
		},
	}
	app := newApp(uc)

	resp := doRequest(app, "GET", "/v1/auth/session", "", nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestHandlerGetSession_ServiceUnavailable(t *testing.T) {
	uc := &useCaseStub{getSessionErr: autherrors.ErrUnavailable}
	app := newApp(uc)

	resp := doRequest(app, "GET", "/v1/auth/session", "", nil)

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", resp.StatusCode)
	}
}

// =============================================================
// Logout
// =============================================================

func TestHandlerLogout_Mobile_Success(t *testing.T) {
	uc := &useCaseStub{}
	app := newApp(uc)

	body := marshalBody(map[string]string{"refreshToken": "refresh-token"})
	resp := doRequest(app, "POST", "/v1/auth/logout", body, nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	if inner["loggedOut"] != true {
		t.Errorf("expected loggedOut true, got %v", inner["loggedOut"])
	}
}

func TestHandlerLogout_Web_ClearsCookie(t *testing.T) {
	uc := &useCaseStub{}
	app := newApp(uc)

	req := httptest.NewRequest("POST", "/v1/auth/logout", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "cladflow_refresh", Value: "refresh-token"})

	resp, _ := app.Test(req, fiber.TestConfig{Timeout: -1})

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	// Cookie deve ser apagado (MaxAge negativo)
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "cladflow_refresh" {
			if cookie.MaxAge >= 0 {
				t.Errorf("expected cookie to be cleared (MaxAge < 0), got MaxAge %d", cookie.MaxAge)
			}
		}
	}
}

func TestHandlerLogout_AlwaysSucceeds(t *testing.T) {
	// Logout não deve falhar mesmo que a sessão já não exista
	uc := &useCaseStub{logoutErr: autherrors.ErrSessionNotFound}
	app := newApp(uc)

	body := marshalBody(map[string]string{"refreshToken": "invalid-token"})
	resp := doRequest(app, "POST", "/v1/auth/logout", body, nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 even on session not found, got %d", resp.StatusCode)
	}
}

// =============================================================
// Invitation accept
// =============================================================

func TestHandlerAcceptInvitation_Success_Mobile(t *testing.T) {
	uc := &useCaseStub{
		acceptResult: &usecase.SessionPayload{
			AccessToken:  "access-jwt",
			RefreshToken: "refresh-token",
			User:         activeUser(),
			Platform:     authentity.DevicePlatformAndroid,
		},
	}
	app := newApp(uc)

	body := marshalBody(map[string]any{
		"email":       "aluno@cladflow.ao",
		"code":        "123456",
		"newPassword": "password123",
		"deviceName":  "Android",
		"platform":    "android",
		"rememberMe":  false,
	})
	resp := doRequest(app, "POST", "/v1/auth/invitations/accept", body, nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	if inner["refreshToken"] != "refresh-token" {
		t.Errorf("expected refresh token for mobile, got %v", inner["refreshToken"])
	}
}

func TestHandlerAcceptInvitation_Success_WebSetsCookie(t *testing.T) {
	uc := &useCaseStub{
		acceptResult: &usecase.SessionPayload{
			AccessToken:  "access-jwt",
			RefreshToken: "refresh-token",
			User:         activeUser(),
			Platform:     authentity.DevicePlatformWeb,
		},
	}
	app := newApp(uc)

	body := marshalBody(map[string]any{
		"email":       "aluno@cladflow.ao",
		"code":        "123456",
		"newPassword": "password123",
		"deviceName":  "Chrome",
		"platform":    "web",
		"rememberMe":  true,
	})
	resp := doRequest(app, "POST", "/v1/auth/invitations/accept", body, nil)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	if _, ok := inner["refreshToken"]; ok {
		t.Errorf("did not expect refresh token in web body")
	}
	foundCookie := false
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "cladflow_refresh" && cookie.Value == "refresh-token" {
			foundCookie = true
		}
	}
	if !foundCookie {
		t.Errorf("expected refresh cookie")
	}
}

func TestHandlerAcceptInvitation_InvalidOTP(t *testing.T) {
	uc := &useCaseStub{acceptErr: autherrors.ErrInvalidOTP}
	app := newApp(uc)

	body := marshalBody(map[string]any{
		"email":       "aluno@cladflow.ao",
		"code":        "000000",
		"newPassword": "password123",
		"platform":    "android",
	})
	resp := doRequest(app, "POST", "/v1/auth/invitations/accept", body, nil)

	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("expected 422, got %d", resp.StatusCode)
	}
}
