package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const githubBase = "https://github.com/kongesque/line-cli"

type language struct {
	code   string // Hugo language key; also the URL prefix for non-English pages
	cli    string // translated CLI guide
	readme string
	more   string // title of the group that collects single-section guides
}

func (l language) prefix() string {
	if l.code == "en" {
		return ""
	}
	return l.code + "/"
}

var languages = []language{
	{"en", "docs/CLI.md", "README.md", "More guides"},
	{"ja", "docs/CLI.ja.md", "docs/i18n/README.ja.md", "その他のガイド"},
	{"th", "docs/CLI.th.md", "docs/i18n/README.th.md", "คู่มือเพิ่มเติม"},
	{"zh-tw", "docs/CLI.zh-TW.md", "docs/i18n/README.zh-TW.md", "更多指南"},
}

// pageSpec places part of the CLI guide on its own page. Positions, not
// heading text, select the part, so every translation splits the same way.
type pageSpec struct {
	slug  string
	group string
	h2    int
	h3    []int // nil: the whole H2 section
}

var cliPages = []pageSpec{
	{"start/install", "start", 0, []int{0}},
	{"start/sign-in", "start", 0, []int{1}},
	{"start/login-options", "start", 0, []int{2}},
	{"start/timeouts", "start", 0, []int{3}},
	{"guides/interactive", "daily", 1, []int{0}},
	{"guides/chats", "daily", 1, []int{1}},
	{"guides/read", "daily", 1, []int{2, 3, 4}},
	{"guides/members", "daily", 1, []int{5}},
	{"guides/invitations", "daily", 1, []int{6}},
	{"guides/send", "daily", 1, []int{7}},
	{"guides/download", "daily", 1, []int{8}},
	{"guides/mark-read", "daily", 1, []int{9}},
	{"guides/watch", "daily", 1, []int{10}},
	{"guides/update", "more", 2, nil},
	{"guides/scripts", "more", 3, nil},
	{"guides/account", "more", 4, nil},
	{"guides/linux-servers", "more", 5, nil},
	{"guides/troubleshooting", "more", 6, nil},
	{"reference/help", "ref", 7, []int{0}},
	{"reference/completion", "ref", 7, []int{1}},
	{"reference/build", "ref", 7, []int{2}},
	{"reference/limitations", "ref", 7, []int{3}},
}

// englishDocs are published whole and only in English. Contributor references
// (SECURITY.md, SESSION.md, DEVELOPMENT.md) stay on GitHub, where links to them
// lead.
var englishDocs = []struct{ slug, path, label string }{
	{"reference/json", "docs/JSON.md", "navJSON"},
	{"changelog", "CHANGELOG.md", "changelog"},
}

type page struct {
	lang      language
	slug      string
	group     string
	title     string
	src       *doc
	titleLine int
	ranges    [][2]int // source line ranges [start, end) that form the body
	shift     int      // heading levels to remove
	body      string   // pre-rendered body for generated pages
	desc      string
	weight    int
	generated bool
	index     bool // written as a section _index.md
	stale     bool
	lastmod   int64
}

func (p *page) url() string { return p.lang.prefix() + p.slug + "/" }

// titleLevel is the heading level the page's title had in its source.
func (p *page) titleLevel() int {
	for _, h := range p.src.heads {
		if h.line == p.titleLine {
			return h.level
		}
	}
	return 0
}

type site struct {
	repo, out, lineBin, github string
	strict                     bool

	warnings []string
	written  int

	docs     map[string]*doc
	anchors  map[string]map[string]string // doc path → heading id → site URL (with fragment)
	top      map[string]string            // doc path → site URL for links without a fragment
	pages    []*page
	byLang   map[string]map[string]*page
	groups   map[string]map[string]string // lang → group key → title
	commands []command
}

func (s *site) warnf(format string, args ...any) {
	s.warnings = append(s.warnings, fmt.Sprintf(format, args...))
}

