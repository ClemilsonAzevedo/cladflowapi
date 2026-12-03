package superadmin

import (
	"strings"
	"time"

	academyentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/academy/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/ports"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/admin/usecase"
	billingentity "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/people/billing/entity"
)

const timeFormat = time.RFC3339

func toCreateAcademyInput(req createAcademyRequest) usecase.CreateAcademyInput {
	return usecase.CreateAcademyInput{
		Name:           req.Name,
		LegalName:      req.LegalName,
		Slug:           req.Slug,
		Description:    req.Description,
		Email:          req.Email,
		Phone:          req.Phone,
		Timezone:       req.Timezone,
		Status:         req.Status,
		Address:        req.Address,
		City:           req.City,
		Province:       req.Province,
		Country:        req.Country,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		AddressDetails: toAddressEntity(req.AddressDetails),
		OpeningHours:   toOpeningHoursEntity(req.OpeningHours),
		OwnerName:      req.OwnerName,
		OwnerEmail:     req.OwnerEmail,
		OwnerPhone:     req.OwnerPhone,
		OwnerPassword:  req.OwnerPassword,
		OwnerRole:      req.OwnerRole,
	}
}

func toUpdateAcademyInput(req updateAcademyRequest) usecase.UpdateAcademyInput {
	var openingHours *[]academyentity.OpeningHour
	if req.OpeningHours != nil {
		items := toOpeningHoursEntity(*req.OpeningHours)
		openingHours = &items
	}
	return usecase.UpdateAcademyInput{
		Name:           req.Name,
		LegalName:      req.LegalName,
		Slug:           req.Slug,
		Description:    req.Description,
		Email:          req.Email,
		Phone:          req.Phone,
		Timezone:       req.Timezone,
		Address:        req.Address,
		City:           req.City,
		Province:       req.Province,
		Country:        req.Country,
		Status:         req.Status,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		AddressDetails: toAddressEntity(req.AddressDetails),
		OpeningHours:   openingHours,
	}
}

func toCreateStaffInput(req createStaffRequest) usecase.CreateStaffInput {
	return usecase.CreateStaffInput{
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Role:     req.Role,
		Password: req.Password,
	}
}

func toCreateLocationInput(req createLocationRequest) usecase.CreateLocationInput {
	return usecase.CreateLocationInput{
		Name:                   req.Name,
		Type:                   req.Type,
		Address:                req.Address,
		City:                   req.City,
		Province:               req.Province,
		Latitude:               req.Latitude,
		Longitude:              req.Longitude,
		AttendanceRadiusMeters: req.AttendanceRadiusMeters,
		Description:            req.Description,
	}
}

func toUpdateLocationInput(req updateLocationRequest) usecase.UpdateLocationInput {
	return usecase.UpdateLocationInput{
		Name:                   req.Name,
		Type:                   req.Type,
		Address:                req.Address,
		City:                   req.City,
		Province:               req.Province,
		Latitude:               req.Latitude,
		Longitude:              req.Longitude,
		AttendanceRadiusMeters: req.AttendanceRadiusMeters,
		Description:            req.Description,
		IsActive:               req.IsActive,
	}
}

func toCreatePlanInput(req createPlanRequest) usecase.CreatePlanInput {
	return usecase.CreatePlanInput{
		Name:       req.Name,
		Amount:     req.Amount,
		Currency:   req.Currency,
		BillingDay: req.BillingDay,
		IsActive:   req.IsActive,
	}
}

func toUpdatePlanInput(req updatePlanRequest) usecase.UpdatePlanInput {
	return usecase.UpdatePlanInput{
		Name:       req.Name,
		Amount:     req.Amount,
		Currency:   req.Currency,
		BillingDay: req.BillingDay,
		IsActive:   req.IsActive,
	}
}

