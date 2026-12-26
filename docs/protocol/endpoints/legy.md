# LEGY transport

## Completion Checklist

- [x] Compact Thrift codec with bounded decoding and fuzzing (`pkg/thrift`).
- [x] Gateway RPCs served over LEGY through a field schema
      (`pkg/line/legy_schema.thrift`); method code unchanged.
- [x] TalkException mapped to the gateway 10051 envelope; LEGY
      authentication codes reported as HTTP 401.
- [x] Email login, LF1/Q polling, confirmE2EELogin, QR login with nonce, token
      refresh, and the /SYNC4 operation stream.
- [x] Pure-Go keychain unwrap, confirm hash, and group-key wrapping, checked
      against the LTSM runtime.
- [x] Sessions keep their transport; certificates and keys are never reused
      across transports.
- [x] `line login` (LEGY by default; `--transport chrome` until removal), `LINE_CLI_TRANSPORT`, doctor, completion.
- [ ] Authorized live validation of every command on LEGY.
- [x] Make LEGY the default before 2027-01-26.
- [ ] Remove the LINE for Chrome transport and LTSM runtime after
      2027-01-26.

Status: the default for new sign-ins; `--transport chrome` remains until LINE for Chrome is removed. First authorized live run on
2026-12-07 (one account, one test friend and one test group); see
[Live validation](#live-validation).

## Why

LINE ends LINE for Chrome on 2027-01-26. That retires `line-chrome-gw` and
`CHROMEOS` logins, so every gateway request stops working.

## Provenance

- beeper/line PR #372, commit `d9e01e1` (MIT): LEGY paths, device profile,
  login, QR, token refresh, and pure-Go Letter Sealing crypto.
- evex-dev/linejs (`resources/line/line.thrift`, `login/mod.ts`,
  `polling/mod.ts`; MIT): IDL field IDs, QR `ForSecure` shapes from LINE
  Android 26.6.2, and `/SYNC4` polling.

## Design

The Chrome gateway exposes LINE's Thrift services as JSON. Positional
arguments map to argument fields in declaration order, object keys are the
IDL field names, i64 values are decimal strings, and binary fields are base64.
line-cli's structs already use those names.

`callRPCWithBaseURLContext` sends LEGY clients through `callLEGYRPC`. It
converts the JSON arguments to compact Thrift with the schema, posts to LEGY,
and converts the reply back to `{"code":0,"message":"OK","data":...}`. Method
code, receipt checks, and E2EE capability checks run unchanged on both
transports. The schema lists only fields line-cli reads or sends. Unknown reply
fields are dropped. An unknown request field stops the request before it is
sent.

A declared exception becomes a `ResponseError` with the gateway's
`{"code":10051,"message":"RESPONSE_ERROR","data":{"name","code","reason"}}`
body and HTTP 400, so the existing classifiers apply. TalkException codes 1,
13, 14, and 17 (authentication failed, not available/authorized session, not
authenticated; beeper/line `c73ba0d`) and 119 (`MUST_REFRESH_V3_TOKEN`) use
HTTP 401, which also marks a mutation as rejected before it ran, and
`IsNoUsableE2EEGroupKey` excludes them.

## Endpoints

Host `https://legy.line-apps.com`, compact protocol, headers
`x-line-application: ANDROIDSECONDARY\t26.6.2\tAndroid OS\t16`,
`User-Agent: Line/26.6.2`, `x-lal`, `x-lpv: 1`, `x-lhm`, and `x-line-access`.
No `x-hmac` or cookies.

| Use | Path | Notes |
| --- | --- | --- |
| TalkService | `/S4` | Gateway TalkService methods. |
| ChannelService | `/CH4` | `issueChannelToken`. |
| AuthService | `/AS4` | Schema only; LINE did not revoke a LEGY session with `logoutV2`. |
| Logout | `/RS4` | `logoutZ`, the only LEGY sign-out call (no `logoutV2` fallback: mutations are attempted once). |
| Login | `/api/v4p/rs` | `loginV2`, `confirmE2EELogin`; no access token. |
| RSA key | `/api/v4/TalkService.do` | `getRSAKeyInfo(2: provider=1)`; no access token. |
| Login polling | `GET /LF1`, `GET /Q` | `x-line-access: verifier`, `x-lst`; 408/410 means expired. |
| QR login | `/acct/lgn/sq/v1` | `createSession`, `createQrCodeForSecure`, `verifyCertificate`, `createPinCode`, `qrCodeLoginV2ForSecure`. |
| QR polling | `/acct/lp/lgn/sq/v1` | `checkQrCodeVerified`, `checkPinCodeVerified`; `x-line-access: session`, `x-lst`. |
| Token refresh | `/EXT/auth/tokenrefresh/v1` | `refresh`; AccessTokenRefreshException 1000 is a logout, 1001 is transient. |
| Operations | `/SYNC4` | `sync` long poll, emitted as the ListenSSE `open`, `operation`, `fullSync`, and `ping` events. |
| OBS | `obs.line-apps.com` | Unchanged paths; the LEGY device identity replaces the Chrome headers. |

`BuddyService/getBuddyProfile` has no LEGY equivalent; it reports the endpoint
unavailable, so callers fall back as they do when the gateway lacks it.

## Keys

LEGY keychains decrypt to raw Curve25519 key pairs. Saved keys use base64 of
`"LKEY" || version || raw key ID || private key || public key`
(`pkg/runner_go.go`), and `e2ee.NewManagerForKeys` selects the pure-Go runtime
for them. The keychain layout, confirm hash, and group-key wrapping are tested
against the LTSM runtime in `pkg/ltsm/unsalted_crosscheck_test.go`.

A login keychain can list the same key twice (seen with 4 entries, reported in
[#58](https://github.com/kongesque/line-cli/issues/58)). Repeats of a verified key
pair are skipped; one key ID for two different keys fails the login.

## Live validation

2026-12-07, line-cli `7cfceae`, QR login as `ANDROIDSECONDARY` 26.6.2. LINE
notified the phone of a login by "the Android sub device version of LINE".

- Passed: QR login with PIN, `doctor`, `whoami`, `chats` (473),
  `chats --details`, `contacts`, `contacts --blocked`, `contacts --mid`,
  `invites`, `members` (group and room), `messages` with 1:1 and group
  decryption, `messages --page`/`--cursor`, `--resolve-names`, encrypted 1:1
  and group text, reply, mention, non-E2EE `--file` upload and byte-exact
  `download`, `react`/`react --remove`, `unsend`, `contacts block`/`unblock`,
  `read`, `invites accept` and `invites reject`, `watch` for 12 minutes (15 events, one per action, decrypted, increasing
  revisions, no duplicates across 30 s reopens), `TestLiveHistory`,
  `TestLiveWatch`, `TestLiveSecurityMediaFlow`.
- Fixed: 1:1 sends ignored the negotiated `specVersion`; a V1-only peer
  rejected V2 with TalkException 86 (`7cfceae`). Not LEGY-specific.
- LEGY responses carry no `Date` header, so `doctor` skips the clock check.
  OBS responses do carry one.
- `getMessageBoxes` reported 8 active chats for the new device; chats without
  recent activity return no history.
- 80 of 473 chats have no name. LEGY's `getContactsV2` returns them with a
  status but no profile; `getContact` and `getContacts` return a profile for
  only one of them (the rest fail with TalkException 3 `INVALID_STATE` or 9
  `INVALID_MID`). Serving `getBuddyProfile` from per-MID `getContact` cost
  12 s in `chats --details` for one name, so it was not kept; a single batch
  `getContacts` call is the candidate fix.
- A group with no shared key, whose members' keys LINE reported as E2EE
  disabled (`getLastE2EEGroupSharedKey` not found, `getLastE2EEPublicKeys`
  disabled), took a text send over HTTPS/TLS (`encrypted: false`,
  `group_key_registered: false`). A file sent to a 1:1 chat that declares
  files non-E2EE also went over HTTPS/TLS and downloaded byte-exact, and a
  native `--image` send downloaded as the expected JPEG. Two groups of 83
  and 312 members also had no shared key and reported member keys as E2EE
  disabled, so registration (and its code 100 `exceed max member`
  rejection) was not reachable live.
- Album preview thumbnails downloaded from two group album posts, and
  `watch` ran 15 minutes (32 events, including messages from another
  account, increasing revisions, no duplicates).
- `logout` with `AuthService/logoutV2` on `/AS4` returned an error and left
  the session valid. `AuthService/logoutZ` on `/RS4` (linejs; beeper/line's
  fallback) revoked it, so LEGY now sends `logoutZ` only (`cb28451`).
- A group created on the phone already had a shared key when the CLI first
  sent to it, so the encrypted send used that key.
- Email login with phone PIN (`/LF1` keychain and `confirmE2EELogin`) gave a LEGY
  session whose Letter Sealing key decrypted group history and sent an
  encrypted 1:1 message.
- Not run: token refresh (a 7-day check restarted on the email session), an
  encrypted file send (no test chat allows E2EE files), and
  `registerE2EEGroupKey` (needs a keyless group whose members all have
  Letter Sealing keys).

## Open questions

- Whether LEGY sends `x-line-next-access` to rotate V3 tokens; line-cli
  ignores it and relies on refresh. Not seen in the first live run, which
  did not reach a refresh.
- Which other session types a LEGY `ANDROIDSECONDARY` sign-in replaces.
- Whether saved-certificate rejection on LEGY returns the same
  `VERIFICATION_FAILED` (code 2) as an empty certificate. Only the
  empty-certificate case falls back to a PIN.
- beeper/line and linejs moved their operation streams to HTTP/2
  `/PUSH/1/subs`. line-cli keeps `/SYNC4` long polls, pacing replies that make
  no progress. Its global and individual sync cursors restart at zero with
  each stream, which `line watch` reopens every 30 seconds.
- `issueChannelToken` may return the token in field 1 instead of field 5;
  beeper/line falls back to field 1, line-cli reads only field 5.
