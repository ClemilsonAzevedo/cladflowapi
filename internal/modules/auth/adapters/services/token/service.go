package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID    string `json:"uid"`
	Email     string `json:"email"`
	AcademyID string `json:"aid,omitempty"`
	jwt.RegisteredClaims
}

type Service struct {
	secret     string
	expiration string
}

func New(secret, expiration string) *Service {
	return &Service{secret: secret, expiration: expiration}
}

func (s *Service) accessTokenDuration() time.Duration {
	d, err := time.ParseDuration(s.expiration)
	if err != nil {
		return 15 * time.Minute
	}
	return d
}

func (s *Service) AccessExpiresAt() time.Time {
	return time.Now().Add(s.accessTokenDuration())
}

func (s *Service) GenerateAccess(userID string, email string, academyID string) (string, error) {
	expiresAt := s.AccessExpiresAt()
	claims := Claims{
		UserID:    userID,
		Email:     email,
		AcademyID: academyID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secret))
}

func (s *Service) GenerateRefresh() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func (s *Service) HashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func (s *Service) ParseAccess(tokenString string) (string, string, string, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return []byte(s.secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid {
		return "", "", "", errors.New("invalid token")
	}
	return claims.UserID, claims.Email, claims.AcademyID, nil
}
