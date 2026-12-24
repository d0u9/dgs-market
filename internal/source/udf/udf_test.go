package udf

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// service is an invented UDF service with one symbol, AAA, on a Monday morning.
type service struct {
	mu      sync.Mutex
	asked   []string                                        // "symbols", or "history" with the resolution
	answer  func(r *http.Request) (status int, b string)    // nil, or an answer of "" for the usual one
	bars    func(resolution string, from, to int64) [][]any // rows of t, o, h, l, c, v
	session string
}

const symbolText = `{"name":"AAA","ticker":"X:AAA","description":"AAA Inc.","type":"stock","timezone":"America/New_York","session":"SESSION","supported_resolutions":["5","60","D"]}`

func (s *service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	what := strings.TrimPrefix(r.URL.Path, "/udf/")
	if !strings.Contains(r.Header.Get("Accept"), "*/*") {
		w.WriteHeader(http.StatusNotAcceptable)
		return
	}
	s.asked = append(s.asked, strings.TrimSpace(what+" "+r.FormValue("resolution")))
	if s.answer != nil {
		if status, body := s.answer(r); status != 0 {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
			return
		}
	}
	if what == "symbols" {
		_, _ = w.Write([]byte(strings.Replace(symbolText, "SESSION", s.session, 1)))
		return
	}
	from, _ := strconv.ParseInt(r.FormValue("from"), 10, 64)
	to, _ := strconv.ParseInt(r.FormValue("to"), 10, 64)
	_, _ = w.Write([]byte(table(s.bars(r.FormValue("resolution"), from, to))))
}

// take gives what was asked for since the last call.
func (s *service) take() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.asked
	s.asked = nil
	return out
}

