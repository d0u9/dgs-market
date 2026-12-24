package feed

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// counter is a content that counts up at given times.
type counter struct {
	from int
	at   []time.Time
}

func (c counter) At(now time.Time) (any, *time.Time) {
	n := c.from
	for _, t := range c.at {
		if now.Before(t) {
			return n, &t
		}
		n++
	}
	return n, nil
}

// origin is a fake far side. Tests change it through set, and count
// the loads after synctest.Wait.
type origin struct {
	mu      sync.Mutex
	data    int
	err     error
	changes []time.Time // the content counts one up at each of these
	delay   time.Duration
	part    int           // told early,
	rest    time.Duration // this long before the whole; 0 for not at all
	calls   int
	running int
	most    int
}

func (o *origin) set(change func()) {
	o.mu.Lock()
	defer o.mu.Unlock()
	change()
}

func (o *origin) count() (calls int) {
	o.set(func() { calls = o.calls })
	return calls
}

func (o *origin) load(ctx context.Context, key string, early func(Content)) (Content, error) {
	o.set(func() { o.calls++; o.running++; o.most = max(o.most, o.running) })
	defer o.set(func() { o.running-- })
	var delay time.Duration
	o.set(func() { delay = o.delay })
	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if key == "nope" {
		return nil, ErrMissing
	}
	var rest time.Duration
	o.set(func() {
		if rest = o.rest; rest > 0 {
			early(counter{from: o.part})
		}
	})
	time.Sleep(rest)
	o.mu.Lock()
	defer o.mu.Unlock()
	return counter{o.data, o.changes}, o.err
}

var testOptions = Options{
	RetryMin: time.Second, RetryMax: 4 * time.Second, LoadTimeout: 10 * time.Second,
	Linger: 30 * time.Second, MaxTopics: 3, MaxLoads: 1,
}

const refresh = time.Minute

// in runs a test in a bubble with its own clock.
func in(t *testing.T, o *origin, log *slog.Logger, test func(*testing.T, *Feed)) {
	synctest.Test(t, func(t *testing.T) {
		if log == nil {
			log = slog.New(slog.DiscardHandler)
		}
		f := New(map[string]Kind{"x": {Refresh: refresh, Load: o.load}}, testOptions, log)
		defer f.Close()
		test(t, f)
	})
}

func follow(t *testing.T, f *Feed, names ...string) *Follower {
	t.Helper()
	w, err := f.Follow(names)
	if err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	return w
}

func after(d time.Duration) {
	time.Sleep(d)
	synctest.Wait()
}

func expect(t *testing.T, w *Follower, value string, problem Problem) {
	t.Helper()
	got, ok := w.Take()["x"]
	if !ok || got.Value != value || got.Problem != problem {
		t.Errorf("got %+v (%v), want %s %q", got, ok, value, problem)
	}
}

func expectCalls(t *testing.T, o *origin, want int) {
	t.Helper()
	if got := o.count(); got != want {
		t.Errorf("%d loads, want %d", got, want)
	}
}

const one, two = "1", "2"

func TestLoadsOnlyWhileFollowed(t *testing.T) {
	o := &origin{data: 1}
	in(t, o, nil, func(t *testing.T, f *Feed) {
		after(time.Hour)
		expectCalls(t, o, 0)
		w := follow(t, f, "x")
		expect(t, w, one, None)
		second := follow(t, f, "x")
		expect(t, second, one, None)
		expectCalls(t, o, 1)
		second.Close()

		after(refresh)
		expectCalls(t, o, 2)
		if got := w.Take(); len(got) != 0 {
			t.Errorf("unchanged content was announced: %v", got)
		}
		o.set(func() { o.data = 2 })
		after(refresh)
		expect(t, w, two, None)

		w.Close()
		after(time.Hour)
		expectCalls(t, o, 3)
	})
}

