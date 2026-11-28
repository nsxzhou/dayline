package view

import (
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

// searchDelay 是搜索输入的防抖。设计说明 §6.1。
const searchDelay = 150 * time.Millisecond

// searchState 是顶栏搜索与标签筛选的界面状态。
type searchState struct {
	open  bool
	input string

	appliedQuery string
	appliedTag   string
	entries      []app.EntryView
	next         *app.TimelineCursor
	total        int

	due       time.Time
	composing bool
	focusNow  bool
	scrollTop bool

	// anchorID 是打开搜索时视口顶部那条记录；清除搜索后回到它。
	anchorID  string
	restoreID string

	gen     int
	loading bool
	failed  bool
	settled bool
}

// searchActive 报告当前是否以搜索结果代替普通时间线。
func (s *State) searchActive() bool {
	return strings.TrimSpace(s.search.input) != "" || s.filterTag != nil
}

func (s *State) searchTagKey() string {
	if s.filterTag == nil {
		return ""
	}
	return s.filterTag.Key
}

// openSearch 展开顶栏搜索行并记住当前滚动位置。
func (s *State) openSearch(c *ui.Context) {
	if !s.search.open {
		s.search.anchorID = s.firstVisibleEntryID()
	}
	s.search.open = true
	s.search.focusNow = true
	c.Invalidate()
}

// clearSearch 关闭搜索、清除标签筛选并回到搜索前的位置。
func (s *State) clearSearch(c *ui.Context) {
	s.search.gen++
	s.search.open = false
	s.search.input = ""
	s.search.appliedQuery = ""
	s.search.appliedTag = ""
	s.search.entries = nil
	s.search.next = nil
	s.search.total = 0
	s.search.due = time.Time{}
	s.search.loading = false
	s.search.settled = false
	s.filterTag = nil
	s.filterOpen = false
	s.filterQuery = ""
	if s.search.anchorID != "" {
		s.search.restoreID = s.search.anchorID
	}
	s.search.anchorID = ""
	s.list.Handle.Focus(c)
	c.Invalidate()
}

// clearQuery 清空关键词与筛选。
func (s *State) clearQuery(c *ui.Context) {
	s.search.gen++
	s.search.open = false
	s.search.input = ""
	s.search.appliedQuery = ""
	s.search.appliedTag = ""
	s.search.entries = nil
	s.search.next = nil
	s.search.total = 0
	s.search.due = time.Time{}
	s.search.loading = false
	s.search.settled = false
	s.filterTag = nil
	s.filterQuery = ""
	if s.search.anchorID != "" {
		s.search.restoreID = s.search.anchorID
	}
	c.Invalidate()
}

// firstVisibleEntryID 从上一帧的列表里取视口顶部最近的记录 id。
func (s *State) firstVisibleEntryID() string {
	first, last := s.list.Visible()
	if first < 0 || first >= len(s.visible) {
		return ""
	}
	if last >= len(s.visible) {
		last = len(s.visible) - 1
	}
	for i := first; i <= last; i++ {
		if r := s.visible[i]; r.kind == rowEntry {
			return r.entry.Entry.ID
		}
	}
	for i := first - 1; i >= 0; i-- {
		if r := s.visible[i]; r.kind == rowEntry {
			return r.entry.Entry.ID
		}
	}
	return ""
}

// armSearch 在输入停顿 searchDelay 后发起查询；输入法组合期间不触发。
func (s *State) armSearch(c *ui.Context) {
	q := strings.TrimSpace(s.search.input)
	tag := s.searchTagKey()
	if q == "" && tag == "" {
		if s.search.appliedQuery != "" || s.search.appliedTag != "" {
			s.search.gen++
			s.search.appliedQuery = ""
			s.search.appliedTag = ""
			s.search.entries = nil
			s.search.next = nil
			s.search.total = 0
			s.search.loading = false
			s.search.settled = false
			if s.search.anchorID != "" {
				s.search.restoreID = s.search.anchorID
			}
			c.Invalidate()
		}
		return
	}
	if q == s.search.appliedQuery && tag == s.search.appliedTag {
		return
	}
	if s.search.composing {
		c.After(100 * time.Millisecond)
		return
	}
	now := c.Now()
	if s.search.due.IsZero() {
		s.search.due = now.Add(searchDelay)
	}
	if now.Before(s.search.due) {
		c.After(s.search.due.Sub(now))
		return
	}
	s.search.due = time.Time{}
	s.issueSearch(c, q, tag, nil)
}

// issueSearch 发起一次查询；更新请求会让更早的结果作废。
func (s *State) issueSearch(c *ui.Context, query, tag string, after *app.TimelineCursor) {
	if s.Actions == nil {
		return
	}
	s.search.gen++
	gen := s.search.gen
	s.search.appliedQuery = query
	s.search.appliedTag = tag
	s.search.loading = true
	s.loadingSince = c.Now()
	s.loadingShown = false
	s.Actions.Search(query, tag, after, func(page app.SearchPage, err error) {
		if gen != s.search.gen {
			return
		}
		s.search.loading = false
		s.loadingSince = time.Time{}
		s.loadingShown = false
		s.search.settled = true
		if err != nil {
			s.search.failed = true
			s.showError(s.text().searchFailed, func() { s.errBar = nil; s.issueSearch(c, s.search.appliedQuery, s.search.appliedTag, nil) })
			c.Invalidate()
			return
		}
		s.search.failed = false
		if after == nil {
			s.search.entries = page.Entries
			s.search.total = page.Total
			s.search.next = page.Next
			s.search.scrollTop = true
		} else {
			seen := make(map[string]bool, len(s.search.entries))
			for _, ev := range s.search.entries {
				seen[ev.Entry.ID] = true
			}
			for _, ev := range page.Entries {
				if !seen[ev.Entry.ID] {
					seen[ev.Entry.ID] = true
					s.search.entries = append(s.search.entries, ev)
				}
			}
			s.search.next = page.Next
		}
		c.Invalidate()
	})
}

// loadMoreSearch 取搜索结果的下一页。
func (s *State) loadMoreSearch(c *ui.Context) {
	if s.search.loading || s.search.next == nil {
		return
	}
	after := *s.search.next
	s.issueSearch(c, s.search.appliedQuery, s.search.appliedTag, &after)
}

// setFilter 选中一个标签（nil 为清除）并立即重新查询。
func (s *State) setFilter(c *ui.Context, tag *model.Tag) {
	s.filterTag = tag
	s.filterOpen = false
	if !s.search.open {
		s.search.anchorID = s.firstVisibleEntryID()
		s.search.open = true
	}
	q := strings.TrimSpace(s.search.input)
	tagKey := s.searchTagKey()
	if q == "" && tagKey == "" {
		s.clearQuery(c)
		return
	}
	s.search.due = time.Time{}
	s.issueSearch(c, q, tagKey, nil)
}

// openFilter 打开标签筛选与管理浮层，需要时加载标签统计。
func (s *State) openFilter(c *ui.Context) {
	s.filterOpen = true
	s.tagEdit = nil
	s.tagMerge = nil
	s.reloadTags(c)
	c.Invalidate()
}

func (s *State) reloadTags(c *ui.Context) {
	if s.tagsLoading || s.Actions == nil {
		return
	}
	if s.tagsLoaded {
		return
	}
	s.tagsLoading = true
	s.Actions.AllTagUsages(func(list []app.TagOverview, err error) {
		s.tagsLoading = false
		if err == nil {
			s.tagOverviews = list
			tags := make([]model.Tag, len(list))
			var usages []model.TagUsage
			for i, o := range list {
				tags[i] = o.Tag
				if o.AliveEntries > 0 {
					usages = append(usages, model.TagUsage{Tag: o.Tag, Entries: o.AliveEntries})
				}
			}
			s.Tags = tags
			s.tagUsages = usages
			s.tagsLoaded = true
		}
		c.Invalidate()
	})
}

func (s *State) refreshUnexportedDays(c *ui.Context) {
	if s.Actions == nil || s.Host != HostMain {
		return
	}
	s.Actions.UnexportedDays(func(n int, err error) {
		if err == nil {
			s.UnexportedDays = n
			c.Invalidate()
		}
	})
}

// filteredTagOverviews 返回符合筛选框输入的标签（拆为有存活记录与未使用两组）。
func (s *State) filteredTagOverviews() (active, unused []app.TagOverview) {
	q := strings.ToLower(strings.TrimSpace(s.filterQuery))
	for _, o := range s.tagOverviews {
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
	out := make([]row, 0, len(s.search.entries)+6)
	out = append(out, row{kind: rowComposer})
	if len(s.search.entries) == 0 {
		if s.search.settled && !s.search.failed {
			out = append(out, row{kind: rowNoResults})
		}
		if s.loadingShown {
			out = append(out, row{kind: rowLoading})
		}
		out = append(out, row{kind: rowBottomSpacer})
		return out
	}
	if s.search.settled && !s.search.failed {
		out = append(out, row{kind: rowSearchStatus})
	}
	last := model.Day("")
	for _, ev := range s.search.entries {
		if ev.Entry.Day != last {
			out = append(out, row{kind: rowSearchHeader, day: ev.Entry.Day})
			last = ev.Entry.Day
		}
		out = append(out, row{kind: rowEntry, entry: ev})
	}
	if s.loadingShown {
		out = append(out, row{kind: rowLoading})
	}
	out = append(out, row{kind: rowBottomSpacer})
	return out
}

// searchStatusRow 在搜索结果顶部显示命中条数与快捷清除入口。
func (s *State) searchStatusRow(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.contentW).Padding(4, 0, 4, 0).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(box, pal.Paper, 0)
		}).
		Children(func() {
			ui.Box(c).Width(g.bandX())
			ui.Row(c).Width(g.bandW()).AlignItems(ui.Center).Children(func() {
				ui.Text(c, t.searchResults(s.search.total)).FontSize(sizeMeta).
					TextColor(pal.Muted).Role(ui.RoleStatus)
				ui.Box(c).Grow(1)
				b := textButton(c, pal, t.clearSearch, t.clearSearch)
				if b.Clicked() {
					s.clearSearch(c)
				}
			})
		})
}

