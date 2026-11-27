// Command seed 生成一套示例库，供截图、视觉评审与滚动性能检查使用。
//
// 它只写指定目录，不碰真实库。用法：
//
//	go run ./devtools/seed -dir /tmp/dayline-fixture -days 8 -per-day 4
//
// 再让 Dayline 用同一份配置启动：
//
//	DAYLINE_CONFIG=/tmp/dayline-fixture/config.json go tool mygo dev
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhouzirui/dayline/internal/config"
	"github.com/zhouzirui/dayline/internal/id"
	"github.com/zhouzirui/dayline/internal/library"
	"github.com/zhouzirui/dayline/internal/model"
	"github.com/zhouzirui/dayline/internal/store"
)

var bodies = []string{
	"把评审意见整理成了三条，明天逐条过。",
	"下午剩下三件事：\n\n- [ ] 把吸顶标题的遮罩补完\n- [x] 给跨天补一个视图测试\n- [ ] 把导出格式的文档过一遍",
	"翻到上个月在山里的照片。那天雾压得很低，旗子一直在响。",
	"> 写作不是把想到的东西记下来，而是把没想清楚的东西想清楚。\n\n— 摘抄，11月19日",
	"今天只记一句：慢一点。",
	"路上想到一个主意：把「现在」做成时间槽里的一条刻度，而不是一个悬浮按钮。",
	"读到一个说法，产品不是功能的集合，而是你每天愿意打开的入口。",
	"长文检查：把周末的行程、要带的东西、要回的消息都放在一条里。\n\n1. 周六上午去取相机\n2. 下午回一趟办公室\n3. 晚上把下周的评审材料过一遍\n\n如果还有时间，把书架上那本没读完的随笔翻二十页。",
	"代码片段：\n\n```go\nfunc (s *State) View(c *ui.Context) {\n\t// 时间线只有一条脊线\n}\n```",
	"天气转凉，窗边的光比上周低了一截。",
	"把「今天」的朱红收窄到只剩脊线、印章和现在刻度之后，界面安静了很多。",
	"提醒自己：不要在输入路径上加确认步骤。记录优先于整理。",
}

var tagSets = [][]string{
	{"dayline"},
	{"dayline", "design"},
	{"life"},
	{"reading"},
	{"work/project-a"},
	{"work/project-a", "design"},
	{"life", "design"},
}

func main() {
	dir := flag.String("dir", filepath.Join(os.TempDir(), "dayline-fixture"), "库目录")
	days := flag.Int("days", 8, "生成多少天")
	perDay := flag.Int("per-day", 4, "每天多少条")
	flag.Parse()

	ctx := context.Background()
	root, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatal(err)
	}
	// 这个工具会先删掉目标目录；拒绝真实库与家目录，避免误删。
	home, _ := os.UserHomeDir()
	if root == "/" || root == home || strings.HasPrefix(root, filepath.Join(home, "Documents", "Dayline")) {
		log.Fatalf("refuse to wipe %s: choose a temporary directory", root)
	}
	if err := os.RemoveAll(root); err != nil {
		log.Fatal(err)
	}
	lib, err := library.Open(root)
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(ctx, lib.DBPath())
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		log.Fatal(err)
	}

	now := time.Now()
	count := 0
	for d := 0; d < *days; d++ {
		day := now.AddDate(0, 0, -d)
		for i := 0; i < *perDay; i++ {
			hour := 8 + (i*13+7)%13
			minute := (i*17 + d*11) % 60
			at := time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, time.Local)
			if at.After(now) {
				at = now.Add(-time.Duration(30+i) * time.Minute)
			}
			entryID, err := id.New()
			if err != nil {
				log.Fatal(err)
			}
			body := bodies[(d*3+i)%len(bodies)]
			e, err := model.NewEntry(entryID, at, body)
			if err != nil {
				log.Fatal(err)
			}
			var tags []model.TagKey
			for _, name := range tagSets[(d+i)%len(tagSets)] {
				tk, err := model.NormalizeTag(name)
				if err != nil {
					log.Fatal(err)
				}
				tags = append(tags, tk)
			}
			if err := st.CreateEntry(ctx, e, tags, nil); err != nil {
				log.Fatal(err)
			}
			count++
		}
	}

	cfgPath := filepath.Join(root, "config.json")
	cfg := config.Config{Library: root, TimeFormat: "24"}
	if err := cfg.Save(cfgPath); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("seeded %d entries in %s\nconfig: %s\n\nDAYLINE_CONFIG=%s go tool mygo dev\n", count, root, cfgPath, cfgPath)
}
