package market

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
)

// ErrMissing says that the source does not have the instrument. Any other
// error of a Source means that the attempt failed.
var ErrMissing = errors.New("the source does not have this instrument")

// Source is where market data comes from. It does not retry and is safe for
// concurrent use. It keeps nothing but parts of its answers, where a service has
// to be spared. Its errors never contain an address, a
// credential or a value it received.
type Source interface {
	Quotes(ctx context.Context) (Quotes, error)
	Lines(ctx context.Context) (Lines, error)
	// Bars gives the whole history. early, unless nil, is told once of its newest days,
	// when they are there before it is known whether that is all.
	Bars(ctx context.Context, id ID, early func(Bars)) (Bars, error)
}

// Decode reads the JSON a source sent. The errors of the JSON package quote what
// they could not read; those of Decode say only where it is.
func Decode(sent []byte, into any, opts ...json.Options) error {
	err := json.Unmarshal(sent, into, opts...)
	if err == nil {
		return nil
	}
	if bad, ok := errors.AsType[*json.SemanticError](err); ok {
		return fmt.Errorf("cannot read the value at %q", bad.JSONPointer)
	}
	return errors.New("not valid JSON")
}

// Setup is what an adapter is built from.
type Setup struct {
	// Options reads the adapter's own options into a struct with yaml tags,
	// and refuses a key the struct does not have and a number that is not more
	// than zero.
	Options func(into any) error
	Getenv  func(name string) string // for options that end in _env
	Dir     string                   // relative paths in the options start here
	Log     *slog.Logger             // for what an adapter handles itself: an error it returns is not logged
}
