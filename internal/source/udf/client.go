package udf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/d0u9/dgs-market/internal/market"
)

// client makes the requests, no more at once and in a second than the service is
// to bear.
type client struct {
	base  *url.URL
	token string // empty for none
	limit int64
	http  *http.Client

	slots chan struct{}
	every time.Duration
	mu    sync.Mutex
	next  time.Time // when the next request may start; guarded by mu
}

func newClient(base *url.URL, token string, o options) *client {
	return &client{
		base: base, token: token, limit: o.MaxResponseBytes,
		slots: make(chan struct{}, o.RequestsAtOnce), every: time.Second / time.Duration(o.RequestsPerSecond),
		http: &http.Client{
			Transport: &http.Transport{MaxIdleConnsPerHost: o.RequestsAtOnce}, // no proxy from the environment
			// Another address must not get the token.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// symbol says what a symbol is. ErrMissing when the service does not know it, which
// each service says in its own way.
func (c *client) symbol(ctx context.Context, symbol string) (*about, error) {
	var a symbolAnswer
	status, err := c.get(ctx, &a, "symbols", url.Values{"symbol": {symbol}})
	if status == http.StatusNotFound || (err == nil && (a.Status == statusError || a.Name == "")) {
		return nil, market.ErrMissing
	}
	if err != nil {
		return nil, err
	}
	return a.about(symbol)
}

// history gives the bars that begin from one time up to but not including another.
func (c *client) history(ctx context.Context, ticker, resolution string, from, to time.Time) ([]bar, error) {
	var a historyAnswer
	_, err := c.get(ctx, &a, "history", url.Values{
		"symbol": {ticker}, "resolution": {resolution},
		"from": {strconv.FormatInt(from.Unix(), 10)}, "to": {strconv.FormatInt(to.Unix(), 10)},
	})
	if err != nil {
		return nil, err
	}
	return a.bars(from, to)
}

// get reads one answer. Its errors contain neither the address nor a value that was
// received. The status is 0 when there was no answer.
func (c *client) get(ctx context.Context, into any, what string, query url.Values) (int, error) {
	if err := c.turn(ctx); err != nil {
		return 0, err
	}
	defer func() { <-c.slots }()
	address := c.base.JoinPath(what)
	address.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return 0, errors.New("the address is not valid")
	}
	// Some services call their JSON plain text, and refuse who takes only JSON.
	req.Header.Set("Accept", "application/json, */*;q=0.1")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	status, body, err := c.send(req)
	switch {
	case ctx.Err() != nil:
		return status, ctx.Err()
	case err != nil:
		return status, fmt.Errorf("%s: %w", what, err)
	case status != http.StatusOK:
		return status, fmt.Errorf("%s: status %d", what, status)
	}
	if err := market.Decode(body, into); err != nil {
		return status, fmt.Errorf("%s: %w", what, err)
	}
	return status, nil
}

func (c *client) send(req *http.Request) (int, []byte, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, errors.New("connection failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.limit+1))
	if err != nil {
		return 0, nil, errors.New("reading the answer failed")
	}
	if int64(len(body)) > c.limit {
		return 0, nil, errors.New("the answer is larger than max_response_bytes")
	}
	return resp.StatusCode, body, nil
}

// turn waits until a request may start. The caller gives the slot back.
func (c *client) turn(ctx context.Context) error {
	select {
	case c.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	c.mu.Lock()
	start := later(c.next, time.Now())
	c.next = start.Add(c.every)
	c.mu.Unlock()
	select {
	case <-time.After(time.Until(start)):
		return nil
	case <-ctx.Done():
		<-c.slots
		return ctx.Err()
	}
}
