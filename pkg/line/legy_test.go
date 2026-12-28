package line

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"math"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/kongesque/line-cli/pkg/thrift"
)

// legyRoundTrip answers one LEGY call. It checks the transport identity and
// passes the decoded argument struct to reply, which returns the reply fields.
type legyRoundTrip struct {
	t       *testing.T
	path    string
	method  string
	reply   func(args thrift.Struct) []thrift.Field
	called  bool
	headers http.Header
}

func newLEGYTestClient(rts ...*legyRoundTrip) *Client {
	c := NewClient("synthetic-token")
	c.Transport = TransportLEGY
	next := 0
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if next >= len(rts) {
			return nil, errors.New("unexpected LEGY request " + req.URL.Path)
		}
		rt := rts[next]
		next++
		t := rt.t
		t.Helper()
		rt.called = true
		rt.headers = req.Header.Clone()
		if req.URL.String() != LEGYBaseURL+rt.path {
			t.Errorf("URL = %s, want %s", req.URL, LEGYBaseURL+rt.path)
		}
		if req.Method != http.MethodPost || req.Header.Get("Content-Type") != "application/x-thrift" {
			t.Errorf("request = %s %s", req.Method, req.Header.Get("Content-Type"))
		}
		if got := req.Header.Get("x-line-application"); got != "ANDROIDSECONDARY\t26.6.2\tAndroid OS\t16" {
			t.Errorf("x-line-application = %q", got)
		}
		if req.Header.Get("x-hmac") != "" || req.Header.Get("Cookie") != "" || req.Header.Get("x-line-chrome-version") != "" {
			t.Error("LEGY request carries Chrome gateway headers")
		}
		body, _ := io.ReadAll(req.Body)
		method, typ, args, err := thrift.ReadMessage(body)
		if err != nil || typ != thrift.MessageCall || method != rt.method {
			t.Fatalf("call = %q type %d err %v, want %s", method, typ, err, rt.method)
		}
		out, err := thrift.WriteMessage(method, thrift.MessageReply, 0, rt.reply(args))
		if err != nil {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(out))}, nil
	})}
	return c
}

func success(t thrift.Type, v any) []thrift.Field { return []thrift.Field{{ID: 0, Type: t, Value: v}} }

func talkException(code int32, reason string) []thrift.Field {
	return []thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: []thrift.Field{
		{ID: 1, Type: thrift.TypeI32, Value: code},
		{ID: 2, Type: thrift.TypeString, Value: reason},
	}}}
}

func TestLEGYSchemaParses(t *testing.T) {
	s, err := loadLEGYSchema()
	if err != nil {
		t.Fatal(err)
	}
	if len(s.methods) < 30 {
		t.Fatalf("methods = %d", len(s.methods))
	}
	for name, m := range s.methods {
		if _, ok := legyServices[m.service]; !ok {
			t.Errorf("%s: service has no LEGY path", name)
		}
	}
}

func TestLEGYGetProfile(t *testing.T) {
	rt := &legyRoundTrip{t: t, path: "/S4", method: "getProfile", reply: func(args thrift.Struct) []thrift.Field {
		if args.I32(1) != 2 {
			t.Errorf("syncReason = %d", args.I32(1))
		}
		return success(thrift.TypeStruct, []thrift.Field{
			{ID: 1, Type: thrift.TypeString, Value: "u-self"},
			{ID: 20, Type: thrift.TypeString, Value: "Self"},
			{ID: 31, Type: thrift.TypeBool, Value: true},
			{ID: 36, Type: thrift.TypeMap, Value: thrift.Map{KeyType: thrift.TypeString, ValType: thrift.TypeString, Entries: []thrift.MapEntry{{Key: "k", Value: "v"}}}},
			{ID: 42, Type: thrift.TypeI64, Value: int64(1700000000000)},
			{ID: 99, Type: thrift.TypeString, Value: "unknown fields are dropped"},
		})
	}}
	c := newLEGYTestClient(rt)
	p, err := c.GetProfileContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.Mid != "u-self" || p.DisplayName != "Self" || !p.AllowSearchByUserID || p.CreatedTimeMillis != "1700000000000" || p.StatusMessageContentMetadata["k"] != "v" {
		t.Fatalf("profile = %+v", p)
	}
	if rt.headers.Get("x-line-access") != "synthetic-token" {
		t.Fatal("missing access token")
	}
}

