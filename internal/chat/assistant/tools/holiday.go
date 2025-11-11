package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// HolidayTool returns holiday list lines "YYYY-MM-DD: Holiday Name"
type HolidayTool struct{}

func (t *HolidayTool) Name() string        { return "get_holidays" }
func (t *HolidayTool) Description() string { return "Gets local bank and public holidays." }
func (t *HolidayTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"before_date": map[string]string{"type": "string", "description": "RFC3339 date to include holidays before this date"},
			"after_date":  map[string]string{"type": "string", "description": "RFC3339 date to include holidays after this date"},
			"max_count":   map[string]string{"type": "integer", "description": "max number of holidays to return"},
		},
	}
}

func (t *HolidayTool) Execute(ctx context.Context, args string) (string, error) {
	// parse args
	var payload struct {
		BeforeDate string `json:"before_date,omitempty"`
		AfterDate  string `json:"after_date,omitempty"`
		MaxCount   int    `json:"max_count,omitempty"`
	}
	_ = json.Unmarshal([]byte(args), &payload)

	link := os.Getenv("HOLIDAY_CALENDAR_LINK")
	if link == "" {
		link = "https://www.officeholidays.com/ics/spain/catalonia"
	}

	events, err := LoadCalendar(ctx, link)
	if err != nil {
		return "failed to load holiday events", nil
	}

	var beforeT, afterT time.Time
	if payload.BeforeDate != "" {
		if tt, err := time.Parse(time.RFC3339, payload.BeforeDate); err == nil {
			beforeT = tt
		}
	}
	if payload.AfterDate != "" {
		if tt, err := time.Parse(time.RFC3339, payload.AfterDate); err == nil {
			afterT = tt
		}
	}

	var lines []string
	for _, ev := range events {
		start, err := ev.GetAllDayStartAt()
		if err != nil {
			continue
		}
		if !beforeT.IsZero() && start.After(beforeT) {
			continue
		}
		if !afterT.IsZero() && start.Before(afterT) {
			continue
		}
		summaryProp := ev.GetProperty(ics.ComponentPropertySummary)
		name := ""
		if summaryProp != nil {
			name = summaryProp.Value
		}
		lines = append(lines, fmt.Sprintf("%s: %s", start.Format("2006-01-02"), name))
	}

	// optional: limit results
	if payload.MaxCount > 0 && len(lines) > payload.MaxCount {
		lines = lines[:payload.MaxCount]
	}

	if len(lines) == 0 {
		return "no holidays found for the requested range", nil
	}
	return strings.Join(lines, "\n"), nil
}

// LoadCalendar downloads and parses an iCal URL into []*ics.VEvent
func LoadCalendar(ctx context.Context, icalURL string) ([]*ics.VEvent, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, icalURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	cal, err := ics.ParseCalendar(resp.Body)
	if err != nil {
		return nil, err
	}

	var events []*ics.VEvent
	for _, comp := range cal.Components {
		if ev, ok := comp.(*ics.VEvent); ok {
			events = append(events, ev)
		}
	}
	return events, nil
}
