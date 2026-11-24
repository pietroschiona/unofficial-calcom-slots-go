// SPDX-FileCopyrightText: 2026 Pietro Schiona
// SPDX-License-Identifier: MIT

// Package slots is an independent Go port of Cal.com's getSlots
// (packages/features/schedules/lib/slots.ts). It reproduces the dayjs-based
// slot arithmetic, including its fixed-offset behaviour across DST boundaries.
package slots

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Range is a bookable window. Instants are absolute.
type Range struct{ Start, End time.Time }

// FromUser and ToUser are kept as the upstream JSON objects, not as narrow
// structs: upstream spreads them verbatim, so unknown fields must survive and
// absent fields must stay absent.
type FromUser = json.RawMessage

type ToUser = json.RawMessage

// OutOfOffice mirrors one entry of IOutOfOfficeData.
type OutOfOffice struct {
	FromUser         json.RawMessage `json:"fromUser"`
	ToUser           json.RawMessage `json:"toUser"`
	Reason           *string         `json:"reason"`
	Emoji            *string         `json:"emoji"`
	Notes            *string         `json:"notes"`
	ShowNotePublicly json.RawMessage `json:"showNotePublicly"`
}

// Input carries the arguments upstream's getSlots receives. The invitee date is
// represented by TimeZone: upstream only reads the time zone off it.
type Input struct {
	TimeZone                 string
	Frequency                int
	EventLength              int
	OffsetStart              int
	MinimumBookingNotice     int
	ShowOptimizedSlots       bool
	DateRanges               []Range
	DatesOutOfOffice         map[string]OutOfOffice
	DatesOutOfOfficeTimeZone string
}

// Slot is one bookable start time.
type Slot struct {
	Time             time.Time
	Away             bool
	FromUser         json.RawMessage
	ToUser           json.RawMessage
	Reason           *string
	Emoji            *string
	Notes            *string
	ShowNotePublicly json.RawMessage
}

const isoMillis = "2006-01-02T15:04:05.000Z"

// MarshalJSON writes the wire shape the oracle produces. User objects and
// showNotePublicly are copied from the input, as upstream spreads them.
func (s Slot) MarshalJSON() ([]byte, error) {
	type wire struct {
		Time             string          `json:"time"`
		Away             bool            `json:"away,omitempty"`
		FromUser         json.RawMessage `json:"fromUser,omitempty"`
		ToUser           json.RawMessage `json:"toUser,omitempty"`
		Reason           *string         `json:"reason,omitempty"`
		Emoji            *string         `json:"emoji,omitempty"`
		Notes            *string         `json:"notes,omitempty"`
		ShowNotePublicly json.RawMessage `json:"showNotePublicly,omitempty"`
	}
	return json.Marshal(wire{
		Time:             s.Time.UTC().Format(isoMillis),
		Away:             s.Away,
		FromUser:         compactOrNil(s.FromUser),
		ToUser:           compactOrNil(s.ToUser),
		Reason:           s.Reason,
		Emoji:            s.Emoji,
		Notes:            s.Notes,
		ShowNotePublicly: compactRaw(s.ShowNotePublicly),
	})
}

// compactRaw returns the value compacted, or nil when it is absent. A JSON
// null is kept: upstream emits showNotePublicly whenever the key exists.
func compactRaw(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return nil
	}
	return buf.Bytes()
}

// compactOrNil is compactRaw plus dropping JSON null, for the user objects:
// upstream spreads them only when they are truthy.
func compactOrNil(raw json.RawMessage) json.RawMessage {
	out := compactRaw(raw)
	if len(out) == 0 || string(out) == "null" {
		return nil
	}
	return out
}

