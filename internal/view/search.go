package view

import (
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

// searchDelay 是搜索输入的防抖。
const searchDelay = 150 * time.Millisecond

// searchActive 报告当前是否以搜索结果代替普通时间线（非响应式读取）。
func (s *State) searchActive() bool {
	if s.signals == nil {
		return false
	}
	return strings.TrimSpace(s.signals.searchInput.Peek()) != "" || s.signals.filterTag.Peek() != nil
}

// isSearchActive 是 searchActive 的响应式版本（供 Memo / Show 使用）。
func (s *State) isSearchActive() bool {
	sig := s.sig()
	return strings.TrimSpace(sig.searchInput.Get()) != "" || sig.filterTag.Get() != nil
}

func (s *State) searchTagKey() string {
	if ft := s.sig().filterTag.Peek(); ft != nil {
		return ft.Key
	}
	return ""
}

// openSearch 展开顶栏搜索行，记住当前滚动位置并请求聚焦搜索框。
func (s *State) openSearch() {
	sig := s.sig()
	if !sig.searchOpen.Peek() {
		sig.searchAnchorID = s.firstVisibleEntryID()
	}
	sig.searchOpen.Set(true)
	sig.searchFocusSeq.Update(func(n uint64) uint64 { return n + 1 })
}

// clearSearch 关闭搜索、清除标签筛选并回到搜索前的位置。
func (s *State) clearSearch() {
	sig := s.sig()
	stopTimer(&sig.searchTimer)
	sig.searchGen++
	sig.searchOpen.Set(false)
	sig.searchInput.Set("")
	sig.searchAppliedQuery.Set("")
	sig.searchAppliedTag.Set("")
	sig.searchEntries.Set(nil)
	sig.searchNext.Set(nil)
	sig.searchTotal.Set(0)
	sig.searchLoading.Set(false)
	sig.searchFailed.Set(false)
	sig.searchSettled.Set(false)
	sig.filterTag.Set(nil)
	sig.filterOpen.Set(false)
	sig.filterQuery.Set("")
	if sig.searchAnchorID != "" {
		sig.searchRestoreID = sig.searchAnchorID
	}
	sig.searchAnchorID = ""
	s.endLoading()
	s.focusList()
	s.restoreScroll()
}

// clearQuery 清空关键词与筛选（不强制切焦点）。
func (s *State) clearQuery() {
	sig := s.sig()
	stopTimer(&sig.searchTimer)
	sig.searchGen++
	sig.searchOpen.Set(false)
	sig.searchInput.Set("")
	sig.searchAppliedQuery.Set("")
	sig.searchAppliedTag.Set("")
	sig.searchEntries.Set(nil)
	sig.searchNext.Set(nil)
	sig.searchTotal.Set(0)
	sig.searchLoading.Set(false)
	sig.searchFailed.Set(false)
	sig.searchSettled.Set(false)
	sig.filterTag.Set(nil)
	sig.filterOpen.Set(false)
	sig.filterQuery.Set("")
	if sig.searchAnchorID != "" {
		sig.searchRestoreID = sig.searchAnchorID
	}
	s.endLoading()
	s.restoreScroll()
}

// firstVisibleEntryID 从当前列表中取视口顶部最近的记录 id。
func (s *State) firstVisibleEntryID() string {
	if s.listEl == nil || s.signals == nil || s.signals.rows == nil {
		return ""
	}
	rows := s.signals.rows.Peek()
	first, last := s.listEl.Visible()
	if first < 0 || first >= len(rows) {
		return ""
	}
	if last >= len(rows) {
		last = len(rows) - 1
	}
	for i := first; i <= last; i++ {
		if r := rows[i]; r.kind == rowEntry {
			return r.entry.Entry.ID
		}
	}
	for i := first - 1; i >= 0; i-- {
		if r := rows[i]; r.kind == rowEntry {
			return r.entry.Entry.ID
		}
	}
	return ""
}

// scheduleSearch 在输入停顿 searchDelay 后发起查询；输入法组合期间不触发。
func (s *State) scheduleSearch(c *ui.Context) {
	sig := s.sig()
	q := strings.TrimSpace(sig.searchInput.Peek())
	tag := s.searchTagKey()
	if q == "" && tag == "" {
		stopTimer(&sig.searchTimer)
		if sig.searchAppliedQuery.Peek() != "" || sig.searchAppliedTag.Peek() != "" {
			sig.searchGen++
			sig.searchAppliedQuery.Set("")
			sig.searchAppliedTag.Set("")
			sig.searchEntries.Set(nil)
			sig.searchNext.Set(nil)
			sig.searchTotal.Set(0)
			sig.searchLoading.Set(false)
			sig.searchSettled.Set(false)
			if sig.searchAnchorID != "" {
				sig.searchRestoreID = sig.searchAnchorID
			}
			s.restoreScroll()
		}
		return
	}
	if q == sig.searchAppliedQuery.Peek() && tag == sig.searchAppliedTag.Peek() {
		return
	}
	if sig.searchComposing || c == nil {
		return
	}
	stopTimer(&sig.searchTimer)
	sig.searchTimer = c.After(searchDelay, func() {
		sig.searchTimer = nil
		if sig.searchComposing {
			return
		}
		curQ := strings.TrimSpace(sig.searchInput.Peek())
		curTag := s.searchTagKey()
		if curQ == "" && curTag == "" {
			return
		}
		if curQ == sig.searchAppliedQuery.Peek() && curTag == sig.searchAppliedTag.Peek() {
			return
		}
		s.issueSearch(curQ, curTag, nil)
	})
}

// issueSearch 发起一次查询；更新请求会让更早的结果作废。
func (s *State) issueSearch(query, tag string, after *app.TimelineCursor) {
	c := ui.Current()
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	sig.searchGen++
	gen := sig.searchGen
	sig.searchAppliedQuery.Set(query)
	sig.searchAppliedTag.Set(tag)
	sig.searchLoading.Set(true)
	s.beginLoading(c)
	s.Actions.Search(query, tag, after, func(page app.SearchPage, err error) {
		if gen != sig.searchGen {
			return
		}
		sig.searchLoading.Set(false)
		s.endLoading()
		sig.searchSettled.Set(true)
		if err != nil {
			sig.searchFailed.Set(true)
			s.showError(s.text().searchFailed, func() {
				sig.errBar.Set(nil)
				s.issueSearch(sig.searchAppliedQuery.Peek(), sig.searchAppliedTag.Peek(), nil)
			})
			return
		}
		sig.searchFailed.Set(false)
		if after == nil {
			sig.searchEntries.Set(append([]app.EntryView(nil), page.Entries...))
			sig.searchTotal.Set(page.Total)
			sig.searchNext.Set(page.Next)
			sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
		} else {
			cur := sig.searchEntries.Peek()
			seen := make(map[string]bool, len(cur))
			for _, ev := range cur {
				seen[ev.Entry.ID] = true
			}
			merged := append([]app.EntryView(nil), cur...)
			for _, ev := range page.Entries {
				if !seen[ev.Entry.ID] {
					seen[ev.Entry.ID] = true
					merged = append(merged, ev)
				}
			}
			sig.searchEntries.Set(merged)
			sig.searchNext.Set(page.Next)
		}
	})
}

// loadMoreSearch 取搜索结果的下一页。
func (s *State) loadMoreSearch() {
	sig := s.sig()
	if sig.searchLoading.Peek() || sig.searchNext.Peek() == nil {
		return
	}
	after := *sig.searchNext.Peek()
	s.issueSearch(sig.searchAppliedQuery.Peek(), sig.searchAppliedTag.Peek(), &after)
}

// setFilter 选中一个标签（nil 为清除）并立即重新查询。
func (s *State) setFilter(tag *model.Tag) {
	sig := s.sig()
	stopTimer(&sig.searchTimer)
	sig.filterTag.Set(tag)
	sig.filterOpen.Set(false)
	if !sig.searchOpen.Peek() {
		sig.searchAnchorID = s.firstVisibleEntryID()
		sig.searchOpen.Set(true)
	}
	q := strings.TrimSpace(sig.searchInput.Peek())
	tagKey := s.searchTagKey()
	if q == "" && tagKey == "" {
		s.clearQuery()
		return
	}
	s.issueSearch(q, tagKey, nil)
}

// openFilter 打开标签筛选与管理浮层，需要时加载标签统计。
func (s *State) openFilter() {
	sig := s.sig()
	sig.filterOpen.Set(true)
	sig.tagEdit.Set(nil)
	sig.tagMerge.Set(nil)
	s.reloadTags()
}

func (s *State) reloadTags() {
	sig := s.sig()
	if sig.tagsLoading || s.Actions == nil || sig.tagsLoaded.Peek() {
		return
	}
	sig.tagsLoading = true
	s.Actions.AllTagUsages(func(list []app.TagOverview, err error) {
		sig.tagsLoading = false
		if err == nil {
			sig.tagOverviews.Set(append([]app.TagOverview(nil), list...))
			tags := make([]model.Tag, len(list))
			var usages []model.TagUsage
			for i, o := range list {
				tags[i] = o.Tag
				if o.AliveEntries > 0 {
					usages = append(usages, model.TagUsage{Tag: o.Tag, Entries: o.AliveEntries})
				}
			}
			s.setTags(tags)
			sig.tagUsages = usages
			sig.tagsLoaded.Set(true)
		}
	})
}

func (s *State) refreshUnexportedDays() {
	if s.Actions == nil || s.Host != HostMain {
		return
	}
	s.Actions.UnexportedDays(func(n int, err error) {
		if err == nil {
			s.SetUnexportedDays(n)
		}
	})
}

// filteredTagOverviews 返回符合筛选框输入的标签（拆为有存活记录与未使用两组）。
func filteredTagOverviews(overviews []app.TagOverview, query string) (active, unused []app.TagOverview) {
	q := strings.ToLower(strings.TrimSpace(query))
	for _, o := range overviews {
		if q != "" && !strings.Contains(strings.ToLower(o.Tag.Name), q) && !strings.Contains(o.Tag.Key, q) {
			continue
		}
		if o.AliveEntries > 0 {
			active = append(active, o)
		} else {
			unused = append(unused, o)
		}
	}
	return active, unused
}

// searchRows 是搜索结果的行：写作行、结果计数行、38px 日期头与条目。
func (s *State) searchRows() []row {
	sig := s.sig()
	entries := sig.searchEntries.Get()
	settled := sig.searchSettled.Get()
	failed := sig.searchFailed.Get()
	loadingShown := sig.loadingShown.Get()

	out := make([]row, 0, len(entries)+6)
	out = append(out, row{kind: rowComposer})
	if len(entries) == 0 {
		if settled && !failed {
			out = append(out, row{kind: rowNoResults})
		}
		if loadingShown {
			out = append(out, row{kind: rowLoading})
		}
		out = append(out, row{kind: rowBottomSpacer})
		return out
	}
	if settled && !failed {
		out = append(out, row{kind: rowSearchStatus})
	}
	last := model.Day("")
	for _, ev := range entries {
		if ev.Entry.Day != last {
			out = append(out, row{kind: rowSearchHeader, day: ev.Entry.Day})
			last = ev.Entry.Day
		}
		out = append(out, row{kind: rowEntry, entry: ev})
	}
	if loadingShown {
		out = append(out, row{kind: rowLoading})
	}
	out = append(out, row{kind: rowBottomSpacer})
	return out
}

// searchStatusRow 在搜索结果顶部显示命中条数与快捷清除入口，左右对齐正文轴线。
func (s *State) searchStatusRow(texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	ui.Row().Style(
		style.Width(func() float32 { return g.Get().contentW }),
		style.Padding(6, 0, 6, 0),
		style.Background(style.Palette.Background),
	).Children(func() {
		ui.Box().Style(style.Width(func() float32 { return g.Get().bodyX }))
		ui.Row().Style(style.Width(func() float32 { return g.Get().bodyW }), style.Align(style.Center)).Children(func() {
			ui.Text(func() string {
				return texts.Get().searchResults(sig.searchTotal.Get())
			}).Style(styleTabularNum, style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)
			ui.Box().Style(style.Grow(1))
			textButton(
				func() string { return texts.Get().clearSearch },
				func() string { return texts.Get().clearSearch },
			).OnClick(s.clearSearch)
		})
	})
}

// updateEntry 把用例返回的记录同时写回时间线与搜索结果。
func (s *State) updateEntry(ev app.EntryView) {
	sig := s.sig()
	entries := append([]app.EntryView(nil), sig.entries.Peek()...)
	for i := range entries {
		if entries[i].Entry.ID == ev.Entry.ID {
			entries[i] = ev
			break
		}
	}
	s.setEntries(entries, sig.next.Peek())

	sEntries := append([]app.EntryView(nil), sig.searchEntries.Peek()...)
	for i := range sEntries {
		if sEntries[i].Entry.ID == ev.Entry.ID {
			sEntries[i] = ev
			break
		}
	}
	sig.searchEntries.Set(sEntries)
	s.mergeTags(ev.Tags)
}

// dropEntry 从时间线与搜索结果里移除一条记录。
func (s *State) dropEntry(id string) {
	sig := s.sig()
	entries := sig.entries.Peek()
	nextEntries := make([]app.EntryView, 0, len(entries))
	for _, ev := range entries {
		if ev.Entry.ID != id {
			nextEntries = append(nextEntries, ev)
		}
	}
	s.setEntries(nextEntries, sig.next.Peek())

	sEntries := sig.searchEntries.Peek()
	nextSearch := make([]app.EntryView, 0, len(sEntries))
	removed := false
	for _, ev := range sEntries {
		if ev.Entry.ID == id {
			removed = true
			continue
		}
		nextSearch = append(nextSearch, ev)
	}
	sig.searchEntries.Set(nextSearch)
	if removed {
		sig.searchTotal.Update(func(n int) int {
			if n > 0 {
				return n - 1
			}
			return 0
		})
	}
}

// snippetSpans 构造搜索结果顶部的命中摘要；正文没命中时退回标签名。
func snippetSpans(ev app.EntryView, q string) []ui.Span {
	if q == "" {
		return nil
	}
	if spans, ok := highlightSpan(ev.Entry.Body, q); ok {
		return spans
	}
	for _, tag := range ev.Tags {
		if spans, ok := highlightSpan("#"+tag.Name, q); ok {
			return spans
		}
	}
	return nil
}

// highlightSpan 截取命中前后的一小段，并给命中部分加 Selection 底。
func highlightSpan(body, query string) ([]ui.Span, bool) {
	lower := strings.ToLower(body)
	idx := strings.Index(lower, strings.ToLower(query))
	if idx < 0 {
		return nil, false
	}
	r := []rune(body)
	start := len([]rune(body[:idx]))
	n := len([]rune(query))
	if n == 0 || start+n > len(r) {
		return nil, false
	}

	from := start - 40
	if from < 0 {
		from = 0
	}
	to := start + n + 60
	if to > len(r) {
		to = len(r)
	}
	clean := func(rs []rune) string {
		out := strings.ReplaceAll(string(rs), "\r", "")
		out = strings.ReplaceAll(out, "\n", " ")
		return out
	}
	before := clean(r[from:start])
	match := clean(r[start : start+n])
	after := clean(r[start+n : to])
	if from > 0 {
		before = "…" + before
	}
	if to < len(r) {
		after += "…"
	}
	spans := make([]ui.Span, 0, 3)
	if before != "" {
		spans = append(spans, ui.Span{Text: before, Style: style.Of(style.FontSize(11), style.TextColor(style.Palette.TextMuted))})
	}
	spans = append(spans, ui.Span{Text: match, Style: style.Of(style.FontSize(11), style.TextColor(style.Palette.Text), style.Background(style.Palette.Selection))})
	if after != "" {
		spans = append(spans, ui.Span{Text: after, Style: style.Of(style.FontSize(11), style.TextColor(style.Palette.TextMuted))})
	}
	return spans, true
}

type byteSpan struct {
	start int
	end   int
}

// highlightMarkdownBody 借助 markdown AST 只在普通 Text 行内片段里包裹 <mark>，
// 绝不改写代码块、行内代码、原 HTML、自动链接或链接目标。
func highlightMarkdownBody(body, query string) (string, int, bool) {
	q := strings.TrimSpace(query)
	if q == "" || body == "" {
		return body, -1, false
	}
	qRunes := toLowerRunes(q)
	if len(qRunes) == 0 {
		return body, -1, false
	}

	doc := parser.Parse(body)
	var hits []byteSpan
	for i := 0; i < doc.Len(); i++ {
		inlines := doc.Inlines(i)
		for k := 0; k < len(inlines); {
			in := inlines[k]
			switch in.Kind {
			case parser.Text:
				if in.Start >= 0 && in.End <= len(body) && in.Start < in.End {
					seg := body[in.Start:in.End]
					if seg == in.Text {
						for _, m := range findRuneMatches(seg, qRunes) {
							hits = append(hits, byteSpan{start: in.Start + m[0], end: in.Start + m[1]})
						}
					}
				}
				k++
			case parser.Code, parser.HTML, parser.Math, parser.Image:
				if in.Next > k {
					k = in.Next
				} else {
					k++
				}
			default:
				if in.Kind == parser.Link && in.Auto {
					if in.Next > k {
						k = in.Next
					} else {
						k++
					}
					continue
				}
				k++
			}
		}
	}
	if len(hits) == 0 {
		return body, -1, false
	}

	sort.Slice(hits, func(i, j int) bool {
		if hits[i].start != hits[j].start {
			return hits[i].start < hits[j].start
		}
		return hits[i].end < hits[j].end
	})

	var b strings.Builder
	b.Grow(len(body) + len(hits)*13)
	cursor := 0
	firstHit := -1
	for _, h := range hits {
		if h.start < cursor || h.start >= h.end || h.end > len(body) {
			continue
		}
		if firstHit < 0 {
			firstHit = h.start
		}
		b.WriteString(body[cursor:h.start])
		b.WriteString("<mark>")
		b.WriteString(escapeMarkText(body[h.start:h.end]))
		b.WriteString("</mark>")
		cursor = h.end
	}
	if firstHit < 0 {
		return body, -1, false
	}
	b.WriteString(body[cursor:])
	return b.String(), firstHit, true
}

func toLowerRunes(s string) []rune {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		out = append(out, unicode.ToLower(r))
	}
	return out
}

