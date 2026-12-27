package syncserver

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/d0u9/dgs-market/internal/feed"
)

type page struct {
	t      *testing.T
	lines  *bufio.Scanner
	status int
}

func (p page) next() string {
	p.t.Helper()
	for p.lines.Scan() {
		if m, ok := strings.CutPrefix(p.lines.Text(), "data: "); ok {
			return m
		}
	}
	p.t.Fatalf("the stream ended: %v", p.lines.Err())
	return ""
}

func (p page) expect(want string) {
	p.t.Helper()
	if got := p.next(); got != want {
		p.t.Errorf("got  %s\nwant %s", got, want)
	}
}

// fixed is content that time does not change.
type fixed struct{ data any }

func (f fixed) At(time.Time) (any, *time.Time) { return f.data, nil }

// harness is a server whose one topic, x, is set by the test.
type harness struct {
	mu   sync.Mutex
	data any
	err  error
	srv  *httptest.Server
}

func (h *harness) set(data any, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.data, h.err = data, err
}

var testOptions = Options{
	Heartbeat: time.Hour, ExtraBeat: time.Hour, MaxStreams: 2, MaxFollow: 3, MaxStatementBytes: 500,
}

func serve(t *testing.T, opts Options) *harness {
	h := &harness{data: 1}
	f := feed.New(map[string]feed.Kind{"x": {Refresh: time.Millisecond, Load: func(context.Context, string, func(feed.Content)) (feed.Content, error) {
		h.mu.Lock()
		defer h.mu.Unlock()
		return fixed{h.data}, h.err
	}}}, feed.Options{RetryMin: time.Millisecond, RetryMax: time.Millisecond, LoadTimeout: time.Second,
		Linger: time.Hour, MaxTopics: 9, MaxLoads: 1}, slog.New(slog.DiscardHandler))
	h.srv = httptest.NewUnstartedServer(New(f, opts, time.Second, slog.New(slog.DiscardHandler)))
	h.srv.Config.ReadTimeout = 50 * time.Millisecond
	h.srv.Start()
	t.Cleanup(func() { h.srv.CloseClientConnections(); h.srv.Close(); f.Close() })
	return h
}

func (h *harness) post(t *testing.T, contentType, body string) page {
	t.Helper()
	// A message that never comes fails the test, and does not hang it.
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.srv.URL, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return page{t: t, lines: bufio.NewScanner(resp.Body), status: resp.StatusCode}
}

func (h *harness) state(t *testing.T, body string) page {
	t.Helper()
	p := h.post(t, "application/json", body)
	if p.status != http.StatusOK {
		t.Fatalf("status %d", p.status)
	}
	return p
}

func TestStream(t *testing.T) {
	h := serve(t, testOptions)
	p := func() page {
		// x loads only after the first message, which would hold it otherwise.
		h.mu.Lock()
		defer h.mu.Unlock()
		p := h.state(t, `{"follow":{"x":{},"other":{"version":"1"}}}`)
		p.expect(`{"beat_ms":3600000,"facts":{"other":{"problem":{"kind":"missing"}}}}`)
		return p
	}()
	one := p.next()
	version := between(t, one, `"version":"`, `"`)
	if want := `{"facts":{"x":{"version":"` + version + `","value":1}}}`; one != want {
		t.Errorf("got  %s\nwant %s", one, want)
	}
	time.Sleep(80 * time.Millisecond) // past the server's read timeout
	h.set(nil, errors.New("down"))
	p.expect(`{"facts":{"x":{"problem":{"kind":"failed"}}}}`)
	h.set(1, nil)
	p.expect(one) // the page trusts it again only when it is answered for

	again := h.state(t, `{"follow":{"x":{"version":"`+version+`"}}}`)
	again.expect(`{"beat_ms":3600000,"facts":{"x":{"same":true}}}`)
	h.set(2, nil)
	if m := again.next(); !strings.Contains(m, `"value":2`) {
		t.Errorf("got %s", m)
	}
}

func between(t *testing.T, s, from, to string) string {
	t.Helper()
	_, rest, _ := strings.Cut(s, from)
	out, _, ok := strings.Cut(rest, to)
	if !ok {
		t.Fatalf("no %s in %s", from, s)
	}
	return out
}

// A page without a copy gets the last value, then the problem.
func TestFailedWithValue(t *testing.T) {
	c := copies{stated: map[string]followed{"x": {}}, sent: map[string]string{}}
	failed := map[string]feed.State{"x": {Value: "1", Version: "a", Problem: feed.Failed}}
	got := c.messages(failed)
	if len(got) != 2 || string(got[0].Facts["x"].Value) != "1" || got[1].Facts["x"].Problem.Kind != feed.Failed {
		t.Errorf("got %+v", got)
	}
	if got := c.messages(failed); len(got) != 1 || got[0].Facts["x"].Problem == nil {
		t.Errorf("the value was sent twice: %+v", got)
	}
}

// After "missing" the page's copy is empty, so "same" would be wrong.
func TestValueAfterMissing(t *testing.T) {
	c := copies{stated: map[string]followed{"x": {Version: "a"}}, sent: map[string]string{}}
	c.messages(map[string]feed.State{"x": {Problem: feed.Missing}})
	if f := c.messages(map[string]feed.State{"x": {Value: "1", Version: "a"}})[0].Facts["x"]; f.Same || f.Value == nil {
		t.Errorf("got %+v", f)
	}
}

