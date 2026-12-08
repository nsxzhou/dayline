package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Violation describes a static invariant failure detected by daylint.
type Violation struct {
	Pos     token.Position
	Rule    string
	Message string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s: [%s] %s", v.Pos.String(), v.Rule, v.Message)
}

var (
	domainGlossaryPkgs = map[string]bool{
		"model":   true,
		"app":     true,
		"library": true,
		"store":   true,
	}

	avoidSingleTokens = map[string]string{
		"vault":      "Library",
		"vaults":     "Library",
		"repository": "Library",
		"note":       "Entry",
		"notes":      "Entry",
		"item":       "Entry",
		"items":      "Entry",
		"category":   "Tag",
		"categories": "Tag",
		"label":      "Tag",
		"labels":     "Tag",
		"media":      "Attachment",
		"asset":      "Attachment",
		"assets":     "Attachment",
		"feed":       "Timeline",
		"feeds":      "Timeline",
		"garbage":    "Recycle bin / Trash",
		"sidebar":    "Edge rail / Edge panel",
		"sidebars":   "Edge rail / Edge panel",
		"container":  "Host",
		"containers": "Host",
	}

	avoidCompoundPattern = regexp.MustCompile(`(?i)\b(check[_\s-]?in|day[_\s-]?file|daily[_\s-]?note|editor[_\s-]?box|input[_\s-]?box|note[_\s-]?editor)s?\b`)
	wordSplitRe          = regexp.MustCompile(`[A-Za-z][a-z0-9]*|[0-9]+`)
	commentWordRe        = regexp.MustCompile(`[A-Za-z][A-Za-z0-9_-]*`)
	jsonTagRe            = regexp.MustCompile(`json:"([^",]+)`)

	epochMsPkgs = map[string]bool{
		"model":   true,
		"app":     true,
		"library": true,
		"store":   true,
		"view":    true,
	}

	sensitiveVarNames = map[string]bool{
		"body":         true,
		"rawbody":      true,
		"entry":        true,
		"originalname": true,
		"relpath":      true,
	}

	viewForbiddenOSCalls = map[string]bool{
		"ReadFile":  true,
		"WriteFile": true,
		"Open":      true,
		"OpenFile":  true,
		"Create":    true,
		"Remove":    true,
		"RemoveAll": true,
		"Rename":    true,
		"Mkdir":     true,
		"MkdirAll":  true,
	}
)

func main() {
	flag.Parse()
	targets := flag.Args()
	if len(targets) == 0 {
		targets = []string{"./..."}
	}

	dirs, err := expandTargets(targets)
	if err != nil {
		fmt.Fprintf(os.Stderr, "daylint: %v\n", err)
		os.Exit(2)
	}

	var all []Violation
	for _, dir := range dirs {
		vs, err := checkDir(dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "daylint: %v\n", err)
			os.Exit(2)
		}
		all = append(all, vs...)
	}

	if len(all) > 0 {
		for _, v := range all {
			fmt.Fprintln(os.Stderr, v.String())
		}
		os.Exit(1)
	}
}

func expandTargets(targets []string) ([]string, error) {
	seen := make(map[string]bool)
	var dirs []string

	for _, t := range targets {
		recursive := strings.HasSuffix(t, "/...") || t == "..."
		root := strings.TrimSuffix(t, "/...")
		if root == "..." || root == "" {
			root = "."
		}
		absRoot, err := filepath.Abs(root)
		if err != nil {
			return nil, err
		}
		if !recursive {
			if !seen[absRoot] {
				seen[absRoot] = true
				dirs = append(dirs, absRoot)
			}
			continue
		}
		err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !d.IsDir() {
				return nil
			}
			base := d.Name()
			if base == ".git" || base == ".mygo" || base == ".oil-ui" || base == "build" || base == "dist" || base == "testdata" {
				return filepath.SkipDir
			}
			entries, err := os.ReadDir(path)
			if err != nil {
				return err
			}
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
					if !seen[path] {
						seen[path] = true
						dirs = append(dirs, path)
					}
					break
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	slices.Sort(dirs)
	return dirs, nil
}

func checkDir(dir string) ([]Violation, error) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	pkgRel := filepath.ToSlash(dir)
	pkgBase := filepath.Base(dir)

	var vs []Violation
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		full := filepath.Join(dir, e.Name())
		f, err := parser.ParseFile(fset, full, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}

		isStore := strings.HasSuffix(pkgRel, "/internal/store")
		isView := strings.HasSuffix(pkgRel, "/internal/view")

		vs = append(vs, checkNoDBLeak(fset, f, isStore)...)
		if epochMsPkgs[pkgBase] && strings.Contains(pkgRel, "/internal/") {
			vs = append(vs, checkNoEpochMsInAPI(fset, f)...)
		}
		if isView {
			vs = append(vs, checkViewPurity(fset, f, e.Name() == "theme.go")...)
		}
		vs = append(vs, checkPrivacyLogs(fset, f)...)
		if domainGlossaryPkgs[pkgBase] && strings.Contains(pkgRel, "/internal/") {
			vs = append(vs, checkGlossaryTerms(fset, f)...)
		}
	}
	return vs, nil
}