func (s *site) run() error {
	s.docs = map[string]*doc{}
	s.anchors = map[string]map[string]string{}
	s.top = map[string]string{}
	s.byLang = map[string]map[string]*page{}
	s.groups = map[string]map[string]string{}

	for _, l := range languages {
		for _, p := range []string{l.cli, l.readme} {
			if err := s.load(l.code, p); err != nil {
				return err
			}
		}
		s.byLang[l.code] = map[string]*page{}
		s.groups[l.code] = map[string]string{"more": l.more}
	}
	for _, e := range englishDocs {
		if err := s.load("en", e.path); err != nil {
			return err
		}
	}

	en := languages[0]
	enSecs := sections(s.docs[en.cli])
	for _, l := range languages {
		d := s.docs[l.cli]
		secs := sections(d)
		if l.code != "en" && !sameShape(enSecs, secs) {
			s.warnf("%s: heading structure differs from %s; English pages are used instead", l.cli, en.cli)
			continue
		}
		s.addCLIPages(l, d, secs)
	}
	for i, e := range englishDocs {
		s.addWholeDoc(en, e.slug, s.docs[e.path], 100+i)
	}
	if s.lineBin != "" {
		if err := s.addCommandPages(en); err != nil {
			return err
		}
	} else {
		s.warnf("no -line binary given; the command reference is skipped")
	}
	s.markStale()

	contentDir := filepath.Join(s.out, "content")
	if err := os.RemoveAll(contentDir); err != nil {
		return err
	}
	for _, p := range s.pages {
		if err := s.writePage(p); err != nil {
			return err
		}
	}
	for _, l := range languages {
		if err := s.writeHome(l); err != nil {
			return err
		}
		if err := s.writeSections(l); err != nil {
			return err
		}
	}
	if err := s.writeSearch(); err != nil {
		return err
	}
	return s.writeData()
}

func (s *site) load(lang, p string) error {
	b, err := os.ReadFile(filepath.Join(s.repo, filepath.FromSlash(p)))
	if err != nil {
		return err
	}
	s.docs[p] = parseDoc(lang, p, string(b))
	return nil
}

type h2sec struct {
	h   heading
	h3  []heading
	end int // first line after the section
}

func sections(d *doc) []h2sec {
	var out []h2sec
	for _, h := range d.heads {
		switch {
		case h.level <= 2:
			if len(out) > 0 && out[len(out)-1].end == 0 {
				out[len(out)-1].end = h.line
			}
			if h.level == 2 {
				out = append(out, h2sec{h: h})
			}
		case h.level == 3 && len(out) > 0:
			out[len(out)-1].h3 = append(out[len(out)-1].h3, h)
		}
	}
	if len(out) > 0 && out[len(out)-1].end == 0 {
		out[len(out)-1].end = len(d.lines)
	}
	return out
}

func sameShape(a, b []h2sec) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i].h3) != len(b[i].h3) {
			return false
		}
	}
	return true
}

func (s *site) addPage(p *page) {
	s.pages = append(s.pages, p)
	s.byLang[p.lang.code][p.slug] = p
}