// updateEntry 把用例返回的记录同时写回时间线与搜索结果。
func (s *State) updateEntry(ev app.EntryView) {
	for i := range s.Entries {
		if s.Entries[i].Entry.ID == ev.Entry.ID {
			s.Entries[i] = ev
			break
		}
	}
	for i := range s.search.entries {
		if s.search.entries[i].Entry.ID == ev.Entry.ID {
			s.search.entries[i] = ev
			break
		}
	}
	s.mergeTags(ev.Tags)
}

// dropEntry 从时间线与搜索结果里移除一条记录。
func (s *State) dropEntry(id string) {
	for i := range s.Entries {
		if s.Entries[i].Entry.ID == id {
			s.Entries = append(s.Entries[:i], s.Entries[i+1:]...)
			break
		}
	}
	for i := range s.search.entries {
		if s.search.entries[i].Entry.ID == id {
			s.search.entries = append(s.search.entries[:i], s.search.entries[i+1:]...)
			if s.search.total > 0 {
				s.search.total--
			}
			break
		}
	}
}

// snippetSpans 构造搜索结果顶部的命中摘要；正文没命中时退回标签名。
func (s *State) snippetSpans(ev app.EntryView, pal Palette) []ui.Span {
	q := s.search.appliedQuery
	if q == "" {
		return nil
	}
	if spans, ok := highlightSpan(ev.Entry.Body, q, pal); ok {
		return spans
	}
	for _, tag := range ev.Tags {
		if spans, ok := highlightSpan("#"+tag.Name, q, pal); ok {
			return spans
		}
	}
	return nil
}

