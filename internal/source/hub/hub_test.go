package hub

import (
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// samples serves the hub's own samples, each changed by edit.
func samples(t *testing.T, edit func(channel, body string) string) market.Source {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer token" {
			t.Errorf("authorization %q", got)
		}
		channel, asked := strings.TrimPrefix(r.URL.Path, "/hub/"), channelOnly
		if channel == "query" {
			channel, asked = r.FormValue("channel"), wrapped
			if r.FormValue("in") != "all" || r.FormValue("subject") != "aaa" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
		}
		raw, err := os.ReadFile("testdata/" + channel + ".json")
		if err != nil {
			t.Error(err)
		}
		body := string(raw)
		if edit != nil {
			body = edit(channel, body)
		}
		_, _ = w.Write([]byte(asked(channel, body)))
	}))
	t.Cleanup(srv.Close)
	return build(t, srv.URL+"/hub/", 1<<20)
}

func channelOnly(_, body string) string   { return body }
func wrapped(channel, body string) string { return `{"` + channel + `":` + body + `}` }

func build(t *testing.T, base string, limit int64) market.Source {
	t.Helper()
	src, err := New(with(options{BaseURL: base, TokenEnv: "T", MaxResponseBytes: limit}, "token"))
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func with(o options, token string) market.Setup {
	return market.Setup{Getenv: func(string) string { return token }, Options: func(into any) error {
		*into.(*options) = o
		return nil
	}}
}

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func expect(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestQuotes(t *testing.T) {
	q, err := samples(t, nil).Quotes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	fresh := new(at("2026-01-05T15:11:00Z"))
	expect(t, q.Items(), []market.Quote{
		{
			ID: "aaa", Name: "AAA", Category: market.Stock, Symbol: "AAA", Currency: new("USD"), Timezone: "America/New_York",
			Price: new(11.0), PreviousClose: new(10.0), DayOpen: new(10.2), DayHigh: new(11.1), DayLow: new(10.1),
			DayVolume: new(1000.0), High52w: new(12.0), Low52w: new(8.0), AsOf: new(at("2026-01-05T15:06:58Z")),
			Session: &market.Session{Start: at("2026-01-05T14:30:00Z"), End: at("2026-01-05T21:00:00Z")}, FreshUntil: fresh,
		},
		{
			ID: "usdaud", Name: "USD/AUD", Category: market.Currency, Symbol: "USDAUD=X", Currency: new("AUD"), Timezone: "Europe/London",
			Pair:  &market.Pair{Base: "USD", Quote: "AUD"},
			Price: new(1.5), PreviousClose: new(1.49), DayHigh: new(1.51), DayLow: new(1.48),
			High52w: new(1.7), Low52w: new(1.4), AsOf: new(at("2026-01-05T15:06:30Z")),
			Session: &market.Session{Start: at("2026-01-05T00:00:00Z"), End: at("2026-01-05T23:59:00Z")}, FreshUntil: fresh,
		},
		{ID: "new", Name: "New", Category: market.Index, Symbol: "NEW", Timezone: "UTC"},
	})
}

func TestUnits(t *testing.T) {
	for unit, want := range map[string]*string{"EUR": new("EUR"), "XXX": nil, "GBp": nil, "": nil} {
		expect(t, currency(unit), want)
	}
	expect(t, category("crypto"), market.Crypto)
	expect(t, category("something-new"), market.Other)
}

func TestLines(t *testing.T) {
	// The week's line is due first here, and has nothing about usdaud.
	src := samples(t, func(channel, body string) string {
		if channel == hourChannel {
			body = strings.Replace(body, "T15:11:00.000Z", "T15:09:00.000Z", 1)
			body = strings.Replace(body, `"subject": "usdaud"`, `"subject": "other"`, 1)
		}
		return body
	})
	l, err := src.Lines(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	expect(t, l.Items(), []market.Line{
		{
			ID: "aaa", FreshUntil: new(at("2026-01-05T15:09:00Z")),
			Day: market.DayLine{Base: new(10.0), Points: []market.Point{
				{At: at("2026-01-05T14:30:00Z"), Value: new(10.4)}, {At: at("2026-01-05T14:35:00Z"), Value: new(10.6)},
			}},
			Week: []market.Point{{At: at("2026-01-02T19:30:00Z"), Value: new(9.8)}, {At: at("2026-01-02T20:30:00Z"), Value: new(10.0)}},
		},
		{
			ID: "usdaud", FreshUntil: new(at("2026-01-05T15:11:00Z")),
			Day: market.DayLine{Base: new(1.49), Points: []market.Point{{At: at("2026-01-05T00:00:00Z"), Value: new(1.49)}}},
		},
		{ID: "new"},
	})
}

func TestBars(t *testing.T) {
	first := market.Bar{Day: "2025-12-31", Open: new(9.0), High: new(9.9), Low: new(8.9), Close: new(9.7), Volume: new(900.0)}
	second := market.Bar{Day: "2026-01-02", Open: new(9.7), High: new(10.1), Low: new(9.6), Close: new(10.0)}
	const from = `"from": "2025-12-31",`
	for name, c := range map[string]struct {
		old, new string
		want     []market.Bar
	}{
		"whole":              {"", "", []market.Bar{first, second}},
		"after the last gap": {from, `"from": "2025-12-31", "to": "2026-01-01"}, {"from": "2026-01-02",`, []market.Bar{second}},
	} {
		b, err := samples(t, func(_, body string) string { return strings.Replace(body, c.old, c.new, 1) }).Bars(t.Context(), "aaa", nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		expect(t, b.Days(), c.want)
		if _, next := b.At(at("2026-01-05T15:00:00Z")); next == nil || !next.Equal(at("2026-01-05T15:11:00Z")) {
			t.Errorf("%s: stale at %v", name, next)
		}
	}
}

func TestRefusedAnswers(t *testing.T) {
	quotes := func(s market.Source) error { _, err := s.Quotes(t.Context()); return err }
	lines := func(s market.Source) error { _, err := s.Lines(t.Context()); return err }
	bars := func(s market.Source) error { _, err := s.Bars(t.Context(), "aaa", nil); return err }
	for name, c := range map[string]struct {
		ask       func(market.Source) error
		channel   string
		old, new  string
		wantError string
	}{
		"other channel":  {quotes, quoteChannel, `"channel": "quote"`, `"channel": "x"`, "not about quote"},
		"nothing yet":    {quotes, quoteChannel, `"fetched_at": "2026-01-05T15:07:00.000Z"`, `"fetched_at": null`, "no quote yet"},
		"undescribed":    {quotes, quoteChannel, `"usdaud": {`, `"x": {`, "not described"},
		"half the lines": {lines, hourChannel, `"channel": "price-1h"`, `"channel": "x"`, "not about price-1h"},
		"other subject":  {bars, dailyChannel, `"subject": "aaa"`, `"subject": "bbb"`, "not about the instrument"},
		"no history yet": {bars, dailyChannel, `"subject": "aaa",` + "\n" + `      "fetched_at": "2026-01-05T15:07:00.000Z"`, `"subject": "aaa", "fetched_at": null`, "no history"},
		"a wrong type":   {quotes, quoteChannel, `"price": 11`, `"price": "eleven"`, `/items/0/price`},
	} {
		err := c.ask(samples(t, func(channel, body string) string {
			if channel == c.channel {
				if !strings.Contains(body, c.old) {
					t.Errorf("%s: the sample has changed", name)
				}
				body = strings.Replace(body, c.old, c.new, 1)
			}
			return body
		}))
		if err == nil || !strings.Contains(err.Error(), c.wantError) || strings.Contains(err.Error(), "eleven") {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestStatus(t *testing.T) {
	reached := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer other.Close()
	for name, c := range map[string]struct {
		status  int
		body    string
		missing bool
	}{
		"unknown subject": {http.StatusBadRequest, `{"error":"subject: ids of objects"}`, true},
		"another 400":     {http.StatusBadRequest, `{"error":"in: a year"}`, false},
		"no grant":        {http.StatusForbidden, `{"error":"subject: no"}`, false},
		"too large":       {http.StatusOK, strings.Repeat(" ", 200), false},
		"not JSON":        {http.StatusOK, `<html>`, false},
		"redirect":        {http.StatusFound, ``, false},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", other.URL)
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		}))
		_, err := build(t, srv.URL, 100).Bars(t.Context(), "aaa", nil)
		if err == nil || (err == market.ErrMissing) != c.missing {
			t.Errorf("%s: got %v", name, err)
		}
		srv.Close()
	}
	if reached {
		t.Error("the token was sent to another address")
	}
}

func TestOptions(t *testing.T) {
	good := options{BaseURL: "https://hub.example.test/hub", TokenEnv: "T", MaxResponseBytes: 1}
	if _, err := New(with(good, "token")); err != nil {
		t.Error(err)
	}
	if _, err := New(with(good, "")); err == nil {
		t.Error("an empty token was accepted")
	}
	for name, change := range map[string]func(*options){
		"address": func(o *options) { o.BaseURL = "hub.example.test" },
		"token":   func(o *options) { o.TokenEnv = "" },
		"page":    func(o *options) { o.SymbolPage = "http://quotes.example.test/{symbol}" },
		"in host": func(o *options) { o.SymbolPage = "https://" + symbolMark + ".example.test/" },
		"no mark": func(o *options) { o.SymbolPage = "https://quotes.example.test/" },
	} {
		o := good
		change(&o)
		if _, err := New(with(o, "token")); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestLink(t *testing.T) {
	s := source{page: "https://quotes.example.test/{symbol}/"}
	for symbol, want := range map[string]string{
		"AAA":      "https://quotes.example.test/AAA/",
		"^AAA":     "https://quotes.example.test/%5EAAA/",
		"AAABBB=X": "https://quotes.example.test/AAABBB=X/",
		"A/B?c":    "https://quotes.example.test/A%2FB%3Fc/",
	} {
		if got := s.link(symbol); got == nil || *got != want {
			t.Errorf("%s: got %v, want %s", symbol, got, want)
		}
	}
	if got := (&source{}).link("AAA"); got != nil {
		t.Errorf("without a page: %s", *got)
	}
}
