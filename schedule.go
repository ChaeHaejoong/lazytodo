package main

import (
	"fmt"
	"time"
)

const dateLayout = "20060102"
const clockLayout = "1504"

type schedule struct {
	Date  string
	Clock string
}

type todo struct {
	ID    int
	Title string
	Memo  string
	Start schedule
	End   schedule
	Done  bool
}

func parseSchedule(date, clock string, now time.Time) (schedule, int, error) {
	if date != "" {
		if len(date) == 6 {
			date = "20" + date
		}
		if _, err := time.Parse(dateLayout, date); err != nil || len(date) != 8 {
			return schedule{}, 0, fmt.Errorf("Enter a valid date (YYYYMMDD or YYMMDD)")
		}
	}
	if clock != "" {
		if _, err := time.Parse(clockLayout, clock); err != nil || len(clock) != 4 {
			return schedule{}, 1, fmt.Errorf("Enter a valid time (HHMM)")
		}
		if date == "" {
			date = now.Format(dateLayout)
		}
	}
	return schedule{Date: date, Clock: clock}, 0, nil
}

func (s schedule) before(other schedule) bool {
	if s.Date == "" || other.Date == "" {
		return false
	}
	if s.Date != other.Date {
		return s.Date < other.Date
	}
	return s.Clock != "" && other.Clock != "" && s.Clock < other.Clock
}

func (s schedule) timeLabel() string {
	if len(s.Clock) != 4 {
		return ""
	}
	return s.Clock[:2] + ":" + s.Clock[2:]
}

func (s schedule) label() string {
	if s.Date == "" {
		return ""
	}
	date, err := time.Parse(dateLayout, s.Date)
	if err != nil {
		return s.Date
	}
	label := date.Format("2006-01-02")
	if s.Clock != "" {
		label += " " + s.timeLabel()
	}
	return label
}

func (t todo) hidden(now time.Time) bool {
	return t.Done && t.End.remaining(now) < 0
}

func (s schedule) remaining(now time.Time) time.Duration {
	if s.Date == "" {
		return time.Duration(1<<63 - 1)
	}
	layout, value := dateLayout, s.Date
	if s.Clock != "" {
		layout += clockLayout
		value += s.Clock
	}
	deadline, err := time.ParseInLocation(layout, value, now.Location())
	if err != nil {
		return time.Duration(1<<63 - 1)
	}
	if s.Clock == "" {
		deadline = deadline.AddDate(0, 0, 1).Add(-time.Nanosecond)
	}
	return deadline.Sub(now)
}

func moveMonth(date time.Time, offset int) time.Time {
	first := time.Date(date.Year(), date.Month()+time.Month(offset), 1, 0, 0, 0, 0, date.Location())
	last := first.AddDate(0, 1, -1)
	return first.AddDate(0, 0, min(date.Day(), last.Day())-1)
}
