// Command docsync turns the repository's Markdown documentation into Hugo
// content for the documentation site. docs/ stays the single source of truth;
// everything docsync writes is generated and ignored by Git.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	repo := flag.String("repo", "..", "repository root")
	out := flag.String("out", ".", "site directory (must contain hugo.toml)")
	lineBin := flag.String("line", "", "path to a built line binary used to generate the command reference")
	strict := flag.Bool("strict", false, "fail on unresolved links, mismatched translations, or a missing line binary")
	flag.Parse()

	if _, err := os.Stat(filepath.Join(*out, "hugo.toml")); err != nil {
		fatalf("%s does not look like the site directory: %v", *out, err)
	}
	s := &site{repo: *repo, out: *out, lineBin: *lineBin, strict: *strict, github: githubBase}
	if err := s.run(); err != nil {
		fatalf("%v", err)
	}
	for _, w := range s.warnings {
		fmt.Fprintln(os.Stderr, "docsync: warning:", w)
	}
	if *strict && len(s.warnings) > 0 {
		fatalf("%d warning(s) in strict mode", len(s.warnings))
	}
	fmt.Fprintf(os.Stderr, "docsync: wrote %d pages\n", s.written)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "docsync: "+format+"\n", args...)
	os.Exit(1)
}