func TestLinger(t *testing.T) {
	o := &origin{data: 1}
	in(t, o, nil, func(t *testing.T, f *Feed) {
		follow(t, f, "x").Close()
		after(testOptions.Linger - time.Second)
		w := follow(t, f, "x") // within the time: no load
		expect(t, w, one, None)
		expectCalls(t, o, 1)
		after(2 * time.Second) // the first leaving's timer must not count now
		w.Close()
		after(testOptions.Linger - time.Second)
		w = follow(t, f, "x") // due by now: the old value at once, then a load
		expect(t, w, one, None)
		expectCalls(t, o, 2)
		w.Close()
		after(testOptions.Linger)
		if len(f.topics) != 0 {
			t.Error("the topic stayed")
		}
	})
}

func TestFailure(t *testing.T) {
	var log bytes.Buffer
	o := &origin{data: 1}
	in(t, o, slog.New(slog.NewTextHandler(&log, nil)), func(t *testing.T, f *Feed) {
		w := follow(t, f, "x")
		expect(t, w, one, None)
		o.set(func() { o.err = errors.New("down") })
		after(refresh)
		expectCalls(t, o, 2)
		if len(w.Take()) != 0 {
			t.Error("a single failure was told")
		}
		for i, wait := range []time.Duration{1, 2, 4, 4} { // seconds, up to RetryMax
			after(wait*time.Second - time.Millisecond)
			expectCalls(t, o, 2+i)
			after(time.Millisecond)
			expectCalls(t, o, 3+i)
			if i == 0 {
				expect(t, w, one, Failed)
			}
		}
		o.set(func() { o.err = nil })
		after(4 * time.Second)
		expect(t, w, one, None)
		if s := log.String(); strings.Count(s, "level=WARN") != 1 || strings.Count(s, "level=INFO") != 1 {
			t.Errorf("one warning and one recovery expected:\n%s", s)
		}
		o.set(func() { o.err = errors.New("down") })
		after(refresh)
		calls := o.count()
		if len(w.Take()) != 0 {
			t.Error("failures are counted from the last success")
		}
		after(time.Second) // the delay starts over after a success
		expectCalls(t, o, calls+1)
		expect(t, w, one, Failed)
	})
}

// Without a value there is nothing to show meanwhile.
func TestFirstFailure(t *testing.T) {
	in(t, &origin{err: errors.New("down")}, nil, func(t *testing.T, f *Feed) {
		expect(t, follow(t, f, "x"), "", Failed)
	})
}

func TestLoadTimeout(t *testing.T) {
	in(t, &origin{delay: time.Hour}, nil, func(t *testing.T, f *Feed) {
		w := follow(t, f, "x")
		if len(w.Take()) != 0 {
			t.Error("something was announced before the load ended")
		}
		after(testOptions.LoadTimeout)
		expect(t, w, "", Failed)
	})
}

// Time alone changes a value, without a load and more than once.
func TestChangeWithTime(t *testing.T) {
	o := &origin{data: 1}
	in(t, o, nil, func(t *testing.T, f *Feed) {
		o.set(func() { o.changes = []time.Time{time.Now().Add(20 * time.Second), time.Now().Add(40 * time.Second)} })
		w := follow(t, f, "x")
		before := w.Take()["x"].Version
		after(20*time.Second - time.Millisecond)
		if len(w.Take()) != 0 {
			t.Error("changed too early")
		}
		after(time.Millisecond)
		got := w.Take()["x"]
		if got.Value != two || got.Version == before {
			t.Errorf("got %+v", got)
		}
		after(20 * time.Second)
		expect(t, w, "3", None)
		expectCalls(t, o, 1)
	})
}

// A load that hangs, or fails, does not stop it.
func TestChangeWhileLoading(t *testing.T) {
	o := &origin{data: 1}
	in(t, o, nil, func(t *testing.T, f *Feed) {
		o.set(func() {
			o.changes = []time.Time{time.Now().Add(refresh + time.Second), time.Now().Add(refresh + 30*time.Second)}
		})
		w := follow(t, f, "x")
		w.Take()
		o.set(func() { o.delay = time.Hour })
		after(refresh + time.Second)
		expect(t, w, two, None)
		after(testOptions.LoadTimeout + 10*time.Second) // the second attempt times out too
		expect(t, w, two, Failed)
		after(9 * time.Second)
		expect(t, w, "3", Failed)
	})
}

