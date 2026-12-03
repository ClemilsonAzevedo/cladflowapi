package attendance

import (
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/entity"
)

const timeFormat = time.RFC3339

func formatPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(timeFormat)
	return &s
}

func toRecordResponse(r *entity.AttendanceRecord) recordResponse {
	return recordResponse{
		ID:                      r.ID,
		EventID:                 r.EventID,
		AthleteID:               r.AthleteID,
		InstructorID:            r.InstructorID,
		Role:                    string(r.Role),
		Status:                  string(r.Status),
		IsSelfRequest:           r.IsSelfRequest,
		PendingMarkedAt:         formatPtr(r.PendingMarkedAt),
		LocationValidatedAt:     formatPtr(r.LocationValidatedAt),
		ConfirmedAt:             formatPtr(r.ConfirmedAt),
		ConfirmedByInstructorID: r.ConfirmedByInstructorID,
		JustifiedAt:             formatPtr(r.JustifiedAt),
		JustificationNote:       r.JustificationNote,
		LastValidatedLatitude:   r.LastValidatedLatitude,
		LastValidatedLongitude:  r.LastValidatedLongitude,
		DistanceMeters:          r.DistanceMeters,
		Source:                  string(r.Source),
		ClientMutationID:        r.ClientMutationID,
		CreatedAt:               r.CreatedAt.Format(timeFormat),
		UpdatedAt:               r.UpdatedAt.Format(timeFormat),
	}
}

func toRecordsResponse(items []entity.AttendanceRecord) []recordResponse {
	out := make([]recordResponse, 0, len(items))
	for i := range items {
		out = append(out, toRecordResponse(&items[i]))
	}
	return out
}
