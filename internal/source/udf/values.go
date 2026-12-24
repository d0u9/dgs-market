package udf

import (
	"slices"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// dayOfDaily is the trading day of a daily bar. UDF puts it at midnight UTC; a
// service that puts it at the exchange's midnight or opening means the same day.
func (a *about) dayOfDaily(b bar) time.Time {
	if at := b.at.UTC(); at.Equal(at.Truncate(24 * time.Hour)) {
		return at
	}
	return dateIn(b.at, a.zone)
}

// over reports whether a trading day has ended.
func (a *about) over(day, now time.Time) bool {
	if _, end, ok := a.hours.on(day, a.zone); ok {
		return !now.Before(end)
	}
	return day.Before(dateIn(now, a.zone))
}

// day is the newest trading day there are prices of.
type day struct {
	date                     time.Time
	price                    *float64
	asOf                     *time.Time
	open, high, low, volume  *float64
	bars                     []bar // of five minutes, the one in progress included
	previousClose, top, base *float64
}

// newest works the day out from the 5-minute bars, or from the daily ones when those
// are newer or the only ones. It is nil when there are none.
func (k known) newest(now time.Time) *day {
	a := k.about
	if a == nil {
		return nil
	}
	if k.today != nil {
		return a.closed(*k.today, now)
	}
	var d *day
	if n := len(k.minutes); n > 0 {
		d = &day{date: a.hours.dayOf(k.minutes[n-1].at, a.zone)}
		d.bars = slices.DeleteFunc(slices.Clone(k.minutes), func(b bar) bool { return !a.hours.dayOf(b.at, a.zone).Equal(d.date) })
		d.fromMinutes()
	}
	if n := len(k.days); n > 0 {
		if b := k.days[n-1]; d == nil || a.dayOfDaily(b).After(d.date) {
			d = a.closed(day{date: a.dayOfDaily(b), price: b.close, open: b.open, high: b.high, low: b.low, volume: b.volume}, now)
		}
	}
	if d == nil {
		return nil
	}
	// A day with 5-minute bars and no daily one is a gap: what the days before it say
	// is then no longer about the day before, nor about a whole year.
	if k.gapBefore(d.date) {
		return d
	}
	d.top, d.base = d.high, d.low
	for _, b := range k.days {
		on := a.dayOfDaily(b)
		if on.Before(d.date) {
			d.previousClose = b.close
		}
		if on.After(d.date.AddDate(0, 0, -yearDays)) {
			d.top, d.base = highest(d.top, b.high), lowest(d.base, b.low)
		}
	}
	return d
}

// closed gives a price without a time that of the end of its day, once that is over.
// Before, nothing says.
func (a *about) closed(d day, now time.Time) *day {
	if _, end, ok := a.hours.on(d.date, a.zone); ok && !now.Before(end) && d.price != nil && d.asOf == nil {
		d.asOf = &end
	}
	return &d
}

// gapBefore reports whether there was a trading day before this one that is later
// than the last daily bar before it.
func (k known) gapBefore(date time.Time) bool {
	var last time.Time
	for _, b := range k.days {
		if on := k.about.dayOfDaily(b); on.Before(date) {
			last = on
		}
	}
	return slices.ContainsFunc(k.minutes, func(b bar) bool {
		on := k.about.hours.dayOf(b.at, k.about.zone)
		return on.After(last) && on.Before(date)
	})
}

func (d *day) fromMinutes() {
	d.open = d.bars[0].open
	for _, b := range d.bars {
		d.high, d.low, d.volume = highest(d.high, b.high), lowest(d.low, b.low), sum(d.volume, b.volume)
		if b.close != nil {
			d.price, d.asOf = b.close, &b.at
		}
	}
}

func (k known) quote(now time.Time) market.Quote {
	// Listed though not loaded. Without a price, the time zone says nothing.
	out := market.Quote{ID: k.id, Name: k.symbol, Symbol: k.symbol, Category: market.Other, Timezone: "UTC", FreshUntil: k.until}
	a, d := k.about, k.newest(now)
	if a == nil {
		return out
	}
	out.Name, out.Symbol, out.Category, out.Timezone = a.name, a.symbol, a.category, a.zone.String()
	if out.Pair = a.pair(); out.Pair != nil {
		out.Currency = &out.Pair.Quote
	}
	if k.page != "" {
		out.Link = new(symbolPage(k.page, a.symbol))
	}
	if d == nil {
		return out
	}
	out.Price, out.AsOf, out.PreviousClose = d.price, d.asOf, d.previousClose
	out.DayOpen, out.DayHigh, out.DayLow, out.DayVolume = d.open, d.high, d.low, d.volume
	out.High52w, out.Low52w = d.top, d.base
	if start, end, ok := a.hours.on(d.date, a.zone); ok {
		out.Session = &market.Session{Start: start, End: end}
	}
	return out
}

func (k known) line(now time.Time) market.Line {
	out := market.Line{ID: k.id, FreshUntil: k.until}
	d := k.newest(now)
	if d == nil {
		return out
	}
	out.Day.Base = d.previousClose
	for _, b := range d.bars {
		if !now.Before(b.at.Add(minuteSpan)) {
			out.Day.Points = append(out.Day.Points, market.Point{At: b.at, Value: b.close})
		}
	}
	// By the hour: each hour that is over has its last price.
	for _, b := range k.minutes {
		hour := b.at.Truncate(time.Hour)
		if now.Before(hour.Add(time.Hour)) || hour.Before(now.Add(-week)) {
			continue
		}
		if n := len(out.Week); n > 0 && out.Week[n-1].At.Equal(hour) {
			out.Week[n-1].Value = b.close
		} else {
			out.Week = append(out.Week, market.Point{At: hour, Value: b.close})
		}
	}
	return out
}

func highest(a, b *float64) *float64 {
	return pick(a, b, func(a, b float64) float64 { return max(a, b) })
}
func lowest(a, b *float64) *float64 {
	return pick(a, b, func(a, b float64) float64 { return min(a, b) })
}
func sum(a, b *float64) *float64 { return pick(a, b, func(a, b float64) float64 { return a + b }) }

// pick joins two values; one that is unknown leaves the other.
func pick(a, b *float64, join func(a, b float64) float64) *float64 {
	if a == nil || b == nil {
		if a == nil {
			return b
		}
		return a
	}
	return new(join(*a, *b))
}
