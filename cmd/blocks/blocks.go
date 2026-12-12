package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed head.md
var head string

// Generate is the overview for the repository at root.
func Generate(root string) ([]byte, error) {
	code, err := readCode(root)
	if err != nil {
		return nil, err
	}
	specBlocks, err := readSpecs(filepath.Join(root, "docs", "spec"))
	if err != nil {
		return nil, err
	}
	skills, err := readSkills(filepath.Join(root, "skills"))
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(head)
	writeSpecBlocks(&b, specBlocks)
	writePackages(&b, code.packages)
	writeThreads(&b, code)
	writeTools(&b, code.tools, code.unresolvedToolNames)
	writeSkills(&b, skills)
	return b.Bytes(), nil
}

// --- the specs ---------------------------------------------------------------

// specHead is the section in which a spec names what it hangs on.
const specHead = "## The building blocks it hangs on"

// blockLine is a bullet or a table row that begins with a bold name.
var blockLine = regexp.MustCompile(`^(?:- |\| )\*\*([^*]+)\*\*(.*)`)

// specLink is a link to another spec, or to a document beside the specs
// ("../database.md").
var specLink = regexp.MustCompile(`\]\(((?:\.\./)?[a-z0-9-]+)\.md\)`)

// specBlock is a block as the specs hang on it: the spec that describes it
// (the first spec the entry links to), the names the specs give it, and the
// specs that hang on it. Without a spec: Home Assistant's (its name begins
// with "Home Assistant"), a departure, something new or what was not chosen
// (it begins with "Departure", "New" or "Not chosen"), or named without a
// link.
type specBlock struct {
	spec  string
	kind  string // "", kindHA, kindOwn, kindUnlinked
	names map[string]bool
	users map[string]bool
}

const (
	kindHA       = "ha"
	kindOwn      = "own"
	kindUnlinked = "unlinked"
)

func kindOf(name string) string {
	switch {
	case strings.HasPrefix(name, "Home Assistant"):
		return kindHA
	case strings.HasPrefix(name, "Departure"), strings.HasPrefix(name, "New"), strings.HasPrefix(name, "Not chosen"):
		return kindOwn
	}
	return kindUnlinked
}

func readSpecs(dir string) ([]*specBlock, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	bySpec := map[string]*specBlock{}
	var unlinked []*specBlock
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		spec := strings.TrimSuffix(filepath.Base(f), ".md")
		in := false
		lines := strings.Split(string(raw), "\n")
		for i, line := range lines {
			if strings.HasPrefix(line, "## ") {
				in = strings.TrimSpace(line) == specHead
				continue
			}
			if !in {
				continue
			}
			// A bullet goes on in the indented lines below it.
			for j := i + 1; strings.HasPrefix(line, "- ") && j < len(lines) && strings.HasPrefix(lines[j], "  "); j++ {
				line += " " + strings.TrimSpace(lines[j])
			}
			m := blockLine.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			name := strings.TrimRight(strings.TrimSpace(m[1]), ":.")
			if name == "" {
				continue
			}
			l := specLink.FindStringSubmatch(m[2])
			if k := kindOf(name); k == kindOwn || l == nil || l[1] == spec {
				rest := strings.TrimSpace(strings.TrimLeft(m[2], ":,; "))
				if k != kindUnlinked && rest != "" && !strings.HasPrefix(rest, "(") && !strings.HasPrefix(rest, "|") {
					sep := " – "
					if !strings.Contains(name, ":") {
						sep = ": "
					}
					name += sep + firstWords(rest)
				}
				unlinked = append(unlinked, &specBlock{kind: k, names: map[string]bool{name: true}, users: map[string]bool{spec: true}})
				continue
			}
			sb := bySpec[l[1]]
			if sb == nil {
				sb = &specBlock{spec: l[1], names: map[string]bool{}, users: map[string]bool{}}
				bySpec[l[1]] = sb
			}
			sb.names[name] = true
			sb.users[spec] = true
		}
	}
	out := make([]*specBlock, 0, len(bySpec))
	for _, sb := range bySpec {
		out = append(out, sb)
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i].users) != len(out[j].users) {
			return len(out[i].users) > len(out[j].users)
		}
		return out[i].spec < out[j].spec
	})
	sort.SliceStable(unlinked, func(i, j int) bool {
		a, b := sortedSet(unlinked[i].users)[0], sortedSet(unlinked[j].users)[0]
		if a != b {
			return a < b
		}
		return sortedSet(unlinked[i].names)[0] < sortedSet(unlinked[j].names)[0]
	})
	return append(out, unlinked...), nil
}