func checkNoDBLeak(fset *token.FileSet, f *ast.File, isStore bool) []Violation {
	var vs []Violation
	if !isStore {
		for _, imp := range f.Imports {
			pkg := strings.Trim(imp.Path.Value, `"`)
			if pkg == "database/sql" || pkg == "github.com/egoist/mygo/plugins/sqlite" {
				vs = append(vs, Violation{
					Pos:     fset.Position(imp.Pos()),
					Rule:    "no-db-leak-in-domain",
					Message: fmt.Sprintf("only internal/store may import storage driver %q", pkg),
				})
			}
		}
	}

	// Ensure exported declarations across all packages (including store) never leak sqlite.Rows, sqlite.DB, or sql.Null*.
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			for _, fld := range allTypeFields(d.Type) {
				if bad := forbiddenDBType(fld.Type); bad != "" {
					vs = append(vs, Violation{
						Pos:     fset.Position(fld.Pos()),
						Rule:    "no-db-leak-in-domain",
						Message: fmt.Sprintf("exported function %s must not expose %s", d.Name.Name, bad),
					})
				}
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok || st.Fields == nil {
					continue
				}
				for _, fld := range st.Fields.List {
					exportedField := len(fld.Names) == 0
					for _, nm := range fld.Names {
						if nm.IsExported() {
							exportedField = true
						}
					}
					if !exportedField {
						continue
					}
					if bad := forbiddenDBType(fld.Type); bad != "" {
						vs = append(vs, Violation{
							Pos:     fset.Position(fld.Pos()),
							Rule:    "no-db-leak-in-domain",
							Message: fmt.Sprintf("exported struct %s must not expose %s", ts.Name.Name, bad),
						})
					}
				}
			}
		}
	}
	return vs
}

func checkNoEpochMsInAPI(fset *token.FileSet, f *ast.File) []Violation {
	var vs []Violation
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			for _, fld := range allTypeFields(d.Type) {
				if !isIntLike(fld.Type) {
					continue
				}
				for _, nm := range fld.Names {
					if looksLikeEpochField(nm.Name) {
						vs = append(vs, Violation{
							Pos:     fset.Position(nm.Pos()),
							Rule:    "no-epoch-ms-in-api",
							Message: fmt.Sprintf("exported func %s uses integer timestamp %q; pass time.Time between layers", d.Name.Name, nm.Name),
						})
					}
				}
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok || st.Fields == nil {
					continue
				}
				for _, fld := range st.Fields.List {
					if !isIntLike(fld.Type) {
						continue
					}
					for _, nm := range fld.Names {
						if nm.IsExported() && looksLikeEpochField(nm.Name) {
							vs = append(vs, Violation{
								Pos:     fset.Position(nm.Pos()),
								Rule:    "no-epoch-ms-in-api",
								Message: fmt.Sprintf("exported field %s.%s uses integer timestamp; use time.Time across layers", ts.Name.Name, nm.Name),
							})
						}
					}
				}
			}
		}
	}
	return vs
}

