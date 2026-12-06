package line

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

var (
	// ErrE2EEDisabled distinguishes explicit capability responses from missing
	// or malformed keys. Callers must not downgrade encryption on the latter.
	ErrE2EEDisabled             = errors.New("letter sealing is explicitly unavailable")
	ErrLoginVerificationExpired = errors.New("LINE login verification expired")
	ErrNoUsableE2EEPublicKey    = errors.New("no usable E2EE public key")
	ErrNoUsableE2EEGroupKey     = errors.New("no usable E2EE group key")
	ErrGroupKeyNotFound         = errors.New("group key not found")
	ErrBuddyNotFound            = errors.New("buddy profile not found")
	ErrContactNotFound          = errors.New("contact not found")
)

const (
	TalkExceptionNotAvailableUser    = 7
	TalkExceptionNotAuthorizedDevice = 8

	talkExceptionDBFailed         = 2
	talkExceptionExcessiveAccess  = 4
	talkExceptionSystemError      = 15
	talkExceptionInternalError    = 20
	talkExceptionMaintenanceError = 33

	// LEGY AccessTokenRefreshException codes (IDL enum P70_g). beeper/line
	// PR #372 treats INVALID_REQUEST as a logged-out session.
	refreshExceptionInvalidRequest = 1000
	refreshExceptionRetryRequired  = 1001

	talkExceptionE2EEUpdateReceiverKey  = 84
	talkExceptionE2EEInvalidVersion     = 86
	talkExceptionE2EESenderDisabled     = 87
	talkExceptionE2EEReceiverDisabled   = 88
	talkExceptionE2EEReceiverNotAllowed = 90
)

// IsE2EEDisabled accepts explicit capability responses only. Unlike the legacy
// IsNoUsable helpers it excludes authentication failures and malformed keys.
func IsE2EEDisabled(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrE2EEDisabled) {
		return true
	}
	var respErr *ResponseError
	if errors.As(err, &respErr) && respErr.Status != 200 && respErr.Status != 400 {
		return false
	}
	msg := protocolMessage(err)
	start := strings.IndexByte(msg, '{')
	if start < 0 {
		return false
	}
	var response struct {
		Code int               `json:"code"`
		Data talkExceptionData `json:"data"`
	}
	if json.Unmarshal([]byte(msg[start:]), &response) != nil || response.Code != 10051 || !strings.EqualFold(response.Data.Name, "TalkException") {
		return false
	}
	return (response.Data.Code == 98 && strings.Contains(strings.ToLower(response.Data.Reason), "member settings off")) ||
		(response.Data.Code == 100 && strings.EqualFold(strings.TrimSpace(response.Data.Reason), "exceed max member"))
}

// IsRefreshRequired returns true when LINE reports that the access token must
// be refreshed before the request can be retried.
func IsRefreshRequired(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(protocolMessage(err))
	return hasJSONCode(msg, 119) ||
		strings.Contains(msg, "access token refresh required") ||
		strings.Contains(msg, "must_refresh_v3_token") || isExceptionCode(err, "TokenAuthException", 4)
}

func IsLoggedOut(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToUpper(protocolMessage(err)), "V3_TOKEN_CLIENT_LOGGED_OUT") ||
		isExceptionCode(err, "AccessTokenRefreshException", refreshExceptionInvalidRequest) ||
		isExceptionCode(err, "TalkException", TalkExceptionNotAvailableUser) ||
		isExceptionCode(err, "TalkException", TalkExceptionNotAuthorizedDevice) ||
		isExceptionCode(err, "TokenAuthException", 3) ||
		IsInvalidSenderKey(err) ||
		IsRequestNeedLogin(err)
}

