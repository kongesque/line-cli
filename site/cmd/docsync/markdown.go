package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// heading is one ATX heading outside fenced code.
type heading struct {
	line  int // zero-based line index
	level int
	text  string
	id    string // GitHub-compatible anchor, deduplicated per document
}

// doc is one Markdown source file from the repository.
type doc struct {
	lang  string
	path  string // repository-relative, slash-separated
	lines []string
	heads []heading
	marks []heading // explicit <a id="..."></a> anchors; level is 0
	fence []bool    // fence[i] is true when line i is inside or delimits fenced code
}

var (
	headingRE    = regexp.MustCompile(`^(#{1,6})[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)
	htmlAnchorRE = regexp.MustCompile(`^\s*<a id="([^"]+)"></a>\s*$`)
)

func parseDoc(lang, path, text string) *doc {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	d := &doc{lang: lang, path: path, lines: strings.Split(text, "\n")}
	d.fence = make([]bool, len(d.lines))
	seen := map[string]int{}
	var fenceChar byte
	fenceLen := 0
	for i, line := range d.lines {
		trimmed := strings.TrimLeft(line, " ")
		if fenceLen > 0 {
			d.fence[i] = true
			if n := fenceRun(trimmed, fenceChar); n >= fenceLen && strings.TrimSpace(trimmed[n:]) == "" {
				fenceLen = 0
			}
			continue
		}
		if len(line)-len(trimmed) <= 3 {
			for _, c := range []byte{'`', '~'} {
				if n := fenceRun(trimmed, c); n >= 3 {
					fenceChar, fenceLen = c, n
					d.fence[i] = true
				}
			}
			if d.fence[i] {
				continue
			}
		}
		if m := htmlAnchorRE.FindStringSubmatch(line); m != nil {
			d.marks = append(d.marks, heading{line: i, id: m[1]})
			continue
		}
		m := headingRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		base := githubSlug(m[2])
		id := base
		if n, ok := seen[base]; ok {
			id = fmt.Sprintf("%s-%d", base, n)
			seen[base] = n + 1
		} else {
			seen[base] = 1
		}
		d.heads = append(d.heads, heading{line: i, level: len(m[1]), text: m[2], id: id})
	}
	return d
}

func fenceRun(s string, c byte) int {
	n := 0
	for n < len(s) && s[n] == c {
		n++
	}
	return n
}

var listItemRE = regexp.MustCompile(`^([-*+]|\d+[.)])\s`)

var inlineLinkRE = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

// githubSlug mirrors GitHub's heading anchors: rendered text, lower-cased,
// punctuation removed, and spaces replaced with hyphens.
func githubSlug(s string) string {
	s = inlineLinkRE.ReplaceAllString(s, "$1")
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r == ' ':
			b.WriteRune('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// plainText strips the Markdown that matters for titles and descriptions.
func plainText(s string) string {
	s = inlineLinkRE.ReplaceAllString(s, "$1")
	r := strings.NewReplacer("**", "", "__", "", "`", "")
	return strings.TrimSpace(r.Replace(s))
}

// firstParagraph returns a short plain-text summary of lines: the first prose
// paragraph, minus a closing lead-in sentence ending in ":". A page that opens
// with a list is summarized by its first item.
func firstParagraph(lines []string, fence []bool, limit int) string {
	var paras [][]string
	var cur, firstItem []string
	sawBlock := false
	collecting := false // still reading the page's opening list item
	flush := func() {
		if len(cur) > 0 {
			paras = append(paras, cur)
			cur = nil
		}
	}
	inList := false
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if fence != nil && fence[i] || t == "" {
			flush()
			inList = false
			if t != "" {
				sawBlock = true
			}
			continue
		}
		// List items and their indented continuation lines.
		if listItemRE.MatchString(t) || inList && strings.HasPrefix(line, " ") {
			flush()
			isItem := listItemRE.MatchString(t)
			if isItem {
				collecting = !sawBlock && len(paras) == 0 && firstItem == nil
			}
			if collecting {
				firstItem = append(firstItem, listItemRE.ReplaceAllString(t, ""))
			}
			inList = true
			sawBlock = true
			continue
		}
		inList = false
		collecting = false
		if strings.HasPrefix(t, "#") || strings.HasPrefix(t, "|") || strings.HasPrefix(t, ">") ||
			strings.HasPrefix(t, "<") ||
			strings.HasPrefix(t, "[") && strings.Contains(t, "](") && strings.Contains(t, "·") {
			flush()
			sawBlock = true
			continue
		}
		cur = append(cur, t)
	}
	flush()
	var parts []string
	switch {
	case firstItem != nil:
		parts = firstItem
	case len(paras) == 0:
		return ""
	default:
		parts = paras[0]
		for _, p := range paras {
			if !endsWithColon(p) {
				parts = p
				break
			}
			if lead := dropLeadIn(p); lead != nil {
				parts = lead
				break
			}
		}
	}
	for i := range parts {
		parts[i] = plainText(parts[i])
	}
	out := joinLines(parts)
	if limit > 0 && len([]rune(out)) > limit {
		rs := []rune(out)
		if end := lastSentenceEnd(rs[:limit+1]); end >= limit/5 {
			return string(rs[:end])
		}
		cut := limit
		for cut > limit/2 && rs[cut] != ' ' {
			cut--
		}
		if rs[cut] != ' ' {
			cut = limit // scripts without word spaces (Japanese, Thai, Chinese)
		}
		out = strings.TrimRight(string(rs[:cut]), " ,.;:、。") + "…"
	}
	return out
}

// lastSentenceEnd returns the length of the longest prefix of rs that ends with
// a complete sentence, or 0. A period counts only before a space, so "v0.9.1"
// and "file.txt" don't end one.
func lastSentenceEnd(rs []rune) int {
	for i := len(rs) - 2; i >= 0; i-- {
		if rs[i] == '。' || rs[i+1] == ' ' && strings.ContainsRune(".!?", rs[i]) {
			return i + 1
		}
	}
	return 0
}

// joinLines joins wrapped source lines, with a space only where the rendered
// page has one; see continuesCJK.
func joinLines(lines []string) string {
	var b strings.Builder
	for i, l := range lines {
		if i > 0 {
			prev, _ := utf8.DecodeLastRuneInString(b.String())
			next, _ := utf8.DecodeRuneInString(l)
			if !(isCJK(prev) && isCJK(next) || isCJKPunct(prev) || isCJKPunct(next)) {
				b.WriteByte(' ')
			}
		}
		b.WriteString(l)
	}
	return b.String()
}

func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		r >= 0x3000 && r <= 0x30FF || r >= 0xFF00 && r <= 0xFFEF // includes ー and ・
}

