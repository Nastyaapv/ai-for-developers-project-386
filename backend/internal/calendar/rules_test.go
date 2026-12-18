package calendar

import (
	"testing"
	"time"
)

func moscow(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, MoscowLocation)
}

func TestIntersectsHalfOpenIntervals(t *testing.T) {
	cases := []struct {
		name                 string
		aStart, aEnd         time.Time
		bStart, bEnd         time.Time
		expectedIntersection bool
	}{
		{
			name:                 "adjacent intervals do not intersect",
			aStart:               moscow(2026, 12, 14, 10, 0),
			aEnd:                 moscow(2026, 12, 14, 11, 0),
			bStart:               moscow(2026, 12, 14, 11, 0),
			bEnd:                 moscow(2026, 12, 14, 12, 0),
			expectedIntersection: false,
		},
		{
			name:                 "partial overlap intersects",
			aStart:               moscow(2026, 12, 14, 10, 0),
			aEnd:                 moscow(2026, 12, 14, 11, 0),
			bStart:               moscow(2026, 12, 14, 10, 30),
			bEnd:                 moscow(2026, 12, 14, 11, 30),
			expectedIntersection: true,
		},
		{
			name:                 "full containment intersects",
			aStart:               moscow(2026, 12, 14, 10, 0),
			aEnd:                 moscow(2026, 12, 14, 11, 0),
			bStart:               moscow(2026, 12, 14, 10, 15),
			bEnd:                 moscow(2026, 12, 14, 10, 45),
			expectedIntersection: true,
		},
		{
			name:                 "touching at start does not intersect",
			aStart:               moscow(2026, 12, 14, 10, 0),
			aEnd:                 moscow(2026, 12, 14, 11, 0),
			bStart:               moscow(2026, 12, 14, 9, 0),
			bEnd:                 moscow(2026, 12, 14, 10, 0),
			expectedIntersection: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Intersects(tc.aStart, tc.aEnd, tc.bStart, tc.bEnd); got != tc.expectedIntersection {
				t.Fatalf("Intersects = %v, want %v", got, tc.expectedIntersection)
			}
		})
	}
}

func TestStepUsesMinimumActiveDurationWithFloor(t *testing.T) {
	schedule := DefaultSchedule()
	if got := schedule.Step(nil); got != 15 {
		t.Fatalf("step(nil) = %d, want 15", got)
	}
	if got := schedule.Step([]int{5, 10}); got != 15 {
		t.Fatalf("step small = %d, want 15", got)
	}
	if got := schedule.Step([]int{60, 30, 45}); got != 30 {
		t.Fatalf("step mixed = %d, want 30", got)
	}
	if got := schedule.Step([]int{60}); got != 60 {
		t.Fatalf("step single = %d, want 60", got)
	}
}

func TestGenerateSlotsWindowWeekdaysHoursAndLastStart(t *testing.T) {
	// 14 декабря 2026 — понедельник.
	now := moscow(2026, 12, 14, 8, 0)
	schedule := DefaultSchedule()
	slots := schedule.GenerateSlots(now, 60, []int{15, 30, 60}, nil)

	// 10 будних дней в окне 14 дней (14–27 декабря 2026), по 33 старта с 09:00 до 17:00.
	if len(slots) != 10*33 {
		t.Fatalf("len(slots) = %d, want %d", len(slots), 10*33)
	}
	if !slots[0].Start.Equal(moscow(2026, 12, 14, 9, 0)) {
		t.Fatalf("first start = %s", slots[0].Start)
	}
	if !slots[0].End.Equal(moscow(2026, 12, 14, 10, 0)) {
		t.Fatalf("first end = %s", slots[0].End)
	}
	last := slots[len(slots)-1]
	if !last.Start.Equal(moscow(2026, 12, 25, 17, 0)) {
		t.Fatalf("last start = %s, want 2026-12-25 17:00", last.Start)
	}
	if !last.End.Equal(moscow(2026, 12, 25, 18, 0)) {
		t.Fatalf("last end = %s, want 2026-12-25 18:00", last.End)
	}
	for _, slot := range slots {
		weekday := slot.Start.Weekday()
		if weekday == time.Saturday || weekday == time.Sunday {
			t.Fatalf("slot on weekend: %s", slot.Start)
		}
		if _, offset := slot.Start.Zone(); offset != 3*60*60 {
			t.Fatalf("slot offset = %d, want +03:00", offset)
		}
	}
	// 26–27 декабря — выходные, 28 декабря уже вне окна.
	for _, slot := range slots {
		if slot.Start.After(moscow(2026, 12, 25, 23, 59)) {
			t.Fatalf("slot outside window: %s", slot.Start)
		}
	}
}