func TestLEGYSendEncryptedMessage(t *testing.T) {
	chunk := []byte{0, 1, 2, 0xff}
	rt := &legyRoundTrip{t: t, path: "/S4", method: "sendMessage", reply: func(args thrift.Struct) []thrift.Field {
		if args.I32(1) != 41 {
			t.Errorf("seq = %d", args.I32(1))
		}
		msg := args.Struct(2)
		chunks := msg.List(20)
		if msg.Str(2) != "u-peer" || msg.I32(15) != 0 || len(chunks) != 1 || !bytes.Equal(thrift.AsBytes(chunks[0]), chunk) ||
			msg.StringMap(18)["e2eeVersion"] != "2" || msg.Str(21) != "777" || msg.I32(22) != 3 {
			t.Errorf("message = %#v", msg)
		}
		return success(thrift.TypeStruct, []thrift.Field{
			{ID: 4, Type: thrift.TypeString, Value: "900"},
			{ID: 5, Type: thrift.TypeI64, Value: int64(1700000000123)},
		})
	}}
	c := newLEGYTestClient(rt)
	sent, err := c.SendMessageContext(context.Background(), 41, &Message{
		To: "u-peer", ContentMetadata: map[string]string{"e2eeVersion": "2"},
		Chunks:           []string{base64.StdEncoding.EncodeToString(chunk)},
		RelatedMessageID: "777", MessageRelationType: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sent.ID != "900" || sent.CreatedTime.String() != "1700000000123" {
		t.Fatalf("receipt = %+v", sent)
	}
}

func TestLEGYSendWithoutReceiptFails(t *testing.T) {
	c := newLEGYTestClient(&legyRoundTrip{t: t, path: "/S4", method: "sendMessage", reply: func(thrift.Struct) []thrift.Field { return nil }})
	if _, err := c.SendMessageContext(context.Background(), 1, &Message{To: "u-peer", Text: "x"}); !errors.Is(err, ErrMissingMessageReceipt) {
		t.Fatalf("err = %v", err)
	}
}

func TestLEGYRejectsUnmappedRequestFieldsBeforeSending(t *testing.T) {
	c := newLEGYTestClient()
	_, err := c.callRPCContext(context.Background(), "TalkService", "sendMessage", 1, map[string]string{"contentPreview": "x"})
	if !errors.Is(err, errLEGYSchema) {
		t.Fatalf("err = %v", err)
	}
	if _, err := c.callRPCContext(context.Background(), "TalkService", "createChat", 1); err == nil {
		t.Fatal("unmapped method was accepted")
	}
}

func TestLEGYNegotiatePublicKey(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	reply := func(allowed []any, spec int32) func(thrift.Struct) []thrift.Field {
		return func(args thrift.Struct) []thrift.Field {
			if args.Str(2) != "u-peer" {
				t.Errorf("mid = %q", args.Str(2))
			}
			fields := []thrift.Field{
				{ID: 2, Type: thrift.TypeStruct, Value: []thrift.Field{
					{ID: 1, Type: thrift.TypeI32, Value: int32(1)},
					{ID: 2, Type: thrift.TypeI32, Value: int32(4242)},
					{ID: 4, Type: thrift.TypeString, Value: key},
					{ID: 5, Type: thrift.TypeI64, Value: int64(5)},
				}},
				{ID: 3, Type: thrift.TypeI32, Value: spec},
			}
			if allowed != nil {
				fields = append(fields, thrift.Field{ID: 1, Type: thrift.TypeSet, Value: thrift.Set{ElemType: thrift.TypeI32, Items: allowed}})
			}
			return success(thrift.TypeStruct, fields)
		}
	}
	for _, spec := range []int32{1, 2} {
		c := newLEGYTestClient(&legyRoundTrip{t: t, path: "/S4", method: "negotiateE2EEPublicKey", reply: reply([]any{int32(15), int32(0)}, spec)})
		pk, err := c.NegotiateE2EEPublicKeyContext(context.Background(), "u-peer")
		if err != nil {
			t.Fatal(err)
		}
		if pk.KeyID.String() != "4242" || pk.PublicKey != base64.StdEncoding.EncodeToString(key) || pk.SpecVersion != int(spec) {
			t.Fatalf("key = %+v", pk)
		}
	}
	for name, rt := range map[string]func(thrift.Struct) []thrift.Field{
		"spec -1":       reply([]any{int32(0)}, -1),
		"no types":      reply([]any{}, 2),
		"spec -1 empty": reply(nil, -1),
	} {
		c := newLEGYTestClient(&legyRoundTrip{t: t, path: "/S4", method: "negotiateE2EEPublicKey", reply: rt})
		if _, err := c.NegotiateE2EEPublicKeyContext(context.Background(), "u-peer"); !IsE2EEDisabled(err) {
			t.Errorf("%s: err = %v, want explicit E2EE capability error", name, err)
		}
	}
}

func TestLEGYExceptionsKeepGatewayClassification(t *testing.T) {
	call := func(code int32, reason string) error {
		c := newLEGYTestClient(&legyRoundTrip{t: t, path: "/S4", method: "getE2EEGroupSharedKey", reply: func(args thrift.Struct) []thrift.Field {
			if args.I32(2) != 1 || args.Str(3) != "c-group" || args.I32(4) != 9 {
				t.Errorf("args = %#v", args)
			}
			return talkException(code, reason)
		}})
		_, err := c.GetE2EEGroupSharedKeyContext(context.Background(), "c-group", 9)
		return err
	}
	if err := call(5, "not found"); !IsGroupKeyNotFound(err) || IsAuthError(err) {
		t.Errorf("code 5: %v", err)
	}
	if err := call(98, "member settings off"); !IsE2EEDisabled(err) || !IsNoUsableE2EEGroupKey(err) {
		t.Errorf("code 98: %v", err)
	}
	if err := call(100, "exceed max member"); !IsE2EEDisabled(err) || !IsNoUsableE2EEGroupKey(err) || IsAuthError(err) {
		t.Errorf("code 100: %v", err)
	}
	for _, code := range []int32{1, 13, 14, 17} {
		err := call(code, "AUTHENTICATION_FAILED")
		if !IsAuthError(err) || !IsAuthoritativeRejection(err) || IsNoUsableE2EEGroupKey(err) || IsE2EEDisabled(err) {
			t.Errorf("code %d: auth=%t noKey=%t", code, IsAuthError(err), IsNoUsableE2EEGroupKey(err))
		}
	}
	if err := call(8, "V3_TOKEN_CLIENT_LOGGED_OUT"); LogoutReason(err) != "V3_TOKEN_CLIENT_LOGGED_OUT" {
		t.Errorf("code 8: %q", LogoutReason(err))
	}
	if err := call(119, "MUST_REFRESH_V3_TOKEN"); !IsRefreshRequired(err) {
		t.Errorf("code 119 is not refresh-required: %v", err)
	}
	if err := call(20, "internal"); !IsTransientError(err) {
		t.Errorf("code 20 is not transient: %v", err)
	}
	if err := call(83, "invalid sender key"); !IsInvalidSenderKey(err) {
		t.Errorf("code 83: %v", err)
	}
	if strings.Contains(call(5, "private reason").Error(), "private") {
		t.Error("exception reason leaked into the error text")
	}
}

func TestLEGYHistoryDecoding(t *testing.T) {
	rt := &legyRoundTrip{t: t, path: "/S4", method: "getRecentMessagesV2", reply: func(args thrift.Struct) []thrift.Field {
		if args.Str(2) != "c-group" || args.I32(3) != 2 {
			t.Errorf("args = %#v", args)
		}
		return success(thrift.TypeList, thrift.List{ElemType: thrift.TypeStruct, Items: []any{
			[]thrift.Field{
				{ID: 1, Type: thrift.TypeString, Value: "u-peer"},
				{ID: 4, Type: thrift.TypeString, Value: "101"},
				{ID: 5, Type: thrift.TypeI64, Value: int64(1700000000001)},
				{ID: 10, Type: thrift.TypeString, Value: "hello"},
				{ID: 11, Type: thrift.TypeStruct, Value: []thrift.Field{
					{ID: 3, Type: thrift.TypeDouble, Value: math.NaN()},
					{ID: 4, Type: thrift.TypeDouble, Value: 100.5},
				}},
				{ID: 27, Type: thrift.TypeList, Value: thrift.List{ElemType: thrift.TypeStruct, Items: []any{[]thrift.Field{
					{ID: 1, Type: thrift.TypeString, Value: "u-self"},
					{ID: 2, Type: thrift.TypeI64, Value: int64(1700000000002)},
					{ID: 3, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 1, Type: thrift.TypeI32, Value: int32(3)}}},
				}}}},
			},
			[]thrift.Field{
				{ID: 4, Type: thrift.TypeString, Value: "102"},
				{ID: 20, Type: thrift.TypeList, Value: thrift.List{ElemType: thrift.TypeString, Items: []any{[]byte{1}, []byte{2, 3}}}},
			},
		}})
	}}
	msgs, err := newLEGYTestClient(rt).GetRecentMessagesV2Context(context.Background(), "c-group", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 || msgs[0].Text != "hello" || msgs[0].CreatedTime.String() != "1700000000001" ||
		msgs[0].Location == nil || !msgs[0].Location.Malformed() ||
		len(msgs[0].Reactions) != 1 || msgs[0].Reactions[0].ReactionType.PredefinedReactionType != 3 ||
		!reflect.DeepEqual(msgs[1].Chunks, []string{"AQ==", "AgM="}) {
		t.Fatalf("messages = %+v %+v", msgs[0], msgs[1])
	}
}

func TestLEGYEmptyHistoryIsNotEndOfHistory(t *testing.T) {
	rt := &legyRoundTrip{t: t, path: "/S4", method: "getRecentMessagesV2", reply: func(thrift.Struct) []thrift.Field { return nil }}
	if _, err := newLEGYTestClient(rt).GetRecentMessagesV2Context(context.Background(), "c", 2); err == nil {
		t.Fatal("missing result accepted as empty history")
	}
}

func TestLEGYChatsAndContacts(t *testing.T) {
	members := thrift.Map{KeyType: thrift.TypeString, ValType: thrift.TypeI64, Entries: []thrift.MapEntry{{Key: "u-a", Value: int64(1)}, {Key: "u-b", Value: int64(2)}}}
	chats := &legyRoundTrip{t: t, path: "/S4", method: "getChats", reply: func(args thrift.Struct) []thrift.Field {
		req := args.Struct(1)
		if !reflect.DeepEqual(req.StringList(1), []string{"c-group"}) || !req.Bool(2) || req.Bool(3) || args.I32(2) != 2 {
			t.Errorf("args = %#v", args)
		}
		return success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeList, Value: thrift.List{ElemType: thrift.TypeStruct, Items: []any{[]thrift.Field{
			{ID: 1, Type: thrift.TypeI32, Value: int32(0)},
			{ID: 2, Type: thrift.TypeString, Value: "c-group"},
			{ID: 6, Type: thrift.TypeString, Value: "Group"},
			{ID: 8, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: []thrift.Field{
				{ID: 1, Type: thrift.TypeString, Value: "u-a"},
				{ID: 4, Type: thrift.TypeMap, Value: members},
			}}}},
		}}}}})
	}}
	contacts := &legyRoundTrip{t: t, path: "/S4", method: "getContactsV2", reply: func(args thrift.Struct) []thrift.Field {
		if !reflect.DeepEqual(args.Struct(1).StringList(1), []string{"u-a"}) {
			t.Errorf("args = %#v", args)
		}
		return success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeMap, Value: thrift.Map{KeyType: thrift.TypeString, ValType: thrift.TypeStruct, Entries: []thrift.MapEntry{
			{Key: "u-a", Value: []thrift.Field{{ID: 3, Type: thrift.TypeStruct, Value: []thrift.Field{
				{ID: 1, Type: thrift.TypeString, Value: "u-a"},
				{ID: 22, Type: thrift.TypeString, Value: "Alice"},
				{ID: 27, Type: thrift.TypeString, Value: "Ally"},
			}}}},
		}}}})
	}}
	mids := &legyRoundTrip{t: t, path: "/S4", method: "getAllChatMids", reply: func(thrift.Struct) []thrift.Field {
		return success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeSet, Value: thrift.Set{ElemType: thrift.TypeString, Items: []any{"c-group"}}}})
	}}
	c := newLEGYTestClient(chats, contacts, mids)
	got, err := c.GetChatsContext(context.Background(), []string{"c-group"}, true, false)
	if err != nil {
		t.Fatal(err)
	}
	g := got.Chats[0].Extra.GroupExtra
	if got.Chats[0].ChatName != "Group" || g == nil || g.CreatorMid != "u-a" || !g.MemberMids["u-a"] || !g.MemberMids["u-b"] {
		t.Fatalf("chat = %+v", got.Chats[0])
	}
	cs, err := c.GetContactsV2Context(context.Background(), []string{"u-a"})
	if err != nil || cs.Contacts["u-a"].Contact.EffectiveDisplayName() != "Ally" {
		t.Fatalf("contacts = %+v, %v", cs, err)
	}
	all, err := c.GetAllChatMidsContext(context.Background(), true, false)
	if err != nil || !reflect.DeepEqual(all.MemberChatMids, []string{"c-group"}) {
		t.Fatalf("mids = %+v, %v", all, err)
	}
}