// LogoutReason returns a safe, bounded classification label when err indicates
// a LINE forced logout or session invalidation, or "" if err is not a logout
// error. It never returns arbitrary raw server text.
func LogoutReason(err error) string {
	if err == nil || !IsLoggedOut(err) {
		return ""
	}
	msg := protocolMessage(err)
	if strings.Contains(strings.ToUpper(msg), "V3_TOKEN_CLIENT_LOGGED_OUT") {
		return "V3_TOKEN_CLIENT_LOGGED_OUT"
	}
	if IsInvalidSenderKey(err) {
		return "INVALID_SENDER_KEY"
	}
	if IsRequestNeedLogin(err) {
		return "REQUEST_NEED_LOGIN"
	}
	if isExceptionCode(err, "AccessTokenRefreshException", refreshExceptionInvalidRequest) {
		return "INVALID_REQUEST"
	}
	if data, ok := parseEnvelopeExceptionData(msg); ok {
		reason := strings.TrimSpace(data.Reason)
		if isSafeEnumToken(reason) {
			return reason
		}
		if strings.EqualFold(data.Name, "TokenAuthException") && data.Code == 3 {
			return "TOKEN_AUTH_LOGGED_OUT"
		}
		if strings.EqualFold(data.Name, "TalkException") && data.Code == TalkExceptionNotAvailableUser {
			return "NOT_AVAILABLE_USER"
		}
		if strings.EqualFold(data.Name, "TalkException") && data.Code == TalkExceptionNotAuthorizedDevice {
			return "AUTHENTICATION_FAILED"
		}
	}
	return "LOGGED_OUT"
}

// IsE2EEGroupMemberMismatch returns true when LINE rejects E2EE group key
// registration with TalkException code 99 (member set/count mismatch).
func IsE2EEGroupMemberMismatch(err error) bool {
	if err == nil {
		return false
	}
	return hasResponseErrorCode(protocolMessage(err)) &&
		isExceptionCode(err, "TalkException", 99)
}

// IsE2EEReceiverKeyRejected returns true when LINE authoritatively rejects an
// E2EE 1:1 send because the receiver's key or E2EE state is incompatible
// (TalkException codes 84, 86, 87, 88, 90, or 83 with explicit "invalid
// receiver key") inside an HTTP 200/400 gateway 10051 envelope. It strictly
// excludes "invalid sender key", which indicates own-key/session invalidation.
func IsE2EEReceiverKeyRejected(err error) bool {
	if err == nil || IsInvalidSenderKey(err) {
		return false
	}
	data, ok := parseAuthoritativeTalkException(err)
	if !ok {
		return false
	}
	switch data.Code {
	case talkExceptionE2EEUpdateReceiverKey,
		talkExceptionE2EEInvalidVersion,
		talkExceptionE2EESenderDisabled,
		talkExceptionE2EEReceiverDisabled,
		talkExceptionE2EEReceiverNotAllowed:
		return true
	case 83:
		return strings.Contains(strings.ToLower(strings.TrimSpace(data.Reason)), "invalid receiver key")
	default:
		return false
	}
}

func parseAuthoritativeTalkException(err error) (talkExceptionData, bool) {
	if err == nil {
		return talkExceptionData{}, false
	}
	var respErr *ResponseError
	if errors.As(err, &respErr) && respErr.Status != 200 && respErr.Status != 400 {
		return talkExceptionData{}, false
	}
	msg := protocolMessage(err)
	start := strings.IndexByte(msg, '{')
	if start < 0 {
		return talkExceptionData{}, false
	}
	var envelope struct {
		Code int               `json:"code"`
		Data talkExceptionData `json:"data"`
	}
	if json.Unmarshal([]byte(msg[start:]), &envelope) != nil {
		return talkExceptionData{}, false
	}
	if envelope.Code != 10051 || !strings.EqualFold(envelope.Data.Name, "TalkException") {
		return talkExceptionData{}, false
	}
	return envelope.Data, true
}

