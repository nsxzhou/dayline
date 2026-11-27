package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/nsxzhou/dayline/internal/model"
	"github.com/nsxzhou/dayline/internal/store"
)

// ImportResult 是一次 Obsidian Timeline 导入的统计。
type ImportResult struct {
	Files    int
	Imported int
	Updated  int
	Skipped  int
}

type obsidianEntryMeta struct {
	ID        string   `json:"id"`
	Date      string   `json:"date"`
	Time      string   `json:"time"`
	CreatedAt string   `json:"createdAt"`
	UpdatedAt string   `json:"updatedAt"`
	Tags      []string `json:"tags"`
}

var (
	obsidianHeadingRe = regexp.MustCompile(`(?m)^##\s+(\d{2}:\d{2})\s+\^([A-Za-z0-9_-]+)\s*$`)
	obsidianMetaRe    = regexp.MustCompile(`(?s)<!--\s*timeline-entry\s*(\{.*?\})\s*-->`)
	excessPeriodRe    = regexp.MustCompile(`。{4,}`)
)

// ImportObsidianTimeline 从 Obsidian Timeline 目录导入历史记录并做轻量排版整理。
//
// 以每条记录的 date + time（按东八区 +08:00）校准创建时间，沿用原 tl-... ID 幂等去重。
func (a *App) ImportObsidianTimeline(ctx context.Context, root string) (ImportResult, error) {
	st, err := os.Stat(root)
	if err != nil {
		return ImportResult{}, fmt.Errorf("app: 读取导入目录 %s: %w", root, err)
	}
	if !st.IsDir() {
		return ImportResult{}, fmt.Errorf("app: 导入目标 %s 不是目录: %w", root, model.ErrInvalid)
	}

	var files []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(d.Name()), ".md") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return ImportResult{}, fmt.Errorf("app: 扫描导入目录 %s: %w", root, err)
	}
	sort.Strings(files)

	var res ImportResult
	for _, path := range files {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return res, fmt.Errorf("app: 读取 %s: %w", path, err)
		}
		res.Files++

		parsed, err := parseObsidianTimelineFile(string(raw), path)
		if err != nil {
			return res, fmt.Errorf("app: 解析 %s: %w", path, err)
		}
		for _, item := range parsed {
			if existing, err := a.store.Entry(ctx, item.entry.ID); err == nil {
				if existing.Alive() && existing.Body != item.entry.Body {
					updAt := a.now().UTC()
					if updAt.Before(existing.CreatedAt) {
						updAt = existing.CreatedAt
					}
					edited, err := existing.WithBody(item.entry.Body, updAt)
					if err != nil {
						return res, err
					}
					if err := a.store.UpdateBody(ctx, edited); err != nil {
						return res, err
					}
					res.Updated++
					continue
				}
				res.Skipped++
				continue
			} else if !errors.Is(err, store.ErrNotFound) {
				return res, err
			}
			keys, err := normalize(item.tags)
			if err != nil {
				return res, fmt.Errorf("app: %s 标签无效: %w", item.entry.ID, err)
			}
			if err := a.store.CreateEntry(ctx, item.entry, keys, nil); err != nil {
				return res, err
			}
			res.Imported++
		}
	}
	return res, nil
}

type parsedObsidianItem struct {
	entry model.Entry
	tags  []string
}

