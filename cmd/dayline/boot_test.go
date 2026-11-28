package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/sqlite"

	"github.com/nsxzhou/dayline/internal/config"
	"github.com/nsxzhou/dayline/internal/library"
	"github.com/nsxzhou/dayline/internal/model"
	"github.com/nsxzhou/dayline/internal/store"
)

func TestOpenSessionEmptyLibrary(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Dayline")
	sess, err := openSession(context.Background(), config.Config{Library: root})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.store.Close()

	if len(sess.state.Entries) != 0 || sess.state.Draft != "" {
		t.Errorf("空库的首屏状态 = %+v", sess.state)
	}
	if _, err := os.Stat(filepath.Join(root, "dayline.db")); err != nil {
		t.Errorf("库文件不在预期位置: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "attachments")); err != nil {
		t.Errorf("附件目录不在预期位置: %v", err)
	}
}

func TestOpenSessionLoadsEntriesAndDraft(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "Dayline")
	lib, err := library.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(ctx, lib.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	e, err := model.NewEntry("e1", time.Now(), "启动时应该看到我")
	if err != nil {
		t.Fatal(err)
	}
	tag, err := model.NormalizeTag("Work")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateEntry(ctx, e, []model.TagKey{tag}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveDraft(ctx, model.Draft{Body: "写到一半", Tags: []string{"Life"}, UpdatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	sess, err := openSession(ctx, config.Config{Library: root})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.store.Close()
	if len(sess.state.Entries) != 1 || sess.state.Entries[0].Entry.Body != "启动时应该看到我" {
		t.Errorf("首屏记录 = %+v", sess.state.Entries)
	}
	if sess.state.Draft != "写到一半" {
		t.Errorf("草稿 = %q", sess.state.Draft)
	}
	if len(sess.state.ComposerTags) != 1 || sess.state.ComposerTags[0].Name != "Life" {
		t.Errorf("草稿标签 = %+v", sess.state.ComposerTags)
	}
	if len(sess.state.Tags) != 1 || sess.state.Tags[0].Key != "work" {
		t.Errorf("标签补全 = %+v", sess.state.Tags)
	}
}

func TestOpenSessionRefusesNewerSchema(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "Dayline")
	lib, err := library.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(ctx, lib.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := sqlite.Open(ctx, lib.DBPath(), sqlite.OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Execute(ctx, `PRAGMA user_version = 99`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = openSession(ctx, config.Config{Library: root})
	if !errors.Is(err, store.ErrSchemaTooNew) {
		t.Fatalf("想要 ErrSchemaTooNew，得到 %v", err)
	}
	if _, err := os.Stat(lib.DBPath()); err != nil {
		t.Errorf("拒绝启动后库文件不见了: %v", err)
	}
}

func TestBootUsesConfiguredLibrary(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Custom")
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := (config.Config{Library: root}).Save(cfgPath); err != nil {
		t.Fatal(err)
	}
	sess, err := boot(context.Background(), cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.store.Close()
	if _, err := os.Stat(filepath.Join(root, "dayline.db")); err != nil {
		t.Errorf("没有打开配置里的库: %v", err)
	}
}

func TestOpenSessionNeedsLibrary(t *testing.T) {
	if _, err := openSession(context.Background(), config.Config{}); !errors.Is(err, config.ErrNoLibrary) {
		t.Errorf("想要 ErrNoLibrary，得到 %v", err)
	}
}

func TestStartupMessages(t *testing.T) {
	cases := map[error]string{
		fmt.Errorf("x: %w", store.ErrSchemaTooNew): "升级",
		fmt.Errorf("x: %w", store.ErrInvalidStore): "损坏",
		fmt.Errorf("x: %w", store.ErrMigration):    "升级",
		config.ErrNoLibrary:                        "库位置",
	}
	for err, want := range cases {
		if got := startupMessage(err); !strings.Contains(got, want) {
			t.Errorf("startupMessage(%v) = %q，缺少 %q", err, got, want)
		}
	}
	if got := startupMessage(errors.New("boom")); strings.Contains(got, "boom") || !strings.Contains(got, "原库没有被修改") {
		t.Errorf("未知错误不该直出 Go error，得到 %q", got)
	}
}

func TestOpenSessionComputesUnexportedDays(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "Dayline")
	lib, err := library.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(ctx, lib.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	t1 := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)
	e1, _ := model.NewEntry("e1", t1, "旧")
	e2, _ := model.NewEntry("e2", t2, "新")
	_ = st.CreateEntry(ctx, e1, nil, nil)
	_ = st.CreateEntry(ctx, e2, nil, nil)
	_ = st.Close()

	sess, err := openSession(ctx, config.Config{
		Library:        root,
		LastExportUnix: t1.Add(time.Hour).UnixMilli(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer sess.store.Close()
	if sess.state.UnexportedDays != 1 {
		t.Errorf("UnexportedDays = %d，想要 1", sess.state.UnexportedDays)
	}
	if m := buildAppMenu(); m == nil || len(m.Items()) < 4 {
		t.Errorf("应用菜单构造异常: %+v", m)
	}
}

func TestClearMainWindowOnlyClearsMatchingInstance(t *testing.T) {
	oldMain := mainWindow
	t.Cleanup(func() { mainWindow = oldMain })

	first := &mygo.Window{}
	second := &mygo.Window{}
	mainWindow = second
	clearMainWindow(first)
	if mainWindow != second {
		t.Fatalf("关闭旧主窗口不应清空新主窗口引用")
	}
	clearMainWindow(second)
	if mainWindow != nil {
		t.Fatalf("关闭当前主窗口后应清空 mainWindow")
	}
}
