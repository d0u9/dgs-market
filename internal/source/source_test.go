package source

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/d0u9/dgs-market/internal/market"
)

// upstream says what an adapter's far side does. An adapter's harness builds
// the adapter against it.
type upstream int

const (
	healthy   upstream = iota // has aaa, with every price unknown, empty lines and one bar
	failing                   // answers every call with a failure
	malformed                 // answers with something else
)

// secret is in every bad answer and address; no error may contain it.
const secret = "hunter2"

// harnesses has one entry for each adapter.
var harnesses = map[string]func(*testing.T, upstream) market.Setup{
	"hub":    hubUpstream,
	"sample": sampleUpstream,
	"udf":    udfUpstream,
}

func TestAdapters(t *testing.T) {
	if got, want := slices.Sorted(maps.Keys(harnesses)), slices.Sorted(maps.Keys(adapters)); !slices.Equal(got, want) {
		t.Fatalf("harnesses for %v, adapters are %v", got, want)
	}
	for kind, harness := range harnesses {
		build := func(t *testing.T, u upstream) market.Source {
			src, err := New(kind, harness(t, u))
			if err != nil {
				t.Fatal(err)
			}
			return src
		}
		t.Run(kind+"/unknown values are nil", func(t *testing.T) { checkUnknown(t, build(t, healthy)) })
		t.Run(kind+"/missing instrument", func(t *testing.T) {
			if _, err := build(t, healthy).Bars(t.Context(), "bbb", nil); !errors.Is(err, market.ErrMissing) {
				t.Errorf("got %v, want ErrMissing", err)
			}
		})
		for name, u := range map[string]upstream{"failing": failing, "malformed": malformed} {
			t.Run(kind+"/"+name, func(t *testing.T) { checkFails(t.Context(), t, build(t, u)) })
		}
		t.Run(kind+"/canceled", func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			checkFails(ctx, t, build(t, healthy))
		})
	}
}

