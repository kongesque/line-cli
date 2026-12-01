# Documentation site

The LINE CLI documentation site, built with [Hugo](https://gohugo.io) and searched
with [Pagefind](https://pagefind.app). It publishes to GitHub Pages from `main`.

`docs/` stays the single source of truth. Nothing under `site/content/` or
`site/data/` is written by hand: `cmd/docsync` generates it on every build.

## Build locally

Requirements: Go 1.27.4, Hugo v0.170.1, and optionally Pagefind 1.6.0 for search.

```sh
go install github.com/gohugoio/hugo@v0.170.1
pip install 'pagefind[extended]==1.6.0'   # or let build.sh use uvx

cd site
./build.sh            # full build into site/public, with search
./build.sh serve      # live preview at http://localhost:1313/line-cli/ (no search)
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

Every page also publishes a Markdown copy at `index.md`, which powers the
**Copy page** button.

## Layout

| Path | Contents |
| --- | --- |
| `cmd/docsync` | Markdown → Hugo content converter and its tests |
| `layouts/` | Page templates and Markdown render hooks |
| `layouts/_partials/icon.html` | Inlined [Lucide](https://lucide.dev) v1.85.0 interface icons (ISC) |
| `assets/css/site.css` | All styles; colors are tokens at the top, with a dark theme |
| `assets/js/site.js` | Theme, mobile menu, copy buttons, Copy page, and search |
| `i18n/` | Interface strings for English, Japanese, Thai, and Traditional Chinese |
