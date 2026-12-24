package udf

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// hours is when a market trades on each day of the week. A break in a day is left
// out: a day has one session, from its first start to its last end. The zero value
// is unknown.
type hours map[time.Weekday]span

// span is in minutes from the midnight that begins the trading day. A session that
// starts on the evening before starts below zero.
type span struct{ from, to int }

const minutesInDay = 24 * 60

var hoursPattern = regexp.MustCompile(`^(\d\d)(\d\d)(?:F([1-6]?))?-(\d\d)(\d\d)(?:F([1-6]?))?$`)

var errHours = errors.New("the hours of the session cannot be read")

// parseHours reads UDF's text for the hours, such as 0930-1600,
// 0930-1130,1300-1500 or 1700F-1600:2|1800-1600. Days are 1 for Sunday to 7 for
// Saturday; without them, a part is for Monday to Friday, except for a day that
// another part names.
func parseHours(text string) (hours, error) {
	// After a change, the hours in force are the last. A lone digit says on which
	// day the week begins, which matters only to weekly bars.
	text = text[strings.LastIndex(text, "/")+1:]
	for part := range strings.SplitSeq(text, ";") {
		if len(part) > 1 {
			text = part
		}
	}
	out, named := hours{}, hours{}
	if text == "24x7" {
		for day := range 7 {
			out[time.Weekday(day)] = span{0, minutesInDay}
		}
		return out, nil
	}
	for part := range strings.SplitSeq(text, "|") {
		times, days, given := strings.Cut(part, ":")
		s, err := parseSpan(times)
		if err != nil {
			return nil, err
		}
		if !given {
			for day := time.Monday; day <= time.Friday; day++ {
				out[day] = s
			}
		}
		for _, d := range days {
			if d < '1' || d > '7' {
				return nil, errHours
			}
			named[time.Weekday(d-'1')] = s
		}
	}
	for day, s := range named {
		out[day] = s
	}
	return out, nil
}

// parseSpan reads the sessions of one day.
func parseSpan(text string) (span, error) {
	var all []span
	for part := range strings.SplitSeq(text, ",") {
		m := hoursPattern.FindStringSubmatch(part)
		if m == nil {
			return span{}, errHours
		}
		s := span{minutes(m[1], m[2]), minutes(m[4], m[5])}
		before := strings.Contains(part, "F")
		switch {
		case before:
			s.from -= daysBefore(strings.SplitN(part, "-", 2)[0], m[3]) * minutesInDay
			s.to -= daysBefore(strings.SplitN(part, "-", 2)[1], m[6]) * minutesInDay
		case s.from == 0 && s.to == 0:
			s.to = minutesInDay
		case s.from >= s.to:
			s.from -= minutesInDay
		}
		if s.from >= s.to {
			return span{}, errHours
		}
		all = append(all, s)
	}
	first := slices.MinFunc(all, func(a, b span) int { return a.from - b.from })
	last := slices.MaxFunc(all, func(a, b span) int { return a.to - b.to })
	return span{first.from, last.to}, nil
}

func minutes(hour, minute string) int {
	h, _ := strconv.Atoi(hour) // two digits, by the pattern
	m, _ := strconv.Atoi(minute)
	return h*60 + m
}

// daysBefore is how many days before the trading day a time is: F is one.
func daysBefore(text, count string) int {
	if !strings.Contains(text, "F") {
		return 0
	}
	n, err := strconv.Atoi(count)
	if err != nil {
		return 1
	}
	return n
}

// on is the session of a trading day, which is a date at midnight UTC.
func (h hours) on(day time.Time, zone *time.Location) (start, end time.Time, ok bool) {
	s, ok := h[day.Weekday()]
	if !ok {
		return start, end, false
	}
	// By the clock on the wall, so that a day with 23 hours comes out right.
	clock := func(minutes int) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day(), 0, minutes, 0, 0, zone)
	}
	return clock(s.from).UTC(), clock(s.to).UTC(), true
}

// dayOf is the trading day of a time: the one whose session it is in, else its
// date.
func (h hours) dayOf(at time.Time, zone *time.Location) time.Time {
	date := dateIn(at, zone)
	for shift := -1; shift <= 6; shift++ {
		day := date.AddDate(0, 0, shift)
		if start, end, ok := h.on(day, zone); ok && !at.Before(start) && at.Before(end) {
			return day
		}
	}
	return date
}

// dateIn is the date a clock in the zone shows, as midnight UTC.
func dateIn(at time.Time, zone *time.Location) time.Time {
	y, m, d := at.In(zone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