func (s *site) addCLIPages(l language, d *doc, secs []h2sec) {
	s.anchors[d.path] = map[string]string{}
	s.top[d.path] = l.prefix()
	for _, h := range d.heads {
		if len(secs) > 0 && h.line < secs[0].h.line {
			s.anchors[d.path][h.id] = l.prefix() // preface headings point at the home page
		}
	}
	for _, key := range []string{"start", "daily", "ref"} {
		idx := map[string]int{"start": 0, "daily": 1, "ref": 7}[key]
		if idx < len(secs) {
			s.groups[l.code][key] = plainText(secs[idx].h.text)
		}
	}
	for n, spec := range cliPages {
		if spec.h2 >= len(secs) {
			s.warnf("%s: missing section %d for %s", d.path, spec.h2, spec.slug)
			continue
		}
		sec := secs[spec.h2]
		p := &page{lang: l, slug: spec.slug, group: spec.group, src: d, shift: 1, weight: n + 1}
		if spec.h3 == nil {
			p.title, p.titleLine = sec.h.text, sec.h.line
			p.ranges = [][2]int{{sec.h.line + 1, sec.end}}
		} else {
			first, last := spec.h3[0], spec.h3[len(spec.h3)-1]
			if last >= len(sec.h3) {
				s.warnf("%s: missing subsection %d.%d for %s", d.path, spec.h2, last, spec.slug)
				continue
			}
			end := sec.end
			if last+1 < len(sec.h3) {
				end = sec.h3[last+1].line
			}
			h := sec.h3[first]
			p.title, p.titleLine = h.text, h.line
			if first == 0 && hasProse(d.lines[sec.h.line+1:h.line]) {
				p.ranges = append(p.ranges, [2]int{sec.h.line + 1, h.line})
			}
			p.ranges = append(p.ranges, [2]int{h.line + 1, end})
			if first == 0 {
				s.anchors[d.path][sec.h.id] = p.url()
			}
		}
		p.title = plainText(p.title)
		s.indexAnchors(p)
		lines, fence := p.bodyLines()
		p.desc = firstParagraph(lines, fence, 170)
		s.addPage(p)
	}
	s.indexMarks(d)
}

// indexMarks resolves explicit <a id> anchors, which translations use to keep
// English fragment links working, to the heading that follows each one.
func (s *site) indexMarks(d *doc) {
	m := s.anchors[d.path]
	for _, a := range d.marks {
		for _, h := range d.heads {
			if h.line > a.line {
				if u, ok := m[h.id]; ok {
					if _, taken := m[a.id]; !taken {
						m[a.id] = u
					}
				}
				break
			}
		}
	}
}

func (s *site) addWholeDoc(l language, slug string, d *doc, weight int) {
	s.anchors[d.path] = map[string]string{}
	p := &page{lang: l, slug: slug, group: "ref", src: d, title: d.path, titleLine: -1, weight: weight}
	start := 0
	if len(d.heads) > 0 && d.heads[0].level == 1 {
		p.title, p.titleLine = plainText(d.heads[0].text), d.heads[0].line
		start = d.heads[0].line + 1
	}
	p.ranges = [][2]int{{start, len(d.lines)}}
	s.top[d.path] = p.url()
	s.indexAnchors(p)
	s.indexMarks(d)
	lines, fence := p.bodyLines()
	p.desc = firstParagraph(lines, fence, 170)
	s.addPage(p)
}

func hasProse(lines []string) bool {
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			return true
		}
	}
	return false
}

func (p *page) bodyLines() ([]string, []bool) {
	var lines []string
	var fence []bool
	for _, r := range p.ranges {
		lines = append(lines, p.src.lines[r[0]:r[1]]...)
		fence = append(fence, p.src.fence[r[0]:r[1]]...)
	}
	return lines, fence
}

func (s *site) indexAnchors(p *page) {
	m := s.anchors[p.src.path]
	for _, h := range p.src.heads {
		if h.line == p.titleLine {
			m[h.id] = p.url()
			continue
		}
		for _, r := range p.ranges {
			if h.line >= r[0] && h.line < r[1] {
				m[h.id] = p.url() + "#" + h.id
			}
		}
	}
}

// markStale flags translated pages whose English source changed more than a
// day after the translation last did. The grace period covers translation
// updates that land in a separate commit of the same change.
func (s *site) markStale() {
	enPages := s.byLang["en"]
	for _, p := range s.pages {
		if p.generated || p.src == nil {
			continue
		}
		first, last := p.lineSpan()
		p.lastmod = s.gitLastChange(p.src.path, first, last)
		if p.lang.code == "en" {
			continue
		}
		ep := enPages[p.slug]
		if ep == nil || p.lastmod == 0 {
			continue
		}
		ef, el := ep.lineSpan()
		if t := s.gitLastChange(ep.src.path, ef, el); t > p.lastmod+int64((24*time.Hour).Seconds()) {
			p.stale = true
		}
	}
}

