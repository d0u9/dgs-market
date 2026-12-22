// Package config reads the configuration file. It knows no section: each module
// declares its own as a struct with yaml tags, and the caller names them. It
// holds no defaults: config.example.yaml has the recommended values.
package config

import (
	"encoding"
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Checker is a section with rules of its own. That every number and duration is
// more than zero is checked for all of them.
type Checker interface {
	Check(bad func(key, problem string))
}

// Raw is a value that its reader does not understand and passes on.
type Raw struct{ node yaml.Node }

// UnmarshalYAML keeps the value.
func (r *Raw) UnmarshalYAML(n *yaml.Node) error {
	r.node = *n
	return nil
}

// Decode reads the value into a struct. It refuses unknown keys, and numbers that
// are not more than zero.
func (r Raw) Decode(into any) error {
	var errs []error
	err := r.read(into, func(key, problem string) { errs = append(errs, fmt.Errorf("%s: %s", key, problem)) })
	return errors.Join(err, errors.Join(errs...))
}

func (r Raw) read(into any, bad func(key, problem string)) error {
	if !r.node.IsZero() {
		if err := r.node.Load(into, yaml.WithKnownFields()); err != nil {
			return err
		}
	}
	positive(reflect.ValueOf(into).Elem(), "", bad)
	return nil
}

// Load reads the file into the sections, each a pointer to a struct by its key.
// It reports everything wrong with their values. The file has every section and
// no other.
func Load(path string, sections map[string]any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var file map[string]Raw
	if err := yaml.Load(raw, &file); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := read(file, sections); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func read(file map[string]Raw, sections map[string]any) error {
	var version int
	if err := file["version"].Decode(&version); err != nil || version != 1 {
		return errors.New("version: must be 1")
	}
	delete(file, "version")
	names := slices.Sorted(maps.Keys(sections))
	if got := slices.Sorted(maps.Keys(file)); !slices.Equal(got, names) {
		return fmt.Errorf("must have version and exactly the sections %s", strings.Join(names, ", "))
	}
	var errs []error
	for _, name := range names {
		bad := func(key, problem string) { errs = append(errs, fmt.Errorf("%s.%s: %s", name, key, problem)) }
		if err := file[name].read(sections[name], bad); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if c, ok := sections[name].(Checker); ok {
			c.Check(bad)
		}
	}
	return errors.Join(errs...)
}

// positive reports each number in v that is not more than zero. A field without
// a key is not read from the file. A type this does not know is refused, so that
// no number passes unseen. A type that reads itself from text, such as a
// log level, is no number.
func positive(v reflect.Value, key string, bad func(key, problem string)) {
	if reflect.PointerTo(v.Type()).Implements(reflect.TypeFor[encoding.TextUnmarshaler]()) {
		return
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int64:
		if v.Int() <= 0 {
			bad(key, "must be more than zero")
		}
	case reflect.String, reflect.Bool, reflect.Slice:
	case reflect.Map:
		for k, item := range v.Seq2() {
			positive(item, key+"."+k.String(), bad)
		}
	case reflect.Struct:
		for f, field := range v.Fields() {
			name, option, _ := strings.Cut(f.Tag.Get("yaml"), ",")
			switch {
			case option == "inline":
				positive(field, key, bad)
			case name != "" && name != "-":
				positive(field, strings.TrimPrefix(key+"."+name, "."), bad)
			}
		}
	default:
		bad(key, "is of a type that internal/config cannot check")
	}
}
