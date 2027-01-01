# LINE CLI guide

English | [繁體中文（台灣）](CLI.zh-TW.md) | [日本語](CLI.ja.md) | [ภาษาไทย](CLI.th.md)

Documentation on `main` follows development. For an installed release, use
`line version`, `line COMMAND --help`, and the guide at that release tag.
See the [changelog](../CHANGELOG.md) for upgrade notes.

[Get started](#get-started) · [Daily commands](#daily-commands) · [Update](#update) · [Scripting](#scripting) · [Account](#account-and-session) · [Linux servers](#linux-servers) · [Troubleshooting](#troubleshooting) · [Reference](#reference)

Use your personal LINE account from a terminal: read conversations, send
messages and files, download attachments, and follow new events. Commands walk
you through choices in a terminal, or return JSON for scripts.

> [!IMPORTANT]
> LINE sees LINE CLI as an extra Android device. Signing in may sign out another
> LINE login of the same type; your phone stays signed in.
>
> **Upgrading from v0.8.0 or earlier?** Your saved session keeps working until
> LINE shuts down LINE for Chrome on 2027-01-26. Run `line logout`, then
> `line login`, to switch before then. See [LEGY transport](#legy-transport).

## Get started

### Install

LINE CLI is a single executable for macOS, Linux, and Windows, on amd64 and
arm64. The installers below pick the right build for you.

#### macOS and Linux

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | sh
```

The installer picks the right release, verifies its checksum, puts `line` in
`~/.local/bin`, and adds it to `PATH` for common shells. Reopen your terminal if
it asks you to, or run `export PATH="$HOME/.local/bin:$PATH"` to use `line` in
the current shell.

On macOS you can use Homebrew instead:

```sh
brew install kongesque/tap/line-cli
```

#### Windows

Run this in PowerShell:

```powershell
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

It verifies the release checksum, installs `line.exe` in `%LOCALAPPDATA%\line-cli\bin` and adds that folder to
your user `PATH`. Reopen PowerShell if needed.

If Windows reports "An Application Control policy has blocked this file", Smart
App Control is probably blocking `line.exe` because it is unsigned. It can't make
an exception for one app, and a copy you build yourself is also unsigned, so it
may be blocked too. The only way we know to run LINE CLI on that PC is to turn
Smart App Control off, which removes that protection for every app. If you're not
comfortable with that, don't install LINE CLI there. See
[Microsoft's Smart App Control FAQ](https://support.microsoft.com/en-us/windows/security/threat-malware-protection/smart-app-control-frequently-asked-questions).

#### Check the install

```sh
line version
line help
```

Release binaries are not signed or notarized yet. You can inspect them on
[GitHub Releases](https://github.com/kongesque/line-cli/releases/latest).

#### Linux desktop keyring

On a Linux desktop, the CLI keeps its storage key in the desktop keyring. On
Debian or Ubuntu, install:

```sh
sudo apt install libsecret-tools gnome-keyring
```

The keyring must be running and unlocked in the same D-Bus session as `line`.
Servers and SSH hosts without one use `line login --headless`; see
[Linux servers](#linux-servers).

#### Install to another folder

Both installers read `LINE_CLI_INSTALL_DIR`:

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.sh | LINE_CLI_INSTALL_DIR="$HOME/bin" sh
```

```powershell
$env:LINE_CLI_INSTALL_DIR = "$HOME\Tools\line"
irm https://raw.githubusercontent.com/kongesque/line-cli/main/scripts/install-release.ps1 | iex
```

With a custom folder, the macOS and Linux installer leaves your shell profile
alone. If the folder isn't on `PATH` yet, it prints the `export PATH` line to
add yourself. The Windows installer adds the folder to your user `PATH` as
usual. `line update` keeps using the folder you chose.

#### Download a release yourself

Each [release](https://github.com/kongesque/line-cli/releases/latest) has one
archive per system, named `line-OS-ARCH.tar.gz` (OS is `darwin`, `linux`, or
`windows`; ARCH is `amd64` or `arm64`), and a `SHA256SUMS.txt` file. On Linux,
for example:

```sh
curl -fLO https://github.com/kongesque/line-cli/releases/latest/download/line-linux-amd64.tar.gz
curl -fLO https://github.com/kongesque/line-cli/releases/latest/download/SHA256SUMS.txt
grep ' line-linux-amd64.tar.gz$' SHA256SUMS.txt | sha256sum -c   # macOS: shasum -a 256 -c
tar -xzf line-linux-amd64.tar.gz
```

Move `line` into a folder on your `PATH`. On Windows, compare
`Get-FileHash line-windows-amd64.tar.gz` with the matching line in
`SHA256SUMS.txt`, then extract `line.exe` with `tar -xzf`. If macOS blocks a
copy downloaded in a browser, download it with `curl` as above, or use the
installer or Homebrew.

The checksum detects a damaged download. It does not prove who built the file.

A copy installed this way has no `.line-cli-install` receipt, so `line update`
shows the release page instead of replacing it. Run the installer to switch to
self-update.

#### Uninstall

Sign out first, while `line` is still installed. This revokes this device's
session and deletes your saved credentials:

```sh
line logout
```

Then remove the executable the way you installed it:

| Installed with | Remove it with |
| --- | --- |
| Homebrew | `brew uninstall line-cli` |
| Installer on macOS or Linux | `rm ~/.local/bin/line ~/.local/bin/.line-cli-install` |
| Installer on Windows | `Remove-Item -Recurse "$env:LOCALAPPDATA\line-cli"` |

On Windows, also remove `%LOCALAPPDATA%\line-cli\bin` from your user `PATH`
(search for "Edit environment variables for your account"). On macOS and Linux,
the installer may have added an `export PATH` line under
`# Added by the LINE CLI installer` in your shell profile; delete both lines if
nothing else uses `~/.local/bin`.

Logout keeps a small `line-cli` folder with lock files: `~/.config/line-cli` on
Linux and `~/Library/Caches/line-cli` on macOS. Delete it once you no longer use
LINE CLI.

<a id="sign-in-and-send-your-first-message"></a>

### Sign in

Sign in once with a QR code or your email address, and approve it on your phone.
The session is saved for later commands.

Run the login command for your setup:

| Setup | Command |
| --- | --- |
| macOS, Windows, or Linux with an unlocked desktop keyring | `line login` |
| Linux server or SSH without a desktop keyring | `line login --headless` |

1. Scan the QR code with LINE on your phone and approve the login.
2. If a PIN appears, enter it on your phone, including any leading zeros.
3. Wait for **Session saved securely**.

QR login needs usable Letter Sealing keys. For headless
requirements, see [Linux servers](#linux-servers).

To sign in with an email address and password instead, see
[Login options](#login-options). Passwords are typed at a private prompt and
never saved. There is no password flag or password environment variable.

#### Send your first message

Confirm your account, then pick a conversation:

```sh
line whoami
line chats
line messages
line send
```

`line send` asks you to choose a recipient. Type your message and press Enter.

<a id="login-options-and-qr-help"></a>

### Login options

QR login is the default. Use these options to sign in another way or to replace a
saved session.

| Command | Use it to |
| --- | --- |
| `line login --qr` | Choose QR login explicitly (it is the default). |
| `line login --email ADDRESS` | Sign in with the email address and password set on your LINE account, with phone verification. |
| `line login --email ADDRESS --require-pin` | Always use phone verification instead of sending this device's saved certificate. |
| `line login --headless --email ADDRESS` | Use email login with headless storage on Linux. |
| `line login --qr-url` | Print the one-time QR value for a trusted local QR tool. |
| `line login --force` | Skip the question before replacing a saved session. |
| `line login --transport chrome` | Sign in as LINE for Chrome instead of through LEGY, until 2027-01-26. See [LEGY transport](#legy-transport). |

`--email` can't be combined with `--qr` or `--qr-url`, and `--require-pin` needs
`--email`. Both QR modes need an interactive terminal for input, but stdout can
be redirected. Progress, QR codes, PINs, and warnings go to stderr; the final
success message goes to stdout.

#### QR login problems

- **QR code too wide.** The CLI reports the width it needs and suggests
  `--qr-url`; it never crops the code. `NO_COLOR` turns off explicit colors.
- **Keeping the QR value private.** Use `--qr-url` only with a trusted local
  tool. Don't share, upload, or save the value; it stays in your scrollback. QR
  images are never saved. Unset `QRCODE_DEBUG`, which can make the QR encoder
  write data.
- **QR code expired.** Once LINE confirms the code expired, the CLI can show a
  new one, up to three per login. Network errors and PIN timeouts are not
  retried. The countdown is approximate; plain terminals and redirected stderr
  show only state changes.
- **Certificate errors.** A rejected saved QR certificate doesn't fall back to a
  PIN, and an unknown certificate error also stops the login. Try email login if
  your account has one. The `Diagnostic: verifyCertificate` line contains only
  numeric codes: no QR value, PIN, certificate, token, or raw server response.
- **No Letter Sealing keys.** If LINE approves the login but returns no usable
  keys, the CLI saves no session and does not treat the account as non-E2EE.
  LINE may already have signed out another secondary-device session (with
  `--transport chrome`, your previous Chrome-style session), and trying again
  can do so again. Try email login if your account has one. The
  `Diagnostic: qrCodeLoginV2 metadata` line contains only fixed field states and
  a count: no key, token, or raw server response. If LINE returns keys that the
  CLI can't use, a `Diagnostic: login keychain` line gives a fixed reason and,
  when one key is at fault, its position in the list. You can paste it into a
  GitHub issue.

#### Signing in again with email

Email login saves LINE's certificate for this device. The next
`line login --email` with the same address sends it, so LINE may skip phone
verification.

When that happens, LINE sends no new Letter Sealing keys. The CLI keeps your
saved keys only if they still match your account's current key on LINE;
otherwise it saves nothing and suggests `--require-pin`. If LINE still asks for
verification, you get the usual PIN.

The certificate is never sent after a QR login, a logout, or for a different
address, and `--require-pin` never sends it. A login that fails with the
certificate is not repeated without it.

#### LEGY transport

LINE ends LINE for Chrome on 2027-01-26. `line login` signs in through LEGY,
LINE's native endpoint, as a secondary Android device. `--transport chrome`
signs in as LINE for Chrome instead, as a fallback until that date; a later
release removes it. `LINE_CLI_TRANSPORT` (`legy` or `chrome`) sets the default
for `line login`, and `--transport` overrides the variable.

- **Sign in again.** A session keeps the transport it signed in with, so a
  session from LINE for Chrome keeps using it until it expires or you sign in
  again. Run `line login` to move to LEGY. The saved certificate and Letter
  Sealing keys are not reused across transports.
- **Which sessions are replaced.** A LEGY sign-in doesn't use the Chrome-style
  session, so it leaves LINE for Chrome signed in. It may sign out another LINE
  session that runs as a secondary Android device.
- **Commands.** Commands work the same on both transports, with one known
  difference: LEGY has no lookup for official and business account profiles.
  If LINE leaves such an account out of your contacts, it is shown without a
  name, and `line contacts --mid` reports it as unavailable. `line watch`
  long-polls LEGY instead of using the Chrome event stream. `line doctor`
  reports the transport, and on LEGY the LINE app version, under `session`.
  LEGY responses carry no `Date` header, so `line doctor` skips the clock
  check, and it doesn't show the LINE for Chrome shutdown notice for LEGY
  sessions.
- **App version.** LEGY sessions identify as LINE for Android 26.6.2. If LINE
  stops accepting that version before a line-cli update, set
  `LINE_CLI_LEGY_APP_VERSION` to a current version such as `26.7.1` for every
  command. A value that isn't `MAJOR.MINOR.PATCH` stops the command before it
  contacts LINE, on either transport. LINE for Chrome sessions ignore a valid
  value.
- **Keys.** On LEGY, Letter Sealing keys are stored in the session as raw key
  pairs and handled in Go, without the LINE for Chrome crypto runtime.

<a id="saved-sessions-and-cancellation"></a>

### Timeouts and cancellation

Set a deadline for a command, stop one safely, and see what happens to a change
or a login you interrupt.

#### Timeouts

These commands accept `--timeout DURATION`:

| Commands | Default |
| --- | --- |
| `download` | `2m` |
| `doctor` | `30s` |
| `logout` | `15s` |
| `whoami`, `contacts`, `chats`, `members`, `invites`, `messages`, `send`, `read`, `react`, `unsend` | `0` (no deadline) |

```sh
line send "Alice" --text "Hello" --timeout 30s
```

The deadline starts after options are parsed. It covers prompts and stdin, name
and message lookup, sign-in recovery, key preparation, and transfers.
`--timeout 0` turns it off; individual HTTP timeouts still apply. A missed
deadline normally exits 1.

#### Ctrl-C and signals

Ctrl-C cancels prompts, QR polling, and ordinary requests. SIGINT exits 130 and
SIGTERM exits 143. Password echo is restored before the CLI exits. Legacy email
sign-in requests keep their own HTTP timeouts. Local encryption and file writes
finish their current step before the CLI checks for cancellation.

A change you interrupt may already have reached LINE. Check LINE before running
it again; the CLI never replays it. Confirmed receipts, and the IDs of non-E2EE
file messages already created, are kept even if a later upload or the output
fails. Success output can therefore appear together with a signal exit code.

#### Replacing a saved session

Login checks local storage before contacting LINE, and asks before replacing a
saved session that still works. Answer **no** to keep it. `--force` skips only
this question; storage checks, headless consent, session contention, and
protocol errors still apply.

If you cancel before the new session is saved, your old local session stays.
LINE may already have signed out another secondary-device session (with
`--transport chrome`, the old Chrome-style session), though, and login is not
retried automatically. If saving ends with an uncertain result, run
`line auth status --check`. Don't restore an old copy or simply log in again. A
save that completed is still reported if a signal arrives afterwards.

## Daily commands

<a id="let-the-cli-guide-you"></a>

### Interactive mode

In a terminal, you can leave out the chat or message and pick it from a list.

```sh
line messages
line send
line download
line read
line invites
line react
line unsend
```

Pick an item by number, or type part of a name to search. `n` and `p` move
between pages, `q` cancels, and Ctrl-C stops. `--json`, `--error-format=json`,
and `--stdin` turn prompts off, so pass every required argument with them.

<a id="find-chats-and-people"></a>

### Chats and contacts

Find a conversation or a person, and get the ID that scripts need.

```sh
line chats
line chats --search "Family"
line chats --unread
line chats --all --limit 50
line chats --show-ids
line contacts
line contacts --search "Alice"
```

`chats` lists your conversations and `contacts` lists your friends. Both show 20
results; `--limit N` changes that and `--limit 0` shows everything. JSON output
includes every match unless you set `--limit`. `chats --all` adds inactive
conversations.

`chats --unread` keeps chats whose unread count, as LINE reports it, is above
zero. It works with `--search`, `--limit`, `--all`, `--show-ids`, `--json`, and
`--details`. Chats where LINE leaves out the count are skipped, because a
missing count doesn't prove there are unread messages. Listing unread chats
never marks anything as read; [`line read`](#mark-as-read) does that.

#### Naming a chat

Wherever a command takes `CHAT`, you can use a full contact, room, or group ID,
or a name that matches exactly one chat (not case-sensitive). Quote names that
contain spaces.

In a terminal, a name that matches no chat exactly, or several, opens a chooser
of chats and contacts whose names contain it. Nothing is sent or changed until
you pick one. Without a terminal (scripts, `--json`, `--stdin`), the command
fails instead and lists up to five similar names with their full IDs. A partial
or similar name is never used for a send or other change unless you chose it.
Scripts should use IDs, because names can change.

#### Look up other people

To look up someone who isn't in your friend list, use their full user MID, their
public LINE ID (`--userid`), or their international phone number (`--phone`):

```sh
line contacts --mid USER_MID
line contacts --mid FIRST_USER_MID --mid SECOND_USER_MID --json
line contacts --userid @alice --json
line contacts --phone "+81 9012345678" --json
line contacts --blocked --show-ids
line contacts block USER_MID
line contacts unblock USER_MID --json
```

- **`--mid`:** repeat it for each person. Only those IDs are looked up, in the
  order given, with exact duplicates removed, and every requested ID is shown.
  Use a full user MID, not a group or room ID, display name, or public LINE ID.
  Accepted forms are legacy `u` plus 32 lowercase hex digits, and current `u` or
  `U` plus 43 base64url characters.
- **`--userid`:** an optional leading `@` is removed and the ID is lowercased.
- **`--phone`:** takes an international number starting with `+`, such as
  `+819012345678` or `"+81 9012345678"`.
- None of these add anyone as a friend. If LINE finds no matching user,
  `--userid` and `--phone` exit 1 (`not_found` with `--error-format=json`).
- **`--blocked`:** lists blocked contacts and blocked recommendations, with
  names where available. It works in `--read-only` mode.
- **`contacts block` and `contacts unblock`:** take a full user MID (never your
  own account or a group or room ID). Each reserves a saved request sequence, is
  attempted once, and is refused in `--read-only` mode.

`--mid`, `--userid`, `--phone`, and `--blocked` can't be combined with each
other, `--search`, or `--limit`. For script output, see
[Contact lookup JSON](#contact-lookup-json).

#### How names are shown

Every MID is shown with its name. Your custom contact name wins over the
profile name. `(unavailable)` means LINE didn't return that profile;
`(name unavailable)` means LINE returned a profile without a usable name.
Neither tells you whether the account was deleted.

Legacy multi-person rooms (IDs starting with `r`) appear in `chats`; a room
without a name gets one built from its members. If LINE's regular contact lookup
leaves out an official or business account, `chats`, `contacts`,
`messages --details --resolve-names`, and `watch` look up its name from the
account's profile instead.

### Read messages

Show a chat's recent messages in the terminal, or as JSON.

```sh
line messages "Alice"
line messages "Alice" --limit 50
line messages "Alice" --show-ids
line messages CHAT_ID --json
```

`messages` shows the 20 most recent messages; `--limit` takes 1–100. Normal
output lists the oldest first, and plain `--json` keeps LINE's order.
`--show-ids` adds the IDs you need for replies, reactions, downloads, and
unsend.

Reading never sends read receipts and never saves message text locally. Use
[`line read`](#mark-as-read) to mark a chat as read. Some older encrypted
messages can't be read if LINE no longer provides their device keys.

Notes and Albums (content type 16 and plaintext `POSTNOTIFICATION` wrappers)
show as `[Note: <first line>]`, followed by the remaining lines and an
allowlisted LINE link, or as `[Album: <title>]` with a link. This applies to
`messages` and readable `watch` output.

#### Check message IDs without decrypting

To see which message IDs LINE returned, without message content or key lookups:

```sh
line --error-format=json messages "Chat name" --diagnostics --json --limit 50
```

`--diagnostics` needs `--json` and can't be combined with `--details`,
`--resolve-names`, `--page`, or `--cursor`. A missing ID only means it wasn't in
this response. See the [diagnostic fields](JSON.md#history-diagnostics).

<a id="history-pagination-json"></a>

### Older history (JSON)

```sh
line messages CHAT_ID --page --json --limit 50
line messages CHAT_ID --page --json --limit 50 --cursor 'NEXT_CURSOR'
```

`--page` needs `--json`, and `--cursor` needs both. Each call returns one page
with `schema_version: 1`, `chat_id`, `order: "newest_first"`, `messages`,
`exhausted`, `stop_reason`, and, unless the history is exhausted, `next_cursor`.
Message IDs are strings, and each page is sorted by numeric ID, newest first.

Pass `next_cursor` back unchanged, for the same chat. It records the exact
delivered time and message ID, never the created time. An invalid cursor, or one
from another chat, fails before any history is fetched. Chat names are resolved
first.

| `stop_reason` | Meaning |
| --- | --- |
| `count_limit` | The requested number of messages was returned. |
| `page_limit` | The page is shorter but not empty. |
| `end_of_available_history` | No messages remain after the cursor's own message is removed. Only this sets `exhausted: true` and leaves out `next_cursor`. |

A short page isn't the end. Asking for 100 can return 99, because the cursor's
own message takes one slot, and a cursor can lead to an empty page. You can only
read history that LINE still offers this client; neither full history nor a
fixed retention period is guaranteed.

Missing delivered times, malformed pages, and pages that don't move forward fail
with an error. `--timeout` covers fetching and decoding; a timeout or
cancellation is an error, never reported as the end. If some messages can't be
decrypted, the page and cursor are still returned with a nonzero exit, so check
each message's status before you continue. Without `--page`, `--json` still
returns a plain array.

<a id="detailed-content-and-chat-json"></a>

### Detailed JSON

```sh
line chats --details --json
line messages CHAT_ID --details --json --resolve-names
line messages CHAT_ID --details --page --json --limit 50
```

`--details` needs `--json`. It returns a `schema_version: 1` envelope with
decoded content and explicit unknown values. Add `--resolve-names` to look up
sender names. The plain JSON and `watch` formats don't change. If some messages
can't be decrypted, results are still written and the exit code is nonzero. See
the [detailed JSON reference](JSON.md#detailed-content) for fields, statuses,
and limits.

<a id="list-group-members-and-mention-someone"></a>

### Members and mentions

List who is in a group, and mention people in a message.

```sh
line members "Family group" --json
line members "Family group" --timeout 30s
line send "Family group" --text '😀 @Alex' --mentions '[{"start":3,"end":8,"mid":"USER_MID"}]'
line send "Family group" --text '@All hello' --mentions '[{"start":0,"end":4,"all":true}]'
```

`members` lists a group's current `members` and `invitees` separately, sorted by
MID. Use a MID from it wherever a command asks for `USER_MID`. It supports
`--timeout` and `--error-format=json`, and it never negotiates or registers
encryption keys or sends read receipts.

Direct chats aren't supported. Legacy multi-person rooms (`r...`) are, and
always report `invitees: []` with `invitees_complete: true`.

#### Member JSON

Each entry has `mid`, the display `name` (`null` if unavailable), `name_status`
(`resolved` or `unavailable`), and `self`. The `schema_version: 1` envelope also
has `chat`, `members_complete`, and `invitees_complete`.

- A list that is present and empty is complete; an omitted or `null` list is
  incomplete.
- Completeness describes the membership response, not profile availability or
  later changes.
- A failed profile lookup leaves the name unavailable but keeps the member.
- `self` is marked only if LINE returns you, and no member is ever invented.

#### Mentions

`--mentions` takes a JSON array of up to 100 spans:

- `start` is inclusive and `end` exclusive, counted in UTF-16 code units of the
  exact text. `😀` counts as two units.
- Each span needs either a full user `mid` or `"all": true`. Mention-all needs a
  group or room.
- Spans can't overlap or split a surrogate pair.
- Typing `@name` in the text doesn't create a mention.
- Mentions work with `--text`, `--stdin`, and `--reply-to`, but not with
  `--file`, `--image`, or a prompted message.

Invalid mentions are rejected before the session is opened. The usual
single-attempt and encryption rules apply. Mention data stays outside the
encrypted text, as in LINE for Chrome.

In a script, keep the offsets aligned with the unmodified stdin text:

```sh
printf '%s' '😀 @Alex' | line send "Family group" --stdin --reply-to MESSAGE_ID --mentions '[{"start":3,"end":8,"mid":"USER_MID"}]' --json
```

<a id="accept-or-reject-group-invitations"></a>

### Group invitations

```sh
line invites
line invites --json
line invites accept GROUP_ID
line invites reject GROUP_ID --json
```

`line invites` lists pending group invitations with each group's name and full
ID. In a terminal, it then lets you accept, reject, or skip each one.

`accept` and `reject` take a full group ID. Invited groups aren't chats yet, so
names don't work. The CLI first checks that the ID is in your current pending
list; if it isn't, it stops with `invalid_arguments` and sends nothing.

Accepting joins the group. It never registers or fetches an encryption key and
never sends a read receipt; your first `line send` there may register a group
key, as usual. Each change uses a saved request sequence and is attempted once.
If the outcome is unknown, run `line invites` to check before trying again.
`--read-only` blocks `accept` and `reject` but still lists invitations.

LINE doesn't say who invited you in any request the CLI makes, so the inviter
isn't shown. If group names can't be loaded, invitations are still listed with
`name: null` and `name_status: "unavailable"`.

### Send messages and files

Send text, a file, or an image to a person or a group.

```sh
line send "Alice" --text "Hello!"
line send "Alice" --stdin < message.txt
line send "Alice" --text "Sounds good" --reply-to MESSAGE_ID
line send "Family group" --file ./report.pdf
line send "Family group" --file ./report.pdf --reply-to MESSAGE_ID
```

Use exactly one of these:

| Option | Sends | Limit |
| --- | --- | --- |
| `--text` | A text message. | 1 to 10,000 UTF-16 code units. |
| `--stdin` | Text read from standard input. | 1 to 10,000 UTF-16 code units. |
| `--file` | Any file. Images, video, and audio arrive as ordinary files with their original bytes. | 20 MiB. |
| `--image` | A native still image (JPEG or PNG). See [Native images](#native-images). | 20 MiB. |

#### Encryption

Sends use Letter Sealing whenever LINE supports it for the chat. When LINE
explicitly reports no E2EE support, the CLI sends over HTTPS/TLS without asking:
the transfer is encrypted, but LINE can read the content. Scripts, `--json`,
`--error-format=json`, and `--stdin` behave the same way and never prompt.

To send only with Letter Sealing:

```sh
line send CHAT_ID --file ./report.pdf --require-e2ee --json
```

If E2EE isn't available, this stops with `encryption_required` before anything
is sent.

Support for files is checked separately from text. Missing or invalid
capabilities, missing keys, incomplete membership, and transport errors never
lead to a send without Letter Sealing. A group key can be registered only during
a send you run, with a complete list of current members.
[LINE's Encryption Report 2025](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/)
explains TLS, Letter Sealing, and media E2EE in the official clients; how this
CLI's media works with them still needs separate validation.

#### Receipts

The terminal receipt says `end-to-end encrypted` or
`transport encrypted (no E2EE)`. `--json` reports the message ID, chat ID,
encryption status, group-key registration, and request sequence. In JSON,
`encrypted: false` means no Letter Sealing; HTTPS/TLS still protected the
transfer.

> [!CAUTION]
> Each send, upload, or other remote change is attempted once. A non-E2EE file
> message can be created before its upload fails; structured errors keep its
> confirmed ID. If the outcome is unknown, check LINE before trying again.

#### Native images

`--image` sends a picture that appears inline in the chat:

```sh
line send CHAT_ID --image ./screenshot.png --json
```

In a chat where LINE reports support for encrypted images, the image is sent
with Letter Sealing. The same encrypted JPEG is uploaded twice, as the full
image and as its preview, because encrypting a separate, smaller preview would
reuse the image's encryption stream. The upload is therefore twice the size of
the JPEG. If no Letter Sealing key is available in such a chat, the send stops
with `encryption_required` instead of using HTTPS/TLS.

When LINE explicitly supports only non-E2EE images in the chat, HTTPS/TLS
protects the transfer, but LINE can read the image. Add `--require-e2ee` to
block that.

`--image` accepts real JPEG or still PNG data up to 20 MiB, 40 million decoded
pixels, and 16384 pixels per side. Before the session is opened, the CLI applies
the EXIF orientation, removes metadata, fills transparency with white, and
converts the image to JPEG at quality 60, keeping the aspect ratio within
1280×1280 total pixels.

GIF, animated PNG, BMP, WebP, native audio and video, and image replies are not
supported. Images can't be combined with text, stdin, files, or mentions.
Encrypted images have been verified live in one 1:1 chat and one group, where
they appeared inline on the recipients' phones; see the
[protocol evidence](protocol/endpoints/image-send.md).

<a id="download-or-change-a-message"></a>

### Download, react, unsend

Save an attachment, react to a message, or take back one you sent.

Find a message ID with `line messages CHAT --show-ids` or `--json`:

```sh
line download "Alice" --message MESSAGE_ID --output ./received.pdf
line download "Alice" --message IMAGE_MESSAGE_ID --output ./photo.jpg
line download "Weekend Trip" --message ALBUM_MESSAGE_ID --preview 2 --output ./thumb-2.jpg
line download "Work" --message FILE_MESSAGE_ID --output ./video.mp4 --max-size 200MiB --timeout 10m
line react "Alice" --message MESSAGE_ID --reaction love
line react "Alice" --message MESSAGE_ID --remove
line unsend "Alice" --message MY_MESSAGE_ID
```

Reactions are `like`, `love`, `laugh`, `surprise`, `sad`, and `angry`. You can
unsend only your own messages, within LINE's rules.

#### How the message is found

Downloads, reactions, unsend, and `send --reply-to` search only the chat you
name, up to 10 pages of 100 messages or 30 seconds, including sign-in recovery.
A shorter `--timeout` wins. The message must belong to that chat, and unsend
also checks that it's yours. A reply must find its target before any upload,
group-key registration, or send. This is not a global ID search.

| Result | Meaning |
| --- | --- |
| `message_not_found` | An older page came back empty. |
| `lookup_incomplete` | The 10-page limit was reached. |
| `deadline_exceeded` | The time limit was reached. |

None of these prove the message never existed. Interactive choosers show only
the latest 100 messages; give an older message ID directly to search further.
`messages --page` can reach further back than this lookup.

#### Downloads

`download` saves image, video, audio, file, and same-chat Album preview
messages up to 20 MiB, or up to the limit you set with `--max-size`. Its default
deadline is two minutes (`--timeout` changes it). The bytes are saved unchanged,
so a different output extension doesn't convert the format. Downloads verify
encrypted data before saving, never overwrite an existing file, and never let
the message choose the output path. Reading or downloading never registers a
group encryption key.

For a larger file, add `--max-size SIZE` to `--output PATH`. `SIZE` is a whole
number with an optional unit, such as `100MiB`, `500MB`, or `1GiB`, which is the
most you can ask for. Raise `--timeout` too if the file may take longer than two
minutes. The file is written to temporary files next to `PATH`, not held in
memory, and `PATH` appears only once the download is complete and verified. An
encrypted file needs free space for about twice its size while it is decrypted.
`--output -` and Album previews stay limited to 20 MiB.

A file over the limit fails with `attachment_too_large`. The message gives the
limit and, when LINE reports it, the file's size.

For Album posts with preview thumbnails, `--preview N` picks the thumbnail
(1-based, default `1`). Interactive `line download` marks multi-preview Albums
with `(N previews)` and asks which one. Notes, Albums shared from another chat,
and Albums without downloadable previews fail with `unsupported_content`;
`--preview` on any other attachment fails with `invalid_arguments`.

Non-encrypted messages that point to external media through a `DOWNLOAD_URL`
(such as official-account or CDN media) are downloaded from a separate, locked
down connection. It:

- blocks loopback, private, link-local, CGNAT, documentation, reserved, and
  NAT64-mapped private addresses;
- rejects non-standard ports, user info, and URL fragments;
- follows at most 3 redirects and enforces the same size limit;
- never sends LINE sign-in headers to external hosts.

Encrypted messages with a `DOWNLOAD_URL` are rejected, never downloaded without
encryption.

#### Album previews in scripts

To find downloadable Album previews, check `content.post.preview_count > 0` in
`messages --details --json`. This covers native type `16` and plaintext type-0
wrappers:

```sh
line --error-format=json messages CHAT_ID --details --json --limit 100 |
  jq -c '.messages[] | select(.content.post.type == "album" and .content.post.preview_count > 0) |
         {chat_id, message_id: .id, title: .content.post.title, preview_count: .content.post.preview_count}'

line --error-format=json download CHAT_ID --message ALBUM_MESSAGE_ID \
  --preview 1 --output ./thumb-1.jpg --json
```

#### Send a download to another program

Use an explicit chat and message ID:

```sh
# In Bash or another shell that supports pipefail:
set -o pipefail
line download CHAT_ID --message MESSAGE_ID --output - | consumer
```

Replace `consumer` with your program. Stdout then carries only the attachment
bytes; diagnostics go to stderr. Prompts and `--json` aren't available, and the
CLI won't write binary data to a terminal. Use `--output ./-` for a file
actually named `-`.

Encrypted media is verified before the first byte is written, so a download or
verification failure produces no output. A broken pipe or cancellation after
output starts can leave partial data, so check the exit status and use
`pipefail`. To save a file, prefer `--output PATH`: shell redirection with `>`
can empty an existing file before the CLI runs.

<a id="mark-a-chat-as-read"></a>

### Mark as read

Let the other people in a chat know that you have read it.

Reading, watching, and downloading never mark messages as read. To send a read
receipt, run `line read`. Others in the chat will see **Read**:

```sh
line read "Alice"
line read CHAT_ID --message MESSAGE_ID --json
```

Without `--message`, the chat is marked read up to the newest message from
someone else among the latest 50. If there is none, nothing is sent and the
command fails with `message_not_found`. With `--message`, the message must be in
that chat (found the same way as for reactions) and from someone else; you can't
mark your own messages.

Run `line read` in a terminal without a chat to pick one. Chats with unread
messages are listed first, and you confirm before anything is sent.

Like other remote changes, the receipt uses a saved request sequence and is
attempted once. If the outcome is unknown, check LINE before running it again.
`--read-only` blocks it. The JSON result has `action: "read"`, `chat_id`,
`message_id`, and `request_sequence`.

<a id="watch-new-events"></a>

### Watch events

Follow new messages and other LINE events as they arrive.

```sh
line watch
line watch --timeout 30s
line watch --limit 10
line watch --from-now
line watch --json | your-program
```

In a terminal, `watch` prints one line per message with the time, chat, sender,
and text or attachment type:

```text
14:05  Alice: See you at 7 ↵ bring snacks
14:06  Family · Bob: Running late
14:07  You → Alice: On my way
```

Names are looked up once per chat or person and cached; if a lookup fails, the
ID is shown. Other events are hidden unless you add `--verbose`. A hidden event
still moves the saved position forward but doesn't count toward `--limit`.

When stdout isn't a terminal (a pipe or file), or with `--json`, `watch` writes
one JSON event per line to stdout, in the same format as earlier releases.
Status messages go to stderr. Scripts that run `watch` in a terminal should pass
`--json`.

The first run starts at LINE's current position. Later runs continue from a
saved checkpoint; `--from-now` discards it and starts with new events.

| Event | Meaning |
| --- | --- |
| `message` | A message was sent or received. |
| `operation` | Another LINE notification. |
| `resync_required` | LINE reported a gap; refresh chats and messages. |

Use `revision` to remove duplicates: if the process stops between writing an
event and saving its checkpoint, that event can appear again. Only one watcher
can run at a time.

<a id="updating-line-cli"></a>

## Update

Check for a new release and install it.

```sh
line update --check
line update
line update --check --json
```

`update` shows the installed version, the latest stable GitHub release, how
LINE CLI was installed, and which executable it found. It works without signing
in. `--check` only checks and tells you the next step; it never installs
anything or takes session locks. Other commands never check for updates.

| Installed with | What `line update` does |
| --- | --- |
| Official installer on macOS or Linux | Downloads, verifies, and replaces the executable when a newer stable release exists. |
| Homebrew | Prints `brew upgrade line-cli`; Homebrew keeps managing the executable. |
| Official installer on Windows | Prints a PowerShell installer command to run after this command exits. |
| Source build | Points to the release tag and the build instructions. |
| Anything else | Shows the release page and asks you to upgrade the way you installed. |

#### When self-update works

The executable is replaced only for an official release build that has the
`.line-cli-install` receipt next to it, which the official installers write. A
copied binary, an older install without the receipt, or a source build is left
alone; upgrade it the way you installed it. Running the official installer again
also writes the receipt. Custom install folders work. On Windows, the printed
command sets `LINE_CLI_INSTALL_DIR` to the detected folder, so a custom location
is kept.

#### Before you update

Stop running commands and watchers, including any service that restarts a
watcher. The replacement takes the watcher and session locks without reading
credentials, and won't proceed if either lock is busy. Don't run an installer at
the same time.

#### How the update is installed

The updater downloads assets from the release tag it checked, verifies the
archive against that release's SHA-256 checksums, and stages the new executable
in the same folder before swapping it in with an atomic rename. If a download,
checksum, or extraction fails, the installed executable is untouched. Downloads
and extraction are size-limited. It never uses sudo, retries an install,
downgrades a newer version, or guesses the order of development or prerelease
builds.

#### JSON output

`--json` writes one result to stdout, with diagnostics on stderr, and installs
exactly as the normal output would. Use **both `--check` and `--json`** for a
check that changes nothing. Fields include `current_version`, `latest_version`,
`status`, `installation`, `executable`, `can_self_update`, `release_url`, and
optional `instructions` and `upgrade_command`.

| `status` | Meaning |
| --- | --- |
| `update_available`, `up_to_date`, `ahead`, `unknown_version` | Result of a check. |
| `updated` | Installed. `latest_version` is now the installed version. |
| `updated_unconfirmed` | Replaced, but the folder couldn't be synced to disk. Run `line version` before trying again. |
| `failed` | The install didn't happen. |

`current_version` is always the version that started the command.
`can_self_update` says whether self-update is supported, not whether a newer
version exists.

Successful checks and printed instructions exit 0, even when an update is
available. Failed checks or installs exit nonzero. If the first check fails, no
JSON is written; after a failed install, the result is written before the error
exit. Cancellation uses the usual signal exit codes.

<a id="use-from-scripts"></a>

## Scripting

Use JSON output, structured errors, and read-only mode to run LINE CLI from
scripts and agents.

### JSON output and exit codes

```sh
line whoami --json
line contacts --json
line contacts --mid USER_MID --json
line chats --search "Family" --json
line messages CHAT_ID --json
line send CHAT_ID --stdin --json < message.txt
```

- Use full chat IDs, and keep message IDs as strings.
- `--json`, `--error-format=json`, and `--stdin` turn prompts off, so pass every
  required argument.
- JSON and help go to stdout; diagnostics go to stderr.
- Empty result lists are `[]`.

| Exit code | Meaning |
| --- | --- |
| `0` | Success, or help was shown. |
| `1` | A CLI or network error. |
| `65`–`78` | A storage error; see [storage exit codes](#storage-exit-codes). |
| `130`, `143` | Stopped by SIGINT or SIGTERM. |

| Command | Useful JSON fields |
| --- | --- |
| `whoami` | Profile and account ID. |
| `contacts` | Friend names and IDs. |
| `contacts --mid MID` | One record per unique requested MID, with a lookup status. |
| `contacts --userid HANDLE`, `contacts --phone +CCNUMBER` | One resolved contact lookup object (exits 1 with `not_found` when unmatched). |
| `contacts --blocked` | Array of blocked contacts and blocked recommendations. |
| `contacts block`, `contacts unblock` | Action (`block_contact` or `unblock_contact`), `chat_id`, and `request_sequence`. |
| `chats` | ID, type, unread count, and optional activity time. |
| `messages` | ID, sender, time, content, encryption, and status. |
| `send` | Message ID, chat ID, encryption, group-key registration, and sequence. |
| `download` | Output path, byte count, and message ID. |
| `read`, `react`, `unsend` | Action, chat ID, message ID, and sequence. |
| `invites` | `schema_version: 1` and `invitations` (`chat_id`, nullable `name`, `name_status`). |
| `invites accept`, `invites reject` | Action (`accept_invitation` or `reject_invitation`), chat ID, and sequence. |
| `watch` | One JSON event per line. |
| `update` | Installed/latest versions, status, installation method, and next step. Use `--check --json` to only check. |
| `doctor` | `schema_version: 1`, `checks` (`id`, `status`, `message`, optional `next_step` and string `details`), and a `summary` count per status. |

If some messages can't be decrypted, `messages --json` still writes the full
array with a status for each message, then exits 1. It never prints encrypted
chunks or raw server responses.

### Structured errors

Put `--error-format=json` before the command to get one structured error on
stderr, while success and partial results still go to stdout as JSON:

```sh
line --error-format=json send CHAT_ID --stdin --json < message.txt
```

It can go before or after `--read-only`, and it turns prompts off. It works with
the core commands and `auth status`. Login, logout, migration, watch, and update
reject it before doing anything; use their normal diagnostics instead.

Each error has a stable code and stage. Message actions also report the chat and
message IDs they know, the request sequence, whether the action was attempted,
its outcome, and any preparation or upload steps. A file message can be
confirmed even if its upload fails, and a send stays confirmed if writing the
result fails.

Never retry an `unknown` action automatically, even after a network error: check
LINE first. Storage and signal exit codes don't change. See the
[error fields, codes, and examples](JSON.md#errors).

### Read-only mode

Put `--read-only` before the command, or set `LINE_CLI_READ_ONLY=1`, when a
script or agent should only read:

```sh
line --read-only messages CHAT_ID --json
LINE_CLI_READ_ONLY=1 line chats --json
line --read-only --error-format=json send CHAT_ID --text "hi"   # refused
```

**Refused:** `send`, `read`, `react`, `unsend`, `invites accept`,
`invites reject`, `contacts block`, `contacts unblock`, `login`, `logout`,
`auth migrate`, and installing with `update`. They stop before prompts, stdin,
attachments, the session lock, credential storage, the network, or a request
sequence.

**Still allowed:** reads (including `contacts --blocked`, `--userid`, and
`--phone`), `watch` (its resume position is local), `download`, `auth status`,
`doctor`, `update --check`, `help`, and `version`. Reads may still refresh the
access token.

`LINE_CLI_READ_ONLY` accepts `1` or `true` (on) and `0`, `false`, or unset
(off). Any other value fails every command with `invalid_arguments`, so a typo
never quietly turns the guard off. `--read-only=false` can't override the
environment variable. A refused command exits 1 with the JSON error code
`read_only` (stage `preparation`); message actions report `attempted: false` and
`outcome: "not_attempted"`. Command help still works in read-only mode.

<a id="json-lookup-results"></a>

### Contact lookup JSON

`contacts --mid MID --json` returns an array, even for one ID. Each record has
the usual contact fields `mid`, `displayName`, `displayNameOverridden`,
`statusMessage`, and `picturePath`, plus:

| Field | Meaning |
| --- | --- |
| `effectiveDisplayName` | Your custom name, or the profile name if you haven't set one. Empty when no name is available. |
| `status` | `resolved` if LINE returned a profile; `unavailable` if it left that MID out. |

A missing profile still gets a row with its requested `mid` and empty name and
profile fields. A returned profile can also have an empty name, so fall back to
the MID when displaying it. Match rows by `mid`, because duplicate input IDs
appear only once.

If LINE returns every profile, the command exits 0. If any are unavailable, it
writes the complete array, reports the count on stderr, and exits 1; the array
is still usable as a partial result. A network, sign-in, or malformed-response
error produces no array, even if an earlier batch succeeded.

## Account and session

See where your session is stored, check it, and sign out.

<a id="where-your-session-is-stored"></a>

### Storage and sign-out

The CLI keeps one LINE account per operating-system user:

| System | Where the session is stored |
| --- | --- |
| macOS | Keychain. |
| Linux | An encrypted session file whose key is in Secret Service. |
| Windows | An encrypted session file protected with your Windows account (DPAPI). |

Your password is used only to sign in and is never saved. Commands lock the
session while they update it; if a command reports that the session is busy,
try again once the other command finishes.

#### Check local storage

```sh
line auth status
line auth status --check --json
```

`auth status` checks whether local storage can be read. It doesn't contact
LINE, refresh a token, or prove that the saved login still works. Storage that
can't be read is reported as unreadable, not as signed out.

`--check` also tests whether storage can be written, where it can do that
without an unlock prompt. macOS Keychain and Linux Secret Service may report
`interactive_check_required`; their full write check runs during interactive
login. Headless access after a reboot stays `expected_not_verified` until you
test it on your machine.

#### Sign out

```sh
line logout
line logout --local-only
```

`line logout` revokes this device's session on LINE's servers (with
`--timeout`, default `15s`) and then deletes your saved credentials. It doesn't
sign out your phone or other devices, and your LINE account stays active. If
LINE says the session is already signed out, local credentials are still
removed. If revoking fails, for example while offline, your local credentials
are kept; try again when online, or use `--local-only` to delete them without
contacting LINE.

### Token refresh

LINE decides when an access token must be refreshed. That can be a few days
after login, so don't plan around a fixed lifetime. While the saved refresh
token works, the CLI renews access automatically, even after a restart. If LINE
rejects the refresh, commands say so and ask you to run `line login` (JSON code
`authentication_failed`); trying again later won't help. A missing refresh token
also needs `line login`.

Read-only requests may refresh credentials and retry once. Sends, reactions,
unsend, and uploads are never repeated automatically; check LINE before
repeating an action whose result is uncertain. The watcher reconnects with your
saved credentials when needed.

Only an explicit sign-out signal from LINE's servers invalidates the saved
session. Token expiry, a generic HTTP 401 or 403, a rejected refresh, or a
network failure alone don't. On LEGY, a refresh that LINE rejects as
`INVALID_REQUEST` is such a sign-out signal. A sign-out signal doesn't necessarily tell you
whether another client replaced the session. If storage fails after a token
change, further requests stop, because the CLI can't be sure the new token was
saved.

For refresh timing, retry rules, and the evidence behind them, see the
[token and session audit](SESSION.md#token-refresh).

<a id="linux-servers-and-headless-storage"></a>

## Linux servers

Sign in, run commands, and keep a watcher running on a server without a desktop
keyring.

<a id="enroll-without-an-unlocked-keyring"></a>

### Headless sign-in

Use this on servers and SSH hosts without an unlocked desktop keyring. You need:

- a regular Unix account and an interactive terminal (for SSH, connect with
  `ssh -t user@host`);
- a trusted `/usr/bin/systemd-creds` from systemd 256–259 (older and unreviewed
  newer versions are rejected);
- a working user credential broker.

```sh
line login --headless
line auth status --check --json
```

The first command uses QR login. For email and password, use
`line login --headless --email you@example.com` instead. Wait for
**Session saved securely** before checking storage. `--headless` only chooses
the storage; signing in still needs the terminal and your phone.

Before contacting LINE, the CLI asks you to accept **Host key; no TPM**, and
`--force` doesn't skip this. The key protects the session from other
unprivileged users, but not from root, malware running as your account, or a
full disk copy, and there is no TPM protection. Cancelling before the session
is saved leaves no new local session.

After setup, run ordinary commands without `--headless`. Signing in again keeps
the chosen storage; `login --headless` never converts or overwrites an existing
native session. Use the same Unix account and config folder for commands, SSH,
cron, and services.

Debian 13 (systemd 257) and Ubuntu 26.04 (systemd 259) were validated on
disposable VMs. Other accepted versions still need a successful check on your
machine. UniPi and physical TPM behavior haven't been verified.

<a id="move-an-existing-linux-session"></a>

### Move an existing session

To move a working native Linux session to headless storage:

```sh
line auth migrate --storage=headless
```

Migration needs a terminal and the same explicit host-only consent. Stop
watchers, automation, and older CLI versions first. It keeps your tokens,
encryption keys, request sequence, and watch checkpoint, without contacting
LINE or asking for your password.

If migration stops partway, run the same command again. Don't delete
`migration.pending` or replace `session.enc` by hand. `line auth status` reports
`migration_pending` until cleanup finishes. The
[headless storage internals](SESSION.md#headless-storage-engine) explain how
recovery works.

<a id="run-a-watcher-without-a-login-session"></a>

### Run a watcher service

Sign in interactively as a dedicated unprivileged account. After a reboot, run
`line auth status --check` as the same user and with the same environment the
service will use, and keep `HOME` and `XDG_CONFIG_HOME` consistent. The CLI
doesn't create services or cron jobs for you.

For a systemd user service, save this as
`~/.config/systemd/user/line-watch.service` for that account. Change
`ExecStart` if `line` is installed elsewhere. `%h` is the account's home
folder. Don't add `User=` to a user service.

```ini
[Unit]
Description=LINE event watcher
StartLimitIntervalSec=300
StartLimitBurst=5

[Service]
Environment=HOME=%h
Environment=XDG_CONFIG_HOME=%h/.config
UMask=0077
NoNewPrivileges=true
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
LockPersonality=true
MemoryDenyWriteExecute=true
ExecStart=%h/.local/bin/line watch
Restart=on-failure
RestartSec=15s
RestartPreventExitStatus=65 69 74 78

[Install]
WantedBy=default.target
```

These settings worked on the Debian 13, systemd 257.13, ARM64 machine reported
in [issue #3](https://github.com/kongesque/line-cli/issues/3). Check them on
your own machine before enabling the service. `AF_UNIX` lets the credential
broker work; `AF_INET` and `AF_INET6` allow LINE connections and DNS.

```sh
systemctl --user daemon-reload
systemctl --user start line-watch.service
systemctl --user status line-watch.service
# Enable it after you confirm that storage and the watcher work:
systemctl --user enable line-watch.service
```

To start a user service without an interactive login, an administrator may need
to enable lingering. For a system service instead, add `User=linebot`, use
explicit `/home/linebot` paths for both environment variables, and set
`WantedBy=multi-user.target`.

Watch output contains private messages. Restrict access to its journal and
output files. Cron jobs should use the same account and paths, with
`umask 077`.

<a id="diagnose-a-headless-service"></a>

### Diagnose a service

These systemd settings failed in the
[issue #3](https://github.com/kongesque/line-cli/issues/3) user service:

| Setting | What happened |
| --- | --- |
| `PrivateTmp=true` | Headless helper unavailable; exit 69. |
| `ProtectSystem=strict` | Headless helper unavailable; exit 69. |
| `ProtectHome=read-only` | Nonzero exit, including a file write failure. |

Leave these and `PrivateUsers=` out of your starting unit. Adding
`ReadWritePaths=%h/.config/line-cli` alone didn't fix the failures. These come
from one user-service setup, not rules for every system service.

A user namespace created by systemd can hide the host's root user from a
per-user service: with `PrivateUsers=true`, the root-owned helper may appear to
have an unmapped owner
([systemd 257 documentation](https://github.com/systemd/systemd/blob/v257/man/systemd.exec.xml)).
The CLI rejects a helper whose ownership and permissions it can't verify.
Read-only mounts can also block locks, path records, refreshed tokens, request
sequences, and watch checkpoints. Both `$XDG_CONFIG_HOME/line-cli` and
`$HOME/.config/line-cli` need write access, even if they are different
folders.

Run `line auth status --check --json` as the service user, both interactively
and inside a temporary unit with the same environment and hardening. Change the
executable path if needed:

```sh
systemd-run --user --wait --collect \
  --property=Environment=HOME="$HOME" \
  --property=Environment=XDG_CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}" \
  --property=UMask=0077 \
  --property=NoNewPrivileges=true \
  --property='RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6' \
  --property=LockPersonality=true \
  --property=MemoryDenyWriteExecute=true \
  "$HOME/.local/bin/line" auth status --check --json
```

This check is local and doesn't contact LINE. Change one sandbox setting at a
time:

- `headless_helper_untrusted` (exit 69): the helper or a parent folder failed
  an ownership or permission check. Look at the sandbox settings the error
  names, and also at the real install permissions.
- `headless_unavailable`: finding the helper, checking its version, or running
  it as root failed. The error names the step.
- `storage_unavailable`: the credential broker or unsealing may have failed.
  The helper's stderr isn't shown.

Get the service environment working again before you consider signing in again
or deleting anything. If the service stopped, fix storage, run
`systemctl --user reset-failed line-watch.service`, and start it again. Exit 69
stops automatic watcher restarts. That restart policy never applies to sends or
other remote changes.

<a id="linux-session-files-and-upgrades"></a>

### Session files and upgrades

On Linux, the encrypted session file and both process locks live in
`$XDG_CONFIG_HOME/line-cli`, normally `~/.config/line-cli`. Changing
`XDG_CACHE_HOME` doesn't move the locks. Keep that folder private (`0700`) and
its files private (`0600`). The CLI rejects unsafe ownership, wrong file types,
symlinks at the folder or its files, and hard-linked files. It doesn't change
permissions on existing parent folders.

Login checks storage before asking you for anything, then checks the session
and storage again before contacting LINE. It writes to a separate temporary
credential item or file, so the active session stays in place. If storage is
unreadable or damaged, restore access first, or log out explicitly to remove the
local session. If another login or logout changes the session while you're
typing, start the command again.

Linux also records the session paths it has seen in `native-paths.json` under
`$HOME/.config/line-cli`. If older releases used other `XDG_CONFIG_HOME`
locations, run `line auth status` once with each old location before migrating
or logging out, so the CLI doesn't delete a key another folder still needs.
Don't delete the path record or the lock files as a shortcut.

Stop old commands and watchers before upgrading to this lock layout; running old
and new binaries together isn't supported. Keep the lock files after logout.
Several config folders aren't a supported way to use several accounts, because
native Linux storage uses one key per Secret Service keyring.

If you see an uncertain-durability error, the file may already have changed.
Repeat the same local operation; don't restore an older copy. Logout keeps a
private recovery record and can be run again to finish an interrupted cleanup.

### Storage exit codes

| Code | Meaning |
| --- | --- |
| 65 | Invalid format, missing key, failed authentication, or protection mismatch. |
| 69 | Storage or helper unavailable or timed out. |
| 74 | Uncertain durability or failed probe cleanup. |
| 75 | Local contention, storage changed during login, or helper cancellation. |
| 78 | Configuration, consent, migration, repair, or interactive-check requirement. |

Signals take precedence: SIGINT exits 130 and SIGTERM exits 143. Other CLI and
network errors exit 1. `auth status --json` can still write its status object
when storage is unavailable, then exit with the matching code.

## Troubleshooting

Find out why installation, sign-in, or message delivery isn't working.

Start with `line doctor`. It changes nothing and works signed out and in
`--read-only` mode:

```sh
line doctor
line doctor --offline      # no network: skips the release, sign-in, and clock checks
line doctor --json
```

It checks the installed version and any other copies on `PATH`, local storage,
the saved session, whether LINE accepts it, your Letter Sealing keys, clock
skew, and the watcher, and suggests a next step for anything that's wrong.
With `--json`, the `line_auth` check also reports when the access token was
issued (`token_issued_at`) and when line-cli will refresh it (`refresh_due`),
in UTC. On LEGY, `next_access_header` is `seen` or `absent`: whether LINE's
response carried an `x-line-next-access` header. Token values are never shown.

For a LINE for Chrome session, `line doctor` in a terminal warns that LINE
for Chrome ends on 2027-01-26 and tells you to run `line logout`, then
`line login`, to switch to LEGY before then. From that date in UTC, a sign-in
check that would report “Could not reach LINE” says LINE has ended the Chrome
service and tells you to sign in again the same way.

Each check reports `pass`, `warn`, `fail`, or `skipped` with a stable ID:
`version`, `install`, `storage`, `session`, `line_auth`, `e2ee_keys`, `clock`,
and `watch`. The command exits 1 only when a check fails. The sign-in check is a
single profile read: it may refresh the access token like any read, but never
signs in again. The watcher check briefly tries the watcher lock and releases it
straight away.

The report shows paths in your home folder as `~/…` and never includes tokens,
keys, user or chat IDs, names, email addresses, messages, or server responses,
so you can paste it into a GitHub issue.

| Symptom | What to check next |
| --- | --- |
| A documented option is unknown | Run `line version` and `line COMMAND --help`, and compare with the docs at that release tag. Check for updates with `line update --check`. `line doctor` warns when several `line` copies are on `PATH`. |
| `encryption_required` | LINE reports no E2EE support and `--require-e2ee` blocked the send. Leave it out to send over HTTPS/TLS; LINE can read that content. Leaving it out does not help with `--image` when LINE expects an encrypted image but reports no Letter Sealing key; the image is not sent. |
| Login or an SSH service can't access storage | Run `line auth status --check --json` as the same user and environment. Follow [Diagnose a service](#diagnose-a-service); don't delete session files to get past the error. |
| A send failed or is missing from recent history | Check LINE before repeating it. Use [structured errors](#structured-errors) to tell a confirmed action from an unknown outcome. Recent history doesn't prove the message wasn't delivered. |
| A history page is short or partly unreadable | Continue with its cursor unless `exhausted` is true. Check each message's status and the exit code; older keys or history may be unavailable. |

For a bug report, include the `line doctor` output, the command, and the error
with private details removed. Never include tokens, passwords, QR or PIN
values, keys, or private messages.

## Reference

<a id="command-help"></a>

### Built-in help

Look up any command or option without leaving the terminal.

`line help` lists the commands by task, the global options, and notes for scripts
and agents. `line help COMMAND` shows that command's options, grouped by
purpose, with examples and a link to its page on the
[documentation site](https://kongesque.github.io/line-cli/):

```sh
line help
line help send
line send --help
```

Help goes to stdout and exits 0, so `line send --help | less` works. In a
terminal, headings are bold; piped help, `NO_COLOR`, and `TERM=dumb` get plain
text. A mistyped command or option prints one line with the closest match, such
as `unknown option --limt; did you mean --limit?`, and exits 1. Global options
(`--read-only`, `--error-format`) go before the command.

### Shell completion

`line completion SHELL` prints a script that completes commands, subcommands,
options, and fixed values such as reactions. It reads no session and makes no
network requests. Generate it again after upgrading.

Bash (save it once, then load it from `~/.bashrc`):

```sh
line completion bash > ~/.line-completion.bash
echo 'source ~/.line-completion.bash' >> ~/.bashrc
```

Zsh (put the file on `fpath` before `compinit` runs in `~/.zshrc`):

```sh
mkdir -p ~/.zfunc
line completion zsh > ~/.zfunc/_line
# In ~/.zshrc, before compinit:  fpath=(~/.zfunc $fpath)
```

Fish:

```sh
line completion fish > ~/.config/fish/completions/line.fish
```

PowerShell (add to your `$PROFILE`):

```powershell
line completion powershell | Out-String | Invoke-Expression
```

Chat names, message IDs, and other account data are never completed, because
that would mean reading your session. Homebrew doesn't install these scripts
yet.

### Build from source

You need Git and Go 1.27.5. macOS also needs the Xcode Command Line Tools and
CGO for Keychain support.

On macOS or Linux:

```sh
git clone https://github.com/kongesque/line-cli.git
cd line-cli
./install.sh
```

On Windows, in PowerShell:

```powershell
git clone https://github.com/kongesque/line-cli.git
Set-Location line-cli
$env:CGO_ENABLED = "0"
go build -trimpath -o .\bin\line.exe ./cmd/line
.\bin\line.exe help
```

For contributor checks, test fixtures, platform integration, and release steps,
see the [development guide](DEVELOPMENT.md). Ordinary tests use synthetic data
and fake APIs; live LINE tests need explicit authorization.

<a id="current-limitations"></a>

### Limitations

What LINE CLI doesn't do, and the limits it works within.

- When LINE reports no E2EE support, sends use HTTPS/TLS and LINE can read the
  content. `--require-e2ee` blocks these sends. See
  [LINE's Encryption Report 2025](https://www.lycorp.co.jp/en/privacy-security/security/transparency/encryption-report/2025/).
- One saved LINE account per operating-system user.
- QR login needs usable Letter Sealing keys.
- History pages hold at most 100 messages; use `--page --json` and its cursor
  for older history that is still available. Lookups for actions and replies
  stop after 10 pages or 30 seconds.
- Files need LINE to report media support; non-E2EE delivery uses HTTPS/TLS.
  Native audio and video, animated images, image
  replies, and stickers can't be sent.
- Downloads support images, video, audio, and files up to 20 MiB, or up to
  1 GiB with `--max-size` and `--output PATH`. External media URLs are
  downloaded only for non-encrypted messages.
- Reading never sends read receipts; use `line read`.
- Release binaries are not signed or notarized.
- Changes to LINE's protocol may affect compatibility, and some protocol paths
  need broader live validation.

LINE CLI is an independent project derived from `beeper/line`. It is not an
official LINE product and doesn't need Beeper or a Matrix homeserver.
