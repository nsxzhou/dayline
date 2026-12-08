package view

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/style"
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
func (s *State) DraftTags() []string {
	if s.signals != nil {
		return TagNames(s.signals.composerTags.Peek())
	}
	return TagNames(s.ComposerTags)
}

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
	cur := s.Tags
	if s.signals != nil {
		cur = s.signals.tags.Peek()
	}
	seen := make(map[string]bool, len(cur))
	for _, t := range cur {
		seen[t.Key] = true
	}
	merged := append([]model.Tag(nil), cur...)
	added := false
	for _, t := range tags {
		if !seen[t.Key] {
			seen[t.Key] = true
			merged = append(merged, t)
			added = true
		}
	}
	if !added {
		return
	}
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].Key < merged[j].Key })
	s.setTags(merged)
}

// tagRow 是写作行与编辑器的标签行：标签文字 + ×，末尾是补全输入。
//
// 标签是独立字段；正文里的 # 仍由 Markdown 处理。
func (s *State) tagRow[W style.NumberValue](texts *ui.Memo[text], width W, tags *ui.Signal[[]model.TagKey], input *ui.Signal[string], focused *ui.Signal[bool], onChange func()) {
	ui.Row().Style(style.Width(width), style.Wrap(true), style.GapX(6), style.GapY(4), style.Align(style.Center)).Children(func() {
		ui.For(tags, func(tag model.TagKey) string { return tag.Key }, func(tag model.TagKey) {
			key := tag.Key
			ui.Row().Style(
				style.Align(style.Center),
				style.Gap(2),
				style.Padding(2, 4, 2, 7),
				style.Radius(radiusPill),
				style.Background(style.Palette.Surface),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
			).Children(func() {
				ui.Text("#"+tag.Name).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
				iconButtonSized(
					iconClose,
					func() string { return texts.Get().removeTag(tag.Name) },
					func() string { return texts.Get().removeTag(tag.Name) },
					16, 9,
				).OnClick(func() {
					cur := tags.Peek()
					next := make([]model.TagKey, 0, len(cur))
					for _, k := range cur {
						if k.Key != key {
							next = append(next, k)
						}
					}
					tags.Set(next)
					onChange()
				})
			})
		})
		s.tagInput(texts, tags, input, focused, onChange)
	})
}

func (s *State) tagInput(texts *ui.Memo[text], tags *ui.Signal[[]model.TagKey], input *ui.Signal[string], focused *ui.Signal[bool], onChange func()) {
	sig := s.sig()
	parts := ui.ComboboxBase(input)

	in := parts.Input.
		Placeholder(func() string { return texts.Get().tagPlaceholder }).
		OnChange(func() {
			v := input.Peek()
			if name := strings.TrimSuffix(v, ","); name != v {
				input.Set("")
				if s.addTagToSig(tags, name) {
					parts.SetOpen(false)
					onChange()
				}
			}
		}).
		OnSubmit(func() {
			if s.addTagToSig(tags, input.Peek()) {
				input.Set("")
				parts.SetOpen(false)
				onChange()
			}
		}).
		OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyBackspace && input.Peek() == "" {
				cur := tags.Peek()
				if len(cur) > 0 {
					tags.Set(cloneTagKeys(cur[:len(cur)-1]))
					onChange()
					return true
				}
			}
			return false
		}).
		Style(
			style.Width(110),
			style.FontSize(sizeMeta),
			style.TextColor(style.Palette.Text),
			style.PlaceholderColor(colTagPlaceholder),
		).
		Label(func() string { return texts.Get().addTag }).
		OnFocus(func(f bool) {
			focused.Set(f)
		})
	_ = in

	itemStyle := style.Of(
		style.Padding(6, 10),
		style.Radius(4),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Checked(style.Background(style.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
	)

	parts.Popup(func(panel ui.Element) {
		panel.Style(stylePopoverPanel, style.Margin(4, 0, 0, 0), style.Padding(4), style.Radius(radiusControl))
		ui.Dynamic(func() {
			q := strings.TrimSpace(strings.TrimPrefix(parts.Filter(), "#"))
			chosen := tags.Get()
			allTags := sig.tags.Get()
			matches := matchTags(allTags, q, chosen)
			newName := newTagCandidate(allTags, q, chosen)

			for _, tag := range matches {
				tagName := tag.Name
				parts.Item(tagName).
					Style(itemStyle).
					OnClick(func() {
						if s.addTagToSig(tags, tagName) {
							input.Set("")
							parts.SetOpen(false)
							onChange()
						}
					}).
					Children(func() {
						ui.Text("#"+tagName).Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.Text))
					})
			}
			if newName != "" {
				parts.Item(newName).
					Style(itemStyle).
					OnClick(func() {
						if s.addTagToSig(tags, newName) {
							input.Set("")
							parts.SetOpen(false)
							onChange()
						}
					}).
					Children(func() {
						ui.Text(func() string { return texts.Get().newTag(newName) }).
							Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
					})
			}
		})
		parts.Empty(func() {
			ui.Show(func() bool {
				return strings.TrimSpace(strings.TrimPrefix(parts.Filter(), "#")) != ""
			}, func() {
				ui.Text(func() string { return texts.Get().noTagMatch }).
					Style(style.Padding(6, 10), style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
			})
		})
	})
}

func newTagCandidate(allTags []model.Tag, q string, chosen []model.TagKey) string {
	if q == "" {
		return ""
	}
	k, err := model.NormalizeTag(q)
	if err != nil || hasTagKey(chosen, k.Key) {
		return ""
	}
	for _, tag := range allTags {
		if tag.Key == k.Key {
			return ""
		}
	}
	return k.Name
}

// matchTags 返回包含 query 的标签，前缀匹配优先，最多 8 个。
func matchTags(allTags []model.Tag, query string, chosen []model.TagKey) []model.Tag {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]model.Tag, 0, len(allTags))
	for _, tag := range allTags {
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

// addTagToSig 归一化并追加；重复或非法返回 false。
func (s *State) addTagToSig(tags *ui.Signal[[]model.TagKey], raw string) bool {
	k, err := model.NormalizeTag(raw)
	cur := tags.Peek()
	if err != nil || hasTagKey(cur, k.Key) {
		return false
	}
	name := k.Name
	allTags := s.sig().tags.Peek()
	for _, tag := range allTags {
		if tag.Key == k.Key {
			name = tag.Name
			break
		}
	}
	next := make([]model.TagKey, len(cur)+1)
	copy(next, cur)
	next[len(cur)] = model.TagKey{Key: k.Key, Name: name}
	tags.Set(next)
	return true
}
