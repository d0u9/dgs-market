package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/d0u9/dgs-market/internal/feed"
	"github.com/d0u9/dgs-market/internal/market"
)

// topicKinds is everything a page can follow: "quotes" and "lines", each about
// every instrument, and "bars/<id>" about one. refresh must give a time for each kind and no other.
func topicKinds(src market.Source, refresh map[string]time.Duration) (map[string]feed.Kind, error) {
	kinds := map[string]feed.Kind{
		"quotes": {Load: whole(src.Quotes)},
		"lines":  {Load: whole(src.Lines)},
		"bars": {Load: func(ctx context.Context, key string, early func(feed.Content)) (feed.Content, error) {
			id, err := market.ParseID(key)
			if err != nil {
				return nil, feed.ErrMissing
			}
			return content(src.Bars(ctx, id, func(b market.Bars) { early(b) }))
		}},
	}
	names := slices.Sorted(maps.Keys(kinds))
	if !slices.Equal(names, slices.Sorted(maps.Keys(refresh))) {
		return nil, fmt.Errorf("feed.refresh: must have exactly the keys %s", strings.Join(names, ", "))
	}
	for name, k := range kinds {
		k.Refresh = refresh[name]
		kinds[name] = k
	}
	return kinds, nil
}

// whole loads a topic that has no key.
func whole[T feed.Content](load func(context.Context) (T, error)) feed.Load {
	return func(ctx context.Context, key string, _ func(feed.Content)) (feed.Content, error) {
		if key != "" {
			return nil, feed.ErrMissing
		}
		return content(load(ctx))
	}
}

func content[T feed.Content](c T, err error) (feed.Content, error) {
	if errors.Is(err, market.ErrMissing) {
		return nil, feed.ErrMissing
	}
	return c, err
}
