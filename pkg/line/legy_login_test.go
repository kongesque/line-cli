package line

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	gen "github.com/kongesque/line-cli/pkg"
	"github.com/kongesque/line-cli/pkg/thrift"
)

// legyHandler answers LEGY calls by path and method.
type legyHandler func(t *testing.T, req *http.Request, method string, args thrift.Struct) (int, []thrift.Field, []byte)

func newLEGYFlowClient(t *testing.T, handle legyHandler) *Client {
	c := NewClient("")
	c.Transport = TransportLEGY
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if !strings.HasPrefix(req.URL.String(), LEGYBaseURL) {
			t.Errorf("request left LEGY: %s", req.URL)
		}
		if req.Header.Get("x-hmac") != "" || req.Header.Get("x-line-chrome-version") != "" {
			t.Error("Chrome gateway headers on a LEGY request")
		}
		var method string
		var args thrift.Struct
		if req.Method == http.MethodPost {
			body, _ := io.ReadAll(req.Body)
			var err error
			if method, _, args, err = thrift.ReadMessage(body); err != nil {
				t.Fatalf("bad call to %s: %v", req.URL.Path, err)
			}
		}
		status, fields, raw := handle(t, req, method, args)
		if raw == nil && status == http.StatusOK {
			var err error
			if raw, err = thrift.WriteMessage(method, thrift.MessageReply, 0, fields); err != nil {
				t.Fatal(err)
			}
		}
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(raw))}, nil
	})}
	return c
}

func TestLEGYEmailLogin(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	syntheticModulus := hex.EncodeToString(key.N.Bytes())
	var calls []string
	var gotSecret []byte
	c := newLEGYFlowClient(t, func(t *testing.T, req *http.Request, method string, args thrift.Struct) (int, []thrift.Field, []byte) {
		calls = append(calls, req.URL.Path+" "+method)
		switch req.URL.Path + " " + method {
		case "/api/v4/TalkService.do getRSAKeyInfo":
			if req.Header.Get("x-line-access") != "" || args.I32(2) != 1 {
				t.Errorf("RSA call: access=%q provider=%d", req.Header.Get("x-line-access"), args.I32(2))
			}
			return 200, success(thrift.TypeStruct, []thrift.Field{
				{ID: 1, Type: thrift.TypeString, Value: "keynm"},
				{ID: 2, Type: thrift.TypeString, Value: syntheticModulus},
				{ID: 3, Type: thrift.TypeString, Value: "10001"},
				{ID: 4, Type: thrift.TypeString, Value: "session-key"},
			}), nil
		case "/api/v4p/rs loginV2":
			r := args.Struct(2)
			if r.I32(1) == 2 {
				gotSecret = r.Bytes(10)
				if r.Str(3) != "keynm" || r.Str(4) == "" || r.Str(7) != "ANDROIDSECONDARY" || r.Str(12) != "Pixel 8" || !r.Bool(5) || r.Has(8) || r.Has(9) {
					t.Errorf("email loginV2 request = %#v", r)
				}
				return 200, success(thrift.TypeStruct, []thrift.Field{{ID: 3, Type: thrift.TypeString, Value: "verifier-1"}}), nil
			}
			if r.I32(1) != 1 || r.Str(9) != "verifier-2" || r.Has(10) || !r.Has(3) || !r.Has(4) {
				t.Errorf("verifier loginV2 request = %#v", r)
			}
			return 200, success(thrift.TypeStruct, []thrift.Field{
				{ID: 2, Type: thrift.TypeString, Value: "cert"},
				{ID: 9, Type: thrift.TypeStruct, Value: []thrift.Field{
					{ID: 1, Type: thrift.TypeString, Value: "access-v3"},
					{ID: 2, Type: thrift.TypeString, Value: "refresh-v3"},
					{ID: 3, Type: thrift.TypeI64, Value: int64(86400)},
					{ID: 6, Type: thrift.TypeI64, Value: int64(1700000000)},
				}},
			}), nil
		case "/LF1 ":
			if req.Method != http.MethodGet || req.Header.Get("x-line-access") != "verifier-1" || req.Header.Get("x-lst") != "110000" {
				t.Errorf("LF1 poll headers = %v", req.Header)
			}
			return 200, nil, []byte(`{"result":{"metadata":{"encryptedKeyChain":"AAAAAAAAAAAAAAAAAAAAAA==","publicKey":"` +
				base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9}, 32)) + `","keyId":"7","e2eeVersion":"1"}}}`)
		case "/api/v4p/rs confirmE2EELogin":
			if args.Str(1) != "verifier-1" || len(args.Bytes(2)) != 16 {
				t.Errorf("confirm args = %#v", args)
			}
			return 200, success(thrift.TypeString, "verifier-2"), nil
		}
		t.Fatalf("unexpected call %s %s", req.URL.Path, method)
		return 0, nil, nil
	})
	defer func() { _ = gen.GetGoRunner().ClearLoginKey() }()
	res, err := c.Login("user@example.invalid", "synthetic-password", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Verifier != "verifier-1" || res.Pin == "" || len(gotSecret) != 32 {
		t.Fatalf("login result = %+v secret=%d", res, len(gotSecret))
	}
	final, err := c.WaitForLogin(res.Verifier, false)
	if err != nil {
		t.Fatal(err)
	}
	if final.AuthToken != "access-v3" || final.TokenV3IssueResult.RefreshToken != "refresh-v3" ||
		final.TokenV3IssueResult.DurationUntilRefreshSec != "86400" || final.E2EEKeyID != "7" || final.Certificate != "cert" {
		t.Fatalf("final = %+v", final)
	}
	want := []string{"/api/v4/TalkService.do getRSAKeyInfo", "/api/v4p/rs loginV2", "/LF1 ", "/api/v4p/rs confirmE2EELogin", "/api/v4p/rs loginV2"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls = %v", calls)
	}
}