func parseEnvelopeExceptionData(msg string) (talkExceptionData, bool) {
	start := strings.IndexByte(msg, '{')
	if start < 0 {
		return talkExceptionData{}, false
	}
	var envelope struct {
		Data talkExceptionData `json:"data"`
	}
	if json.Unmarshal([]byte(msg[start:]), &envelope) != nil {
		return talkExceptionData{}, false
	}
	return envelope.Data, envelope.Data.Name != "" || envelope.Data.Code != 0 || envelope.Data.Reason != ""
}

func isSafeEnumToken(s string) bool {
	if len(s) < 2 || len(s) > 64 {
		return false
	}
	hasLetter := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			hasLetter = true
			continue
		}
		if (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return hasLetter
}

func IsInvalidSenderKey(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(protocolMessage(err))
	return hasResponseErrorCode(msg) &&
		strings.Contains(msg, "talkexception") &&
		hasJSONCode(msg, 83) &&
		strings.Contains(msg, "invalid sender key")
}

func IsRequestNeedLogin(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(protocolMessage(err))
	return strings.Contains(msg, "request_need_login") ||
		hasJSONCode(msg, 10004)
}

func IsUnauthorizedStatus(err error) bool {
	if err == nil {
		return false
	}
	var response *ResponseError
	if errors.As(err, &response) && (response.Status == 401 || response.Status == 403) {
		return true
	}
	msg := strings.ToLower(protocolMessage(err))
	return strings.Contains(msg, "api error 401") ||
		strings.Contains(msg, "api error 403") ||
		strings.Contains(msg, "http 401") ||
		strings.Contains(msg, "http 403") ||
		strings.Contains(msg, "sse error: 401") ||
		strings.Contains(msg, "sse error: 403") ||
		strings.Contains(msg, "obs upload failed (401)") ||
		strings.Contains(msg, "obs upload failed (403)") ||
		strings.Contains(msg, "obs object info failed (401)") ||
		strings.Contains(msg, "obs object info failed (403)") ||
		strings.Contains(msg, "obs download failed (401)") ||
		strings.Contains(msg, "obs download failed (403)")
}

func IsAuthError(err error) bool {
	return IsRefreshRequired(err) || IsLoggedOut(err) || IsUnauthorizedStatus(err) || IsRefreshRejected(err) ||
		isExceptionCode(err, "TokenAuthException", 1) || isExceptionCode(err, "TokenAuthException", 2)
}

// refreshRejectedError marks an explicit error reply from the token-refresh
// endpoint: the saved refresh credential cannot renew access, and repeating
// the same request will not help. It is not a forced-logout signal; IsLoggedOut
// still recognizes those codes through the wrapped ResponseError.
type refreshRejectedError struct{ cause *ResponseError }

func (e *refreshRejectedError) Error() string {
	return "LINE rejected token refresh: " + e.cause.Error()
}
func (e *refreshRejectedError) Unwrap() error { return e.cause }

// refreshFailure classifies token-refresh request errors. HTTP 400/401/403 and
// HTTP 200 error envelopes are rejections (for example HTTP 400 with gateway
// code 10201, kongesque/line-cli#29). Timeouts, 408/429, 5xx, and transport
// failures stay retryable, and other statuses stay unclassified.
func refreshFailure(err error) error {
	var response *ResponseError
	if !errors.As(err, &response) {
		return err
	}
	switch response.Status {
	case 200, 400, 401, 403:
		return &refreshRejectedError{cause: response}
	}
	return err
}

// IsRefreshRejected reports that LINE answered a token refresh with an explicit
// rejection. Only RefreshAccessTokenContext produces it, so errors from other
// endpoints never match.
func IsRefreshRejected(err error) bool {
	var rejected *refreshRejectedError
	return errors.As(err, &rejected)
}

