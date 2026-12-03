package invitations

import (
	"time"

	authentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/auth/usecase"
)

const dateLayout = "2006-01-02"

func toCreateInvitationInput(req CreateInvitationRequest, academyID, userID string) (usecase.CreateInvitationInput, error) {
	birthDate, err := parseOptionalDate(req.BirthDate)
	if err != nil {
		return usecase.CreateInvitationInput{}, err
	}
	joinedAt, err := parseOptionalDate(req.JoinedAt)
	if err != nil {
		return usecase.CreateInvitationInput{}, err
	}

	return usecase.CreateInvitationInput{
		AcademyID:               academyID,
		InvitedByUserID:         userID,
		TargetType:              req.TargetType,
		Email:                   req.Email,
		Name:                    req.Name,
		PlanID:                  req.PlanID,
		LocationID:              req.LocationID,
		ResponsibleInstructorID: req.ResponsibleInstructorID,
		Code:                    req.Code,
		Status:                  req.Status,
		Belt:                    req.Belt,
		Degree:                  req.Degree,
		BirthDate:               birthDate,
		JoinedAt:                joinedAt,
		WeightKg:                req.WeightKg,
		HeightCM:                req.HeightCM,
		Phone:                   req.Phone,
		GuardianName:            req.GuardianName,
		NationalIDNumber:        req.NationalIDNumber,
		Address:                 req.Address,
		Notes:                   req.Notes,
		LocationIDs:             req.LocationIDs,
	}, nil
}

func toInvitationResponse(invitation authentity.UserInvitation) invitationResponse {
	return invitationResponse{
		ID:          invitation.ID,
		AcademyID:   invitation.AcademyID,
		UserID:      invitation.UserID,
		TargetType:  string(invitation.TargetType),
		TargetID:    invitation.TargetID,
		Email:       invitation.Email,
		Status:      string(invitation.Status),
		ExpiresAt:   invitation.ExpiresAt.Format(time.RFC3339),
		AcceptedAt:  formatTimePtr(invitation.AcceptedAt),
		RevokedAt:   formatTimePtr(invitation.RevokedAt),
		ResentAt:    formatTimePtr(invitation.ResentAt),
		ResendCount: invitation.ResendCount,
		CreatedAt:   invitation.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   invitation.UpdatedAt.Format(time.RFC3339),
	}
}

func toListResponse(invitations []authentity.UserInvitation) listInvitationsResponse {
	out := make([]invitationResponse, 0, len(invitations))
	for _, invitation := range invitations {
		out = append(out, toInvitationResponse(invitation))
	}
	return listInvitationsResponse{Invitations: out}
}

func parseOptionalDate(value *string) (*time.Time, error) {
	if value == nil || *value == "" {
		return nil, nil
	}
	if parsed, err := time.Parse(dateLayout, *value); err == nil {
		return &parsed, nil
	}
	parsed, err := time.Parse(time.RFC3339, *value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func formatTimePtr(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format(time.RFC3339)
	return &formatted
}