func parseObsidianTimelineFile(raw, path string) ([]parsedObsidianItem, error) {
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	text = stripYAMLFrontmatter(text)

	matches := obsidianHeadingRe.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return nil, nil
	}

	shanghaiLoc := time.FixedZone("UTC+8", 8*3600)
	fallbackDate := dateFromFilename(path)
	out := make([]parsedObsidianItem, 0, len(matches))

	for i, m := range matches {
		headingTime := text[m[2]:m[3]]
		headingID := text[m[4]:m[5]]
		secStart := m[1]
		secEnd := len(text)
		if i+1 < len(matches) {
			secEnd = matches[i+1][0]
		}
		section := text[secStart:secEnd]

		var meta obsidianEntryMeta
		if mm := obsidianMetaRe.FindStringSubmatchIndex(section); mm != nil {
			jsonStr := section[mm[2]:mm[3]]
			if err := json.Unmarshal([]byte(jsonStr), &meta); err != nil {
				return nil, fmt.Errorf("解析条目元数据 %s: %w", headingID, err)
			}
			section = section[:mm[0]] + section[mm[1]:]
		}

		id := strings.TrimSpace(meta.ID)
		if id == "" {
			id = headingID
		}
		dateStr := strings.TrimSpace(meta.Date)
		if dateStr == "" {
			dateStr = fallbackDate
		}
		timeStr := strings.TrimSpace(meta.Time)
		if timeStr == "" {
			timeStr = headingTime
		}

		createdAt, err := resolveObsidianTime(dateStr, timeStr, meta.CreatedAt, shanghaiLoc)
		if err != nil {
			return nil, fmt.Errorf("条目 %s 时间无效: %w", id, err)
		}

		body := formatObsidianBody(section)
		if body == "" {
			continue
		}

		e, err := model.NewEntry(id, createdAt, body)
		if err != nil {
			return nil, err
		}
		if meta.UpdatedAt != "" {
			if upd, err := time.Parse(time.RFC3339Nano, meta.UpdatedAt); err == nil && upd.After(e.CreatedAt) {
				e.UpdatedAt = upd.UTC()
			}
		}
		out = append(out, parsedObsidianItem{entry: e, tags: meta.Tags})
	}
	return out, nil
}

func stripYAMLFrontmatter(s string) string {
	if !strings.HasPrefix(s, "---\n") {
		return s
	}
	rest := s[4:]
	if idx := strings.Index(rest, "\n---\n"); idx >= 0 {
		return rest[idx+5:]
	}
	if idx := strings.Index(rest, "\n---"); idx >= 0 && idx+4 == len(rest) {
		return ""
	}
	return s
}

func dateFromFilename(path string) string {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if _, err := time.Parse("2006-01-02", base); err == nil {
		return base
	}
	return ""
}

func resolveObsidianTime(dateStr, timeStr, createdAtStr string, loc *time.Location) (time.Time, error) {
	base, err := time.ParseInLocation("2006-01-02 15:04", dateStr+" "+timeStr, loc)
	if err != nil {
		return time.Time{}, err
	}
	if createdAtStr != "" {
		if ts, err := time.Parse(time.RFC3339Nano, createdAtStr); err == nil {
			local := ts.In(loc)
			if local.Format("2006-01-02 15:04") == dateStr+" "+timeStr {
				return local, nil
			}
		}
	}
	return base, nil
}

// formatObsidianBody 做轻量排版整理：保留原文用词、语气与 emoji，
// 清理多余空行、行尾空白、过长句号，并统一中英文混排空格。
func formatObsidianBody(raw string) string {
	lines := strings.Split(raw, "\n")
	cleaned := make([]string, 0, len(lines))
	blankRun := 0
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		if strings.TrimSpace(line) == "" {
			if len(cleaned) == 0 {
				continue
			}
			blankRun++
			if blankRun <= 1 {
				cleaned = append(cleaned, "")
			}
			continue
		}
		blankRun = 0
		line = excessPeriodRe.ReplaceAllString(line, "……")
		line = spaceCJKAndASCII(line)
		cleaned = append(cleaned, line)
	}
	for len(cleaned) > 0 && cleaned[len(cleaned)-1] == "" {
		cleaned = cleaned[:len(cleaned)-1]
	}
	return strings.Join(cleaned, "\n")
}

// spaceCJKAndASCII 在中文与英文字母之间补一个空格，保持列表前缀与 URL/Markdown 语法不受影响。
func spaceCJKAndASCII(s string) string {
	runes := []rune(s)
	if len(runes) < 2 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i, r := range runes {
		if i > 0 {
			prev := runes[i-1]
			if (isCJK(prev) && isASCIILetter(r)) || (isASCIILetter(prev) && isCJK(r)) {
				b.WriteByte(' ')
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r)
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
