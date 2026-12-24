package udf

import (
	"encoding/json/v2"
	"flag"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// The contract, docs/udf-contract.md, held against a real service:
//
//	go test ./internal/source/udf -run TestContract -v -service https://data.example.test/udf -symbols AAA,BBB
//
// With -overview the extension is held against the standard layer too. Without -service
// it is skipped.
var (
	serviceURL  = flag.String("service", "", "the base address of a service")
	symbols     = flag.String("symbols", "", "symbols it has, with commas between")
	token       = flag.String("token", "", "its token")
	hasOverview = flag.Bool("overview", false, "whether it has the overview")
)

func TestContract(t *testing.T) {
	if *serviceURL == "" {
		t.Skip("no -service")
	}
	base, err := url.Parse(*serviceURL)
	if err != nil {
		t.Fatal(err)
	}
	o := good(*serviceURL)
	o.RequestsPerSecond, o.RequestsAtOnce, o.MaxResponseBytes = 3, 2, 1<<24
	c := newClient(base, *token, o)
	if _, err := c.symbol(t.Context(), "no-such-symbol"); err != market.ErrMissing {
		t.Logf("an unknown symbol is not said to be one: %v", err)
	}
	for symbol := range strings.SplitSeq(*symbols, ",") {
		t.Run(symbol, func(t *testing.T) { checkSymbol(t, c, symbol) })
	}
}

func checkSymbol(t *testing.T, c *client, symbol string) {
	a, err := c.symbol(t.Context(), symbol)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	days, err := c.history(t.Context(), a.ticker, a.daily, now.AddDate(0, 0, -keptDays), now)
	if err != nil || len(days) == 0 {
		t.Fatalf("%d days, %v", len(days), err)
	}
	k := known{id: "x", symbol: symbol, about: a, days: days}
	for _, b := range days {
		checkBar(t, b)
		if at := b.at.UTC(); !at.Equal(at.Truncate(24 * time.Hour)) {
			t.Errorf("the day %v does not begin at midnight UTC", at)
		}
	}
	if old, err := c.history(t.Context(), a.ticker, a.daily, days[0].at, days[len(days)-1].at); err != nil || len(old) != len(days)-1 {
		t.Errorf("up to the last day, not included: %d of %d days, %v", len(old), len(days)-1, err)
	}
	if a.minutes != "" {
		if k.minutes, err = c.history(t.Context(), a.ticker, a.minutes, now.Add(-keptMinutes), now); err != nil {
			t.Fatal(err)
		}
		for _, b := range k.minutes {
			checkBar(t, b)
		}
	}
	if *hasOverview {
		checkOverview(t, c, symbol, k, now)
	}
	q := k.quote(now)
	if q.PreviousClose == nil {
		// The contract allows it: a day that is not sure is left out.
		t.Log("no previous close: a day with 5-minute bars has no daily one")
	}
	if q.Price != nil && q.AsOf != nil {
		t.Logf("%s, %d days, %d 5-minute bars, %v at %v", a.name, len(days), len(k.minutes), *q.Price, q.AsOf.UTC())
	}
}

// checkOverview holds the extension against the standard layer: both say the same.
func checkOverview(t *testing.T, c *client, symbol string, k known, now time.Time) {
	t.Helper()
	got, errs, err := c.overview(t.Context(), []string{symbol})
	if err != nil || errs[0] != nil {
		t.Fatal(err, errs)
	}
	o := got[0]
	o.id, o.symbol = k.id, k.symbol
	for what, both := range map[string][2]any{"quote": {o.quote(now), k.quote(now)}, "line": {o.line(now), k.line(now)}} {
		a, errA := json.Marshal(both[0])
		b, errB := json.Marshal(both[1])
		if errA != nil || errB != nil {
			t.Fatal(errA, errB)
		}
		if string(a) != string(b) {
			t.Errorf("the overview's %s is not that of the bars:\n%.400s\n%.400s", what, a, b)
		}
	}
}

func checkBar(t *testing.T, b bar) {
	t.Helper()
	if b.close == nil {
		t.Errorf("%v: no close", b.at.UTC())
		return
	}
	for _, v := range []*float64{b.open, b.close} {
		if v != nil && (b.high != nil && *v > *b.high || b.low != nil && *v < *b.low) {
			t.Errorf("%v: %v is outside the low and the high", b.at.UTC(), *v)
		}
	}
}
