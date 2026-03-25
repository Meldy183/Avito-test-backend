package service

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/model"
)

func TestGenerateSlots(t *testing.T) {
	roomID := uuid.New()
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		start     string
		end       string
		wantCount int
	}{
		{"2 hours → 4 slots", "09:00", "11:00", 4},
		{"30 min → 1 slot", "10:00", "10:30", 1},
		{"equal times → 0 slots", "09:00", "09:00", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &model.Schedule{StartTime: tt.start, EndTime: tt.end}
			slots, err := generateSlots(roomID, s, date)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(slots) != tt.wantCount {
				t.Errorf("got %d slots, want %d", len(slots), tt.wantCount)
			}
		})
	}
}

func TestGenerateSlots_StableUUID(t *testing.T) {
	roomID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	date := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	s := &model.Schedule{StartTime: "09:00", EndTime: "09:30"}

	slots1, _ := generateSlots(roomID, s, date)
	slots2, _ := generateSlots(roomID, s, date)

	if slots1[0].SlotID != slots2[0].SlotID {
		t.Error("slot UUID is not stable across calls")
	}
}

func TestDeterministicSlotUUID(t *testing.T) {
	roomID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	start := time.Date(2024, 6, 10, 9, 0, 0, 0, time.UTC)

	id1 := deterministicSlotUUID(roomID, start)
	id2 := deterministicSlotUUID(roomID, start)
	if id1 != id2 {
		t.Error("deterministicSlotUUID not deterministic")
	}
	if deterministicSlotUUID(roomID, start) == deterministicSlotUUID(roomID, start.Add(30*time.Minute)) {
		t.Error("different inputs produced same UUID")
	}
}

func TestIsoWeekday(t *testing.T) {
	tests := []struct {
		date time.Time
		want int32
	}{
		{time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC), 1}, // понедельник
		{time.Date(2024, 6, 14, 0, 0, 0, 0, time.UTC), 5}, // пятница
		{time.Date(2024, 6, 16, 0, 0, 0, 0, time.UTC), 7}, // воскресенье
	}
	for _, tt := range tests {
		got := isoWeekday(tt.date)
		if got != tt.want {
			t.Errorf("isoWeekday(%v) = %d, want %d", tt.date, got, tt.want)
		}
	}
}

func TestContainsDay(t *testing.T) {
	days := []int32{1, 3, 5}
	if !containsDay(days, 1) {
		t.Error("expected to contain 1")
	}
	if containsDay(days, 2) {
		t.Error("expected not to contain 2")
	}
}