func TestLEGYMutationsAndScalars(t *testing.T) {
	react := &legyRoundTrip{t: t, path: "/S4", method: "react", reply: func(args thrift.Struct) []thrift.Field {
		req := args.Struct(1)
		if req.I32(1) != 7 || req.I64(2) != 123456789012345 || req.Struct(3).I32(1) != 2 {
			t.Errorf("react = %#v", req)
		}
		return nil
	}}
	unsend := &legyRoundTrip{t: t, path: "/S4", method: "unsendMessage", reply: func(args thrift.Struct) []thrift.Field {
		if args.I32(1) != 8 || args.Str(2) != "55" {
			t.Errorf("unsend = %#v", args)
		}
		return nil
	}}
	register := &legyRoundTrip{t: t, path: "/S4", method: "registerE2EEGroupKey", reply: func(args thrift.Struct) []thrift.Field {
		keys := args.List(6)
		if args.I32(2) != 1 || args.Str(3) != "c-group" || !reflect.DeepEqual(args.StringList(4), []string{"u-a"}) ||
			len(keys) != 1 || !bytes.Equal(thrift.AsBytes(keys[0]), []byte{9, 9}) || thrift.AsI64(args.List(5)[0]) != 3 {
			t.Errorf("register = %#v", args)
		}
		return success(thrift.TypeStruct, []thrift.Field{{ID: 2, Type: thrift.TypeI32, Value: int32(11)}})
	}}
	rev := &legyRoundTrip{t: t, path: "/S4", method: "getLastOpRevision", reply: func(thrift.Struct) []thrift.Field {
		return success(thrift.TypeI64, int64(98765432101))
	}}
	obs := &legyRoundTrip{t: t, path: "/S4", method: "acquireEncryptedAccessToken", reply: func(args thrift.Struct) []thrift.Field {
		if args.I32(2) != 2 {
			t.Errorf("featureType = %d", args.I32(2))
		}
		return success(thrift.TypeString, "3600\x1eobs-token")
	}}
	channel := &legyRoundTrip{t: t, path: "/CH4", method: "issueChannelToken", reply: func(args thrift.Struct) []thrift.Field {
		return success(thrift.TypeStruct, []thrift.Field{{ID: 5, Type: thrift.TypeString, Value: "channel-token"}, {ID: 3, Type: thrift.TypeI64, Value: int64(3600)}})
	}}
	flow := &legyRoundTrip{t: t, path: "/S4", method: "determineMediaMessageFlow", reply: func(args thrift.Struct) []thrift.Field {
		return success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeMap, Value: thrift.Map{KeyType: thrift.TypeI32, ValType: thrift.TypeI32, Entries: []thrift.MapEntry{{Key: int32(1), Value: int32(2)}}}}})
	}}
	c := newLEGYTestClient(react, unsend, register, rev, obs, channel, flow)
	ctx := context.Background()
	if err := c.ReactContext(ctx, 7, "123456789012345", ReactionType{PredefinedReactionType: 2}); err != nil {
		t.Fatal(err)
	}
	if err := c.UnsendMessageContext(ctx, 8, "55"); err != nil {
		t.Fatal(err)
	}
	if err := c.RegisterE2EEGroupKeyContext(ctx, 1, "c-group", []string{"u-a"}, []int{3}, []string{"CQk="}); err != nil {
		t.Fatal(err)
	}
	if n, err := c.GetLastOpRevisionContext(ctx); err != nil || n != 98765432101 {
		t.Fatalf("revision = %d, %v", n, err)
	}
	if tok, err := c.AcquireEncryptedAccessTokenContext(ctx); err != nil || tok != "obs-token" {
		t.Fatalf("obs token = %q, %v", tok, err)
	}
	if tok, err := c.AcquireChannelAccessTokenContext(ctx, "1341209850"); err != nil || tok != "channel-token" {
		t.Fatalf("channel token = %q, %v", tok, err)
	}
	if f, err := c.DetermineMediaMessageFlowContext(ctx, "c-group"); err != nil || f.FlowMap["1"] != 2 {
		t.Fatalf("flow = %+v, %v", f, err)
	}
}

