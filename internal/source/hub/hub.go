// Package hub reads market data from the data hub: its published answers for
// what is so now, and its query for one instrument's history.
package hub

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/d0u9/dgs-market/internal/market"
)

// The hub's channels.
const (
	quoteChannel = "quote"
	dayChannel   = "trading-day"
	hourChannel  = "price-1h"
	dailyChannel = "price-1d"
)

type options struct {
	BaseURL          string `yaml:"base_url"`
	TokenEnv         string `yaml:"token_env"`
	MaxResponseBytes int64  `yaml:"max_response_bytes"`
	SymbolPage       string `yaml:"symbol_page"` // optional; {symbol} stands for the symbol
}

type source struct {
	base   *url.URL
	token  string
	limit  int64
	page   string
	client *http.Client
}

// New reads the options. It makes no request.
func New(setup market.Setup) (market.Source, error) {
	var o options
	if err := setup.Options(&o); err != nil {
		return nil, err
	}
	base, err := url.Parse(o.BaseURL)
	var errs []error
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" {
		errs = append(errs, errors.New("base_url must be an http or https address"))
	}
	// A symbol such as ^AAA is no part of a host name. Tried here, it cannot spoil
	// every quote later.
	if o.SymbolPage != "" && (!strings.Contains(o.SymbolPage, symbolMark) || !market.IsWebPage(symbolPage(o.SymbolPage, "^"))) {
		errs = append(errs, errors.New("symbol_page must be an https address with "+symbolMark+" after the host"))
	}
	token := ""
	if o.TokenEnv != "" {
		token = setup.Getenv(o.TokenEnv)
	}
	if token == "" {
		errs = append(errs, errors.New("token_env must name a variable that holds the token"))
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return &source{base: base, token: token, limit: o.MaxResponseBytes, page: o.SymbolPage, client: &http.Client{
		Transport: &http.Transport{}, // no proxy from the environment
		// The hub does not redirect, and another address must not get the token.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (s *source) Quotes(ctx context.Context) (market.Quotes, error) {
	a, err := published[quoteItem](ctx, s, quoteChannel)
	if err != nil {
		return market.Quotes{}, err
	}
	return quotes(a, s.link)
}

const symbolMark = "{symbol}"

// link is the page about a symbol where the hub gets its data, or nil.
func (s *source) link(symbol string) *string {
	if s.page == "" {
		return nil
	}
	return new(symbolPage(s.page, symbol))
}

func symbolPage(page, symbol string) string {
	return strings.ReplaceAll(page, symbolMark, url.PathEscape(symbol))
}

func (s *source) Lines(ctx context.Context) (market.Lines, error) {
	days, err := published[dayItem](ctx, s, dayChannel)
	if err != nil {
		return market.Lines{}, err
	}
	hours, err := published[seriesItem](ctx, s, hourChannel)
	if err != nil {
		return market.Lines{}, err
	}
	return lines(days, hours)
}

func (s *source) Bars(ctx context.Context, id market.ID, _ func(market.Bars)) (market.Bars, error) {
	var answers map[string]answer[dailyItem]
	err := s.get(ctx, &answers, "query", url.Values{"channel": {dailyChannel}, "in": {"all"}, "subject": {string(id)}})
	if err != nil {
		return market.Bars{}, err
	}
	a, err := answers[dailyChannel].checked(dailyChannel)
	if err != nil {
		return market.Bars{}, err
	}
	return bars(a, id)
}

// published returns the newest answer of a channel.
func published[I any](ctx context.Context, s *source, channel string) (answer[I], error) {
	var a answer[I]
	if err := s.get(ctx, &a, channel, nil); err != nil {
		return a, err
	}
	return a.checked(channel)
}

// get reads one answer. Its errors contain neither the address nor a value
// that was received.
func (s *source) get(ctx context.Context, into any, path string, query url.Values) error {
	address := s.base.JoinPath(path)
	address.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return errors.New("the address is not valid")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, err := s.client.Do(req)
	if err != nil {
		return unreachable(ctx, path+": connection failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, s.limit+1))
	switch {
	case err != nil:
		return unreachable(ctx, path+": reading the answer failed")
	case int64(len(body)) > s.limit:
		return fmt.Errorf("%s: the answer is larger than max_response_bytes", path)
	case resp.StatusCode == http.StatusBadRequest && aboutSubject(body):
		return market.ErrMissing
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("%s: status %d", path, resp.StatusCode)
	}
	if err := market.Decode(body, into); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// aboutSubject reports whether a refused query names an object the hub does not
// have. The hub starts such an error with the parameter's name.
func aboutSubject(body []byte) bool {
	var refusal struct {
		Error string `json:"error"`
	}
	return json.Unmarshal(body, &refusal) == nil && strings.HasPrefix(refusal.Error, "subject:")
}

func unreachable(ctx context.Context, what string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.New(what)
}