func checkViewPurity(fset *token.FileSet, f *ast.File, isThemeFile bool) []Violation {
	var vs []Violation
	styleAliases := make(map[string]bool)
	uiAliases := make(map[string]bool)
	for _, imp := range f.Imports {
		pkg := strings.Trim(imp.Path.Value, `"`)
		var alias string
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		switch pkg {
		case "github.com/egoist/mygo/style":
			if alias == "" {
				alias = "style"
			}
			if alias != "_" && alias != "." {
				styleAliases[alias] = true
			}
		case "github.com/egoist/mygo/ui":
			if alias == "" {
				alias = "ui"
			}
			if alias != "_" && alias != "." {
				uiAliases[alias] = true
			}
		}
	}

	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			vs = append(vs, Violation{
				Pos:     fset.Position(x.Pos()),
				Rule:    "view-no-io-or-goroutine",
				Message: "internal/view must not spawn goroutines; dispatch async work through app.Actions",
			})
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if id.Name == "os" && viewForbiddenOSCalls[sel.Sel.Name] {
				vs = append(vs, Violation{
					Pos:     fset.Position(x.Pos()),
					Rule:    "view-no-io-or-goroutine",
					Message: fmt.Sprintf("internal/view must not perform file I/O (%s.%s)", id.Name, sel.Sel.Name),
				})
			}
			if id.Name == "time" && sel.Sel.Name == "Sleep" {
				vs = append(vs, Violation{
					Pos:     fset.Position(x.Pos()),
					Rule:    "view-no-io-or-goroutine",
					Message: "internal/view must not block with time.Sleep",
				})
			}
			if id.Name == "exec" && strings.HasPrefix(sel.Sel.Name, "Command") {
				vs = append(vs, Violation{
					Pos:     fset.Position(x.Pos()),
					Rule:    "view-no-io-or-goroutine",
					Message: "internal/view must not spawn OS commands",
				})
			}
			if !isThemeFile && (styleAliases[id.Name] || uiAliases[id.Name]) && isForbiddenColorCall(sel.Sel.Name, x.Args) {
				vs = append(vs, Violation{
					Pos:     fset.Position(x.Pos()),
					Rule:    "view-theme-only-colors",
					Message: fmt.Sprintf("hardcoded color %s.%s outside theme.go; read tokens from Palette/Theme", id.Name, sel.Sel.Name),
				})
			}
		case *ast.CompositeLit:
			if !isThemeFile && (isSelectorNamed(x.Type, "color", "RGBA") || isSelectorNamed(x.Type, "color", "NRGBA")) {
				vs = append(vs, Violation{
					Pos:     fset.Position(x.Pos()),
					Rule:    "view-theme-only-colors",
					Message: "hardcoded color literal outside theme.go; use theme Palette tokens",
				})
			}
		}
		return true
	})
	return vs
}

func isForbiddenColorCall(name string, args []ast.Expr) bool {
	switch name {
	case "Hex", "ParseHex", "RGB", "Oklch", "P3", "LightDark":
		return true
	case "RGBA":
		return !isBlackAlphaRGBA(args)
	}
	return false
}

func checkPrivacyLogs(fset *token.FileSet, f *ast.File) []Violation {
	var vs []Violation
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !isLogCall(sel.X, sel.Sel.Name) {
			return true
		}
		for _, arg := range call.Args {
			if name := sensitiveIdentName(arg); name != "" {
				vs = append(vs, Violation{
					Pos:     fset.Position(arg.Pos()),
					Rule:    "privacy-no-body-log",
					Message: fmt.Sprintf("do not log personal record/file content (%q)", name),
				})
			}
		}
		return true
	})
	return vs
}

func checkGlossaryTerms(fset *token.FileSet, f *ast.File) []Violation {
	var vs []Violation
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.IsExported() {
				if hit, repl := matchAvoidIdentifier(d.Name.Name); hit != "" {
					vs = append(vs, Violation{
						Pos:     fset.Position(d.Name.Pos()),
						Rule:    "glossary-term",
						Message: fmt.Sprintf("avoid %q in exported symbol %q (use %s)", hit, d.Name.Name, repl),
					})
				}
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if !s.Name.IsExported() {
						continue
					}
					if hit, repl := matchAvoidIdentifier(s.Name.Name); hit != "" {
						vs = append(vs, Violation{
							Pos:     fset.Position(s.Name.Pos()),
							Rule:    "glossary-term",
							Message: fmt.Sprintf("avoid %q in exported type %q (use %s)", hit, s.Name.Name, repl),
						})
					}
					if st, ok := s.Type.(*ast.StructType); ok && st.Fields != nil {
						for _, fld := range st.Fields.List {
							for _, fn := range fld.Names {
								if !fn.IsExported() {
									continue
								}
								if hit, repl := matchAvoidIdentifier(fn.Name); hit != "" {
									vs = append(vs, Violation{
										Pos:     fset.Position(fn.Pos()),
										Rule:    "glossary-term",
										Message: fmt.Sprintf("avoid %q in struct field %q (use %s)", hit, fn.Name, repl),
									})
								}
							}
							if fld.Tag != nil {
								if m := jsonTagRe.FindStringSubmatch(fld.Tag.Value); len(m) == 2 && m[1] != "-" {
									if hit, repl := matchAvoidIdentifier(m[1]); hit != "" {
										vs = append(vs, Violation{
											Pos:     fset.Position(fld.Tag.Pos()),
											Rule:    "glossary-term",
											Message: fmt.Sprintf("avoid %q in json tag %q (use %s)", hit, m[1], repl),
										})
									}
								}
							}
						}
					}
				case *ast.ValueSpec:
					for _, nm := range s.Names {
						if nm.IsExported() {
							if hit, repl := matchAvoidIdentifier(nm.Name); hit != "" {
								vs = append(vs, Violation{
									Pos:     fset.Position(nm.Pos()),
									Rule:    "glossary-term",
									Message: fmt.Sprintf("avoid %q in exported value %q (use %s)", hit, nm.Name, repl),
								})
							}
						}
					}
				}
			}
		}
	}

	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if hit, repl := matchAvoidComment(c.Text); hit != "" {
				vs = append(vs, Violation{
					Pos:     fset.Position(c.Pos()),
					Rule:    "glossary-term",
					Message: fmt.Sprintf("avoid %q in comment (use %s)", hit, repl),
				})
			}
		}
	}
	return vs
}

