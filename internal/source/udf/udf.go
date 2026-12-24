// Package udf reads market data from any service that speaks TradingView's UDF
// protocol. It uses only what every such service has: what a symbol is, and its
// bars. A service may have the overview too, an extension of ours that answers for
// many symbols at once.
package udf

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

type options struct {
	BaseURL  string `yaml:"base_url"`
	TokenEnv string `yaml:"token_env"` // optional
	// DaysPerRequest is how much of a long daily history is asked for at once.
	DaysPerRequest    int            `yaml:"days_per_request"`
	RequestsAtOnce    int            `yaml:"requests_at_once"`
	RequestsPerSecond int            `yaml:"requests_per_second"`
	MaxResponseBytes  int64          `yaml:"max_response_bytes"`
	Refresh           refresh        `yaml:"refresh"`
	SymbolPage        string         `yaml:"symbol_page"` // optional; {symbol} stands for the name of the symbol
	Overview          bool           `yaml:"overview"`    // optional; whether the service has it
	Symbols           []symbolOption `yaml:"symbols"`     // in the order to show
}

// refresh is how old each part of the data may be before it is asked for again.
type refresh struct {
	Symbols time.Duration `yaml:"symbols"`
	Minutes time.Duration `yaml:"minutes"`
	Days    time.Duration `yaml:"days"`
}

type symbolOption struct {
	ID     string `yaml:"id"`
	Symbol string `yaml:"symbol"`
}

type source struct {
	client         *client
	refresh        refresh
	daysPerRequest int
	page           string
	instruments    []*instrument
	overview       *overview // nil when the service has none
	now            func() time.Time
	log            *slog.Logger
}

// New reads the options. It makes no request.
func New(setup market.Setup) (market.Source, error) {
	return build(setup, time.Now)
}