func TestLEGYLoginPollExpiry(t *testing.T) {
	c := newLEGYFlowClient(t, func(*testing.T, *http.Request, string, thrift.Struct) (int, []thrift.Field, []byte) {
		return http.StatusGone, nil, nil
	})
	if _, err := c.WaitForLogin("v", false); !errors.Is(err, ErrLoginVerificationExpired) {
		t.Fatalf("err = %v", err)
	}
}

func TestLEGYTokenRefresh(t *testing.T) {
	reply := func(fields []thrift.Field) legyHandler {
		return func(t *testing.T, req *http.Request, method string, args thrift.Struct) (int, []thrift.Field, []byte) {
			if req.URL.Path != "/EXT/auth/tokenrefresh/v1" || method != "refresh" || args.Struct(1).Str(1) != "refresh-1" {
				t.Errorf("refresh call = %s %s %#v", req.URL.Path, method, args)
			}
			return 200, fields, nil
		}
	}
	c := newLEGYFlowClient(t, reply(success(thrift.TypeStruct, []thrift.Field{
		{ID: 1, Type: thrift.TypeString, Value: "access-2"},
		{ID: 2, Type: thrift.TypeI64, Value: int64(3600)},
		{ID: 3, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 1, Type: thrift.TypeI64, Value: int64(500)}, {ID: 3, Type: thrift.TypeDouble, Value: 1.5}}},
		{ID: 4, Type: thrift.TypeI64, Value: int64(1700000000)},
		{ID: 5, Type: thrift.TypeString, Value: "refresh-2"},
	})))
	tok, err := c.RefreshAccessTokenContext(context.Background(), "refresh-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "access-2" || tok.RefreshToken != "refresh-2" || tok.DurationUntilRefreshSec != "3600" ||
		tok.TokenIssueTimeEpochSec != "1700000000" || tok.RefreshApiRetryPolicy.InitialDelayInMillis != "500" || tok.RefreshApiRetryPolicy.Multiplier != 1.5 {
		t.Fatalf("token = %+v", tok)
	}
	exception := func(code int32) error {
		c := newLEGYFlowClient(t, reply([]thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: []thrift.Field{
			{ID: 1, Type: thrift.TypeI32, Value: code},
			{ID: 2, Type: thrift.TypeI64, Value: int64(99)},
		}}}))
		_, err := c.RefreshAccessTokenContext(context.Background(), "refresh-1", 0)
		return err
	}
	if err := exception(1000); !IsLoggedOut(err) || !IsRefreshRejected(err) || LogoutReason(err) != "INVALID_REQUEST" {
		t.Errorf("1000: loggedOut=%t rejected=%t reason=%q", IsLoggedOut(err), IsRefreshRejected(err), LogoutReason(err))
	}
	if err := exception(1001); !IsTransientError(err) || IsLoggedOut(err) {
		t.Errorf("1001: transient=%t", IsTransientError(err))
	}
}

