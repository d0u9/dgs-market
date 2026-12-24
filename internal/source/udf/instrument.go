package udf

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// instrument keeps the parts that were asked for, so that each is asked for again
// only when it is too old.
type instrument struct {
	id     market.ID
	symbol string

	busy  chan struct{} // held while the rest is read or changed
	parts known
	// When each part was asked for, and for minutes also when it was all of them.
	aboutAt, minutesAt, allMinutesAt, daysAt time.Time
	daysFor                                  time.Time // the trading day the daily bars were asked for on

	failing atomic.Bool // whether the last load failed
}

// known is what is known of an instrument at one time.
type known struct {
	id      market.ID
	symbol  string
	about   *about     // nil when the service does not know it, or has not said yet
	minutes []bar      // of five minutes each, for a week and a little
	days    []bar      // for a year and a little
	today   *day       // of an overview, which has worked it out; minutes are then by the hour
	fresh   *time.Time // until when the service calls its prices new; nil when it does not say
	until   *time.Time // the same as we tell it: earlier when we cannot ask
	page    string     // the option symbol_page
}

const (
	week        = 7 * 24 * time.Hour
	minuteSpan  = 5 * time.Minute
	keptMinutes = 8 * 24 * time.Hour // seven days for the line, and one more
	yearDays    = 52 * 7
	keptDays    = yearDays + 14 // and some, so that the previous close is there after holidays
)

// update asks for the parts that are too old. With an error it still gives what is
// known, marked as old.
func (s *source) update(ctx context.Context, i *instrument) (known, error) {
	select {
	case i.busy <- struct{}{}:
		defer func() { <-i.busy }()
	case <-ctx.Done():
		return known{}, ctx.Err()
	}
	return s.updated(i, s.refreshParts(ctx, i))
}

// updated gives what is known after a try that ended in err. The caller holds busy.
func (s *source) updated(i *instrument, err error) (known, error) {
	i.parts.id, i.parts.symbol, i.parts.page = i.id, i.symbol, s.page
	i.parts.until = i.parts.fresh
	switch {
	case errors.Is(err, market.ErrMissing):
		return i.parts, err // listed, without a price
	case err != nil && !i.minutesAt.IsZero():
		if until := i.minutesAt.Add(s.refresh.Minutes); i.parts.until == nil || until.Before(*i.parts.until) {
			i.parts.until = &until
		}
	}
	return i.parts, err
}

func (s *source) refreshParts(ctx context.Context, i *instrument) error {
	if err := s.refreshAbout(ctx, i); err != nil {
		return err
	}
	now, a := s.now(), i.parts.about
	if old(now, i.minutesAt, s.refresh.Minutes) {
		if err := s.refreshMinutes(ctx, i, now); err != nil {
			return err
		}
	}
	today := a.hours.dayOf(now, a.zone)
	if n := len(i.parts.minutes); n > 0 {
		today = a.hours.dayOf(i.parts.minutes[n-1].at, a.zone)
	}
	if !old(now, i.daysAt, s.refresh.Days) && today.Equal(i.daysFor) {
		return nil
	}
	days, err := s.client.history(ctx, a.ticker, a.daily, now.AddDate(0, 0, -keptDays), now)
	if err != nil {
		return err
	}
	i.parts.days, i.daysAt, i.daysFor = days, now, today
	return nil
}

// refreshMinutes asks only from the newest bar on, which may have been in progress,
// but for all of them as often as for the days: prices may have been corrected.
func (s *source) refreshMinutes(ctx context.Context, i *instrument, now time.Time) error {
	a, kept := i.parts.about, i.parts.minutes
	if a.minutes == "" {
		i.minutesAt = now
		return nil
	}
	from := now.Add(-keptMinutes)
	all := len(kept) == 0 || old(now, i.allMinutesAt, s.refresh.Days)
	if !all {
		from = kept[len(kept)-1].at
	}
	got, err := s.client.history(ctx, a.ticker, a.minutes, from, now)
	if err != nil {
		return err
	}
	if all {
		kept, i.allMinutesAt = nil, now
	} else {
		kept = slices.DeleteFunc(slices.Clone(kept), func(b bar) bool {
			return b.at.Before(now.Add(-keptMinutes)) || (len(got) > 0 && !b.at.Before(got[0].at))
		})
	}
	i.parts.minutes, i.minutesAt = append(kept, got...), now
	return nil
}

func (s *source) refreshAbout(ctx context.Context, i *instrument) error {
	if i.parts.about != nil && !old(s.now(), i.aboutAt, s.refresh.Symbols) {
		return nil
	}
	a, err := s.client.symbol(ctx, i.symbol)
	if errors.Is(err, market.ErrMissing) {
		i.parts = known{}
	}
	if err != nil {
		return err
	}
	s.setAbout(i, a)
	return nil
}

func (s *source) setAbout(i *instrument, a *about) {
	if a.hours == nil && (i.parts.about == nil || i.parts.about.hours != nil) {
		s.log.Warn("the hours of an instrument cannot be read", "instrument", string(i.id))
	}
	i.parts.about, i.aboutAt = a, s.now()
}

func old(now, at time.Time, after time.Duration) bool { return at.IsZero() || now.Sub(at) >= after }

// about says what the instrument is, for a caller that needs none of its prices.
func (s *source) about(ctx context.Context, i *instrument) (*about, error) {
	select {
	case i.busy <- struct{}{}:
		defer func() { <-i.busy }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := s.refreshAbout(ctx, i); err != nil {
		return nil, err
	}
	return i.parts.about, nil
}