func TestLEGYBuddyProfileUsesFallback(t *testing.T) {
	_, err := newLEGYTestClient().GetBuddyProfileContext(context.Background(), "u-buddy")
	if !IsBuddyEndpointUnavailable(err) {
		t.Fatalf("err = %v", err)
	}
}

func TestLEGYHTTPStatusErrors(t *testing.T) {
	c := NewClient("synthetic-token")
	c.Transport = TransportLEGY
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 401, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("private"))}, nil
	})}
	_, err := c.GetProfileContext(context.Background())
	if !IsAuthError(err) || strings.Contains(err.Error(), "private") {
		t.Fatalf("err = %v", err)
	}
}

func TestLEGYOBSUsesDeviceIdentity(t *testing.T) {
	obs := &legyRoundTrip{t: t, path: "/S4", method: "acquireEncryptedAccessToken", reply: func(thrift.Struct) []thrift.Field {
		return success(thrift.TypeString, "3600\x1eobs-token")
	}}
	c := newLEGYTestClient(obs)
	var got http.Header
	c.OBSClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		got = req.Header.Clone()
		return &http.Response{StatusCode: 201, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	if err := c.UploadOBSPlainContext(context.Background(), []byte("x"), "oid", "file"); err != nil {
		t.Fatal(err)
	}
	if got.Get("x-line-application") != DeviceAndroidSecondary.ApplicationHeader() || got.Get("User-Agent") != "Line/26.6.2" || got.Get("x-line-access") != "obs-token" {
		t.Fatalf("headers = %v", got)
	}
}

func TestLEGYAppVersionOverride(t *testing.T) {
	for _, tt := range []struct {
		in, want string
		ok       bool
	}{
		{"", "", true},
		{" 26.7.1 ", "26.7.1", true},
		{"26.6", "", false},
		{"26.6.2.1", "", false},
		{"26.6.x", "", false},
		{"26.6.2\tiOS", "", false},
		{"26.6.2\r\nx-hmac: 1", "", false},
	} {
		got, err := ParseLEGYAppVersion(tt.in)
		if (err == nil) != tt.ok || got != tt.want {
			t.Errorf("ParseLEGYAppVersion(%q) = %q, %v", tt.in, got, err)
		}
	}

	var headers http.Header
	c := NewClient("synthetic-token")
	c.SetTransport(TransportLEGY)
	c.SetLEGYAppVersion("26.7.1")
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		headers = req.Header.Clone()
		out, _ := thrift.WriteMessage("getProfile", thrift.MessageReply, 0, success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeString, Value: "u-self"}}))
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(out))}, nil
	})}
	if _, err := c.GetProfileContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := headers.Get("x-line-application"); got != "ANDROIDSECONDARY\t26.7.1\tAndroid OS\t16" {
		t.Fatalf("x-line-application = %q", got)
	}
	if got := headers.Get("User-Agent"); got != "Line/26.7.1" {
		t.Fatalf("User-Agent = %q", got)
	}
	if DeviceAndroidSecondary.AppVersion != "26.6.2" {
		t.Fatal("override changed the built-in profile")
	}
}

