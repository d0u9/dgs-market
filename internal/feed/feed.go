// Package feed keeps what pages look at: it loads a topic when somebody
// follows it, refreshes it while they do, and tells them what changed. It
// does not know what a topic is about.
package feed

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// ErrMissing from a Kind's Load says that there is no such thing. Any other
// error means that the attempt failed.
var ErrMissing = errors.New("no such topic")

// ErrFull and ErrClosed are why Follow refuses.
var (
	ErrFull   = errors.New("too many topics")
	ErrClosed = errors.New("the feed is closed")
)

// Content is what a topic holds.
type Content interface {
	// At returns what followers are told at the given time, to be written as
	// JSON, and the later time at which that changes by itself; nil for never.
	At(now time.Time) (view any, next *time.Time)
}

// Kind is a family of topics, named "<kind>" or "<kind>/<key>".
type Kind struct {
	Refresh time.Duration
	Load    Load
}

// Load gets the content of a topic. It may tell early of a part that can be shown
// before the whole is there.
type Load func(ctx context.Context, key string, early func(Content)) (Content, error)

// Options are the limits and times that hold for every topic, and a part of the
// configuration.
type Options struct {
	RetryMin    time.Duration `yaml:"retry_min"` // after a first failure; doubles with each one
	RetryMax    time.Duration `yaml:"retry_max"`
	LoadTimeout time.Duration `yaml:"load_timeout"`
	Linger      time.Duration `yaml:"linger"` // how long a topic stays when nobody follows it
	MaxTopics   int           `yaml:"max_topics"`
	MaxLoads    int           `yaml:"max_loads"` // at once
}

// Check reports what is wrong with the options, by their keys.
func (o *Options) Check(bad func(key, problem string)) {
	if o.RetryMin > o.RetryMax {
		bad("retry_min", "is longer than retry_max")
	}
}

// Feed holds the topics.
type Feed struct {
	opts  Options
	kinds map[string]Kind
	log   *slog.Logger
	loads chan struct{} // one slot for each load at once
	ctx   context.Context
	stop  context.CancelFunc
	wg    sync.WaitGroup

	mu     sync.Mutex
	topics map[string]*topic
}

// New returns a feed of the given kinds. It loads nothing yet.
func New(kinds map[string]Kind, opts Options, log *slog.Logger) *Feed {
	ctx, stop := context.WithCancel(context.Background())
	return &Feed{
		opts: opts, kinds: kinds, log: log, loads: make(chan struct{}, opts.MaxLoads),
		ctx: ctx, stop: stop, topics: map[string]*topic{},
	}
}

// Close stops every load and waits for them. Nobody can follow afterwards.
func (f *Feed) Close() {
	f.mu.Lock()
	f.stop()
	f.mu.Unlock()
	f.wg.Wait()
}

// Follow starts following the named topics. What is already known about them
// is there at once; the rest is announced when it loads.
func (f *Feed) Follow(names []string) (*Follower, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ctx.Err() != nil {
		return nil, ErrClosed
	}
	w := &Follower{feed: f, notify: make(chan struct{}, 1), changed: map[string]State{}}
	for _, name := range names {
		if err := f.join(w, name); err != nil {
			f.leave(w)
			return nil, err
		}
	}
	return w, nil
}

func (f *Feed) join(w *Follower, name string) error {
	kindName, key, _ := strings.Cut(name, "/")
	kind, ok := f.kinds[kindName]
	if !ok {
		w.tell(name, State{Problem: Missing})
		return nil
	}
	t := f.topics[name]
	if t == nil {
		if len(f.topics) >= f.opts.MaxTopics && !f.evict() {
			return ErrFull
		}
		t = f.start(name, key, kind)
	}
	t.followers[w] = true
	w.topics = append(w.topics, t)
	if t.state != (State{}) {
		w.tell(name, t.state)
	}
	select {
	case t.wake <- struct{}{}:
	default:
	}
	return nil
}

// evict drops one topic that nobody follows, and reports whether there was one.
func (f *Feed) evict() bool {
	for _, t := range f.topics {
		if len(t.followers) == 0 {
			f.drop(t)
			return true
		}
	}
	return false
}

func (f *Feed) drop(t *topic) {
	t.stop()
	t.keep(nil)
	delete(f.topics, t.name)
}

