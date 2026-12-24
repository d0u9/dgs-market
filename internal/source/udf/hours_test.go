package udf

import (
	"testing"
	"time"
)

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	z, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return z
}

func date(s string) time.Time { return at(s + "T00:00:00Z") }

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

// 5 January 2026 is a Monday.
func TestHours(t *testing.T) {
	for _, c := range []struct {
		name, text, zone, day string
		start, end            string // empty for no session
	}{
		{"a day", "0930-1600", "America/New_York", "2026-01-05", "2026-01-05T14:30:00Z", "2026-01-05T21:00:00Z"},
		{"in summer", "0930-1600", "America/New_York", "2026-07-06", "2026-07-06T13:30:00Z", "2026-07-06T20:00:00Z"},
		{"the clocks change", "0000-0000:1", "America/New_York", "2026-03-08", "2026-03-08T05:00:00Z", "2026-03-09T04:00:00Z"},
		{"a weekend", "0930-1600", "America/New_York", "2026-01-04", "", ""},
		{"a break", "0930-1130,1300-1500", "Asia/Shanghai", "2026-01-05", "2026-01-05T01:30:00Z", "2026-01-05T07:00:00Z"},
		{"always", "24x7", "UTC", "2026-01-04", "2026-01-04T00:00:00Z", "2026-01-05T00:00:00Z"},
		{"from the evening before", "1700-1600", "America/Chicago", "2026-01-05", "2026-01-04T23:00:00Z", "2026-01-05T22:00:00Z"},
		{"the same hour", "2200-2200", "Etc/UTC", "2026-01-05", "2026-01-04T22:00:00Z", "2026-01-05T22:00:00Z"},
		{"said with F", "1700F-2200", "UTC", "2026-01-05", "2026-01-04T17:00:00Z", "2026-01-05T22:00:00Z"},
		{"days before", "1715F3-0300F2,0915-1200:2", "UTC", "2026-01-05", "2026-01-02T17:15:00Z", "2026-01-05T12:00:00Z"},
		{"over midnight", "0930-2730", "UTC", "2026-01-05", "2026-01-05T09:30:00Z", "2026-01-06T03:30:00Z"},
		{"one day differs", "0900-1400:2|0900-1630", "UTC", "2026-01-05", "2026-01-05T09:00:00Z", "2026-01-05T14:00:00Z"},
		{"the others", "0900-1630|0900-1400:2", "UTC", "2026-01-06", "2026-01-06T09:00:00Z", "2026-01-06T16:30:00Z"},
		{"named days only", "0930-1630:34567", "UTC", "2026-01-05", "", ""},
		{"after a change", "0930-1700:23456#20240108/1000-1800", "UTC", "2026-01-05", "2026-01-05T10:00:00Z", "2026-01-05T18:00:00Z"},
		{"the week's first day", "2;0900-1630", "UTC", "2026-01-05", "2026-01-05T09:00:00Z", "2026-01-05T16:30:00Z"},
	} {
		h, err := parseHours(c.text)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		start, end, ok := h.on(date(c.day), zone(t, c.zone))
		if ok != (c.start != "") || ok && (!start.Equal(at(c.start)) || !end.Equal(at(c.end))) {
			t.Errorf("%s: %v to %v, %v", c.name, start.UTC(), end.UTC(), ok)
		}
	}
	for _, text := range []string{"", "9-5", "0930", "0930-1600:8", "0930-1600,x", "2200F-2100F"} {
		if h, err := parseHours(text); err == nil {
			t.Errorf("%q was read as %v", text, h)
		}
	}
}

func TestDayOf(t *testing.T) {
	for _, c := range []struct{ name, text, at, day string }{
		{"in the session", "1700-1600", "2026-01-05T12:00:00Z", "2026-01-05"},
		{"on the evening before", "1700-1600", "2026-01-04T20:00:00Z", "2026-01-05"},
		{"after midnight", "0930-2730", "2026-01-06T02:00:00Z", "2026-01-05"},
		{"outside", "0930-1600", "2026-01-05T08:00:00Z", "2026-01-05"},
		{"unknown hours", "", "2026-01-05T08:00:00Z", "2026-01-05"},
	} {
		h, _ := parseHours(c.text)
		if got := h.dayOf(at(c.at), time.UTC); !got.Equal(date(c.day)) {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
