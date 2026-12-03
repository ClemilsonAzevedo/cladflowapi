package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-with-at-least-16-characters"

func TestGenerateAccessAndParseAccess(t *testing.T) {
	service := New(testJWTSecret, "30m")

	accessToken, err := service.GenerateAccess("user-123", "user@example.com", "academy-456")
	if err != nil {
		t.Fatalf("generate access token: %v", err)
	}

	userID, email, academyID, err := service.ParseAccess(accessToken)
	if err != nil {
		t.Fatalf("parse access token: %v", err)
	}
	if userID != "user-123" || email != "user@example.com" || academyID != "academy-456" {
		t.Fatalf("parsed claims = (%q, %q, %q), want (%q, %q, %q)", userID, email, academyID, "user-123", "user@example.com", "academy-456")
	}
}

func TestParseAccessRejectsExpiredAndUnsupportedTokens(t *testing.T) {
	service := New(testJWTSecret, "")

	tests := []struct {
		name   string
		method jwt.SigningMethod
		expiry time.Time
	}{
		{name: "expired", method: jwt.SigningMethodHS256, expiry: time.Now().Add(-time.Minute)},
		{name: "unsupported signing method", method: jwt.SigningMethodHS384, expiry: time.Now().Add(time.Minute)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			claims := Claims{
				UserID: "user-123",
				RegisteredClaims: jwt.RegisteredClaims{
					ExpiresAt: jwt.NewNumericDate(test.expiry),
				},
			}
			token, err := jwt.NewWithClaims(test.method, claims).SignedString([]byte(testJWTSecret))
			if err != nil {
				t.Fatalf("sign test token: %v", err)
			}

			if _, _, _, err := service.ParseAccess(token); err == nil {
				t.Fatal("expected token to be rejected")
			}
		})
	}
}
