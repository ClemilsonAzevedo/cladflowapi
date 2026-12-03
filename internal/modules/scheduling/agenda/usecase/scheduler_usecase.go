package usecase

import (
	"context"
	"time"

	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/entity"
	"github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/agenda/ports"
	attendanceports "github.com/clemilsonazevedo/cladflow/cladflowapi/internal/modules/scheduling/attendance/ports"
)

type RecurrenceExpander interface {
	Expand(rule, dates *string, dtstart, from, to time.Time) ([]time.Time, error)
}

type SchedulerUseCase struct {
	events       ports.EventRepository
	participants ports.EventParticipantRepository
	attendance   attendanceports.AttendanceRepository
	bulkPending  ports.AttendanceQueryRepository
	expander     RecurrenceExpander
	now          func() time.Time

	CheckInLeadTime          time.Duration
	MissedGrace              time.Duration
	RecurrenceHorizon        time.Duration
	RecurrenceMaxPerTemplate int
}

func NewScheduler(
	events ports.EventRepository,
	participants ports.EventParticipantRepository,
	attendance attendanceports.AttendanceRepository,
	bulkPending ports.AttendanceQueryRepository,
	expander RecurrenceExpander,
) *SchedulerUseCase {
	return &SchedulerUseCase{
		events:                   events,
		participants:             participants,
		attendance:               attendance,
		bulkPending:              bulkPending,
		expander:                 expander,
		now:                      time.Now,
		CheckInLeadTime:          30 * time.Minute,
		MissedGrace:              2 * time.Hour,
		RecurrenceHorizon:        8 * 7 * 24 * time.Hour, // 8 semanas
		RecurrenceMaxPerTemplate: 200,
	}
}

type SweepResult struct {
	Opened                  int
	AwaitingConfirmation    int
	AutoMissedRecords       int
	MaterializedOccurrences int
	MaterializedTemplates   int
}

func (uc *SchedulerUseCase) Sweep(ctx context.Context) (SweepResult, error) {
	var result SweepResult
	now := uc.now()

	if err := uc.materializeRecurrences(ctx, now, &result); err != nil {
		return result, err
	}

	due, err := uc.events.FindDueForCheckIn(ctx, uc.CheckInLeadTime, now)
	if err != nil {
		return result, err
	}
	for _, i := range nearestDueByAcademy(due) {
		if err := uc.openCheckIn(ctx, &due[i], now); err != nil {
			return result, err
		}
		result.Opened++
	}

	closing, err := uc.events.FindDueForConfirmation(ctx, now)
	if err != nil {
		return result, err
	}
	graceCutoff := now.Add(-uc.MissedGrace)
	for i := range closing {
		ev := &closing[i]

		if ev.EndsAt.Before(graceCutoff) || ev.EndsAt.Equal(graceCutoff) {
			marked, err := uc.attendance.MarkUnresolvedAsMissed(ctx, ev.ID, now)
			if err != nil {
				return result, err
			}
			if ev.ResponsibleInstructorID != nil && *ev.ResponsibleInstructorID != "" {
				instructorMarked, err := uc.attendance.EnsureResponsibleInstructorMissed(ctx, ev.ID, *ev.ResponsibleInstructorID, now)
				if err != nil {
					return result, err
				}
				marked += instructorMarked
			}
			result.AutoMissedRecords += marked
		}

		ev.Status = entity.EventStatusAwaitingConfirmation
		if err := uc.events.Update(ctx, ev); err != nil {
			return result, err
		}
		result.AwaitingConfirmation++
	}

	return result, nil
}

func nearestDueByAcademy(events []entity.Event) []int {
	selected := make(map[string]int)
	order := make([]int, 0, len(events))
	for i := range events {
		academyID := events[i].AcademyID
		if academyID == "" {
			academyID = "__unknown__"
		}
		current, ok := selected[academyID]
		if !ok {
			selected[academyID] = i
			order = append(order, i)
			continue
		}
		if events[i].StartsAt.Before(events[current].StartsAt) {
			selected[academyID] = i
			for pos, idx := range order {
				if idx == current {
					order[pos] = i
					break
				}
			}
		}
	}
	return order
}

