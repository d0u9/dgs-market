// Package sample reads market data from files written in this project's own
// model: quotes.json, lines.json, and bars/<id>.json for each instrument.
package sample

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/d0u9/dgs-market/internal/market"
)

type options struct {
	Dir string `yaml:"dir"`
}

type source struct{ files fs.FS }

// New reads the options. Files are read at each call, so edits show.
func New(setup market.Setup) (market.Source, error) {
	var o options
	if err := setup.Options(&o); err != nil {
		return nil, err
	}
	if o.Dir == "" {
		return nil, errors.New("dir is required")
	}
	if !filepath.IsAbs(o.Dir) {
		o.Dir = filepath.Join(setup.Dir, o.Dir)
	}
	return source{files: os.DirFS(o.Dir)}, nil
}

func (s source) Quotes(ctx context.Context) (market.Quotes, error) {
	return read(ctx, s.files, "quotes.json", market.NewQuotes)
}

func (s source) Lines(ctx context.Context) (market.Lines, error) {
	return read(ctx, s.files, "lines.json", market.NewLines)
}

func (s source) Bars(ctx context.Context, id market.ID, _ func(market.Bars)) (market.Bars, error) {
	out, err := read(ctx, s.files, "bars/"+string(id)+".json", func(items []market.Bar) (market.Bars, error) {
		return market.NewBars(items, nil)
	})
	if errors.Is(err, fs.ErrNotExist) {
		return out, market.ErrMissing
	}
	return out, err
}

// read reads one file of {"items": [...]}.
func read[I, T any](ctx context.Context, files fs.FS, name string, build func([]I) (T, error)) (out T, err error) {
	if err := ctx.Err(); err != nil {
		return out, err
	}
	raw, err := fs.ReadFile(files, name)
	if err != nil {
		return out, err
	}
	var doc struct {
		Items []I `json:"items"`
	}
	if err := market.Decode(raw, &doc, json.RejectUnknownMembers(true)); err != nil {
		return out, fmt.Errorf("%s: %w", name, err)
	}
	return build(doc.Items)
}