// highlightSpan 截取命中前后的一小段，并给命中部分加 Selection 底。
func highlightSpan(text, query string, pal Palette) ([]ui.Span, bool) {
	lower := strings.ToLower(text)
	idx := strings.Index(lower, strings.ToLower(query))
	if idx < 0 {
		return nil, false
	}
	r := []rune(text)
	start := len([]rune(text[:idx]))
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
		spans = append(spans, ui.Span{Text: before, Size: 11, Color: pal.Muted})
	}
	spans = append(spans, ui.Span{Text: match, Size: 11, Color: pal.Ink, Background: pal.Selection})
	if after != "" {
		spans = append(spans, ui.Span{Text: after, Size: 11, Color: pal.Muted})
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

// searchHeaderRow 是搜索结果里 38px 的纯排版日期头。
func (s *State) searchHeaderRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.contentW).Height(38).Background(pal.Paper).AlignItems(ui.Center).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(box, pal.Paper, 0)
			p.Fill(ui.Rect{X: box.X + g.bandX(), Y: box.Y + box.H - 1, W: g.bandW(), H: 1}, pal.Border, 0)
		}).
		Children(func() {
			ui.Box(c).Width(g.bandX())
			ui.Row(c).AlignItems(ui.End).Gap(8).Children(func() {
				ui.Text(c, t.dayLabel(r.day, today)).FontSize(13).FontWeight(600).TextColor(pal.Ink)
				ui.Box(c).Padding(0, 0, 1, 0).Children(func() {
					ui.Text(c, t.daySub(r.day, today)).FontSize(11).TextColor(pal.Muted)
				})
			})
		})
}