func (uc *SchedulerUseCase) materializeRecurrences(ctx context.Context, now time.Time, result *SweepResult) error {
	horizon := now.Add(uc.RecurrenceHorizon)
	templates, err := uc.events.FindRecurrenceTemplatesNeedingMaterialization(ctx, ports.RecurrenceTemplateFilter{
		Now: now, Horizon: horizon,
	})
	if err != nil {
		return err
	}

	for i := range templates {
		tpl := &templates[i]
		from := now
		if tpl.RecurrenceMaterializedUntil != nil && tpl.RecurrenceMaterializedUntil.After(from) {
			from = *tpl.RecurrenceMaterializedUntil
		}
		if tpl.StartsAt.Before(from) {
			from = tpl.StartsAt
		}

		occurrences, err := uc.expander.Expand(tpl.RecurrenceRule, tpl.RecurrenceDates, tpl.StartsAt, from, horizon)
		if err != nil {
			continue
		}

		existing, err := uc.events.FindOccurrenceTimes(ctx, tpl.ID)
		if err != nil {
			return err
		}

		duration := tpl.EndsAt.Sub(tpl.StartsAt)
		created := 0
		for _, occ := range occurrences {
			if _, ok := existing[occ.Unix()]; ok {
				continue
			}
			if created >= uc.RecurrenceMaxPerTemplate {
				break
			}
			child := buildRecurrenceChild(tpl, occ, duration)
			if err := uc.events.Create(ctx, child); err != nil {
				return err
			}
			created++
		}
		result.MaterializedOccurrences += created

		tpl.RecurrenceMaterializedUntil = &horizon
		if err := uc.events.Update(ctx, tpl); err != nil {
			return err
		}
		result.MaterializedTemplates++
	}

	return nil
}

func buildRecurrenceChild(tpl *entity.Event, occurrence time.Time, duration time.Duration) *entity.Event {
	occCopy := occurrence
	parentID := tpl.ID
	return &entity.Event{
		AcademyID:               tpl.AcademyID,
		LocationID:              tpl.LocationID,
		ResponsibleInstructorID: tpl.ResponsibleInstructorID,
		Type:                    tpl.Type,
		Status:                  entity.EventStatusScheduled,
		Title:                   tpl.Title,
		Description:             tpl.Description,
		Category:                tpl.Category,
		CategoryAccent:          tpl.CategoryAccent,
		StartsAt:                occurrence,
		EndsAt:                  occurrence.Add(duration),
		Capacity:                tpl.Capacity,
		TrainingType:            tpl.TrainingType,
		TrainingLevel:           tpl.TrainingLevel,
		ExternalLocationName:    tpl.ExternalLocationName,
		ExternalLocationDetails: tpl.ExternalLocationDetails,
		RecurrenceLabel:         tpl.RecurrenceLabel,
		RecurrenceParentID:      &parentID,
		RecurrenceOccurrenceAt:  &occCopy,
		IsRecurrenceException:   false,
		PublishedAt:             tpl.PublishedAt,
		CreatedBy:               tpl.CreatedBy,
		UpdatedBy:               tpl.UpdatedBy,
	}
}

func (uc *SchedulerUseCase) openCheckIn(ctx context.Context, event *entity.Event, now time.Time) error {
	enrolled, err := uc.participants.ListByEvent(ctx, event.ID)
	if err != nil {
		return err
	}
	pending := buildPendingRecords(event.ID, enrolled, now)
	if len(pending) > 0 {
		event.Status = entity.EventStatusOpenForCheckIn
		return uc.events.OpenCheckInExclusive(ctx, event, pending)
	}
	event.Status = entity.EventStatusOpenForCheckIn
	return uc.events.OpenCheckInExclusive(ctx, event, pending)
}