func TestLEGYLogoutUsesLogoutZ(t *testing.T) {
	ok := &legyRoundTrip{t: t, path: "/RS4", method: "logoutZ", reply: func(args thrift.Struct) []thrift.Field {
		if len(args) != 0 {
			t.Errorf("logoutZ args = %#v", args)
		}
		return nil
	}}
	c := newLEGYTestClient(ok)
	if err := c.LogoutContext(context.Background()); err != nil || !ok.called {
		t.Fatalf("logout = %v, called %t", err, ok.called)
	}
	if ok.headers.Get("x-line-access") != "synthetic-token" {
		t.Error("logoutZ was sent without the access token")
	}
	// One call per logout: a rejected logoutZ is reported, never followed by logoutV2.
	rejected := &legyRoundTrip{t: t, path: "/RS4", method: "logoutZ", reply: func(thrift.Struct) []thrift.Field {
		return talkException(20, "synthetic rejection")
	}}
	c = newLEGYTestClient(rejected)
	// A follow-up request would fail as an unexpected round trip instead of
	// returning the logoutZ TalkException.
	var response *ResponseError
	if err := c.LogoutContext(context.Background()); !errors.As(err, &response) || IsLoggedOut(err) || !strings.Contains(err.Error(), "code 10051") {
		t.Fatalf("rejected logout = %v", err)
	}
	c = newLEGYTestClient(&legyRoundTrip{t: t, path: "/RS4", method: "logoutZ", reply: func(thrift.Struct) []thrift.Field {
		return talkException(8, "V3_TOKEN_CLIENT_LOGGED_OUT")
	}})
	if err := c.LogoutContext(context.Background()); !IsLoggedOut(err) {
		t.Fatalf("already logged out = %v", err)
	}
}