func findRuneMatches(seg string, q []rune) [][2]int {
	type runePos struct {
		r     rune
		start int
		end   int
	}
	pos := make([]runePos, 0, len(seg))
	for i, r := range seg {
		pos = append(pos, runePos{r: unicode.ToLower(r), start: i, end: i + len(string(r))})
	}
	if len(pos) < len(q) {
		return nil
	}
	var out [][2]int
	for i := 0; i <= len(pos)-len(q); {
		matched := true
		for j := 0; j < len(q); j++ {
			if pos[i+j].r != q[j] {
				matched = false
				break
			}
		}
		if matched {
			out = append(out, [2]int{pos[i].start, pos[i+len(q)-1].end})
			i += len(q)
			continue
		}
		i++
	}
	return out
}

func escapeMarkText(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func matchVisibleInCollapsed(body string, hitByte int, maxLines int) bool {
	if hitByte < 0 || hitByte > len(body) {
		return false
	}
	head := body[:hitByte]
	if strings.Count(head, "\n") >= maxLines-1 {
		return false
	}
	return len([]rune(head)) < 260
}

func tagMatchesQuery(tag model.Tag, query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return false
	}
	return strings.Contains(strings.ToLower(tag.Name), q)
}

// compactDayHeaderRow 共用于搜索结果（38px）与回收站（40px）的纯排版日期头，左缘对齐正文轴线。
func (s *State) compactDayHeaderRow(day model.Day, height float32, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	rowEl := ui.Row().Style(
		style.Width(func() float32 { return g.Get().contentW }),
		style.Height(height),
		style.Background(style.Palette.Background),
		style.Align(style.Center),
	).Draw(func(p *ui.Painter, box ui.Rect) {
		curG := g.Peek()
		hx := curG.headerX()
		p.Fill(ui.Rect{X: box.X + hx, Y: box.Y + box.H - 1, W: curG.bodyEnd() - hx, H: 1}, style.Palette.Border, 0)
	}).Children(func() {
		ui.Box().Style(style.Width(func() float32 { return g.Get().headerX() }))
		ui.Row().Style(style.Align(style.End), style.Gap(8)).Children(func() {
			ui.Text(func() string {
				return texts.Get().dayLabel(day, s.todayModelSig())
			}).Style(styleTabularNum, style.FontSize(14), style.FontWeight(style.Semibold), style.TextColor(style.Palette.Text))
			ui.Box().Style(style.Padding(0, 0, 1, 0)).Children(func() {
				ui.Text(func() string {
					return texts.Get().daySub(day, s.todayModelSig())
				}).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
			})
		})
	})
	ui.Effect(func() {
		g.Get()
		rowEl.Repaint()
	})
}

