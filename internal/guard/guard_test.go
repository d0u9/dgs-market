// Package guard checks the rules of AGENTS.md that a test can see.
package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	root       = "../.."
	module     = "github.com/d0u9/dgs-market/"
	adapterDir = "internal/source/"
	anyAdapter = adapterDir + "<name>" // in the design's table
)

// rules is one row of the table of modules in the design.
type rules struct {
	imports   []string // from this repository
	libraries bool
}

// modules reads that table.
func modules(t *testing.T) map[string]rules {
	t.Helper()
	_, table, _ := strings.Cut(read(t, "docs/design.md"), "| Module | Concern | May import from here | Libraries |")
	table, _, ok := strings.Cut(table, "\n\n")
	name, out := regexp.MustCompile("`([^`]+)`"), map[string]rules{}
	for _, m := range regexp.MustCompile("(?m)^\\| `([^`]+)` \\|.*\\| ([^|]+) \\| (None|Any) \\|$").FindAllStringSubmatch(table, -1) {
		row := rules{libraries: m[3] == "Any"}
		for _, n := range name.FindAllStringSubmatch(m[2], -1) {
			row.imports = append(row.imports, n[1])
		}
		out[m[1]] = row
	}
	if !ok || len(out) == 0 {
		t.Fatal("docs/design.md has no table of modules")
	}
	return out
}

type file struct {
	path, dir string
	test      bool
	ast       *ast.File
	fset      *token.FileSet
	text      string
}

func goFiles(t *testing.T) []file {
	t.Helper()
	var out []file
	err := fs.WalkDir(os.DirFS(root), ".", func(p string, d fs.DirEntry, err error) error {
		if d != nil && d.Name() == "node_modules" {
			return fs.SkipDir
		}
		if err != nil || d.IsDir() || path.Ext(p) != ".go" {
			return err
		}
		raw, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			return err
		}
		fset := token.NewFileSet()
		tree, err := parser.ParseFile(fset, p, raw, parser.ParseComments)
		out = append(out, file{p, path.Dir(p), strings.HasSuffix(p, "_test.go"), tree, fset, string(raw)})
		return err
	})
	if err != nil || len(out) == 0 {
		t.Fatalf("%d files, %v", len(out), err)
	}
	return out
}

func (f file) imports() []string {
	var out []string
	for _, i := range f.ast.Imports {
		out = append(out, strings.Trim(i.Path.Value, `"`))
	}
	return out
}

// moduleOf is a directory's name in the design's table.
func moduleOf(dir string) string {
	if strings.HasPrefix(dir, adapterDir) {
		return anyAdapter
	}
	return dir
}

func TestImports(t *testing.T) {
	table, seen := modules(t), map[string]bool{}
	for _, f := range goFiles(t) {
		name := moduleOf(f.dir)
		seen[name] = true
		row, listed := table[name]
		if !listed {
			t.Errorf("%s: the module is not in the design's table", f.path)
		}
		for _, p := range f.imports() {
			own, inside := strings.CutPrefix(p, module)
			switch {
			case inside && !slices.Contains(row.imports, moduleOf(own)):
				t.Errorf("%s imports %s", f.path, own)
			case !inside && strings.Contains(strings.Split(p, "/")[0], ".") && !row.libraries:
				t.Errorf("%s imports the library %s", f.path, p)
			}
		}
	}
	for name := range table {
		if !seen[name] {
			t.Errorf("the design lists %s, which has no code", name)
		}
	}
}

// TestSourceNames: only the source layer knows which sources exist.
func TestSourceNames(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join(root, adapterDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		// "sample" is also a common word; its directory is guarded by imports.
		if !e.IsDir() || e.Name() == "sample" {
			continue
		}
		name := regexp.MustCompile(`(?i)\b` + e.Name() + `\b`)
		for p, text := range texts(t) {
			page := strings.HasPrefix(p, "web/") && !strings.HasSuffix(p, ".json")
			if (page || path.Ext(p) == ".go") && !strings.HasPrefix(p, adapterDir) && name.MatchString(text) {
				t.Errorf("%s names the source %s", p, e.Name())
			}
		}
	}
}

// effects lists the calls that only some modules may make, by package.
var effects = []struct {
	pkg, names string // names is a pattern
	allowed    []string
}{
	{"os", `^(Create.*|WriteFile|Mkdir.*|Remove.*|Rename|Chmod|Chown|Symlink|Link|Truncate|OpenFile|OpenRoot|Exit|Getenv|LookupEnv|Environ|Setenv|Std.*)$`, []string{"cmd/dgs-market"}},
	{"os", `^(ReadFile|Open|ReadDir|DirFS)$`, []string{"internal/config", "internal/source/sample"}},
	{"exec", `.`, nil},
	{"log", `.`, nil},
	{"fmt", `^(Print.*|Fprint.*)$`, []string{"cmd/dgs-market"}},
	{"slog", `^(New(Text|JSON)Handler|HandlerOptions|New|SetDefault|Default)$`, []string{"internal/app"}},
	{"slog", `^(Debug|Info|Warn|Error|Log|LogAttrs)(Context)?$`, nil},
}

