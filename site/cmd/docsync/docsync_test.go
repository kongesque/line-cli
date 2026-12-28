package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGithubSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Send messages and files":                   "send-messages-and-files",
		"[0.7.0] - 2026-11-16":                      "070---2026-11-16",
		"Refresh follow-up, 2026-11-09 (issue #29)": "refresh-follow-up-2026-11-09-issue-29",
		"`line send` and **bold**":                  "line-send-and-bold",
		"[Linked](https://example.com) heading":     "linked-heading",
		"メッセージやファイルを送信する":                           "メッセージやファイルを送信する",
		"JSON出力と終了コード":                              "json出力と終了コード",
		"ส่งข้อความและไฟล์":                         "ส่งข้อความและไฟล์",
	} {
		if got := githubSlug(in); got != want {
			t.Errorf("githubSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseDocSkipsFencesAndDedupes(t *testing.T) {
	d := parseDoc("en", "x.md", strings.Join([]string{
		"# Title",
		"## Added",
		"```sh",
		"# not a heading",
		"```",
		"<a id=\"legacy\"></a>",
		"## Added",
		"~~~~",
		"## still code",
		"~~~~",
	}, "\n"))
	var ids []string
	for _, h := range d.heads {
		ids = append(ids, h.id)
	}
	if got := strings.Join(ids, ","); got != "title,added,added-1" {
		t.Fatalf("heading ids = %s", got)
	}
	if len(d.marks) != 1 || d.marks[0].id != "legacy" {
		t.Fatalf("marks = %+v", d.marks)
	}
}

func TestFirstParagraph(t *testing.T) {
	lines := []string{
		"Choose one command:",
		"",
		"```sh",
		"line login",
		"```",
		"",
		"トークの閲覧と",
		"**送信**ができます。",
	}
	fence := parseDoc("ja", "x.md", strings.Join(lines, "\n")).fence
	if got := firstParagraph(lines, fence, 0); got != "トークの閲覧と送信ができます。" {
		t.Fatalf("got %q", got)
	}
	long := []string{strings.Repeat("あ", 40)}
	if got := firstParagraph(long, nil, 10); got != strings.Repeat("あ", 10)+"…" {
		t.Fatalf("CJK truncation: %q", got)
	}
	words := []string{"one two three four five six"}
	if got := firstParagraph(words, nil, 12); got != "one two…" {
		t.Fatalf("word truncation: %q", got)
	}
	for in, want := range map[string]string{
		"Needs v0.9.1 or later. The rest is cut off here.": "Needs v0.9.1 or later.",
		"最初の文です。次の文はとても長いので途中で切れてしまいます。":                   "最初の文です。",
	} {
		limit := len([]rune(in)) - 4
		if got := firstParagraph([]string{in}, nil, limit); got != want {
			t.Fatalf("sentence truncation: %q, want %q", got, want)
		}
	}
}

const chatsHelp = `Usage: line chats [options]

Show 20 active conversations, newest first. Search also includes inactive
chats.

Filter:
  --search NAME       find chat names containing this text
  --unread            only chats with unread messages (reported count above
                      zero; unknown counts excluded)

Output:
  --json              write JSON

  -h, --help          show this help

Examples:
  line chats
  line chats --search "Family" --show-ids

Docs: https://example.invalid/reference/commands/chats/
`

func TestParseHelp(t *testing.T) {
	h := parseHelp(chatsHelp)
	if len(h.usage) != 1 || h.usage[0] != "line chats [options]" {
		t.Fatalf("usage = %q", h.usage)
	}
	if len(h.desc) != 1 || !strings.HasSuffix(h.desc[0], "includes inactive chats.") {
		t.Fatalf("desc = %q", h.desc)
	}
	if len(h.groups) != 2 || h.groups[0].name != "Filter" || len(h.groups[0].entries) != 2 || len(h.groups[1].entries) != 1 {
		t.Fatalf("groups = %+v", h.groups)
	}
	if got := h.groups[0].entries[1].desc; got != "only chats with unread messages (reported count above zero; unknown counts excluded)" {
		t.Fatalf("continuation = %q", got)
	}
	if len(h.examples) != 2 {
		t.Fatalf("examples = %q", h.examples)
	}
	md := renderHelp(h)
	for _, want := range []string{"## Usage", "\n## Options\n", "| **Filter** | |", "| **Output** | |", "| `--search NAME` |", "## Examples", `line chats --search "Family" --show-ids`} {
		if !strings.Contains(md, want) {
			t.Errorf("rendered help lacks %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "--help") {
		t.Errorf("rendered help includes the help flag:\n%s", md)
	}
	if len(h.notes) != 0 || strings.Contains(md, "example.invalid") {
		t.Errorf("rendered help repeats its own docs link:\n%s", md)
	}
}

func TestEscapeProseMarksOptions(t *testing.T) {
	for in, want := range map[string]string{
		"Use --require-e2ee to block it.":        "Use `--require-e2ee` to block it.",
		"(UTF-16 offsets; --text or --stdin)":    "(UTF-16 offsets; `--text` or `--stdin`)",
		"List recent chats (--unread, --search)": "List recent chats (`--unread`, `--search`)",
		"a -- b, x--y, <FILE>":                   "a -- b, x--y, &lt;FILE&gt;",
	} {
		if got := escapeProse(in); got != want {
			t.Errorf("escapeProse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseTopHelp(t *testing.T) {
	cmds := parseTopHelp(`Read and send LINE messages from your terminal.

Usage:
  line <command> [flags]
  line help <command>

Account commands:
  login       Sign in with a QR code
  logout      Sign out on this device only

People and group commands:
  members     List a group's members and invitees

Global flags (put them before the command):
  --read-only          Block sends and other changes; reads still work.

Examples:
  line send "Alice" --text "Hello!"

Learn more:
  Run line help <command> for its flags and examples.
  Docs: https://example.invalid/
`)
	var got []string
	for _, c := range cmds {
		got = append(got, c.group+":"+c.name)
	}
	if strings.Join(got, ",") != "Account:login,Account:logout,People and group:members" {
		t.Fatalf("commands = %v", got)
	}
}

func TestResolveLinks(t *testing.T) {
	s := &site{repo: t.TempDir(), github: githubBase, anchors: map[string]map[string]string{}, top: map[string]string{}}
	cli := parseDoc("ja", "docs/CLI.ja.md", "## 日常\n<a id=\"send\"></a>\n### 送信\nsee [x](#send)\n")
	s.docs = map[string]*doc{cli.path: cli}
	s.anchors[cli.path] = map[string]string{"送信": "ja/guides/send/", "日常": "ja/guides/send/"}
	s.top[cli.path] = "ja/"
	s.indexMarks(cli)
	p := &page{lang: languages[1], slug: "guides/watch", src: cli}

	for target, want := range map[string]string{
		"#send":                        "site:ja/guides/send/",
		"../README.ja.md#quick":        "site:ja/",
		"README.md":                    "site:",
		"https://example.com/a#b":      "https://example.com/a#b",
		"protocol/endpoints/x.md#frag": githubBase + "/blob/main/docs/protocol/endpoints/x.md#frag",
	} {
		if got := s.resolve(p, target); got != want {
			t.Errorf("resolve(%q) = %q, want %q", target, got, want)
		}
	}
	if len(s.warnings) != 1 || !strings.Contains(s.warnings[0], "missing file") {
		t.Errorf("warnings = %q", s.warnings)
	}
	s.warnings = nil
	if got := s.resolve(p, "#nope"); got != "site:ja/" || len(s.warnings) != 1 {
		t.Errorf("missing anchor: %q, warnings %q", got, s.warnings)
	}
}

// TestRepositoryDocs runs the whole conversion on the real docs. It fails when
// a translation's heading structure drifts from English or a link stops
// resolving, the same checks the site build runs with -strict.
func TestRepositoryDocs(t *testing.T) {
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "hugo.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	s := &site{repo: filepath.Join("..", "..", ".."), out: out, github: githubBase}
	if err := s.run(); err != nil {
		t.Fatal(err)
	}
	for _, w := range s.warnings {
		if !strings.Contains(w, "-line binary") {
			t.Error(w)
		}
	}
	for _, l := range languages {
		if s.byLang[l.code]["guides/send"] == nil {
			t.Errorf("%s: no guides/send page", l.code)
		}
	}
	body, err := os.ReadFile(filepath.Join(out, "content", "ja", "guides", "send.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "<a id=") {
		t.Error("explicit HTML anchors leaked into generated content")
	}
}

func TestRenderHeadingLevels(t *testing.T) {
	d := parseDoc("en", "docs/CLI.md", strings.Join([]string{
		"## Daily",
		"### Read",
		"Intro.",
		"#### Check IDs",
		"Text.",
		"### Older history",
		"#### Cursor rules",
		"More.",
	}, "\n"))
	s := &site{github: githubBase, anchors: map[string]map[string]string{d.path: {}}, top: map[string]string{}}
	p := &page{lang: languages[0], slug: "guides/read", src: d, shift: 1, titleLine: 1, ranges: [][2]int{{2, 8}}}
	var got []string
	for _, line := range strings.Split(s.render(p), "\n") {
		if strings.HasPrefix(line, "#") {
			got = append(got, line)
		}
	}
	want := []string{
		`## Check IDs {id="check-ids"}`,
		`## Older history {id="older-history"}`,
		`### Cursor rules {id="cursor-rules"}`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("headings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestFirstParagraphJoinsListContinuation(t *testing.T) {
	lines := []string{
		"- a regular Unix account (for SSH, connect with",
		"  `ssh -t user@host`);",
		"",
		"Run the command below.",
	}
	if got := firstParagraph(lines, nil, 0); got != "a regular Unix account (for SSH, connect with ssh -t user@host);" {
		t.Fatalf("got %q", got)
	}
}

func TestFirstParagraphLeadInAndLists(t *testing.T) {
	leadIn := []string{"Use this on servers without a keyring. You need:", "", "- a terminal;"}
	if got := firstParagraph(leadIn, nil, 0); got != "Use this on servers without a keyring." {
		t.Fatalf("lead-in: %q", got)
	}
	list := []string{"- One account per user.", "- QR login is", "  experimental.", "", "Closing note."}
	if got := firstParagraph(list, nil, 0); got != "One account per user." {
		t.Fatalf("list: %q", got)
	}
}

func TestRenderJoinsCJKLines(t *testing.T) {
	d := parseDoc("ja", "docs/CLI.ja.md", strings.Join([]string{
		"### 送信",
		"インストーラーが",
		"チェックサムを検証して、",
		"[Linuxサーバー](https://example.com)",
		"を参照してください。",
		"`line` を",
		"使います。",
		"",
		"- 一つ目",
		"- 二つ目",
		"English text,",
		"[a link](#x) stays spaced.",
	}, "\n"))
	s := &site{github: githubBase, anchors: map[string]map[string]string{d.path: {}}, top: map[string]string{d.path: "ja/"}}
	p := &page{lang: languages[1], slug: "guides/send", src: d, titleLine: 0, ranges: [][2]int{{1, len(d.lines)}}}
	got := s.render(p)
	want := "インストーラーがチェックサムを検証して、[Linuxサーバー](https://example.com)を参照してください。`line` を使います。\n\n- 一つ目\n- 二つ目\nEnglish text,\n[a link](site:ja/) stays spaced.\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestIsJumpLinks(t *testing.T) {
	for line, want := range map[string]bool{
		"[A](#a) · [B](#b)":   true,
		"[Errors](#errors) ·": true,
		"[บิลด์จากซอร์สโค้ด](#build)": false,
		"see [A](#a) · [B](#b)": false,
	} {
		if got := isJumpLinks(line); got != want {
			t.Errorf("isJumpLinks(%q) = %v", line, got)
		}
	}
}
