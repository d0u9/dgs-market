package feed

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"time"
)

// Problem is why a topic's value cannot be relied on.
type Problem string

// The problems. Failed keeps the last value; Missing has none.
const (
	None    Problem = ""
	Missing Problem = "missing"
	Failed  Problem = "failed"
)

// State is what is known about a topic. The zero State means nothing yet.
type State struct {
	// Value is JSON. Empty when there is none.
	Value string
	// Version depends on Value alone, so it is the same after a restart.
	Version string
	Problem Problem
}

type topic struct {
	name, key string
	kind      Kind
	stop      context.CancelFunc
	wake      chan struct{} // somebody follows

	// Guarded by the feed's lock.
	reading   *reading    // what the state's value is from; nil for none
	change    *time.Timer // when time alone changes it; nil for never
	failures  int         // in a row
	state     State
	followers map[*Follower]bool
	left      int // how often the last follower has left
}

// reading is a content as it is at one time.
type reading struct {
	content        Content
	value, version string
	next           *time.Time
}

func read(c Content, now time.Time) (*reading, error) {
	view, next := c.At(now)
	value, err := json.Marshal(view)
	if err != nil {
		return nil, fmt.Errorf("writing it as JSON: %w", err)
	}
	sum := sha256.Sum256(value)
	return &reading{content: c, value: string(value), version: hex.EncodeToString(sum[:8]), next: next}, nil
}

// keep replaces the reading. The timer of the old one is stopped, since it
// would hold on to its content until then. It needs the feed's lock.
func (t *topic) keep(r *reading) {
	if t.change != nil {
		t.change.Stop()
	}
	t.reading, t.change = r, nil
}

// set tells the followers when the state is new. It needs the feed's lock.
func (t *topic) set(s State) {
	if s == t.state {
		return
	}
	t.state = s
	for w := range t.followers {
		w.tell(t.name, s)
	}
}

// Follower follows some topics until it is closed.
type Follower struct {
	feed   *Feed
	notify chan struct{}

	// Guarded by the feed's lock.
	topics  []*topic
	changed map[string]State
}

// Changed receives when Take has something.
func (w *Follower) Changed() <-chan struct{} { return w.notify }

// Take returns the latest state of each topic that changed since the last
// call. States in between are left out.
func (w *Follower) Take() map[string]State {
	w.feed.mu.Lock()
	defer w.feed.mu.Unlock()
	out := w.changed
	w.changed = map[string]State{}
	return out
}

// Close stops following.
func (w *Follower) Close() {
	w.feed.mu.Lock()
	defer w.feed.mu.Unlock()
	w.feed.leave(w)
}

// tell needs the feed's lock.
func (w *Follower) tell(name string, s State) {
	w.changed[name] = s
	select {
	case w.notify <- struct{}{}:
	default:
	}
}
