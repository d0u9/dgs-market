// Package syncserver answers pages that use keepsync, as its PROTOCOL.md
// says. It has no identities and takes no requests. It knows topics only by
// their names.
package syncserver

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"

	"github.com/d0u9/dgs-market/internal/feed"
)

// statement is everything a page owns: here, what it follows and the version
// of each copy it holds.
type statement struct {
	Follow   map[string]followed       `json:"follow"`
	Requests map[string]jsontext.Value `json:"requests"`
}

type followed struct {
	Version string `json:"version"` // of the page's copy; "" for none
}

func readStatement(r io.Reader, maxFollow int) (statement, error) {
	var s statement
	if err := json.UnmarshalRead(r, &s); err != nil {
		if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return s, tooLarge
		}
		return s, errors.New("not a statement") // the JSON error quotes the page, and this is logged
	}
	if len(s.Requests) > 0 {
		return s, errors.New("this server takes no requests")
	}
	if len(s.Follow) > maxFollow {
		return s, errors.New("too many things followed")
	}
	return s, nil
}

type message struct {
	BeatMS int64           `json:"beat_ms,omitzero"`
	Facts  map[string]fact `json:"facts,omitempty"`
}

// fact has exactly one of Value, Same and Problem.
type fact struct {
	Version string         `json:"version,omitzero"`
	Value   jsontext.Value `json:"value,omitzero"`
	Same    bool           `json:"same,omitzero"`
	Problem *problem       `json:"problem,omitzero"`
}

type problem struct {
	Kind feed.Problem `json:"kind"`
}

// copies tracks which version of each topic the page holds.
type copies struct {
	stated map[string]followed
	sent   map[string]string // since the statement; "" for none
}

func (c copies) held(name string) string {
	if v, ok := c.sent[name]; ok {
		return v
	}
	return c.stated[name].Version
}

// messages says what changed, in one message or two: a value that comes with
// a problem goes ahead of it, since a fact can say only one thing.
func (c copies) messages(changed map[string]feed.State) []message {
	first, second := map[string]fact{}, map[string]fact{}
	for name, s := range changed {
		facts := first
		if s.Value != "" && (s.Problem == feed.None || c.held(name) != s.Version) {
			first[name] = c.answer(name, s)
			c.sent[name] = s.Version
			facts = second
		}
		if s.Problem != feed.None {
			facts[name] = fact{Problem: &problem{Kind: s.Problem}}
		}
		if s.Problem == feed.Missing {
			c.sent[name] = ""
		}
	}
	if len(second) == 0 {
		return []message{{Facts: first}}
	}
	return []message{{Facts: first}, {Facts: second}}
}

// answer says "same" only for the version the page stated and still holds.
func (c copies) answer(name string, s feed.State) fact {
	if c.held(name) == s.Version && c.stated[name].Version == s.Version {
		return fact{Same: true}
	}
	return fact{Version: s.Version, Value: jsontext.Value(s.Value)}
}
