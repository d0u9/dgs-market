package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type section struct {
	Wait   time.Duration  `yaml:"wait"`
	Counts map[string]int `yaml:"counts"`
	Inner  `yaml:",inline"`
	Own    Raw  `yaml:"own"`
	Set    bool `yaml:"-"`
}

type Inner struct {
	Size int64 `yaml:"size"`
}

func (s *section) Check(bad func(key, problem string)) {
	if s.Size == 7 {
		bad("size", "is seven")
	}
}

func load(t *testing.T, body string) (section, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	var s section
	return s, Load(path, map[string]any{"a": &s})
}

const good = "version: 1\na:\n  wait: 2s\n  counts: {x: 1}\n  size: 3\n  own: {kind: b}\n"

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(good), 0o600); err != nil {
		t.Fatal(err)
	}
	var s section
	if err := Load(path, map[string]any{"a": &s}); err != nil {
		t.Fatal(err)
	}
	if s.Wait != 2*time.Second || s.Counts["x"] != 1 || s.Size != 3 {
		t.Errorf("got %+v", s)
	}
	var own struct {
		Kind string `yaml:"kind"`
	}
	if err := s.Own.Decode(&own); err != nil || own.Kind != "b" {
		t.Errorf("got %+v, %v", own, err)
	}
	var other struct {
		Other string `yaml:"other"`
	}
	if err := s.Own.Decode(&other); err == nil {
		t.Error("a key the reader does not have was accepted")
	}
	var number struct {
		Kind  string `yaml:"kind"`
		Limit int64  `yaml:"limit"`
	}
	if err := s.Own.Decode(&number); err == nil || !strings.Contains(err.Error(), "limit: must be more than zero") {
		t.Errorf("a number that is missing: %v", err)
	}
	if err := (Raw{}).Decode(&other); err != nil {
		t.Errorf("no value: %v", err)
	}
}

func TestBadFiles(t *testing.T) {
	for old, c := range map[string]struct{ replacement, want string }{
		"version: 1":  {"version: 2", "version"},
		"a:":          {"b:", "sections"},
		"wait: 2s":    {"wait: 0s", "a.wait"},
		"{x: 1}":      {"{x: -1}", "a.counts.x"},
		"  size: 3\n": {"", "a.size"},
		"size: 3":     {"size: 7", "a.size: is seven"},
		"size":        {"sise", "sise"},
	} {
		if _, err := load(t, strings.Replace(good, old, c.replacement, 1)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q as %q: got %v", old, c.replacement, err)
		}
	}
}