func TestEffects(t *testing.T) {
	for _, f := range goFiles(t) {
		if f.test {
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || pkg.Obj != nil { // a variable, not a package
				return true
			}
			for _, e := range effects {
				if e.pkg == pkg.Name && regexp.MustCompile(e.names).MatchString(sel.Sel.Name) && !slices.Contains(e.allowed, f.dir) {
					t.Errorf("%s: %s.%s is not allowed here", f.fset.Position(n.Pos()), pkg.Name, sel.Sel.Name)
				}
			}
			return true
		})
	}
}

func TestFunctionLength(t *testing.T) {
	const limit = 60
	for _, f := range goFiles(t) {
		for _, d := range f.ast.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok {
				if n := f.fset.Position(fn.End()).Line - f.fset.Position(fn.Pos()).Line + 1; n > limit {
					t.Errorf("%s: %s has %d lines, more than %d", f.path, fn.Name.Name, n, limit)
				}
			}
		}
	}
}

// texts is every text file by its path, untracked and ignored ones included, but
// not what tools install, build or lock.
func texts(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := fs.WalkDir(os.DirFS(root), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if slices.Contains([]string{".git", "node_modules", "dist", "bin"}, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if slices.Contains([]string{"package-lock.json", "go.sum", ".DS_Store"}, d.Name()) {
			return nil
		}
		raw, err := os.ReadFile(filepath.Join(root, p))
		out[p] = string(raw)
		return err
	})
	if err != nil || len(out) == 0 {
		t.Fatalf("%d files, %v", len(out), err)
	}
	return out
}

// TestLanguage: everything written here is in English, but for the other
// languages' catalogs.
func TestLanguage(t *testing.T) {
	other := regexp.MustCompile(`[\p{Han}\p{Hiragana}\p{Katakana}\p{Hangul}\p{Cyrillic}\p{Arabic}]`)
	for p, text := range texts(t) {
		if p != "web/src/text/zh-CN.ts" && other.MatchString(text) {
			t.Errorf("%s: text in another script", p)
		}
	}
}

// TestMajor: the README tells people to run the major version that is published.
func TestMajor(t *testing.T) {
	major := regexp.MustCompile(`(?m)^  MAJOR: "(\d+)"$`).FindStringSubmatch(read(t, ".github/workflows/image.yml"))
	if major == nil {
		t.Fatal("the image workflow has no MAJOR")
	}
	text := read(t, "README.md")
	for _, want := range []string{"dgs-market:" + major[1] + "\n", "| `" + major[1] + "` |"} {
		if !strings.Contains(text, want) {
			t.Errorf("README.md lacks %q", want)
		}
	}
}

// TestDocuments: AGENTS.md names the guards and lint rules that exist, and all of
// them, and the ownership table names code that exists.
func TestDocuments(t *testing.T) {
	declared, guards := map[string]bool{}, map[string]bool{} // "package.Name"; tests by name
	for _, f := range goFiles(t) {
		for _, name := range f.declares() {
			declared[f.ast.Name.Name+"."+name] = true
			if f.test && strings.HasPrefix(name, "Test") {
				guards[name] = guards[name] || f.dir == "internal/guard"
			}
		}
	}
	text := read(t, "AGENTS.md")
	for _, m := range regexp.MustCompile("`(Test\\w+)`").FindAllStringSubmatch(text, -1) {
		if _, ok := guards[m[1]]; !ok {
			t.Errorf("AGENTS.md names %s, which does not exist", m[1])
		}
	}
	for name, here := range guards {
		if here && !strings.Contains(text, "`"+name+"`") {
			t.Errorf("AGENTS.md does not name the guard %s", name)
		}
	}
	checkLintRules(t, text)
	checkOwners(t, declared)
}

func checkLintRules(t *testing.T, text string) {
	t.Helper()
	names := func(pattern, in string) []string {
		var out []string
		for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(in, -1) {
			out = append(out, m[1])
		}
		slices.Sort(out)
		return slices.Compact(out)
	}
	named, set := names("`(no[A-Z]\\w+)`", text), names(`"(no[A-Z]\w+)"`, read(t, "web/biome.json"))
	if !slices.Equal(named, set) {
		t.Errorf("AGENTS.md names the lint rules %v, biome.json sets %v", named, set)
	}
}

// checkOwners: an owner is `package.Name`, `package.Type.Name` or a path.
func checkOwners(t *testing.T, declared map[string]bool) {
	t.Helper()
	_, table, _ := strings.Cut(read(t, "docs/ownership.md"), "| --- | --- | --- |\n")
	if table == "" {
		t.Error("docs/ownership.md has no rows")
	}
	for line := range strings.Lines(table) {
		cells := strings.Split(line, "|")
		owner := strings.Trim(cells[2], " `")
		if strings.Contains(owner, "/") {
			if _, err := os.Stat(filepath.Join(root, owner)); err != nil {
				t.Errorf("docs/ownership.md names %s, which does not exist", owner)
			}
			continue
		}
		pkg, names, _ := strings.Cut(owner, ".")
		for name := range strings.SplitSeq(names, ".") {
			if !declared[pkg+"."+name] {
				t.Errorf("docs/ownership.md names %s, which does not exist", owner)
			}
		}
	}
}

// declares is the functions, methods and types of a file.
func (f file) declares() []string {
	var out []string
	for _, d := range f.ast.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			out = append(out, d.Name.Name)
		case *ast.GenDecl:
			for _, s := range d.Specs {
				if ts, ok := s.(*ast.TypeSpec); ok {
					out = append(out, ts.Name.Name)
				}
			}
		}
	}
	return out
}

func read(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
