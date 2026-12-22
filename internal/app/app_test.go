package app

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/d0u9/dgs-market/internal/httpserver"
	"github.com/d0u9/dgs-market/internal/market"
)

const demo = "../../examples/demo/config.yaml"

func TestExampleConfig(t *testing.T) {
	if _, err := New("../../config.example.yaml", func(string) string { return "token" }, io.Discard); err != nil {
		t.Error(err)
	}
}

func TestRefreshKeys(t *testing.T) {
	for _, refresh := range []map[string]time.Duration{
		{"quotes": 1}, {"quotes": 1, "lines": 1, "bars": 1, "news": 1},
	} {
		if _, err := topicKinds(struct{ market.Source }{}, refresh); err == nil {
			t.Errorf("%v: accepted", refresh)
		}
	}
}

// TestPageTopics: the page follows the topics that exist, by their names.
func TestPageTopics(t *testing.T) {
	raw, err := os.ReadFile("../../web/src/market/model.ts")
	if err != nil {
		t.Fatal(err)
	}
	var page []string
	for _, m := range regexp.MustCompile("name: [\"`]([a-z]+)").FindAllStringSubmatch(string(raw), -1) {
		page = append(page, m[1])
	}
	conf, err := loadSettings(demo)
	if err != nil {
		t.Fatal(err)
	}
	kinds, err := topicKinds(struct{ market.Source }{}, conf.feed.Refresh)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(page)
	if want := slices.Sorted(maps.Keys(kinds)); !slices.Equal(page, want) {
		t.Errorf("the page follows %v, topics are %v", page, want)
	}
}

// The demo runs from the files to the stream, and stops while a page is
// connected.
func TestDemo(t *testing.T) {
	var logs bytes.Buffer
	a, err := New(demo, nil, &logs)
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	done := make(chan error, 1)
	go func() { done <- a.serve(ctx, l) }()

	resp, err := http.Post("http://"+l.Addr().String()+httpserver.SyncPath, "application/json",
		strings.NewReader(`{"follow":{"quotes":{},"lines":{},"bars/aaa":{},"bars/nope":{},"bars/..":{},"quotes/x":{}}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	want := []string{
		`"quotes":{"version"`, `"lines":{"version"`, `"bars/aaa":{"version"`, `"id":"aaa-bbb"`, `"day":"2026-01-02"`,
		`"bars/nope":{"problem":{"kind":"missing"}}`, `"bars/..":{"problem":{"kind":"missing"}}`,
		`"quotes/x":{"problem":{"kind":"missing"}}`,
	}
	lines := bufio.NewReader(resp.Body)
	for got := ""; !containsAll(got, want); {
		line, err := lines.ReadString('\n')
		if err != nil {
			t.Fatalf("the stream ended early: %v", err)
		}
		got += line
	}
	stop()
	if err := <-done; err != nil {
		t.Errorf("stopping: %v\n%s", err, logs.String())
	}
}

func containsAll(s string, parts []string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