func endsWithColon(p []string) bool {
	last := p[len(p)-1]
	return strings.HasSuffix(last, ":") || strings.HasSuffix(last, "：")
}

// dropLeadIn removes the final sentence of a paragraph that introduces a list or
// code block ("You need:"), returning nil if nothing else is left.
func dropLeadIn(p []string) []string {
	text := joinLines(p)
	cut := -1
	for _, sep := range []string{". ", "。"} {
		if i := strings.LastIndex(strings.TrimRight(text, ":："), sep); i > cut {
			cut = i + len(sep)
		}
	}
	if cut <= 0 {
		return nil
	}
	return []string{strings.TrimSpace(text[:cut])}
}

// isProse reports whether line is paragraph or list text that a following
// line could continue.
func isProse(line string) bool {
	t := strings.TrimSpace(line)
	return t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "|") &&
		!strings.HasPrefix(t, "<") && !strings.HasPrefix(t, "```") && !strings.HasPrefix(t, "~~~")
}

// continuesCJK reports whether next is a wrapped continuation of prev where
// both sides of the break are Japanese or Chinese, or one is full-width
// punctuation. Markdown renders such a
// break as a space, which those languages don't use, so docsync joins the
// lines instead. (Goldmark's East Asian line-break option also drops the break
// before links and code spans, so it can't be used.)
func continuesCJK(prev, next string) bool {
	t := strings.TrimSpace(next)
	if !isProse(t) || listItemRE.MatchString(t) || strings.HasPrefix(t, ">") {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(linkText(prev, false), "*_"))
	first, _ := utf8.DecodeRuneInString(strings.TrimLeft(linkText(t, true), "*_"))
	return isCJK(last) && isCJK(first) || isCJKPunct(last) || isCJKPunct(first)
}

// isCJKPunct reports full-width punctuation, which never takes a space on
// either side.
func isCJKPunct(r rune) bool {
	return r >= 0x3000 && r <= 0x303F || r >= 0xFF00 && r <= 0xFFEF
}

// linkText returns s with a link at its start (or end) replaced by the link's
// text, so the visible character next to the line break can be checked.
func linkText(s string, atStart bool) string {
	s = strings.TrimSpace(s)
	if atStart && strings.HasPrefix(s, "[") {
		return strings.TrimPrefix(s, "[")
	}
	if !atStart && strings.HasSuffix(s, ")") {
		if i := strings.LastIndex(s, "]("); i > 0 {
			return s[:i]
		}
	}
	return s
}
