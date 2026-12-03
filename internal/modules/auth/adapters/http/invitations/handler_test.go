package invitations_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/api/middleware"
	invitationhandler "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/adapters/http/invitations"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/usecase"
	"github.com/gofiber/fiber/v3"
)

type useCaseStub struct {
	createInput  usecase.CreateInvitationInput
	createResult *usecase.InvitationResult
	createErr    error
	listResult   []authentity.UserInvitation
	listErr      error
	resendResult *usecase.InvitationResult
	resendErr    error
	revokeResult *usecase.InvitationResult
	revokeErr    error
}

func (s *useCaseStub) CreateInvitation(_ context.Context, in usecase.CreateInvitationInput) (*usecase.InvitationResult, error) {
	s.createInput = in
	return s.createResult, s.createErr
}

func (s *useCaseStub) ListInvitations(_ context.Context, _ string, _ string, _ string) ([]authentity.UserInvitation, error) {
	return s.listResult, s.listErr
}

func (s *useCaseStub) ResendInvitation(_ context.Context, _ string, _ string, _ string) (*usecase.InvitationResult, error) {
	return s.resendResult, s.resendErr
}

func (s *useCaseStub) RevokeInvitation(_ context.Context, _ string, _ string, _ string) (*usecase.InvitationResult, error) {
	return s.revokeResult, s.revokeErr
}

func TestHandlerCreateInvitationSuccess(t *testing.T) {
	uc := &useCaseStub{
		createResult: &usecase.InvitationResult{Invitation: sampleInvitation()},
	}
	app := newInvitationsApp(uc, true)

	body := marshalBody(map[string]any{
		"targetType":              "athlete",
		"email":                   "aluno@cladflow.ao",
		"name":                    "Aluno Teste",
		"planId":                  "1",
		"locationId":              "2",
		"responsibleInstructorId": "3",
		"status":                  "active",
		"belt":                    "branca",
		"birthDate":               "2000-01-02",
		"phone":                   "+244900000000",
	})
	resp := doRequest(app, "POST", "/v1/invitations", body)

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	if uc.createInput.AcademyID != "10" || uc.createInput.InvitedByUserID != "1" {
		t.Fatalf("expected tenant locals to be forwarded, got academy=%s user=%s", uc.createInput.AcademyID, uc.createInput.InvitedByUserID)
	}
	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	if inner["email"] != "aluno@cladflow.ao" {
		t.Fatalf("expected invitation response, got %v", inner)
	}
}

func TestHandlerCreateInvitationRequiresAcademyContext(t *testing.T) {
	uc := &useCaseStub{createErr: autherrors.ErrForbidden}
	app := newInvitationsApp(uc, false)

	body := marshalBody(map[string]any{
		"targetType": "instructor",
		"email":      "prof@cladflow.ao",
		"name":       "Professor",
		"birthDate":  "2000-01-02",
	})
	resp := doRequest(app, "POST", "/v1/invitations", body)

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
}

func TestHandlerListInvitations(t *testing.T) {
	uc := &useCaseStub{listResult: []authentity.UserInvitation{sampleInvitation()}}
	app := newInvitationsApp(uc, true)

	resp := doRequest(app, "GET", "/v1/invitations?status=pending", "")

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	items, _ := inner["invitations"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected one invitation, got %d", len(items))
	}
}

func TestHandlerResendInvitationNotFound(t *testing.T) {
	uc := &useCaseStub{resendErr: autherrors.ErrInvitationNotFound}
	app := newInvitationsApp(uc, true)

	resp := doRequest(app, "POST", "/v1/invitations/999/resend", "")

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestHandlerRevokeInvitationSuccess(t *testing.T) {
	invitation := sampleInvitation()
	invitation.Status = authentity.InvitationStatusRevoked
	uc := &useCaseStub{revokeResult: &usecase.InvitationResult{Invitation: invitation}}
	app := newInvitationsApp(uc, true)

	resp := doRequest(app, "DELETE", "/v1/invitations/30", "")

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	data := parseBody(resp)
	inner, _ := data["data"].(map[string]any)
	if inner["status"] != "revoked" {
		t.Fatalf("expected revoked status, got %v", inner["status"])
	}
}

func newInvitationsApp(uc *useCaseStub, withAcademy bool) *fiber.App {
	app := fiber.New()
	h := invitationhandler.New(uc)
	app.Use(func(c fiber.Ctx) error {
		if withAcademy {
			c.Locals(middleware.LocalsAcademyID, "10")
			c.Locals(middleware.LocalsUserID, "1")
		}
		return c.Next()
	})
	app.Post("/v1/invitations", h.Create)
	app.Get("/v1/invitations", h.List)
	app.Post("/v1/invitations/:id/resend", h.Resend)
	app.Delete("/v1/invitations/:id", h.Revoke)
	return app
}

func sampleInvitation() authentity.UserInvitation {
	now := time.Now()
	return authentity.UserInvitation{
		ID:          "30",
		AcademyID:   "10",
		UserID:      "20",
		TargetType:  authentity.InvitationTargetTypeAthlete,
		TargetID:    "40",
		Email:       "aluno@cladflow.ao",
		Status:      authentity.InvitationStatusPending,
		ExpiresAt:   now.Add(time.Hour),
		CreatedAt:   now,
		UpdatedAt:   now,
		ResendCount: 0,
	}
}

func doRequest(app *fiber.App, method, path, body string) *http.Response {
	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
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
