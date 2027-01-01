# LINE CLI: command-line client for personal LINE accounts

English | [繁體中文（台灣）](README.zh-TW.md) | [日本語](README.ja.md) | [ภาษาไทย](README.th.md)

**LINE CLI** is an unofficial Go CLI for your personal LINE account. Read chats,
send messages and files, download attachments, and stream events from your terminal.
Use interactive prompts or JSON output on **macOS, Linux, and Windows**.
No bot account or LINE Messaging API setup is required.

[![CI](https://github.com/kongesque/line-cli/actions/workflows/cli.yml/badge.svg)](https://github.com/kongesque/line-cli/actions/workflows/cli.yml)
[![Release](https://img.shields.io/github/v/release/kongesque/line-cli?filter=v*&label=release)](https://github.com/kongesque/line-cli/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/kongesque/line-cli)](https://github.com/kongesque/line-cli/blob/main/go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[Documentation](https://kongesque.github.io/line-cli/) · [Install](#install-line-cli) · [Quick start](#quick-start-send-your-first-line-message) · [Commands](#line-messaging-commands) · [Automation](#automate-line-with-json-and-shell-scripts)

![LINE CLI: personal LINE messages, files, and automation from the terminal](banner.png)

The README on `main` follows development. For a released version, use the
README at its tag and `line COMMAND --help`. See the [changelog](CHANGELOG.md).

## Install LINE CLI

### macOS: Homebrew

```sh
brew install kongesque/tap/line-cli
```

### macOS and Linux: standalone installer

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

The installer detects your OS and architecture, verifies the release checksum,
and installs `line` into `~/.local/bin`. Reopen your terminal if prompted to
apply its `PATH` setup.
To use it in the current shell, run `export PATH="$HOME/.local/bin:$PATH"`.

**Linux desktop:** on Debian or Ubuntu, install credential storage before login:

```sh
sudo apt install libsecret-tools gnome-keyring
```

Run `line` from a desktop session with the Secret Service keyring running and
unlocked in the same D-Bus session. On a server or over SSH without a desktop
keyring, use the headless login below.

### Windows: PowerShell

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

The installer verifies the checksum, installs `line.exe` into
`%LOCALAPPDATA%\line-cli\bin`, and adds that folder to your user `PATH`.
Open a new PowerShell window afterwards so `line` is found. Windows needs no
additional keyring package.

You can also [download a release](https://github.com/kongesque/line-cli/releases/latest)
or [build from source](#build-and-contribute). Release binaries are unsigned and
not notarized.

If Windows reports "An Application Control policy has blocked this file", Smart
App Control is probably blocking `line.exe` because it is unsigned. It can't make
an exception for one app, and a copy you build yourself is also unsigned, so it
may be blocked too. The only way we know to run LINE CLI on that PC is to turn
Smart App Control off, which removes that protection for every app. If you're not
comfortable with that, don't install LINE CLI there. See
[Microsoft's Smart App Control FAQ](https://support.microsoft.com/en-us/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions).

Check your installation:

```sh
line version
```

## Quick start: send your first LINE message

> [!IMPORTANT]
> LINE sees LINE CLI as an extra Android device. Signing in may sign out another
> LINE login of the same type; your phone stays signed in. LINE CLI saves one
> account per operating-system user.
>
> **Upgrading from v0.8.0 or earlier?** Your saved session keeps working until
> LINE shuts down LINE for Chrome on 2027-01-26. Run `line logout`, then
> `line login`, to switch before then. See
> [LINE's notice](https://help.line.me/line/smartphone?contentId=200001456) and
> [issue #46](https://github.com/kongesque/line-cli/issues/46).

### 1. Sign in with LINE on your phone

```sh
line login
```

Scan the terminal QR code with LINE's scanner on your phone, approve the login,
and enter the displayed PIN if asked. Wait for **Session saved securely**.
QR login finishes only when LINE returns Letter Sealing keys. Otherwise, no
session is saved.

If your LINE account has an email address and password configured, you can use
this instead, including when QR login fails:

```sh
line login --email you@example.com
```

Enter your password at the private prompt and complete phone verification if
asked. Your password is never saved.

<details>
<summary>Linux server or SSH: log in without a desktop keyring</summary>

Use your regular Unix account and an interactive terminal (`ssh -t user@host`
when connecting remotely). Headless storage requires `/usr/bin/systemd-creds`
from systemd 256–259 and a working user credential broker.

```sh
line login --headless
```

For email/password login, use `line login --headless --email you@example.com`
instead. Accept **Host key; no TPM** when prompted: this storage does not protect
against a complete disk copy or provide TPM protection. Initial enrollment still
requires terminal interaction and phone approval.

Wait for **Session saved securely**, then run `line auth status --check`.
Continue with the commands below as the same Unix user, without `--headless`.

</details>

### 2. Browse your chats and send a message

```sh
line whoami     # Confirm your account
line chats      # List conversations
line messages   # Choose a chat and read recent messages
line send       # Choose a recipient and enter your message
```

The CLI prompts for missing details in an interactive terminal. Use Ctrl-C to
cancel, or pass a chat name directly as shown below.

A successful send prints `Sent to … · end-to-end encrypted` or
`Sent to … · transport encrypted (no E2EE)`.

## LINE messaging commands

| What you want to do | Command |
| --- | --- |
| Find friends | `line contacts --search "Alice"` |
| Read recent messages | `line messages "Alice" --limit 20` |
| Send a text message | `line send "Alice" --text "Hello!"` |
| Send a file | `line send "Alice" --file ./report.pdf` |
| Download photos, video, audio, or files | `line download` |
| See chats with unread messages | `line chats --unread` |
| Mark a chat as read | `line read "Alice"` |
| Accept or reject group invitations | `line invites` |
| Stream live events | `line watch` |
| Check your setup | `line doctor` |

Replace `Alice` with a full chat ID or a complete chat name that matches only
one chat (case-insensitive). In a terminal, a partial or shared name opens a
chooser; in scripts, use the full ID from `line chats --search "Alice" --show-ids`.
Reading never sends read receipts; only `line read` does.
Run `line help COMMAND` for options; the [documentation](https://kongesque.github.io/line-cli/guides/)
covers replies, reactions, pagination, and
[shell completion](https://kongesque.github.io/line-cli/reference/completion/).

## Automate LINE with JSON and shell scripts

Add `--json` for structured output on stdout; diagnostics go to stderr.
`--json` and `--stdin` disable prompts, so supply all required arguments.
Use full chat IDs in scripts because names can change.

```sh
line chats --search "Family" --json
line messages CHAT_ID --limit 20 --json
line send CHAT_ID --stdin --json < message.txt
line watch --json > events.ndjson
```

Get `CHAT_ID` from `line chats --json`. Watch output is NDJSON; consumers should
deduplicate by revision. See the [JSON reference](docs/JSON.md) for fields and errors.

Remote changes are attempted once. If a send or other action loses its response,
check LINE before repeating it. To let a script or agent read without changing
anything, put `--read-only` before the command or set `LINE_CLI_READ_ONLY=1`:

```sh
LINE_CLI_READ_ONLY=1 line messages CHAT_ID --json
```

Read-only mode refuses sends, read receipts, reactions, unsend, invitation
changes, contact blocking, login, logout, migration, and update installs before
contacting LINE.
See [read-only mode](https://kongesque.github.io/line-cli/guides/scripts/#read-only-mode).

## Letter Sealing encryption and session security

LINE CLI uses Letter Sealing, LINE's end-to-end encryption, for supported chats
and message types. HTTPS/TLS protects messages in transit, including when LINE
explicitly reports that Letter Sealing is unavailable. Letter Sealing also keeps
message content private from LINE's servers. Use `--require-e2ee` if you need
end-to-end encryption for every send.

See [sending and encryption](https://kongesque.github.io/line-cli/guides/send/) and
[session storage](https://kongesque.github.io/line-cli/guides/account/#storage-and-sign-out).

## Limitations

- Letter Sealing coverage depends on the chat and content type. If LINE
  explicitly reports no support, messages use HTTPS/TLS transport encryption. See
  [LINE's Encryption Report 2025](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/).
- History contains up to 100 messages per page. Use `--page --json` and its cursor
  for older available history; full history is not guaranteed. Reading never
  sends read receipts; use `line read`. Some older encrypted messages may be
  unavailable.
- File sending is limited to 20 MiB, and so are media downloads unless you raise
  the limit with `--max-size` (up to 1 GiB). `--file` preserves original bytes
  and appears as an ordinary file; `--image` sends a JPEG or still PNG inline,
  converted to JPEG. Native
  audio/video and sticker sends are unsupported. External media URL downloads
  enforce public-network SSRF and size limits without sending LINE credentials.
- LINE CLI uses LINE's unofficial client protocol (LEGY, or LINE for Chrome
  until 2027-01-26). Server changes can affect compatibility, and some protocol
  paths need broader live validation.

## Update LINE CLI

Stop running commands and watchers before upgrading; concurrent old and new
versions are unsupported.

```sh
line update --check   # Check the latest release without installing
line update           # Update where supported, or show upgrade instructions
```

Homebrew users should run `brew upgrade line-cli`. See the
[update guide](https://kongesque.github.io/line-cli/guides/update/) for supported installation
methods.

## Documentation and help

Read the [documentation](https://kongesque.github.io/line-cli/) or browse the
[documentation index](docs/README.md).
Report bugs and request features through [GitHub Issues](https://github.com/kongesque/line-cli/issues).
Include the output of `line doctor` (it contains no tokens, keys, IDs, names, or
messages), the command, and a redacted error. Omit passwords, tokens, QR login
values, and private messages.

## Build and contribute

Source builds require **Go 1.27.5**; macOS also needs Xcode Command Line Tools
and CGO. See [build from source](https://kongesque.github.io/line-cli/reference/build/) and
[contributing](CONTRIBUTING.md) for setup and development checks.

## License and provenance

LINE CLI is not affiliated with or endorsed by LINE. It is derived from
[beeper/line](https://github.com/beeper/line); shared protocol and crypto code
retain their upstream copyright and provenance. The Matrix connector and Beeper
deployment stack are not part of this project.

Distributed under the [MIT License](LICENSE).
