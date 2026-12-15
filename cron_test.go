package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestParseFieldList(t *testing.T) {
	values, err := parseField("0,15,30,45", 0, 59)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []int{0, 15, 30, 45}
	if len(values) != len(want) {
		t.Fatalf("got %v, want %v", values, want)
	}
	for i := range want {
		if values[i] != want[i] {
			t.Fatalf("got %v, want %v", values, want)
		}
	}
}

func TestParseFieldStepAndRange(t *testing.T) {
	values, err := parseField("5-25/10", 0, 59)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []int{5, 15, 25}
	if len(values) != len(want) {
		t.Fatalf("got %v, want %v", values, want)
	}
	for i := range want {
		if values[i] != want[i] {
			t.Fatalf("got %v, want %v", values, want)
		}
	}
}

func TestParseFieldRejectsBadInput(t *testing.T) {
	if _, err := parseField("60", 0, 59); err == nil {
		t.Fatal("expected an error for minute 60")
	}
	if _, err := parseField("*/0", 0, 59); err == nil {
		t.Fatal("expected an error for a zero step")
	}
	if _, err := parseField("", 0, 59); err == nil {
		t.Fatal("expected an error for an empty field")
	}
}

func TestParseScheduleNeedsFiveFields(t *testing.T) {
	if _, err := ParseSchedule("* * * *"); err == nil {
		t.Fatal("expected an error for four fields")
	}
}

func TestNextRunsQuarterHour(t *testing.T) {
	schedule, err := ParseSchedule("0,15,30,45 * * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	from := time.Date(2024, 3, 1, 10, 7, 0, 0, time.UTC)
	runs := schedule.NextRuns(from, 4)
	want := []string{
		"2024-03-01T10:15:00Z",
		"2024-03-01T10:30:00Z",
		"2024-03-01T10:45:00Z",
		"2024-03-01T11:00:00Z",
	}
	if len(runs) != len(want) {
		t.Fatalf("got %d runs, want %d", len(runs), len(want))
	}
	for i := range want {
		if got := runs[i].Format(time.RFC3339); got != want[i] {
			t.Fatalf("run %d: got %s, want %s", i, got, want[i])
		}
	}
}

func TestNextRunsDaily(t *testing.T) {
	schedule, err := ParseSchedule("30 2 * * *")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	from := time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC)
	runs := schedule.NextRuns(from, 2)
	if len(runs) != 2 {
		t.Fatalf("got %d runs, want 2", len(runs))
	}
	if got := runs[0].Format(time.RFC3339); got != "2024-03-02T02:30:00Z" {
		t.Fatalf("first run: got %s", got)
	}
	if got := runs[1].Format(time.RFC3339); got != "2024-03-03T02:30:00Z" {
		t.Fatalf("second run: got %s", got)
	}
}

func TestDayOfMonthOrDayOfWeek(t *testing.T) {
	schedule, err := ParseSchedule("0 0 1 * 1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	from := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	runs := schedule.NextRuns(from, 3)
	want := []string{
		"2024-03-04T00:00:00Z",
		"2024-03-11T00:00:00Z",
		"2024-03-18T00:00:00Z",
	}
	if len(runs) != len(want) {
		t.Fatalf("got %d runs, want %d", len(runs), len(want))
	}
	for i := range want {
		if got := runs[i].Format(time.RFC3339); got != want[i] {
			t.Fatalf("run %d: got %s, want %s", i, got, want[i])
		}
	}
}

func TestRunJSON(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{"0,15,30,45 * * * *", "--from", "2024-03-01T10:07:00Z", "--count", "2", "--json"}, &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var stamps []string
	if err := json.Unmarshal(buf.Bytes(), &stamps); err != nil {
		t.Fatalf("output is not valid json: %v", err)
	}
	if len(stamps) != 2 || stamps[0] != "2024-03-01T10:15:00Z" {
		t.Fatalf("unexpected stamps: %v", stamps)
	}
}

func TestRunRejectsBadCount(t *testing.T) {
	var buf bytes.Buffer
	if err := run([]string{"* * * * *", "--count", "0"}, &buf); err == nil {
		t.Fatal("expected an error for --count 0")
	}
}

func TestRunNeedsExpression(t *testing.T) {
	var buf bytes.Buffer
	err := run([]string{"--count", "3"}, &buf)
	if err == nil {
		t.Fatal("expected an error when no expression is given")
	}
	if !strings.Contains(err.Error(), "usage") {
		t.Fatalf("error should mention usage: %v", err)
	}
}