func TestLEGYQRLogin(t *testing.T) {
	var calls []string
	scanPolls := 0
	keyChain := base64.StdEncoding.EncodeToString(make([]byte, 32))
	serverPub := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{5}, 32))
	c := newLEGYFlowClient(t, func(t *testing.T, req *http.Request, method string, args thrift.Struct) (int, []thrift.Field, []byte) {
		calls = append(calls, method)
		session := args.Struct(1).Str(1)
		poll := req.URL.Path == "/acct/lp/lgn/sq/v1"
		if method != "createSession" && session != "sq-1" {
			t.Errorf("%s session = %q", method, session)
		}
		if poll != (method == "checkQrCodeVerified" || method == "checkPinCodeVerified") {
			t.Errorf("%s used %s", method, req.URL.Path)
		}
		if poll && req.Header.Get("x-line-access") != "sq-1" {
			t.Errorf("%s poll access = %q", method, req.Header.Get("x-line-access"))
		}
		if !poll && req.Header.Get("x-line-access") != "" {
			t.Errorf("%s sent an access token", method)
		}
		switch method {
		case "createSession":
			if len(args) != 0 {
				t.Errorf("createSession args = %#v", args)
			}
			return 200, success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeString, Value: "sq-1"}}), nil
		case "createQrCodeForSecure":
			return 200, success(thrift.TypeStruct, []thrift.Field{
				{ID: 1, Type: thrift.TypeString, Value: "https://line.me/R/au/lgn/sq/sq-1?x=1"},
				{ID: 2, Type: thrift.TypeI32, Value: int32(3)},
				{ID: 3, Type: thrift.TypeI32, Value: int32(30)},
				{ID: 4, Type: thrift.TypeString, Value: "nonce-1"},
			}), nil
		case "checkQrCodeVerified":
			if req.Header.Get("x-lst") != "30000" {
				t.Errorf("x-lst = %q", req.Header.Get("x-lst"))
			}
			scanPolls++
			if scanPolls == 1 {
				return http.StatusGone, nil, nil
			}
			return 200, nil, nil
		case "verifyCertificate":
			if args.Struct(1).Has(2) {
				t.Error("empty certificate was sent")
			}
			return 200, []thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 1, Type: thrift.TypeI32, Value: int32(2)}}}}, nil
		case "createPinCode":
			return 200, success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeString, Value: "012345"}}), nil
		case "checkPinCodeVerified":
			return 200, nil, nil
		case "qrCodeLoginV2ForSecure":
			r := args.Struct(1)
			if r.Str(2) != "Android OS" || r.Str(3) != "Pixel 8" || !r.Bool(4) || r.Str(5) != "nonce-1" {
				t.Errorf("final request = %#v", r)
			}
			return 200, success(thrift.TypeStruct, []thrift.Field{
				{ID: 1, Type: thrift.TypeString, Value: "qr-cert"},
				{ID: 3, Type: thrift.TypeStruct, Value: []thrift.Field{
					{ID: 1, Type: thrift.TypeString, Value: "access"},
					{ID: 2, Type: thrift.TypeString, Value: "refresh"},
					{ID: 3, Type: thrift.TypeI64, Value: int64(60)},
				}},
				{ID: 4, Type: thrift.TypeString, Value: "u-self"},
				{ID: 6, Type: thrift.TypeMap, Value: thrift.Map{KeyType: thrift.TypeString, ValType: thrift.TypeString, Entries: []thrift.MapEntry{
					{Key: "errorCode", Value: "SUCCESS"},
					{Key: "e2eeInfo", Value: `{"encryptedKeyChain":"` + keyChain + `","publicKey":"` + serverPub + `","keyId":12,"e2eeVersion":1}`},
				}}},
			}), nil
		}
		t.Fatalf("unexpected %s", method)
		return 0, nil, nil
	})
	ctx := context.Background()
	challenge, err := c.BeginQRLogin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if challenge.LongPollMaxCount != 3 || challenge.LongPollIntervalSec != 30 {
		t.Fatalf("challenge = %+v", challenge)
	}
	if err := c.waitForQRScan(ctx, challenge, noQRSleep); err != nil {
		t.Fatal(err)
	}
	if err := c.VerifyQRCertificate(ctx, "sq-1", ""); !errors.Is(err, ErrQRCertificateRejected) {
		t.Fatalf("verify = %v", err)
	}
	if pin, err := c.CreateQRPin(ctx, "sq-1"); err != nil || pin != "012345" {
		t.Fatalf("pin = %q %v", pin, err)
	}
	if err := c.WaitForQRPin(ctx, "sq-1"); err != nil {
		t.Fatal(err)
	}
	res, err := c.CompleteQRLogin(ctx, "sq-1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Certificate != "qr-cert" || res.Mid != "u-self" || res.AuthToken != "access" || res.E2EEKeyID != "12" ||
		res.EncryptedKeyChain != keyChain || res.E2EEPublicKey != serverPub || res.TokenV3IssueResult.DurationUntilRefreshSec != "60" {
		t.Fatalf("result = %+v", res)
	}
	if scanPolls != 2 {
		t.Fatalf("scan polls = %d", scanPolls)
	}
}