// IsGroupKeyNotFound returns true when the error is specifically an
// authoritative TalkException code 5 ("not found") inside an HTTP 200/400
// gateway 10051 envelope (or ErrGroupKeyNotFound) from getE2EEGroupSharedKey /
// getLastE2EEGroupSharedKey — meaning no group key has been registered yet,
// while E2EE is supported. Non-200/400 gateway errors never match.
func IsGroupKeyNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrGroupKeyNotFound) {
		return true
	}
	var respErr *ResponseError
	if errors.As(err, &respErr) && respErr.Status != 200 && respErr.Status != 400 {
		return false
	}
	if data, ok := parseAuthoritativeTalkException(err); ok {
		return data.Code == 5
	}
	msg := strings.ToLower(protocolMessage(err))
	return strings.Contains(msg, "group key not found: not found")
}

// IsNoUsableE2EEGroupKey returns true when a group has no shared E2EE key
// (at least one member has Letter Sealing disabled).
func IsNoUsableE2EEGroupKey(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrNoUsableE2EEGroupKey) {
		return true
	}
	// LEGY reports authentication failures as TalkException code 1 with
	// HTTP 401; they are never a missing group key.
	if IsUnauthorizedStatus(err) {
		return false
	}
	msg := strings.ToLower(protocolMessage(err))
	if strings.Contains(msg, "no group key found") ||
		strings.Contains(msg, "no group shared key returned") {
		return true
	}
	// Detect TalkException codes in raw API error strings (HTTP 400 with code 10051).
	// Code 98 = member has LS off; Code 1 = auth failed;
	// Code 100 "exceed max member" = the group is too large for key registration.
	// NOTE: Code 5 "not found" is handled by IsGroupKeyNotFound (auto-register), NOT here.
	if hasResponseErrorCode(msg) && strings.Contains(msg, "talkexception") {
		if strings.Contains(msg, "\"code\":98,") || strings.Contains(msg, "\"code\":98}") ||
			strings.Contains(msg, "\"code\":1,") || strings.Contains(msg, "\"code\":1}") ||
			(hasJSONCode(msg, 100) && (strings.Contains(msg, `"reason":"exceed max member"`) ||
				strings.Contains(msg, `"reason": "exceed max member"`))) {
			return true
		}
	}
	return false
}

type talkExceptionData struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Code    int    `json:"code"`
	Reason  string `json:"reason"`
}

// IsTalkExceptionNotFound returns true when LINE wraps a TalkException code 5
// "not found" response. Callers must interpret the method context themselves:
// the same code can mean different missing resources for different Talk APIs.
func IsTalkExceptionNotFound(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(protocolMessage(err))
	return hasResponseErrorCode(msg) &&
		strings.Contains(msg, "talkexception") &&
		(strings.Contains(msg, "\"code\":5,") ||
			strings.Contains(msg, "\"code\":5}") ||
			strings.Contains(msg, "\"code\": 5,")) &&
		(strings.Contains(msg, "\"reason\":\"not found\"") ||
			strings.Contains(msg, "\"reason\": \"not found\""))
}

// IsBuddyEndpointUnavailable returns true when the LINE Chrome gateway rejects
// BuddyService/getBuddyProfile with HTTP 404 (e.g. gateway code 10001),
// indicating that the endpoint is not exposed on the gateway. Transient and
// authentication errors never match.
func IsBuddyEndpointUnavailable(err error) bool {
	if err == nil || IsAuthError(err) || IsTransientError(err) {
		return false
	}
	var response *ResponseError
	if !errors.As(err, &response) {
		return false
	}
	return response.Status == 404 && (response.code == 10001 || response.code == 0)
}

// IsBuddyNotFound returns true when BuddyService/getBuddyProfile indicates that
// the target MID is not an official/business account. Transient and auth errors
// never match.
func IsBuddyNotFound(err error) bool {
	if err == nil || IsAuthError(err) || IsTransientError(err) {
		return false
	}
	if errors.Is(err, ErrBuddyNotFound) || IsTalkExceptionNotFound(err) || IsBuddyEndpointUnavailable(err) {
		return true
	}
	msg := protocolMessage(err)
	if !hasResponseErrorCode(msg) {
		return false
	}
	return isExceptionCode(err, "TalkException", 5) ||
		isExceptionCode(err, "TalkException", 35) ||
		isExceptionCode(err, "BuddyException", 5)
}

