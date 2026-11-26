package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"github.com/zhouzirui/dayline/internal/model"
)

func openTemp(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "dayline.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOpenSetsPragmasAndMigrates(t *testing.T) {
	ctx := context.Background()
	s := openTemp(t)

	v, err := s.Version(ctx)
	if err != nil || v != latestVersion() {
		t.Fatalf("user_version = %d (%v)，想要 %d", v, err, latestVersion())
	}
	if mode, _ := s.singleString(ctx, `PRAGMA journal_mode`); mode != "wal" {
		t.Errorf("journal_mode = %q", mode)
	}
	if n, _ := s.singleInt(ctx, `PRAGMA synchronous`); n != 1 {
		t.Errorf("synchronous = %d，想要 1", n)
	}
	if n, _ := s.singleInt(ctx, `PRAGMA foreign_keys`); n != 1 {
		t.Errorf("foreign_keys = %d，想要 1", n)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := s.Migrate(ctx); err != nil {
			t.Fatalf("第 %d 次 Migrate: %v", i+2, err)
		}
	}
	if v, _ := s.Version(ctx); v != latestVersion() {
		t.Errorf("version = %d", v)
	}
}

func TestReopenAfterDeletingDatabase(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dayline.db")
	ctx := context.Background()

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("删库后重新打开: %v", err)
	}
	defer s2.Close()
	if err := s2.Migrate(ctx); err != nil {
		t.Fatalf("删库后重建: %v", err)
	}
	if v, _ := s2.Version(ctx); v != latestVersion() {
		t.Errorf("重建后 version = %d", v)
	}
}

func TestRefusesNewerSchema(t *testing.T) {
	ctx := context.Background()
	s := openTemp(t)
	if _, err := s.db.Execute(ctx, `PRAGMA user_version = 99`); err != nil {
		t.Fatal(err)
	}
	err := s.Migrate(ctx)
	if !errors.Is(err, ErrSchemaTooNew) {
		t.Fatalf("想要 ErrSchemaTooNew，得到 %v", err)
	}
}

func TestRefusesCorruptDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dayline.db")
	if err := os.WriteFile(path, []byte("this is not a sqlite database, just garbage bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(context.Background(), path); err == nil {
		t.Fatal("损坏的库被打开了")
	}
}

func TestMigrateFromVersionOne(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dayline.db")
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	batch := make([]sqlite.Statement, 0, len(migrations[0].Statements)+1)
	for _, stmt := range migrations[0].Statements {
		batch = append(batch, sqlite.Statement{SQL: stmt})
	}
	batch = append(batch, sqlite.Statement{SQL: `PRAGMA user_version = 1`})
	if _, err := db.Transaction(ctx, batch); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.Version(ctx); v != latestVersion() {
		t.Fatalf("version = %d", v)
	}
	if err := s.SaveDraft(ctx, model.Draft{Body: "旧库", Tags: []string{"work"}, UpdatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	d, err := s.Draft(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if d.Body != "旧库" || len(d.Tags) != 1 || d.Tags[0] != "work" {
		t.Errorf("迁移后的草稿 = %+v", d)
	}
}