func TestGenerateSlotsRecalculatesStepForActiveTypes(t *testing.T) {
	now := moscow(2026, 12, 14, 8, 0)
	schedule := DefaultSchedule()

	slots60 := schedule.GenerateSlots(now, 60, []int{60}, nil)
	if len(slots60) != 10*9 {
		t.Fatalf("step 60 len = %d, want %d", len(slots60), 10*9)
	}
	slots30 := schedule.GenerateSlots(now, 60, []int{30, 60}, nil)
	if len(slots30) != 10*17 {
		t.Fatalf("step 30 len = %d, want %d", len(slots30), 10*17)
	}
}

func TestGenerateSlotsSkipsPastAndBookedIntervals(t *testing.T) {
	now := moscow(2026, 12, 14, 10, 7)
	schedule := DefaultSchedule()
	booked := []Interval{{
		Start: moscow(2026, 12, 14, 11, 0),
		End:   moscow(2026, 12, 14, 11, 30),
	}}
	slots := schedule.GenerateSlots(now, 15, []int{15}, booked)

	first := slots[0]
	if !first.Start.Equal(moscow(2026, 12, 14, 10, 15)) {
		t.Fatalf("first start = %s, want 10:15", first.Start)
	}
	for _, slot := range slots {
		if slot.Start.Before(now) {
			t.Fatalf("past slot returned: %s", slot.Start)
		}
		if Intersects(slot.Start, slot.End, booked[0].Start, booked[0].End) {
			t.Fatalf("booked slot returned: %s", slot.Start)
		}
	}
	for _, slot := range slots {
		if slot.Start.Equal(moscow(2026, 12, 14, 10, 45)) {
			return
		}
	}
	t.Fatalf("expected slot 10:45 to remain free")
}

func TestGenerateSlotsForThirtyMinutesAroundBooking(t *testing.T) {
	now := moscow(2026, 12, 14, 8, 0)
	schedule := DefaultSchedule()
	booked := []Interval{{
		Start: moscow(2026, 12, 14, 10, 0),
		End:   moscow(2026, 12, 14, 10, 30),
	}}
	slots := schedule.GenerateSlots(now, 30, []int{15, 30}, booked)
	has := func(hour, minute int) bool {
		for _, slot := range slots {
			if slot.Start.Equal(moscow(2026, 12, 14, hour, minute)) {
				return true
			}
		}
		return false
	}
	if has(9, 45) || has(10, 0) || has(10, 15) {
		t.Fatalf("overlapping starts must be excluded")
	}
	if !has(9, 30) || !has(10, 30) {
		t.Fatalf("non-overlapping starts must be present")
	}
}

func TestValidateStart(t *testing.T) {
	schedule := DefaultSchedule()
	now := moscow(2026, 12, 14, 8, 0)
	active := []int{15, 30, 60}

	valid := []time.Time{
		moscow(2026, 12, 14, 9, 0),
		moscow(2026, 12, 14, 17, 0),
		moscow(2026, 12, 15, 10, 15),
	}
	for _, start := range valid {
		if err := schedule.ValidateStart(now, start, 60, active); err != nil {
			t.Fatalf("expected valid start %s, got %v", start, err)
		}
	}

	invalid := []struct {
		name     string
		start    time.Time
		duration int
	}{
		{name: "weekend", start: moscow(2026, 12, 19, 10, 0), duration: 60},
		{name: "before window", start: moscow(2026, 12, 13, 10, 0), duration: 60},
		{name: "after window", start: moscow(2026, 12, 28, 10, 0), duration: 60},
		{name: "before work hours", start: moscow(2026, 12, 14, 8, 45), duration: 15},
		{name: "does not fit work hours", start: moscow(2026, 12, 14, 17, 15), duration: 60},
		{name: "off grid", start: moscow(2026, 12, 14, 10, 10), duration: 15},
		{name: "past", start: moscow(2026, 12, 14, 7, 45), duration: 15},
		{name: "wrong offset", start: time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC), duration: 60},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if err := schedule.ValidateStart(now, tc.start, tc.duration, active); err == nil {
				t.Fatalf("expected validation error for %s", tc.start)
			}
		})
	}
}