func build(setup market.Setup, now func() time.Time) (*source, error) {
	var o options
	if err := setup.Options(&o); err != nil {
		return nil, err
	}
	base, err := url.Parse(o.BaseURL)
	var errs []error
	if err != nil || !slices.Contains([]string{"http", "https"}, base.Scheme) || base.Host == "" {
		errs = append(errs, errors.New("base_url must be an http or https address"))
	}
	token := ""
	if o.TokenEnv != "" {
		if token = setup.Getenv(o.TokenEnv); token == "" {
			errs = append(errs, errors.New("token_env must name a variable that holds the token"))
		}
	}
	s := &source{refresh: o.Refresh, daysPerRequest: o.DaysPerRequest, page: o.SymbolPage, now: now, log: setup.Log}
	// A name such as ^AAA is no part of a host name. Tried here, it cannot spoil every
	// quote later.
	if s.page != "" && (!strings.Contains(s.page, symbolMark) || !market.IsWebPage(symbolPage(s.page, "^"))) {
		errs = append(errs, errors.New("symbol_page must be an https address with "+symbolMark+" after the host"))
	}
	if len(o.Symbols) == 0 {
		errs = append(errs, errors.New("symbols must list at least one"))
	}
	for i, entry := range o.Symbols {
		id, err := market.ParseID(entry.ID)
		switch {
		case err != nil:
			errs = append(errs, fmt.Errorf("symbols %d: %w", i, err))
		case entry.Symbol == "":
			errs = append(errs, fmt.Errorf("symbols %d: symbol is required", i))
		case o.Overview && strings.Contains(entry.Symbol, ","):
			errs = append(errs, fmt.Errorf("symbols %d: with overview, a symbol has no comma", i))
		case s.find(id) != nil:
			errs = append(errs, fmt.Errorf("symbols %d: its id is used twice", i))
		}
		s.instruments = append(s.instruments, &instrument{id: id, symbol: entry.Symbol, busy: make(chan struct{}, 1)})
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	if o.Overview {
		s.overview = &overview{busy: make(chan struct{}, 1)}
	}
	s.client = newClient(base, token, o)
	return s, nil
}

const symbolMark = "{symbol}"

func symbolPage(page, name string) string {
	return strings.ReplaceAll(page, symbolMark, url.PathEscape(name))
}

func (s *source) find(id market.ID) *instrument {
	i := slices.IndexFunc(s.instruments, func(i *instrument) bool { return i.id == id })
	if i < 0 {
		return nil
	}
	return s.instruments[i]
}

func (s *source) Quotes(ctx context.Context) (market.Quotes, error) {
	known, err := s.load(ctx)
	if err != nil {
		return market.Quotes{}, err
	}
	out := make([]market.Quote, len(known))
	for i, k := range known {
		out[i] = k.quote(s.now())
	}
	return market.NewQuotes(out)
}

func (s *source) Lines(ctx context.Context) (market.Lines, error) {
	known, err := s.load(ctx)
	if err != nil {
		return market.Lines{}, err
	}
	out := make([]market.Line, len(known))
	for i, k := range known {
		out[i] = k.line(s.now())
	}
	return market.NewLines(out)
}

// load brings every instrument up to date. One that fails keeps what was known of
// it; when none succeeds, the service fails.
func (s *source) load(ctx context.Context) ([]known, error) {
	load := s.loadEach
	if s.overview != nil {
		load = s.loadOverview
	}
	out, errs := load(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Without one success it is the service that fails, unless it only knows none.
	failed := slices.IndexFunc(errs, func(err error) bool { return err != nil && !errors.Is(err, market.ErrMissing) })
	if failed >= 0 && !slices.Contains(errs, nil) {
		return nil, errs[failed]
	}
	for n, i := range s.instruments {
		s.note(i, errs[n])
	}
	return out, nil
}

func (s *source) loadEach(ctx context.Context) ([]known, []error) {
	out, errs := make([]known, len(s.instruments)), make([]error, len(s.instruments))
	var all sync.WaitGroup
	for n, i := range s.instruments {
		all.Go(func() { out[n], errs[n] = s.update(ctx, i) })
	}
	all.Wait()
	return out, errs
}

// note records when one instrument begins to fail while others work, and when it
// works again. Its last value stays, marked as old.
func (s *source) note(i *instrument, err error) {
	switch was := i.failing.Swap(err != nil); {
	case err != nil && !was:
		s.log.Warn("an instrument cannot be loaded", "instrument", string(i.id), "err", err)
	case err == nil && was:
		s.log.Info("an instrument is loaded again", "instrument", string(i.id))
	}
}

// Bars asks for the history in pieces, backward from now, until one is empty. Each
// piece ends where the last one began, so that a service may give less than asked. The
// first may well be all, so it is told early.
func (s *source) Bars(ctx context.Context, id market.ID, early func(market.Bars)) (market.Bars, error) {
	i := s.find(id)
	if i == nil {
		return market.Bars{}, market.ErrMissing
	}
	about, err := s.about(ctx, i)
	if err != nil {
		return market.Bars{}, err
	}
	now := s.now()
	var pieces [][]bar
	for to := now; to.After(oldest); {
		from := later(to.AddDate(0, 0, -s.daysPerRequest), oldest)
		piece, err := s.client.history(ctx, about.ticker, about.daily, from, to)
		if err != nil {
			return market.Bars{}, err
		}
		if len(piece) == 0 {
			break
		}
		pieces = append(pieces, piece)
		to = piece[0].at
		if early != nil && len(pieces) == 1 {
			part, err := about.finished(piece, now)
			if err != nil {
				return market.Bars{}, err
			}
			early(part)
		}
	}
	slices.Reverse(pieces)
	return about.finished(slices.Concat(pieces...), now)
}

// finished is the days that are over.
func (a *about) finished(days []bar, now time.Time) (market.Bars, error) {
	var out []market.Bar
	for _, b := range days {
		if day := a.dayOfDaily(b); a.over(day, now) {
			out = append(out, market.Bar{
				Day: day.Format(time.DateOnly), Open: b.open, High: b.high, Low: b.low, Close: b.close, Volume: b.volume,
			})
		}
	}
	return market.NewBars(out, nil)
}

// oldest is before any exchange's prices that a service would have by day.
var oldest = time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC)

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
