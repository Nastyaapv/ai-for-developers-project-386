// Package calendar содержит чистые правила календаря и бронирования.
package calendar

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

const (
	DefaultWorkStartMinute = 9 * 60
	DefaultWorkEndMinute   = 18 * 60
	DefaultWindowDays      = 14
	MinStepMinutes         = 15
)

// MoscowLocation — фиксированный часовой пояс Europe/Moscow (+03:00).
var MoscowLocation = time.FixedZone("Europe/Moscow", 3*60*60)

// Schedule задаёт окно записи, рабочие часы и часовой пояс.
type Schedule struct {
	Loc             *time.Location
	WorkStartMinute int
	WorkEndMinute   int
	WindowDays      int
}

// DefaultSchedule возвращает значения по умолчанию: 09:00–18:00, 14 дней, Europe/Moscow.
func DefaultSchedule() Schedule {
	return Schedule{
		Loc:             MoscowLocation,
		WorkStartMinute: DefaultWorkStartMinute,
		WorkEndMinute:   DefaultWorkEndMinute,
		WindowDays:      DefaultWindowDays,
	}
}

// Interval — полуоткрытый интервал [Start, End).
type Interval struct {
	Start time.Time
	End   time.Time
}

// Intersects сообщает, пересекаются ли полуоткрытые интервалы [aStart, aEnd) и [bStart, bEnd).
func Intersects(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

// Step возвращает общий шаг сетки: минимальная длительность среди активных типов, но не меньше 15 минут.
func (s Schedule) Step(activeDurations []int) int {
	step := MinStepMinutes
	if len(activeDurations) == 0 {
		return step
	}
	minDuration := activeDurations[0]
	for _, d := range activeDurations[1:] {
		if d < minDuration {
			minDuration = d
		}
	}
	if minDuration > step {
		step = minDuration
	}
	return step
}

// StartOfDay возвращает начало календарного дня в часовом поясе расписания.
func (s Schedule) StartOfDay(t time.Time) time.Time {
	t = t.In(s.Loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, s.Loc)
}

// GenerateSlots вычисляет свободные слоты типа встречи длительностью eventDuration
// в окне [сегодня, сегодня + WindowDays - 1] по часовому поясу расписания.
func (s Schedule) GenerateSlots(
	now time.Time,
	eventDuration int,
	activeDurations []int,
	bookings []Interval,
) []Interval {
	step := s.Step(activeDurations)
	now = now.In(s.Loc)
	today := s.StartOfDay(now)
	slots := make([]Interval, 0)

	for dayOffset := 0; dayOffset < s.WindowDays; dayOffset++ {
		day := today.AddDate(0, 0, dayOffset)
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			continue
		}
		workStart := day.Add(time.Duration(s.WorkStartMinute) * time.Minute)
		workEnd := day.Add(time.Duration(s.WorkEndMinute) * time.Minute)

		for start := workStart; !start.Add(time.Duration(eventDuration) * time.Minute).After(workEnd); start = start.Add(time.Duration(step) * time.Minute) {
			end := start.Add(time.Duration(eventDuration) * time.Minute)
			if start.Before(now) {
				continue
			}
			conflict := false
			for _, b := range bookings {
				if Intersects(start, end, b.Start, b.End) {
					conflict = true
					break
				}
			}
			if !conflict {
				slots = append(slots, Interval{Start: start, End: end})
			}
		}
	}

	sort.Slice(slots, func(i, j int) bool {
		return slots[i].Start.Before(slots[j].Start)
	})
	return slots
}

// ValidateStart проверяет, что старт брони находится в окне, рабочем дне, рабочих часах,
// в будущем и на сетке с общим шагом активных типов.
func (s Schedule) ValidateStart(now time.Time, start time.Time, duration int, activeDurations []int) error {
	_, offset := start.Zone()
	if offset != 3*60*60 {
		return errors.New("время должно быть указано в часовом поясе Europe/Moscow (+03:00)")
	}
	start = start.In(s.Loc)
	if start.Second() != 0 || start.Nanosecond() != 0 {
		return errors.New("время должно быть кратно минуте")
	}

	now = now.In(s.Loc)
	today := s.StartOfDay(now)
	day := s.StartOfDay(start)
	lastDay := today.AddDate(0, 0, s.WindowDays-1)
	if day.Before(today) || day.After(lastDay) {
		return fmt.Errorf("дата вне окна записи: доступны %d дней, начиная с сегодняшнего", s.WindowDays)
	}
	if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		return errors.New("запись доступна только в будние дни")
	}
	if start.Before(now) {
		return errors.New("нельзя записаться на прошедшее время")
	}

	workStart := day.Add(time.Duration(s.WorkStartMinute) * time.Minute)
	workEnd := day.Add(time.Duration(s.WorkEndMinute) * time.Minute)
	if start.Before(workStart) {
		return errors.New("время раньше начала рабочих часов")
	}
	end := start.Add(time.Duration(duration) * time.Minute)
	if end.After(workEnd) {
		return errors.New("встреча не помещается в рабочие часы")
	}

	step := s.Step(activeDurations)
	diff := start.Sub(workStart)
	if diff < 0 || diff%(time.Duration(step)*time.Minute) != 0 {
		return fmt.Errorf("время не совпадает с сеткой слотов с шагом %d минут", step)
	}
	return nil
}