// A replaced content must not come back, nor stay in memory for its timer.
func TestChangeOfReplacedContent(t *testing.T) {
	o := &origin{data: 1}
	in(t, o, nil, func(t *testing.T, f *Feed) {
		o.set(func() { o.changes = []time.Time{time.Now().Add(2 * refresh)} })
		w := follow(t, f, "x")
		f.mu.Lock()
		timer := f.topics["x"].change
		f.mu.Unlock()
		o.set(func() { o.data, o.changes = 7, nil })
		after(refresh)
		if timer.Stop() {
			t.Error("the old timer still ran")
		}
		w.Take()
		after(2 * refresh)
		if got := w.Take(); len(got) != 0 {
			t.Errorf("got %v", got)
		}
	})
}

func TestMissing(t *testing.T) {
	in(t, &origin{}, nil, func(t *testing.T, f *Feed) {
		w := follow(t, f, "x/nope", "unknown/kind")
		got := w.Take()
		for _, name := range []string{"x/nope", "unknown/kind"} {
			if got[name] != (State{Problem: Missing}) {
				t.Errorf("%s: %+v", name, got[name])
			}
		}
		w.Close()
		if len(f.topics) != 0 {
			t.Error("a missing topic must not take up a place")
		}
	})
}

func TestLimits(t *testing.T) {
	o := &origin{data: 1, delay: time.Second}
	in(t, o, nil, func(t *testing.T, f *Feed) {
		w := follow(t, f, "x/1", "x/2", "x/3")
		after(3 * time.Second)
		if len(w.Take()) != 3 || o.most != 1 {
			t.Errorf("%d loads at once", o.most)
		}
		if _, err := f.Follow([]string{"x/1", "x/4"}); !errors.Is(err, ErrFull) {
			t.Errorf("got %v", err)
		}
		w.Close()
		follow(t, f, "x/4") // takes the place of one that nobody follows
		if len(f.topics) != testOptions.MaxTopics {
			t.Errorf("%d topics", len(f.topics))
		}
		if n := len(f.topics["x/4"].followers); n != 1 {
			t.Errorf("%d followers", n)
		}
	})
}

func TestClose(t *testing.T) {
	in(t, &origin{delay: time.Second}, nil, func(t *testing.T, f *Feed) {
		follow(t, f, "x")
		f.Close()
		if _, err := f.Follow(nil); !errors.Is(err, ErrClosed) {
			t.Errorf("got %v", err)
		}
	})
}

func TestSomethingFirst(t *testing.T) {
	o := &origin{data: 2, part: 1, rest: time.Second}
	in(t, o, nil, func(t *testing.T, f *Feed) {
		w := follow(t, f, "x")
		expect(t, w, one, None)
		after(time.Second)
		expect(t, w, two, None)
		expectCalls(t, o, 1)
		// A value is not replaced by a part of the next one.
		after(refresh + time.Second)
		expectCalls(t, o, 2)
		if got := w.Take(); len(got) != 0 {
			t.Errorf("a refresh told %v", got)
		}
	})
}

// The rest fails: the part stays, and it is tried again as after any failure.
func TestRestFails(t *testing.T) {
	o := &origin{data: 2, part: 1, rest: time.Second, err: errors.New("down")}
	in(t, o, nil, func(t *testing.T, f *Feed) {
		w := follow(t, f, "x")
		expect(t, w, one, None)
		after(time.Second)
		if len(w.Take()) != 0 {
			t.Error("a single failure was told")
		}
		o.set(func() { o.err = nil })
		after(testOptions.RetryMin + time.Second)
		expect(t, w, two, None)
		expectCalls(t, o, 2)
	})
}
