package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhouzirui/dayline/internal/model"
)

// ExportResult 是一次导出的统计。
type ExportResult struct {
	Dir         string
	Days        int
	Entries     int
	Attachments int
	Missing     int
}

// Export 把整个库渲染成一组 Markdown 文件。
func (a *App) Export(ctx context.Context, parent string) (ExportResult, error) {
	return a.ExportWith(ctx, parent, nil)
}

// ExportWith 导出并报告进度（已完成天数 / 总天数），可用 ctx 取消。
//
// 先写到同级临时目录，成功后再整体替换 `Dayline Export/`：
// 半途失败不会留下半份导出，也不会破坏上一次的导出。
func (a *App) ExportWith(ctx context.Context, parent string, progress func(done, total int)) (ExportResult, error) {
	st, err := os.Stat(parent)
	if err != nil {
		return ExportResult{}, fmt.Errorf("app: 导出目标 %s: %w", parent, err)
	}
	if !st.IsDir() {
		return ExportResult{}, fmt.Errorf("app: 导出目标 %s 不是目录: %w", parent, model.ErrInvalid)
	}

	tmpID, err := a.newID()
	if err != nil {
		return ExportResult{}, err
	}
	tmp := filepath.Join(parent, ".Dayline Export.tmp-"+tmpID)
	final := filepath.Join(parent, "Dayline Export")
	if err := os.RemoveAll(tmp); err != nil {
		return ExportResult{}, fmt.Errorf("app: 清理临时目录: %w", err)
	}
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return ExportResult{}, fmt.Errorf("app: 创建临时目录: %w", err)
	}
	done := false
	defer func() {
		if !done {
			os.RemoveAll(tmp)
		}
	}()

	days, err := a.store.Days(ctx)
	if err != nil {
		return ExportResult{}, err
	}
	exportedAt := a.now().UTC()
	res := ExportResult{Dir: final}
	copied := make(map[string]bool)
	totalDays := len(days)
	if progress != nil {
		progress(0, totalDays)
	}

	for _, day := range days {
		if err := ctx.Err(); err != nil {
			return ExportResult{}, err
		}
		entries, err := a.store.EntriesOnDayAsc(ctx, day)
		if err != nil {
			return ExportResult{}, err
		}
		ids := make([]string, len(entries))
		for i, e := range entries {
			ids[i] = e.ID
		}
		tags, err := a.store.TagsOf(ctx, ids)
		if err != nil {
			return ExportResult{}, err
		}
		atts, err := a.store.AttachmentsOf(ctx, ids)
		if err != nil {
			return ExportResult{}, err
		}

		year := string(day)[:4]
		dayDir := filepath.Join(tmp, year)
		if err := os.MkdirAll(dayDir, 0o755); err != nil {
			return ExportResult{}, fmt.Errorf("app: 创建 %s: %w", dayDir, err)
		}

		var b strings.Builder
		fmt.Fprintf(&b, "---\nday: %s\nentries: %d\nexported_at: %s\n---\n\n",
			day, len(entries), exportedAt.Format(time.RFC3339))

		for i, e := range entries {
			if i > 0 {
				b.WriteString("\n")
			}
			blocks := make([]string, 0, len(atts[e.ID]))
			for _, att := range atts[e.ID] {
				line, present, err := a.exportAttachment(att, tmp, year, copied)
				if err != nil {
					return ExportResult{}, err
				}
				if !present {
					blocks = append(blocks, fmt.Sprintf("> ⚠️ 附件缺失：%s", att.OriginalName))
					res.Missing++
					continue
				}
				res.Attachments++
				if att.IsImage() {
					blocks = append(blocks, fmt.Sprintf("![%s](%s)", att.OriginalName, line))
				} else {
					blocks = append(blocks, fmt.Sprintf("[%s](%s)", att.OriginalName, line))
				}
			}
			b.WriteString(section(e, tags[e.ID], blocks))
		}

		path := filepath.Join(dayDir, string(day)+".md")
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			return ExportResult{}, fmt.Errorf("app: 写入 %s: %w", path, err)
		}
		res.Days++
		res.Entries += len(entries)
		if progress != nil {
			progress(res.Days, totalDays)
		}
	}

	if err := os.RemoveAll(final); err != nil {
		return ExportResult{}, fmt.Errorf("app: 清理旧导出: %w", err)
	}
	if err := os.Rename(tmp, final); err != nil {
		return ExportResult{}, fmt.Errorf("app: 替换导出目录: %w", err)
	}
	done = true
	return res, nil
}

// ExportAsync 在后台执行 Export。
func (a *App) ExportAsync(ctx context.Context, parent string, done func(ExportResult, error)) {
	a.ExportAsyncWith(ctx, parent, nil, done)
}

// ExportAsyncWith 在后台导出并报告进度。
func (a *App) ExportAsyncWith(ctx context.Context, parent string, progress func(done, total int), done func(ExportResult, error)) {
	async(a, ctx, func(ctx context.Context) (ExportResult, error) {
		return a.ExportWith(ctx, parent, progress)
	}, done)
}

// section 渲染一天里的一个条目。
func section(e model.Entry, tags []model.Tag, attachmentBlocks []string) string {
	local := e.CreatedAt.In(time.FixedZone("", e.TZOffsetMin*60))
	blocks := []string{"## " + local.Format("15:04")}
	if e.Body != "" {
		blocks = append(blocks, e.Body)
	}
	blocks = append(blocks, attachmentBlocks...)
	if len(tags) > 0 {
		names := make([]string, len(tags))
		for i, t := range tags {
			names[i] = "#" + t.Name
		}
		blocks = append(blocks, "Tags: "+strings.Join(names, " "))
	}
	return strings.Join(blocks, "\n\n") + "\n"
}

// exportAttachment 把附件复制进导出目录，返回相对链接。
// present=false 表示原文件缺失，条目位置会写一行警告。
func (a *App) exportAttachment(att model.Attachment, root, year string, copied map[string]bool) (link string, present bool, err error) {
	src, err := a.lib.Resolve(att.RelPath)
	if err != nil {
		return "", false, err
	}
	mm := attachmentMonth(att)
	name := filepath.Base(filepath.FromSlash(att.RelPath))
	link = linkPath("attachments/" + mm + "/" + name)
	dst := filepath.Join(root, year, "attachments", mm, name)
	if copied[dst] {
		return link, true, nil
	}
	if err := copyFile(src, dst); err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("app: 复制附件 %s: %w", att.OriginalName, err)
	}
	copied[dst] = true
	return link, true, nil
}

// attachmentMonth 取附件落盘时的月份；不按记录日期，避免编辑后新增的附件乱位。
func attachmentMonth(a model.Attachment) string {
	parts := strings.Split(filepath.ToSlash(a.RelPath), "/")
	if len(parts) >= 4 && parts[0] == "attachments" {
		return parts[2]
	}
	return a.CreatedAt.Format("01")
}

// linkPath 让 Markdown 链接能容纳空格与括号，同时保留中文可读。
func linkPath(p string) string {
	return strings.NewReplacer(
		" ", "%20",
		"(", "%28",
		")", "%29",
	).Replace(p)
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