// IsTalkExceptionIllegalArgument returns true when LINE rejects an RPC
// parameter with TalkException code 0 (ILLEGAL_ARGUMENT).
func IsTalkExceptionIllegalArgument(err error) bool {
	if err == nil || IsAuthError(err) || IsTransientError(err) {
		return false
	}
	return hasResponseErrorCode(protocolMessage(err)) &&
		isExceptionCode(err, "TalkException", 0)
}

// IsContactNotFound returns true when LINE reports that a contact lookup
// (by userid or phone number) matched no available user. Transient and auth
// errors never match.
func IsContactNotFound(err error) bool {
	if err == nil || IsAuthError(err) || IsTransientError(err) {
		return false
	}
	if errors.Is(err, ErrContactNotFound) || IsTalkExceptionNotFound(err) {
		return true
	}
	msg := protocolMessage(err)
	if !hasResponseErrorCode(msg) {
		return false
	}
	return isExceptionCode(err, "TalkException", 5) ||
		isExceptionCode(err, "TalkException", 35)
}

// IsNotAMemberError returns true when the API reports the user is not a member of a chat.
func IsNotAMemberError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(protocolMessage(err))
	return hasResponseErrorCode(msg) &&
		strings.Contains(msg, "talkexception") &&
		strings.Contains(msg, "\"code\":10,") &&
		strings.Contains(msg, "not a member")
}

func IsInvalidPaidReactionType(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(protocolMessage(err))
	return hasResponseErrorCode(msg) &&
		strings.Contains(msg, "invalid paidreactiontype in reactiontype")
}

func hasResponseErrorCode(msg string) bool {
	return strings.Contains(msg, "\"code\":10051") ||
		strings.Contains(msg, "\"code\": 10051") ||
		strings.Contains(msg, "code 10051")
}

func hasJSONCode(msg string, code int) bool {
	value := strconv.Itoa(code)
	for _, prefix := range []string{`"code":`, `"code": `} {
		codeStart := prefix + value
		for _, suffix := range []string{",", "}", " ", "\t", "\r", "\n"} {
			if strings.Contains(msg, codeStart+suffix) {
				return true
			}
		}
	}
	return false
}

func isNoUsableE2EEGroupKeyTalkException(message string, data talkExceptionData) bool {
	if !strings.EqualFold(message, "RESPONSE_ERROR") || !strings.EqualFold(data.Name, "TalkException") {
		return false
	}
	// Error 5 "not found" = no group shared key exists
	// Error 98 "member settings off" = at least one member has LS disabled
	// Error 100 "exceed max member" = the group is too large for key registration
	return (data.Code == 5 && strings.EqualFold(data.Reason, "not found")) ||
		(data.Code == 98 && strings.Contains(strings.ToLower(data.Reason), "member settings off")) ||
		(data.Code == 100 && strings.EqualFold(strings.TrimSpace(data.Reason), "exceed max member"))
}

func parseTalkExceptionData(raw json.RawMessage) talkExceptionData {
	var data talkExceptionData
	_ = json.Unmarshal(raw, &data)
	return data
}

func parseE2EEGroupKeyError(method, message string, rawData json.RawMessage) error {
	talk := parseTalkExceptionData(rawData)
	if isNoUsableE2EEGroupKeyTalkException(message, talk) {
		if talk.Code == 5 {
			return fmt.Errorf("%w: %s", ErrGroupKeyNotFound, talk.Reason)
		}
		return fmt.Errorf("%w: %w: %s", ErrNoUsableE2EEGroupKey, ErrE2EEDisabled, talk.Reason)
	}
	return fmt.Errorf("%s failed: %s", method, message)
}

// ResponseError retains protocol evidence privately; its printable form never
// exposes server bodies, which may include credentials or message contents.
type ResponseError struct {
	Status int
	code   int
	body   string
}

