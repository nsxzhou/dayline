(function () {
  'use strict';

  /* ============================================================
     Dayline · 刻度纸 — merged interactive prototype
     One data store drives the main window, search, trash, settings
     and the edge panel, so every draft state is linked.
     ============================================================ */

  const TODAY = '2026-11-23';

  const DAYS = {
    '2026-11-23': { num: 23, rel: { zh: '今天', en: 'Today' }, sub: { zh: '十一月 · 周一', en: 'November · Monday' }, week: { zh: '周一', en: 'Mon' } },
    '2026-11-22': { num: 22, rel: { zh: '昨天', en: 'Yesterday' }, sub: { zh: '十一月 · 周日', en: 'November · Sunday' }, week: { zh: '周日', en: 'Sun' } },
    '2026-11-21': { num: 21, rel: { zh: '11月21日', en: 'Nov 21' }, sub: { zh: '周六', en: 'Saturday' }, week: { zh: '周六', en: 'Sat' } },
    '2026-10-20': { num: 20, rel: { zh: '10月20日', en: 'Oct 20' }, sub: { zh: '周二', en: 'Tuesday' }, week: { zh: '周二', en: 'Tue' } }
  };
  const DAY_ORDER = Object.keys(DAYS);
  const dayRank = d => { const i = DAY_ORDER.indexOf(d); return i < 0 ? 99 : i; };

  const COPY = {
    zh: {
      shellTag: '刻度纸 · 交互原型',
      sceneMain: '主窗口', sceneEdge: '边缘面板',
      guide: '导览', narrow: '窄窗',
      themeToDark: '切到深色', themeToLight: '切到浅色',
      footView: '当前',

      sTimeline: '时间线', sCalendar: '月历', sComposer: '速记展开', sSearch: '搜索结果', sSearchEmpty: '搜索无结果',
      sTrash: '回收站', sTrashEmpty: '回收站空', sSettings: '设置', sTodayEmpty: '今天空',
      sDark: '深色', sNarrow: '窄窗',
      sEdgeRest: '书签', sEdgePreview: '悬停预览', sEdgePanel: '展开面板', sEdgeComposing: '写作',
      sEdgePinned: '钉住', sEdgeEmpty: '今天空', sEdgeError: '保存失败', sEdgeAutohide: '自动隐藏',
      sEdgeFullscreen: '全屏覆盖', sEdgeHistory: '历史滚动',

      guideTitle: '状态索引', guideMain: '主窗口', guideEdge: '边缘面板',

      jumpTo: '跳到日期：', top: '回到今天顶部',
      search: '搜索', searchPh: '搜索记录', results: '{n} 条结果', records: '{n} 条记录',
      clearSearch: '清除搜索', more: '更多', backTimeline: '返回时间线', trash: '回收站',
      cleanCount: '{n} 条可清理', cleanBtn: '清理可删除项…',
      menuSettings: '设置…', menuTrash: '回收站', menuExport: '导出…',
      copy: '复制', copied: '已复制到剪贴板', copyFail: '复制失败', delete: '删除', edit: '编辑', save: '保存',
      task: '任务', addTask: '+ 任务', removeTask: '移除任务', quoteSource: '出处（可选）',
      addTag: '+ 标签', addTagLabel: '添加标签', clearFilter: '清除标签筛选：{tag}', clearFilterShort: '清除标签筛选',
      movedToTrash: '已移到回收站', undo: '撤销', restored: '已恢复', show: '查看',
      todayEmpty: '今天还没有记录。写下的第一句话会出现在这里。',
      trashEmpty: '回收站是空的。删除的记录会在这里保留，附件文件不会被删除。',
      searchEmpty: '没有找到包含“{q}”的记录。',
      searchEmptyTag: '没有找到带有 {q} 的记录。',
      searchEmptyBoth: '没有找到同时包含“{q}”和 {tag} 的记录。',
      capturePh: '记下此刻…', draft: '草稿', addAttachment: '添加附件', record: '记录',
      now: '现在', today: '今天', yesterday: '昨天', calendar: '月历', prevMonth: '上个月', nextMonth: '下个月',
      attachments: '{n} 个附件', cleanable: '可清理', restore: '恢复', deleteForever: '彻底删除',
      confirmTitle: '彻底删除这条记录？',
      confirmBody: '记录会被永久删除，无法恢复。附件文件仍会保留在库中。',
      cancel: '取消', deleteDone: '已彻底删除', cleanDone: '已清理可删除项',
      restoredTo: '已恢复到 {d}',

      settingsTitle: '设置', close: '关闭',
      general: '通用', language: '语言', followSystem: '跟随系统', chinese: '简体中文',
      timeFormat: '时间格式', h24: '24 小时', h12: '12 小时',
      library: '库', libLocation: '库位置', change: '更改…', showFinder: '在 Finder 中显示',
      exportSection: '导出', lastExport: '上次导出', exportBtn: '导出…',
      about: '关于', version: '版本',

      pin: '钉住面板', pinned: '已钉住', openMain: '在主窗口中打开', closePanel: '收起面板',
      previewOpen: '点击展开', autoHideTip: '悬停或 ⌥Space 展开',
      edgeError: '无法保存：磁盘已满。请腾出空间后重试。草稿已保留。', retry: '重试',
      monthRail: '11月',

      mockFolder: '原型里不会真的打开文件夹', mockExport: '原型里不会真的导出',
      mockAttach: '原型里不会真的添加附件', mockRetry: '这是失败态样例，没有真实写入',

      hintTimeline: '点击速记行开始写 · ⌘↩ 记录 · 点标签筛选',
      hintSearch: 'Esc 返回时间线 · 点击结果定位 · 点标签筛选',
      hintTrash: '悬停行显示操作 · 删除可撤销',
      hintEdge: '悬停书签预览 · 点击展开 · Esc 收起',
      hintSettings: 'Esc 关闭设置',

      exQuery: '遮罩', exQueryEmpty: '不存在的词',
      exampleDraft: '周一总是很难开始。先把这周要做的三件事写下来，再回邮件。'
    },
    en: {
      shellTag: 'Measured paper · interactive prototype',
      sceneMain: 'Window', sceneEdge: 'Edge panel',
      guide: 'Guide', narrow: 'Narrow',
      themeToDark: 'Switch to dark', themeToLight: 'Switch to light',
      footView: 'View',

      sTimeline: 'Timeline', sCalendar: 'Calendar', sComposer: 'Capture open', sSearch: 'Search results', sSearchEmpty: 'No results',
      sTrash: 'Trash', sTrashEmpty: 'Trash empty', sSettings: 'Settings', sTodayEmpty: 'Today empty',
      sDark: 'Dark', sNarrow: 'Narrow',
      sEdgeRest: 'Bookmark', sEdgePreview: 'Hover preview', sEdgePanel: 'Panel', sEdgeComposing: 'Composing',
      sEdgePinned: 'Pinned', sEdgeEmpty: 'Today empty', sEdgeError: 'Save failed', sEdgeAutohide: 'Auto-hide',
      sEdgeFullscreen: 'Full screen', sEdgeHistory: 'History scroll',

      guideTitle: 'State index', guideMain: 'Main window', guideEdge: 'Edge panel',

      jumpTo: 'Jump to date: ', top: 'Back to the top of today',
      search: 'Search', searchPh: 'Search entries', results: '{n} results', records: '{n} entries',
      clearSearch: 'Clear search', more: 'More', backTimeline: 'Back to timeline', trash: 'Trash',
      cleanCount: '{n} cleanable', cleanBtn: 'Clean up…',
      menuSettings: 'Settings…', menuTrash: 'Trash', menuExport: 'Export…',
      copy: 'Copy', copied: 'Copied to clipboard', copyFail: 'Couldn’t copy', delete: 'Delete', edit: 'Edit', save: 'Save',
      task: 'Task', addTask: '+ Task', removeTask: 'Remove task', quoteSource: 'Source (optional)',
      addTag: '+ Tag', addTagLabel: 'Add tag', clearFilter: 'Clear tag filter: {tag}', clearFilterShort: 'Clear tag filter',
      movedToTrash: 'Moved to trash', undo: 'Undo', restored: 'Restored', show: 'Show',
      todayEmpty: 'No entries today yet. The first thing you write will appear here.',
      trashEmpty: 'Trash is empty. Deleted entries stay here; attachment files are not deleted.',
      searchEmpty: 'No entries contain “{q}”.',
      searchEmptyTag: 'No entries with {q}.',
      searchEmptyBoth: 'No entries contain both “{q}” and {tag}.',
      capturePh: 'Capture this moment…', draft: 'Draft', addAttachment: 'Add attachment', record: 'Record',
      now: 'Now', today: 'Today', yesterday: 'Yesterday', calendar: 'Calendar', prevMonth: 'Previous month', nextMonth: 'Next month',
      attachments: '{n} attachment', cleanable: 'Cleanable', restore: 'Restore', deleteForever: 'Delete forever',
      confirmTitle: 'Delete this entry forever?',
      confirmBody: 'The entry will be permanently deleted and can’t be recovered. Attachment files stay in the library.',
      cancel: 'Cancel', deleteDone: 'Deleted permanently', cleanDone: 'Cleanable entries removed',
      restoredTo: 'Restored to {d}',

      settingsTitle: 'Settings', close: 'Close',
      general: 'General', language: 'Language', followSystem: 'System', chinese: '简体中文',
      timeFormat: 'Time Format', h24: '24-Hour', h12: '12-Hour',
      library: 'Library', libLocation: 'Library Location', change: 'Change…', showFinder: 'Show in Finder',
      exportSection: 'Export', lastExport: 'Last Export', exportBtn: 'Export…',
      about: 'About', version: 'Version',

      pin: 'Pin panel', pinned: 'Pinned', openMain: 'Open in main window', closePanel: 'Close panel',
      previewOpen: 'Click to open', autoHideTip: 'Hover or ⌥Space to open',
      edgeError: 'Couldn’t save: the disk is full. Free up space and try again. Your draft is kept.', retry: 'Retry',
      monthRail: 'Nov',

      mockFolder: 'The prototype doesn’t open folders', mockExport: 'The prototype doesn’t export files',
      mockAttach: 'The prototype doesn’t add attachments', mockRetry: 'This is a failure-state sample; nothing was written',

      hintTimeline: 'Click the line to write · ⌘↩ to save · click a tag to search',
      hintSearch: 'Esc back to timeline · click a result to locate it · tags filter',
      hintTrash: 'Hover a row for actions · deletes are undoable',
      hintEdge: 'Hover the bookmark to preview · click to open · Esc closes',
      hintSettings: 'Esc closes settings',

      exQuery: 'mask', exQueryEmpty: 'qwerty',
      exampleDraft: 'Mondays are hard to start. Write down the three things this week, then get back to email.'
    }
  };

  const ICON = {
    search: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true"><circle cx="7.2" cy="7.2" r="4.4"/><path d="M10.5 10.5 14 14"/></svg>',
    more: '<svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><circle cx="3.4" cy="8" r="1.1"/><circle cx="8" cy="8" r="1.1"/><circle cx="12.6" cy="8" r="1.1"/></svg>',
    clip: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" aria-hidden="true"><path d="M10.8 4.2 5.5 9.5a2 2 0 0 0 2.8 2.8l5-5a3.3 3.3 0 0 0-4.7-4.7L3.8 7.4a4.6 4.6 0 0 0 6.5 6.5l4-4"/></svg>',
    back: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M10 3.5 5.5 8 10 12.5"/></svg>',
    check: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2.2" aria-hidden="true"><path d="M3.5 8.5 6.5 11.5 12.5 5.5"/></svg>',
    chevdown: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M4 6.5 8 10.5 12 6.5"/></svg>',
    chevright: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M6 3.5 10.5 8 6 12.5"/></svg>',
    pin: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true"><path d="M9.2 2.2l4.6 4.6-2.4 2.4-.3 3.1-3-3-3.4 3.4-.8-.8 3.4-3.4-3-3 3.1-.3z"/></svg>',
    open: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true"><path d="M6.2 3H3v10h10v-3.2"/><path d="M9.2 3H13v3.8"/><path d="M13 3 7.4 8.6"/></svg>',
    file: '<svg class="file-icon" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.3" aria-hidden="true"><path d="M4 1.8h5l3 3v9.4H4z"/><path d="M9 1.8v3h3"/></svg>',
    moon: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true"><path d="M13.2 9.4A5.6 5.6 0 0 1 6.6 2.8 5.9 5.9 0 1 0 13.2 9.4z"/></svg>',
    close: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><path d="M4 4l8 8M12 4l-8 8"/></svg>',
    sun: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true"><circle cx="8" cy="8" r="2.7"/><path d="M8 1.4v1.6M8 13v1.6M1.4 8h1.6M13 8h1.6M3.3 3.3l1.1 1.1M11.6 11.6l1.1 1.1M12.7 3.3l-1.1 1.1M4.4 11.6l-1.1 1.1"/></svg>'
  };

  function makeEntries() {
    return [
      { id: 'e1', day: TODAY, minutes: 845, kind: 'text',
        text: { zh: '把评审意见整理成了三条，明天逐条过。', en: 'Folded the review notes into three items. Tomorrow I’ll go through them one by one.' },
        tags: ['dayline', 'design'],
        file: { stem: { zh: '设计稿终稿-v2-已确认-2026-11-23', en: 'dayline-design-notes-final-v2-approved-2026-11-23' },
                tail: '.pdf', size: '1.2 MB',
                full: { zh: '设计稿终稿-v2-已确认-2026-11-23.pdf', en: 'dayline-design-notes-final-v2-approved-2026-11-23.pdf' } } },
      { id: 'e2', day: TODAY, minutes: 760, kind: 'tasks',
        intro: { zh: '下午剩下三件事：', en: 'Three things left this afternoon:' },
        tasks: [
          { id: 't1', done: true, text: { zh: '把吸顶标题的遮罩补完', en: 'Finish the sticky header mask' } },
          { id: 't2', done: false, text: { zh: '给跨天补一个视图测试', en: 'Add a view test for midnight' } },
          { id: 't3', done: false, text: { zh: '把导出格式的文档过一遍', en: 'Read the export format doc' } }
        ], tags: ['dayline'] },
      { id: 'e3', day: TODAY, minutes: 666, kind: 'photo',
        text: { zh: '翻到上个月在山里的照片。那天雾压得很低，旗子一直在响。', en: 'Found a photo from the mountains last month. The fog sat low and the flags kept moving.' },
        tags: ['life'] },
      { id: 'e4', day: TODAY, minutes: 558, kind: 'quote',
        text: { zh: '「写作不是把想到的东西记下来，而是把没想清楚的东西想清楚。」', en: '“Writing is not writing down what you already think; it is thinking until it is clear.”' },
        source: { zh: '— 摘抄，11月19日', en: '— Notebook, Nov 19' }, tags: ['reading'] },
      { id: 'e5', day: TODAY, minutes: 462, kind: 'text',
        text: { zh: '早上六点就醒了，索性起来把昨天没写完的那段补完。', en: 'Woke at six and got up to finish the paragraph I left yesterday.' }, tags: ['life'] },

      { id: 'p1', day: '2026-11-22', minutes: 1275, kind: 'text',
        text: { zh: '晚上把吸顶标题的遮罩补完，跨天的时候线不再断。', en: 'Finished the sticky header mask in the evening; the spine no longer breaks at midnight.' }, tags: ['dayline'] },
      { id: 'p2', day: '2026-11-22', minutes: 1082, kind: 'text',
        text: { zh: '和 L 聊了半小时，决定 v1 不做音频。', en: 'Talked with L for half an hour; no audio in v1.' }, tags: ['notes'] },
      { id: 'p5', day: '2026-11-22', minutes: 980, kind: 'text',
        text: { zh: '把导出格式的文档过了一遍，JSON 和 Markdown 都对得上。', en: 'Went through the export format doc; JSON and Markdown both line up.' }, tags: ['dayline'] },
      { id: 'p6', day: '2026-11-22', minutes: 850, kind: 'text',
        text: { zh: '午后去楼下走了十分钟，回来把剩下的测试补完。', en: 'Walked downstairs for ten minutes after lunch, then finished the remaining tests.' }, tags: ['life'] },

      { id: 'p3', day: '2026-11-21', minutes: 612, kind: 'text',
        text: { zh: '把虚拟化的阈值记下来：一万条再做压力测试。', en: 'Wrote down the virtualization threshold: stress-test at ten thousand rows.' }, tags: ['dayline'] },
      { id: 'p4', day: '2026-11-21', minutes: 520, kind: 'text',
        text: { zh: '周六早上去菜市场，买到了很好的番茄。', en: 'Went to the market on Saturday morning and found very good tomatoes.' }, tags: ['life'] }
    ];
  }

  function makeTrash() {
    return [
      { id: 'x1', day: TODAY, deletedDay: TODAY, deletedMinutes: 860, kind: 'text',
        text: { zh: '设计稿定稿了，PDF 放在附件里。', en: 'The design draft is final; the PDF is attached.' },
        tags: ['design'], attachments: 1 },
      { id: 'x2', day: TODAY, deletedDay: TODAY, deletedMinutes: 785, kind: 'text',
        text: { zh: '把渲染层的虚拟化列表接完了，滚动不再掉帧。', en: 'Wired up the virtualized list in the render layer; scrolling no longer drops frames.' },
        tags: ['dayline'], attachments: 1 },
      { id: 'x3', day: '2026-10-20', deletedDay: '2026-10-20', deletedMinutes: 552, kind: 'text',
        text: { zh: '旧插件里那条竖线的实现，回头再看一眼。', en: 'Take another look at how the old plugin drew that vertical line.' },
        tags: ['dayline'], attachments: 1, cleanable: true }
    ];
  }

  const state = {
    lang: 'zh',
    langMode: 'system',
    theme: 'light',
    scene: 'main',
    narrow: false,
    h12: false,
    view: 'timeline',
    now: 14 * 60 + 32,
    entries: makeEntries(),
    trash: makeTrash(),
    query: '',
    tagFilter: null,
    composerOpen: false,
    draft: '',
    composerTags: [],
    edgeDraft: '',
    editingId: null,
    editDraft: '',
    editTasks: null,
    editSource: '',
    stickyDay: TODAY,
    calYear: 2026,
    calMonth: 10,
    settingsOpen: false,
    edge: 'rest',
    undo: null,
    restore: null,
    flashId: null,
    edgeScroll: 0,
    demo: { todayEmpty: false, trashEmpty: false, edgeEmpty: false },
    scroll: { timeline: 0, search: 0, trash: 0 }
  };

  let uid = 0;
  let undoTimer = null;
  let restoreTimer = null;
  let toastTimer = null;
  let hoverTimer = null;

  /* ---------------- helpers ---------------- */

  const $ = (sel, root) => (root || document).querySelector(sel);
  const $$ = (sel, root) => Array.prototype.slice.call((root || document).querySelectorAll(sel));

  function t(key, vars) {
    const dict = COPY[state.lang] || COPY.zh;
    let s = dict[key] != null ? dict[key] : (COPY.zh[key] != null ? COPY.zh[key] : key);
    if (vars) Object.keys(vars).forEach(k => { s = s.split('{' + k + '}').join(vars[k]); });
    return s;
  }

  function esc(value) {
    return String(value == null ? '' : value).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  }

  function hl(text, q) {
    const s = String(text == null ? '' : text);
    const needle = (q || '').trim();
    if (!needle) return esc(s);
    const lower = s.toLowerCase();
    const target = needle.toLowerCase();
    const marks = [];
    let from = 0;
    while (true) {
      const p = lower.indexOf(target, from);
      if (p < 0) break;
      marks.push([p, p + target.length]);
      from = p + target.length;
      if (from >= s.length) break;
    }
    if (!marks.length) return esc(s);
    let out = '';
    let cur = 0;
    marks.forEach(m => {
      out += esc(s.slice(cur, m[0])) + '<mark>' + esc(s.slice(m[0], m[1])) + '</mark>';
      cur = m[1];
    });
    return out + esc(s.slice(cur));
  }

  function fmt(minutes) {
    const m = Math.max(0, Math.min(24 * 60 - 1, minutes));
    const h = Math.floor(m / 60);
    const mm = String(m % 60).padStart(2, '0');
    if (!state.h12) return String(h).padStart(2, '0') + ':' + mm;
    const ap = h < 12 ? 'AM' : 'PM';
    let hh = h % 12;
    if (hh === 0) hh = 12;
    return hh + ':' + mm + ' ' + ap;
  }

  function dayMeta(day) { return DAYS[day] || { num: '', rel: { zh: day, en: day }, sub: { zh: '', en: '' }, week: { zh: '', en: '' } }; }
  function dayRel(day) { return dayMeta(day).rel[state.lang]; }
  function daySub(day) { return dayMeta(day).sub[state.lang]; }

  function dayEntries(day) {
    return state.entries.filter(e => e.day === day).sort((a, b) => b.minutes - a.minutes);
  }
  function liveDays() {
    const set = [];
    state.entries.forEach(e => { if (set.indexOf(e.day) === -1) set.push(e.day); });
    return set.sort((a, b) => dayRank(a) - dayRank(b));
  }
  function isTodayEmpty() { return state.demo.todayEmpty || dayEntries(TODAY).length === 0; }
  function isTrashEmpty() { return state.demo.trashEmpty || state.trash.length === 0; }
  function isEdgeEmpty() { return state.demo.edgeEmpty || dayEntries(TODAY).length === 0; }
  function cleanableCount() { return state.demo.trashEmpty ? 0 : state.trash.filter(e => e.cleanable).length; }

  function entryText(e) {
    const lang = state.lang;
    if (e.kind === 'tasks') return [e.intro[lang]].concat(e.tasks.map(x => x.text[lang])).join('\n');
    return e.text ? e.text[lang] : '';
  }

  function previewText(e) {
    const lang = state.lang;
    if (e.kind === 'tasks') return e.intro[lang];
    return e.text ? e.text[lang] : '';
  }

  function firstLine(text) {
    const line = String(text).trim().split('\n')[0];
    return line.length > 46 ? line.slice(0, 45) + '…' : line;
  }

  function searchBlob(e) {
    const parts = [entryText(e), e.tags.join(' ')];
    if (e.source) parts.push(e.source[state.lang]);
    if (e.file) parts.push(e.file.full[state.lang]);
    return parts.join(' ').toLowerCase();
  }

  function searchEntries() {
    const q = state.query.trim().toLowerCase();
    return state.entries.filter(e => {
      if (!e.tags && state.tagFilter) return false;
      if (state.tagFilter && e.tags.indexOf(state.tagFilter) === -1) return false;
      if (!q) return true;
      return searchBlob(e).indexOf(q) !== -1;
    });
  }

  function groupByDay(list) {
    const groups = [];
    list.forEach(e => {
      let g = groups.find(x => x.day === e.day);
      if (!g) { g = { day: e.day, items: [] }; groups.push(g); }
      g.items.push(e);
    });
    groups.sort((a, b) => dayRank(a.day) - dayRank(b.day));
    groups.forEach(g => g.items.sort((a, b) => b.minutes - a.minutes));
    return groups;
  }

  function groupTrash() {
    const items = state.demo.trashEmpty ? [] : state.trash.slice();
    const groups = [];
    items.forEach(e => {
      let g = groups.find(x => x.day === e.deletedDay);
      if (!g) { g = { day: e.deletedDay, items: [] }; groups.push(g); }
      g.items.push(e);
    });
    groups.sort((a, b) => dayRank(a.day) - dayRank(b.day));
    groups.forEach(g => g.items.sort((a, b) => b.deletedMinutes - a.deletedMinutes));
    return groups;
  }

  function countLabel(n) {
    return (state.query.trim() || state.tagFilter) ? t('results', { n }) : t('records', { n });
  }

  /* ---------------- shared markup ---------------- */

  function trafficHTML() {
    return '<div class="traffic" aria-hidden="true"><i class="r"></i><i class="y"></i><i class="g"></i></div>';
  }

  function tagsHTML(tags, asButtons) {
    return '<div class="tags">' + tags.map(tag => asButtons
      ? '<button class="tag" data-act="tag" data-tag="' + esc(tag) + '"><span class="hash">#</span>' + esc(tag) + '</button>'
      : '<span class="tag"><span class="hash">#</span>' + esc(tag) + '</span>'
    ).join('') + '</div>';
  }

  const ALL_TAGS = ['dayline', 'design', 'life', 'week', 'notes', 'reading'];

  function allTags() {
    const set = ALL_TAGS.slice();
    state.entries.concat(state.trash).forEach(e => (e.tags || []).forEach(tag => {
      if (set.indexOf(tag) === -1) set.push(tag);
    }));
    return set;
  }

  function draftTagChips(allowRemove) {
    return state.composerTags.map(tag =>
      '<span class="draft-tag">#' + esc(tag) +
      (allowRemove ? '<button data-act="drop-tag" data-tag="' + esc(tag) + '" aria-label="' + esc(t('delete') + ' ' + tag) + '">×</button>' : '') +
      '</span>'
    ).join('');
  }

  function draftTagList(allowRemove) {
    return '<span class="draft-tag-list">' + draftTagChips(allowRemove) + '</span>' +
      '<button class="tag-add" data-act="tag-picker" aria-label="' + t('addTagLabel') + '">' + t('addTag') + '</button>';
  }

  function fileHTML(file) {
    const lang = state.lang;
    return '<div class="file-row" title="' + esc(file.full[lang]) + '">' + ICON.file +
      '<span class="file-name"><span class="fn-stem">' + esc(file.stem[lang]) + '</span><span class="fn-tail">' + esc(file.tail) + '</span></span>' +
      '<span class="file-size">' + esc(file.size) + '</span></div>';
  }

  function checkHTML(task, entryId, mode) {
    if (mode === 'plain') {
      return '<button class="check ' + (task.done ? 'checked' : '') + '" data-act="task" data-entry="' + entryId + '" data-task="' + task.id + '" aria-pressed="' + task.done + '" aria-label="' + esc(task.text[state.lang]) + '">' + (task.done ? ICON.check : '') + '</button>';
    }
    return '<span class="check ' + (task.done ? 'checked' : '') + '" aria-hidden="true">' + (task.done ? ICON.check : '') + '</span>';
  }

  function entryHTML(e, opts) {
    opts = opts || {};
    const mode = opts.mode || 'plain';
    const q = opts.q || '';
    const lang = state.lang;
    const time = fmt(e.minutes);
    let body = '';

    if (mode === 'trash') {
      let text = e.kind === 'tasks' ? e.intro[lang] : (e.text ? e.text[lang] : '');
      if (e.kind === 'tasks' && !text.trim()) text = e.tasks.map(x => x.text[lang]).join(' · ');
      if (e.kind === 'photo' && !text.trim()) text = lang === 'zh' ? '[图片]' : '[Photo]';
      body += text ? '<p>' + esc(text) + '</p>' : '';
      const meta = [];
      if (e.attachments) meta.push('<span>' + t('attachments', { n: e.attachments }) + '</span>');
      if (e.tags.length) meta.push(e.tags.map(tag => '<span class="tag"><span class="hash">#</span>' + esc(tag) + '</span>').join(' '));
      if (e.cleanable) meta.push('<span>' + t('cleanable') + '</span>');
      body += '<div class="trash-meta">' + meta.join('<span class="sep">·</span>') + '</div>';

      return '<article class="entry trash" data-id="' + e.id + '">' +
        '<div class="entry-time">' + fmt(e.deletedMinutes) + '</div>' +
        '<div class="entry-body">' + body + '</div>' +
        '<div class="trash-actions">' +
          '<button class="restore" data-act="restore" data-id="' + e.id + '">' + t('restore') + '</button>' +
          '<button class="delete" data-act="purge" data-id="' + e.id + '">' + t('deleteForever') + '</button>' +
        '</div></article>';
    }

    if (mode === 'plain' && state.editingId === e.id) {
      return editEntryHTML(e, time);
    }

    switch (e.kind) {
      case 'tasks':
        body += (e.intro[lang].trim() ? '<p>' + hl(e.intro[lang], q) + '</p>' : '') +
          '<ul class="tasks">' + e.tasks.map(task =>
            '<li class="' + (task.done ? 'done' : '') + '">' + checkHTML(task, e.id, mode) + '<span>' + hl(task.text[lang], q) + '</span></li>'
          ).join('') + '</ul>';
        break;
      case 'photo':
        body += (e.text[lang].trim() ? '<p>' + hl(e.text[lang], q) + '</p>' : '') +
          '<img class="photo" src="../assets/mountain.jpg" alt="' +
          (lang === 'zh' ? '山谷里的雾和经幡' : 'Fog and prayer flags in the mountains') + '">';
        break;
      case 'quote':
        body += '<blockquote class="quote ' + (lang === 'en' ? 'en' : '') + '">' + hl(e.text[lang], q) + '</blockquote>' +
          (e.source[lang].trim() ? '<div class="source">' + esc(e.source[lang]) + '</div>' : '');
        break;
      default:
        body += '<p>' + hl(e.text[lang], q).replace(/\n/g, '<br>') + '</p>';
    }

    if (e.file) body += fileHTML(e.file);
    if (e.tags.length) body += tagsHTML(e.tags, mode === 'plain' || mode === 'result');

    const classes = 'entry' + (mode === 'result' ? ' result' : '') + (state.flashId === e.id ? ' is-new' : '');
    const attrs = mode === 'result'
      ? ' role="link" tabindex="0" data-open-entry="' + e.id + '" aria-label="' + t('jumpTo') + esc(time) + '"'
      : mode === 'edge'
        ? ' role="link" tabindex="0" data-edge-entry="' + e.id + '"'
        : ' data-entry="' + e.id + '"';

    return '<article class="' + classes + '"' + attrs + '>' +
      '<div class="entry-time">' + time + '</div>' +
      '<div class="entry-body">' + body + '</div>' +
      (mode === 'plain' ? '<button class="entry-more" data-act="entry-menu" data-entry="' + e.id + '" aria-label="' + t('more') + '">' + ICON.more + '</button>' : '') +
      '</article>';
  }

  function editSaveEnabled() {
    const e = state.entries.find(x => x.id === state.editingId);
    if (!e) return false;
    if (e.kind === 'photo') return true;
    if (e.kind === 'tasks') return !!(state.editDraft.trim() || (state.editTasks || []).some(x => x.text.trim()));
    return !!state.editDraft.trim();
  }

  function editEntryHTML(e, time) {
    const lang = state.lang;
    let inner = '<div class="edit-band">' +
      '<textarea class="edit-input" id="editInput" rows="2" aria-label="' + t('edit') + '">' + esc(state.editDraft) + '</textarea>';
    if (e.kind === 'quote') {
      inner += '<input class="edit-source-input" id="editSourceInput" value="' + esc(state.editSource) + '" placeholder="' + t('quoteSource') + '" aria-label="' + t('quoteSource') + '">';
    }
    if (e.kind === 'tasks') {
      inner += '<div class="edit-tasks">' + (state.editTasks || []).map((task, i) =>
        '<div class="edit-task-row">' +
          '<span class="check ' + (task.done ? 'checked' : '') + '" aria-hidden="true">' + (task.done ? ICON.check : '') + '</span>' +
          '<input class="edit-task-input" data-index="' + i + '" value="' + esc(task.text) + '" aria-label="' + t('task') + ' ' + (i + 1) + '">' +
          '<button class="edit-task-remove" data-act="edit-remove-task" data-index="' + i + '" aria-label="' + t('removeTask') + '">×</button>' +
        '</div>'
      ).join('') + '</div>' +
      '<button class="edit-add-task" data-act="edit-add-task">' + t('addTask') + '</button>';
    }
    inner += '<div class="edit-actions"><span class="hint" aria-hidden="true">⌘↩</span>' +
      '<button class="edit-cancel" data-act="edit-cancel">' + t('cancel') + '</button>' +
      '<button class="record" data-act="edit-save"' + (editSaveEnabled() ? '' : ' disabled') + '>' + t('save') + '</button>' +
    '</div></div>';
    const photo = e.kind === 'photo'
      ? '<img class="photo" src="../assets/mountain.jpg" alt="' + (lang === 'zh' ? '山谷里的雾和经幡' : 'Fog and prayer flags in the mountains') + '">'
      : '';
    return '<article class="entry editing" data-entry="' + e.id + '">' +
      '<div class="entry-time">' + time + '</div>' +
      '<div class="entry-body">' + inner + photo + '</div></article>';
  }

  function fullDayHead(day) {
    const meta = dayMeta(day);
    const isToday = day === TODAY;
    return '<section class="day-head ' + (isToday ? 'today' : 'past') + '" data-dayhead="' + day + '" data-act="day-jump" data-day="' + day + '" role="button" tabindex="0" aria-label="' + esc(t('jumpTo') + dayRel(day) + ' ' + daySub(day)) + '">' +
      '<div class="seal" aria-hidden="true">' + meta.num + '</div>' +
      '<div class="day-meta"><h2>' + dayRel(day) + '</h2><div class="day-date">' + daySub(day) + '</div></div>' +
      '</section>';
  }

  function groupHead(day) {
    const meta = dayMeta(day);
    const isToday = day === TODAY;
    return '<div class="result-head" role="heading" aria-level="2">' +
      '<div class="sticky-seal' + (isToday ? '' : ' outline') + '">' + meta.num + '</div>' +
      '<div class="sticky-date"><span class="sticky-today">' + dayRel(day) + '</span><span class="sticky-day">' + daySub(day) + '</span></div>' +
      '</div>';
  }

  function stickyHeadHTML(day) {
    const meta = dayMeta(day);
    return '<div class="sticky-seal' + (day === TODAY ? '' : ' outline') + '">' + meta.num + '</div>' +
      '<div class="sticky-date"><span class="sticky-today">' + dayRel(day) + '</span><span class="sticky-day">' + daySub(day) + '</span></div>';
  }

  function nowHTML() {
    return '<div class="now" aria-label="' + t('now') + ' ' + fmt(state.now) + '">' +
      '<div class="now-meta" aria-hidden="true"><span class="now-label">' + t('now') + '</span><span class="now-time">' + fmt(state.now) + '</span></div>' +
      '<div class="now-line" aria-hidden="true"></div><div class="now-dot" aria-hidden="true"></div>' +
      '</div>';
  }

  function composerHTML() {
    const open = state.composerOpen;
    const has = state.draft.trim().length > 0;
    const collapsedInner = has
      ? '<span class="placeholder is-draft"><span>' + esc(firstLine(state.draft)) + '</span><span class="draft-hint">' + t('draft') + '</span></span>'
      : '<span class="placeholder">' + t('capturePh') + '</span>';
    return '<div class="composer' + (open ? ' is-open' : '') + '">' +
      '<div class="composer-collapsed" data-act="open-composer" role="button" tabindex="0" aria-label="' + t('capturePh') + '">' +
        '<span class="caret" aria-hidden="true"></span>' + collapsedInner +
        '<span class="grow"></span><span class="hint" aria-hidden="true">⌘↩</span>' +
        '<button class="icon-btn clip" data-act="attach" aria-label="' + t('addAttachment') + '">' + ICON.clip + '</button>' +
      '</div>' +
      '<div class="composer-expanded"><div class="draft-band">' +
        '<textarea class="draft-input" id="draftInput" rows="1" placeholder="' + t('capturePh') + '" aria-label="' + t('capturePh') + '">' + esc(state.draft) + '</textarea>' +
        '<div class="draft-tags">' + draftTagList(true) + '</div>' +
        '<div class="draft-actions">' +
          '<button class="icon-btn clip" data-act="attach" aria-label="' + t('addAttachment') + '">' + ICON.clip + '</button>' +
          '<span class="hint" aria-hidden="true">⌘↩</span>' +
          '<button class="record" data-act="record"' + (has ? '' : ' disabled') + '>' + t('record') + '</button>' +
        '</div>' +
      '</div></div>' +
    '</div>';
  }

  /* ---------------- top bar + pages ---------------- */

  function buildTopbar() {
    if (state.view === 'trash') {
      const n = cleanableCount();
      return '<header class="topbar">' + trafficHTML() +
        '<div class="trash-bar">' +
          '<button class="back-btn" data-act="back">' + ICON.back + t('backTimeline') + '</button>' +
          '<span class="trash-title">' + t('trash') + '</span>' +
          '<span class="grow"></span>' +
          (n ? '<span class="clean-count" role="status">' + t('cleanCount', { n }) + '</span>' +
               '<button class="clean-btn" data-act="clean">' + t('cleanBtn') + '</button>' : '') +
        '</div>' +
        '<button class="icon-btn" data-act="more" aria-label="' + t('more') + '">' + ICON.more + '</button>' +
      '</header>';
    }

    if (state.view === 'search') {
      const n = searchEntries().length;
      const chip = state.tagFilter
        ? '<div class="filter-chip">#' + esc(state.tagFilter) + ' <button data-act="clear-filter" aria-label="' + esc(t('clearFilter', { tag: '#' + state.tagFilter })) + '">×</button></div>'
        : '';
      return '<header class="topbar">' + trafficHTML() +
        '<div class="brand"><span class="brand-dot"></span>DAYLINE</div>' +
        '<div class="grow"></div>' +
        '<div class="topbar-search">' +
          '<div class="search-row" data-act="focus-search">' +
            '<svg class="search-row-icon" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true"><circle cx="7.2" cy="7.2" r="4.4"/><path d="M10.5 10.5 14 14"/></svg>' +
            '<input id="searchInput" type="search" value="' + esc(state.query) + '" placeholder="' + t('searchPh') + '" aria-label="' + t('search') + '">' +
            '<button class="search-clear" data-act="clear-search" aria-label="' + t('clearSearch') + '">×</button>' +
          '</div>' +
          '<span class="result-count" id="resultCount" role="status">' + countLabel(n) + '</span>' + chip +
        '</div>' +
        '<button class="icon-btn" data-act="more" aria-label="' + t('more') + '">' + ICON.more + '</button>' +
      '</header>';
    }

    return '<header class="topbar">' + trafficHTML() +
      '<div class="brand"><span class="brand-dot"></span>DAYLINE</div>' +
      '<div class="grow"></div>' +
      '<button class="icon-btn search-trigger" data-act="search" aria-label="' + t('search') + '">' + ICON.search + '</button>' +
      '<button class="icon-btn" data-act="more" aria-label="' + t('more') + '">' + ICON.more + '</button>' +
    '</header>';
  }

  function buildTimeline() {
    const todayList = dayEntries(TODAY);
    const empty = isTodayEmpty();
    const others = liveDays().filter(d => d !== TODAY);

    const todayBlock = '<div class="today-slice" data-day="' + TODAY + '">' + fullDayHead(TODAY) + nowHTML() + composerHTML() +
      (empty ? '<div class="today-empty is-on" role="status">' + t('todayEmpty') + '</div>' : '') +
      '<div class="entries">' + (empty ? '' : todayList.map(e => entryHTML(e)).join('')) + '</div>' +
    '</div>';

    const past = others.map(day =>
      '<div class="past-slice" data-day="' + day + '">' + fullDayHead(day) +
        '<div class="entries">' + dayEntries(day).map(e => entryHTML(e)).join('') + '</div>' +
      '</div>'
    ).join('');

    const stickyDay = state.stickyDay || TODAY;
    return '<div class="page-scroll" id="pageScroll"><div class="page-inner" id="pageInner">' +
      todayBlock + past +
    '</div></div>' +
    '<div class="sticky-head' + (stickyDay === TODAY ? '' : ' is-past') + '" id="stickyHead" data-act="day-jump" data-day="' + stickyDay + '" role="button" tabindex="0" aria-label="' + esc(t('jumpTo') + dayRel(stickyDay) + ' ' + daySub(stickyDay)) + '">' + stickyHeadHTML(stickyDay) + '</div>' +
    (state.undo
      ? '<div class="undo-banner is-on" id="undoBanner"><span role="status">' + t('movedToTrash') + '</span><span class="dot" aria-hidden="true">·</span><button class="undo-btn" data-act="undo">' + t('undo') + '</button></div>'
      : '');
  }

  function searchEmptyMessage() {
    const q = state.query.trim();
    const tag = state.tagFilter ? '#' + state.tagFilter : '';
    if (q && tag) return t('searchEmptyBoth', { q, tag });
    if (q) return t('searchEmpty', { q });
    return t('searchEmptyTag', { q: tag });
  }

  function searchEmptyHTML(empty) {
    return '<div class="search-empty' + (empty ? ' is-on' : '') + '" id="searchEmpty">' +
      '<span role="status" id="searchEmptyText">' + (empty ? searchEmptyMessage() : '') + '</span>' +
      '<button class="empty-clear" data-act="clear-filter"' + (empty && state.tagFilter ? '' : ' hidden') + '>' + t('clearFilterShort') + '</button>' +
    '</div>';
  }

  function buildSearch() {
    const list = searchEntries();
    const groups = groupByDay(list);
    const empty = groups.length === 0;
    const q = state.query.trim();

    return '<div class="page-scroll" id="pageScroll"><div class="page-inner no-spine">' +
      composerHTML() +
      '<div class="search-results' + (empty ? ' is-empty' : '') + '" id="searchResults">' +
        groups.map(g => groupHead(g.day) + g.items.map(e => entryHTML(e, { mode: 'result', q })).join('')).join('') +
      '</div>' +
    '</div></div>' + searchEmptyHTML(empty);
  }

  function buildTrash() {
    const groups = groupTrash();
    const empty = groups.length === 0;
    const restore = state.restore
      ? '<div class="restore-banner is-on" id="restoreBanner"><span role="status">' + t('restoredTo', { d: dayRel(state.restore.day) }) + '</span><span class="dot" aria-hidden="true">·</span><button class="view-restored" data-act="show-restored">' + t('show') + '</button></div>'
      : '';

    return '<div class="page-scroll" id="pageScroll"><div class="page-inner no-spine">' +
      '<div class="trash-page' + (empty ? ' is-empty' : '') + '">' +
        groups.map(g => groupHead(g.day) + g.items.map(e => entryHTML(e, { mode: 'trash' })).join('')).join('') +
      '</div>' +
    '</div></div>' +
    '<div class="trash-empty' + (empty ? ' is-on' : '') + '" role="status">' + (empty ? t('trashEmpty') : '') + '</div>' +
    restore;
  }

  function buildPage() {
    if (state.view === 'search') return buildSearch();
    if (state.view === 'trash') return buildTrash();
    return buildTimeline();
  }

  function renderApp(opts) {
    opts = opts || {};
    const app = $('#appWindow');
    app.classList.toggle('narrow', state.narrow);
    app.classList.toggle('win-12h', state.h12);
    app.innerHTML = buildTopbar() + '<main class="page ' + state.view + '-view">' + buildPage() + '</main>';

    const sc = $('#pageScroll');
    if (sc) {
      sc.addEventListener('scroll', onPageScroll);
      const target = opts.scrollTop != null ? opts.scrollTop : (state.scroll[state.view] || 0);
      sc.scrollTop = target;
      requestAnimationFrame(updateSticky);
    }

    if (state.composerOpen) {
      requestAnimationFrame(() => {
        const input = $('#draftInput');
        if (input) {
          input.focus();
          input.selectionStart = input.selectionEnd = input.value.length;
          grow(input, 163);
        }
      });
    }
    if (opts.focusSearch) {
      requestAnimationFrame(() => {
        const input = $('#searchInput');
        if (input) {
          input.focus();
          input.setSelectionRange(input.value.length, input.value.length);
        }
      });
    }
    updateFoot();
  }

  function onPageScroll() {
    const sc = $('#pageScroll');
    if (!sc) return;
    if (state.scroll[state.view] != null) state.scroll[state.view] = sc.scrollTop;
    updateSticky();
  }

  function updateSticky() {
    if (state.view !== 'timeline') return;
    const head = $('#stickyHead');
    const sc = $('#pageScroll');
    if (!head || !sc) return;
    const show = sc.scrollTop > 64;
    head.classList.toggle('is-visible', show);
    if (!show) return;

    const scale = sc.offsetWidth ? (sc.getBoundingClientRect().width / sc.offsetWidth) : 1;
    const topLine = sc.getBoundingClientRect().top + 44 * (scale || 1);
    let day = TODAY;
    $$('#pageInner [data-day]').forEach(slice => {
      if (slice.getBoundingClientRect().top <= topLine) day = slice.dataset.day;
    });
    if (day !== state.stickyDay) {
      state.stickyDay = day;
      head.innerHTML = stickyHeadHTML(day);
      head.dataset.day = day;
      head.classList.toggle('is-past', day !== TODAY);
      head.setAttribute('aria-label', t('jumpTo') + dayRel(day) + ' ' + daySub(day));
    }
  }

  /* ---------------- settings ---------------- */

  function renderSettings() {
    const layer = $('#settingsLayer');
    if (!state.settingsOpen) { layer.innerHTML = ''; return; }
    const langSel = state.langMode;
    const seg = h => '<button data-act="' + (h ? 'time12' : 'time24') + '" class="' + ((state.h12 === h) ? 'active' : '') + '">' + (h ? t('h12') : t('h24')) + '</button>';

    layer.innerHTML = '<div class="window settings-win" role="dialog" aria-label="' + t('settingsTitle') + '">' +
      '<div class="settings-bar">' +
        '<div class="traffic"><i class="r" data-act="close-settings" title="' + t('close') + '"></i><i class="y"></i><i class="g"></i></div>' +
        '<div class="settings-title">' + t('settingsTitle') + '</div>' +
      '</div>' +
      '<div class="settings-content">' +
        '<section class="settings-section"><h2>' + t('general') + '</h2>' +
          '<div class="settings-row"><span class="settings-label">' + t('language') + '</span>' +
            '<label class="select select-native"><select id="langSelect" aria-label="' + t('language') + '">' +
              '<option value="system"' + (langSel === 'system' ? ' selected' : '') + '>' + t('followSystem') + '</option>' +
              '<option value="zh"' + (langSel === 'zh' ? ' selected' : '') + '>' + t('chinese') + '</option>' +
              '<option value="en"' + (langSel === 'en' ? ' selected' : '') + '>English</option>' +
            '</select>' + ICON.chevdown + '</label>' +
          '</div>' +
          '<div class="settings-row"><span class="settings-label">' + t('timeFormat') + '</span>' +
            '<div class="segmented">' + seg(false) + seg(true) + '</div>' +
          '</div>' +
        '</section>' +
        '<section class="settings-section"><h2>' + t('library') + '</h2>' +
          '<div class="settings-row"><span class="settings-label">' + t('libLocation') + '</span>' +
            '<div class="path-controls"><div class="path-field">~/Documents/Dayline</div>' +
            '<button class="mini-btn" data-act="mock-folder">' + t('change') + '</button></div>' +
          '</div>' +
          '<div class="settings-subrow"><button class="link-btn" data-act="mock-folder">' + t('showFinder') + '</button></div>' +
        '</section>' +
        '<section class="settings-section"><h2>' + t('exportSection') + '</h2>' +
          '<div class="settings-row"><span class="settings-label">' + t('lastExport') + '</span>' +
            '<div class="export-controls"><span class="settings-value">2026-11-20 14:32</span>' +
            '<button class="mini-btn" data-act="mock-export">' + t('exportBtn') + '</button></div>' +
          '</div>' +
        '</section>' +
        '<section class="settings-section"><h2>' + t('about') + '</h2>' +
          '<div class="settings-row"><span class="settings-label">' + t('version') + '</span>' +
            '<span class="settings-value">0.1.0</span></div>' +
        '</section>' +
      '</div>' +
    '</div>';
  }

  /* ---------------- edge desktop ---------------- */

  function edgeEmptyText() { return t('todayEmpty'); }

  function railHTML() {
    const meta = dayMeta(TODAY);
    const stations = [22, 21, 20, 19, 18];
    const tops = [250, 380, 510, 640, 770];
    return '<div class="edge-rail" data-act="edge-open" aria-label="Dayline 边缘">' +
      '<button class="edge-plus" data-act="edge-compose" aria-label="' + t('capturePh') + '"><span>+</span></button>' +
      '<div class="rail-seal" aria-hidden="true">' + meta.num + '</div>' +
      '<div class="rail-month" aria-hidden="true">' + t('monthRail') + '</div>' +
      '<div class="edge-rail-line" aria-hidden="true"></div>' +
      '<div class="edge-rail-past" aria-hidden="true"></div>' +
      '<div class="rail-tick" style="top:120px"></div><div class="rail-tick" style="top:142px"></div>' +
      '<div class="rail-now" aria-hidden="true"><span class="rail-now-time">' + fmt(state.now) + '</span><i class="rail-now-dot"></i></div>' +
      stations.map((d, i) => '<div class="rail-day" style="top:' + tops[i] + 'px">' + d + '</div>').join('') +
      '<div class="rail-end" aria-hidden="true"></div>' +
    '</div>';
  }

  function peekHTML() {
    return '<div class="edge-peek">' +
      '<div class="edge-peek-line"></div>' +
      '<button class="edge-peek-tab" data-act="edge-tab" aria-label="' + t('previewOpen') + '">' + ICON.back + '</button>' +
      '<div class="edge-peek-tip"><div class="name">Dayline</div><div class="hint">' + t('autoHideTip') + '</div></div>' +
    '</div>';
  }

  function previewHTML() {
    const list = isEdgeEmpty() ? [] : dayEntries(TODAY).slice(0, 2);
    const body = list.length
      ? list.map(e =>
          '<div class="preview-entry"><div class="preview-time">' + fmt(e.minutes) + '</div>' +
          '<div class="preview-body"><p>' + esc(previewText(e)) + '</p>' + tagsHTML(e.tags, false) + '</div></div>'
        ).join('')
      : '<div class="preview-empty">' + edgeEmptyText() + '</div>';
    return '<div class="edge-preview" data-act="edge-open-panel" role="region" aria-label="' + t('today') + '">' +
      '<div class="preview-head"><span class="preview-seal">' + dayMeta(TODAY).num + '</span><span class="title">' + t('today') + '</span><span class="date">' + daySub(TODAY) + '</span></div>' +
      body +
      '<div class="preview-foot"><span>' + t('previewOpen') + '</span>' + ICON.chevright + '</div>' +
    '</div>';
  }

  function edgeDayHead(day) {
    const meta = dayMeta(day);
    return '<div class="day-header" role="heading" aria-level="2">' +
      '<div class="day-seal' + (day === TODAY ? '' : ' outline') + '">' + meta.num + '</div>' +
      '<div class="day-text"><span class="day-label">' + dayRel(day) + '</span><span class="day-date">' + daySub(day) + '</span></div>' +
    '</div>';
  }

  function edgeComposerHTML() {
    const has = state.edgeDraft.trim().length > 0;
    return '<div class="edge-composer">' +
      '<div class="edge-composer-collapsed" data-act="edge-compose">' +
        '<span class="edge-caret" aria-hidden="true"></span>' +
        '<span class="edge-placeholder">' + t('capturePh') + '</span>' +
        '<div class="spacer"></div><span class="hint" aria-hidden="true">⌘↩</span>' +
        '<button class="edge-icon" data-act="attach" aria-label="' + t('addAttachment') + '">' + ICON.clip + '</button>' +
      '</div>' +
      '<div class="edge-composer-expanded">' +
        '<div class="edge-draft-panel">' +
          '<textarea class="edge-input" id="edgeInput" rows="2" placeholder="' + t('capturePh') + '" aria-label="' + t('capturePh') + '">' + esc(state.edgeDraft) + '</textarea>' +
          '<div class="edge-draft-tags">' + draftTagList(false) + '</div>' +
          '<div class="edge-draft-actions">' +
            '<button class="edge-icon" data-act="attach" aria-label="' + t('addAttachment') + '">' + ICON.clip + '</button>' +
            '<span class="hint" aria-hidden="true">⌘↩</span>' +
            '<button class="record" data-act="edge-record"' + (has ? '' : ' disabled') + '>' + t('record') + '</button>' +
          '</div>' +
        '</div>' +
        '<div class="edge-error"><span role="status">' + t('edgeError') + '</span><button class="retry" data-act="edge-retry">' + t('retry') + '</button></div>' +
      '</div>' +
    '</div>';
  }

  function edgePanelHTML() {
    const empty = isEdgeEmpty();
    const todayList = empty ? [] : dayEntries(TODAY);
    const others = liveDays().filter(d => d !== TODAY);
    return '<aside class="edge-panel" role="complementary" aria-label="Dayline">' +
      '<div class="edge-top">' +
        '<span class="edge-brand"><span class="brand-dot"></span>DAYLINE</span><div class="spacer"></div>' +
        '<button class="edge-icon pin-btn" data-act="edge-pin" aria-label="' + t('pin') + '" aria-pressed="' + (state.edge === 'pinned') + '">' + ICON.pin + '</button>' +
        '<span class="pin-state" aria-hidden="true">' + t('pinned') + '</span>' +
        '<button class="edge-icon" data-act="edge-main" aria-label="' + t('openMain') + '">' + ICON.open + '</button>' +
        '<button class="edge-icon" data-act="edge-close" aria-label="' + t('closePanel') + '">' + ICON.close + '</button>' +
      '</div>' +
      edgeComposerHTML() +
      '<div class="edge-list' + (empty ? ' is-empty' : '') + '" id="edgeList">' +
        '<div class="edge-today-list">' +
          edgeDayHead(TODAY) + nowHTML().replace('class="now"', 'class="edge-now"').replace('now-meta', 'edge-now-meta').replace('now-label', 'edge-now-label').replace('now-time', 'edge-now-time').replace('now-line', 'edge-now-line').replace('now-dot', 'edge-now-dot') +
          '<div class="edge-empty' + (empty ? ' is-on' : '') + '" role="status">' + (empty ? edgeEmptyText() : '') + '</div>' +
          todayList.map(e => entryHTML(e, { mode: 'edge' })).join('') +
        '</div>' +
        '<div class="edge-older-list">' +
          others.map(day => edgeDayHead(day) + dayEntries(day).map(e => entryHTML(e, { mode: 'edge' })).join('')).join('') +
        '</div>' +
      '</div>' +
    '</aside>';
  }

  function menubarHTML() {
    const items = state.lang === 'zh' ? ['文件', '编辑', '显示', '前往', '窗口', '帮助'] : ['File', 'Edit', 'View', 'Go', 'Window', 'Help'];
    return '<div class="menubar"><span class="app">Finder</span>' + items.map(x => '<span>' + x + '</span>').join('') +
      '<span class="spacer"></span><span class="clock">' + dayMeta(TODAY).week[state.lang] + ' ' + fmt(state.now) + '</span></div>';
  }

  function dockHTML() {
    const icon = (body) => '<i><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' + body + '</svg></i>';
    return '<div class="dock" aria-hidden="true">' +
      icon('<rect x="2.5" y="3" width="19" height="18" rx="4"/><path d="M12 3v18"/><circle cx="7.6" cy="10" r=".9" fill="currentColor" stroke="none"/><circle cx="16.4" cy="10" r=".9" fill="currentColor" stroke="none"/><path d="M8.4 15.2c1.8 1.4 5.4 1.4 7.2 0"/>') +
      icon('<rect x="3" y="5" width="18" height="14" rx="3"/><path d="M3.5 7.5 12 13l8.5-5.5"/>') +
      icon('<rect x="4" y="3" width="16" height="18" rx="3"/><path d="M8 8h8M8 12h8M8 16h5"/>') +
      icon('<rect x="3.5" y="5" width="17" height="16" rx="3"/><path d="M3.5 10h17M8 3v4M16 3v4"/>') +
      icon('<rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="8.5" cy="9" r="1.6"/><path d="M4 17l5-5 4 4 3-3 4 4"/>') +
      icon('<path d="M4 7h16M4 12h16M4 17h16"/><circle cx="9" cy="7" r="2" fill="var(--bg)"/><circle cx="15" cy="12" r="2" fill="var(--bg)"/><circle cx="7" cy="17" r="2" fill="var(--bg)"/>') +
    '</div>';
  }

  function renderDesktop() {
    const desk = $('#desktop');
    desk.innerHTML = menubarHTML() + dockHTML() + railHTML() + peekHTML() + previewHTML() + edgePanelHTML();

    const rail = $('.edge-rail', desk);
    const preview = $('.edge-preview', desk);
    if (rail) {
      rail.addEventListener('mouseenter', () => {
        if (state.edge === 'rest') setEdge('preview');
      });
      rail.addEventListener('mouseleave', () => {
        clearTimeout(hoverTimer);
        hoverTimer = setTimeout(() => {
          if (state.edge === 'preview') setEdge('rest');
        }, 280);
      });
    }
    if (preview) {
      preview.addEventListener('mouseenter', () => clearTimeout(hoverTimer));
      preview.addEventListener('mouseleave', () => {
        if (state.edge === 'preview') setEdge('rest');
      });
    }

    const list = $('#edgeList');
    if (list) {
      list.addEventListener('scroll', () => { state.edgeScroll = list.scrollTop; });
      list.scrollTop = state.edgeScroll || 0;
    }

    if (state.edge === 'composing' || state.edge === 'error') {
      requestAnimationFrame(() => {
        const input = $('#edgeInput');
        if (input) {
          input.focus();
          input.selectionStart = input.selectionEnd = input.value.length;
          grow(input, 132);
        }
      });
    }
  }

  /* ---------------- shell / scene ---------------- */

  function renderShell() {
    const tag = $('#shellTag');
    if (tag) tag.textContent = t('shellTag');
    $$('.scene-tab').forEach(btn => {
      btn.textContent = t(btn.dataset.scene === 'main' ? 'sceneMain' : 'sceneEdge');
      btn.classList.toggle('is-active', btn.dataset.scene === state.scene);
      btn.setAttribute('aria-selected', String(btn.dataset.scene === state.scene));
    });
    const gb = $('#guideBtn'); if (gb) gb.textContent = t('guide');
    const lb = $('#langBtn'); if (lb) lb.textContent = state.lang === 'zh' ? 'EN' : '中文';
    const nb = $('#narrowBtn');
    if (nb) {
      nb.textContent = t('narrow');
      nb.classList.toggle('is-on', state.narrow);
      nb.setAttribute('aria-pressed', String(state.narrow));
    }
    const tb = $('#themeBtn');
    if (tb) {
      tb.innerHTML = state.theme === 'dark' ? ICON.sun : ICON.moon;
      tb.title = state.theme === 'dark' ? t('themeToLight') : t('themeToDark');
      tb.setAttribute('aria-label', tb.title);
      tb.classList.toggle('is-on', state.theme === 'dark');
    }
    document.documentElement.lang = state.lang === 'zh' ? 'zh-Hans' : 'en';
  }

  function edgeLabel() {
    if (state.demo.edgeEmpty && state.edge !== 'rest' && state.edge !== 'preview') return t('sEdgeEmpty');
    const map = {
      rest: 'sEdgeRest', preview: 'sEdgePreview', panel: 'sEdgePanel', composing: 'sEdgeComposing',
      pinned: 'sEdgePinned', empty: 'sEdgeEmpty', error: 'sEdgeError', autohide: 'sEdgeAutohide', fullscreen: 'sEdgeFullscreen'
    };
    return t(map[state.edge] || 'sEdgePanel');
  }

  function viewLabel() {
    if (state.settingsOpen) return t('sSettings');
    if (state.view === 'search') return searchEntries().length ? t('sSearch') : t('sSearchEmpty');
    if (state.view === 'trash') return isTrashEmpty() ? t('sTrashEmpty') : t('sTrash');
    return isTodayEmpty() ? t('sTodayEmpty') : t('sTimeline');
  }

  function hintKey() {
    if (state.settingsOpen) return 'hintSettings';
    if (state.scene === 'edge') return 'hintEdge';
    if (state.view === 'search') return 'hintSearch';
    if (state.view === 'trash') return 'hintTrash';
    return 'hintTimeline';
  }

  function updateFoot() {
    const fs = $('#footState');
    const fh = $('#footHint');
    if (!fs || !fh) return;
    const label = state.scene === 'edge' ? t('sceneEdge') + ' · ' + edgeLabel() : t('sceneMain') + ' · ' + viewLabel();
    fs.textContent = t('footView') + ' · ' + label;
    fh.textContent = t(hintKey());
  }

  function fit() {
    const stage = $('#stage');
    if (!stage) return;
    const isEdge = state.scene === 'edge';
    const el = isEdge ? $('#desktop') : $('#appStack');
    if (!el) return;
    const w = isEdge ? 1440 : (state.narrow ? 480 : 760);
    const h = isEdge ? 900 : (state.narrow ? 600 : 820);
    const availW = Math.max(180, stage.clientWidth - 48);
    const availH = Math.max(180, stage.clientHeight - 96);
    const s = Math.min(1, availW / w, availH / h);
    el.style.setProperty('--scale', s.toFixed(4));
  }

  function renderAll(opts) {
    opts = opts || {};
    document.documentElement.dataset.theme = state.theme;
    document.documentElement.dataset.state = state.scene === 'edge' ? state.edge : 'main';

    const appStack = $('#appStack');
    const desk = $('#desktop');
    appStack.hidden = state.scene !== 'main';
    desk.hidden = state.scene !== 'edge';
    appStack.style.width = (state.narrow ? 480 : 760) + 'px';
    appStack.style.height = (state.narrow ? 600 : 820) + 'px';

    renderShell();
    renderApp(opts);
    renderSettings();
    renderDesktop();
    updateFoot();
    requestAnimationFrame(fit);
  }

  /* ---------------- actions ---------------- */

  function setTheme(theme) {
    state.theme = theme;
    document.documentElement.dataset.theme = theme;
    renderShell();
    updateFoot();
  }

  function setLang(lang, mode) {
    state.lang = lang;
    state.langMode = mode || lang;
    renderAll();
  }

  function setNarrow(narrow) {
    state.narrow = narrow;
    renderAll();
  }

  function setScene(scene) {
    state.scene = scene;
    state.settingsOpen = false;
    state.editingId = null;
    state.edge = state.edge || 'rest';
    renderAll();
  }

  function setEdge(next, opts) {
    opts = opts || {};
    state.edge = next;
    if (state.scene !== 'edge') {
      state.scene = 'edge';
      renderAll();
      return;
    }
    document.documentElement.dataset.state = next;
    if (next === 'composing' || next === 'error') {
      const input = $('#edgeInput');
      if (input) {
        requestAnimationFrame(() => {
          input.focus();
          input.selectionStart = input.selectionEnd = input.value.length;
          grow(input, 132);
        });
      }
    }
    updateFoot();
    if (opts.render) renderDesktop();
  }

  function openSearch() {
    state.scene = 'main';
    state.settingsOpen = false;
    state.editingId = null;
    state.view = 'search';
    state.query = '';
    state.tagFilter = null;
    state.composerOpen = false;
    state.scroll.search = 0;
    renderAll({ focusSearch: true });
  }

  function exitSearch() {
    state.view = 'timeline';
    state.query = '';
    state.tagFilter = null;
    state.composerOpen = false;
    renderAll();
  }

  function openTrash() {
    state.scene = 'main';
    state.view = 'trash';
    state.settingsOpen = false;
    state.editingId = null;
    state.demo.trashEmpty = false;
    state.scroll.trash = 0;
    renderAll();
  }

  function backTimeline() {
    state.view = 'timeline';
    state.composerOpen = false;
    renderAll();
  }

  function openSettings() {
    state.scene = 'main';
    state.settingsOpen = true;
    renderAll();
  }

  function closeSettings() {
    state.settingsOpen = false;
    renderSettings();
    updateFoot();
  }

  function openComposer() {
    state.composerOpen = true;
    renderApp();
  }

  function closeComposer() {
    state.composerOpen = false;
    renderApp();
  }

  function tagToSearch(tag) {
    state.scene = 'main';
    state.view = 'search';
    state.query = '';
    state.tagFilter = tag;
    state.composerOpen = false;
    state.scroll.search = 0;
    renderAll({ focusSearch: true });
  }

  function tickNow() {
    state.now = Math.min(23 * 60 + 59, state.now + 1);
  }

  function addEntry(text, tags) {
    tickNow();
    const e = {
      id: 'n' + (++uid), day: TODAY, minutes: state.now, kind: 'text',
      text: { zh: text, en: text }, tags: tags || []
    };
    state.entries.push(e);
    state.demo.todayEmpty = false;
    state.demo.edgeEmpty = false;
    state.flashId = e.id;
    setTimeout(() => { if (state.flashId === e.id) state.flashId = null; }, 1600);
    return e;
  }

  function saveCapture() {
    const text = state.draft.trim();
    if (!text) return;
    const flash = addEntry(text, state.composerTags.slice());
    state.draft = '';
    state.composerTags = [];
    state.composerOpen = false;
    state.view = 'timeline';
    state.query = '';
    state.tagFilter = null;
    state.scroll.timeline = 0;
    renderAll();
    requestAnimationFrame(() => {
      const sc = $('#pageScroll');
      const el = sc && sc.querySelector('[data-entry="' + flash.id + '"]');
      if (el) el.classList.add('is-new');
    });
  }

  function saveEdge() {
    const text = state.edgeDraft.trim();
    if (!text) return;
    addEntry(text, state.composerTags.slice());
    state.composerTags = [];
    state.edgeDraft = '';
    state.edge = 'panel';
    state.edgeScroll = 0;
    renderAll();
  }

  function deleteEntry(id) {
    const idx = state.entries.findIndex(e => e.id === id);
    if (idx < 0) return;
    const e = state.entries.splice(idx, 1)[0];
    const item = Object.assign({}, e, {
      id: 'd' + (++uid), deletedDay: TODAY, deletedMinutes: state.now, cleanable: false
    });
    state.trash.unshift(item);
    state.reverseId = item.id;
    state.undo = { trashId: item.id };
    state.demo.trashEmpty = false;
    closePopover();
    renderAll();
    scheduleUndo();
  }

  function scheduleUndo() {
    clearTimeout(undoTimer);
    undoTimer = setTimeout(() => {
      state.undo = null;
      const el = $('#undoBanner');
      if (el) el.classList.remove('is-on');
      updateFoot();
    }, 5000);
  }

  function undoDelete() {
    if (!state.undo) return;
    const i = state.trash.findIndex(x => x.id === state.undo.trashId);
    if (i > -1) {
      const item = state.trash.splice(i, 1)[0];
      state.entries.push(item);
    }
    state.undo = null;
    clearTimeout(undoTimer);
    renderAll();
  }

  function restoreEntry(id) {
    const i = state.trash.findIndex(x => x.id === id);
    if (i < 0) return;
    const item = state.trash.splice(i, 1)[0];
    state.entries.push(item);
    state.demo.trashEmpty = false;
    state.restore = { id: item.id, day: item.day };
    closePopover();
    renderAll();
    scheduleRestore();
  }

  function scheduleRestore() {
    clearTimeout(restoreTimer);
    restoreTimer = setTimeout(() => {
      state.restore = null;
      const el = $('#restoreBanner');
      if (el) el.classList.remove('is-on');
    }, 5000);
  }

  function purgeEntry(id) {
    const i = state.trash.findIndex(x => x.id === id);
    if (i > -1) state.trash.splice(i, 1);
    state.demo.trashEmpty = state.trash.length === 0;
    closePopover();
    toast(t('deleteDone'));
    renderAll();
  }

  function cleanTrash() {
    state.trash = state.trash.filter(e => !e.cleanable);
    state.demo.trashEmpty = state.trash.length === 0;
    toast(t('cleanDone'));
    renderAll();
  }

  function toggleTask(entryId, taskId) {
    const e = state.entries.find(x => x.id === entryId);
    if (!e || e.kind !== 'tasks') return;
    const task = e.tasks.find(x => x.id === taskId);
    if (!task) return;
    task.done = !task.done;
    renderApp();
  }

  function focusEntry(id) {
    state.scene = 'main';
    state.view = 'timeline';
    state.settingsOpen = false;
    state.editingId = null;
    state.query = '';
    state.tagFilter = null;
    state.composerOpen = false;
    state.scroll.timeline = 0;
    closePopover();
    renderAll();
    requestAnimationFrame(() => {
      const sc = $('#pageScroll');
      if (!sc) return;
      const el = sc.querySelector('[data-entry="' + id + '"]');
      if (!el) return;
      sc.scrollTop = Math.max(0, absTop(sc, el) - 112);
      el.classList.add('is-flash');
      setTimeout(() => el.classList.remove('is-flash'), 1500);
    });
  }

  function absTop(sc, el) {
    const scale = sc.offsetWidth ? (sc.getBoundingClientRect().width / sc.offsetWidth) : 1;
    return (el.getBoundingClientRect().top - sc.getBoundingClientRect().top) / (scale || 1) + sc.scrollTop;
  }

  function dayFullLabel(day) {
    const parts = day.split('-').map(Number);
    if (state.lang === 'zh') return parts[0] + '年' + parts[1] + '月' + parts[2] + '日';
    return new Date(parts[0], parts[1] - 1, parts[2]).toLocaleDateString('en-US', { year: 'numeric', month: 'long', day: 'numeric' });
  }

  function calendarHTML() {
    const y = state.calYear;
    const m = state.calMonth;
    const label = state.lang === 'zh'
      ? y + '年' + (m + 1) + '月'
      : new Date(y, m, 1).toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
    const weeks = state.lang === 'zh'
      ? ['一', '二', '三', '四', '五', '六', '日']
      : ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
    const offset = (new Date(y, m, 1).getDay() + 6) % 7;
    const total = new Date(y, m + 1, 0).getDate();
    const live = liveDays();
    const cells = [];

    for (let i = 0; i < offset; i++) cells.push('<span class="cal-blank"></span>');
    for (let d = 1; d <= total; d++) {
      const key = y + '-' + String(m + 1).padStart(2, '0') + '-' + String(d).padStart(2, '0');
      const has = live.indexOf(key) > -1;
      const isToday = key === TODAY;
      const enabled = has || isToday;
      const aria = dayFullLabel(key) + (isToday ? (state.lang === 'zh' ? '，今天' : ', today') : '') +
        (has ? (state.lang === 'zh' ? '，有记录' : ', has entries') : '');
      cells.push('<button class="cal-day' + (has ? ' has-entry' : '') + (isToday ? ' is-today' : '') + '"' +
        ' data-act="cal-day" data-day="' + key + '"' +
        (enabled ? '' : ' disabled') + (isToday ? ' aria-current="date"' : '') +
        ' aria-label="' + esc(aria) + '">' + d + '</button>');
    }
    while (cells.length % 7) cells.push('<span class="cal-blank"></span>');

    return '<div class="calendar" role="dialog" aria-label="' + t('calendar') + '">' +
      '<div class="cal-head">' +
        '<button data-act="cal-prev" aria-label="' + t('prevMonth') + '">' + ICON.back + '</button>' +
        '<span>' + esc(label) + '</span>' +
        '<button data-act="cal-next" aria-label="' + t('nextMonth') + '">' + ICON.chevright + '</button>' +
      '</div>' +
      '<div class="cal-week">' + weeks.map(w => '<span>' + w + '</span>').join('') + '</div>' +
      '<div class="cal-grid">' + cells.join('') + '</div>' +
      '<div class="cal-foot"><button class="cal-today" data-act="cal-today">' + t('today') + '</button><span class="cal-hint">⌘K</span></div>' +
    '</div>';
  }

  function openCalendar(anchor, day) {
    if (day) {
      const parts = day.split('-').map(Number);
      if (parts.length === 3) { state.calYear = parts[0]; state.calMonth = parts[1] - 1; }
    }
    if (anchor) calAnchor = anchor;
    if (!calAnchor || !document.contains(calAnchor)) calAnchor = $('#appWindow');
    const r = calAnchor.getBoundingClientRect();
    openPopover(calendarHTML(), r.left, r.bottom + 6);
  }

  function shiftCalendar(delta) {
    const d = new Date(state.calYear, state.calMonth + delta, 1);
    state.calYear = d.getFullYear();
    state.calMonth = d.getMonth();
    openCalendar(calAnchor);
  }

  function openCalendarShortcut() {
    if (state.scene !== 'main' || state.view !== 'timeline') {
      state.scene = 'main';
      state.view = 'timeline';
      state.settingsOpen = false;
      state.composerOpen = false;
      state.editingId = null;
      state.query = '';
      state.tagFilter = null;
      renderAll();
    }
    requestAnimationFrame(() => {
      const anchor = $('#stickyHead.is-visible') || $('[data-dayhead="' + TODAY + '"]') || $('#appWindow');
      openCalendar(anchor, TODAY);
    });
  }

  function jumpToDay(day) {
    if (state.scene !== 'main' || state.view !== 'timeline') {
      state.scene = 'main';
      state.view = 'timeline';
      state.settingsOpen = false;
      state.composerOpen = false;
      state.editingId = null;
      state.query = '';
      state.tagFilter = null;
      renderAll();
    }
    requestAnimationFrame(() => {
      const sc = $('#pageScroll');
      if (!sc) return;
      const el = sc.querySelector('[data-dayhead="' + day + '"]');
      if (!el) return;
      let target = absTop(sc, el);
      if (day !== TODAY) {
        const slice = sc.querySelector('[data-day="' + day + '"]');
        const first = slice && slice.querySelector('.entry');
        if (first) target = absTop(sc, first) - 44;
      }
      sc.scrollTop = Math.max(0, target);
      updateSticky();
      const sticky = $('#stickyHead');
      if (sticky && sticky.classList.contains('is-visible')) {
        sticky.classList.add('is-jump');
        setTimeout(() => sticky.classList.remove('is-jump'), 340);
      }
      el.classList.add('is-jump');
      setTimeout(() => el.classList.remove('is-jump'), 340);
    });
  }

  function removeDraftTag(tag) {
    state.composerTags = state.composerTags.filter(x => x !== tag);
    refreshDraftTagRows();
  }

  function copyEntry(id) {
    const e = state.entries.find(x => x.id === id);
    if (!e) return;
    const text = entryText(e);
    const done = () => toast(t('copied'));
    const fail = () => toast(t('copyFail'));
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(text).then(done).catch(() => { fallbackCopy(text) ? done() : fail(); });
    } else {
      fallbackCopy(text) ? done() : fail();
    }
    closePopover();
  }

  function fallbackCopy(text) {
    try {
      const ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      const ok = document.execCommand('copy');
      ta.remove();
      return ok;
    } catch (err) {
      return false;
    }
  }

  /* ---------------- popovers, guide, toast ---------------- */

  function openPopover(html, x, y) {
    const el = $('#popover');
    el.innerHTML = html;
    el.hidden = false;
    el.style.left = '0px';
    el.style.top = '0px';
    const r = el.getBoundingClientRect();
    let left = Math.min(x, window.innerWidth - r.width - 8);
    left = Math.max(8, left);
    let top = y;
    if (top + r.height > window.innerHeight - 8) top = Math.max(8, y - r.height - 6);
    el.style.left = left + 'px';
    el.style.top = top + 'px';
  }

  function closePopover() {
    const el = $('#popover');
    if (!el) return;
    el.hidden = true;
    el.innerHTML = '';
    tagAnchor = null;
    calAnchor = null;
  }

  function openTopMenu(anchor) {
    const r = anchor.getBoundingClientRect();
    openPopover(
      '<button class="menu-item" data-menu="settings">' + t('menuSettings') + '<span class="shortcut">⌘,</span></button>' +
      '<button class="menu-item" data-menu="trash">' + t('menuTrash') + '</button>' +
      '<div class="menu-sep"></div>' +
      '<button class="menu-item" data-menu="export">' + t('menuExport') + '</button>',
      r.right - 188, r.bottom + 6
    );
  }

  function openEntryMenu(id, anchor) {
    const r = anchor.getBoundingClientRect();
    const e = state.entries.find(x => x.id === id);
    const edit = e
      ? '<button class="menu-item" data-menu="edit" data-id="' + id + '">' + t('edit') + '</button>'
      : '';
    openPopover(
      edit +
      '<button class="menu-item" data-menu="copy" data-id="' + id + '">' + t('copy') + '</button>' +
      '<button class="menu-item is-danger" data-menu="delete" data-id="' + id + '">' + t('delete') + '</button>',
      r.right - 150, r.bottom + 4
    );
  }

  function openTagPicker(anchor) {
    if (anchor) tagAnchor = anchor;
    if (!tagAnchor || !document.contains(tagAnchor)) { closePopover(); return; }
    const r = tagAnchor.getBoundingClientRect();
    const tags = allTags();
    openPopover(tags.map(tag => {
      const on = state.composerTags.indexOf(tag) > -1;
      return '<button class="menu-item" data-menu="tag" data-tag="' + esc(tag) + '" aria-pressed="' + on + '">' +
        '<span>#' + esc(tag) + '</span><span class="menu-check" aria-hidden="true">' + (on ? '✓' : '') + '</span></button>';
    }).join(''), r.left, r.bottom + 6);
  }

  function refreshDraftTagRows() {
    $$('#appWindow .draft-tag-list').forEach(el => { el.innerHTML = draftTagChips(true); });
    $$('#desktop .draft-tag-list').forEach(el => { el.innerHTML = draftTagChips(false); });
  }

  function toggleDraftTag(tag) {
    const i = state.composerTags.indexOf(tag);
    if (i > -1) state.composerTags.splice(i, 1);
    else state.composerTags.push(tag);
    refreshDraftTagRows();
    closePopover();
  }

  function startEdit(id) {
    const e = state.entries.find(x => x.id === id);
    if (!e) return;
    const lang = state.lang;
    state.editingId = id;
    state.editDraft = e.kind === 'tasks' ? e.intro[lang] : (e.text ? e.text[lang] : '');
    state.editTasks = e.kind === 'tasks' ? e.tasks.map(x => ({ id: x.id, done: x.done, text: x.text[lang] })) : null;
    state.editSource = e.kind === 'quote' && e.source ? e.source[lang] : '';
    state.composerOpen = false;
    closePopover();
    renderApp();
    requestAnimationFrame(() => {
      const input = $('#editInput');
      if (input) {
        input.focus();
        input.selectionStart = input.selectionEnd = input.value.length;
        grow(input, 163);
      }
    });
  }

  function cancelEdit() {
    if (!state.editingId) return;
    state.editingId = null;
    state.editDraft = '';
    state.editTasks = null;
    state.editSource = '';
    renderApp();
  }

  function addEditTask() {
    if (!state.editTasks) return;
    state.editTasks.push({ id: 'nt' + (++uid), done: false, text: '' });
    renderApp();
    requestAnimationFrame(() => {
      const rows = $$('.edit-task-row .edit-task-input');
      const last = rows[rows.length - 1];
      if (last) last.focus();
    });
  }

  function removeEditTask(index) {
    if (!state.editTasks || !state.editTasks[index]) return;
    state.editTasks.splice(index, 1);
    renderApp();
    requestAnimationFrame(() => {
      const input = $('#editInput');
      if (input) input.focus();
    });
  }

  function saveEdit() {
    if (!state.editingId) return;
    const e = state.entries.find(x => x.id === state.editingId);
    if (!e || !editSaveEnabled()) return;
    const text = state.editDraft.trim();
    if (e.kind === 'tasks') {
      e.intro.zh = text;
      e.intro.en = text;
      e.tasks = (state.editTasks || [])
        .filter(x => x.text.trim())
        .map(x => ({ id: x.id, done: x.done, text: { zh: x.text.trim(), en: x.text.trim() } }));
    } else if (e.kind === 'quote') {
      e.text.zh = text;
      e.text.en = text;
      const source = state.editSource.trim();
      e.source.zh = source;
      e.source.en = source;
    } else {
      e.text.zh = text;
      e.text.en = text;
    }
    state.flashId = e.id;
    state.editingId = null;
    state.editDraft = '';
    state.editTasks = null;
    state.editSource = '';
    renderApp();
    setTimeout(() => { if (state.flashId === e.id) state.flashId = null; }, 1600);
  }

  function openPurgeConfirm(id, anchor) {
    const r = anchor.getBoundingClientRect();
    openPopover(
      '<div class="menu-note">' + t('confirmTitle') + '<small>' + t('confirmBody') + '</small></div>' +
      '<div class="menu-actions"><button data-menu="cancel">' + t('cancel') + '</button>' +
      '<button class="is-danger" data-menu="purge" data-id="' + id + '">' + t('deleteForever') + '</button></div>',
      r.right - 260, r.bottom + 4
    );
  }

  function toast(message) {
    const el = $('#toast');
    if (!el) return;
    el.textContent = message;
    el.classList.add('is-on');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('is-on'), 2200);
  }

  function guideItems() {
    const main = [
      ['timeline', 'sTimeline', '760×820'],
      ['calendar', 'sCalendar', '⌘K'],
      ['composer', 'sComposer', '⌘↩'],
      ['search', 'sSearch', '#dayline'],
      ['search-empty', 'sSearchEmpty', '0'],
      ['trash', 'sTrash', '3'],
      ['trash-empty', 'sTrashEmpty', '0'],
      ['settings', 'sSettings', '520×560'],
      ['today-empty', 'sTodayEmpty', '—'],
      ['dark', 'sDark', '◐'],
      ['narrow', 'sNarrow', '480×600']
    ];
    const edge = [
      ['edge-rest', 'sEdgeRest', '36px'],
      ['edge-preview', 'sEdgePreview', '300px'],
      ['edge-panel', 'sEdgePanel', '340px'],
      ['edge-composing', 'sEdgeComposing', '⌘↩'],
      ['edge-pinned', 'sEdgePinned', '—'],
      ['edge-history', 'sEdgeHistory', '滚动'],
      ['edge-empty', 'sEdgeEmpty', '—'],
      ['edge-error', 'sEdgeError', '!'],
      ['edge-autohide', 'sEdgeAutohide', '6px'],
      ['edge-fullscreen', 'sEdgeFullscreen', '1440×900']
    ];
    const row = ([key, label, note]) =>
      '<button class="guide-item" data-guide="' + key + '"><span>' + t(label) + '</span><small>' + note + '</small></button>';
    return '<div class="guide-head"><h3>' + t('guideTitle') + '</h3><span>v2 · 2026-11-23</span></div>' +
      '<div class="guide-group"><h4>' + t('guideMain') + '</h4>' + main.map(row).join('') + '</div>' +
      '<div class="guide-group"><h4>' + t('guideEdge') + '</h4>' + edge.map(row).join('') + '</div>';
  }

  function openGuide() {
    const el = $('#guidePanel');
    el.innerHTML = guideItems();
    el.hidden = false;
  }

  function closeGuide() {
    const el = $('#guidePanel');
    if (el) el.hidden = true;
  }

  function toggleGuide() {
    const el = $('#guidePanel');
    if (el.hidden) openGuide(); else closeGuide();
  }

  function applyGuide(key) {
    closeGuide();
    closePopover();

    switch (key) {
      case 'timeline':
        state.scene = 'main'; state.view = 'timeline'; state.settingsOpen = false;
        state.composerOpen = false; state.demo.todayEmpty = false; state.query = ''; state.tagFilter = null;
        state.scroll.timeline = 0;
        break;
      case 'calendar':
        state.scene = 'main'; state.view = 'timeline'; state.settingsOpen = false;
        state.composerOpen = false; state.editingId = null; state.query = ''; state.tagFilter = null;
        state.demo.todayEmpty = false; state.scroll.timeline = 0;
        break;
      case 'composer':
        state.scene = 'main'; state.view = 'timeline'; state.settingsOpen = false;
        state.composerOpen = true; state.draft = t('exampleDraft'); state.composerTags = ['life', 'week'];
        state.demo.todayEmpty = false; state.scroll.timeline = 0;
        break;
      case 'search':
        state.scene = 'main'; state.view = 'search'; state.settingsOpen = false; state.composerOpen = false;
        state.query = t('exQuery'); state.tagFilter = 'dayline'; state.scroll.search = 0;
        break;
      case 'search-empty':
        state.scene = 'main'; state.view = 'search'; state.settingsOpen = false; state.composerOpen = false;
        state.query = t('exQueryEmpty'); state.tagFilter = null; state.scroll.search = 0;
        break;
      case 'trash':
        state.scene = 'main'; state.view = 'trash'; state.settingsOpen = false;
        state.demo.trashEmpty = false; state.scroll.trash = 0;
        break;
      case 'trash-empty':
        state.scene = 'main'; state.view = 'trash'; state.settingsOpen = false;
        state.demo.trashEmpty = true; state.scroll.trash = 0;
        break;
      case 'settings':
        state.scene = 'main'; state.settingsOpen = true;
        break;
      case 'today-empty':
        state.scene = 'main'; state.view = 'timeline'; state.settingsOpen = false; state.composerOpen = false;
        state.demo.todayEmpty = true; state.scroll.timeline = 0;
        break;
      case 'dark':
        setTheme('dark');
        return;
      case 'narrow':
        state.narrow = true;
        break;

      case 'edge-rest':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'rest'; state.demo.edgeEmpty = false;
        break;
      case 'edge-preview':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'preview'; state.demo.edgeEmpty = false;
        break;
      case 'edge-panel':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'panel'; state.demo.edgeEmpty = false;
        break;
      case 'edge-composing':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'composing';
        state.edgeDraft = t('exampleDraft'); state.composerTags = ['life', 'week']; state.demo.edgeEmpty = false;
        break;
      case 'edge-pinned':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'pinned'; state.demo.edgeEmpty = false;
        break;
      case 'edge-empty':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'panel'; state.demo.edgeEmpty = true;
        break;
      case 'edge-error':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'error';
        state.edgeDraft = t('exampleDraft'); state.composerTags = ['life', 'week']; state.demo.edgeEmpty = false;
        break;
      case 'edge-autohide':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'autohide';
        break;
      case 'edge-fullscreen':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'fullscreen'; state.demo.edgeEmpty = false;
        break;
      case 'edge-history':
        state.scene = 'edge'; state.settingsOpen = false; state.edge = 'panel'; state.demo.edgeEmpty = false;
        break;
    }

    renderAll();

    if (key === 'calendar') {
      requestAnimationFrame(() => {
        const anchor = $('#stickyHead.is-visible') || $('[data-dayhead="' + TODAY + '"]') || $('#appWindow');
        openCalendar(anchor, TODAY);
      });
    }
    if (key === 'search' || key === 'search-empty') {
      requestAnimationFrame(() => {
        const input = $('#searchInput');
        if (input) input.focus();
      });
    }
    if (key === 'edge-history') {
      requestAnimationFrame(() => {
        const list = $('#edgeList');
        const older = list && list.querySelector('.edge-older-list');
        if (list && older) list.scrollTop = Math.max(0, absTop(list, older) - 20);
      });
    }
    if (key === 'edge-composing' || key === 'edge-error') {
      requestAnimationFrame(() => {
        const input = $('#edgeInput');
        if (input) {
          input.focus();
          input.selectionStart = input.selectionEnd = input.value.length;
          grow(input, 132);
        }
      });
    }
  }

  /* ---------------- input helpers ---------------- */

  function grow(el, max) {
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = Math.min(el.scrollHeight, max) + 'px';
  }

  function syncEditSave() {
    const save = $('[data-act="edit-save"]');
    if (save) save.disabled = !editSaveEnabled();
  }

  function syncRecord(scope) {
    const root = scope || document;
    const draft = $('#draftInput', root);
    if (draft) {
      const btn = root.querySelector('.composer [data-act="record"]');
      if (btn) btn.disabled = !state.draft.trim();
    }
    const edge = $('#edgeInput', root);
    if (edge) {
      const btn = root.querySelector('.edge-draft-actions [data-act="edge-record"]');
      if (btn) btn.disabled = !state.edgeDraft.trim();
    }
  }

  function updateSearchUI() {
    const list = searchEntries();
    const groups = groupByDay(list);
    const q = state.query.trim();
    const empty = groups.length === 0;
    const results = $('#searchResults');
    if (results) {
      results.innerHTML = groups.map(g => groupHead(g.day) + g.items.map(e => entryHTML(e, { mode: 'result', q })).join('')).join('');
      results.classList.toggle('is-empty', empty);
    }
    const emptyEl = $('#searchEmpty');
    if (emptyEl) {
      emptyEl.classList.toggle('is-on', empty);
      const txt = $('#searchEmptyText');
      if (txt) txt.textContent = empty ? searchEmptyMessage() : '';
      const clear = emptyEl.querySelector('.empty-clear');
      if (clear) clear.hidden = !(empty && state.tagFilter);
    }
    const count = $('#resultCount');
    if (count) count.textContent = countLabel(list.length);
    updateFoot();
  }

  /* ---------------- event handling ---------------- */

  let tagAnchor = null;
  let calAnchor = null;

  document.addEventListener('click', function (event) {
    const target = event.target;

    // close transient layers when clicking outside them
    const pop = $('#popover');
    if (pop && !pop.hidden && !target.closest('#popover') &&
        !target.closest('[data-act="more"]') && !target.closest('[data-act="entry-menu"]') &&
        !target.closest('[data-act="purge"]')) {
      closePopover();
    }
    const guide = $('#guidePanel');
    if (guide && !guide.hidden && !target.closest('#guidePanel') && !target.closest('#guideBtn')) {
      closeGuide();
    }

    const menu = target.closest('[data-menu]');
    if (menu) {
      const kind = menu.dataset.menu;
      const id = menu.dataset.id;
      const mtag = menu.dataset.tag;
      if (kind === 'settings') { closePopover(); openSettings(); }
      else if (kind === 'trash') { closePopover(); openTrash(); }
      else if (kind === 'export') { closePopover(); toast(t('mockExport')); }
      else if (kind === 'copy') { copyEntry(id); }
      else if (kind === 'delete') { deleteEntry(id); }
      else if (kind === 'purge') { purgeEntry(id); }
      else if (kind === 'cancel') { closePopover(); }
      else if (kind === 'tag') { toggleDraftTag(mtag); }
      else if (kind === 'edit') { startEdit(id); }
      return;
    }

    const guideItem = target.closest('[data-guide]');
    if (guideItem) { applyGuide(guideItem.dataset.guide); return; }

    const actEl = target.closest('[data-act]');
    if (actEl) {
      handleAct(actEl, event);
      return;
    }

    const openEl = target.closest('[data-open-entry]');
    if (openEl) { focusEntry(openEl.dataset.openEntry); return; }

    const edgeEl = target.closest('[data-edge-entry]');
    if (edgeEl) { focusEntry(edgeEl.dataset.edgeEntry); return; }

    // clicking the empty desktop closes a panel that isn't pinned
    if (state.scene === 'edge' && target.closest('.desktop')) {
      if (!target.closest('.edge-panel, .edge-rail, .edge-peek, .edge-preview')) {
        if (state.edge === 'panel' || state.edge === 'composing' || state.edge === 'error' || state.edge === 'fullscreen') {
          setEdge('rest');
        }
      }
    }
  });

  function handleAct(el, event) {
    const act = el.dataset.act;

    switch (act) {
      case 'search': openSearch(); break;
      case 'focus-search': {
        const input = $('#searchInput');
        if (input) input.focus();
        break;
      }
      case 'clear-search': {
        if (state.query) {
          state.query = '';
          const input = $('#searchInput');
          if (input) { input.value = ''; input.focus(); }
          updateSearchUI();
        } else {
          exitSearch();
        }
        break;
      }
      case 'clear-filter':
        state.tagFilter = null;
        renderApp({ focusSearch: true });
        break;
      case 'more': openTopMenu(el); break;
      case 'entry-menu': openEntryMenu(el.dataset.entry, el); break;
      case 'open-composer': openComposer(); break;
      case 'record': saveCapture(); break;
      case 'task': toggleTask(el.dataset.entry, el.dataset.task); break;
      case 'tag': tagToSearch(el.dataset.tag); break;
      case 'drop-tag': removeDraftTag(el.dataset.tag); break;
      case 'tag-picker': openTagPicker(el); break;
      case 'edit-cancel': cancelEdit(); break;
      case 'edit-save': saveEdit(); break;
      case 'edit-add-task': addEditTask(); break;
      case 'edit-remove-task': removeEditTask(Number(el.dataset.index)); break;
      case 'back': backTimeline(); break;
      case 'clean': cleanTrash(); break;
      case 'restore': restoreEntry(el.dataset.id); break;
      case 'purge': openPurgeConfirm(el.dataset.id, el); break;
      case 'undo': undoDelete(); break;
      case 'show-restored':
        if (state.restore) focusEntry(state.restore.id);
        break;
      case 'close-settings': closeSettings(); break;
      case 'time24': state.h12 = false; renderAll(); break;
      case 'time12': state.h12 = true; renderAll(); break;
      case 'mock-folder': toast(t('mockFolder')); break;
      case 'mock-export': toast(t('mockExport')); break;
      case 'attach': toast(t('mockAttach')); break;
      case 'top': jumpToDay(TODAY); break;
      case 'day-jump': openCalendar(el, el.dataset.day); break;
      case 'cal-prev': shiftCalendar(-1); break;
      case 'cal-next': shiftCalendar(1); break;
      case 'cal-today': closePopover(); jumpToDay(TODAY); break;
      case 'cal-day': closePopover(); jumpToDay(el.dataset.day); break;

      case 'edge-open': setEdge('panel'); break;
      case 'edge-open-panel': setEdge('panel'); break;
      case 'edge-compose':
        event.stopPropagation();
        setEdge('composing');
        break;
      case 'edge-pin': {
        state.edge = state.edge === 'pinned' ? 'panel' : 'pinned';
        document.documentElement.dataset.state = state.edge;
        el.setAttribute('aria-pressed', String(state.edge === 'pinned'));
        updateFoot();
        break;
      }
      case 'edge-close': setEdge('rest'); break;
      case 'edge-main':
        state.scene = 'main';
        state.view = 'timeline';
        state.settingsOpen = false;
        state.composerOpen = false;
        state.scroll.timeline = 0;
        renderAll();
        break;
      case 'edge-record': saveEdge(); break;
      case 'edge-retry': toast(t('mockRetry')); break;
      case 'edge-tab': setEdge('rest'); break;
    }
  }

  document.addEventListener('input', function (event) {
    const el = event.target;
    if (el.id === 'searchInput') {
      state.query = el.value;
      updateSearchUI();
    } else if (el.id === 'draftInput') {
      state.draft = el.value;
      grow(el, 163);
      syncRecord($('#appWindow'));
    } else if (el.id === 'edgeInput') {
      state.edgeDraft = el.value;
      grow(el, 132);
      syncRecord($('#desktop'));
    } else if (el.id === 'editInput') {
      state.editDraft = el.value;
      grow(el, 163);
      syncEditSave();
    } else if (el.id === 'editSourceInput') {
      state.editSource = el.value;
      syncEditSave();
    } else if (el.classList.contains('edit-task-input')) {
      const i = Number(el.dataset.index);
      if (state.editTasks && state.editTasks[i]) state.editTasks[i].text = el.value;
      syncEditSave();
    }
  });

  document.addEventListener('change', function (event) {
    if (event.target.id === 'langSelect') {
      const value = event.target.value;
      if (value === 'system') setLang('zh', 'system');
      else setLang(value, value);
    }
  });

  document.addEventListener('keydown', function (event) {
    const mod = event.metaKey || event.ctrlKey;
    const key = event.key;

    if (mod && key.toLowerCase() === 'f') {
      event.preventDefault();
      openSearch();
      return;
    }
    if (mod && key === ',') {
      event.preventDefault();
      openSettings();
      return;
    }
    if (mod && key.toLowerCase() === 'k') {
      event.preventDefault();
      openCalendarShortcut();
      return;
    }
    if (mod && key.toLowerCase() === 'n') {
      event.preventDefault();
      state.scene = 'main';
      state.view = 'timeline';
      state.settingsOpen = false;
      state.composerOpen = true;
      renderAll();
      return;
    }
    if (mod && key === 'Enter') {
      if (state.editingId) {
        event.preventDefault();
        saveEdit();
        return;
      }
      if (state.scene === 'edge' && (state.edge === 'composing' || state.edge === 'error')) {
        event.preventDefault();
        saveEdge();
        return;
      }
      if (state.composerOpen) {
        event.preventDefault();
        saveCapture();
        return;
      }
    }
    if (mod && key.toLowerCase() === 'z' && state.undo) {
      event.preventDefault();
      undoDelete();
      return;
    }

    if (key === 'Escape') {
      const guide = $('#guidePanel');
      const pop = $('#popover');
      if (guide && !guide.hidden) { closeGuide(); return; }
      if (pop && !pop.hidden) { closePopover(); return; }
      if (state.settingsOpen) { closeSettings(); return; }
      if (state.editingId) { cancelEdit(); return; }
      if (state.scene === 'edge' && state.edge !== 'rest') {
        if (state.edge === 'composing' || state.edge === 'error') setEdge('panel');
        else setEdge('rest');
        return;
      }
      if (state.view === 'search') { exitSearch(); return; }
      if (state.composerOpen) { closeComposer(); return; }
      return;
    }

    if (key === 'Enter' || key === ' ') {
      const keyboardAct = event.target.closest('[data-act="day-jump"], [data-act="top"], [data-act="open-composer"]');
      if (keyboardAct) {
        event.preventDefault();
        handleAct(keyboardAct, event);
        return;
      }
    }

    if (key === 'Enter' && event.target.matches('[data-open-entry], [data-edge-entry]')) {
      event.preventDefault();
      const id = event.target.dataset.openEntry || event.target.dataset.edgeEntry;
      if (id) focusEntry(id);
    }
  });

  /* ---------------- shell buttons ---------------- */

  function init() {
    document.documentElement.dataset.theme = state.theme;

    $$('.scene-tab').forEach(btn => {
      btn.addEventListener('click', () => setScene(btn.dataset.scene));
    });
    const gb = $('#guideBtn');
    if (gb) gb.addEventListener('click', toggleGuide);
    const lb = $('#langBtn');
    if (lb) lb.addEventListener('click', () => setLang(state.lang === 'zh' ? 'en' : 'zh', state.lang === 'zh' ? 'en' : 'zh'));
    const nb = $('#narrowBtn');
    if (nb) nb.addEventListener('click', () => setNarrow(!state.narrow));
    const tb = $('#themeBtn');
    if (tb) tb.addEventListener('click', () => setTheme(state.theme === 'dark' ? 'light' : 'dark'));

    window.addEventListener('resize', fit);

    renderAll();
  }

  init();
})();
