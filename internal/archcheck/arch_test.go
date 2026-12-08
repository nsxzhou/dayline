package archcheck

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	// Package lives at <repo>/internal/archcheck.
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("failed to resolve repo root from %s: %v", wd, err)
	}
	return root
}

func TestPackageDependencyBoundaries(t *testing.T) {
	root := repoRoot(t)
	const modPrefix = "github.com/nsxzhou/dayline/"

	fset := token.NewFileSet()
	for _, goRoot := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, goRoot), func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				base := d.Name()
				if base == "build" || base == ".mygo" || base == ".oil-ui" || base == "testdata" {
					return filepath.SkipDir
				}
				relDir, _ := filepath.Rel(root, path)
				relDirSlash := filepath.ToSlash(relDir)
				if strings.HasPrefix(relDirSlash, "internal/") && (base == "timeline" || base == "ui") {
					t.Errorf("forbidden internal package name %q at %s (keep view instead of ui; avoid timeline collision with ui.Timeline)", base, relDirSlash)
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				return fmt.Errorf("parse %s: %w", path, err)
			}
			rel, _ := filepath.Rel(root, path)
			relSlash := filepath.ToSlash(rel)

			for _, imp := range f.Imports {
				pkgPath := strings.Trim(imp.Path.Value, `"`)
				if strings.Contains(pkgPath, "webview") {
					t.Errorf("%s imports banned webview package %q (ADR-0001 native Go UI)", relSlash, pkgPath)
				}
				if pkgPath == modPrefix+"devtools" || strings.HasPrefix(pkgPath, modPrefix+"devtools/") {
					t.Errorf("%s must not import devtools %q", relSlash, pkgPath)
				}

				switch {
				case strings.HasPrefix(relSlash, "internal/model/"):
					firstSeg := strings.Split(pkgPath, "/")[0]
					if strings.Contains(firstSeg, ".") && pkgPath != "golang.org/x/text/unicode/norm" {
						t.Errorf("%s (model) must only import stdlib + unicode/norm, got %q", relSlash, pkgPath)
					}
					if strings.HasPrefix(pkgPath, modPrefix) {
						t.Errorf("%s (model) must not import internal package %q", relSlash, pkgPath)
					}
				case strings.HasPrefix(relSlash, "internal/id/"):
					firstSeg := strings.Split(pkgPath, "/")[0]
					if strings.Contains(firstSeg, ".") && pkgPath != "github.com/google/uuid" {
						t.Errorf("%s (id) must only import stdlib + google/uuid, got %q", relSlash, pkgPath)
					}
					if strings.HasPrefix(pkgPath, modPrefix) {
						t.Errorf("%s (id) must not import internal package %q", relSlash, pkgPath)
					}
				case strings.HasPrefix(relSlash, "internal/config/"):
					firstSeg := strings.Split(pkgPath, "/")[0]
					if strings.Contains(firstSeg, ".") {
						t.Errorf("%s (config) must only import Go stdlib, got %q", relSlash, pkgPath)
					}
				case strings.HasPrefix(relSlash, "internal/store/"):
					if strings.HasPrefix(pkgPath, modPrefix+"internal/library") ||
						strings.HasPrefix(pkgPath, modPrefix+"internal/app") ||
						strings.HasPrefix(pkgPath, modPrefix+"internal/view") ||
						strings.HasPrefix(pkgPath, modPrefix+"cmd/") ||
						strings.HasPrefix(pkgPath, "github.com/egoist/mygo/ui") ||
						strings.HasPrefix(pkgPath, "github.com/egoist/mygo/style") {
						t.Errorf("%s (store) violates inward dependency DAG by importing %q", relSlash, pkgPath)
					}
				case strings.HasPrefix(relSlash, "internal/library/"):
					if strings.HasPrefix(pkgPath, modPrefix+"internal/store") ||
						strings.HasPrefix(pkgPath, modPrefix+"internal/app") ||
						strings.HasPrefix(pkgPath, modPrefix+"internal/view") ||
						strings.HasPrefix(pkgPath, modPrefix+"cmd/") ||
						strings.HasPrefix(pkgPath, "github.com/egoist/mygo/ui") ||
						strings.HasPrefix(pkgPath, "github.com/egoist/mygo/style") ||
						pkgPath == "github.com/egoist/mygo/plugins/sqlite" {
						t.Errorf("%s (library) violates inward dependency DAG by importing %q", relSlash, pkgPath)
					}
				case strings.HasPrefix(relSlash, "internal/app/"):
					if strings.HasPrefix(pkgPath, modPrefix+"internal/view") ||
						strings.HasPrefix(pkgPath, modPrefix+"cmd/") ||
						strings.HasPrefix(pkgPath, "github.com/egoist/mygo/ui") ||
						strings.HasPrefix(pkgPath, "github.com/egoist/mygo/style") ||
						pkgPath == "github.com/egoist/mygo/plugins/sqlite" {
						t.Errorf("%s (app) must stay decoupled from view/UI/sqlite (%q)", relSlash, pkgPath)
					}
				case strings.HasPrefix(relSlash, "internal/view/"):
					if strings.HasPrefix(pkgPath, modPrefix+"internal/store") ||
						strings.HasPrefix(pkgPath, modPrefix+"internal/library") ||
						strings.HasPrefix(pkgPath, modPrefix+"cmd/") ||
						pkgPath == "github.com/egoist/mygo/plugins/sqlite" {
						t.Errorf("%s (view) must not import store/library/sqlite (%q)", relSlash, pkgPath)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", goRoot, err)
		}
	}
}