func TestExtraBeat(t *testing.T) {
	opts := testOptions
	opts.Heartbeat, opts.ExtraBeat = 2*time.Second, 50*time.Millisecond
	h := serve(t, opts)
	start := time.Now()
	p := h.state(t, `{"follow":{"x":{}}}`)
	facts := func(value string) {
		t.Helper()
		for {
			if m := p.next(); strings.Contains(m, value) {
				return
			} else if strings.Contains(m, `"facts"`) {
				t.Fatalf("got %s, want %s", m, value)
			}
		}
	}
	facts(`"value":1`)
	p.expect(`{}`)
	// One is enough: the next message is the next data.
	time.Sleep(4 * opts.ExtraBeat)
	h.set(2, nil)
	if m := p.next(); !strings.Contains(m, `"value":2`) {
		t.Errorf("got %s", m)
	}
	p.expect(`{}`)
	if waited := time.Since(start); waited >= opts.Heartbeat {
		t.Errorf("only the heartbeat came, after %v", waited)
	}
}

func TestExtraBeatOnlyAfterData(t *testing.T) {
	opts := testOptions
	opts.Heartbeat, opts.ExtraBeat = 200*time.Millisecond, 10*time.Millisecond
	p := serve(t, opts).state(t, `{}`)
	p.expect(`{"beat_ms":200}`)
	start := time.Now()
	p.expect(`{}`)
	if waited := time.Since(start); waited < opts.Heartbeat/2 {
		t.Errorf("a heartbeat after %v, without data", waited)
	}
}

func TestHeartbeat(t *testing.T) {
	opts := testOptions
	opts.Heartbeat = 5 * time.Millisecond
	p := serve(t, opts).state(t, `{}`)
	p.expect(`{"beat_ms":5}`)
	p.expect(`{}`)
	p.expect(`{}`)
}

func TestRefusals(t *testing.T) {
	h := serve(t, testOptions)
	sample, err := os.ReadFile("testdata/statement.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		contentType, body string
		want              int
	}{
		"form":             {"text/plain", `{}`, http.StatusUnsupportedMediaType},
		"not JSON":         {"application/json", `{`, http.StatusBadRequest},
		"requests":         {"application/json", string(sample), http.StatusBadRequest},
		"follows too much": {"application/json", `{"follow":{"a":{},"b":{},"c":{},"d":{}}}`, http.StatusBadRequest},
		"too large":        {"application/json", `{"who":"` + strings.Repeat("a", 500) + `"}`, http.StatusRequestEntityTooLarge},
	} {
		if got := h.post(t, c.contentType, c.body).status; got != c.want {
			t.Errorf("%s: status %d, want %d", name, got, c.want)
		}
	}
	resp, err := http.Get(h.srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET: status %d", resp.StatusCode)
	}
}

// Unknown fields are ignored, and the sample's follow part is understood.
func TestSampleStatement(t *testing.T) {
	sample, err := os.ReadFile("testdata/statement.json")
	if err != nil {
		t.Fatal(err)
	}
	withoutRequests := strings.Replace(string(sample), `"requests"`, `"unknown"`, 1)
	st, err := readStatement(strings.NewReader(withoutRequests), 2)
	if err != nil || len(st.Follow) != 2 || st.Follow["orders/42"].Version != "7" {
		t.Errorf("got %+v, %v", st, err)
	}
}

func TestMaxStreams(t *testing.T) {
	h := serve(t, testOptions)
	h.state(t, `{}`).next()
	h.state(t, `{}`).next()
	if got := h.post(t, "application/json", `{}`).status; got != http.StatusServiceUnavailable {
		t.Errorf("status %d", got)
	}
}

// TestRefusalsAreLogged: at Debug, and without what the page sent.
func TestRefusalsAreLogged(t *testing.T) {
	const private = "hunter2"
	for name, c := range map[string]struct {
		streams int
		body    string
		want    string
	}{
		"twice the same name": {1, `{"follow":{"` + private + `":{},"` + private + `":{}}}`, "status=400"},
		"no stream left":      {0, `{}`, "status=503"},
	} {
		var logs bytes.Buffer
		log := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.body))
		r.Header.Set("Content-Type", "application/json")
		opts := testOptions
		opts.MaxStreams = c.streams
		New(nil, opts, time.Second, log).ServeHTTP(httptest.NewRecorder(), r)
		if got := logs.String(); !strings.Contains(got, "level=DEBUG") || !strings.Contains(got, c.want) || strings.Contains(got, private) {
			t.Errorf("%s: logged %q", name, got)
		}
	}
}

func TestWithoutAddress(t *testing.T) {
	down, visitor := errors.New("broken pipe"), &net.TCPAddr{IP: net.IPv6loopback, Port: 4000}
	if got := withoutAddress(&net.OpError{Op: "write", Net: "tcp", Addr: visitor, Err: down}); got != down {
		t.Errorf("got %v", got)
	}
	if got := withoutAddress(down); got != down {
		t.Errorf("got %v", got)
	}
}
