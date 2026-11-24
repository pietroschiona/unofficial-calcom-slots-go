// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Pietro Schiona

package slots

import (
	"encoding/json"
	"fmt"
	"time"
)

// Scenario is the JSON fixture format used by the corpus, the CLI and the
// benchmark. now and inviteeDate are RFC 3339 instants; timeZone replaces the
// invitee Date object upstream reads the zone from.
type Scenario struct {
	Now                      string                        `json:"now"`
	TimeZone                 string                        `json:"timeZone"`
	InviteeDate              string                        `json:"inviteeDate"`
	Frequency                int                           `json:"frequency"`
	EventLength              int                           `json:"eventLength"`
	OffsetStart              int                           `json:"offsetStart"`
	MinimumBookingNotice     int                           `json:"minimumBookingNotice"`
	ShowOptimizedSlots       *bool                         `json:"showOptimizedSlots"`
	DateRanges               []struct{ Start, End string } `json:"dateRanges"`
	DatesOutOfOffice         map[string]OutOfOffice        `json:"datesOutOfOffice"`
	DatesOutOfOfficeTimeZone string                        `json:"datesOutOfOfficeTimeZone"`
}

// Parse turns a Scenario into GetSlots arguments.
func (s Scenario) Parse() (Input, time.Time, error) {
	now, err := time.Parse(time.RFC3339, s.Now)
	if err != nil {
		return Input{}, time.Time{}, fmt.Errorf("now: %w", err)
	}
	in := Input{
		TimeZone:                 s.TimeZone,
		Frequency:                s.Frequency,
		EventLength:              s.EventLength,
		OffsetStart:              s.OffsetStart,
		MinimumBookingNotice:     s.MinimumBookingNotice,
		DatesOutOfOffice:         s.DatesOutOfOffice,
		DatesOutOfOfficeTimeZone: s.DatesOutOfOfficeTimeZone,
	}
	if s.ShowOptimizedSlots != nil {
		in.ShowOptimizedSlots = *s.ShowOptimizedSlots
	}
	for _, r := range s.DateRanges {
		start, err := time.Parse(time.RFC3339, r.Start)
		if err != nil {
			return Input{}, time.Time{}, fmt.Errorf("range start: %w", err)
		}
		end, err := time.Parse(time.RFC3339, r.End)
		if err != nil {
			return Input{}, time.Time{}, fmt.Errorf("range end: %w", err)
		}
		in.DateRanges = append(in.DateRanges, Range{Start: start, End: end})
	}
	return in, now, nil
}

// ReadScenario decodes one scenario file.
func ReadScenario(raw []byte) (Input, time.Time, error) {
	var s Scenario
	if err := json.Unmarshal(raw, &s); err != nil {
		return Input{}, time.Time{}, err
	}
	return s.Parse()
}
