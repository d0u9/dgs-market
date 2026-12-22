package market

import (
	"encoding/json/v2"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func quote(change func(*Quote)) Quote {
	q := Quote{ID: "aaa", Name: "AAA Index", Category: Index, Symbol: "AAA", Timezone: "America/New_York"}
	if change != nil {
		change(&q)
	}
	return q
}

func TestNewQuotes(t *testing.T) {
	inf, at := math.Inf(1), time.Date(2026, 1, 5, 15, 0, 0, 0, time.UTC)
	bad := map[string]func(*Quote){
		"id":           func(i *Quote) { i.ID = "A/B" },
		"no name":      func(i *Quote) { i.Name = "" },
		"no symbol":    func(i *Quote) { i.Symbol = "" },
		"category":     func(i *Quote) { i.Category = "fund" },
		"no zone":      func(i *Quote) { i.Timezone = "" },
		"local zone":   func(i *Quote) { i.Timezone = "Local" },
		"unknown zone": func(i *Quote) { i.Timezone = "Mars/Base" },
		"session":      func(i *Quote) { i.Session = &Session{Start: at, End: at} },
		"script link":  func(i *Quote) { i.Link = new("javascript:alert(1)") },
		"plain link":   func(i *Quote) { i.Link = new("http://quotes.example.test/a") },
		"infinite":     func(i *Quote) { i.Low52w = &inf },
		"pence":        func(i *Quote) { i.Currency = new("GBp") },
		"no currency":  func(i *Quote) { i.Currency = new("XXX") },
	}
	for name, change := range bad {
		if _, err := NewQuotes([]Quote{quote(change)}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := NewQuotes([]Quote{quote(nil), quote(nil)}); err == nil {
		t.Error("the same id twice: accepted")
	}
	if _, err := NewQuotes([]Quote{quote(nil)}); err != nil {
		t.Errorf("only unknown values: %v", err)
	}
}

func TestNewBars(t *testing.T) {
	nan := math.NaN()
	for name, items := range map[string][]Bar{
		"day":    {{Day: "2026-1-5"}},
		"order":  {{Day: "2026-01-06"}, {Day: "2026-01-05"}},
		"twice":  {{Day: "2026-01-05"}, {Day: "2026-01-05"}},
		"number": {{Day: "2026-01-05", Close: &nan}},
	} {
		if _, err := NewBars(items, nil); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestNewLines(t *testing.T) {
	inf, at := math.Inf(1), time.Date(2026, 1, 5, 15, 0, 0, 0, time.UTC)
	backwards := []Point{{At: at}, {At: at.Add(-time.Second)}}
	for name, items := range map[string][]Line{
		"id":         {{ID: "A/B"}},
		"twice":      {{ID: "aaa"}, {ID: "aaa"}},
		"base":       {{ID: "aaa", Day: DayLine{Base: &inf}}},
		"day order":  {{ID: "aaa", Day: DayLine{Points: backwards}}},
		"same time":  {{ID: "aaa", Week: []Point{{At: at}, {At: at}}}},
		"week order": {{ID: "aaa", Week: backwards}},
		"number":     {{ID: "aaa", Week: []Point{{At: at, Value: &inf}}}},
	} {
		if _, err := NewLines(items); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func expectJSON(t *testing.T, view any, want string) {
	t.Helper()
	got, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// The page reads these shapes: unknown is null, and no list is ever null.
func TestViews(t *testing.T) {
	at := time.Date(2026, 1, 5, 15, 0, 0, 0, time.UTC)
	q, err := NewQuotes([]Quote{quote(nil)})
	if err != nil {
		t.Fatal(err)
	}
	view, _ := q.At(at)
	expectJSON(t, view, `{"items":[{"id":"aaa","name":"AAA Index","category":"index","symbol":"AAA","pair":null,"currency":null,`+
		`"timezone":"America/New_York","price":null,"previous_close":null,"day_open":null,"day_high":null,"day_low":null,`+
		`"day_volume":null,"high_52w":null,"low_52w":null,"as_of":null,"session":null,"link":null,"stale":false}]}`)
	l, err := NewLines([]Line{{ID: "aaa", Day: DayLine{Points: []Point{{at, new(1.5)}, {At: at.Add(time.Minute)}}}}})
	if err != nil {
		t.Fatal(err)
	}
	view, _ = l.At(at)
	expectJSON(t, view, `{"items":[{"id":"aaa","day":{"base":null,"points":[["2026-01-05T15:00:00Z",1.5],["2026-01-05T15:01:00Z",null]]},`+
		`"week":[],"stale":false}]}`)
	b, err := NewBars([]Bar{{Day: "2026-01-05"}}, &at)
	if err != nil {
		t.Fatal(err)
	}
	view, _ = b.At(at)
	expectJSON(t, view, `{"items":[{"day":"2026-01-05","open":null,"high":null,"low":null,"close":null,"volume":null}],"stale":true}`)
}

// Each item is judged by itself, and the next change is the earliest one that
// is still to come.
func TestStale(t *testing.T) {
	at := time.Date(2026, 1, 5, 15, 0, 0, 0, time.UTC)
	item := func(id ID, until *time.Time) Quote {
		return quote(func(q *Quote) { q.ID, q.FreshUntil = id, until })
	}
	q, err := NewQuotes([]Quote{
		item("never", nil), item("later", new(at.Add(2*time.Hour))), item("soon", new(at.Add(time.Hour))), item("now", &at),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		at    time.Time
		stale string
		next  *time.Time
	}{
		{at.Add(-time.Second), "", &at},
		{at, "now", new(at.Add(time.Hour))},
		{at.Add(time.Hour), "soon now", new(at.Add(2 * time.Hour))},
		{at.Add(2 * time.Hour), "later soon now", nil},
	} {
		view, next := q.At(c.at)
		var stale []string
		for _, v := range view.(items[quoteView]).Items {
			if v.Stale {
				stale = append(stale, string(v.ID))
			}
		}
		if got := strings.Join(stale, " "); got != c.stale || (next == nil) != (c.next == nil) || next != nil && !next.Equal(*c.next) {
			t.Errorf("at %v: stale %q, next %v", c.at, got, next)
		}
	}
}

// TestPageShapes: the page's types have the fields that are sent.
func TestPageShapes(t *testing.T) {
	raw, err := os.ReadFile("../../web/src/market/model.ts")
	if err != nil {
		t.Fatal(err)
	}
	for name, sent := range map[string]any{
		"Quote": quoteView{}, "Line": lineView{}, "DayLine": DayLine{}, "Bars": barsView{}, "Bar": Bar{},
	} {
		t.Run(name, func(t *testing.T) {
			_, rest, _ := strings.Cut(string(raw), "export interface "+name+" {")
			body, _, ok := strings.Cut(rest, "\n}")
			if !ok {
				t.Fatal("no such interface")
			}
			var page []string
			for _, m := range regexp.MustCompile(`(?m)^  (\w+):`).FindAllStringSubmatch(body, -1) {
				page = append(page, m[1])
			}
			slices.Sort(page)
			if want := fieldsOf(t, sent); !slices.Equal(page, want) {
				t.Errorf("the page has %v\nsent are  %v", page, want)
			}
		})
	}
}

// TestPageCategories: the page knows the categories that exist.
func TestPageCategories(t *testing.T) {
	raw, err := os.ReadFile("../../web/src/market/model.ts")
	if err != nil {
		t.Fatal(err)
	}
	_, line, _ := strings.Cut(string(raw), "category: ")
	line, _, _ = strings.Cut(line, ";")
	var page []Category
	for name := range strings.SplitSeq(line, " | ") {
		page = append(page, Category(strings.Trim(name, `"`)))
	}
	if !slices.Equal(page, categories) {
		t.Errorf("the page has %v, categories are %v", page, categories)
	}
}

func fieldsOf(t *testing.T, v any) []string {
	t.Helper()
	sent, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(sent, &fields); err != nil {
		t.Fatal(err)
	}
	return slices.Sorted(maps.Keys(fields))
}