func TestAllowedDirectDependencies(t *testing.T) {
	root := repoRoot(t)
	modRaw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	allowed := map[string]bool{
		"github.com/egoist/mygo": true,
		"github.com/google/uuid": true,
		"golang.org/x/image":     true,
		"golang.org/x/text":      true,
	}

	inRequire := false
	for _, line := range strings.Split(string(modRaw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "require (" {
			inRequire = true
			continue
		}
		if inRequire && trimmed == ")" {
			inRequire = false
			continue
		}
		var reqLine string
		if inRequire {
			reqLine = trimmed
		} else if strings.HasPrefix(trimmed, "require ") && !strings.Contains(trimmed, "(") {
			reqLine = strings.TrimSpace(strings.TrimPrefix(trimmed, "require "))
		}
		if reqLine == "" || strings.HasPrefix(reqLine, "//") || strings.Contains(reqLine, "// indirect") {
			continue
		}
		fields := strings.Fields(reqLine)
		if len(fields) < 2 {
			continue
		}
		modPath := fields[0]
		if strings.Contains(modPath, "webview") {
			t.Fatalf("go.mod must never depend on webview package %q", modPath)
		}
		if !allowed[modPath] {
			t.Errorf("unregistered direct dependency %q in go.mod; justify stdlib inadequacy or update allowed list deliberately", modPath)
		}
	}
}

func TestStoreMigrationAndSoftDeleteInvariants(t *testing.T) {
	root := repoRoot(t)

	// 1. store.go must enforce WAL, synchronous=NORMAL, foreign_keys=ON.
	storeBytes, err := os.ReadFile(filepath.Join(root, "internal/store/store.go"))
	if err != nil {
		t.Fatalf("read internal/store/store.go: %v", err)
	}
	storeSrc := string(storeBytes)
	for _, pragma := range []string{"PRAGMA journal_mode=WAL", "PRAGMA synchronous=NORMAL", "PRAGMA foreign_keys=ON"} {
		if !strings.Contains(storeSrc, pragma) {
			t.Fatalf("internal/store/store.go missing required durability pragma %q", pragma)
		}
	}

	// 2. migrations slice versions must be strictly 1..N.
	migPath := filepath.Join(root, "internal/store/migrate.go")
	fset := token.NewFileSet()
	migFile, err := parser.ParseFile(fset, migPath, nil, 0)
	if err != nil {
		t.Fatalf("parse migrate.go: %v", err)
	}
	var versions []int
	ast.Inspect(migFile, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok || len(vs.Names) == 0 || vs.Names[0].Name != "migrations" || len(vs.Values) == 0 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, elt := range cl.Elts {
			item, ok := elt.(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, field := range item.Elts {
				kv, ok := field.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				id, ok := kv.Key.(*ast.Ident)
				if !ok || id.Name != "Version" {
					continue
				}
				lit, ok := kv.Value.(*ast.BasicLit)
				if !ok {
					continue
				}
				v, err := strconv.Atoi(lit.Value)
				if err == nil {
					versions = append(versions, v)
				}
			}
		}
		return false
	})
	if len(versions) == 0 {
		t.Fatalf("could not locate migrations slice in internal/store/migrate.go")
	}
	for i, v := range versions {
		if v != i+1 {
			t.Fatalf("migrations[%d].Version = %d, expected contiguous %d", i, v, i+1)
		}
	}

	// 3. Every query/update/delete touching entries table outside PK Entry() and CreateEntry() must filter deleted_at (directly or via a helper in store).
	storeEntriesRe := regexp.MustCompile(`(?i)\b(from|update|join)\s+entries\b`)
	entries, err := os.ReadDir(filepath.Join(root, "internal/store"))
	if err != nil {
		t.Fatalf("readdir internal/store: %v", err)
	}
	funcSQL := make(map[string]string)
	funcCallees := make(map[string][]string)
	type funcInfo struct {
		file string
		name string
	}
	var inspected []funcInfo
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") || e.Name() == "migrate.go" {
			continue
		}
		p := filepath.Join(root, "internal/store", e.Name())
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", e.Name(), err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			var lits []string
			var calls []string
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.BasicLit:
					if x.Kind == token.STRING {
						if s, err := strconv.Unquote(x.Value); err == nil {
							lits = append(lits, s)
						}
					}
				case *ast.CallExpr:
					if id, ok := x.Fun.(*ast.Ident); ok {
						calls = append(calls, id.Name)
					} else if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
						calls = append(calls, sel.Sel.Name)
					}
				}
				return true
			})
			funcSQL[fn.Name.Name] = strings.ToLower(strings.Join(lits, " "))
			funcCallees[fn.Name.Name] = calls
			inspected = append(inspected, funcInfo{file: e.Name(), name: fn.Name.Name})
		}
	}
	for _, fi := range inspected {
		if fi.name == "Entry" || fi.name == "CreateEntry" {
			continue
		}
		joined := funcSQL[fi.name]
		if !storeEntriesRe.MatchString(joined) {
			continue
		}
		hasDeletedAt := strings.Contains(joined, "deleted_at")
		if !hasDeletedAt {
			for _, c := range funcCallees[fi.name] {
				if strings.Contains(funcSQL[c], "deleted_at") {
					hasDeletedAt = true
					break
				}
			}
		}
		if !hasDeletedAt {
			t.Errorf("%s func %s touches entries SQL without filtering deleted_at", fi.file, fi.name)
		}
	}
}

