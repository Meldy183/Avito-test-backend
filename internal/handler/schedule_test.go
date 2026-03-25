package handler

import (
	"testing"
	"time"
)

func TestValidTime(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"09:00", true},
		{"23:59", true},
		{"00:00", true},
		{"25:00", false},
		{"9:00", true},
		{"abc", false},
		{"", false},
	}
	for _, tt := range tests {
		got := validTime(tt.input)
		if got != tt.want {
			t.Errorf("validTime(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestStartBeforeEnd(t *testing.T) {
	start, _ := time.Parse("15:04", "09:00")
	end, _ := time.Parse("15:04", "10:00")
	if !start.Before(end) {
		t.Error("09:00 should be before 10:00")
	}

	start2, _ := time.Parse("15:04", "10:00")
	end2, _ := time.Parse("15:04", "09:00")
	if start2.Before(end2) {
		t.Error("10:00 should not be before 09:00")
	}
}