func (p *page) lineSpan() (int, int) {
	first := p.titleLine
	if first < 0 {
		first = p.ranges[0][0]
	}
	last := p.ranges[len(p.ranges)-1][1] - 1
	return first + 1, max(last+1, first+1)
}

// staleTrailer marks a commit that touches a translation without
// retranslating it (renamed headings, moved anchors). Such commits don't count
// as a translation update, so the "behind" notice stays.
const staleTrailer = "Docs-Translation: stale"

func (s *site) gitLastChange(file string, from, to int) int64 {
	cmd := exec.Command("git", "-C", s.repo, "log", "-1", "--format=%ct", "-s",
		"--invert-grep", "--grep=^"+staleTrailer+"$",
		"-L", fmt.Sprintf("%d,%d:%s", from, to, file))
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	t, _ := strconv.ParseInt(strings.TrimSpace(line), 10, 64)
	return t
}

// jumpLinksRE matches a row of same-page links ("[A](#a) · [B](#b)"), which
// the GitHub copy needs but the site replaces with its "On this page" list.
var jumpLinksRE = regexp.MustCompile(`^\s*(\[[^\]]+\]\(#[^)\s]+\)\s*·?\s*)+$`)

// isJumpLinks reports a jump-link row. A line holding a single link with no
// separator is usually the end of a wrapped sentence, so it is kept.
func isJumpLinks(line string) bool {
	return strings.Contains(line, "·") && jumpLinksRE.MatchString(line)
}

var linkRE = regexp.MustCompile(`\]\(([^)\s]+)((?:\s+"[^"]*")?)\)`)

// rewriteLinks rewrites Markdown link targets outside inline code.
func (s *site) rewriteLinks(p *page, line string) string {
	parts := strings.Split(line, "`")
	for i := 0; i < len(parts); i += 2 {
		parts[i] = linkRE.ReplaceAllStringFunc(parts[i], func(m string) string {
			sub := linkRE.FindStringSubmatch(m)
			return "](" + s.resolve(p, sub[1]) + sub[2] + ")"
		})
	}
	return strings.Join(parts, "`")
}

// resolve maps a link target in p's source file to its place on the site.
// Site-internal targets use the "site:" prefix, which the Hugo link render
// hook turns into a URL under the configured base path.
func (s *site) resolve(p *page, target string) string {
	if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
		return target
	}
	pathPart, frag, _ := strings.Cut(target, "#")
	docPath := p.src.path
	if pathPart != "" {
		docPath = path.Clean(path.Join(path.Dir(p.src.path), pathPart))
		if docPath == ".." || strings.HasPrefix(docPath, "../") {
			s.warnf("%s: link %q leaves the repository", p.src.path, target)
			return target
		}
	}
	if l, ok := readmeLanguage(docPath); ok {
		return "site:" + l.prefix()
	}
	if anchors, ok := s.anchors[docPath]; ok {
		url := s.top[docPath]
		if frag != "" {
			if u, ok := anchors[frag]; ok {
				url = u
			} else {
				s.warnf("%s: link %q points to a missing heading", p.src.path, target)
			}
		}
		if pageURL, f, ok := strings.Cut(url, "#"); ok && pageURL == p.url() {
			return "#" + f
		}
		return "site:" + url
	}
	kind := "blob"
	if fi, err := os.Stat(filepath.Join(s.repo, filepath.FromSlash(docPath))); err != nil {
		s.warnf("%s: link %q points to a missing file", p.src.path, target)
	} else if fi.IsDir() {
		kind = "tree"
	}
	u := s.github + "/" + kind + "/main/" + docPath
	if frag != "" {
		u += "#" + frag
	}
	return u
}

