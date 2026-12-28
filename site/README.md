# Documentation site

The LINE CLI documentation site, built with [Hugo](https://gohugo.io). It publishes
to GitHub Pages from `main`.

`docs/` stays the single source of truth. Nothing under `site/content/`,
`site/data/`, or `site/assets/search/` is written by hand: `cmd/docsync` generates
it on every build.

## Build locally

Requirements: Go 1.27.5 and Hugo v0.170.1.

```sh
go install github.com/gohugoio/hugo@v0.170.1

cd site
./build.sh            # full build into site/public
./build.sh serve      # live preview at http://localhost:1313/line-cli/
STRICT=1 ./build.sh   # what CI runs: unresolved links and drifting translations fail
```

`build.sh` builds `../cmd/line` to generate the command reference. Pass
`LINE_BIN=path/to/line` to use an existing binary instead.

## How docs become pages

`cmd/docsync` reads the repository's Markdown and writes Hugo content:

- **CLI guide** (`docs/CLI.md` and its translations) is split into one page per
  section. The split is defined by heading position in `cliPages`
  (`cmd/docsync/site.go`), so every translation splits the same way. A
  translation whose heading structure no longer matches English falls back to
  the English pages, with a warning (an error with `STRICT=1`).
- **`docs/JSON.md`** and **`CHANGELOG.md`** are published whole, in English.
  Contributor docs (`SECURITY.md`, `SESSION.md`, `DEVELOPMENT.md`) stay on
  GitHub; links to them point there.
- **Command reference** pages are generated from `line help` and
  `line help COMMAND`, run with an empty temporary home directory.
- **Home pages** take their introduction, sign-in note, and task table from each
  language's README.

Every heading keeps its GitHub anchor, including the explicit `<a id>` anchors the
translations use, so existing `CLI.md#…` links keep working after the split. Links
to files that are not published (source code, `docs/protocol/`, `LICENSE`) point to
GitHub.

A translated page is marked as behind when its English section changed more than
a day after the translated section last did (`git log -L`). CI checks out full
history for this. A commit that touches a translation without retranslating it,
such as renaming headings, should end with the trailer `Docs-Translation: stale`;
those commits don't count as translation updates.

A page's first paragraph is its summary on the section pages and in search
engines, so start each guide with a sentence that says what it helps you do, in
every language.

Every page also publishes a Markdown copy at `index.md`, which powers the
**Copy page** button.

## Layout

| Path | Contents |
| --- | --- |
| `cmd/docsync` | Markdown → Hugo content and search index converter, and its tests |
| `layouts/` | Page templates and Markdown render hooks |
| `layouts/_partials/icon.html` | Inlined [Lucide](https://lucide.dev) v1.85.0 interface icons (ISC) |
| `assets/css/site.css` | All styles; colors are tokens at the top, with a dark theme |
| `assets/js/site.js` | Theme, mobile menu, copy buttons, Copy page, and the search dialog |
| `assets/js/search.js` | Search ranking and excerpts |
| `i18n/` | Interface strings for English, Japanese, Thai, and Traditional Chinese |

## Design

Keep the pages quiet: type, space, and hairlines give them structure. Green marks
links and the current page, and the home page terminal is the only dark surface in
the light theme. Text is IBM Plex, which has matching Latin, Thai, and monospaced
faces; Japanese and Chinese use the reader's system fonts. The home page terminal
shows what `line messages` and `line send` really print, so update it with them.

## Search

`cmd/docsync` writes one JSON index per language, split into sections and then into
paragraphs, list items, table rows, and commands. `search.js` ranks the sections and
quotes the block that matched. The home and section pages are left out because they
only repeat the guides. A translated index also has the pages that exist only in
English, ranked lower.

Every word of a query must match, so a search for something the docs don't cover
finds nothing. `cmd/docsync/testdata/search.test.mjs` lists queries and the result
each must open; add one when you fix a search. `go test` runs it if `node` is on
`PATH`, as it is in CI.