func toOverviewResponse(in ports.Overview) overviewResponse {
	return overviewResponse{
		Academies:          in.Academies,
		ActiveAcademies:    in.ActiveAcademies,
		SuspendedAcademies: in.SuspendedAcademies,
		Users:              in.Users,
		Athletes:           in.Athletes,
		Instructors:        in.Instructors,
		Staff:              in.Staff,
		PendingInvitations: in.PendingInvitations,
		OpenEvents:         in.OpenEvents,
		OverdueCharges:     in.OverdueCharges,
	}
}

func toCountsResponse(in ports.AcademyCounts) countsResponse {
	return countsResponse{
		Athletes:           in.Athletes,
		Instructors:        in.Instructors,
		Staff:              in.Staff,
		Locations:          in.Locations,
		ActivePlans:        in.ActivePlans,
		PendingInvitations: in.PendingInvitations,
		OpenEvents:         in.OpenEvents,
		OverdueCharges:     in.OverdueCharges,
	}
}

func toAcademyListResponse(items []ports.AcademyListItem) []academyListItemResponse {
	out := make([]academyListItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, academyListItemResponse{
			ID:                 item.ID,
			Name:               item.Name,
			Slug:               item.Slug,
			Status:             item.Status,
			City:               item.City,
			Province:           item.Province,
			Email:              item.Email,
			Phone:              item.Phone,
			Athletes:           item.Athletes,
			Instructors:        item.Instructors,
			Staff:              item.Staff,
			Locations:          item.Locations,
			PendingInvitations: item.PendingInvitations,
			OpenEvents:         item.OpenEvents,
			OverdueCharges:     item.OverdueCharges,
			CreatedAt:          item.CreatedAt.Format(timeFormat),
			UpdatedAt:          item.UpdatedAt.Format(timeFormat),
		})
	}
	return out
}

func toAcademyResponse(a academyentity.Academy) academyResponse {
	return academyResponse{
		ID:             a.ID,
		Name:           a.Name,
		LegalName:      a.LegalName,
		Slug:           a.Slug,
		Description:    a.Description,
		Email:          a.Email,
		Phone:          a.Phone,
		Timezone:       a.Timezone,
		Status:         string(a.Status),
		Address:        a.Address,
		City:           a.City,
		Province:       a.Province,
		Country:        a.Country,
		Latitude:       a.Latitude,
		Longitude:      a.Longitude,
		AddressDetails: toAddressResponse(a.AddressDetails),
		OpeningHours:   toOpeningHoursResponse(a.OpeningHours),
		CreatedAt:      a.CreatedAt.Format(timeFormat),
		UpdatedAt:      a.UpdatedAt.Format(timeFormat),
	}
}

func toAddressEntity(in *addressDetailsRequest) *academyentity.Address {
	if in == nil {
		return nil
	}
	return &academyentity.Address{
		Formatted:    strings.TrimSpace(in.Formatted),
		Street:       trimOptional(in.Street),
		Neighborhood: trimOptional(in.Neighborhood),
		City:         strings.TrimSpace(in.City),
		Province:     trimOptional(in.Province),
		Country:      strings.TrimSpace(in.Country),
		PostalCode:   trimOptional(in.PostalCode),
		PlaceID:      trimOptional(in.PlaceID),
	}
}

func toAddressResponse(in *academyentity.Address) *addressDetailsResponse {
	if in == nil {
		return nil
	}
	return &addressDetailsResponse{
		Formatted:    in.Formatted,
		Street:       in.Street,
		Neighborhood: in.Neighborhood,
		City:         in.City,
		Province:     in.Province,
		Country:      in.Country,
		PostalCode:   in.PostalCode,
		PlaceID:      in.PlaceID,
	}
}

func toOpeningHoursEntity(items []openingHourRequest) []academyentity.OpeningHour {
	out := make([]academyentity.OpeningHour, 0, len(items))
	for _, item := range items {
		out = append(out, academyentity.OpeningHour{
			Weekday:  item.Weekday,
			OpensAt:  item.OpensAt,
			ClosesAt: item.ClosesAt,
			Closed:   item.Closed,
		})
	}
	return out
}