func TestLocalesParityAndCatalog(t *testing.T) {
	root := repoRoot(t)
	enRaw, err := os.ReadFile(filepath.Join(root, "locales/en.json"))
	if err != nil {
		t.Fatalf("read locales/en.json: %v", err)
	}
	zhRaw, err := os.ReadFile(filepath.Join(root, "locales/zh-Hans.json"))
	if err != nil {
		t.Fatalf("read locales/zh-Hans.json: %v", err)
	}
	genRaw, err := os.ReadFile(filepath.Join(root, "locales/catalog_gen.go"))
	if err != nil {
		t.Fatalf("read locales/catalog_gen.go: %v", err)
	}
	genSrc := string(genRaw)

	var enMap, zhMap map[string]any
	if err := json.Unmarshal(enRaw, &enMap); err != nil {
		t.Fatalf("unmarshal en.json: %v", err)
	}
	if err := json.Unmarshal(zhRaw, &zhMap); err != nil {
		t.Fatalf("unmarshal zh-Hans.json: %v", err)
	}

	for k, v := range enMap {
		if strings.HasPrefix(k, "@") {
			continue
		}
		zv, ok := zhMap[k]
		if !ok {
			t.Errorf("locales key %q exists in en.json but missing in zh-Hans.json", k)
			continue
		}
		es, _ := v.(string)
		zs, _ := zv.(string)
		if strings.TrimSpace(es) == "" || strings.TrimSpace(zs) == "" {
			t.Errorf("locales key %q has empty translation (en=%q, zh=%q)", k, es, zs)
		}
		if !strings.Contains(genSrc, `"`+k+`"`) {
			t.Errorf("locales key %q missing from locales/catalog_gen.go (run `go tool mygo generate`)", k)
		}
	}
	for k := range zhMap {
		if strings.HasPrefix(k, "@") {
			continue
		}
		if _, ok := enMap[k]; !ok {
			t.Errorf("locales key %q exists in zh-Hans.json but missing in en.json", k)
		}
	}
}

