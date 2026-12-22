package guard

import (
	"go/ast"
	"go/printer"
	"go/token"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// shape is a node's code without its positions and comments.
func shape(t *testing.T, n ast.Node) string {
	t.Helper()
	var b strings.Builder
	if err := printer.Fprint(&b, token.NewFileSet(), n); err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// TestDuplicates: no two modules have a function with the same body or a struct
// with the same fields. One of a single statement or field says too little.
func TestDuplicates(t *testing.T) {
	first := map[string]file{}
	check := func(f file, what, code string) {
		if other, ok := first[code]; ok && other.dir != f.dir {
			t.Errorf("%s: %s is also in %s", f.path, what, other.path)
		}
		first[code] = f
	}
	for _, f := range goFiles(t) {
		if f.test {
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if len(n.Body.List) > 1 {
					check(f, n.Name.Name, shape(t, n.Body))
				}
			case *ast.StructType:
				if len(n.Fields.List) > 1 {
					check(f, "a struct", fields(t, n))
				}
			}
			return true
		})
	}
}

// fields leaves out tags and comments: the same facts are the same record.
func fields(t *testing.T, s *ast.StructType) string {
	t.Helper()
	var b strings.Builder
	for _, f := range s.Fields.List {
		for _, name := range f.Names {
			b.WriteString(name.Name + " ")
		}
		b.WriteString(shape(t, f.Type) + ";")
	}
	return b.String()
}

// TestPaths: no code names a place on the machine it runs on.
func TestPaths(t *testing.T) {
	system := regexp.MustCompile(`^/(bin|dev|etc|home|mnt|opt|proc|root|run|srv|sys|tmp|usr|var|Users|Volumes)(/|$)`)
	for _, f := range goFiles(t) {
		ast.Inspect(f.ast, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if s, err := strconv.Unquote(lit.Value); err != nil || system.MatchString(s) {
					t.Errorf("%s: %s", f.fset.Position(n.Pos()), lit.Value)
				}
			}
			return true
		})
	}
}
