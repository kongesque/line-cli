# LINE CLI: command-line client for personal LINE accounts

English | [繁體中文（台灣）](docs/i18n/README.zh-TW.md) | [日本語](docs/i18n/README.ja.md) | [ภาษาไทย](docs/i18n/README.th.md)

[![CI](https://github.com/kongesque/line-cli/actions/workflows/cli.yml/badge.svg)](https://github.com/kongesque/line-cli/actions/workflows/cli.yml)
[![Release](https://img.shields.io/github/v/release/kongesque/line-cli?filter=v*&label=release)](https://github.com/kongesque/line-cli/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**LINE CLI** is an unofficial Go CLI for your personal LINE account. Read chats,
send messages and files, download attachments, and stream events from a terminal
or script on **macOS, Linux, and Windows**. You don't need a bot account or the
LINE Messaging API. [Read the documentation](https://kongesque.github.io/line-cli/).

![LINE CLI: personal LINE messages, files, and automation from the terminal](docs/assets/banner.png)

## Install LINE CLI

**macOS, with Homebrew**

```sh
brew install kongesque/tap/line-cli
```

**macOS or Linux, with the installer**

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

On a Linux desktop, `line` keeps its key in your desktop keyring. On Debian or
Ubuntu, run `sudo apt install libsecret-tools gnome-keyring` before you sign in.

**Windows, in PowerShell**

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

Open a new terminal and run `line version` to check the install. Release binaries
are unsigned. If Windows reports "An Application Control policy has blocked this
file", read [about Smart App Control](https://kongesque.github.io/line-cli/start/install/#windows)
before you change any security setting. Turning it off removes protection for
every app. The [install guide](https://kongesque.github.io/line-cli/start/install/)
also covers manual downloads, custom folders, and uninstalling.

## Quick start: send your first LINE message

> [!IMPORTANT]
> LINE sees LINE CLI as an extra Android device. Signing in may sign out another
> LINE login of the same type; your phone stays signed in.
>
> **Upgrading from v0.8.0 or earlier?** Your saved session stops working when
> LINE shuts down LINE for Chrome on 2027-01-26. Run `line logout`, then
> `line login`, to switch before then. See
> [LINE's notice](https://help.line.me/line/smartphone?contentId=200001456).

Sign in:

```sh
line login
```

Scan the QR code with LINE on your phone, approve the login, and enter the PIN if
asked. Wait for **Session saved securely**.

- **QR login fails?** Use [email and password](https://kongesque.github.io/line-cli/start/login-options/)
  with `line login --email you@example.com`. Your password is never saved.
- **On a server or over SSH?** See [headless sign-in](https://kongesque.github.io/line-cli/guides/linux-servers/).

Messages use Letter Sealing, LINE's end-to-end encryption, when LINE supports it
for the chat. When LINE reports that it doesn't, they are sent over HTTPS/TLS and
**LINE can read them**. Add `--require-e2ee` to block that.

Then look around and send a message:

```sh
line whoami     # Confirm your account
line chats      # List conversations
line messages   # Choose a chat and read recent messages
line send       # Choose a recipient and type your message
```

Each command asks for anything you leave out. Press Ctrl-C to cancel. If
something goes wrong, run `line doctor`.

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

Reading never sends a read receipt; only `line read` does. Run `line help COMMAND`
for options, or see the [guides](https://kongesque.github.io/line-cli/guides/) for
replies, reactions, older history, and more.

## Automate LINE with JSON and shell scripts

Add `--json` for structured output. It turns prompts off, so pass every argument,
and use chat IDs because names can change:

```sh
line chats --search "Family" --json
line --read-only messages CHAT_ID --json
```

`--read-only` blocks sends and other changes, which is useful for agents. Sends
are never retried: if one ends without a clear result, check LINE before
repeating it. See [scripting](https://kongesque.github.io/line-cli/guides/scripts/)
and the [JSON reference](docs/JSON.md).

## Encryption and limitations

- **Encryption:** the send receipt shows whether Letter Sealing was used. Missing
  keys and network errors stop a send instead of downgrading it. See
  [sending and encryption](https://kongesque.github.io/line-cli/guides/send/).
- **Your session:** one LINE account per operating-system user,
  [stored](https://kongesque.github.io/line-cli/guides/account/#storage-and-sign-out)
  in your system's credential storage or an encrypted file. `line logout` revokes it.
- **Compatibility:** LINE CLI uses LINE's unofficial client protocol, so a change
  by LINE can break it.
- **Not supported:** full history is not guaranteed, files you send are limited to
  20 MiB, and stickers and native audio or video can't be sent. See
  [all limitations](https://kongesque.github.io/line-cli/reference/limitations/).

## Update, help, and contributing

- **Update:** stop any running `line` commands and watchers, then run
  `line update`, or `brew upgrade line-cli` with Homebrew. See the
  [changelog](CHANGELOG.md).
- **Report a bug:** [open an issue](https://github.com/kongesque/line-cli/issues)
  with the output of `line doctor`. Leave out passwords, tokens, QR codes, and
  private messages. Report security problems [privately](SECURITY.md).
- **Contribute:** see [contributing](CONTRIBUTING.md) and
  [build from source](https://kongesque.github.io/line-cli/reference/build/).

## License and provenance

LINE CLI is not affiliated with or endorsed by LINE. It is derived from
[beeper/line](https://github.com/beeper/line); shared protocol and crypto code
retain their upstream copyright and provenance.

Distributed under the [MIT License](LICENSE).