func TestSurvivingDocsHaveValidLinks(t *testing.T) {
	root := repoRoot(t)
	makeData, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatalf("read Makefile: %v", err)
	}
	makeSrc := string(makeData)

	linkRe := regexp.MustCompile(`\[[^\]]+\]\(([^)#?\s]+)(?:#[^)\s]+)?\)`)
	makeTargetRe := regexp.MustCompile("`make ([a-zA-Z0-9_-]+)`")

	var docs []string
	for _, candidate := range []string{"README.md", "AGENTS.md", "GLOSSARY.md"} {
		full := filepath.Join(root, candidate)
		if _, err := os.Stat(full); err == nil {
			docs = append(docs, full)
		}
	}
	adrNumRe := regexp.MustCompile(`^(\d{4})-[a-z0-9-]+\.md$`)
	seenADRs := make(map[string]string)
	adrDir := filepath.Join(root, "docs/adr")
	if _, err := os.Stat(adrDir); err == nil {
		_ = filepath.WalkDir(adrDir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
				docs = append(docs, path)
				rel, _ := filepath.Rel(root, path)
				relSlash := filepath.ToSlash(rel)
				m := adrNumRe.FindStringSubmatch(d.Name())
				if len(m) != 2 {
					t.Errorf("%s does not match ADR filename format NNNN-slug.md", relSlash)
				} else if prev, dup := seenADRs[m[1]]; dup {
					t.Errorf("duplicate ADR number %s in %s and %s", m[1], prev, relSlash)
				} else {
					seenADRs[m[1]] = relSlash
				}
			}
			return nil
		})
	}

	for _, doc := range docs {
		raw, err := os.ReadFile(doc)
		if err != nil {
			t.Fatalf("read %s: %v", doc, err)
		}
		text := string(raw)
		dir := filepath.Dir(doc)
		for _, m := range linkRe.FindAllStringSubmatch(text, -1) {
			target := m[1]
			if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			resolved := filepath.Clean(filepath.Join(dir, target))
			if _, err := os.Stat(resolved); err != nil {
				relDoc, _ := filepath.Rel(root, doc)
				t.Errorf("%s contains broken relative link %q (resolved %s)", relDoc, target, resolved)
			}
		}
		for _, m := range makeTargetRe.FindAllStringSubmatch(text, -1) {
			target := m[1]
			if !strings.Contains(makeSrc, target+":") {
				relDoc, _ := filepath.Rel(root, doc)
				t.Errorf("%s references unknown make target %q", relDoc, target)
			}
		}
	}

	// Ensure Go comments never reference deleted docs/*.md paths.
	docRefRe := regexp.MustCompile(`docs/[a-zA-Z0-9_/-]+\.md`)
	fset := token.NewFileSet()
	for _, goRoot := range []string{"cmd", "internal"} {
		_ = filepath.WalkDir(filepath.Join(root, goRoot), func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				return nil
			}
			for _, cg := range f.Comments {
				for _, c := range cg.List {
					for _, ref := range docRefRe.FindAllString(c.Text, -1) {
						if _, err := os.Stat(filepath.Join(root, ref)); err != nil {
							relGo, _ := filepath.Rel(root, path)
							t.Errorf("%s comment references missing doc %q", relGo, ref)
						}
					}
				}
			}
			return nil
		})
	}
}