func TestLEGYRecordsNextAccessHeaderPresenceOnly(t *testing.T) {
	c := NewClient("synthetic-token")
	c.Transport = TransportLEGY
	headers := []http.Header{{}, {"X-Line-Next-Access": []string{"synthetic-next"}}}
	call := 0
	c.HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		out, err := thrift.WriteMessage("getProfile", thrift.MessageReply, 0, success(thrift.TypeStruct, []thrift.Field{{ID: 1, Type: thrift.TypeString, Value: "u-self"}}))
		if err != nil {
			t.Fatal(err)
		}
		h := headers[call]
		call++
		return &http.Response{StatusCode: 200, Header: h, Body: io.NopCloser(bytes.NewReader(out))}, nil
	})}
	if seen, ok := c.NextAccessHeader(); seen || ok {
		t.Fatalf("before any response: seen %t, ok %t", seen, ok)
	}
	if _, err := c.GetProfileContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if seen, ok := c.NextAccessHeader(); seen || !ok {
		t.Fatalf("first call: seen %t, ok %t", seen, ok)
	}
	if _, err := c.GetProfileContext(context.Background()); err != nil {
		t.Fatal(err)
	}
	if seen, ok := c.NextAccessHeader(); !seen || !ok {
		t.Fatalf("second call: seen %t, ok %t", seen, ok)
	}
	if c.AccessToken != "synthetic-token" {
		t.Fatal("x-line-next-access replaced the access token")
	}
}

