package usecase

import (
	"context"
	// "errors"
	// "testing"

	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	autherrors "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/errors"
)

type authRepositoryStub struct {
	user        *authentity.User
	findErr     error
	createErr   error
	createdUser *authentity.User
}

func (r *authRepositoryStub) Create(_ context.Context, user *authentity.User) error {
	r.createdUser = user
	if r.createErr != nil {
		return r.createErr
	}
	user.ID = "1"
	return nil
}

func (r *authRepositoryStub) FindByEmail(_ context.Context, _ string) (*authentity.User, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	if r.user == nil {
		return nil, autherrors.ErrUserNotFound
	}
	return r.user, nil
}

type passwordServiceStub struct {
	hashValue    string
	hashErr      error
	verifyResult bool
}

func (s *passwordServiceStub) Hash(_ string) (string, error) {
	if s.hashErr != nil {
		return "", s.hashErr
	}
	return s.hashValue, nil
}

func (s *passwordServiceStub) Verify(_, _ string) bool { return s.verifyResult }

type tokenServiceStub struct {
	token string
	err   error
}

func (s *tokenServiceStub) Generate(_ string) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	return s.token, nil
}

// func TestRegister(t *testing.T) {
// 	repo := &authRepositoryStub{}
// 	passwords := &passwordServiceStub{hashValue: "hashed-password"}
// 	tokens := &tokenServiceStub{token: "jwt-token"}
// 	uc := New(repo, passwords, tokens)

// 	user, token, err := uc.Register(context.Background(), "Test User", "test@example.com", "secret123")
// 	if err != nil {
// 		t.Fatalf("register user: %v", err)
// 	}
// 	if token != "jwt-token" {
// 		t.Fatalf("expected token jwt-token, got %s", token)
// 	}
// 	if user == nil || user.Email != "test@example.com" {
// 		t.Fatal("expected registered user to be returned")
// 	}
// 	if repo.createdUser == nil || repo.createdUser.PasswordHash != "hashed-password" {
// 		t.Fatal("expected repository create with hashed password")
// 	}
// }

// func TestLoginInvalidCredentials(t *testing.T) {
// 	repo := &authRepositoryStub{
// 		user: &authentity.User{ID: 1, Name: "Test User", Email: "test@example.com", PasswordHash: "hashed-password"},
// 	}
// 	passwords := &passwordServiceStub{verifyResult: false}
// 	tokens := &tokenServiceStub{token: "jwt-token"}
// 	uc := New(repo, passwords, tokens)

// 	_, _, err := uc.Login(context.Background(), "test@example.com", "wrong-password")
// 	if !errors.Is(err, autherrors.ErrInvalidCredentials) {
// 		t.Fatalf("expected invalid credentials, got %v", err)
// 	}
// }
