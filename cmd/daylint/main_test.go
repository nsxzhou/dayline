package main

import (
	"go/parser"
	"go/token"
	"testing"
)

func checkSource(t *testing.T, pkgRel, fileName, src string) []Violation {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, fileName, src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var vs []Violation
	vs = append(vs, checkNoDBLeak(fset, f, pkgRel == "internal/store")...)
	vs = append(vs, checkNoEpochMsInAPI(fset, f)...)
	if pkgRel == "internal/view" {
		vs = append(vs, checkViewPurity(fset, f, fileName == "theme.go")...)
	}
	vs = append(vs, checkPrivacyLogs(fset, f)...)
	if pkgRel == "internal/model" || pkgRel == "internal/app" || pkgRel == "internal/store" || pkgRel == "internal/library" {
		vs = append(vs, checkGlossaryTerms(fset, f)...)
	}
	return vs
}

func hasRule(vs []Violation, rule string) bool {
	for _, v := range vs {
		if v.Rule == rule {
			return true
		}
	}
	return false
}

func TestNoDBLeakAndEpochMs(t *testing.T) {
	badApp := `package app
import "github.com/egoist/mygo/plugins/sqlite"
func ListEntries(createdMillis int64) sqlite.Rows { return sqlite.Rows{} }
`
	vs := checkSource(t, "internal/app", "bad.go", badApp)
	if !hasRule(vs, "no-db-leak-in-domain") {
		t.Fatalf("expected no-db-leak-in-domain, got %v", vs)
	}
	if !hasRule(vs, "no-epoch-ms-in-api") {
		t.Fatalf("expected no-epoch-ms-in-api, got %v", vs)
	}

	goodStore := `package store
import (
	"time"
	"github.com/egoist/mygo/plugins/sqlite"
)
type Store struct { db *sqlite.DB }
func (s *Store) EntryAt(at time.Time) error { return nil }
`
	if vs := checkSource(t, "internal/store", "good.go", goodStore); len(vs) != 0 {
		t.Fatalf("unexpected violation on clean store file: %v", vs)
	}
}

func TestViewPurity(t *testing.T) {
	badView := `package view
import (
	"os"
	st "github.com/egoist/mygo/style"
)
func render() {
	_, _ = os.ReadFile("x.png")
	_ = st.Hex("#FFFFFF")
	_ = st.LightDark(st.Hex("#000"), st.Hex("#FFF"))
	go func() {}()
}
`
	vs := checkSource(t, "internal/view", "timeline.go", badView)
	if !hasRule(vs, "view-no-io-or-goroutine") {
		t.Fatalf("expected view-no-io-or-goroutine, got %v", vs)
	}
	if !hasRule(vs, "view-theme-only-colors") {
		t.Fatalf("expected view-theme-only-colors, got %v", vs)
	}

	okTheme := `package view
import st "github.com/egoist/mygo/style"
func buildPalette() { _ = st.Hex("#FFFFFF") }
`
	if vs := checkSource(t, "internal/view", "theme.go", okTheme); len(vs) != 0 {
		t.Fatalf("unexpected violation in theme.go: %v", vs)
	}
}

func TestPrivacyLogAndGlossaryTerms(t *testing.T) {
	badModel := `package app
import "log"
// ExportVaultNotes loads sidebar notes.
type NoteItem struct {
	Category string
}
func SaveNote(body string) {
	log.Printf("saving %s", body)
}
`
	vs := checkSource(t, "internal/app", "bad_glossary.go", badModel)
	if !hasRule(vs, "privacy-no-body-log") {
		t.Fatalf("expected privacy-no-body-log, got %v", vs)
	}
	if !hasRule(vs, "glossary-term") {
		t.Fatalf("expected glossary-term, got %v", vs)
	}
}