func table(rows [][]any) string {
	if len(rows) == 0 {
		return `{"s":"no_data"}`
	}
	out := map[string]any{"s": "ok"}
	for i, name := range []string{"t", "o", "h", "l", "c", "v"} {
		column := make([]any, len(rows))
		for n, row := range rows {
			column[n] = row[i]
		}
		out[name] = column
	}
	raw, err := json.Marshal(out)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func unix(s string) int64 { return at(s).Unix() }

// usual has a year's high in the past, a last week, and this morning.
func usual(resolution string, from, to int64) [][]any {
	all := map[string][][]any{
		"D": {
			{unix("2024-12-02T00:00:00Z"), 90, 99, 80, 90, 1},
			{unix("2026-01-01T00:00:00Z") - 366*86400, 40, 50, 5, 40, 1}, // asked for, though more than 52 weeks ago
			{unix("2025-06-02T00:00:00Z"), 14, 15, 13, 14, 100},
			{unix("2026-01-02T00:00:00Z"), 9, 10.5, 8, 10, 900},
			{unix("2026-01-05T00:00:00Z"), 10.2, 11, 10.1, 10.9, 30}, // in progress
		},
		"5": {
			{unix("2026-01-02T20:50:00Z"), 9.7, 9.9, 9.6, 9.8, 5},
			{unix("2026-01-02T20:55:00Z"), 9.8, 10, 9.7, 10, 5},
			{unix("2026-01-05T14:30:00Z"), 10.2, 10.6, 10.1, 10.4, 10},
			{unix("2026-01-05T14:35:00Z"), 10.4, 11, 10.3, 10.6, nil},
			{unix("2026-01-05T14:40:00Z"), 10.6, 10.9, 10.5, 10.9, 20}, // in progress
		},
	}
	var out [][]any
	for _, row := range all[resolution] {
		if t := row[0].(int64); t >= from && t < to {
			out = append(out, row)
		}
	}
	return out
}

var morning = at("2026-01-05T14:42:00Z")

func start(t *testing.T, s *service) (*source, *time.Time) {
	t.Helper()
	if s.bars == nil {
		s.bars = usual
	}
	if s.session == "" {
		s.session = "0930-1600"
	}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	now := morning
	src, err := build(with(good(srv.URL+"/udf"), "token"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return src, &now
}

func good(base string) options {
	return options{
		BaseURL: base, TokenEnv: "T", DaysPerRequest: 3650, RequestsAtOnce: 4, RequestsPerSecond: 10000, MaxResponseBytes: 1 << 20,
		Refresh: refresh{Symbols: 24 * time.Hour, Minutes: time.Minute, Days: 6 * time.Hour},
		Symbols: []symbolOption{{"aaa", "AAA"}},
	}
}

func with(o options, token string) market.Setup {
	return market.Setup{Log: slog.New(slog.DiscardHandler), Getenv: func(string) string { return token }, Options: func(into any) error {
		*into.(*options) = o
		return nil
	}}
}

func expect(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\ngot  %+v\nwant %+v", what, got, want)
	}
}

func quote(t *testing.T, s *source) market.Quote {
	t.Helper()
	q, err := s.Quotes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return q.Items()[0]
}

// same compares times by what they are, not by their zone.
func same(a *time.Time, b string) bool { return a != nil && a.Equal(at(b)) }

func TestQuote(t *testing.T) {
	src, _ := start(t, &service{})
	q := quote(t, src)
	if !same(q.AsOf, "2026-01-05T14:40:00Z") || !same(&q.Session.Start, "2026-01-05T14:30:00Z") || !same(&q.Session.End, "2026-01-05T21:00:00Z") {
		t.Errorf("times: %v, %v", q.AsOf, q.Session)
	}
	q.AsOf, q.Session = nil, nil
	expect(t, "quote", q, market.Quote{
		ID: "aaa", Name: "AAA Inc.", Symbol: "AAA", Category: market.Stock, Timezone: "America/New_York",
		Price: new(10.9), PreviousClose: new(10.0), DayOpen: new(10.2), DayHigh: new(11.0), DayLow: new(10.1), DayVolume: new(30.0),
		High52w: new(15.0), Low52w: new(8.0),
	})
}

func TestLine(t *testing.T) {
	src, _ := start(t, &service{})
	l, err := src.Lines(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := l.Items()[0]
	expect(t, "base", got.Day.Base, new(10.0))
	text := func(points []market.Point) string {
		raw, err := json.Marshal(points)
		if err != nil {
			t.Fatal(err)
		}
		var out [][2]any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for i, p := range points {
			b.WriteString(p.At.UTC().Format("02T15:04 ") + strconv.FormatFloat(out[i][1].(float64), 'f', -1, 64) + "; ")
		}
		return b.String()
	}
	expect(t, "day", text(got.Day.Points), "05T14:30 10.4; 05T14:35 10.6; ")
	expect(t, "week", text(got.Week), "02T20:00 10; ")
}

// Without 5-minute bars the newest day gives the price.
func TestDailyOnly(t *testing.T) {
	s := &service{answer: func(r *http.Request) (int, string) {
		if strings.HasSuffix(r.URL.Path, "symbols") {
			return 200, strings.Replace(strings.Replace(symbolText, `"5","60",`, "", 1), "SESSION", "0930-1600", 1)
		}
		return 0, ""
	}}
	src, now := start(t, s)
	q := quote(t, src)
	expect(t, "price", q.Price, new(10.9))
	expect(t, "previous close", q.PreviousClose, new(10.0))
	if q.AsOf != nil {
		t.Errorf("a day in progress has the time %v", q.AsOf)
	}
	*now = at("2026-01-05T22:00:00Z")
	if q := quote(t, src); !same(q.AsOf, "2026-01-05T21:00:00Z") {
		t.Errorf("a day that is over has the time %v", q.AsOf)
	}
	for _, what := range s.take() {
		if what != "symbols" && what != "history D" {
			t.Errorf("asked for %s", what)
		}
	}
}

func TestBars(t *testing.T) {
	src, now := start(t, &service{})
	days := func() (out []string) {
		b, err := src.Bars(t.Context(), "aaa", nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range b.Days() {
			out = append(out, d.Day)
		}
		return out
	}
	expect(t, "in the session", days(), []string{"2024-12-02", "2024-12-31", "2025-06-02", "2026-01-02"})
	*now = at("2026-01-05T21:00:00Z")
	expect(t, "after it", days(), []string{"2024-12-02", "2024-12-31", "2025-06-02", "2026-01-02", "2026-01-05"})
	if _, err := src.Bars(t.Context(), "bbb", nil); err != market.ErrMissing {
		t.Errorf("another id: %v", err)
	}
}

// A service may give fewer bars than asked for. The next piece begins where they do.
func TestLongHistory(t *testing.T) {
	const count = 1000
	first := at("2010-01-01T00:00:00Z")
	s := &service{session: "24x7", bars: func(_ string, from, to int64) (out [][]any) {
		for n := range count {
			if d := first.AddDate(0, 0, n).Unix(); d >= from && d < to {
				out = append(out, []any{d, 1, 1, 1, 1, 1})
			}
		}
		return out[max(0, len(out)-300):]
	}}
	src, now := start(t, s)
	*now = first.AddDate(0, 0, count+1)
	var part []market.Bar
	calls := 0
	b, err := src.Bars(t.Context(), "aaa", func(b market.Bars) { part = b.Days(); calls++ })
	if err != nil {
		t.Fatal(err)
	}
	if last := b.Days()[count-300:]; calls != 1 || !reflect.DeepEqual(part, last) {
		t.Errorf("early, %d times: %d days, not the newest 300", calls, len(part))
	}
	if got := b.Days(); len(got) != count || got[0].Day != "2010-01-01" {
		t.Errorf("%d days", len(got))
	}
}

// Each part is asked for again only when it is too old.
func TestRequests(t *testing.T) {
	s := &service{}
	src, now := start(t, s)
	for _, c := range []struct {
		after time.Duration
		want  []string
	}{
		{0, []string{"symbols", "history 5", "history D"}},
		{30 * time.Second, nil},
		{time.Minute, []string{"history 5"}},
		{6 * time.Hour, []string{"history 5", "history D"}},
		{24 * time.Hour, []string{"symbols", "history 5", "history D"}},
	} {
		*now = morning.Add(c.after)
		quote(t, src)
		if _, err := src.Lines(t.Context()); err != nil {
			t.Fatal(err)
		}
		expect(t, c.after.String(), s.take(), c.want)
	}
}

// The bar that was in progress is replaced when the newest are asked for.
func TestNewestBar(t *testing.T) {
	last := 10.9
	s := &service{}
	s.bars = func(resolution string, from, to int64) [][]any {
		rows := usual(resolution, from, to)
		if resolution == "5" {
			rows[len(rows)-1][4] = last
			if len(rows) > 1 != (last == 10.9) {
				t.Errorf("%d bars were asked for", len(rows))
			}
		}
		return rows
	}
	src, now := start(t, s)
	expect(t, "first", quote(t, src).Price, new(10.9))
	last, *now = 12, morning.Add(time.Minute)
	q := quote(t, src)
	expect(t, "then", q.Price, new(12.0))
	expect(t, "volume", q.DayVolume, new(30.0))
}

// A new trading day needs its previous close at once, though the days are not old.
func TestNewDay(t *testing.T) {
	s := &service{session: "24x7", bars: func(resolution string, from, to int64) (out [][]any) {
		step := int64(300)
		if resolution == "D" { // a day begins when it does in New York
			step, to = 24*3600, to-5*3600
		}
		for n := (from + step - 1) / step * step; n < to; n += step {
			out = append(out, []any{n, 1, 1, 1, float64(at("2026-01-10T00:00:00Z").Unix()-n) / 3600, 1})
		}
		return out
	}}
	src, now := start(t, s)
	*now = at("2026-01-06T04:58:00Z") // two minutes to midnight in New York
	before := quote(t, src).PreviousClose
	*now = at("2026-01-06T05:02:00Z")
	after := quote(t, src).PreviousClose
	expect(t, "previous close", *before-*after, 24.0)
}

func TestFailure(t *testing.T) {
	down := false
	s := &service{answer: func(*http.Request) (int, string) {
		if down {
			return http.StatusBadGateway, "hunter2"
		}
		return 0, ""
	}}
	src, now := start(t, s)
	i := src.instruments[0]
	quote(t, src)
	down, *now = true, morning.Add(time.Minute)
	k, err := src.update(t.Context(), i)
	if err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("got %v", err)
	}
	q := k.quote(*now)
	expect(t, "the last price", q.Price, new(10.9))
	if q.FreshUntil == nil || q.FreshUntil.After(*now) {
		t.Errorf("it is fresh until %v", q.FreshUntil)
	}
	if _, err := src.Quotes(t.Context()); err == nil {
		t.Error("a service that fails gave quotes")
	}
	down = false
	if q := quote(t, src); q.FreshUntil != nil {
		t.Error("it is still old")
	}
}

// How services answer what they do not know, and other forms of an answer.
func TestAnswers(t *testing.T) {
	const missing = "missing"
	row := `"t":[1767571200],"o":[1],"h":[2],"l":[1],"c":[2],"v":[5]`
	for name, c := range map[string]struct {
		path   string
		status int
		body   string
		want   string // part of an error, missing, or the closes
	}{
		"unknown, 404":          {"symbols", 404, `{"s":"error","errmsg":"x"}`, missing},
		"unknown, an error":     {"symbols", 200, `{"s":"error","errmsg":"x"}`, missing},
		"unknown, nothing":      {"symbols", 200, `{}`, missing},
		"no zone":               {"symbols", 200, `{"name":"AAA"}`, "unknown time zone"},
		"no days":               {"symbols", 200, `{"name":"AAA","timezone":"UTC","supported_resolutions":["5"]}`, "no daily bars"},
		"not JSON":              {"symbols", 200, `Datafeed version`, "not valid JSON"},
		"no token":              {"history", 401, ``, "status 401"},
		"too large":             {"history", 200, strings.Repeat(" ", 1<<20+1), "larger than max_response_bytes"},
		"an error":              {"history", 200, `{"s":"error","errmsg":"hunter2"}`, "reports an error"},
		"no s":                  {"history", 200, `{"status":"no_data"}`, "no status"},
		"no data":               {"history", 200, `{"s":"no_data","nextTime":1}`, ""},
		"ok without bars":       {"history", 200, `{"s":"ok","t":[],"c":[]}`, ""},
		"only closes":           {"history", 200, `{"s":"ok","t":[1767571200],"c":[2]}`, "2"},
		"one value for all":     {"history", 200, `{"s":"ok","t":[1767571200,1767657600],"c":7}`, "7 7"},
		"one row without lists": {"history", 200, `{"s":"ok","t":1767571200,"c":7}`, "7"},
		"more than asked for":   {"history", 200, `{"s":"ok","t":[1,1767571200,4000000000],"c":[1,2,3]}`, "2"},
		"lists that differ":     {"history", 200, `{"s":"ok","t":[1767571200],"c":[1,2]}`, "differ in length"},
		"out of order":          {"history", 200, `{"s":"ok","t":[1767657600,1767571200],"c":[1,2]}`, "not in time order"},
		"twice":                 {"history", 200, `{"s":"ok","t":[1767571200,1767571200],"c":[1,2]}`, "not in time order"},
		"no time":               {"history", 200, `{"s":"ok","t":[null],"c":[1]}`, "without a time"},
		"text for a number":     {"history", 200, strings.Replace(`{"s":"ok",`+row+`}`, "[5]", `["hunter2"]`, 1), "cannot read"},
	} {
		t.Run(name, func(t *testing.T) {
			src, _ := start(t, &service{answer: func(r *http.Request) (int, string) {
				if strings.HasSuffix(r.URL.Path, c.path) {
					return c.status, c.body
				}
				return 0, ""
			}})
			var got string
			_, err := src.client.symbol(t.Context(), "AAA")
			if c.path == "history" {
				var bars []bar
				bars, err = src.client.history(t.Context(), "AAA", "D", at("2026-01-05T00:00:00Z"), at("2026-01-08T00:00:00Z"))
				for _, b := range bars {
					got = strings.TrimSpace(got + " " + strconv.FormatFloat(*b.close, 'f', -1, 64))
				}
			}
			switch {
			case errors.Is(err, market.ErrMissing):
				got = missing
			case err != nil:
				if got = err.Error(); strings.Contains(got, c.want) && !strings.Contains(got, "hunter2") {
					got = c.want
				}
			}
			expect(t, name, got, c.want)
		})
	}
}

// One that the service does not know is listed without a price, and does not stop
// the others.
func TestUnknownSymbol(t *testing.T) {
	src, _ := start(t, &service{answer: func(r *http.Request) (int, string) {
		if r.FormValue("symbol") == "BBB" {
			return 404, ""
		}
		return 0, ""
	}})
	src.instruments = append(src.instruments, &instrument{id: "bbb", symbol: "BBB", busy: make(chan struct{}, 1)})
	q, err := src.Quotes(t.Context())
	if err != nil || len(q.Items()) != 2 || q.Items()[0].Price == nil {
		t.Fatalf("got %+v, %v", q, err)
	}
	expect(t, "the unknown one", q.Items()[1], market.Quote{ID: "bbb", Name: "BBB", Symbol: "BBB", Category: market.Other, Timezone: "UTC"})
	if _, err := src.Bars(t.Context(), "bbb", nil); err != market.ErrMissing {
		t.Errorf("its bars: %v", err)
	}
}

func TestCategory(t *testing.T) {
	for kind, want := range map[string]market.Category{
		"stock": market.Stock, "STOCK": market.Stock, "forex": market.Currency, "futures": market.Other, "": market.Other,
	} {
		expect(t, kind, category(kind), want)
	}
}

func TestToken(t *testing.T) {
	var got []string
	s := &service{answer: func(r *http.Request) (int, string) {
		got = append(got, r.Header.Get("Authorization")+" for "+r.FormValue("symbol"))
		return 0, ""
	}}
	src, _ := start(t, s)
	quote(t, src)
	expect(t, "with a token", got, []string{"Bearer token for AAA", "Bearer token for X:AAA", "Bearer token for X:AAA"})
	got, src.client.token = nil, ""
	if _, err := src.client.symbol(t.Context(), "AAA"); err != nil {
		t.Fatal(err)
	}
	expect(t, "without", got, []string{" for AAA"})
}

func TestPace(t *testing.T) {
	o := good("")
	o.RequestsPerSecond, o.RequestsAtOnce = 50, 1
	c := newClient(nil, "", o)
	began := time.Now()
	for range 4 {
		if err := c.turn(t.Context()); err != nil {
			t.Fatal(err)
		}
		<-c.slots
	}
	if took := time.Since(began); took < 60*time.Millisecond {
		t.Errorf("four requests began within %v", took)
	}
	c.slots <- struct{}{}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if err := c.turn(ctx); err == nil {
		t.Error("one more than at once")
	}
}

func TestOptions(t *testing.T) {
	const base = "https://data.example.test/udf"
	if _, err := New(with(good(base), "token")); err != nil {
		t.Error(err)
	}
	if _, err := New(with(good(base), "")); err == nil {
		t.Error("an empty token was accepted")
	}
	for name, change := range map[string]func(*options){
		"address":      func(o *options) { o.BaseURL = "data.example.test" },
		"no symbols":   func(o *options) { o.Symbols = nil },
		"a bad id":     func(o *options) { o.Symbols = []symbolOption{{"A A", "AAA"}} },
		"no symbol":    func(o *options) { o.Symbols = []symbolOption{{"aaa", ""}} },
		"an id, twice": func(o *options) { o.Symbols = []symbolOption{{"aaa", "AAA"}, {"aaa", "BBB"}} },
	} {
		o := good(base)
		change(&o)
		if _, err := New(with(o, "token")); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	o := good(base)
	o.TokenEnv = ""
	if _, err := New(with(o, "")); err != nil {
		t.Errorf("without a token: %v", err)
	}
}

// A day that has 5-minute bars and no daily one is a gap: nothing is measured over it.
func TestGap(t *testing.T) {
	s := &service{}
	s.bars = func(resolution string, from, to int64) (out [][]any) {
		for _, row := range usual(resolution, from, to) {
			if resolution != "D" || row[0] != unix("2026-01-02T00:00:00Z") {
				out = append(out, row)
			}
		}
		return out
	}
	src, _ := start(t, s)
	q := quote(t, src)
	expect(t, "price", q.Price, new(10.9))
	if q.PreviousClose != nil || q.High52w != nil || q.Low52w != nil {
		t.Errorf("measured over a gap: %v, %v, %v", q.PreviousClose, q.High52w, q.Low52w)
	}
	l, err := src.Lines(t.Context())
	if err != nil || l.Items()[0].Day.Base != nil {
		t.Errorf("a line with a base: %+v, %v", l, err)
	}
}

func TestPairAndLink(t *testing.T) {
	for name, want := range map[string]*market.Pair{
		"USDAUD": {Base: "USD", Quote: "AUD"}, "USD/AUD": {Base: "USD", Quote: "AUD"}, "USDAUD=X": {Base: "USD", Quote: "AUD"},
		"GOLD": nil, "USDAUDX": nil,
	} {
		expect(t, name, (&about{symbol: name, category: market.Currency}).pair(), want)
	}
	if got := (&about{symbol: "GOOGLE", category: market.Stock}).pair(); got != nil {
		t.Errorf("a stock is the pair %v", got)
	}
	src, _ := start(t, &service{})
	src.page = "https://quotes.example.test/{symbol}"
	expect(t, "link", quote(t, src).Link, new("https://quotes.example.test/AAA"))
	expect(t, "a name with signs", symbolPage(src.page, "^A/B"), "https://quotes.example.test/%5EA%2FB")
	o := good("https://data.example.test")
	for _, page := range []string{"http://quotes.example.test/{symbol}", "https://quotes.example.test/", "https://" + symbolMark + ".example.test/"} {
		o.SymbolPage = page
		if _, err := New(with(o, "token")); err == nil {
			t.Errorf("%s: accepted", page)
		}
	}
}

// Another address must not get the token.
func TestRedirect(t *testing.T) {
	reached := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer other.Close()
	srv := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	defer srv.Close()
	src, err := New(with(good(srv.URL), "token"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := src.Quotes(t.Context()); err == nil || !strings.Contains(err.Error(), "status 302") || reached {
		t.Errorf("got %v, reached %v", err, reached)
	}
}

// A service may put a day at the exchange's midnight or opening. Prices of more than a
// week ago are not in the week's line.
func TestDates(t *testing.T) {
	shanghai := &about{zone: zone(t, "Asia/Shanghai")}
	for _, when := range []string{"2026-01-05T00:00:00Z", "2026-01-04T16:00:00Z", "2026-01-05T01:30:00Z"} {
		expect(t, when, shanghai.dayOfDaily(bar{at: at(when)}), date("2026-01-05"))
	}
	k := known{about: shanghai, minutes: []bar{{at: at("2025-12-29T02:00:00Z"), close: new(1.0)}, {at: at("2026-01-05T02:00:00Z"), close: new(2.0)}}}
	if week := k.line(at("2026-01-05T06:00:00Z")).Week; len(week) != 1 || *week[0].Value != 2 {
		t.Errorf("the week is %+v", week)
	}
}

// The 5-minute bars are asked for whole as often as the days: they may be corrected.
func TestAllMinutesAgain(t *testing.T) {
	var from []int64
	s := &service{}
	s.bars = func(resolution string, begin, to int64) [][]any {
		if resolution == "5" {
			from = append(from, begin)
		}
		return usual(resolution, begin, to)
	}
	src, now := start(t, s)
	for _, after := range []time.Duration{0, time.Minute, 6 * time.Hour} {
		*now = morning.Add(after)
		quote(t, src)
	}
	expect(t, "asked from", from, []int64{morning.Add(-keptMinutes).Unix(), unix("2026-01-05T14:40:00Z"), morning.Add(6*time.Hour - keptMinutes).Unix()})
}

// One instrument that fails is recorded once, and once when it works again.
func TestNotes(t *testing.T) {
	down := true
	src, now := start(t, &service{answer: func(r *http.Request) (int, string) {
		if down && r.FormValue("symbol") == "BBB" {
			return http.StatusBadGateway, "hunter2"
		}
		return 0, ""
	}})
	var logs strings.Builder
	src.log = slog.New(slog.NewTextHandler(&logs, nil))
	src.instruments = append(src.instruments, &instrument{id: "bbb", symbol: "BBB", busy: make(chan struct{}, 1)})
	for range 3 {
		*now = now.Add(time.Minute)
		quote(t, src)
	}
	down = false
	quote(t, src)
	got := logs.String()
	if strings.Count(got, "\n") != 2 || !strings.Contains(got, `cannot be loaded" instrument=bbb`) || !strings.Contains(got, `loaded again" instrument=bbb`) || strings.Contains(got, "hunter2") {
		t.Errorf("recorded:\n%s", got)
	}
}
