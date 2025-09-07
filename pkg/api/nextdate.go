package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

// normalizeDate resets time, keeping only the date
func normalizeDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// afterNow checks if date > now (date only)
func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	return y1 > y2 || (y1 == y2 && m1 > m2) || (y1 == y2 && m1 == m2 && d1 > d2)
}

// NextDate calculates the next task execution date after now
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat cannot be empty")
	}

	start, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", errors.New("invalid start date format")
	}

	now = normalizeDate(now)
	start = normalizeDate(start)
	parts := strings.Fields(repeat)

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("invalid d rule format")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("invalid interval for d rule")
		}
		for {
			start = start.AddDate(0, 0, interval)
			if afterNow(start, now) {
				return start.Format(DateFormat), nil
			}
		}

	case "y":
		for {
			start = start.AddDate(1, 0, 0)
			if afterNow(start, now) {
				return start.Format(DateFormat), nil
			}
		}

	case "w":
		if len(parts) != 2 {
			return "", errors.New("invalid w rule format")
		}
		days := parseInts(parts[1], 1, 7)
		if len(days) == 0 {
			return "", errors.New("no valid weekdays in w rule")
		}
		date := start
		for {
			date = date.AddDate(0, 0, 1)
			weekday := int(date.Weekday())
			if weekday == 0 {
				weekday = 7
			}
			if contains(days, weekday) && afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}

	case "m":
		if len(parts) < 2 {
			return "", errors.New("invalid m rule format")
		}
		dayParts := parseMonthDays(parts[1])
		if len(dayParts) == 0 {
			return "", errors.New("no valid month days in m rule")
		}
		date := start
		for {
			date = date.AddDate(0, 0, 1)
			last := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
			for _, d := range dayParts {
				day := d
				if d == -1 {
					day = last
				} else if d == -2 {
					day = last - 1
				}
				if date.Day() == day && afterNow(date, now) {
					return date.Format(DateFormat), nil
				}
			}
		}

	default:
		return "", errors.New("unsupported repeat rule")
	}
}

// parseInts parses a comma-separated string into a slice of integers
func parseInts(s string, min, max int) []int {
	parts := strings.Split(s, ",")
	var res []int
	for _, p := range parts {
		if v, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && v >= min && v <= max {
			res = append(res, v)
		}
	}
	return res
}

// parseMonthDays supports -1 and -2
func parseMonthDays(s string) []int {
	parts := strings.Split(s, ",")
	var res []int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "-1" {
			res = append(res, -1)
		} else if p == "-2" {
			res = append(res, -2)
		} else if v, err := strconv.Atoi(p); err == nil && v >= 1 && v <= 31 {
			res = append(res, v)
		}
	}
	return res
}

// contains checks if a number exists in a slice
func contains(arr []int, val int) bool {
	for _, v := range arr {
		if v == val {
			return true
		}
	}
	return false
}
