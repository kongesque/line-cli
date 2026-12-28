package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// command is one top-level command as listed by `line help`.
type command struct {
	name, summary, group string
	help                 *helpDoc
}

type helpEntry struct{ name, desc string }

type helpGroup struct {
	name    string
	entries []helpEntry
}

// helpDoc is the parsed form of `line help COMMAND`.
type helpDoc struct {
	usage    []string
	desc     []string // paragraphs
	groups   []helpGroup
	examples []string
	notes    []string // paragraphs after the option groups
}

var (
	groupRE = regexp.MustCompile(`^([A-Z][A-Za-z -]*):$`)
	entryRE = regexp.MustCompile(`^ {2}(\S(?:.*?\S)?)(?: {2,}(\S.*))?$`)
)

// parseTopHelp reads the command list from `line help`.
func parseTopHelp(text string) []command {
	var out []command
	group := ""
	for _, line := range strings.Split(text, "\n") {
		if m := groupRE.FindStringSubmatch(line); m != nil {
			group = ""
			if strings.HasSuffix(m[1], "commands") {
				group = strings.TrimSuffix(m[1], " commands")
			}
			continue
		}
		if strings.TrimSpace(line) == "" || group == "" {
			if strings.TrimSpace(line) == "" {
				group = ""
			}
			continue
		}
		if m := entryRE.FindStringSubmatch(line); m != nil && !strings.HasPrefix(m[1], "-") {
			name := m[1]
			if name == "help" || strings.Contains(name, " ") {
				continue
			}
			out = append(out, command{name: name, summary: m[2], group: group})
		}
	}
	return out
}

func parseHelp(text string) *helpDoc {
	h := &helpDoc{}
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	i := 0
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Usage: ") {
		h.usage = append(h.usage, strings.TrimPrefix(lines[0], "Usage: "))
		for i = 1; i < len(lines) && strings.HasPrefix(lines[i], "       ") && strings.TrimSpace(lines[i]) != ""; i++ {
			h.usage = append(h.usage, strings.TrimSpace(lines[i]))
		}
	}
	var para []string
	flush := func() {
		if len(para) == 0 {
			return
		}
		p := strings.Join(para, " ")
		if len(h.groups) == 0 && h.examples == nil {
			h.desc = append(h.desc, p)
		} else {
			h.notes = append(h.notes, p)
		}
		para = nil
	}
	var cur *helpGroup
	inExamples := false
	descCol := 0
	for ; i < len(lines); i++ {
		line := lines[i]
		switch {
		case strings.TrimSpace(line) == "":
			flush()
			cur = nil
			inExamples = false
		case groupRE.MatchString(line):
			flush()
			name := groupRE.FindStringSubmatch(line)[1]
			if name == "Examples" {
				inExamples, cur = true, nil
				h.examples = []string{}
				continue
			}
			h.groups = append(h.groups, helpGroup{name: name})
			cur = &h.groups[len(h.groups)-1]
		case strings.HasPrefix(line, "Docs: "):
			// The page itself is the link target.
			flush()
		case inExamples:
			h.examples = append(h.examples, strings.TrimSpace(line))
		case !strings.HasPrefix(line, " "):
			para = append(para, strings.TrimSpace(line))
		case cur != nil && descCol > 0 && len(line)-len(strings.TrimLeft(line, " ")) >= descCol-2 && len(cur.entries) > 0:
			last := &cur.entries[len(cur.entries)-1]
			last.desc = strings.TrimSpace(last.desc + " " + strings.TrimSpace(line))
		default:
			m := entryRE.FindStringSubmatch(line)
			if m == nil || strings.Contains(m[1], "--help") {
				continue
			}
			if cur == nil {
				h.groups = append(h.groups, helpGroup{name: "Other"})
				cur = &h.groups[len(h.groups)-1]
			}
			cur.entries = append(cur.entries, helpEntry{name: m[1], desc: m[2]})
			if m[2] != "" {
				descCol = strings.Index(line, m[2])
			}
		}
	}
	flush()
	return h
}