// GetSlots mirrors getSlots(dateRanges, …) upstream. now replaces the implicit
// dayjs.utc() so results are reproducible.
func GetSlots(in Input, now time.Time) ([]Slot, error) {
	loc, err := time.LoadLocation(in.TimeZone)
	if err != nil {
		return nil, fmt.Errorf("invalid time zone %q: %w", in.TimeZone, err)
	}
	var oooLoc *time.Location
	if in.DatesOutOfOfficeTimeZone != "" {
		if oooLoc, err = time.LoadLocation(in.DatesOutOfOfficeTimeZone); err != nil {
			return nil, fmt.Errorf("invalid out-of-office time zone %q: %w", in.DatesOutOfOfficeTimeZone, err)
		}
	}

	frequency := float64(minimumOfOne(in.Frequency))
	eventLength := float64(minimumOfOne(in.EventLength))
	offsetStart := 0.0
	if in.OffsetStart != 0 {
		offsetStart = float64(minimumOfOne(in.OffsetStart))
	}
	interval := scheduleInterval(frequency)

	ordered := append([]Range(nil), in.DateRanges...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Start.Before(ordered[j].Start) })

	startTimeWithMinNotice := now.UTC().Add(minutes(float64(in.MinimumBookingNotice)))

	slots := make([]Slot, 0)
	seen := make(map[string]bool)
	boundaries := make([]int64, 0)

	for _, r := range ordered {
		start := r.Start
		if !r.Start.After(startTimeWithMinNotice) {
			start = startTimeWithMinNotice
		}
		start = start.Add(-time.Duration(start.Second())*time.Second - time.Duration(start.Nanosecond()))

		slot := zoneTimeFromInstant(start, loc)
		if math.Mod(float64(slot.minute()), interval) != 0 {
			slot = correctedStart(slot, r, interval, in.ShowOptimizedSlots, loc)
		}
		slot = slot.addMinutes(offsetStart)

		if len(boundaries) > 0 {
			keys := append([]int64(nil), boundaries...)
			sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
			var prev int64
			found := false
			for i := len(keys) - 1; i >= 0; i-- {
				if keys[i] < slot.instant().UnixMilli() {
					prev, found = keys[i], true
					break
				}
			}
			if found {
				prevBoundary := time.UnixMilli(prev)
				prevEnd := prevBoundary.Add(minutes(frequency + offsetStart))
				if prevEnd.After(slot.instant()) {
					if !prevBoundary.Before(r.Start) {
						slot = zoneTimeFromInstant(prevBoundary, loc)
					} else {
						slot = zoneTimeFromInstant(prevEnd, loc)
					}
				}
			}
		}

		for !slot.instant().Add(minutes(eventLength)).Add(-time.Second).After(r.End) {
			key := slot.instant().UTC().Format(isoMillis)
			if seen[key] {
				slot = slot.addMinutes(frequency + offsetStart)
				continue
			}
			boundaries = append(boundaries, slot.instant().UnixMilli())

			item := Slot{Time: slot.instant()}
			day := slot.instant().UTC().Format("2006-01-02")
			if oooLoc != nil {
				day = slot.instant().In(oooLoc).Format("2006-01-02")
			}
			if ooo, ok := in.DatesOutOfOffice[day]; ok {
				item.Away = true
				item.FromUser = ooo.FromUser
				item.ToUser = ooo.ToUser
				if truthy(ooo.Reason) {
					item.Reason = ooo.Reason
				}
				if truthy(ooo.Emoji) {
					item.Emoji = ooo.Emoji
				}
				if truthy(ooo.Notes) && showNoteTrue(ooo.ShowNotePublicly) {
					item.Notes = ooo.Notes
				}
				item.ShowNotePublicly = ooo.ShowNotePublicly
			}
			seen[key] = true
			slots = append(slots, item)
			slot = slot.addMinutes(frequency + offsetStart)
		}
	}
	return slots, nil
}

func correctedStart(slot zoneTime, r Range, interval float64, optimized bool, loc *time.Location) zoneTime {
	if !optimized {
		return slot.startOfHour(loc).addMinutes(math.Ceil(float64(slot.minute())/interval) * interval)
	}
	minute := float64(slot.minute())
	toNext := interval - math.Mod(minute, interval)
	toFifteen := 15 - math.Mod(minute, 15)
	toFive := 5 - math.Mod(minute, 5)
	extra := math.Mod(float64(r.End.Sub(slot.instant())/time.Minute), interval)

	switch {
	case extra >= toNext:
		return slot.addMinutes(toNext)
	case extra >= toFifteen:
		return slot.addMinutes(toFifteen)
	case extra >= toFive:
		return slot.addMinutes(toFive)
	}
	return slot
}

// zoneTime models the dayjs object after .tz(zone): a wall clock pinned at the
// offset in force when .tz() was called, so later adds move the wall clock and
// never re-derive the offset. startOf("hour") is the one operation that does
// re-derive it, because the upstream plugin reconstructs the hour through
// .tz(zone, true).
type zoneTime struct {
	wall time.Time // wall clock components, carried in UTC
	off  time.Duration
}

func zoneTimeFromInstant(t time.Time, loc *time.Location) zoneTime {
	local := t.In(loc)
	_, off := local.Zone()
	return zoneTime{wall: wallClock(local), off: time.Duration(off) * time.Second}
}

func wallClock(local time.Time) time.Time {
	return time.Date(local.Year(), local.Month(), local.Day(),
		local.Hour(), local.Minute(), local.Second(), local.Nanosecond(), time.UTC)
}

func (z zoneTime) instant() time.Time { return z.wall.Add(-z.off) }

func (z zoneTime) minute() int { return z.wall.Minute() }

func (z zoneTime) addMinutes(m float64) zoneTime {
	z.wall = z.wall.Add(minutes(m))
	return z
}

// startOfHour reproduces dayjs' overridden startOf for zoned objects:
// T = wall hour start read as an instant; a = zone wall clock at T;
// result = 2T - a in absolute time.
func (z zoneTime) startOfHour(loc *time.Location) zoneTime {
	t := z.wall.Truncate(time.Hour)
	a := wallClock(t.In(loc))
	u := t.Sub(a)
	return zoneTime{wall: a.Add(u), off: -u}
}

func minutes(m float64) time.Duration { return time.Duration(m * float64(time.Minute)) }

func minimumOfOne(v int) int {
	if v < 1 {
		return 1
	}
	return v
}

func truthy(p *string) bool { return p != nil && *p != "" }

// showNoteTrue mirrors `notes && showNotePublicly` upstream: only a truthy
// showNotePublicly lets the note through, so false and null both block it.
func showNoteTrue(raw json.RawMessage) bool {
	return string(compactRaw(raw)) == "true"
}

func scheduleInterval(frequency float64) float64 {
	interval := 1.0
	if raw := strings.TrimSpace(os.Getenv("NEXT_PUBLIC_AVAILABILITY_SCHEDULE_INTERVAL")); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && !math.IsNaN(v) && v != 0 {
			interval = v
		}
	}
	for _, candidate := range []float64{60, 30, 20, 15, 10, 5} {
		if math.Mod(frequency, candidate) == 0 {
			return candidate
		}
	}
	return interval
}