func matchAvoidIdentifier(ident string) (string, string) {
	if avoidCompoundPattern.MatchString(ident) {
		return avoidCompoundPattern.FindString(ident), "canonical domain term"
	}
	for _, p := range strings.Split(ident, "_") {
		for _, tok := range wordSplitRe.FindAllString(p, -1) {
			if repl, ok := avoidSingleTokens[strings.ToLower(tok)]; ok {
				return tok, repl
			}
		}
	}
	return "", ""
}

func matchAvoidComment(text string) (string, string) {
	if avoidCompoundPattern.MatchString(text) {
		return avoidCompoundPattern.FindString(text), "canonical domain term"
	}
	for _, w := range commentWordRe.FindAllString(text, -1) {
		if repl, ok := avoidSingleTokens[strings.ToLower(w)]; ok {
			return w, repl
		}
	}
	return "", ""
}

func allTypeFields(ft *ast.FuncType) []*ast.Field {
	var out []*ast.Field
	if ft.Params != nil {
		out = append(out, ft.Params.List...)
	}
	if ft.Results != nil {
		out = append(out, ft.Results.List...)
	}
	return out
}

func forbiddenDBType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return forbiddenDBType(t.X)
	case *ast.ArrayType:
		return forbiddenDBType(t.Elt)
	case *ast.SelectorExpr:
		id, ok := t.X.(*ast.Ident)
		if !ok {
			return ""
		}
		if id.Name == "sqlite" && (t.Sel.Name == "Rows" || t.Sel.Name == "DB") {
			return id.Name + "." + t.Sel.Name
		}
		if id.Name == "sql" && (strings.HasPrefix(t.Sel.Name, "Null") || t.Sel.Name == "Tx" || t.Sel.Name == "DB") {
			return id.Name + "." + t.Sel.Name
		}
	}
	return ""
}

func isIntLike(expr ast.Expr) bool {
	id, ok := expr.(*ast.Ident)
	return ok && (id.Name == "int64" || id.Name == "int")
}

func looksLikeEpochField(name string) bool {
	low := strings.ToLower(name)
	return strings.Contains(low, "unix") ||
		strings.Contains(low, "millis") ||
		strings.Contains(low, "epoch") ||
		strings.HasSuffix(low, "ms")
}

func isBlackAlphaRGBA(args []ast.Expr) bool {
	if len(args) != 4 {
		return false
	}
	for _, arg := range args[:3] {
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.INT || lit.Value != "0" {
			return false
		}
	}
	return true
}

func isSelectorNamed(expr ast.Expr, pkg, name string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg && sel.Sel.Name == name
}

func isLogCall(recv ast.Expr, method string) bool {
	id, ok := recv.(*ast.Ident)
	if !ok {
		return false
	}
	low := strings.ToLower(id.Name)
	if low != "log" && low != "slog" && !strings.Contains(low, "logger") {
		return false
	}
	switch method {
	case "Print", "Printf", "Println", "Fatal", "Fatalf", "Fatalln", "Info", "Warn", "Error", "Debug", "LogAttrs":
		return true
	}
	return false
}

func sensitiveIdentName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		if sensitiveVarNames[strings.ToLower(e.Name)] {
			return e.Name
		}
	case *ast.SelectorExpr:
		if sensitiveVarNames[strings.ToLower(e.Sel.Name)] {
			return e.Sel.Name
		}
	}
	return ""
}