func TestLEGYQRScanExpiresAndBadMetadata(t *testing.T) {
	c := newLEGYFlowClient(t, func(*testing.T, *http.Request, string, thrift.Struct) (int, []thrift.Field, []byte) {
		return http.StatusRequestTimeout, nil, nil
	})
	err := c.waitForQRScan(context.Background(), &QRChallenge{AuthSessionID: "sq", LongPollIntervalSec: 1, LongPollMaxCount: 2}, noQRSleep)
	if !errors.Is(err, ErrQRCodeExpired) {
		t.Fatalf("scan = %v", err)
	}
	c = newLEGYFlowClient(t, func(t *testing.T, req *http.Request, method string, args thrift.Struct) (int, []thrift.Field, []byte) {
		return 200, success(thrift.TypeStruct, []thrift.Field{{ID: 3, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 1, Type: thrift.TypeString, Value: "access"}}}}), nil
	})
	_, err = c.CompleteQRLogin(context.Background(), "sq")
	var completion *QRCompleteError
	var meta *QRMetadataError
	if !errors.As(err, &completion) || !completion.Approved || !completion.Dispatched || !errors.As(err, &meta) || meta.MetaData != "absent" {
		t.Fatalf("err = %v", err)
	}
}

func TestLEGYListenSync(t *testing.T) {
	polls := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := newLEGYFlowClient(t, func(t *testing.T, req *http.Request, method string, args thrift.Struct) (int, []thrift.Field, []byte) {
		if req.URL.Path != "/SYNC4" || method != "sync" {
			t.Fatalf("call = %s %s", req.URL.Path, method)
		}
		r := args.Struct(1)
		polls++
		switch polls {
		case 1:
			if r.I64(1) != 10 || r.I32(2) != 100 {
				t.Errorf("first sync = %#v", r)
			}
			return 200, success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: []thrift.Field{
				{ID: 1, Type: thrift.TypeList, Value: thrift.List{ElemType: thrift.TypeStruct, Items: []any{[]thrift.Field{
					{ID: 1, Type: thrift.TypeI64, Value: int64(11)},
					{ID: 3, Type: thrift.TypeI32, Value: int32(26)},
					{ID: 20, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 1, Type: thrift.TypeString, Value: "u-peer"}, {ID: 4, Type: thrift.TypeString, Value: "501"}}},
				}}}},
				{ID: 3, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 2, Type: thrift.TypeI64, Value: int64(77)}}},
			}}}), nil
		case 2:
			if r.I64(1) != 11 || r.I64(3) != 77 {
				t.Errorf("second sync = %#v", r)
			}
			return 200, success(thrift.TypeStruct, []thrift.Field{{ID: 2, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 2, Type: thrift.TypeI64, Value: int64(500)}}}}), nil
		}
		cancel()
		return 200, success(thrift.TypeStruct, nil), nil
	})
	var events []string
	err := c.ListenSSE(ctx, 10, func(kind, data string) { events = append(events, kind+" "+data) })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if len(events) < 5 || events[0] != "open " || !strings.HasPrefix(events[1], "operation ") ||
		!strings.Contains(events[1], `"revision":"11"`) || !strings.Contains(events[1], `"id":"501"`) ||
		events[2] != "ping " || events[3] != `fullSync {"nextRevision":"500"}` {
		t.Fatalf("events = %q", events)
	}
}

func noQRSleep(context.Context, time.Duration) error { return nil }

