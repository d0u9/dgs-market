package udf

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// The values of s, which say how an answer is meant, whatever its HTTP status.
const (
	statusOK     = "ok"
	statusNoData = "no_data"
	statusError  = "error"
)

// symbolAnswer is what every service says of a symbol.
type symbolAnswer struct {
	Status      string   `json:"s"` // only of an error
	Name        string   `json:"name"`
	Ticker      string   `json:"ticker"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Timezone    string   `json:"timezone"`
	Session     string   `json:"session"`
	Resolutions []string `json:"supported_resolutions"`
}

// about is what a symbol is.
type about struct {
	ticker   string // in requests for bars
	symbol   string // as shown
	name     string
	category market.Category
	zone     *time.Location
	hours    hours
	// Resolutions as the service writes them. minutes is empty when it has none.
	daily, minutes string
}

func (a symbolAnswer) about(asked string) (*about, error) {
	zone, err := time.LoadLocation(a.Timezone)
	if err != nil || a.Timezone == "" || a.Timezone == "Local" {
		return nil, errors.New("symbols: unknown time zone")
	}
	out := &about{ticker: a.Ticker, symbol: a.Name, name: a.Description, category: category(a.Type), zone: zone, daily: "1D"}
	if out.ticker == "" {
		out.ticker = asked
	}
	if out.name == "" {
		out.name = a.Name
	}
	// Hours that cannot be read are unknown, and the prices are still right.
	out.hours, _ = parseHours(a.Session)
	// Without a list, a service has daily bars.
	if len(a.Resolutions) > 0 {
		i := slices.IndexFunc(a.Resolutions, func(r string) bool { return r == "D" || r == "1D" })
		if i < 0 {
			return nil, errors.New("symbols: no daily bars")
		}
		out.daily = a.Resolutions[i]
	}
	if slices.Contains(a.Resolutions, fiveMinutes) {
		out.minutes = fiveMinutes
	}
	return out, nil
}

const fiveMinutes = "5"

// A rate's code has both currencies, as USDAUD, USD/AUD or USDAUD=X.
var pairPattern = regexp.MustCompile(`^([A-Z]{3})/?([A-Z]{3})(?:$|[^A-Z])`)

func (a *about) pair() *market.Pair {
	m := pairPattern.FindStringSubmatch(a.symbol)
	if a.category != market.Currency || m == nil {
		return nil
	}
	return &market.Pair{Base: m[1], Quote: m[2]}
}

// category is the model's for a type, which some services write in capitals.
func category(kind string) market.Category {
	kind = strings.ToLower(kind)
	if kind == "forex" {
		return market.Currency
	}
	if c := market.Category(kind); c.Known() {
		return c
	}
	return market.Other
}

// bar is what happened from one time on. Nil is unknown.
type bar struct {
	at                             time.Time
	open, high, low, close, volume *float64
}

// historyAnswer is a table by its columns.
type historyAnswer struct {
	Status string `json:"s"`
	Time   column `json:"t"`
	Open   column `json:"o"`
	High   column `json:"h"`
	Low    column `json:"l"`
	Close  column `json:"c"`
	Volume column `json:"v"`
}

// column is a list, or one value that every row has.
type column struct {
	list []*float64
	same *float64
}

func (c *column) UnmarshalJSON(raw []byte) error {
	if jsontext.Value(raw).Kind() == '[' {
		return json.Unmarshal(raw, &c.list)
	}
	return json.Unmarshal(raw, &c.same)
}

func (c column) at(row int) *float64 {
	if row < len(c.list) {
		return c.list[row]
	}
	return c.same
}

func (a historyAnswer) bars(from, to time.Time) ([]bar, error) {
	switch a.Status {
	case statusOK:
	case statusNoData:
		return nil, nil
	case statusError:
		return nil, errors.New("history: the service reports an error")
	default:
		return nil, errors.New("history: the answer has no status")
	}
	rows := len(a.Time.list)
	if a.Time.same != nil {
		rows = 1
	}
	for _, c := range []column{a.Open, a.High, a.Low, a.Close, a.Volume} {
		if c.list != nil && len(c.list) != rows {
			return nil, errors.New("history: the lists differ in length")
		}
	}
	out := make([]bar, 0, rows)
	var last time.Time
	for row := range rows {
		seconds := a.Time.at(row)
		if seconds == nil {
			return nil, errors.New("history: a bar without a time")
		}
		at := time.Unix(int64(*seconds), 0).UTC()
		if row > 0 && !at.After(last) {
			return nil, errors.New("history: bars are not in time order, or a time is there twice")
		}
		last = at
		// Some services give more than was asked for.
		if !at.Before(from) && at.Before(to) {
			out = append(out, bar{at, a.Open.at(row), a.High.at(row), a.Low.at(row), a.Close.at(row), a.Volume.at(row)})
		}
	}
	return out, nil
}
