package udf

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// overview is when the last one was asked for. One request at a time brings every
// instrument up to date.
type overview struct {
	busy chan struct{} // held while the rest is read or changed
	at   time.Time
	errs []error // of each instrument
}

// overviewAnswer has the form of UDF's quotes.
type overviewAnswer struct {
	Status  string `json:"s"`
	Entries []struct {
		Symbol string       `json:"n"`
		Status string       `json:"s"`
		Error  string       `json:"errmsg"`
		Values overviewData `json:"v"`
	} `json:"d"`
}

type overviewData struct {
	Symbol        symbolAnswer `json:"symbol"`
	TradingDay    *int64       `json:"trading_day"`
	Price         *float64     `json:"lp"`
	Time          *int64       `json:"lp_time"`
	PreviousClose *float64     `json:"prev_close_price"`
	Open          *float64     `json:"open_price"`
	High          *float64     `json:"high_price"`
	Low           *float64     `json:"low_price"`
	Volume        *float64     `json:"volume"`
	High52w       *float64     `json:"price_52_week_high"`
	Low52w        *float64     `json:"price_52_week_low"`
	Day           overviewBars `json:"day"`
	Week          overviewBars `json:"week"`
	FreshUntil    *int64       `json:"fresh_until"`
}

type overviewBars struct {
	Time  column `json:"t"`
	Close column `json:"c"`
}

const unknownSymbol = "unknown_symbol"

func (b overviewBars) bars() ([]bar, error) {
	// Not cut here: what is too old is left out where it is shown.
	out, err := historyAnswer{Status: statusOK, Time: b.Time, Close: b.Close}.bars(oldest, time.Unix(1<<40, 0))
	if err != nil {
		return nil, fmt.Errorf("overview: %w", err)
	}
	return out, nil
}

// overview says of each symbol, in their order, what it is and its newest day.
func (c *client) overview(ctx context.Context, symbols []string) ([]known, []error, error) {
	var a overviewAnswer
	if _, err := c.get(ctx, &a, "overview", url.Values{"symbols": {strings.Join(symbols, ",")}}); err != nil {
		return nil, nil, err
	}
	if a.Status != statusOK {
		return nil, nil, errors.New("overview: the service reports an error")
	}
	if len(a.Entries) != len(symbols) {
		return nil, nil, errors.New("overview: not the symbols that were asked for")
	}
	out, errs := make([]known, len(symbols)), make([]error, len(symbols))
	for n, e := range a.Entries {
		switch {
		case e.Symbol != symbols[n]:
			return nil, nil, errors.New("overview: not the symbols that were asked for")
		case e.Status == statusOK:
			out[n], errs[n] = e.Values.known(e.Symbol)
		case e.Error == unknownSymbol:
			errs[n] = market.ErrMissing
		default:
			errs[n] = errors.New("overview: the service reports an error of the symbol")
		}
	}
	return out, errs, nil
}

func (v overviewData) known(symbol string) (known, error) {
	a, err := v.Symbol.about(symbol)
	if err != nil {
		return known{}, err
	}
	if v.Symbol.Name == "" {
		return known{}, errors.New("overview: a symbol without a name")
	}
	hours, err := v.Week.bars()
	if err != nil {
		return known{}, err
	}
	today, err := v.Day.bars()
	if err != nil {
		return known{}, err
	}
	out := known{about: a, minutes: hours}
	if v.FreshUntil != nil {
		out.fresh = new(time.Unix(*v.FreshUntil, 0).UTC())
	}
	if v.TradingDay == nil {
		return out, nil
	}
	out.today = &day{
		date: time.Unix(*v.TradingDay, 0).UTC(), price: v.Price, bars: today,
		open: v.Open, high: v.High, low: v.Low, volume: v.Volume,
		previousClose: v.PreviousClose, top: v.High52w, base: v.Low52w,
	}
	if v.Time != nil {
		out.today.asOf = new(time.Unix(*v.Time, 0).UTC())
	}
	return out, nil
}

// loadOverview brings every instrument up to date with one request, unless the last
// one is new enough.
func (s *source) loadOverview(ctx context.Context) ([]known, []error) {
	o := s.overview
	out, errs := make([]known, len(s.instruments)), make([]error, len(s.instruments))
	all := func(err error) ([]known, []error) {
		for n := range errs {
			errs[n] = err
		}
		return out, errs
	}
	select {
	case o.busy <- struct{}{}:
		defer func() { <-o.busy }()
	case <-ctx.Done():
		return all(ctx.Err())
	}
	var got []known
	now := s.now()
	if old(now, o.at, s.refresh.Minutes) {
		symbols := make([]string, len(s.instruments))
		for n, i := range s.instruments {
			symbols[n] = i.symbol
		}
		var err error
		if got, o.errs, err = s.client.overview(ctx, symbols); err != nil {
			return all(err)
		}
		o.at = now
	}
	for n, i := range s.instruments {
		out[n], errs[n] = s.take(ctx, i, got, n, o.errs[n])
	}
	return out, errs
}

// take puts what an overview says of an instrument, if there is a new one, in the place
// of what was known.
func (s *source) take(ctx context.Context, i *instrument, got []known, n int, err error) (known, error) {
	select {
	case i.busy <- struct{}{}:
		defer func() { <-i.busy }()
	case <-ctx.Done():
		return known{}, ctx.Err()
	}
	switch {
	case got == nil:
	case err == nil:
		s.setAbout(i, got[n].about)
		i.parts, i.minutesAt = got[n], s.now()
	case errors.Is(err, market.ErrMissing):
		i.parts = known{}
	}
	return s.updated(i, err)
}