func TestGlossaryMatchesDaylint(t *testing.T) {
	root := repoRoot(t)
	glossaryRaw, err := os.ReadFile(filepath.Join(root, "GLOSSARY.md"))
	if err != nil {
		if os.IsNotExist(err) {
			t.Skip("GLOSSARY.md not present")
		}
		t.Fatalf("read GLOSSARY.md: %v", err)
	}

	glossaryTerms := make(map[string]string)
	avoidLineRe := regexp.MustCompile(`^\s*_Avoid_\s*:\s*(.+?)\s*$`)
	for _, line := range strings.Split(string(glossaryRaw), "\n") {
		m := avoidLineRe.FindStringSubmatch(line)
		if len(m) != 2 {
			continue
		}
		for _, item := range strings.Split(m[1], ",") {
			rawTerm := strings.TrimSpace(item)
			if rawTerm == "" {
				continue
			}
			norm := normalizeGlossaryTerm(rawTerm)
			if norm != "" {
				glossaryTerms[norm] = rawTerm
			}
		}
	}
	if len(glossaryTerms) == 0 {
		t.Fatalf("expected at least one _Avoid_ term in GLOSSARY.md")
	}

	lintPath := filepath.Join(root, "cmd/daylint/main.go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, lintPath, nil, 0)
	if err != nil {
		t.Fatalf("parse cmd/daylint/main.go: %v", err)
	}

	lintSingle := make(map[string]bool)
	lintCompound := make(map[string]bool)
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if i >= len(vs.Values) {
					continue
				}
				switch name.Name {
				case "avoidSingleTokens":
					cl, ok := vs.Values[i].(*ast.CompositeLit)
					if !ok {
						t.Fatalf("daylint avoidSingleTokens is not a CompositeLit")
					}
					for _, elt := range cl.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						lit, ok := kv.Key.(*ast.BasicLit)
						if !ok {
							continue
						}
						key, err := strconv.Unquote(lit.Value)
						if err == nil && key != "" {
							lintSingle[strings.ToLower(key)] = true
						}
					}
				case "avoidCompoundPattern":
					call, ok := vs.Values[i].(*ast.CallExpr)
					if !ok || len(call.Args) != 1 {
						t.Fatalf("daylint avoidCompoundPattern is not a single-arg regexp call")
					}
					lit, ok := call.Args[0].(*ast.BasicLit)
					if !ok {
						t.Fatalf("daylint avoidCompoundPattern arg is not a BasicLit")
					}
					pattern, err := strconv.Unquote(lit.Value)
					if err != nil {
						t.Fatalf("unquote avoidCompoundPattern: %v", err)
					}
					inner := strings.TrimPrefix(pattern, `(?i)\b(`)
					inner = strings.TrimSuffix(inner, `)s?\b`)
					for _, part := range strings.Split(inner, "|") {
						norm := normalizeGlossaryTerm(strings.ReplaceAll(part, `[_\s-]?`, "_"))
						if norm != "" {
							lintCompound[norm] = true
						}
					}
				}
			}
		}
	}

	if len(lintSingle) == 0 || len(lintCompound) == 0 {
		t.Fatalf("failed to parse daylint avoid patterns (single=%d, compound=%d)", len(lintSingle), len(lintCompound))
	}

	for norm, rawTerm := range glossaryTerms {
		if !lintSingle[norm] && !lintCompound[norm] {
			t.Errorf("GLOSSARY.md _Avoid_ term %q (normalized %q) is not enforced in cmd/daylint/main.go", rawTerm, norm)
		}
	}

	for tok := range lintSingle {
		if _, ok := glossaryTerms[tok]; ok {
			continue
		}
		if matchesSingularInSet(tok, glossaryTerms) {
			continue
		}
		t.Errorf("daylint avoidSingleTokens entry %q has no matching _Avoid_ term in GLOSSARY.md", tok)
	}
	for tok := range lintCompound {
		if _, ok := glossaryTerms[tok]; !ok {
			t.Errorf("daylint avoidCompoundPattern entry %q has no matching _Avoid_ term in GLOSSARY.md", tok)
		}
	}
}

func matchesSingularInSet(tok string, set map[string]string) bool {
	if strings.HasSuffix(tok, "ies") {
		if _, ok := set[strings.TrimSuffix(tok, "ies")+"y"]; ok {
			return true
		}
	}
	if strings.HasSuffix(tok, "s") {
		if _, ok := set[strings.TrimSuffix(tok, "s")]; ok {
			return true
		}
	}
	return false
}

func normalizeGlossaryTerm(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, " ", "_")
	for strings.Contains(s, "__") {
		s = strings.ReplaceAll(s, "__", "_")
	}
	return strings.Trim(s, "_")
}