// noResultsRow 是搜索无结果时占据内容区的提示。
func (s *State) noResultsRow(c *ui.Context, t text, pal Palette, g geometry) {
	h := s.viewportH - 44 - 140
	if h < 220 {
		h = 220
	}
	msg := ""
	switch {
	case s.search.appliedQuery != "" && s.filterTag != nil:
		msg = t.noResultsBoth(s.filterTag.Name, s.search.appliedQuery)
	case s.search.appliedQuery != "":
		msg = t.noResults(s.search.appliedQuery)
	case s.filterTag != nil:
		msg = t.noTagResults(s.filterTag.Name)
	}
	ui.Column(c).Width(g.contentW).Height(h).AlignItems(ui.Center).Justify(ui.Center).Gap(10).Children(func() {
		ui.Text(c, msg).Width(g.bodyW).TextAlign(ui.Center).FontSize(14).LineHeight(1.6).TextColor(pal.Muted).Role(ui.RoleStatus)
		if s.searchActive() {
			label := t.clearFilters
			if s.filterTag == nil {
				label = t.clearSearch
			}
			b := ui.ButtonBase(c).Height(controlButton).Padding(0, 12).Radius(radiusControl).Label(label)
			b = filledButtonHover(b, pal, true)
			b.Children(func() {
				ui.Text(c, label).FontSize(sizeSmall).FontWeight(500).TextColor(pal.Ink)
			})
			if b.Clicked() {
				s.clearSearch(c)
			}
		}
	})
}

// restoreScroll 在退出搜索后把视口放回打开搜索时的那条记录。
func (s *State) restoreScroll(rows []row) {
	id := s.search.restoreID
	s.search.restoreID = ""
	if id == "" {
		return
	}
	for i, r := range rows {
		if r.kind == rowEntry && r.entry.Entry.ID == id {
			s.list.ScrollTo(i, ui.Start)
			return
		}
	}
}

// refreshFirst 重新取未筛选的时间线首屏，并让新记录短暂高亮。
func (s *State) refreshFirst(c *ui.Context, flashID string) {
	if s.Actions == nil {
		return
	}
	s.Actions.FirstPage(func(page app.TimelinePage, err error) {
		if err != nil {
			s.showError(s.text().loadFailed, nil)
			c.Invalidate()
			return
		}
		s.Entries = page.Entries
		s.Next = page.Next
		if flashID != "" {
			s.flash = &flashState{id: flashID, until: c.Now().Add(1200 * time.Millisecond)}
		}
		s.composer.scrollTop = true
		c.Invalidate()
	})
}
