# Changelog

User-visible changes are recorded here. Development-branch documentation may
describe options that are not yet in the latest release; use `line version`
and the documentation at your installed version's tag.

## [Unreleased]

### Changed

- The install guides no longer say that turning Smart App Control off is
  permanent, or suggest building from source to avoid the block. They now say
  what turning it off costs, and that the release checksum does not prove who
  built a file.

## [0.9.2] - 2026-12-31

Pictures sent with `--image` now work in end-to-end encrypted chats and appear
inline. Saved sessions keep working, so you don't need to sign in again.

### Added

- `line send CHAT --image PATH` works in end-to-end encrypted chats. The same
  encrypted JPEG is uploaded as the full image and as its preview, so the upload
  is twice the size of the JPEG. The error code `encrypted_image_unavailable` is
  no longer returned. Thanks to [minkbear](https://github.com/minkbear) for the
  idea, the implementation, and the live tests.
  ([#55](https://github.com/kongesque/line-cli/issues/55),
  [#60](https://github.com/kongesque/line-cli/pull/60))

## [0.9.1] - 2026-12-28

Fixes a LEGY sign-in failure that affected some accounts, and group messages
that couldn't be decrypted. Downloads can now be larger than 20 MiB. Saved
sessions keep working, so you don't need to sign in again.

### Added

- `line download --max-size SIZE` saves files larger than 20 MiB, up to 1 GiB,
  such as `--max-size 200MiB`. It works with `--output PATH`; `--output -` stays
  limited to 20 MiB. The file is streamed to disk instead of held in memory, and
  encrypted files are still verified before they are decrypted. Large files may
  also need a longer `--timeout`.
  ([#56](https://github.com/kongesque/line-cli/issues/56))

### Changed

- Attachments over the size limit fail with the error code
  `attachment_too_large` instead of `operation_failed`. The message gives the
  limit and, when known, the file's size. The exit code is still 1.
  ([#56](https://github.com/kongesque/line-cli/issues/56))

### Fixed

- Encrypted group messages no longer fail to decrypt when two members' Letter
  Sealing keys have the same key ID, or when a member's key ID matches one of
  your own. Previously, only one of those members' messages could be read.
- QR login over LEGY no longer fails with `local setup failed` when LINE's login
  keychain lists the same key twice. The repeated entry is skipped. Login still
  fails if one key ID comes with two different keys. Thanks to
  [MogamiTsuchikawa](https://github.com/MogamiTsuchikawa) for the diagnosis and
  fix.
  ([#58](https://github.com/kongesque/line-cli/issues/58),
  [#63](https://github.com/kongesque/line-cli/pull/63))
- When LINE returns login keys that the CLI can't use, the login error now
  includes a `Diagnostic: login keychain` line with the reason. It is safe to
  share.
  ([#58](https://github.com/kongesque/line-cli/issues/58))

## [0.9.0] - 2026-12-15

New sign-ins use LEGY, LINE's native endpoint, ahead of the LINE for Chrome
shutdown on 2027-01-26. Sessions saved by earlier versions keep working until
then. This release also fixes encrypted 1:1 sends to contacts on older LINE
apps and adds a clearer `line help`.

### Upgrade notes

- Stop running commands and watchers before replacing the binary. Source
  builds use the reviewed Go 1.27.5 compiler. See the
  [upgrade guide](docs/CLI.md#updating-line-cli).
- You don't need to sign in again right away. A session saved by v0.8.0 or
  earlier keeps using LINE for Chrome until LINE ends it on 2027-01-26. Run
  `line logout`, then `line login`, to switch to LEGY before then; in a
  terminal, `line doctor` reminds you. The new sign-in doesn't reuse the saved
  certificate or Letter Sealing keys.
- LINE shows a LEGY sign-in as an extra Android device, and it may sign out
  another LINE login of the same type. Your phone and LINE for Chrome stay
  signed in.
- On LEGY, some official and business accounts are shown without a name. See
  [LEGY transport](docs/CLI.md#legy-transport).

### Added

- `line login` signs in through LEGY, LINE's native endpoint, as a secondary
  Android device, ahead of the LINE for Chrome shutdown on 2027-01-26. It may
  sign out another LINE session of that kind. `--transport chrome` or
  `LINE_CLI_TRANSPORT=chrome` signs in as LINE for Chrome until then. Saved
  sessions keep the transport they signed in with, so a LINE for Chrome session
  keeps working until you sign in again. See
  [LEGY transport](docs/CLI.md#legy-transport).
- `line doctor` reports the session's transport. `line doctor --json` also
  reports when the access token was issued and when it will be refreshed.
- `LINE_CLI_LEGY_APP_VERSION` overrides the LINE app version that LEGY
  sessions report, in case LINE stops accepting the built-in version before a
  line-cli update.

### Changed

- `line help` groups commands by task (account, messages, people and groups,
  setup) and adds global options, notes for scripts and agents (JSON, prompts,
  chat IDs, single-attempt sends, exit codes), and a link to the
  [documentation site](https://kongesque.github.io/line-cli/). Each command's
  help wraps at 80 columns and ends with a link to its page. Headings are bold
  in a terminal.
- The `line doctor` shutdown warning appears only for a saved LINE for Chrome
  session, and says to run `line logout`, then `line login`, to switch to LEGY,
  instead of telling you to update line-cli.

### Fixed

- Encrypted 1:1 messages and files now use the Letter Sealing version LINE
  negotiates with the recipient. Sends to a contact whose LINE app supports
  only the older version previously failed with an encryption error.

### Security

- Require the reviewed Go 1.27.5 compiler for source, CI, and release builds to
  address [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052),
  [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051), and
  [GO-2026-7049](https://pkg.go.dev/vuln/GO-2026-7049) in `net/http`, and
  [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038) in `encoding/json`.

## [0.8.0] - 2026-12-03

This release improves watch and Letter Sealing reliability, expands contact
management, and adds a multilingual documentation website.

### Upgrade notes

- Stop running commands and watchers before replacing the binary. Source
  builds use the reviewed Go 1.27.4 compiler. See the
  [upgrade guide](docs/CLI.md#updating-line-cli).
- `line logout` now attempts server-side revocation. Use `line logout --local-only`
  to remove local credentials without contacting LINE. If revocation cannot be
  confirmed, such as after a bare HTTP 401/403 or a network failure, the CLI
  keeps the saved credentials.
- In a terminal, `line doctor` shows the shutdown date beforehand and asks
  you to update. Starting that day in UTC, it identifies the shutdown when
  the sign-in check would otherwise report a generic connection failure.

> **Heads-up:** LINE ends LINE for Chrome on 2027-01-26. 0.8 is the last release on the Chrome transport; the next release moves to LEGY and will require logging in again. See [#46](https://github.com/kongesque/line-cli/issues/46).

### Added

- The [documentation website](https://kongesque.github.io/line-cli/) has a searchable
  CLI guide in English, Japanese, Thai, and Traditional Chinese. It includes
  English reference pages and command help generated from `line help`.
  **Copy page** copies Markdown, and outdated translations are flagged.
  ([#45](https://github.com/kongesque/line-cli/pull/45))
- `line messages`, `line messages --details --json`, and readable `line watch`
  show Notes and Albums from native `POSTNOTIFICATION` messages and plaintext
  wrappers. Use `line download CHAT --message ID [--preview N]` to download a
  same-chat Album thumbnail. ([#40](https://github.com/kongesque/line-cli/pull/40))
- Look up contacts with `line contacts --userid HANDLE` or
  `line contacts --phone +CCNUMBER`. List blocked contacts and blocked
  recommendations with `line contacts --blocked`, and change the block status
  with `line contacts block USER_MID` or `line contacts unblock USER_MID`.
  The commands support JSON, and block and unblock honor `--read-only` and make
  a single attempt with a persisted request sequence.
  ([#43](https://github.com/kongesque/line-cli/pull/43))
- `chats`, `members`, and readable `watch` resolve legacy `r...` rooms via
  `getRoomsV2`. `chats`, `contacts --mid`, history name resolution, and readable
  `watch` fall back to BuddyService for missing official-account display names.
  ([#43](https://github.com/kongesque/line-cli/pull/43))
- `line logout` calls `logoutV2` with a default `--timeout` of `15s`. It clears
  local credentials after LINE confirms revocation or reports the session
  already signed out. ([#43](https://github.com/kongesque/line-cli/pull/43))
- `line download` supports `DOWNLOAD_URL` on non-encrypted media messages,
  including official-account media. External fetches pin validated public IPs,
  send no LINE credentials, and cap downloads at 20 MiB and three redirects.
  See the [security record](docs/SECURITY.md#transport-and-response-limits).
  ([#43](https://github.com/kongesque/line-cli/pull/43))

### Fixed

- Handle explicit HTTP 200/400 group Letter Sealing rejections for member limits
  or settings. Plaintext fallback requires an explicit lack of Letter Sealing
  support and is blocked by `--require-e2ee`.
  ([#39](https://github.com/kongesque/line-cli/pull/39), [#43](https://github.com/kongesque/line-cli/pull/43))
- Register group keys using LINE's authoritative member key set. Stale saved
  credentials cannot rotate the group key. Read-only key fetches now retry
  transient failures with bounded backoff and a cooldown. JSON errors identify
  member-count mismatches and rejected recipient keys. Mutations are attempted
  once. ([#43](https://github.com/kongesque/line-cli/pull/43))
- `line watch` handles stream opens, empty pings, reconnect requests, and LINE
  exceptions. Encrypted locations accept quoted coordinates, and OBS downloads
  try the default variant when `/original` returns 404.
  ([#43](https://github.com/kongesque/line-cli/pull/43))
- Isolate LTSM request signing, recover from runtime aborts, bound native key
  and channel caches, and release temporary group-key handles. OBS token
  caches are scoped to each client. ([#43](https://github.com/kongesque/line-cli/pull/43))
- Explain known LINE logout and QR PIN failures with safe messages. Recognize
  expired email login polls and preserve the long-poll timeout.
  ([#43](https://github.com/kongesque/line-cli/pull/43))
- Clarify standalone Windows installation, `PATH`, and Smart App Control
  troubleshooting. ([#36](https://github.com/kongesque/line-cli/pull/36))

## [0.7.0] - 2026-11-16

Sessions that keep working: token refresh no longer strands a session a few
days after login, a known device can repeat email login without a phone PIN,
and builds use Go 1.27.4.

### Upgrade notes

- Stop commands, watchers, and services that restart watchers before
  upgrading. Running old and new versions concurrently is unsupported.
- If your session already fails a few days after login with "check your
  connection" (HTTP 400, gateway code 10201), run `line login` once after
  upgrading. The fix prevents this but cannot recover a session already in
  that state.
- A rejected token refresh is now JSON `authentication_failed` instead of
  `remote_failed`. Scripts that retried on `remote_failed` should run
  `line login` instead; retrying does not help.
- `line login --email` now sends the device certificate saved by an earlier
  email login for the same address, so LINE may skip the phone PIN. Add
  `--require-pin` to always verify on your phone.
- Source builds require **Go 1.27.4**.

### Added

- `line login --email` sends the device certificate saved by an earlier email
  login for the same address, so LINE may sign you in without a phone PIN
  ([#31](https://github.com/kongesque/line-cli/issues/31)). When LINE skips
  verification, the saved Letter Sealing keys are reused only if they match the
  account's current key on LINE; otherwise nothing is saved. Certificates from
  QR login or logged-out sessions are not sent, and a failed login is not
  repeated. `--require-pin` always asks for phone verification. Checked with
  one live account on 2026-11-16: a repeat email login signed in without a PIN
  and messages decrypted afterwards.

### Fixed

- Token refresh now reads LINE's wrapped `{code, message, data}` reply as well
  as a bare token. A wrapped reply was previously discarded after LINE may have
  rotated the tokens, which could leave every later refresh rejected (HTTP 400,
  gateway code 10201) a few days after login until `line login`
  ([#29](https://github.com/kongesque/line-cli/issues/29)). Sessions already in
  that state still need `line login` once.
- When LINE rejects a token refresh, commands now say to run `line login`
  instead of "check your connection", JSON errors use `authentication_failed`
  instead of `remote_failed`, `line doctor` reports the rejected refresh, and
  `line watch` stops instead of retrying forever. The saved session is not
  marked invalid.
- The docs no longer promise a seven-day refresh interval; LINE decides when a
  refresh is due.

A live check with one account kept a QR session working for 168 hours (seven
days) with read-only checks about every 6 hours, past the 3–4 day point where
v0.6.0 failed. See the [session notes](docs/SESSION.md#refresh-follow-up-issue-29).

### Security

- Require the reviewed Go 1.27.4 compiler for source, CI, and release builds to
  address [GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859) in `net/http`.
  The advisory affects HTTP/1 servers, which the CLI does not run, but the
  vulnerability scan reports the affected package as reachable.

## [0.6.0] - 2026-11-07

Inbox control and agent safety: mark chats read on purpose, filter unread
chats, handle group invitations, diagnose problems, and give scripts and
agents a read-only switch.

### Upgrade notes

- Reading never sends read receipts; that is unchanged. To mark a chat read,
  run the new `line read` explicitly. Others in the chat will see "Read".
- Use `--read-only` (before the command) or `LINE_CLI_READ_ONLY=1` when a
  script or agent should only read. Any `LINE_CLI_READ_ONLY` value other than
  `1`, `true`, `0`, or `false` now makes every command fail, so check that the
  variable is not already set to something else in your environment.
- Stop commands, watchers, and services that restart watchers before
  upgrading. Running old and new versions concurrently is unsupported.
- `line watch` attached to a terminal now prints readable lines instead of
  JSON. Piped or redirected output, and `--json`, keep the unchanged NDJSON
  stream. Scripts that run `watch` attached to a terminal must pass `--json`.
- `--help`, `-h`, and `line help COMMAND` now print to stdout (exit 0). Scripts
  that read help from stderr must read stdout instead. Error output is one line
  on stderr, without the full usage dump.

### Changed

- Command help lists `--flag` spellings grouped by purpose, with examples, and
  `line help COMMAND` shows one command's help. `logout` and `auth` help now
  explain what they do.
- Mistyped commands and options suggest the closest match, for example
  `line chat` (did you mean `line chats`?) and `--limt` (did you mean
  `--limit`?). Option values are never echoed in these errors.
- In a terminal, a chat name that matches no chat exactly, or several, opens a
  chooser of similar chats and contacts instead of failing. Without a terminal,
  the error lists up to five similar names with full IDs (JSON code unchanged).
  A partial or similar name is never used for a change unless you chose it.
- In a terminal, `line watch` prints one readable line per message (time, chat,
  sender, text or attachment type) with names cached. Other events are hidden
  unless you add `--verbose`.

### Added

- Read-only mode: `line --read-only COMMAND` or `LINE_CLI_READ_ONLY=1` refuses
  sends, read receipts, reactions, unsend, invitation changes, login, logout,
  storage migration, and update installs before any prompt, lock, credential access, request sequence, or
  network request. Reads, `watch`, and `update --check` keep working. Refusals
  use the new JSON error code `read_only`. Unrecognized `LINE_CLI_READ_ONLY`
  values fail every command instead of being ignored.
- `line read CHAT [--message ID]` marks a chat as read; others see "Read". It
  is the only command that sends read receipts, uses a persisted request
  sequence, and is attempted once. Without `--message` it marks up to the
  newest message from someone else. Guided mode lists unread chats first and
  asks for confirmation.
- `line chats --unread` lists only chats whose reported unread count is above
  zero. Chats with an unknown count are excluded. It works with `--search`,
  `--limit`, `--all`, `--show-ids`, `--json`, and `--details`.
- `line invites` lists pending group invitations; `line invites accept|reject
  GROUP_ID` changes one after confirming it is pending. Each change uses a
  persisted request sequence and is attempted once. Accepting never registers
  or fetches a group key. In a terminal, `line invites` lets you choose one to
  accept, reject, or skip.
- `line doctor [--offline] [--json]` checks the version and other copies on
  `PATH`, storage, the saved session, LINE sign-in (one profile read), Letter
  Sealing keys (count only), clock skew against LINE, and the watcher. Every
  non-passing check has a next step. It changes nothing, exits 1 only when a
  check fails, and prints no tokens, keys, IDs, names, or messages.
- `line completion bash|zsh|fish|powershell` prints a static completion script
  for commands, subcommands, options, and fixed values. It reads no session
  and makes no network requests.

### Fixed

- QR login now says when LINE approves a login but returns no usable Letter
  Sealing keys, with next steps and a diagnostic that contains no server data,
  instead of reporting a generic local setup failure. No session is saved.

### Security

- Require the reviewed Go 1.27.3 compiler for source, CI, and release builds to
  address [GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809) in certificate
  verification. Existing binaries need a rebuilt release to receive this fix.

## [0.5.0] - 2026-10-19

### Upgrade notes

- Stop commands, watchers, and services that restart watchers before upgrading.
  Running old and new versions concurrently is unsupported.
- CLI sends prefer Letter Sealing. When LINE explicitly reports no E2EE support,
  sends proceed over HTTPS/TLS without confirmation; LINE can read this content.
  Use `--require-e2ee` to block non-E2EE sends, including in scripts and JSON mode.
- File media capability is checked independently of text encryption. A chat
  with encrypted text may support only non-E2EE files. Unsupported or unknown
  capabilities never justify bypassing the check.
- Encrypted native image sending is disabled because image and preview reuse
  an encryption stream. Automatic non-E2EE delivery cannot override this restriction.
  Generic `--file` preserves the original bytes, subject to file capability
  checks. Non-E2EE native images require explicit capability.
- Source builds require the reviewed **Go 1.27.2** compiler; module, build guard,
  and CI/release pins agree on this version.

### Added

- Add `send --require-e2ee` to block non-E2EE sends. Non-E2EE human receipts say
  `transport encrypted (no E2EE)`; JSON continues to report `encrypted: false`.
- Command deadlines and cancellation across core commands with `--timeout`.
- Opt-in structured errors using global `--error-format=json`, with individual
  mutation-step outcomes and sanitized request diagnostics.
- Available-history pagination with `messages --page --json` and opaque cursors;
  bounded lookup of older reply, download, reaction, and unsend targets.
- Detailed message/chat JSON using `--details --json`, with optional sender-name
  resolution, decoded content, and explicit unavailable values.
- Group member/invitee listing and explicit UTF-16 mention spans for text sends.
- JPEG/PNG image preparation and non-E2EE sending with capability checks. Encrypted
  native images remain disabled and native-image live interoperability is unverified.

### Security

- Generic encrypted files retain attachment key material and filenames only in
  the authenticated Letter Sealing payload. Compatible historical envelopes
  remain readable with conflict checks.
- Authenticated requests reject redirects, and network responses and SSE events
  have explicit size budgets. Mutations are never automatically replayed.
- Source and release binaries are scanned with a pinned version of govulncheck.
  Release executables retain symbols needed for binary analysis.
- Live encrypted-file interoperability remains unverified. The authorized live
  file roundtrips verified plaintext delivery only. See the
  [security changes and validation record](docs/SECURITY.md#security-change-record).

### Documentation and packaging

- Align English, Thai, Japanese, and Traditional Chinese guides on encryption
  policy, image restrictions, pagination, build requirements, and navigation.
- Add troubleshooting tables and a maintainer release checklist.
- Consolidate scattered references into `docs/JSON.md`, `docs/SESSION.md`,
  `docs/SECURITY.md`, and `docs/DEVELOPMENT.md`; remove their superseded copies.
- Bundle documentation at its current paths, including translations and linked
  reference pages, instead of referencing the removed root `CLI.md`.

## [0.4.0] - 2026-09-28

- Add `line update` with release checks, installation detection, SHA-256
  verification, and standalone upgrades.
- Add direct contact lookup by MID, including users outside the friend list,
  with validation and partial-result handling.
- Update multilingual CLI, Homebrew, and upgrade documentation.

For earlier versions, see [GitHub Releases](https://github.com/kongesque/line-cli/releases).

[Unreleased]: https://github.com/kongesque/line-cli/compare/v0.9.2...HEAD
[0.9.2]: https://github.com/kongesque/line-cli/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/kongesque/line-cli/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/kongesque/line-cli/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/kongesque/line-cli/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/kongesque/line-cli/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/kongesque/line-cli/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/kongesque/line-cli/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/kongesque/line-cli/releases/tag/v0.4.0
