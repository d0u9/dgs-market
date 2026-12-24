package udf

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// What a service with the overview says of AAA on the morning of usual.
var aaaEntry = `{"n":"AAA","s":"ok","v":{"symbol":` + strings.Replace(symbolText, "SESSION", "0930-1600", 1) + `,
	"trading_day":1767571200,"lp":10.9,"lp_time":1767624000,"prev_close_price":10,
	"open_price":10.2,"high_price":11,"low_price":10.1,"volume":30,"price_52_week_high":15,"price_52_week_low":8,
	"day":{"t":[1767623400,1767623700,1767624000],"c":[10.4,10.6,10.9]},"week":{"t":[1767384000,1767621600],"c":[10,10.9]}}}`

// extended starts a source on a service that has the overview. entries are the answer.
func extended(t *testing.T, entries *string, options func(*options)) (*source, *service, *time.Time) {
	t.Helper()
	s := &service{session: "0930-1600", bars: usual}
	s.answer = func(r *http.Request) (int, string) {
		switch {
		case !strings.HasSuffix(r.URL.Path, "/overview"):
			return 0, ""
		case *entries == "":
			return http.StatusBadGateway, ""
		}
		return http.StatusOK, `{"s":"ok","d":[` + *entries + `]}`
	}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	o, now := good(srv.URL+"/udf"), morning
	o.Overview = true
	if options != nil {
		options(&o)
	}
	src, err := build(with(o, "token"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return src, s, &now
}

func line(t *testing.T, s *source) market.Line {
	t.Helper()
	l, err := s.Lines(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return l.Items()[0]
}

func TestOverviewIsTheSame(t *testing.T) {
	plain, _ := start(t, &service{})
	entries := aaaEntry
	src, s, now := extended(t, &entries, nil)
	expect(t, "quote", quote(t, src), quote(t, plain))
	expect(t, "line", line(t, src), line(t, plain))
	expect(t, "one request for all", s.take(), []string{"overview"})
	if _, err := src.Bars(t.Context(), "aaa", nil); err != nil {
		t.Fatal(err)
	}
	if asked := s.take(); strings.Contains(strings.Join(asked, " "), "symbols") {
		t.Errorf("what the overview said of the symbol is asked for again: %v", asked)
	}
	*now = now.Add(time.Minute)
	quote(t, src)
	expect(t, "again when it is old", s.take(), []string{"overview"})
}

func TestOverviewFailure(t *testing.T) {
	entries := aaaEntry
	src, s, now := extended(t, &entries, nil)
	before := quote(t, src)
	// The service fails: so does the source, and the standard layer is not asked instead.
	*now, entries = now.Add(time.Minute), ""
	if _, err := src.Quotes(t.Context()); err == nil {
		t.Error("a failure is not reported")
	}
	expect(t, "requests", s.take(), []string{"overview", "overview"})
	for name, bad := range map[string]string{
		"another symbol": strings.Replace(aaaEntry, `"n":"AAA"`, `"n":"BBB"`, 1),
		"too many":       aaaEntry + "," + aaaEntry,
		"no name":        strings.Replace(aaaEntry, `"name":"AAA",`, "", 1),
		"uneven lists":   strings.Replace(aaaEntry, `"c":[10,10.9]`, `"c":[10]`, 1),
		"its error":      `{"n":"AAA","s":"error","errmsg":"nothing yet"}`,
	} {
		entries = bad
		src.overview.at = time.Time{}
		if _, err := src.Quotes(t.Context()); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	entries = aaaEntry
	src.overview.at = time.Time{}
	expect(t, "afterwards", *quote(t, src).Price, *before.Price)
}

func TestOverviewOfSome(t *testing.T) {
	missing := `{"n":"NOPE","s":"error","errmsg":"unknown_symbol"}`
	entries := aaaEntry + "," + missing
	src, _, now := extended(t, &entries, func(o *options) { o.Symbols = append(o.Symbols, symbolOption{"nope", "NOPE"}) })
	all, err := src.Quotes(t.Context())
	if err != nil || len(all.Items()) != 2 || all.Items()[1].Name != "NOPE" || all.Items()[1].Price != nil {
		t.Fatalf("%+v, %v", all, err)
	}
	// One that fails keeps its last value, marked as old, while the other is not known.
	*now = now.Add(time.Minute)
	entries = `{"n":"AAA","s":"error","errmsg":"nothing yet"},` + strings.Replace(aaaEntry, `"n":"AAA"`, `"n":"NOPE"`, 1)
	all, err = src.Quotes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if q := all.Items()[0]; q.Price == nil || q.FreshUntil == nil || !q.FreshUntil.Equal(*now) {
		t.Errorf("the last value is not kept as an old one: %+v", q)
	}
	if q := all.Items()[1]; q.Price == nil || q.FreshUntil != nil {
		t.Errorf("one that is known now has no value: %+v", q)
	}
}

// A price of a daily bar has no time of its own, and no small chart of the day.
func TestOverviewOfADay(t *testing.T) {
	entries := `{"n":"AAA","s":"ok","v":{"symbol":` + strings.Replace(symbolText, "SESSION", "0930-1600", 1) + `,"trading_day":1767312000,"lp":10}}`
	src, _, _ := extended(t, &entries, nil)
	if q := quote(t, src); !same(q.AsOf, "2026-01-02T21:00:00Z") || !same(&q.Session.Start, "2026-01-02T14:30:00Z") || q.PreviousClose != nil {
		t.Errorf("%+v", q)
	}
	expect(t, "points", len(line(t, src).Day.Points)+len(line(t, src).Week), 0)
}

func TestOverviewOptions(t *testing.T) {
	o := good("https://data.example.test/udf")
	o.Overview, o.Symbols = true, []symbolOption{{"aaa", "A,B"}}
	if _, err := New(with(o, "token")); err == nil {
		t.Error("a symbol with a comma cannot be asked for in a list")
	}
}

// Neither a nameless symbol nor one that is no longer known spoils the others.
func TestOverviewWithoutAName(t *testing.T) {
	second := strings.Replace(aaaEntry, `"n":"AAA"`, `"n":"BBB"`, 1)
	entries := aaaEntry + "," + second
	src, _, now := extended(t, &entries, func(o *options) { o.Symbols = append(o.Symbols, symbolOption{"bbb", "BBB"}) })
	prices := func() (out []bool) {
		*now = now.Add(time.Minute)
		q, err := src.Quotes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range q.Items() {
			out = append(out, i.Price != nil)
		}
		return out
	}
	entries = aaaEntry + "," + strings.Replace(second, `"name":"AAA",`, "", 1)
	expect(t, "nameless, never known", prices(), []bool{true, false})
	entries = aaaEntry + "," + second
	expect(t, "both", prices(), []bool{true, true})
	entries = aaaEntry + `,{"n":"BBB","s":"error","errmsg":"unknown_symbol"}`
	expect(t, "not known any more", prices(), []bool{true, false})
}

// A price keeps its own time after the session, too.
func TestOverviewAfterTheSession(t *testing.T) {
	entries := aaaEntry
	src, _, now := extended(t, &entries, nil)
	*now = at("2026-01-05T22:00:00Z")
	if q := quote(t, src); !same(q.AsOf, "2026-01-05T14:40:00Z") {
		t.Errorf("as of %v", q.AsOf)
	}
}

// The service answers, and says itself that its prices are no longer new.
func TestOverviewGoneOld(t *testing.T) {
	entries := strings.Replace(aaaEntry, `"trading_day"`, `"fetched_at":1767623000,"fresh_until":1767624000,"trading_day"`, 1)
	src, _, now := extended(t, &entries, nil)
	until := at("2026-01-05T14:40:00Z")
	if q, l := quote(t, src), line(t, src); q.FreshUntil == nil || !q.FreshUntil.Equal(until) || l.FreshUntil == nil || !l.FreshUntil.Equal(until) || q.Price == nil {
		t.Errorf("until %v and %v", q.FreshUntil, l.FreshUntil)
	}
	// It collects again.
	*now, entries = now.Add(time.Minute), strings.Replace(entries, "1767624000", "1767629000", 1)
	if q := quote(t, src); !same(q.FreshUntil, "2026-01-05T16:03:20Z") {
		t.Errorf("until %v", q.FreshUntil)
	}
	// It does not say, as of an instrument that was never fetched.
	*now, entries = now.Add(time.Minute), strings.Replace(entries, "1767629000", "null", 1)
	if q := quote(t, src); q.FreshUntil != nil {
		t.Errorf("until %v", q.FreshUntil)
	}
}