func (s *site) lineHelp(args ...string) (string, error) {
	home, err := os.MkdirTemp("", "docsync-home-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(home)
	cmd := exec.Command(s.lineBin, append([]string{"help"}, args...)...)
	// An empty home keeps help generation away from any real session.
	cmd.Env = []string{
		"HOME=" + home, "XDG_CONFIG_HOME=" + home, "XDG_DATA_HOME=" + home,
		"XDG_STATE_HOME=" + home, "XDG_CACHE_HOME=" + home,
		"PATH=" + os.Getenv("PATH"), "NO_COLOR=1", "TERM=dumb", "LANG=C.UTF-8",
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("line help %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

const commandsSummary = "Options, output, and examples for every line command."

func (s *site) addCommandPages(l language) error {
	top, err := s.lineHelp()
	if err != nil {
		return err
	}
	s.commands = parseTopHelp(top)
	if len(s.commands) == 0 {
		return fmt.Errorf("found no commands in `line help` output")
	}
	var index strings.Builder
	index.WriteString("These pages match `line help COMMAND` for the version these docs describe. Global options such as `--read-only` and `--error-format` go before the command.\n")
	lastGroup := ""
	for i := range s.commands {
		c := &s.commands[i]
		text, err := s.lineHelp(c.name)
		if err != nil {
			return err
		}
		c.help = parseHelp(text)
		if c.group != lastGroup {
			fmt.Fprintf(&index, "\n## %s commands\n\n| Command | What it does |\n| --- | --- |\n", c.group)
			lastGroup = c.group
		}
		fmt.Fprintf(&index, "| [`line %s`](site:reference/commands/%s/) | %s |\n", c.name, c.name, cell(c.summary))
		desc := c.summary
		if len(c.help.desc) > 0 {
			desc = c.help.desc[0]
		}
		s.addPage(&page{
			lang: l, slug: "reference/commands/" + c.name, group: "ref", title: "line " + c.name,
			body: renderHelp(c.help), desc: desc, generated: true, weight: 200 + i,
		})
	}
	s.addPage(&page{lang: l, slug: "reference/commands", group: "ref", title: "Commands",
		body: index.String(), desc: commandsSummary, generated: true, index: true})
	return nil
}

func renderHelp(h *helpDoc) string {
	var b strings.Builder
	for _, p := range h.desc {
		b.WriteString(escapeProse(p) + "\n\n")
	}
	b.WriteString("## Usage\n\n```sh\n")
	for _, u := range h.usage {
		b.WriteString(u + "\n")
	}
	b.WriteString("```\n")
	writeGroups(&b, h.groups)
	if len(h.examples) > 0 {
		b.WriteString("\n## Examples\n\n```sh\n")
		for _, e := range h.examples {
			b.WriteString(e + "\n")
		}
		b.WriteString("```\n")
	}
	for _, n := range h.notes {
		b.WriteString("\n" + escapeProse(n) + "\n")
	}
	return b.String()
}

// writeGroups renders the option groups as one table, with a row naming each
// group: most groups have a single option, too few for a heading and a table of
// their own. Groups that list something else, such as subcommands, keep theirs.
func writeGroups(b *strings.Builder, groups []helpGroup) {
	var options []helpGroup
	for _, g := range groups {
		switch {
		case len(g.entries) == 0:
		case strings.HasPrefix(g.entries[0].name, "-"):
			options = append(options, g)
		default:
			fmt.Fprintf(b, "\n## %s\n\n| Name | Description |\n| --- | --- |\n", g.name)
			writeEntries(b, g.entries)
		}
	}
	if len(options) == 0 {
		return
	}
	b.WriteString("\n## Options\n\n| Option | Description |\n| --- | --- |\n")
	for _, g := range options {
		if len(options) > 1 {
			fmt.Fprintf(b, "| **%s** | |\n", g.name)
		}
		writeEntries(b, g.entries)
	}
}

func writeEntries(b *strings.Builder, entries []helpEntry) {
	for _, e := range entries {
		fmt.Fprintf(b, "| `%s` | %s |\n", strings.ReplaceAll(e.name, "|", `\|`), cell(e.desc))
	}
}

func cell(s string) string {
	return strings.ReplaceAll(escapeProse(s), "|", `\|`)
}

// flagRE matches a long option in help prose, such as --require-e2ee.
var flagRE = regexp.MustCompile(`(^|[\s(/,])(--[a-z][a-z0-9]*(?:-[a-z0-9]+)*)`)

// escapeProse keeps help text literal when it is rendered as Markdown, and
// sets the options it mentions as code.
func escapeProse(s string) string {
	r := strings.NewReplacer("<", "&lt;", ">", "&gt;", "*", `\*`, "_", `\_`, "[", `\[`, "`", "\\`")
	return flagRE.ReplaceAllString(r.Replace(s), "$1`$2`")
}
