package auth

import (
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/usecase"
)

const timeFormat = time.RFC3339

func toUserPayload(u *authentity.User) userPayload {
	return userPayload{
		ID:     u.ID,
		Name:   u.Name,
		Email:  u.Email,
		Status: string(u.Status),
	}
}

func toUserPayloadWithRole(u *authentity.User, role string) userPayload {
	payload := toUserPayload(u)
	payload.Role = role
	return payload
}

func toAcademyPayload(a *academyentity.Academy) *academyPayload {
	if a == nil {
		return nil
	}
	return &academyPayload{
		ID:   a.ID,
		Name: a.Name,
	}
}

func toSessionItem(s *authentity.DeviceSession, isCurrent bool) sessionItemPayload {
	item := sessionItemPayload{
		ID:         s.ID,
		DeviceName: s.DeviceName,
		Platform:   string(s.Platform),
		IPAddress:  s.IPAddress,
		UserAgent:  s.UserAgent,
		RememberMe: s.RememberMe,
		ExpiresAt:  s.ExpiresAt.Format(timeFormat),
		CreatedAt:  s.CreatedAt.Format(timeFormat),
		IsCurrent:  isCurrent,
	}
	if s.LastSeenAt != nil {
		ts := s.LastSeenAt.Format(timeFormat)
		item.LastSeenAt = &ts
	}
	return item
}

func toSessionListResponse(sessions []authentity.DeviceSession, currentTokenHash string) sessionListResponseData {
	out := make([]sessionItemPayload, 0, len(sessions))
	for i := range sessions {
		out = append(out, toSessionItem(&sessions[i], sessions[i].RefreshTokenHash == currentTokenHash))
	}
	return sessionListResponseData{Sessions: out}
}

func toSessionResponseData(result *usecase.SessionPayload) sessionResponseData {
	data := sessionResponseData{
		AccessToken: result.AccessToken,
		User:        toUserPayloadWithRole(result.User, result.Role),
		Academy:     toAcademyPayload(result.Academy),
		RememberMe:  result.RememberMe,
	}
	if !result.AccessExpiresAt.IsZero() {
		s := result.AccessExpiresAt.Format(timeFormat)
		data.ExpiresAt = &s
	}
	return data
}
