package hub

import (
	"errors"
	"fmt"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// answer is the form of everything the hub sends. In it null is known to be
// none and absent is not known; the model has one nil for both. Unknown fields
// are ignored, as the hub asks of its readers.
type answer[I any] struct {
	Channel   string     `json:"channel"`
	FetchedAt *time.Time `json:"fetched_at"`
	Objects   struct {
		Instrument map[string]instrument `json:"instrument"`
	} `json:"objects"`
	Items []I `json:"items"`
}

type instrument struct {
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
	Symbol   string `json:"symbol"`
	Category string `json:"category"`
	Base     string `json:"base"`
	Quote    string `json:"quote"`
}

// head is what every item has. FetchedAt is nil when the hub has nothing yet
// about the subject, and then the item says nothing else.
type head struct {
	Subject    string     `json:"subject"`
	FetchedAt  *time.Time `json:"fetched_at"`
	FreshUntil *time.Time `json:"fresh_until"`
}

type quoteItem struct {
	head
	Units         map[string]string `json:"units"`
	Price         *float64          `json:"price"`
	PricedAt      *time.Time        `json:"priced_at"`
	PreviousClose *float64          `json:"previous_close"`
	DayOpen       *float64          `json:"day_open"`
	DayHigh       *float64          `json:"day_high"`
	DayLow        *float64          `json:"day_low"`
	DayVolume     *float64          `json:"day_volume"`
	High52w       *float64          `json:"high_52w"`
	Low52w        *float64          `json:"low_52w"`
	SessionStart  *time.Time        `json:"session_start"`
	SessionEnd    *time.Time        `json:"session_end"`
}

type dayItem struct {
	head
	PreviousClose *float64 `json:"previous_close"`
	Prices        []struct {
		Time  time.Time `json:"time"`
		Price *float64  `json:"price"`
	} `json:"prices"`
}

type seriesItem struct {
	head
	Points []struct {
		Time  time.Time `json:"time"`
		Close *float64  `json:"close"`
	} `json:"points"`
}

type dailyItem struct {
	head
	Covers []struct {
		From string `json:"from"`
	} `json:"covers"`
	Points []struct {
		Time   string   `json:"time"`
		Open   *float64 `json:"open"`
		High   *float64 `json:"high"`
		Low    *float64 `json:"low"`
		Close  *float64 `json:"close"`
		Volume *float64 `json:"volume"`
	} `json:"points"`
}

// checked refuses an answer about something else, and one that the hub gives
// before it knows anything.
func (a answer[I]) checked(channel string) (answer[I], error) {
	if a.Channel != channel {
		return a, fmt.Errorf("the answer is not about %s", channel)
	}
	if a.FetchedAt == nil {
		return a, fmt.Errorf("the hub has no %s yet", channel)
	}
	return a, nil
}

// currency is the unit as the model has it: nil for one that is no currency.
func currency(unit string) *string {
	if !market.IsCurrency(unit) {
		return nil
	}
	return &unit
}

// category is the model's of the same name. One it does not know is Other.
func category(name string) market.Category {
	if c := market.Category(name); c.Known() {
		return c
	}
	return market.Other
}

// quotes keeps the hub's order. An instrument without a price yet is there too.
func quotes(a answer[quoteItem], link func(symbol string) *string) (market.Quotes, error) {
	out := make([]market.Quote, len(a.Items))
	for i, item := range a.Items {
		about, ok := a.Objects.Instrument[item.Subject]
		if !ok {
			return market.Quotes{}, fmt.Errorf("item %d: its instrument is not described", i)
		}
		out[i] = market.Quote{
			ID: market.ID(item.Subject), Name: about.Name, Symbol: about.Symbol,
			Category: category(about.Category), Timezone: about.Timezone,
			Currency: currency(item.Units["price"]), Price: item.Price, AsOf: item.PricedAt,
			PreviousClose: item.PreviousClose, DayOpen: item.DayOpen, DayHigh: item.DayHigh, DayLow: item.DayLow,
			DayVolume: item.DayVolume, High52w: item.High52w, Low52w: item.Low52w, FreshUntil: item.FreshUntil,
			Link: link(about.Symbol),
		}
		if about.Base != "" && about.Quote != "" {
			out[i].Pair = &market.Pair{Base: about.Base, Quote: about.Quote}
		}
		if item.SessionStart != nil && item.SessionEnd != nil {
			out[i].Session = &market.Session{Start: *item.SessionStart, End: *item.SessionEnd}
		}
	}
	return market.NewQuotes(out)
}

func lines(days answer[dayItem], hours answer[seriesItem]) (market.Lines, error) {
	weeks := make(map[string]seriesItem, len(hours.Items))
	for _, item := range hours.Items {
		weeks[item.Subject] = item
	}
	out := make([]market.Line, len(days.Items))
	for i, day := range days.Items {
		week := weeks[day.Subject]
		line := market.Line{
			ID: market.ID(day.Subject), Day: market.DayLine{Base: day.PreviousClose},
			FreshUntil: earlier(day.FreshUntil, week.FreshUntil),
		}
		for _, p := range day.Prices {
			line.Day.Points = append(line.Day.Points, market.Point{At: p.Time, Value: p.Price})
		}
		for _, p := range week.Points {
			line.Week = append(line.Week, market.Point{At: p.Time, Value: p.Close})
		}
		out[i] = line
	}
	return market.NewLines(out)
}

// earlier returns the earlier time; nil is no time.
func earlier(a, b *time.Time) *time.Time {
	if a == nil || (b != nil && b.Before(*a)) {
		return b
	}
	return a
}

// bars uses only what follows the last hole in the history: covers lists, in
// order, the ranges in which nothing is missing.
func bars(a answer[dailyItem], id market.ID) (market.Bars, error) {
	if len(a.Items) != 1 || a.Items[0].Subject != string(id) {
		return market.Bars{}, errors.New("the answer is not about the instrument asked for")
	}
	item := a.Items[0]
	if item.FetchedAt == nil {
		return market.Bars{}, errors.New("the hub has no history of the instrument yet")
	}
	var out []market.Bar
	if n := len(item.Covers); n > 0 {
		for _, p := range item.Points {
			if p.Time >= item.Covers[n-1].From {
				out = append(out, market.Bar{Day: p.Time, Open: p.Open, High: p.High, Low: p.Low, Close: p.Close, Volume: p.Volume})
			}
		}
	}
	return market.NewBars(out, item.FreshUntil)
}