func (e *ResponseError) Error() string {
	return fmt.Sprintf("LINE response error (HTTP %d, code %d)", e.Status, e.code)
}

func responseError(status int, body []byte) error {
	var envelope struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(body, &envelope)
	if status == 200 && envelope.Code == 0 {
		return nil
	}
	return &ResponseError{Status: status, code: envelope.Code, body: string(body)}
}

func protocolMessage(err error) string {
	var response *ResponseError
	var msg string
	if errors.As(err, &response) {
		msg = response.body
	} else {
		msg = err.Error()
	}
	// Normalize insignificant JSON whitespace before inspecting protocol codes.
	if start := strings.IndexByte(msg, '{'); start >= 0 {
		var compact bytes.Buffer
		if json.Compact(&compact, []byte(msg[start:])) == nil {
			return msg[:start] + compact.String()
		}
	}
	return msg
}

// IsTransientError is used only for read-only key fetches and token refresh.
// Mutations never use it.
func IsTransientError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || IsAuthError(err) {
		return false
	}
	var response *ResponseError
	if errors.As(err, &response) {
		if response.Status == 408 || response.Status == 429 || (response.Status >= 500 && response.Status <= 599) {
			return true
		}
		if isExceptionCode(err, "AccessTokenRefreshException", refreshExceptionRetryRequired) {
			return true
		}
		if talk, ok := parseAuthoritativeTalkException(err); ok {
			switch talk.Code {
			case talkExceptionDBFailed,
				talkExceptionExcessiveAccess,
				talkExceptionSystemError,
				talkExceptionInternalError,
				talkExceptionMaintenanceError:
				return true
			}
		}
		return false
	}
	var network net.Error
	return errors.As(err, &network) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
}

// Service codes are meaningful only in their exception namespace. Gateway
// RESPONSE_ERROR (10051) alone is not an authentication failure.
func isExceptionCode(err error, name string, code int) bool {
	if err == nil {
		return false
	}
	msg := protocolMessage(err)
	start := strings.IndexByte(msg, '{')
	if start < 0 {
		return false
	}
	var envelope struct {
		Data talkExceptionData `json:"data"`
	}
	if json.Unmarshal([]byte(msg[start:]), &envelope) != nil {
		return false
	}
	return strings.EqualFold(envelope.Data.Name, name) && envelope.Data.Code == code
}

// IsAuthoritativeRejection deliberately accepts only typed authentication
// rejections. Generic gateway errors, timeouts, and message text are not proof
// that a mutation had no effect. Other service exceptions remain unknown.
func IsAuthoritativeRejection(err error) bool {
	var response *ResponseError
	if !errors.As(err, &response) {
		return false
	}
	if response.Status == 401 || response.Status == 403 {
		return true
	}
	if response.Status != 200 && response.Status != 400 {
		return false
	}
	var envelope struct {
		Code int               `json:"code"`
		Data talkExceptionData `json:"data"`
	}
	if json.Unmarshal([]byte(response.body), &envelope) != nil {
		return false
	}
	if envelope.Code == 119 || envelope.Code == 10004 {
		return true
	}
	if envelope.Code != 10051 {
		return false
	}
	return (envelope.Data.Name == "TokenAuthException" && (envelope.Data.Code == 3 || envelope.Data.Code == 4)) ||
		(envelope.Data.Name == "TalkException" && (envelope.Data.Code == 8 || envelope.Data.Code == 83 && strings.EqualFold(envelope.Data.Reason, "invalid sender key")))
}

// mutationResponse requires an explicit success envelope, including for void
// methods. A malformed/missing receipt cannot establish remote success.
func mutationResponse(body []byte) error {
	var envelope struct {
		Code *int `json:"code"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return requestFailure("response_envelope", err)
	}
	if envelope.Code == nil {
		return requestFailure("response_envelope", errors.New("missing response code"))
	}
	return responseError(200, body)
}
