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

// firstParagraph returns the first prose paragraph in lines as plain text,
// preferring one that is not a lead-in to a code block or list (ending ":").
func firstParagraph(lines []string, fence []bool, limit int) string {
	var paras [][]string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			paras = append(paras, cur)
			cur = nil
		}
	}
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if fence != nil && fence[i] || t == "" {
			flush()
			continue
		}
		if strings.HasPrefix(t, "#") || strings.HasPrefix(t, "|") || strings.HasPrefix(t, ">") ||
			strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "<") ||
			strings.HasPrefix(t, "[") && strings.Contains(t, "](") && strings.Contains(t, "·") {
			flush()
			continue
		}
		cur = append(cur, t)
	}
	flush()
	if len(paras) == 0 {
		return ""
	}
	parts := paras[0]
	for _, p := range paras {
		last := p[len(p)-1]
		if !strings.HasSuffix(last, ":") && !strings.HasSuffix(last, "：") {
			parts = p
			break
		}
	}
	for i := range parts {
		parts[i] = plainText(parts[i])
	}
	out := joinLines(parts)
	if limit > 0 && len([]rune(out)) > limit {
		rs := []rune(out)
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

// joinLines joins wrapped source lines. Japanese and Chinese text is wrapped
// without word spaces, so no space is added next to a CJK character.
func joinLines(lines []string) string {
	var b strings.Builder
	for i, l := range lines {
		if i > 0 {
			prev, _ := utf8.DecodeLastRuneInString(b.String())
			next, _ := utf8.DecodeRuneInString(l)
			if !isCJK(prev) && !isCJK(next) {
				b.WriteByte(' ')
			}
		}
		b.WriteString(l)
	}
	return b.String()
}

func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		r >= 0x3000 && r <= 0x303F || r >= 0xFF00 && r <= 0xFFEF
}
