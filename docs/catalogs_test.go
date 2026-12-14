package docs

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
	"testing"
)

// languages are the languages Mira speaks, by their name in package i18n
// (i18n.All); a catalog lacks none of them (docs/spec/i18n.md, step 10).
var languages = []string{"DE", "EN", "IT"}

// Every catalog of Mira's own texts (a map literal keyed by i18n.Lang) has
// an entry for every language Mira speaks; one without would fall back to
// German in silence.
func TestEveryCatalogHasEveryLanguage(t *testing.T) {
	var missing []string
	for _, path := range goFiles(t, false) {
		if strings.Contains(path, "testdata") {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok || len(lit.Elts) == 0 || !langMap(lit.Type) {
				return true
			}
			have := map[string]bool{}
			for _, e := range lit.Elts {
				kv, ok := e.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if sel, ok := kv.Key.(*ast.SelectorExpr); ok {
					have[sel.Sel.Name] = true
				}
			}
			for _, l := range languages {
				if !have[l] {
					missing = append(missing, fset.Position(lit.Pos()).String()+": "+l)
				}
			}
			return true
		})
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("a catalog lacks %s", m)
	}
	if len(missing) > 0 {
		t.Logf("%d catalog entries missing", len(missing))
	}
}

// langMap reports a type map[i18n.Lang]….
func langMap(e ast.Expr) bool {
	m, ok := e.(*ast.MapType)
	if !ok {
		return false
	}
	sel, ok := m.Key.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && x.Name == "i18n" && sel.Sel.Name == "Lang"
}
