package calendar

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
	"golang.org/x/oauth2"
	gcal "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type Result struct {
	BusySlots            []models.CalendarSlot `json:"busy_slots"`
	SuggestedNewDeadline string                `json:"suggested_new_deadline"`
	DelayDays            int                   `json:"delay_days"`
	ConflictSummary      string                `json:"conflict_summary"`
	Source               string                `json:"source"` // google_calendar | demo_schedule
	Summary              string                `json:"summary"`
}

// ReadCalendar checks Google Calendar API v3 when an OAuth access token is configured,
// and gracefully falls back to synthetic demo slots stored in the repository.
func ReadCalendar(ctx context.Context, accessToken, calendarID string, fallbackSlots []models.CalendarSlot, currentDeadline string, estimatedHours float64) Result {
	source := "demo_schedule"
	slots := fallbackSlots

	if accessToken != "" {
		if calID := calendarID; calID == "" {
			calID = "primary"
		}
		liveSlots, err := fetchGoogleCalendarSlots(ctx, accessToken, calendarID, currentDeadline)
		if err == nil && len(liveSlots) >= 0 {
			source = "google_calendar"
			slots = liveSlots
		}
	}

	baseDate, err := time.Parse("2006-01-02", currentDeadline)
	if err != nil {
		baseDate = time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC)
	}

	// Calculate working days needed based on estimated hours (approx 4 effective hours/day buffer)
	extraDays := int(math.Ceil(estimatedHours / 4.0))
	if extraDays < 1 {
		extraDays = 1
	}

	// Detect overlapping busy slots near the deadline window
	var conflicts []string
	windowStart := baseDate.AddDate(0, 0, -2)
	windowEnd := baseDate.AddDate(0, 0, extraDays+2)
	for _, s := range slots {
		st, err1 := time.Parse("2006-01-02", s.StartDate)
		en, err2 := time.Parse("2006-01-02", s.EndDate)
		if err1 != nil || err2 != nil {
			continue
		}
		if !en.Before(windowStart) && !st.After(windowEnd) {
			if s.StartDate == s.EndDate {
				conflicts = append(conflicts, store.FormatDateIDShort(s.StartDate))
			} else {
				conflicts = append(conflicts, fmt.Sprintf("%s–%s", store.FormatDateIDShort(s.StartDate), store.FormatDateIDShort(s.EndDate)))
			}
		}
	}

	if len(conflicts) > 0 && extraDays < 2 {
		extraDays = 2
	}
	newDeadline := baseDate.AddDate(0, 0, extraDays).Format("2006-01-02")
	conflictSummary := "Tidak ada bentrok besar"
	summary := fmt.Sprintf("Usulan: %s (+%d hari)", store.FormatDateIDShort(newDeadline), extraDays)
	if len(conflicts) > 0 {
		conflictSummary = strings.Join(conflicts, ", ")
		summary = fmt.Sprintf("Bentrok %s · Usulan: %s (+%d hari)", conflictSummary, store.FormatDateIDShort(newDeadline), extraDays)
	}

	return Result{
		BusySlots:            slots,
		SuggestedNewDeadline: newDeadline,
		DelayDays:            extraDays,
		ConflictSummary:      conflictSummary,
		Source:               source,
		Summary:              summary,
	}
}

func fetchGoogleCalendarSlots(ctx context.Context, accessToken, calendarID, currentDeadline string) ([]models.CalendarSlot, error) {
	if calendarID == "" {
		calendarID = "primary"
	}
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken})
	srv, err := gcal.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return nil, err
	}
	base, err := time.Parse("2006-01-02", currentDeadline)
	if err != nil {
		base = time.Now()
	}
	tMin := base.AddDate(0, 0, -2).Format(time.RFC3339)
	tMax := base.AddDate(0, 0, 14).Format(time.RFC3339)
	evts, err := srv.Events.List(calendarID).
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(tMin).
		TimeMax(tMax).
		MaxResults(15).
		OrderBy("startTime").
		Do()
	if err != nil {
		return nil, err
	}
	out := make([]models.CalendarSlot, 0, len(evts.Items))
	for i, item := range evts.Items {
		start := item.Start.Date
		if start == "" && len(item.Start.DateTime) >= 10 {
			start = item.Start.DateTime[:10]
		}
		end := item.End.Date
		if end == "" && len(item.End.DateTime) >= 10 {
			end = item.End.DateTime[:10]
		}
		if start == "" {
			continue
		}
		if end == "" {
			end = start
		}
		out = append(out, models.CalendarSlot{
			ID:        int64(i + 1),
			Title:     item.Summary,
			StartDate: start,
			EndDate:   end,
			Source:    "google_calendar",
		})
	}
	return out, nil
}
