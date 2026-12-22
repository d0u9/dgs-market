// Package httpserver owns the addresses the program answers and the checks
// every request passes.
package httpserver

import (
	"context"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

// SyncPath is where a page posts its statements.
const SyncPath = "/sync"

// StylePath is the stylesheet that holds what the deployment decides about the
// page. It is not one of the page's files.
const StylePath = "/page.css"

// Options are the server's part of the configuration. Who runs the server uses
// Listen and ShutdownTimeout.
type Options struct {
	Listen          string        `yaml:"listen"`
	AllowedHosts    []string      `yaml:"allowed_hosts"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"` // of one message on a stream
	IdleTimeout     time.Duration `yaml:"idle_timeout"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

// Check reports what is wrong with the options, by their keys.
func (o *Options) Check(bad func(key, problem string)) {
	if _, _, err := net.SplitHostPort(o.Listen); err != nil {
		bad("listen", "must be host:port")
	}
	if len(o.AllowedHosts) == 0 || slices.Contains(o.AllowedHosts, "") {
		bad("allowed_hosts", "names at least one host, and none is empty")
	}
}

// New returns the server of the page's files, of the stylesheet css and of the
// page's statements. It does not listen yet.
func New(page fs.FS, css string, sync http.Handler, opts Options, log *slog.Logger) *http.Server {
	mux := http.NewServeMux()
	mux.Handle(SyncPath, sync)
	mux.Handle("GET "+StylePath, style(css))
	mux.Handle("/", cached(http.FileServerFS(page)))
	return &http.Server{
		Handler:      checkHost(opts.AllowedHosts, log, secure(mux)),
		ReadTimeout:  opts.ReadTimeout,
		WriteTimeout: opts.WriteTimeout,
		IdleTimeout:  opts.IdleTimeout,
		ErrorLog:     slog.NewLogLogger(withoutAddresses{log.Handler()}, slog.LevelDebug),
	}
}

var visitor = regexp.MustCompile(`\[[0-9A-Fa-f:.]+(%\w+)?\]:\d+|\b\d{1,3}(\.\d{1,3}){3}:\d+`)

// withoutAddresses takes the visitors' addresses out of the messages that the
// standard library's server writes as text.
type withoutAddresses struct{ slog.Handler }

func (h withoutAddresses) Handle(ctx context.Context, r slog.Record) error {
	return h.Handler.Handle(ctx, slog.NewRecord(r.Time, r.Level, visitor.ReplaceAllString(r.Message, "a visitor"), r.PC))
}

func style(css string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(css))
	})
}

// cached lets browsers keep what the build names by its content, and makes them
// ask again for the rest, so that a new version shows on the next visit.
func cached(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value := "no-cache"
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			value = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", value)
		next.ServeHTTP(w, r)
	})
}

// checkHost refuses host names that are not allowed, so that another site
// cannot point its own name at this server and read it.
func checkHost(allowed []string, log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if !slices.ContainsFunc(allowed, func(a string) bool { return strings.EqualFold(a, host) }) {
			log.Debug("host name refused", "status", http.StatusForbidden)
			http.Error(w, "this host name is not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