// noResultsRow 是搜索无结果时占据内容区的提示。
func (s *State) noResultsRow(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	minAreaH := func() float32 {
		h := c.Size().Get().Height - 44 - 140
		if h < 220 {
			return 220
		}
		return h
	}
	ui.Column().Style(
		style.Width(func() float32 { return g.Get().contentW }),
		style.Height(minAreaH),
		style.Align(style.Center),
		style.Justify(style.Center),
	).Children(func() {
		emptyStateBlock(
			func() float32 { return g.Get().bodyW },
			iconSearch,
			func() string {
				t := texts.Get()
				aq := sig.searchAppliedQuery.Get()
				ft := sig.filterTag.Get()
				switch {
				case aq != "" && ft != nil:
					return t.noResultsBoth(ft.Name, aq)
				case aq != "":
					return t.noResults(aq)
				case ft != nil:
					return t.noTagResults(ft.Name)
				}
				return ""
			},
			nil,
			func() {
				ui.Show(s.isSearchActive, func() {
					btnLabel := func() string {
						t := texts.Get()
						if sig.filterTag.Get() == nil {
							return t.clearSearch
						}
						return t.clearFilters
					}
					ui.ButtonBase().
						Style(style.Height(controlButton), style.Padding(0, 14), style.Radius(radiusControl), styleElevatedPillHover).
						FocusRingOffset(-1).
						Label(btnLabel).
						OnClick(s.clearSearch).
						Children(func() {
							ui.Text(btnLabel).Style(style.FontSize(sizeSmall), style.FontWeight(style.Medium), style.TextColor(style.Palette.Text))
						})
				})
			},
		)
	})
}

// restoreScroll 在退出搜索后把视口放回打开搜索时的那条记录。
func (s *State) restoreScroll() {
	if s.signals == nil || s.listEl == nil || s.signals.rows == nil {
		return
	}
	sig := s.signals
	id := sig.searchRestoreID
	sig.searchRestoreID = ""
	if id == "" {
		return
	}
	ui.Flush()
	for i, r := range sig.rows.Peek() {
		if r.kind == rowEntry && r.entry.Entry.ID == id {
			s.listEl.ScrollTo(i, style.Start)
			return
		}
	}
}

// refreshFirst 重新取未筛选的时间线首屏，并让新记录短暂高亮。
func (s *State) refreshFirst(flashID string) {
	c := ui.Current()
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	s.Actions.FirstPage(func(page app.TimelinePage, err error) {
		if err != nil {
			s.showError(s.text().loadFailed, nil)
			return
		}
		s.setEntries(page.Entries, page.Next)
		if flashID != "" {
			s.triggerEntryFlash(c, flashID)
		}
		sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
	})
}
