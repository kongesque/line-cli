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
- [x] `line login --transport legy`, `LINE_CLI_TRANSPORT`, doctor, completion.
- [ ] Authorized live validation of every command on LEGY.
- [ ] Make LEGY the default before 2027-01-26.
- [ ] Remove the LINE for Chrome transport and LTSM runtime after
      2027-01-26.

Status: implemented behind `--transport legy`; all evidence is synthetic.
No live LEGY traffic has been sent from line-cli.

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
| AuthService | `/AS4` | `logoutV2` (no `logoutZ` fallback: mutations are attempted once). |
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

## Open questions

- Whether LEGY sends `x-line-next-access` to rotate V3 tokens; line-cli
  ignores it and relies on refresh.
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
