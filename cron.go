package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Schedule is a parsed five-field cron expression.
type Schedule struct {
	minutes       []int
	hours         []int
	doms          []int
	months        []int
	dows          []int
	domRestricted bool
	dowRestricted bool
}

// fieldBounds holds the inclusive low and high value for each cron field.
var fieldBounds = [5][2]int{
	{0, 59},
	{0, 23},
	{1, 31},
	{1, 12},
	{0, 6},
}

// ParseSchedule turns a five-field expression into a Schedule.
func ParseSchedule(expr string) (*Schedule, error) {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(fields))
	}
	parsed := make([][]int, 5)
	for i, field := range fields {
		values, err := parseField(field, fieldBounds[i][0], fieldBounds[i][1])
		if err != nil {
			return nil, fmt.Errorf("field %d (%q): %w", i+1, field, err)
		}
		parsed[i] = values
	}
	return &Schedule{
		minutes:       parsed[0],
		hours:         parsed[1],
		doms:          parsed[2],
		months:        parsed[3],
		dows:          parsed[4],
		domRestricted: fields[2] != "*",
		dowRestricted: fields[4] != "*",
	}, nil
}

// parseField expands one field into the sorted list of values it allows.
func parseField(spec string, lo, hi int) ([]int, error) {
	var values []int
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("empty list item")
		}
		step := 1
		if idx := strings.Index(part, "/"); idx >= 0 {
			n, err := strconv.Atoi(part[idx+1:])
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("bad step %q", part[idx+1:])
			}
			step = n
			part = part[:idx]
		}
		start, end := 0, 0
		switch {
		case part == "*":
			start, end = lo, hi
		case strings.Contains(part, "-"):
			bounds := strings.SplitN(part, "-", 2)
			a, err := strconv.Atoi(bounds[0])
			if err != nil {
				return nil, fmt.Errorf("bad range start %q", bounds[0])
			}
			b, err := strconv.Atoi(bounds[1])
			if err != nil {
				return nil, fmt.Errorf("bad range end %q", bounds[1])
			}
			start, end = a, b
		default:
			v, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("bad value %q", part)
			}
			start, end = v, v
		}
		if start < lo || end > hi || start > end {
			return nil, fmt.Errorf("%q is outside %d-%d", part, lo, hi)
		}
		for v := start; v <= end; v += step {
			values = append(values, v)
		}
	}
	sort.Ints(values)
	return dedupe(values), nil
}

// dedupe removes repeated values from a sorted slice.
func dedupe(values []int) []int {
	if len(values) < 2 {
		return values
	}
	out := values[:1]
	for _, v := range values[1:] {
		if v != out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}

// contains reports whether want is present in values.
func contains(values []int, want int) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// Matches reports whether t falls on the schedule.
func (s *Schedule) Matches(t time.Time) bool {
	if !contains(s.minutes, t.Minute()) || !contains(s.hours, t.Hour()) {
		return false
	}
	if !contains(s.months, int(t.Month())) {
		return false
	}
	domOK := contains(s.doms, t.Day())
	dowOK := contains(s.dows, int(t.Weekday()))
	if s.domRestricted && s.dowRestricted {
		return domOK || dowOK
	}
	return domOK && dowOK
}

// NextRuns returns up to count run times strictly after from.
func (s *Schedule) NextRuns(from time.Time, count int) []time.Time {
	if count <= 0 {
		return nil
	}
	runs := make([]time.Time, 0, count)
	cursor := from.Truncate(time.Minute).Add(time.Minute)
	limit := from.AddDate(5, 0, 0)
	for cursor.Before(limit) && len(runs) < count {
		if s.Matches(cursor) {
			runs = append(runs, cursor)
		}
		cursor = cursor.Add(time.Minute)
	}
	return runs
}