func TestLEGYReviewFixes(t *testing.T) {
	ctx := context.Background()

	// MUST_REFRESH_V3_TOKEN is an authoritative rejection and refresh-required.
	c := newLEGYFlowClient(t, func(*testing.T, *http.Request, string, thrift.Struct) (int, []thrift.Field, []byte) {
		return 200, talkException(119, "MUST_REFRESH_V3_TOKEN"), nil
	})
	_, err := c.SendMessageContext(ctx, 1, &Message{To: "u-peer", Text: "x"})
	if !IsAuthoritativeRejection(err) || !IsRefreshRequired(err) || !IsAuthError(err) {
		t.Errorf("119: rejection=%t refresh=%t", IsAuthoritativeRejection(err), IsRefreshRequired(err))
	}

	// LEGY POSTs are never replayable, and contact ID lists send syncReason 2.
	c = newLEGYFlowClient(t, nil)
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.GetBody != nil {
			t.Error("LEGY request body is replayable")
		}
		body, _ := io.ReadAll(req.Body)
		method, _, args, _ := thrift.ReadMessage(body)
		if args.I32(1) != 2 {
			t.Errorf("%s syncReason = %d", method, args.I32(1))
		}
		out, _ := thrift.WriteMessage(method, thrift.MessageReply, 0, success(thrift.TypeList, thrift.List{ElemType: thrift.TypeString, Items: []any{"u-a"}}))
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(out))}, nil
	})}
	for _, call := range []func(context.Context) ([]string, error){c.GetAllContactIdsContext, c.GetBlockedContactIdsContext, c.GetBlockedRecommendationIdsContext} {
		if ids, err := call(ctx); err != nil || len(ids) != 1 {
			t.Errorf("ids = %v, %v", ids, err)
		}
	}

	// A non-finite retry policy is stored as zero, so the session stays encodable.
	c = newLEGYFlowClient(t, func(*testing.T, *http.Request, string, thrift.Struct) (int, []thrift.Field, []byte) {
		return 200, success(thrift.TypeStruct, []thrift.Field{
			{ID: 1, Type: thrift.TypeString, Value: "access"},
			{ID: 3, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 3, Type: thrift.TypeDouble, Value: math.NaN()}, {ID: 4, Type: thrift.TypeDouble, Value: math.Inf(1)}}},
		}), nil
	})
	tok, err := c.RefreshAccessTokenContext(ctx, "r", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := json.Marshal(tok); err != nil {
		t.Fatalf("token is not encodable: %v", err)
	}

	// INVALID_CONTEXT on a poll is expiry: the scan retries and the PIN poll times out.
	polls := 0
	c = newLEGYFlowClient(t, func(*testing.T, *http.Request, string, thrift.Struct) (int, []thrift.Field, []byte) {
		polls++
		return 200, []thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 1, Type: thrift.TypeI32, Value: int32(100)}}}}, nil
	})
	if err := c.waitForQRScan(ctx, &QRChallenge{AuthSessionID: "sq", LongPollIntervalSec: 1, LongPollMaxCount: 3}, noQRSleep); !errors.Is(err, ErrQRCodeExpired) || polls != 3 {
		t.Errorf("scan = %v after %d polls", err, polls)
	}
	if err := c.WaitForQRPin(ctx, "sq"); !errors.Is(err, ErrQRPinTimeout) {
		t.Errorf("pin = %v", err)
	}

	// Cancellation before the final QR login is not reported as dispatched.
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = newLEGYFlowClient(t, nil).CompleteQRLogin(canceled, "sq")
	var completion *QRCompleteError
	if !errors.As(err, &completion) || completion.Dispatched {
		t.Errorf("err = %v", err)
	}
}

func TestLEGYListenRoutesTalkExceptionsAndPaces(t *testing.T) {
	saved := legySyncIdleDelay
	legySyncIdleDelay = 20 * time.Millisecond
	defer func() { legySyncIdleDelay = saved }()

	var events []string
	c := newLEGYFlowClient(t, func(*testing.T, *http.Request, string, thrift.Struct) (int, []thrift.Field, []byte) {
		return 200, talkException(4, "EXCESSIVE_ACCESS"), nil
	})
	if err := c.ListenSSE(context.Background(), 1, func(kind, data string) { events = append(events, kind) }); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0] != SSEEventTalkException {
		t.Fatalf("events = %v", events)
	}

	c = newLEGYFlowClient(t, func(*testing.T, *http.Request, string, thrift.Struct) (int, []thrift.Field, []byte) {
		return 200, talkException(1, "AUTHENTICATION_FAILED"), nil
	})
	if err := c.ListenSSE(context.Background(), 1, func(string, string) {}); !IsAuthError(err) {
		t.Fatalf("auth err = %v", err)
	}

	polls := 0
	ctx, cancel := context.WithTimeout(context.Background(), 70*time.Millisecond)
	defer cancel()
	c = newLEGYFlowClient(t, func(*testing.T, *http.Request, string, thrift.Struct) (int, []thrift.Field, []byte) {
		polls++
		return 200, success(thrift.TypeStruct, nil), nil
	})
	_ = c.ListenSSE(ctx, 1, func(string, string) {})
	if polls < 2 || polls > 5 {
		t.Fatalf("empty replies polled %d times in 70ms", polls)
	}
}