func (f *Feed) leave(w *Follower) {
	for _, t := range w.topics {
		delete(t.followers, w)
		if len(t.followers) > 0 || f.topics[t.name] != t {
			continue
		}
		if t.state.Problem == Missing {
			f.drop(t)
			continue
		}
		t.left++
		left := t.left
		time.AfterFunc(f.opts.Linger, func() {
			f.mu.Lock()
			defer f.mu.Unlock()
			if len(t.followers) == 0 && t.left == left && f.topics[t.name] == t {
				f.drop(t)
			}
		})
	}
	w.topics = nil
}

func (f *Feed) start(name, key string, kind Kind) *topic {
	ctx, stop := context.WithCancel(f.ctx)
	t := &topic{
		name: name, key: key, kind: kind, stop: stop,
		wake: make(chan struct{}, 1), followers: map[*Follower]bool{},
	}
	f.topics[name] = t
	f.wg.Go(func() { f.run(ctx, t) })
	return t
}

// run loads t until ctx ends.
func (f *Feed) run(ctx context.Context, t *topic) {
	retry := f.opts.RetryMin
	for {
		loaded, err := f.load(ctx, t)
		if ctx.Err() != nil {
			return
		}
		f.apply(t, loaded, err)
		wait := t.kind.Refresh
		if err == nil || errors.Is(err, ErrMissing) {
			retry = f.opts.RetryMin
		} else {
			wait, retry = retry, min(retry*2, f.opts.RetryMax)
		}
		if !f.sleep(ctx, t, wait) {
			return
		}
	}
}

func (f *Feed) load(ctx context.Context, t *topic) (*reading, error) {
	select {
	case f.loads <- struct{}{}:
		defer func() { <-f.loads }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, f.opts.LoadTimeout)
	defer cancel()
	c, err := t.kind.Load(ctx, t.key, func(part Content) { f.early(t, part) })
	if err != nil {
		return nil, err
	}
	return read(c, time.Now())
}

// early shows a part when there is nothing yet. What is there is not replaced by less.
func (f *Feed) early(t *topic, part Content) {
	r, err := read(part, time.Now())
	if err != nil {
		// Safe to go on: the whole is still to come, and tells if it fails too.
		f.log.Debug("a first part cannot be shown", "topic", t.name, "err", err)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.topics[t.name] == t && t.state.Value == "" {
		f.show(t, r)
	}
}

// sleep waits until the next load is due and somebody follows t. It reports
// false when ctx ends.
func (f *Feed) sleep(ctx context.Context, t *topic, wait time.Duration) bool {
	next := time.NewTimer(wait)
	defer next.Stop()
	for due := false; ; {
		if due && f.followed(t) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-next.C:
			due = true
		case <-t.wake:
		}
	}
}

func (f *Feed) followed(t *topic) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(t.followers) > 0
}

// apply records the outcome of a load and tells the followers.
func (f *Feed) apply(t *topic, r *reading, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.topics[t.name] != t {
		return
	}
	if err != nil && !errors.Is(err, ErrMissing) {
		f.fail(t, err)
		return
	}
	t.failures = 0
	if t.state.Problem == Failed {
		f.log.Info("a topic loads again", "topic", t.name)
	}
	if err != nil {
		t.keep(nil)
		t.set(State{Problem: Missing})
		return
	}
	f.show(t, r)
}

// fail keeps the last value. While there is one, a single failure is not told:
// a source that restarts is no news, and the value says itself when it is old.
func (f *Feed) fail(t *topic, err error) {
	t.failures++
	if t.failures == 1 && t.state.Value != "" {
		f.log.Debug("a refresh failed", "topic", t.name, "err", err)
		return
	}
	if t.state.Problem != Failed {
		f.log.Warn("a topic cannot be loaded", "topic", t.name, "err", err)
	}
	t.set(State{Value: t.state.Value, Version: t.state.Version, Problem: Failed})
}

// show makes r what t says, and arranges the next change that comes with time.
// It does not wait for a load, which may hang just then.
func (f *Feed) show(t *topic, r *reading) {
	t.keep(r)
	problem := None
	if t.failures > 0 {
		problem = t.state.Problem
	}
	t.set(State{Value: r.value, Version: r.version, Problem: problem})
	if r.next == nil {
		return
	}
	t.change = time.AfterFunc(time.Until(*r.next), func() {
		later, err := read(r.content, *r.next)
		f.mu.Lock()
		defer f.mu.Unlock()
		if t.reading != r {
			return
		}
		if err != nil {
			f.log.Warn("a topic cannot be brought up to date", "topic", t.name, "err", err)
			return
		}
		f.show(t, later)
	})
}
