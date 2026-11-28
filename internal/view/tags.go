package view

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/model"
)

// TagsFromNames 把草稿里的标签名归一化并去重；非法名称直接丢弃。
func TagsFromNames(names []string) []model.TagKey {
	out := make([]model.TagKey, 0, len(names))
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		k, err := model.NormalizeTag(name)
		if err != nil || seen[k.Key] {
			continue
		}
		seen[k.Key] = true
		out = append(out, k)
	}
	return out
}

// TagNames 返回标签的展示名，交给用例层。
func TagNames(tags []model.TagKey) []string {
	out := make([]string, len(tags))
	for i, t := range tags {
		out[i] = t.Name
	}
	return out
}

// DraftTags 是当前草稿标签的展示名。
func (s *State) DraftTags() []string { return TagNames(s.ComposerTags) }

func cloneTagKeys(tags []model.TagKey) []model.TagKey {
	if len(tags) == 0 {
		return nil
	}
	return append([]model.TagKey(nil), tags...)
}

func tagsEqual(a, b []model.TagKey) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Key != b[i].Key || a[i].Name != b[i].Name {
			return false
		}
	}
	return true
}

// mergeTags 把条目上的标签并入补全列表，按 key 排序。
func (s *State) mergeTags(tags []model.Tag) {
	if len(tags) == 0 {
		return
	}
	seen := make(map[string]bool, len(s.Tags))
	for _, t := range s.Tags {
		seen[t.Key] = true
	}
	for _, t := range tags {
		if !seen[t.Key] {
			seen[t.Key] = true
			s.Tags = append(s.Tags, t)
		}
	}
	sort.SliceStable(s.Tags, func(i, j int) bool { return s.Tags[i].Key < s.Tags[j].Key })
}

// tagRow 是写作行与编辑器的标签行：标签文字 + ×，末尾是补全输入。
//
// 标签是独立字段；正文里的 # 仍由 Markdown 处理。
func (s *State) tagRow(c *ui.Context, t text, pal Palette, width float32, tags *[]model.TagKey, input *string, focused *bool, onChange func()) {
	ui.Row(c).Width(width).Wrap().GapX(6).GapY(4).AlignItems(ui.Center).Children(func() {
		for i := range *tags {
			i := i
			tag := (*tags)[i]
			ui.Row(c).AlignItems(ui.Center).Gap(2).Padding(2, 4, 2, 7).
				Radius(radiusPill).Background(pal.Surface).Border(1, pal.Border).Children(func() {
				ui.Text(c, "#"+tag.Name).FontSize(11).TextColor(pal.Muted)
				x := iconButtonSized(c, pal, iconClose, t.removeTag(tag.Name),
					t.removeTag(tag.Name), 16, 9)
				if x.Clicked() {
					*tags = append((*tags)[:i], (*tags)[i+1:]...)
					onChange()
					c.Invalidate()
				}
			})
		}
		s.tagInput(c, t, pal, tags, input, focused, onChange)
	})
}

func (s *State) tagInput(c *ui.Context, t text, pal Palette, tags *[]model.TagKey, input *string, focused *bool, onChange func()) {
	c.Key("tag-input")
	parts := ui.ComboboxBase(c, input)
	in := parts.Input.Width(110).FontSize(sizeMeta).TextColor(pal.Ink).
		Placeholder(t.tagPlaceholder).PlaceholderColor(withAlpha(pal.Muted, 0.62)).
		Label(t.addTag)

	in.OnChange(func() {
		if name := strings.TrimSuffix(*input, ","); name != *input {
			*input = ""
			if s.addTag(tags, name) {
				parts.SetOpen(false)
				onChange()
			}
			c.Invalidate()
		}
	})

	*focused = in.Focused()

	q := strings.TrimSpace(strings.TrimPrefix(*input, "#"))
	matches := s.matchTags(q, *tags)
	newName := ""
	if q != "" {
		if k, err := model.NormalizeTag(q); err == nil && !hasTagKey(*tags, k.Key) {
			exists := false
			for _, tag := range s.Tags {
				if tag.Key == k.Key {
					exists = true
					break
				}
			}
			if !exists {
				newName = k.Name
			}
		}
	}
	parts.Popup(func(panel ui.Element) {
		popoverShadow(panel.Margin(4, 0, 0, 0).Padding(4).Background(pal.Paper).Border(1, pal.Border).Radius(radiusControl), pal)
		for _, tag := range matches {
			item := parts.Item(tag.Name).Padding(6, 10).Radius(4).Cursor(ui.CursorPointer)
			targetBg := ui.Transparent
			if item.Highlighted() {
				targetBg = pal.SurfaceHover
			}
			if bg := item.AnimateColor("tag-item-bg", targetBg, hoverAnim); bg.A > 0 {
				item.Background(bg)
			}
			item.Children(func() {
				ui.Text(c, "#"+tag.Name).FontSize(sizeMeta).TextColor(pal.Ink)
			})
		}
		if newName != "" {
			item := parts.Item(newName).Padding(6, 10).Radius(4).Cursor(ui.CursorPointer)
			targetBg := ui.Transparent
			if item.Highlighted() {
				targetBg = pal.SurfaceHover
			}
			if bg := item.AnimateColor("tag-new-bg", targetBg, hoverAnim); bg.A > 0 {
				item.Background(bg)
			}
			item.Children(func() {
				ui.Text(c, t.newTag(newName)).FontSize(sizeMeta).TextColor(pal.Muted)
			})
		}
		if q != "" && len(matches) == 0 && newName == "" {
			ui.Text(c, t.noTagMatch).Padding(6, 10).FontSize(sizeMeta).TextColor(pal.Muted)
		}
	})

	if name, ok := parts.Chosen(); ok {
		if s.addTag(tags, name) {
			*input = ""
			parts.SetOpen(false)
			onChange()
			c.Invalidate()
		}
	} else if in.Submitted() {
		if s.addTag(tags, *input) {
			*input = ""
			parts.SetOpen(false)
			onChange()
			c.Invalidate()
		}
	}
}

// matchTags 返回包含 query 的标签，前缀匹配优先，最多 8 个。
func (s *State) matchTags(query string, chosen []model.TagKey) []model.Tag {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]model.Tag, 0, len(s.Tags))
	for _, tag := range s.Tags {
		if hasTagKey(chosen, tag.Key) {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(tag.Name), q) || strings.Contains(tag.Key, q) {
			out = append(out, tag)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi := q != "" && strings.HasPrefix(strings.ToLower(out[i].Name), q)
		pj := q != "" && strings.HasPrefix(strings.ToLower(out[j].Name), q)
		if pi != pj {
			return pi
		}
		return out[i].Key < out[j].Key
	})
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

func hasTagKey(tags []model.TagKey, key string) bool {
	for _, t := range tags {
		if t.Key == key {
			return true
		}
	}
	return false
}

// addTag 归一化并追加；重复或非法返回 false。
func (s *State) addTag(tags *[]model.TagKey, raw string) bool {
	k, err := model.NormalizeTag(raw)
	if err != nil || hasTagKey(*tags, k.Key) {
		return false
	}
	name := k.Name
	for _, tag := range s.Tags {
		if tag.Key == k.Key {
			name = tag.Name
			break
		}
	}
	*tags = append(*tags, model.TagKey{Key: k.Key, Name: name})
	return true
}
