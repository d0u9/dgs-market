package syncserver

import (
	"encoding/json/v2"
	"errors"
	"log/slog"
	"maps"
	"mime"
	"net"
	"net/http"
	"slices"
	"time"

	"github.com/d0u9/dgs-market/internal/feed"
)

// Options are the limits and times of a stream, and a part of the
// configuration.
type Options struct {
	Heartbeat time.Duration `yaml:"heartbeat"`
	// ExtraBeat is how long after data an extra heartbeat follows, unless more
	// data comes first. Safari before 27.3 can hold back the end of what it
	// received until something else arrives (WebKit bug 322545).
	ExtraBeat         time.Duration `yaml:"extra_beat"`
	MaxStreams        int           `yaml:"max_streams"`
	MaxFollow         int           `yaml:"max_follow"`
	MaxStatementBytes int64         `yaml:"max_statement_bytes"`
}

// Check reports what is wrong with the options, by their keys.
func (o *Options) Check(bad func(key, problem string)) {
	if o.Heartbeat.Milliseconds() <= 0 { // pages are told it in milliseconds
		bad("heartbeat", "must be at least 1ms")
	}
	if o.ExtraBeat <= 0 || o.ExtraBeat >= o.Heartbeat {
		bad("extra_beat", "must be more than 0 and less than heartbeat")
	}
}

type server struct {
	feed         *feed.Feed
	opts         Options
	writeTimeout time.Duration
	log          *slog.Logger
	streams      chan struct{} // one slot for each open stream
}

// New returns the handler of the one address a page posts its statements to.
// writeTimeout is for one message.
func New(f *feed.Feed, opts Options, writeTimeout time.Duration, log *slog.Logger) http.Handler {
	return &server{feed: f, opts: opts, writeTimeout: writeTimeout, log: log, streams: make(chan struct{}, opts.MaxStreams)}
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	select {
	case s.streams <- struct{}{}:
		defer func() { <-s.streams }()
	default:
		s.log.Debug("statement refused", "status", http.StatusServiceUnavailable, "err", errors.New("too many streams"))
		http.Error(w, "too many streams", http.StatusServiceUnavailable)
		return
	}
	st, status, err := s.accept(w, r)
	if err != nil {
		s.log.Debug("statement refused", "status", status, "err", err)
		http.Error(w, http.StatusText(status), status)
		return
	}
	follower, err := s.feed.Follow(slices.Collect(maps.Keys(st.Follow)))
	if err != nil {
		s.log.Debug("cannot follow", "err", err)
		http.Error(w, "try again later", http.StatusServiceUnavailable)
		return
	}
	defer follower.Close()
	if err := s.stream(w, r, st, follower); err != nil {
		s.log.Debug("stream ended", "err", withoutAddress(err))
	}
}

// withoutAddress is what went wrong with a connection. The network's own error
// also names the visitor's address, which is never logged.
func withoutAddress(err error) error {
	if op, ok := errors.AsType[*net.OpError](err); ok {
		return op.Err
	}
	return err
}

func (s *server) accept(w http.ResponseWriter, r *http.Request) (statement, int, error) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		return statement{}, http.StatusMethodNotAllowed, errors.New("not a POST")
	}
	// Another site cannot send this type without asking first, and no answer
	// here would allow it.
	if t, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || t != "application/json" {
		return statement{}, http.StatusUnsupportedMediaType, errors.New("not application/json")
	}
	st, err := readStatement(http.MaxBytesReader(w, r.Body, s.opts.MaxStatementBytes), s.opts.MaxFollow)
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return st, http.StatusRequestEntityTooLarge, errors.New("the statement is too large")
	}
	return st, http.StatusBadRequest, err
}

// stream sends messages until the page leaves or the server stops.
func (s *server) stream(w http.ResponseWriter, r *http.Request, st statement, follower *feed.Follower) error {
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no")
	rc := http.NewResponseController(w)
	// The server's read timeout was for the statement; the stream outlives it.
	if err := rc.SetReadDeadline(time.Time{}); err != nil {
		return err
	}
	held := copies{stated: st.Follow, sent: map[string]string{}}
	pending := held.messages(follower.Take())
	pending[0].BeatMS = s.opts.Heartbeat.Milliseconds()
	beat := time.NewTicker(s.opts.Heartbeat)
	defer beat.Stop()
	var extra <-chan time.Time // nil, so never, until data was sent
	for {
		for _, m := range pending {
			if err := s.send(w, rc, m); err != nil {
				return err
			}
			if len(m.Facts) > 0 {
				extra = time.After(s.opts.ExtraBeat)
			}
		}
		select {
		case <-r.Context().Done():
			return nil
		case <-beat.C:
			pending = []message{{}}
		case <-extra:
			pending = []message{{}}
		case <-follower.Changed():
			pending = nil
			if changed := follower.Take(); len(changed) > 0 {
				pending = held.messages(changed)
			}
		}
	}
}

func (s *server) send(w http.ResponseWriter, rc *http.ResponseController, m message) error {
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := rc.SetWriteDeadline(time.Now().Add(s.writeTimeout)); err != nil {
		return err
	}
	if _, err := w.Write(slices.Concat([]byte("data: "), body, []byte("\n\n"))); err != nil {
		return err
	}
	return rc.Flush()
}
