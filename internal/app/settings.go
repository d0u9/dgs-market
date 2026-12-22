package app

import (
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/d0u9/dgs-market/internal/config"
	"github.com/d0u9/dgs-market/internal/feed"
	"github.com/d0u9/dgs-market/internal/httpserver"
	"github.com/d0u9/dgs-market/internal/syncserver"
)

// settings is the configuration file. Each module declares its own section.
type settings struct {
	server httpserver.Options
	log    logOptions
	source sourceOptions
	feed   feedOptions
	sync   syncserver.Options
}

func loadSettings(path string) (settings, error) {
	var s settings
	err := config.Load(path, map[string]any{
		"server": &s.server, "log": &s.log, "source": &s.source, "feed": &s.feed, "sync": &s.sync,
	})
	return s, err
}

// sourceOptions names the adapter. Its options are the adapter's own.
type sourceOptions struct {
	Kind    string     `yaml:"kind"`
	Options config.Raw `yaml:"options"`
}

// Check is for config.
func (o *sourceOptions) Check(bad func(key, problem string)) {
	if o.Kind == "" {
		bad("kind", "is required")
	}
}

// feedOptions adds how often each kind of topic is loaded: the kinds are this
// module's.
type feedOptions struct {
	Refresh      map[string]time.Duration `yaml:"refresh"`
	feed.Options `yaml:",inline"`
}

// logOptions say which records are written, and how.
type logOptions struct {
	Level  slog.Level `yaml:"level"`
	Format string     `yaml:"format"`
}

var logFormats = map[string]func(io.Writer, *slog.HandlerOptions) slog.Handler{
	"text": func(w io.Writer, o *slog.HandlerOptions) slog.Handler { return slog.NewTextHandler(w, o) },
	"json": func(w io.Writer, o *slog.HandlerOptions) slog.Handler { return slog.NewJSONHandler(w, o) },
}

// Check is for config.
func (o *logOptions) Check(bad func(key, problem string)) {
	if logFormats[o.Format] == nil {
		bad("format", "must be one of "+strings.Join(slices.Sorted(maps.Keys(logFormats)), ", "))
	}
}

func newLogger(o logOptions, w io.Writer) *slog.Logger {
	return slog.New(logFormats[o.Format](w, &slog.HandlerOptions{Level: o.Level}))
}
