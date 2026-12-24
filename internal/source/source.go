// Package source is the only list of the places market data can come from.
// Changing the source means adding one adapter and one line here.
package source

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/d0u9/dgs-market/internal/market"
	"github.com/d0u9/dgs-market/internal/source/hub"
	"github.com/d0u9/dgs-market/internal/source/sample"
	"github.com/d0u9/dgs-market/internal/source/udf"
)

var adapters = map[string]func(market.Setup) (market.Source, error){
	"hub":    hub.New,
	"sample": sample.New,
	"udf":    udf.New,
}

// New builds the source that the configuration names. It makes no request.
func New(kind string, setup market.Setup) (market.Source, error) {
	build, ok := adapters[kind]
	if !ok {
		return nil, fmt.Errorf("source.kind: must be one of %s", strings.Join(slices.Sorted(maps.Keys(adapters)), ", "))
	}
	src, err := build(setup)
	if err != nil {
		return nil, fmt.Errorf("source.options: %w", err)
	}
	return src, nil
}