func specLinks(set map[string]bool) string {
	names := sortedSet(set)
	for i, n := range names {
		names[i] = docLink(n)
	}
	return strings.Join(names, ", ")
}

// docLink links a spec, or a document beside the specs ("../database"),
// from docs/.
func docLink(n string) string {
	if doc, ok := strings.CutPrefix(n, "../"); ok {
		return fmt.Sprintf("[%s](%s.md)", doc, doc)
	}
	return fmt.Sprintf("[%s](spec/%s.md)", n, n)
}

func writeSpecBlocks(b *bytes.Buffer, blocks []*specBlock) {
	b.WriteString("\n## Blocks the specs hang on\n\nBy the spec that describes the block, the most used first; the names are how the specs call it.\n\n")
	b.WriteString("| Block, described in | Named | Used by |\n|---|---|---|\n")
	var unlinked []*specBlock
	for _, sb := range blocks {
		if sb.spec == "" {
			unlinked = append(unlinked, sb)
			continue
		}
		fmt.Fprintf(b, "| %s | %s | %s |\n", docLink(sb.spec), cell(strings.Join(sortedSet(sb.names), "; ")),
			specLinks(sb.users))
	}
	for _, part := range []struct{ kind, head string }{
		{kindHA, "\n### Home Assistant's blocks\n\nWhat Home Assistant offers and the specs hang on (CLAUDE.md: do not rebuild what Home Assistant offers):\n\n"},
		{kindOwn, "\n### Departures, new blocks and what was not chosen\n\nWhere a spec departs from a block, builds a new one or did not take one, with its reason in the spec:\n\n"},
		{kindUnlinked, "\n### Named without a link\n\nA block without a link to the spec that describes it (a hint to add one):\n\n"},
	} {
		var list []*specBlock
		for _, sb := range unlinked {
			if sb.kind == part.kind {
				list = append(list, sb)
			}
		}
		if len(list) == 0 {
			continue
		}
		b.WriteString(part.head)
		for _, sb := range list {
			fmt.Fprintf(b, "- %s: %s\n", specLinks(sb.users), cell(sortedSet(sb.names)[0]))
		}
	}
}

// firstWords is the start of an entry's text, up to its first sentence's
// end or ten words.
func firstWords(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		s = s[:i]
	}
	words := strings.Fields(s)
	if len(words) > 10 {
		return strings.Join(words[:10], " ") + " …"
	}
	return strings.TrimRight(s, ".")
}

// --- the code ----------------------------------------------------------------

type code struct {
	packages            []pkgDoc
	tools               []tool
	finishers, checks   []string
	unresolvedToolNames []string
}

type pkgDoc struct{ path, first string }

type tool struct{ name, skills, file string }

func readCode(root string) (code, error) {
	var c code
	fset := token.NewFileSet()
	files := map[string]*ast.File{} // path (slash, from root) → file
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && (strings.HasPrefix(d.Name(), ".") || rel == "skills" || rel == "docs" || rel == "evals" ||
				rel == "testenv" || rel == "app" || strings.HasSuffix(rel, "testdata")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		files[rel] = f
		return nil
	})
	if err != nil {
		return c, err
	}
	consts := stringConsts(files)
	docs := map[string]string{}
	for rel, f := range files {
		dir := filepath.ToSlash(filepath.Dir(rel))
		if strings.HasPrefix(dir, "internal/") && f.Doc != nil && docs[dir] == "" {
			docs[dir] = firstSentence(f.Doc.Text())
		}
	}
	for dir := range dirsOf(files, "internal/") {
		c.packages = append(c.packages, pkgDoc{path: dir, first: docs[dir]})
	}
	sort.Slice(c.packages, func(i, j int) bool { return c.packages[i].path < c.packages[j].path })

	names := sortedKeys(files)
	finishers, checks := map[string]bool{}, map[string]bool{}
	for _, rel := range names {
		f := files[rel]
		r := resolver{consts: consts, pkg: pkgKey(rel), imports: importsOf(f)}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CompositeLit:
				switch {
				case isType(x.Type, "InternalTool"):
					c.addTool(r, x, rel)
				case isSliceOf(x.Type, "InternalTool"):
					for _, e := range x.Elts {
						if inner, ok := e.(*ast.CompositeLit); ok && inner.Type == nil {
							c.addTool(r, inner, rel)
						}
					}
				case isMapOf(x.Type, "Finisher"), isMapOf(x.Type, "Check"):
					set := finishers
					if isMapOf(x.Type, "Check") {
						set = checks
					}
					for _, e := range x.Elts {
						if kv, ok := e.(*ast.KeyValueExpr); ok {
							if k, ok := r.str(kv.Key); ok {
								set[k] = true
							}
						}
					}
				}
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					ix, ok := lhs.(*ast.IndexExpr)
					if !ok {
						continue
					}
					id, ok := ix.X.(*ast.Ident)
					if !ok || (id.Name != "finishers" && id.Name != "checks") {
						continue
					}
					if k, ok := r.str(ix.Index); ok {
						if id.Name == "finishers" {
							finishers[k] = true
						} else {
							checks[k] = true
						}
					}
				}
			}
			return true
		})
	}
	c.finishers, c.checks = sortedSet(finishers), sortedSet(checks)
	sort.Slice(c.tools, func(i, j int) bool { return c.tools[i].name < c.tools[j].name })
	sort.Strings(c.unresolvedToolNames)
	return c, nil
}