func checkUnknown(t *testing.T, src market.Source) {
	quotes, err := src.Quotes(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := market.Quote{ID: "aaa", Name: "AAA Index", Category: market.Index, Symbol: "AAA", Timezone: "America/New_York"}
	got := quotes.Items()
	if len(got) != 1 {
		t.Fatalf("got %d instruments", len(got))
	}
	if !reflect.DeepEqual(got[0], want) {
		t.Errorf("got %+v\nwant %+v", got[0], want)
	}
	lines, err := src.Lines(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := lines.Items(); len(got) != 1 || got[0].ID != "aaa" || got[0].Day.Base != nil || len(got[0].Day.Points)+len(got[0].Week) != 0 {
		t.Errorf("got %+v", got)
	}
	bars, err := src.Bars(t.Context(), "aaa", nil)
	if err != nil {
		t.Fatal(err)
	}
	if days := bars.Days(); len(days) != 1 || days[0] != (market.Bar{Day: "2026-01-05"}) {
		t.Errorf("got %+v", days)
	}
}

func checkFails(ctx context.Context, t *testing.T, src market.Source) {
	_, quotes := src.Quotes(ctx)
	_, lines := src.Lines(ctx)
	_, bars := src.Bars(ctx, "aaa", nil)
	for _, err := range []error{quotes, lines, bars} {
		if err == nil || errors.Is(err, market.ErrMissing) {
			t.Errorf("got %v, want a failure", err)
		} else if strings.Contains(err.Error(), secret) {
			t.Errorf("the error quotes the source: %v", err)
		}
	}
}

const (
	unknownQuote = `"id":"aaa","name":"AAA Index","category":"index","symbol":"AAA","pair":null,"currency":null,` +
		`"timezone":"America/New_York","price":null,"previous_close":null,"day_open":null,"day_high":null,"day_low":null,` +
		`"day_volume":null,"high_52w":null,"low_52w":null,"as_of":null,"session":null`
	unknownBar = `"open":null,"high":null,"low":null,"close":null,"volume":null`
)

func hubUpstream(t *testing.T, u upstream) market.Setup {
	answer := func(channel, item string) string {
		return `{"channel":"` + channel + `","fetched_at":"2026-01-05T15:07:00.000Z","objects":{"instrument":{"aaa":` +
			`{"name":"AAA Index","timezone":"America/New_York","symbol":"AAA","category":"index"}}},"items":[` + item + `]}`
	}
	const nothing = `{"subject":"aaa","fetched_at":null}`
	answers := map[string]string{
		"/quote":       answer("quote", nothing),
		"/trading-day": answer("trading-day", nothing),
		"/price-1h":    answer("price-1h", nothing),
		"/query": `{"price-1d":` + answer("price-1d", `{"subject":"aaa","fetched_at":"2026-01-05T22:00:00.000Z","fresh_until":null,`+
			`"covers":[{"from":"2026-01-05","to":"2026-01-06"}],"points":[{"time":"2026-01-05"}]}`) + `}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case u == failing:
			http.Error(w, secret, http.StatusBadGateway)
		case u == malformed:
			_, _ = w.Write([]byte(strings.ReplaceAll(answers[r.URL.Path], `"subject":"aaa"`, `"subject":["`+secret+`"]`)))
		case r.URL.Path == "/query" && r.FormValue("subject") != "aaa":
			http.Error(w, `{"error":"subject: ids of objects"}`, http.StatusBadRequest)
		default:
			_, _ = w.Write([]byte(answers[r.URL.Path]))
		}
	}))
	t.Cleanup(srv.Close)
	return setup(map[string]any{"BaseURL": srv.URL, "TokenEnv": "T", "MaxResponseBytes": int64(1 << 20)}, "")
}

func udfUpstream(t *testing.T, u upstream) market.Setup {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := `{"s":"no_data"}`
		switch {
		case r.URL.Path == "/symbols":
			answer = `{"name":"AAA","description":"AAA Index","type":"index","timezone":"America/New_York"}`
		case r.FormValue("from") < "1767571200" && r.FormValue("to") > "1767571200": // 5 January 2026
			answer = `{"s":"ok","t":[1767571200],"c":[null]}`
		}
		switch u {
		case failing:
			http.Error(w, secret, http.StatusBadGateway)
			return
		case malformed:
			answer = `{"name":["` + secret + `"],"t":"` + secret + `"}`
		}
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	s := setup(map[string]any{
		"BaseURL": srv.URL, "TokenEnv": "T", "DaysPerRequest": 3650, "RequestsAtOnce": 4, "RequestsPerSecond": 1000,
		"MaxResponseBytes": int64(1 << 20),
	}, "")
	flat := s.Options
	s.Options = func(into any) error {
		symbols := reflect.ValueOf(into).Elem().FieldByName("Symbols")
		symbols.Grow(1)
		symbols.SetLen(1)
		symbols.Index(0).FieldByName("ID").SetString("aaa")
		symbols.Index(0).FieldByName("Symbol").SetString("AAA")
		return flat(into)
	}
	return s
}

func sampleUpstream(t *testing.T, u upstream) market.Setup {
	dir := t.TempDir()
	write := func(name, items string) {
		body := `{"items":[` + items + `]}`
		if u == malformed {
			body = `{"items":["` + secret + `"]}`
		}
		if u == failing { // a directory cannot be read as a file
			name += "/x"
		}
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("quotes.json", `{`+unknownQuote+`}`)
	write("lines.json", `{"id":"aaa","day":{"base":null,"points":[]},"week":[]}`)
	write("bars/aaa.json", `{"day":"2026-01-05",`+unknownBar+`}`)
	return setup(map[string]any{"Dir": "."}, dir)
}

// setup fills the adapter's option struct by field name.
func setup(values map[string]any, dir string) market.Setup {
	return market.Setup{Dir: dir, Log: slog.New(slog.DiscardHandler), Getenv: func(string) string { return secret }, Options: func(into any) error {
		for name, v := range values {
			reflect.ValueOf(into).Elem().FieldByName(name).Set(reflect.ValueOf(v))
		}
		return nil
	}}
}

func TestUnknownKind(t *testing.T) {
	if _, err := New("nope", market.Setup{}); err == nil || !strings.Contains(err.Error(), "hub, sample") {
		t.Errorf("got %v", err)
	}
}
