package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const example = "../../config.example.yaml"

func edited(t *testing.T, old, replacement string) (settings, error) {
	t.Helper()
	raw, err := os.ReadFile(example)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(raw), old) != 1 {
		t.Fatalf("%q is not once in the example", old)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(strings.Replace(string(raw), old, replacement, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	return loadSettings(path)
}

func TestValidation(t *testing.T) {
	for old, c := range map[string]struct{ replacement, want string }{
		"version: 1":             {"version: 2", "version"},
		"listen: 127.0.0.1:8080": {"listen: here", "server.listen"},
		"[127.0.0.1, localhost]": {"[]", "server.allowed_hosts"},
		"level: info":            {"level: loud", "level"},
		"format: text #":         {"format: xml #", "log.format"},
		"rise_color: green":      {"rise_color: blue", "page.rise_color"},
		"  kind: ":               {"  kind: '' # ", "source.kind"},
		"quotes: 30s":            {"quotes: 0s", "feed.refresh.quotes"},
		"retry_min: 5s":          {"retry_min: 6m", "feed.retry_min"},
		"  max_loads: 4":         {"", "feed.max_loads"},
		"heartbeat: 15s":         {"heartbeat: 1us", "sync.heartbeat"},
		"extra_beat: 250ms":      {"extra_beat: 15s", "sync.extra_beat"},
		"max_streams: 100":       {"max_streems: 100", "max_streems"},
		"page:\n  rise_color: green # green or red; a fall takes the other\n": {"", "sections"},
		"  max_statement_bytes: 16384\n":                                      {"", "sync.max_statement_bytes"},
	} {
		if _, err := edited(t, old, c.replacement); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q as %q: got %v", old, c.replacement, err)
		}
	}
}

func TestPageStyle(t *testing.T) {
	for color, want := range map[string]string{
		green: "--chart-rise: var(--chart-green); --chart-fall: var(--chart-red)",
		red:   "--chart-rise: var(--chart-red); --chart-fall: var(--chart-green)",
	} {
		if got := (pageOptions{RiseColor: color}).style(); !strings.Contains(got, want) {
			t.Errorf("%s: %s", color, got)
		}
	}
}