// readmeLanguage reports whether p is a README that the site's home page
// replaces, and for which language.
func readmeLanguage(p string) (language, bool) {
	if p == "docs/README.md" {
		return languages[0], true
	}
	for _, l := range languages {
		if p == l.readme {
			return l, true
		}
	}
	return language{}, false
}

func (s *site) render(p *page) string {
	if p.body != "" {
		return p.body
	}
	headAt := map[int]heading{}
	for _, h := range p.src.heads {
		headAt[h.line] = h
	}
	// On a page cut from a ### section, headings under the title section move
	// up one more level, so the page starts at ## instead of an orphan ###.
	underTitle := p.titleLevel() == 3
	var out []string
	prose := false // the previous output line is paragraph text
	for _, r := range p.ranges {
		for i := r[0]; i < r[1]; i++ {
			line := p.src.lines[i]
			if !p.src.fence[i] {
				if htmlAnchorRE.MatchString(line) || isJumpLinks(line) {
					continue // resolved by indexMarks; the heading carries the id
				}
				if h, ok := headAt[i]; ok {
					if h.level <= 3 {
						underTitle = false
					}
					shift := p.shift
					if underTitle {
						shift++
					}
					level := max(h.level-shift, 2)
					line = strings.Repeat("#", level) + " " + s.rewriteLinks(p, h.text) + ` {id="` + h.id + `"}`
				} else {
					line = s.rewriteLinks(p, line)
					if prose && continuesCJK(out[len(out)-1], line) {
						out[len(out)-1] += strings.TrimSpace(line)
						continue
					}
				}
			}
			out = append(out, line)
			prose = !p.src.fence[i] && isProse(line)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n")) + "\n"
}

func (s *site) writePage(p *page) error {
	fm := map[string]any{
		"title":          p.title,
		"description":    p.desc,
		"translationKey": p.slug,
		"group":          p.group,
		"stale":          p.stale,
		"generated":      p.generated,
		"englishURL":     p.slug + "/",
		"weight":         p.weight,
	}
	if p.src != nil {
		fm["source"] = p.src.path
		fm["editURL"] = s.github + "/edit/main/" + p.src.path
	}
	if p.lastmod > 0 {
		fm["lastmod"] = time.Unix(p.lastmod, 0).UTC().Format(time.RFC3339)
	}
	file := p.slug + ".md"
	if p.index {
		file = p.slug + "/_index.md"
	}
	return s.writeContent(p.lang, file, fm, s.render(p))
}

func (s *site) writeContent(l language, rel string, fm map[string]any, body string) error {
	head, err := json.MarshalIndent(fm, "", "  ")
	if err != nil {
		return err
	}
	file := filepath.Join(s.out, "content", l.code, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	s.written++
	return os.WriteFile(file, []byte(string(head)+"\n\n"+body), 0o644)
}

// writeHome writes a home page's front matter and task table. Its title and
// lead come from the theme's strings. The README's sign-in note is split so the
// page can put each part where it applies.
func (s *site) writeHome(l language) error {
	d := s.docs[l.readme]
	home := &page{lang: l, slug: "", src: d}
	notes, table := readmeParts(d)
	fm := map[string]any{
		"title":          "LINE CLI",
		"translationKey": "home",
	}
	for i, key := range []string{"signInNote", "upgradeNote"} {
		if i < len(notes) {
			fm[key] = s.rewriteLinks(home, notes[i])
		} else {
			s.warnf("%s: the first alert has %d paragraph(s), want 2", d.path, len(notes))
			break
		}
	}
	var body []string
	for _, line := range table {
		body = append(body, s.rewriteLinks(home, line))
	}
	return s.writeContent(l, "_index.md", fm, strings.Join(body, "\n")+"\n")
}

// readmeParts returns the paragraphs of the README's first alert (without the
// marker line) and the README's first table.
func readmeParts(d *doc) (notes, table []string) {
	var para []string
	inNote, noteDone := false, false
	tableStart := -1
	flush := func() {
		if len(para) > 0 {
			notes = append(notes, joinLines(para))
			para = nil
		}
	}
	for i, line := range d.lines {
		t := strings.TrimSpace(line)
		switch {
		case !noteDone && !inNote && strings.HasPrefix(t, "> [!"):
			inNote = true
		case inNote && strings.HasPrefix(t, ">"):
			if t = strings.TrimSpace(strings.TrimPrefix(t, ">")); t == "" {
				flush()
			} else {
				para = append(para, t)
			}
		case inNote:
			flush()
			inNote, noteDone = false, true
		}
		if d.fence[i] || !strings.HasPrefix(t, "|") {
			continue
		}
		// Keep only the first run of table rows.
		if table == nil {
			tableStart = i
		}
		if i == tableStart+len(table) {
			table = append(table, line)
		}
	}
	flush()
	return notes, table
}

func (s *site) pageFor(l language, slug string) *page {
	if p := s.byLang[l.code][slug]; p != nil {
		return p
	}
	return s.byLang["en"][slug]
}

func (s *site) writeSections(l language) error {
	titles := map[string]string{"start": "start", "guides": "daily", "reference": "ref"}
	for dir, group := range titles {
		title := s.groups[l.code][group]
		if title == "" {
			continue
		}
		fm := map[string]any{"title": title, "translationKey": "section-" + dir}
		if err := s.writeContent(l, dir+"/_index.md", fm, ""); err != nil {
			return err
		}
	}
	return nil
}

type navItem struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Fallback bool   `json:"fallback,omitempty"`
	// Label is an i18n key that translates the title of an English-only page,
	// so translated sidebars stay in their language.
	Label string `json:"label,omitempty"`
}

type navGroup struct {
	Key   string    `json:"key"`
	Title string    `json:"title"`
	Items []navItem `json:"items"`
}

func (s *site) nav(l language) []navGroup {
	var groups []navGroup
	for _, key := range []string{"start", "daily", "more", "ref"} {
		title := s.groups[l.code][key]
		if title == "" {
			title = s.groups["en"][key]
		}
		g := navGroup{Key: key, Title: title}
		for _, spec := range cliPages {
			if spec.group != key {
				continue
			}
			if p := s.pageFor(l, spec.slug); p != nil {
				g.Items = append(g.Items, navItem{Title: p.title, URL: p.url(), Fallback: p.lang.code != l.code})
			}
		}
		if key == "ref" {
			if len(s.commands) > 0 {
				g.Items = append(g.Items, navItem{Title: "Commands", URL: "reference/commands/", Fallback: l.code != "en", Label: "navCommands"})
			}
			for _, e := range englishDocs {
				if e.slug == "changelog" {
					continue
				}
				p := s.byLang["en"][e.slug]
				g.Items = append(g.Items, navItem{Title: p.title, URL: p.url(), Fallback: l.code != "en", Label: e.label})
			}
		}
		groups = append(groups, g)
	}
	return groups
}

func (s *site) writeData() error {
	nav := map[string][]navGroup{}
	for _, l := range languages {
		nav[l.code] = s.nav(l)
	}
	build := map[string]string{"repo": s.github}
	if out, err := exec.Command("git", "-C", s.repo, "rev-parse", "--short", "HEAD").Output(); err == nil {
		build["commit"] = strings.TrimSpace(string(out))
	}
	if out, err := exec.Command("git", "-C", s.repo, "describe", "--tags", "--abbrev=0", "--match", "v*").Output(); err == nil {
		build["release"] = strings.TrimSpace(string(out))
	}
	dir := filepath.Join(s.out, "data")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, v := range map[string]any{"nav.json": nav, "build.json": build} {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