func TestParseTransportRejectsBlank(t *testing.T) {
	for _, name := range []string{"", "  "} {
		if _, err := ParseTransport(name); err == nil {
			t.Fatalf("ParseTransport(%q) accepted a blank name", name)
		}
	}
}

func TestGetPageInfoFailsClosedOnLEGY(t *testing.T) {
	c := newLEGYTestClient() // any request fails the test client
	if _, err := c.GetPageInfo("https://example.com/"); err == nil || !strings.Contains(err.Error(), "not available over LEGY") {
		t.Fatalf("err = %v", err)
	}
}

// Encrypted images must differ from encrypted files only in the OBS service and
// the preview object name, all under one LEGY identity and OBS token.
func TestLEGYEncryptedImageUploadsMatchFileUploads(t *testing.T) {
	c := newLEGYTestClient(&legyRoundTrip{t: t, path: "/S4", method: "acquireEncryptedAccessToken", reply: func(args thrift.Struct) []thrift.Field {
		return success(thrift.TypeString, "3600\x1eobs-token")
	}})
	var paths []string
	var headers []http.Header
	c.OBSClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.Scheme+"://"+req.URL.Host != OBSBaseURL {
			t.Errorf("request = %s %s", req.Method, req.URL)
		}
		params, err := base64.StdEncoding.DecodeString(req.Header.Get("X-Obs-Params"))
		if err != nil || !strings.Contains(string(params), `"type":"file"`) || !strings.Contains(string(params), `"ver":"2.0"`) {
			t.Errorf("params = %s, %v", params, err)
		}
		h := req.Header.Clone()
		h.Del("X-Obs-Params") // Contains a timestamp name.
		paths, headers = append(paths, req.URL.Path), append(headers, h)
		return &http.Response{StatusCode: 201, Header: http.Header{"X-Obs-Oid": []string{"oid"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	ctx := context.Background()
	for _, sid := range []string{"emf", "emi"} {
		if oid, err := c.UploadOBSWithSIDContext(ctx, []byte("x"), sid); err != nil || oid != "oid" {
			t.Fatal(oid, err)
		}
	}
	if err := c.UploadOBSWithOIDAndSIDContext(ctx, []byte("x"), "oid__ud-preview", "emi"); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 3 || !strings.HasPrefix(paths[0], "/r/talk/emf/reqid-") || !strings.HasPrefix(paths[1], "/r/talk/emi/reqid-") || paths[2] != "/r/talk/emi/oid__ud-preview" {
		t.Fatalf("paths = %q", paths)
	}
	if headers[0].Get("x-line-access") != "obs-token" || headers[0].Get("x-line-application") != DeviceAndroidSecondary.ApplicationHeader() {
		t.Fatalf("headers = %v", headers[0])
	}
	for _, h := range headers[1:] {
		if !reflect.DeepEqual(h, headers[0]) {
			t.Fatalf("image headers = %v, file headers = %v", h, headers[0])
		}
	}
}

func TestLEGYSendEncryptedImageMessage(t *testing.T) {
	metadata := map[string]string{"OID": "oid", "SID": "emi", "FILE_SIZE": "1", "MEDIA_THUMB_INFO": `{"height":4,"width":8}`, "e2eeVersion": "2"}
	c := newLEGYTestClient(&legyRoundTrip{t: t, path: "/S4", method: "sendMessage", reply: func(args thrift.Struct) []thrift.Field {
		msg := args.Struct(2)
		if msg.I32(15) != 1 || msg[14] != true || !reflect.DeepEqual(msg.StringMap(18), metadata) || len(msg.List(20)) != 5 {
			t.Errorf("message = %#v", msg)
		}
		return success(thrift.TypeStruct, []thrift.Field{{ID: 4, Type: thrift.TypeString, Value: "900"}})
	}})
	chunk := base64.StdEncoding.EncodeToString([]byte{1})
	if _, err := c.SendMessageContext(context.Background(), 1, &Message{To: "u-peer", ContentType: 1, HasContent: true, ContentMetadata: metadata, Chunks: []string{chunk, chunk, chunk, chunk, chunk}}); err != nil {
		t.Fatal(err)
	}
}
