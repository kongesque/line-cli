# Contributing

Thanks for wanting to help! Bug reports, fixes, docs, and translations are all
welcome.

## Report a bug or suggest something

Open an [issue](https://github.com/kongesque/line-cli/issues). For bugs, include
`line version`, your OS, the command you ran, and the error.

Remove anything private first: passwords, tokens, QR codes, message text,
account and chat IDs, encrypted data, and raw server responses.

Found a security problem? Please don't open an issue.
[Report it privately](SECURITY.md) instead.

## Before you write code

- **Small fix, docs, translations, or a typo:** just send a pull request.
- **New feature, or a change to sign-in, encryption, or sending:** open an issue
  first, so you don't spend time on something I can't merge.
- **Working on an open issue:** leave a comment, so two people don't do the same
  work.

## Build and test

You need Go 1.27.5. On macOS, you also need the Xcode Command Line Tools.

```sh
./build.sh
go vet ./internal/... ./cmd/line ./pkg/line ./pkg/e2ee ./pkg/thrift ./pkg
go test ./internal/... ./cmd/line ./pkg/line/... ./pkg/e2ee ./pkg/thrift
```

These tests use fake data, so you don't need a LINE account. CI runs the full set
on Linux, macOS, and Windows. The [development guide](docs/DEVELOPMENT.md) has
the details.

## Safety rules

I can't merge a change that breaks one of these:

- Encryption never turns off silently. A missing key or a network error stops
  the send.
- A file's encryption key is never reused for different content.
- Sends, uploads, and other changes on LINE are never retried automatically.
- Keys, tokens, encrypted data, and raw server responses are never printed or
  logged.
- Generated files stay untouched: `pkg/ltsm/wbc_generated.go`, `pkg/ltsm/data/`,
  `site/content`, and `site/data`.
- Protocol changes say where the information came from. Adapted code keeps its
  copyright notice.

## Send a pull request

- Keep it to one change. Say what it does and why, and link the issue.
- For a bug fix, add a test that fails without it.
- If users will notice the change, update the English docs and add a line under
  "Unreleased" in the [changelog](CHANGELOG.md).
- Translations are optional. I'll update the other languages if you don't. If
  the docs check fails because you added a heading, I'll sort that out too.
- Say what you tested and what you couldn't.
- You don't have to test on real LINE. If you do, use your own account and only
  message people who agreed to it.

## AI tools

AI tools are fine, but you're responsible for what you send. Read it, understand
it, and test it first.

## What happens next

I start CI by hand for first-time contributors, so it may not run right away. I
may ask for changes, or push small fixes to your branch. By contributing, you
agree to release your work under the [MIT License](LICENSE).