func (c *code) addTool(r resolver, lit *ast.CompositeLit, file string) {
	var t tool
	t.file = file
	var skills []string
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, _ := kv.Key.(*ast.Ident)
		if key == nil {
			continue
		}
		switch key.Name {
		case "Name":
			if s, ok := r.str(kv.Value); ok {
				t.name = s
			}
		case "Skill":
			if s, ok := r.str(kv.Value); ok && s != "" {
				skills = append(skills, s)
			} else if !ok {
				skills = append(skills, "(set by its caller)")
			}
		case "Skills":
			if list, ok := kv.Value.(*ast.CompositeLit); ok {
				for _, el := range list.Elts {
					if s, ok := r.str(el); ok {
						skills = append(skills, s)
					}
				}
			}
		}
	}
	if t.name == "" {
		c.unresolvedToolNames = append(c.unresolvedToolNames, file)
		return
	}
	t.skills = strings.Join(skills, ", ")
	c.tools = append(c.tools, t)
}

// resolver reads a string from an expression: a literal, or a constant of
// the file's package or of a package it imports.
type resolver struct {
	consts  map[string]string // "pkgdir.Name" → value
	pkg     string
	imports map[string]string // name in the file → package dir's last element
}

func (r resolver) str(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			s, err := strconv.Unquote(x.Value)
			return s, err == nil
		}
	case *ast.Ident:
		v, ok := r.consts[r.pkg+"."+x.Name]
		return v, ok
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			if p, ok := r.imports[id.Name]; ok {
				v, ok := r.consts[p+"."+x.Sel.Name]
				return v, ok
			}
		}
	}
	return "", false
}

// stringConsts are the string constants of every package, by the last
// element of its directory and their name.
func stringConsts(files map[string]*ast.File) map[string]string {
	out := map[string]string{}
	for rel, f := range files {
		pkg := pkgKey(rel)
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.CONST {
				continue
			}
			for _, s := range g.Specs {
				vs, ok := s.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if i < len(vs.Values) {
						if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
							if v, err := strconv.Unquote(lit.Value); err == nil {
								out[pkg+"."+n.Name] = v
							}
						}
					}
				}
			}
		}
	}
	return out
}

func pkgKey(rel string) string { return filepath.Base(filepath.Dir(rel)) }

func importsOf(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, im := range f.Imports {
		path, _ := strconv.Unquote(im.Path.Value)
		last := path[strings.LastIndex(path, "/")+1:]
		name := last
		if im.Name != nil {
			name = im.Name.Name
		}
		out[name] = last
	}
	return out
}

func isType(e ast.Expr, name string) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name == name
	case *ast.SelectorExpr:
		return x.Sel.Name == name
	}
	return false
}

func isSliceOf(e ast.Expr, name string) bool {
	a, ok := e.(*ast.ArrayType)
	return ok && isType(a.Elt, name)
}

func isMapOf(e ast.Expr, name string) bool {
	m, ok := e.(*ast.MapType)
	return ok && isType(m.Value, name)
}

func dirsOf(files map[string]*ast.File, prefix string) map[string]bool {
	out := map[string]bool{}
	for rel := range files {
		if dir := filepath.ToSlash(filepath.Dir(rel)); strings.HasPrefix(dir, prefix) {
			out[dir] = true
		}
	}
	return out
}

// firstSentence is a comment's first sentence, on one line.
func firstSentence(doc string) string {
	doc = strings.Join(strings.Fields(doc), " ")
	if i := strings.Index(doc, ". "); i >= 0 {
		return doc[:i+1]
	}
	return doc
}

func writePackages(b *bytes.Buffer, pkgs []pkgDoc) {
	b.WriteString("\n## Packages\n\n| Package | What it is |\n|---|---|\n")
	for _, p := range pkgs {
		fmt.Fprintf(b, "| `%s` | %s |\n", p.path, cell(p.first))
	}
}

