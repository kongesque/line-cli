package main

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The search index lists every section of every page as short blocks (one
// paragraph, list item, table row, or command), so a result can link to its
// section and quote one whole block. assets/js/search.js reads it.

type searchPage struct {
	URL      string          `json:"u"`
	Title    string          `json:"t"`
	Group    string          `json:"g"`
	Kind     string          `json:"k,omitempty"` // "command" or "changelog"
	English  bool            `json:"e,omitempty"` // an English-only page in a translated index
	Sections []searchSection `json:"s"`
}

type searchSection struct {
	Heading string        `json:"h,omitempty"` // empty before the first heading
	ID      string        `json:"i,omitempty"`
	Blocks  []searchBlock `json:"b,omitempty"`
}

// searchBlock is prose, code, or a table row that describes some code.
type searchBlock struct {
	Code string `json:"c,omitempty"`
	Text string `json:"x,omitempty"`
}

var (
	headingIDRE  = regexp.MustCompile(`^(#{2,6}) (.*?)(?: \{id="([^"]*)"\})?$`)
	tableRuleRE  = regexp.MustCompile(`^\|(?:\s*:?-+:?\s*\|)+$`)
	codeCellRE   = regexp.MustCompile("^`[^`]+`$")
	groupCellRE  = regexp.MustCompile(`^\*\*([^*]+)\*\*$`)
	alertRE      = regexp.MustCompile(`^\[![A-Z]+\]$`)
	backslashRE  = regexp.MustCompile(`\\([\\*_\[\]|` + "`" + `<>])`)
	emptyTableRE = regexp.MustCompile(`^[|\s]*$`)
)

// searchText is the text a reader sees for one line of Markdown.
func searchText(s string) string {
	return html.UnescapeString(plainText(backslashRE.ReplaceAllString(s, "$1")))
}

// searchSections splits a rendered page body at its headings. deepest is the
// lowest heading level that starts a section; the text under lower ones stays
// with the section above.
func searchSections(body string, deepest int) []searchSection {
	secs := []searchSection{{}}
	add := func(b searchBlock) {
		if b.Text != "" || b.Code != "" {
			s := &secs[len(secs)-1]
			s.Blocks = append(s.Blocks, b)
		}
	}
	var para []string
	flush := func() {
		if len(para) > 0 {
			add(searchBlock{Text: joinLines(para)})
			para = nil
		}
	}
	fence := ""
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			} else {
				add(searchBlock{Code: t})
			}
			continue
		}
		t = strings.TrimSpace(strings.TrimPrefix(t, ">"))
		switch {
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			flush()
			fence = t[:3]
		case t == "" || alertRE.MatchString(t):
			flush()
		case headingIDRE.MatchString(line):
			flush()
			m := headingIDRE.FindStringSubmatch(line)
			if len(m[1]) > deepest {
				continue
			}
			id := m[3]
			if id == "" {
				id = githubSlug(m[2])
			}
			secs = append(secs, searchSection{Heading: searchText(m[2]), ID: id})
		case strings.HasPrefix(t, "|"):
			flush()
			// Column titles repeat across pages, so they aren't searchable.
			if tableRuleRE.MatchString(t) || i+1 < len(lines) && tableRuleRE.MatchString(strings.TrimSpace(lines[i+1])) {
				continue
			}
			cells := tableCells(t)
			if m := groupCellRE.FindStringSubmatch(cells[0]); m != nil && emptyTableRE.MatchString(strings.Join(cells[1:], "")) {
				secs = append(secs, searchSection{Heading: m[1], ID: githubSlug(m[1])})
				continue
			}
			add(rowBlock(cells))
		case listItemRE.MatchString(t):
			flush()
			para = append(para, searchText(listItemRE.ReplaceAllString(t, "")))
		default:
			para = append(para, searchText(t))
		}
	}
	flush()
	out := secs[:0]
	for _, s := range secs {
		if s.Heading != "" || len(s.Blocks) > 0 {
			out = append(out, s)
		}
	}
	return out
}

// tableCells splits a table row at pipes that aren't escaped.
func tableCells(row string) []string {
	const pipe = "\x00"
	row = strings.ReplaceAll(row, `\|`, pipe)
	cells := strings.Split(strings.Trim(row, "|"), "|")
	for i, c := range cells {
		cells[i] = strings.TrimSpace(strings.ReplaceAll(c, pipe, "|"))
	}
	return cells
}

func rowBlock(cells []string) searchBlock {
	var b searchBlock
	if codeCellRE.MatchString(cells[0]) {
		b.Code = strings.Trim(cells[0], "`")
		cells = cells[1:]
	}
	var text []string
	for _, c := range cells {
		if c != "" {
			text = append(text, searchText(c))
		}
	}
	b.Text = strings.Join(text, " · ")
	return b
}

// searchIndex lists the pages a reader of language l can find: the pages in
// that language, then the ones that exist only in English.
func (s *site) searchIndex(l language) []searchPage {
	out := []searchPage{}
	for _, p := range s.pages {
		if p.lang.code != l.code && (p.lang.code != "en" || s.byLang[l.code][p.slug] != nil) {
			continue
		}
		sp := searchPage{URL: p.url(), Title: p.title, English: p.lang.code != l.code, Group: s.groups[l.code][p.group]}
		if sp.Group == "" {
			sp.Group = s.groups["en"][p.group]
		}
		deepest := 6
		switch {
		case strings.HasPrefix(p.slug, "reference/commands/"):
			sp.Kind = "command"
		case p.slug == "reference/commands":
			sp.Sections = commandList(s.commands)
		case p.slug == "changelog":
			sp.Kind = "changelog"
			deepest = 2 // one section per release
		}
		if sp.Sections == nil {
			sp.Sections = searchSections(s.render(p), deepest)
		}
		out = append(out, sp)
	}
	return out
}

// commandList indexes the page that lists every command by its groups and the
// names in them. The summaries are left out: each command's own page has them.
func commandList(cmds []command) []searchSection {
	secs := []searchSection{{Blocks: []searchBlock{{Text: commandsSummary}}}}
	for i, c := range cmds {
		if i == 0 || c.group != cmds[i-1].group {
			h := c.group + " commands"
			secs = append(secs, searchSection{Heading: h, ID: githubSlug(h), Blocks: []searchBlock{{}}})
		}
		b := &secs[len(secs)-1].Blocks[0]
		if b.Code != "" {
			b.Code += ", "
		}
		b.Code += "line " + c.name
	}
	return secs
}

func (s *site) writeSearch() error {
	dir := filepath.Join(s.out, "assets", "search")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, l := range languages {
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(s.searchIndex(l)); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, l.code+".json"), []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	return nil
}
