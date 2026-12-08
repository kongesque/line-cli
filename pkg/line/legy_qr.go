package line

// LEGY QR login. LINE 26 Android secondary logins use createQrCodeForSecure
// and echo its nonce in qrCodeLoginV2ForSecure (beeper/line PR #372;
// evex-dev/linejs login/mod.ts, from LINE Android 26.6.2 oc4.i and oc4.p).
// Results are mapped onto the same QR types and errors as the gateway flow.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/kongesque/line-cli/pkg/thrift"
)

const (
	legyQRDefaultPollCount    = 12
	legyQRDefaultPollInterval = 30
	legyQRInvalidContext      = 100
)

func sessionArg(sessionID string, extra ...thrift.Field) []thrift.Field {
	fields := append([]thrift.Field{{ID: 1, Type: thrift.TypeString, Value: sessionID}}, extra...)
	return []thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: fields}}
}

// legyQRCall makes one QR login call. A non-zero wait uses the long-poll
// endpoint with the session as its access token.
func (c *Client) legyQRCall(ctx context.Context, method, sessionID string, wait time.Duration, fields []thrift.Field) (thrift.Struct, error) {
	call := legyCall{path: legyQRLoginPath, method: method, fields: fields, access: "-"}
	if wait > 0 {
		call.path = legyQRLoginPollPath
		call.access = sessionID
		call.headers = map[string]string{"x-lst": strconv.FormatInt(wait.Milliseconds(), 10)}
	}
	call.client = c.qrHTTPClient(wait)
	reply, err := c.callLEGY(ctx, call, "SecondaryQrCodeException")
	if err == nil {
		return reply, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var response *ResponseError
	if errors.As(err, &response) {
		if response.Status == http.StatusGone || response.Status == http.StatusRequestTimeout {
			return nil, &QRServiceError{Method: method, HTTPStatus: response.Status, Code: gatewayResponseHTTPError, StatusCode: http.StatusGone}
		}
		if response.code != 0 {
			qrErr := parseQREnvelope(method, response.Status, []byte(response.body), nil)
			// INVALID_CONTEXT (100) ends a long poll like 410; beeper/line
			// PR #372 treats it as expiry.
			var service *QRServiceError
			if wait > 0 && errors.As(qrErr, &service) && service.ServiceCode != nil && *service.ServiceCode == legyQRInvalidContext {
				return nil, &QRServiceError{Method: method, HTTPStatus: response.Status, Code: gatewayResponseHTTPError, StatusCode: http.StatusGone}
			}
			return nil, qrErr
		}
		return nil, &QRServiceError{Method: method, HTTPStatus: response.Status}
	}
	return nil, qrIOError(ctx, err)
}

func (c *Client) legyBeginQRLogin(ctx context.Context) (*QRChallenge, error) {
	reply, err := c.legyQRCall(ctx, "createSession", "", 0, nil)
	if err != nil {
		return nil, err
	}
	sessionID := reply.Struct(0).Str(1)
	if sessionID == "" {
		return nil, errors.New("QR createSession returned no session ID")
	}
	reply, err = c.legyQRCall(ctx, "createQrCodeForSecure", "", 0, sessionArg(sessionID))
	if err != nil {
		return nil, err
	}
	qr := reply.Struct(0)
	callback := qr.Str(1)
	u, err := url.Parse(callback)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil {
		return nil, errors.New("QR createQrCodeForSecure returned an invalid callback URL")
	}
	count, interval := int(qr.I32(2)), int(qr.I32(3))
	if !qr.Has(2) {
		count = legyQRDefaultPollCount
	}
	if !qr.Has(3) {
		interval = legyQRDefaultPollInterval
	}
	if err := validateQRPollParams(interval, count); err != nil {
		return nil, err
	}
	c.qrSession, c.qrNonce = sessionID, qr.Str(4)
	return &QRChallenge{AuthSessionID: sessionID, CallbackURL: callback, LongPollIntervalSec: interval, LongPollMaxCount: count}, nil
}

// legyWaitForQRScan repeats expired long polls up to the advertised count,
// with the gateway flow's backoff so an immediate expiry cannot spin.
func (c *Client) legyWaitForQRScan(ctx context.Context, challenge *QRChallenge, sleep func(context.Context, time.Duration) error) error {
	wait := time.Duration(challenge.LongPollIntervalSec) * time.Second
	delay := qrRetryInitialDelay
	for attempt := range challenge.LongPollMaxCount {
		_, err := c.legyQRCall(ctx, "checkQrCodeVerified", challenge.AuthSessionID, wait, sessionArg(challenge.AuthSessionID))
		if err == nil || !isQRWrappedExpiry(err) {
			return err
		}
		if attempt+1 == challenge.LongPollMaxCount {
			break
		}
		if err := sleep(ctx, delay); err != nil {
			return err
		}
		delay = min(delay*2, qrRetryMaxDelay)
	}
	return ErrQRCodeExpired
}

func (c *Client) legyVerifyQRCertificate(ctx context.Context, sessionID, certificate string) error {
	var extra []thrift.Field
	if certificate != "" {
		extra = append(extra, thrift.Field{ID: 2, Type: thrift.TypeString, Value: certificate})
	}
	_, err := c.legyQRCall(ctx, "verifyCertificate", sessionID, 0, sessionArg(sessionID, extra...))
	return err
}

func (c *Client) legyCreateQRPin(ctx context.Context, sessionID string) (string, error) {
	reply, err := c.legyQRCall(ctx, "createPinCode", "", 0, sessionArg(sessionID))
	if err != nil {
		return "", err
	}
	pin := reply.Struct(0).Str(1)
	if pin == "" {
		return "", errors.New("QR createPinCode returned no PIN")
	}
	return pin, nil
}

func (c *Client) legyWaitForQRPin(ctx context.Context, sessionID string) error {
	_, err := c.legyQRCall(ctx, "checkPinCodeVerified", sessionID, qrPinLongPollWait, sessionArg(sessionID))
	if isQRWrappedExpiry(err) {
		return ErrQRPinTimeout
	}
	return err
}

func (c *Client) legyCompleteQRLogin(ctx context.Context, sessionID string) (*LoginResult, error) {
	approved := false
	fail := func(dispatched bool, err error) (*LoginResult, error) {
		return nil, &QRCompleteError{Dispatched: dispatched, Approved: approved, err: err}
	}
	dev := c.device()
	method, extra := "qrCodeLoginV2", []thrift.Field{
		{ID: 2, Type: thrift.TypeString, Value: dev.SystemName},
		{ID: 3, Type: thrift.TypeString, Value: dev.ModelName},
		{ID: 4, Type: thrift.TypeBool, Value: true},
	}
	if c.qrSession == sessionID && c.qrNonce != "" {
		method = "qrCodeLoginV2ForSecure"
		extra = append(extra, thrift.Field{ID: 5, Type: thrift.TypeString, Value: c.qrNonce})
	}
	if err := ctx.Err(); err != nil {
		return fail(false, err)
	}
	reply, err := c.legyQRCall(ctx, method, "", 0, sessionArg(sessionID, extra...))
	if err != nil {
		return fail(true, err)
	}
	st := reply.Struct(0)
	token := legyTokenV3(st.Struct(3))
	if token == nil || token.AccessToken == "" {
		return fail(true, errors.New("QR final login returned no access token"))
	}
	approved = true
	// metaData is field 10 in the older IDL and field 6 in LINE 26's
	// QrCodeLoginV2Response; nested e2eeInfo JSON is also accepted.
	meta := map[string]string{}
	for _, id := range []int16{6, 10} {
		for k, v := range st.StringMap(id) {
			if _, set := meta[k]; !set {
				meta[k] = v
			}
		}
	}
	res := &LoginResult{Certificate: st.Str(1), Mid: st.Str(4), TokenV3IssueResult: token, AuthToken: token.AccessToken}
	applyQRE2EEMeta(res, meta)
	if code, ok := meta["errorCode"]; (ok && code != "SUCCESS") || !validQRKeyMaterial(res) {
		return fail(true, &QRMetadataError{
			MetaData: qrMapState(len(meta) > 0), ErrorCode: qrCodeState(meta),
			KeyID: qrStringState(res.E2EEKeyID), PublicKey: qrStringState(res.E2EEPublicKey),
			EncryptedKeyChain: qrStringState(res.EncryptedKeyChain), E2EEVersion: qrStringState(res.E2EEVersion),
		})
	}
	return res, nil
}

func validQRKeyMaterial(res *LoginResult) bool {
	pub, pubErr := decodeStdBase64(res.E2EEPublicKey)
	chain, chainErr := decodeStdBase64(res.EncryptedKeyChain)
	return pubErr == nil && len(pub) >= 32 && chainErr == nil && len(chain) > 0 && res.E2EEKeyID != ""
}

func qrMapState(present bool) string {
	if present {
		return "present"
	}
	return "absent"
}

func qrStringState(v string) string {
	if v == "" {
		return "absent"
	}
	return "present"
}

func qrCodeState(meta map[string]string) string {
	code, ok := meta["errorCode"]
	switch {
	case !ok:
		return "absent"
	case code == "SUCCESS":
		return "SUCCESS"
	}
	return "other"
}

// applyQRE2EEMeta reads Letter Sealing fields from QR metadata, including a
// nested e2eeInfo JSON object (beeper/line PR #372).
func applyQRE2EEMeta(res *LoginResult, meta map[string]string) {
	res.EncryptedKeyChain = meta["encryptedKeyChain"]
	res.E2EEPublicKey = meta["publicKey"]
	res.E2EEVersion = meta["e2eeVersion"]
	res.E2EEKeyID = meta["keyId"]
	raw := meta["e2eeInfo"]
	if raw == "" || (res.EncryptedKeyChain != "" && res.E2EEPublicKey != "") {
		return
	}
	var nested map[string]any
	if jsonUnmarshalString(raw, &nested) != nil {
		return
	}
	str := func(key string) string {
		switch v := nested[key].(type) {
		case string:
			return v
		case float64:
			return strconv.FormatInt(int64(v), 10)
		}
		return ""
	}
	if res.EncryptedKeyChain == "" {
		res.EncryptedKeyChain = str("encryptedKeyChain")
	}
	if res.E2EEPublicKey == "" {
		res.E2EEPublicKey = str("publicKey")
	}
	if res.E2EEVersion == "" {
		res.E2EEVersion = str("e2eeVersion")
	}
	if res.E2EEKeyID == "" {
		res.E2EEKeyID = str("keyId")
	}
}

func legyTokenV3(st thrift.Struct) *TokenV3IssueResult {
	if st == nil {
		return nil
	}
	res := &TokenV3IssueResult{
		AccessToken:             st.Str(1),
		RefreshToken:            st.Str(2),
		DurationUntilRefreshSec: fmt.Sprint(st.I64(3)),
		LoginSessionID:          st.Str(5),
		TokenIssueTimeEpochSec:  fmt.Sprint(st.I64(6)),
	}
	res.RefreshApiRetryPolicy = legyRetryPolicy(st.Struct(4))
	return res
}

func decodeStdBase64(s string) ([]byte, error) { return base64.StdEncoding.DecodeString(s) }

func jsonUnmarshalString(s string, v any) error { return json.Unmarshal([]byte(s), v) }
