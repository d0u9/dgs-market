// Package market owns what a quote and a bar mean, the shapes the page
// receives, and the interface every source of market data implements.
package market

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"time"
)

// ID names one instrument. It belongs to this project and stays the same when
// the source changes, because links contain it.
type ID string

var idPattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// ParseID checks an id that came from outside.
func ParseID(s string) (ID, error) {
	if !idPattern.MatchString(s) {
		return "", errors.New("an instrument id is lower-case letters, digits and hyphens")
	}
	return ID(s), nil
}

// Category says what an instrument is, so that a page can group it.
type Category string

// The categories.
const (
	Stock     Category = "stock"
	Index     Category = "index"
	Currency  Category = "currency"
	Commodity Category = "commodity"
	Bond      Category = "bond"
	Crypto    Category = "crypto"
	Other     Category = "other"
)

var categories = []Category{Stock, Index, Currency, Commodity, Bond, Crypto, Other}

// Pair is a currency pair: the price is how many Quote units one Base buys.
type Pair struct {
	Base  string `json:"base"`
	Quote string `json:"quote"`
}

// Session is a trading session, from Start up to but not including End.
type Session struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Point is one value of a series, written [time, value]. Nil is a gap.
type Point struct {
	At    time.Time
	Value *float64
}

// MarshalJSON writes [time, value].
func (p Point) MarshalJSON() ([]byte, error) { return json.Marshal([2]any{p.At, p.Value}) }

// UnmarshalJSON reads [time, value].
func (p *Point) UnmarshalJSON(b []byte) error {
	var parts [2]jsontext.Value
	if err := json.Unmarshal(b, &parts); err != nil {
		return err
	}
	return errors.Join(json.Unmarshal(parts[0], &p.At), json.Unmarshal(parts[1], &p.Value))
}

// Quote is one instrument now. Nil means unknown: a source never sends zero or a
// guess in its place. Change, percent and whether the market trades are
// computed by the page.
type Quote struct {
	ID            ID         `json:"id"`
	Name          string     `json:"name"`
	Category      Category   `json:"category"`
	Symbol        string     `json:"symbol"`   // the ticker or code shown to people
	Pair          *Pair      `json:"pair"`     // nil unless a currency pair
	Currency      *string    `json:"currency"` // of the prices; nil when they are not money
	Timezone      string     `json:"timezone"` // the exchange's, an IANA name
	Price         *float64   `json:"price"`
	PreviousClose *float64   `json:"previous_close"`
	DayOpen       *float64   `json:"day_open"`
	DayHigh       *float64   `json:"day_high"`
	DayLow        *float64   `json:"day_low"`
	DayVolume     *float64   `json:"day_volume"`
	High52w       *float64   `json:"high_52w"`
	Low52w        *float64   `json:"low_52w"`
	AsOf          *time.Time `json:"as_of"`   // when Price was made
	Session       *Session   `json:"session"` // the current one, else the next or the last
	Link          *string    `json:"link"`    // a page about it that people can open; nil when there is none
	FreshUntil    *time.Time `json:"-"`       // see At
}

// Quotes is every instrument, in display order. NewQuotes builds it.
type Quotes struct{ items []Quote }

// NewQuotes checks the instruments.
func NewQuotes(items []Quote) (Quotes, error) {
	seen := make(map[ID]bool, len(items))
	for i, q := range items {
		if err := q.check(); err != nil {
			return Quotes{}, fmt.Errorf("instrument %d: %w", i, err)
		}
		if seen[q.ID] {
			return Quotes{}, fmt.Errorf("instrument %d: its id is used twice", i)
		}
		seen[q.ID] = true
	}
	return Quotes{items: slices.Clone(items)}, nil
}

// Items returns the quotes in display order.
func (q Quotes) Items() []Quote { return slices.Clone(q.items) }

func (q Quote) check() error {
	if _, err := ParseID(string(q.ID)); err != nil {
		return err
	}
	if q.Name == "" || q.Symbol == "" {
		return errors.New("a name and a symbol are required")
	}
	if !q.Category.Known() {
		return errors.New("unknown category")
	}
	if q.Timezone == "" || q.Timezone == "Local" {
		return errors.New("a time zone is required")
	}
	if _, err := time.LoadLocation(q.Timezone); err != nil {
		return errors.New("unknown time zone")
	}
	if q.Link != nil && !IsWebPage(*q.Link) {
		return errors.New("a link must be an https address")
	}
	if s := q.Session; s != nil && !s.Start.Before(s.End) {
		return errors.New("the session ends before it starts")
	}
	if !finite(q.Price, q.PreviousClose, q.DayOpen, q.DayHigh, q.DayLow, q.DayVolume, q.High52w, q.Low52w) {
		return errors.New("a number is not finite")
	}
	return checkCurrency(q.Currency)
}