func toOpeningHoursResponse(items []academyentity.OpeningHour) []openingHourResponse {
	out := make([]openingHourResponse, 0, len(items))
	for _, item := range items {
		out = append(out, openingHourResponse{
			Weekday:  item.Weekday,
			OpensAt:  item.OpensAt,
			ClosesAt: item.ClosesAt,
			Closed:   item.Closed,
		})
	}
	return out
}

func trimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func toStaffResponse(item ports.StaffItem) staffResponse {
	return staffResponse{
		ID:        item.ID,
		UserID:    item.UserID,
		Name:      item.Name,
		Email:     item.Email,
		Role:      item.Role,
		Phone:     item.Phone,
		Status:    item.Status,
		CreatedAt: item.CreatedAt.Format(timeFormat),
	}
}

func toStaffListResponse(items []ports.StaffItem) []staffResponse {
	out := make([]staffResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toStaffResponse(item))
	}
	return out
}

func toLocationResponse(l academyentity.Location) locationResponse {
	return locationResponse{
		ID:                     l.ID,
		AcademyID:              l.AcademyID,
		Name:                   l.Name,
		Type:                   string(l.Type),
		Address:                l.Address,
		City:                   l.City,
		Province:               l.Province,
		Country:                l.Country,
		Latitude:               l.Latitude,
		Longitude:              l.Longitude,
		AttendanceRadiusMeters: l.AttendanceRadiusMeters,
		Description:            l.Description,
		IsActive:               l.IsActive,
		CreatedAt:              l.CreatedAt.Format(timeFormat),
		UpdatedAt:              l.UpdatedAt.Format(timeFormat),
	}
}

func toLocationListResponse(items []academyentity.Location) []locationResponse {
	out := make([]locationResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toLocationResponse(item))
	}
	return out
}

func toPlanResponse(p billingentity.MembershipPlan) planResponse {
	return planResponse{
		ID:         p.ID,
		AcademyID:  p.AcademyID,
		Name:       p.Name,
		Amount:     p.Amount,
		Currency:   p.Currency,
		BillingDay: p.BillingDay,
		IsActive:   p.IsActive,
		CreatedAt:  p.CreatedAt.Format(timeFormat),
		UpdatedAt:  p.UpdatedAt.Format(timeFormat),
	}
}

func toPlanListResponse(items []billingentity.MembershipPlan) []planResponse {
	out := make([]planResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toPlanResponse(item))
	}
	return out
}

func toInvitationListResponse(items []ports.InvitationItem) []invitationResponse {
	out := make([]invitationResponse, 0, len(items))
	for _, item := range items {
		out = append(out, invitationResponse{
			ID:         item.ID,
			Email:      item.Email,
			TargetType: item.TargetType,
			Status:     item.Status,
			ExpiresAt:  item.ExpiresAt.Format(timeFormat),
			CreatedAt:  item.CreatedAt.Format(timeFormat),
		})
	}
	return out
}

func toAcademyDetailResponse(detail *ports.AcademyDetail) academyDetailResponse {
	return academyDetailResponse{
		Academy:     toAcademyResponse(detail.Academy),
		Counts:      toCountsResponse(detail.Counts),
		Locations:   toLocationListResponse(detail.Locations),
		Staff:       toStaffListResponse(detail.Staff),
		Plans:       toPlanListResponse(detail.Plans),
		Invitations: toInvitationListResponse(detail.Invitations),
	}
}

func toUserResponse(item ports.UserItem) userResponse {
	resp := userResponse{
		ID:          item.ID,
		Name:        item.Name,
		Email:       item.Email,
		Status:      item.Status,
		Role:        item.Role,
		AcademyID:   item.AcademyID,
		AcademyName: item.AcademyName,
		CreatedAt:   item.CreatedAt.Format(timeFormat),
	}
	if item.LastLoginAt != nil {
		value := item.LastLoginAt.Format(timeFormat)
		resp.LastLoginAt = &value
	}
	return resp
}

func toUserListResponse(items []ports.UserItem) []userResponse {
	out := make([]userResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toUserResponse(item))
	}
	return out
}
