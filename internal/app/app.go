// Package app builds the program from its configuration. It is the only place
// that connects the modules and chooses how records are logged.
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"

	"github.com/d0u9/dgs-market/internal/feed"
	"github.com/d0u9/dgs-market/internal/httpserver"
	"github.com/d0u9/dgs-market/internal/market"
	"github.com/d0u9/dgs-market/internal/source"
	"github.com/d0u9/dgs-market/internal/syncserver"
	"github.com/d0u9/dgs-market/web"
)

// App is the program, ready to run.
type App struct {
	conf  settings
	kinds map[string]feed.Kind
	log   *slog.Logger
}

// New reads the configuration and builds the source. It makes no request and
// does not listen.
func New(configPath string, getenv func(string) string, logs io.Writer) (*App, error) {
	conf, err := loadSettings(configPath)
	if err != nil {
		return nil, err
	}
	log := newLogger(conf.log, logs)
	src, err := source.New(conf.source.Kind, market.Setup{
		Options: conf.source.Options.Decode, Getenv: getenv, Dir: filepath.Dir(configPath), Log: log,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", configPath, err)
	}
	kinds, err := topicKinds(src, conf.feed.Refresh)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", configPath, err)
	}
	return &App{conf: conf, kinds: kinds, log: log}, nil
}

// Run listens and serves until ctx ends.
func (a *App) Run(ctx context.Context) error {
	l, err := net.Listen("tcp", a.conf.server.Listen)
	if err != nil {
		return err
	}
	return a.serve(ctx, l)
}

func (a *App) serve(ctx context.Context, l net.Listener) error {
	page, err := web.Files()
	if err != nil {
		return err
	}
	f := feed.New(a.kinds, a.conf.feed.Options, a.log)
	defer f.Close()
	statements := syncserver.New(f, a.conf.sync, a.conf.server.WriteTimeout, a.log)
	srv := httpserver.New(page, a.conf.page.style(), statements, a.conf.server, a.log)
	// Streams never end by themselves, so stopping ends their requests.
	srv.BaseContext = func(net.Listener) context.Context { return ctx }

	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(l) }()
	a.log.Info("listening", "address", l.Addr().String(), "source", a.conf.source.Kind)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	a.log.Info("stopping")
	stop, cancel := context.WithTimeout(context.Background(), a.conf.server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(stop); err != nil {
		return errors.Join(err, srv.Close())
	}
	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
