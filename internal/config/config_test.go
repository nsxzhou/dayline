package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissingIsZero(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Library != "" {
		t.Errorf("缺失文件的配置 = %+v", c)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	ratio := 0.42
	want := Config{
		Library: "/Users/me/Documents/Dayline", Language: "en", TimeFormat: "12",
		LastExportUnix: 1700000000000, EdgeSide: "left", EdgeYRatio: &ratio, EdgeDisplayID: 2,
	}
	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Library != want.Library || got.Language != want.Language || got.TimeFormat != want.TimeFormat ||
		got.LastExportUnix != want.LastExportUnix || got.EdgeSide != want.EdgeSide ||
		got.EdgeDisplayID != want.EdgeDisplayID || got.EdgeYRatio == nil || *got.EdgeYRatio != ratio {
		t.Errorf("读回 %+v，想要 %+v", got, want)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"library"`) {
		t.Errorf("配置文件内容 = %s", b)
	}
}

func TestLoadCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("损坏的配置被当成了默认值")
	}
}