func writeThreads(b *bytes.Buffer, c code) {
	b.WriteString("\n## Threads\n\n")
	fmt.Fprintf(b, "- **Finishers** (what a thread's yes does, a target's `finish`): %s\n", codeList(c.finishers))
	fmt.Fprintf(b, "- **Checks** (of a field, a target field's `check`): %s\n", codeList(c.checks))
}

func writeTools(b *bytes.Buffer, tools []tool, unresolved []string) {
	b.WriteString("\n## Internal tools\n\n| Tool | Skill | In |\n|---|---|---|\n")
	for _, t := range tools {
		fmt.Fprintf(b, "| `%s` | %s | `%s` |\n", t.name, cell(t.skills), t.file)
	}
	if len(unresolved) > 0 {
		b.WriteString("\nTools whose name is made at run time, not a constant, so not listed above: in ")
		b.WriteString(codeList(uniqueSorted(unresolved)))
		b.WriteString(".\n")
	}
}

func uniqueSorted(list []string) []string {
	set := map[string]bool{}
	for _, s := range list {
		set[s] = true
	}
	return sortedSet(set)
}

// --- the skills ----------------------------------------------------------------

type skill struct {
	name, category, target string
	jobs, agents, tools    []string
}

var starDef = regexp.MustCompile(`(?m)^def ([a-z][a-z0-9_]*)\(`)

func readSkills(dir string) ([]skill, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name(), "SKILL.md"))
		if err != nil {
			continue // a folder without a skill
		}
		front, ok := frontMatter(string(raw))
		if !ok {
			return nil, fmt.Errorf("%s/SKILL.md: no front matter", e.Name())
		}
		var m struct {
			Name     string `yaml:"name"`
			Metadata struct {
				Mira struct {
					Category string `yaml:"category"`
					Target   *struct {
						Bound  string `yaml:"bound"`
						Finish any    `yaml:"finish"`
						Plan   bool   `yaml:"plan"`
					} `yaml:"target"`
					Jobs   map[string]any `yaml:"jobs"`
					Agents map[string]any `yaml:"agents"`
				} `yaml:"mira"`
			} `yaml:"metadata"`
		}
		if err := yaml.Unmarshal([]byte(front), &m); err != nil {
			return nil, fmt.Errorf("%s/SKILL.md: %w", e.Name(), err)
		}
		s := skill{name: m.Name, category: m.Metadata.Mira.Category}
		if s.name == "" {
			s.name = e.Name()
		}
		if t := m.Metadata.Mira.Target; t != nil {
			var parts []string
			if t.Plan {
				parts = append(parts, "plan")
			}
			switch f := t.Finish.(type) {
			case string:
				parts = append(parts, "finish "+f)
			case map[string]any:
				if a, ok := f["action"].(string); ok {
					parts = append(parts, "finish the action "+a)
				}
			}
			if t.Bound != "" {
				parts = append(parts, "bound to the "+t.Bound)
			}
			s.target = "yes"
			if len(parts) > 0 {
				s.target = strings.Join(parts, ", ")
			}
		}
		s.jobs = sortedKeys(m.Metadata.Mira.Jobs)
		s.agents = sortedKeys(m.Metadata.Mira.Agents)
		if star, err := os.ReadFile(filepath.Join(dir, e.Name(), "tools.star")); err == nil {
			for _, d := range starDef.FindAllStringSubmatch(string(star), -1) {
				s.tools = append(s.tools, s.name+"__"+d[1])
			}
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out, nil
}

func frontMatter(s string) (string, bool) {
	if !strings.HasPrefix(s, "---\n") {
		return "", false
	}
	end := strings.Index(s[4:], "\n---")
	if end < 0 {
		return "", false
	}
	return s[4 : 4+end], true
}

func writeSkills(b *bytes.Buffer, skills []skill) {
	b.WriteString("\n## Skills\n\n| Skill | Category | Target | Jobs | Agents | Starlark tools |\n|---|---|---|---|---|---|\n")
	for _, s := range skills {
		fmt.Fprintf(b, "| `%s` | %s | %s | %s | %s | %s |\n", s.name, cell(s.category), cell(s.target),
			codeList(s.jobs), codeList(s.agents), codeList(s.tools))
	}
}

// --- helpers -------------------------------------------------------------------

func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

func codeList(list []string) string {
	if len(list) == 0 {
		return ""
	}
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = "`" + s + "`"
	}
	return strings.Join(out, ", ")
}

func sortedSet(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