// IsWebPage reports whether a browser opens the link as an https page. It keeps
// out what a browser would run.
func IsWebPage(link string) bool {
	u, err := url.Parse(link)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

// Known reports whether c is one of the categories.
func (c Category) Known() bool { return slices.Contains(categories, c) }

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// IsCurrency reports whether code is a currency. It refuses units that are not
// money of their own, such as GBp for pence, and XXX, the code for no currency.
func IsCurrency(code string) bool { return code != "XXX" && currencyPattern.MatchString(code) }

func checkCurrency(c *string) error {
	if c != nil && !IsCurrency(*c) {
		return errors.New("a currency is an ISO 4217 code, or nil")
	}
	return nil
}

func checkSeries(name string, points []Point) error {
	for i, p := range points {
		if i > 0 && !points[i-1].At.Before(p.At) {
			return fmt.Errorf("%s is not in time order, or a time is there twice", name)
		}
		if !finite(p.Value) {
			return fmt.Errorf("%s has a number that is not finite", name)
		}
	}
	return nil
}

func finite(values ...*float64) bool {
	return !slices.ContainsFunc(values, func(v *float64) bool {
		return v != nil && (math.IsNaN(*v) || math.IsInf(*v, 0))
	})
}

// DayLine is the trading day so far, in finished intervals.
type DayLine struct {
	// Base is the price the day's change is measured from. It belongs to this
	// line: a quote may already be about the next day.
	Base   *float64 `json:"base"`
	Points []Point  `json:"points"`
}

// Line is one instrument's small charts.
type Line struct {
	ID         ID         `json:"id"`
	Day        DayLine    `json:"day"`
	Week       []Point    `json:"week"` // the last seven days
	FreshUntil *time.Time `json:"-"`    // see At
}

// Lines is the small charts of every instrument. NewLines builds it.
type Lines struct{ items []Line }

// NewLines checks the lines.
func NewLines(items []Line) (Lines, error) {
	seen := make(map[ID]bool, len(items))
	for i, l := range items {
		_, err := ParseID(string(l.ID))
		if err == nil && !finite(l.Day.Base) {
			err = errors.New("a number is not finite")
		}
		if err := errors.Join(err, checkSeries("day", l.Day.Points), checkSeries("week", l.Week)); err != nil {
			return Lines{}, fmt.Errorf("line %d: %w", i, err)
		}
		if seen[l.ID] {
			return Lines{}, fmt.Errorf("line %d: its id is used twice", i)
		}
		seen[l.ID] = true
	}
	return Lines{items: slices.Clone(items)}, nil
}

// Items returns the lines.
func (l Lines) Items() []Line { return slices.Clone(l.items) }

// Bar is one completed trading day. Prices are adjusted for splits, not for
// dividends.
type Bar struct {
	Day    string   `json:"day"` // YYYY-MM-DD in the exchange's time zone
	Open   *float64 `json:"open"`
	High   *float64 `json:"high"`
	Low    *float64 `json:"low"`
	Close  *float64 `json:"close"`
	Volume *float64 `json:"volume"`
}

// Bars is one instrument's completed days, oldest first. NewBars builds it.
type Bars struct {
	items      []Bar
	freshUntil *time.Time
}

// NewBars checks the days. freshUntil: see At.
func NewBars(items []Bar, freshUntil *time.Time) (Bars, error) {
	previous := ""
	for i, b := range items {
		if _, err := time.Parse(time.DateOnly, b.Day); err != nil {
			return Bars{}, fmt.Errorf("bar %d: a day is written YYYY-MM-DD", i)
		}
		if b.Day <= previous {
			return Bars{}, fmt.Errorf("bar %d: days are not in order, or one is there twice", i)
		}
		if !finite(b.Open, b.High, b.Low, b.Close, b.Volume) {
			return Bars{}, fmt.Errorf("bar %d: a number is not finite", i)
		}
		previous = b.Day
	}
	return Bars{items: slices.Clone(items), freshUntil: freshUntil}, nil
}

// Days returns the days, oldest first.
func (b Bars) Days() []Bar { return slices.Clone(b.items) }
