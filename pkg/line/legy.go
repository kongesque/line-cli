package line

// LEGY transport. LINE ends LINE for Chrome on 2027-01-26, which retires the
// line-chrome-gw JSON gateway and CHROMEOS logins. LEGY speaks compact Thrift
// directly; endpoints, device profile, and headers follow beeper/line PR #372
// (d9e01e1) and evex-dev/linejs.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/kongesque/line-cli/pkg/thrift"
)

// Transport selects the LINE endpoint family a client speaks.
type Transport string

const (
	// TransportChrome is the LINE for Chrome gateway (line-chrome-gw). A saved
	// session with no transport uses it; new sign-ins use LEGY.
	TransportChrome Transport = ""
	// TransportLEGY is LINE's native compact-Thrift endpoint.
	TransportLEGY Transport = "legy"
)

// ParseTransport accepts the user-facing transport names.
func ParseTransport(name string) (Transport, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "chrome":
		return TransportChrome, nil
	case "legy":
		return TransportLEGY, nil
	}
	return "", fmt.Errorf("unknown transport %q (use chrome or legy)", name)
}

// String returns the user-facing transport name.
func (t Transport) String() string {
	if t == TransportLEGY {
		return "legy"
	}
	return "chrome"
}

// DeviceProfile is the LINE secondary-device identity sent to LEGY.
type DeviceProfile struct {
	Name          string
	AppVersion    string
	SystemName    string
	SystemVersion string
	ModelName     string
}

func (p DeviceProfile) ApplicationHeader() string {
	return p.Name + "\t" + p.AppVersion + "\t" + p.SystemName + "\t" + p.SystemVersion
}

func (p DeviceProfile) UserAgent() string { return "Line/" + p.AppVersion }

// DeviceAndroidSecondary matches beeper/line PR #372. A secondary Android
// login coexists with the primary phone like the Chrome extension did.
var DeviceAndroidSecondary = DeviceProfile{
	Name:          "ANDROIDSECONDARY",
	AppVersion:    "26.6.2",
	SystemName:    "Android OS",
	SystemVersion: "16",
	ModelName:     "Pixel 8",
}

const (
	LEGYBaseURL = "https://legy.line-apps.com"

	legyTalkPath         = "/S4"
	legySyncPath         = "/SYNC4"
	legyChannelPath      = "/CH4"
	legyAuthServicePath  = "/AS4"
	legyLogoutPath       = "/RS4"
	legyAuthPath         = "/api/v4p/rs"
	legyRSAKeyPath       = "/api/v4/TalkService.do"
	legyTokenRefreshPath = "/EXT/auth/tokenrefresh/v1"
	legyQRLoginPath      = "/acct/lgn/sq/v1"
	legyQRLoginPollPath  = "/acct/lp/lgn/sq/v1"
)

// LEGY TalkException codes that mean the access token is not accepted
// (beeper/line c73ba0d). They are reported as HTTP 401 so authentication
// recovery runs, as it did for the gateway's 401 responses.
const (
	talkExceptionAuthenticationFailed = 1
	talkExceptionNotAvailableSession  = 13
	talkExceptionNotAuthorizedSession = 14
	talkExceptionNotAuthenticated     = 17
	talkExceptionMustRefreshV3Token   = 119
)

var legyAppVersionPattern = regexp.MustCompile(`^[0-9]{1,4}\.[0-9]{1,4}\.[0-9]{1,6}$`)

// ParseLEGYAppVersion validates a LINE for Android version such as 26.6.2,
// used when LINE stops accepting the built-in version before a release
// updates it. Empty means the built-in version.
func ParseLEGYAppVersion(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" || legyAppVersionPattern.MatchString(v) {
		return v, nil
	}
	return "", fmt.Errorf("invalid LINE app version %q (use MAJOR.MINOR.PATCH, such as %s)", v, DeviceAndroidSecondary.AppVersion)
}

// SetLEGYAppVersion overrides the app version this client reports to LEGY.
func (c *Client) SetLEGYAppVersion(v string) {
	if v == "" {
		return
	}
	dev := c.device()
	dev.AppVersion = v
	c.Device = dev
}

func (c *Client) legy() bool { return c.Transport == TransportLEGY }

// SetTransport selects the transport for later requests.
func (c *Client) SetTransport(t Transport) { c.Transport = t }

// UsesLEGY reports whether the client speaks LEGY.
func (c *Client) UsesLEGY() bool { return c.legy() }

func (c *Client) device() DeviceProfile {
	if c.Device.Name != "" {
		return c.Device
	}
	return DeviceAndroidSecondary
}

func (c *Client) legyBaseURL() string {
	if c.LEGYBaseURL != "" {
		return strings.TrimRight(c.LEGYBaseURL, "/")
	}
	return LEGYBaseURL
}

// userAgent returns the User-Agent for the selected transport.
func (c *Client) userAgent() string {
	if c.legy() {
		return c.device().UserAgent()
	}
	return UserAgent
}

// setClientIdentity sets the user agent and application header for the
// selected transport. chromeApplication is the x-line-application value the
// Chrome gateway request has always sent.
func (c *Client) setClientIdentity(req *http.Request, chromeApplication string) {
	if c.legy() {
		dev := c.device()
		req.Header.Set("User-Agent", dev.UserAgent())
		req.Header.Set("x-line-application", dev.ApplicationHeader())
		return
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("x-line-application", chromeApplication)
}

type legyCall struct {
	path   string
	method string
	fields []thrift.Field
	// access overrides the x-line-access header; "-" omits it.
	access  string
	headers map[string]string
	// client overrides the HTTP client, for long polls.
	client *http.Client
}

// callLEGY posts one compact-Thrift call and returns the reply struct. A
// declared exception (any reply field other than 0) is returned as a
// ResponseError carrying a gateway-compatible 10051 envelope, so existing
// classifiers apply unchanged.
func (c *Client) callLEGY(ctx context.Context, call legyCall, exceptionName string) (thrift.Struct, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := thrift.WriteCall(call.method, call.fields)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", call.method, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.legyBaseURL()+call.path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	// Never let a transport replay a call; a mutation is attempted once.
	req.GetBody = nil
	c.setClientIdentity(req, "")
	req.Header.Set("Content-Type", "application/x-thrift")
	req.Header.Set("Accept", "application/x-thrift")
	req.Header.Set("x-lal", "en_US")
	req.Header.Set("x-lpv", "1")
	req.Header.Set("x-lhm", http.MethodPost)
	switch call.access {
	case "":
		if c.AccessToken != "" {
			req.Header.Set("x-line-access", c.AccessToken)
		}
	case "-":
	default:
		req.Header.Set("x-line-access", call.access)
	}
	for k, v := range call.headers {
		req.Header.Set(k, v)
	}
	httpClient := call.client
	if httpClient == nil {
		httpClient = c.HTTPClient
	}
	resp, err := doLINERequest(httpClient, req)
	if err != nil {
		return nil, requestFailure("transport", err)
	}
	c.recordClock(resp.Header)
	c.recordNextAccess(resp.Header)
	respBody, err := readResponseBody(resp, maxRPCResponseBytes)
	if err != nil {
		return nil, requestFailure("response_read", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &ResponseError{Status: resp.StatusCode}
	}
	_, msgType, reply, err := thrift.ReadMessage(respBody)
	if err != nil {
		var appErr *thrift.ApplicationException
		if errors.As(err, &appErr) {
			// Unknown method or malformed call: the server did not run it.
			return nil, &ResponseError{Status: http.StatusBadRequest, code: 10051,
				body: legyEnvelope("TApplicationException", int(appErr.Type), "", nil)}
		}
		return nil, requestFailure("response_decode", err)
	}
	if msgType != thrift.MessageReply {
		return nil, requestFailure("response_decode", fmt.Errorf("unexpected message type %d", msgType))
	}
	if !reply.Has(0) {
		for id, v := range reply {
			if exc, ok := v.(thrift.Struct); ok && id != 0 {
				return nil, legyException(exceptionName, exc)
			}
		}
	}
	return reply, nil
}

func legyException(name string, exc thrift.Struct) error {
	code := int(exc.I32(1))
	status := http.StatusBadRequest
	if name == "TalkException" {
		switch code {
		case talkExceptionAuthenticationFailed, talkExceptionNotAvailableSession,
			talkExceptionNotAuthorizedSession, talkExceptionNotAuthenticated,
			talkExceptionMustRefreshV3Token:
			// The server did not run the call; 401 also marks it as an
			// authoritative rejection for mutation outcomes.
			status = http.StatusUnauthorized
		}
	}
	data := map[string]any{"name": name, "message": name, "code": code}
	switch name {
	case "SecondaryQrCodeException":
		data["alertMessage"] = exc.Str(2)
	case "AccessTokenRefreshException":
		data["reasonCode"] = exc.I64(2)
	default:
		data["reason"] = exc.Str(2)
		data["parameterMap"] = exc.StringMap(3)
	}
	return &ResponseError{Status: status, code: 10051, body: legyEnvelopeData(data)}
}

func legyEnvelope(name string, code int, reason string, params map[string]string) string {
	return legyEnvelopeData(map[string]any{"name": name, "message": name, "code": code, "reason": reason, "parameterMap": params})
}

func legyEnvelopeData(data map[string]any) string {
	body, _ := json.Marshal(map[string]any{"code": 10051, "message": "RESPONSE_ERROR", "data": data})
	return string(body)
}

// legyServices maps gateway service names to LEGY paths and exception names.
var legyServices = map[string]struct{ path, exception string }{
	"TalkService":    {legyTalkPath, "TalkException"},
	"ChannelService": {legyChannelPath, "ChannelException"},
	"AuthService":    {legyAuthServicePath, "TalkException"},
	"SyncService":    {legySyncPath, "TalkException"},
}

// legyRoutes overrides the service path for unauthenticated login calls and
// for logoutZ, which LINE serves on its own path (linejs AuthService.logoutZ).
var legyRoutes = map[string]struct{ path, access string }{
	"AuthService/logoutZ":          {legyLogoutPath, ""},
	"TalkService/getRSAKeyInfo":    {legyRSAKeyPath, "-"},
	"AuthService/loginV2":          {legyAuthPath, "-"},
	"AuthService/confirmE2EELogin": {legyAuthPath, "-"},
}

// legyDefaultArgs fills arguments the gateway did not need. beeper/line PR
// #372 sends syncReason 2 on these LEGY calls.
var legyDefaultArgs = map[string][]any{
	"TalkService/getAllContactIds":            {2},
	"TalkService/getBlockedContactIds":        {2},
	"TalkService/getBlockedRecommendationIds": {2},
}

// callLEGYRPC serves a gateway-style call over LEGY and returns the gateway
// JSON envelope, so method code and its validation stay transport-neutral.
func (c *Client) callLEGYRPC(ctx context.Context, service, method string, args []any) ([]byte, error) {
	if service == "BuddyService" && method == "getBuddyProfile" {
		// LEGY has no gateway equivalent; report the endpoint unavailable so
		// callers use their existing fallback.
		return nil, &ResponseError{Status: http.StatusNotFound, code: 10001}
	}
	schema, err := loadLEGYSchema()
	if err != nil {
		return nil, err
	}
	m, ok := schema.methods[service+"/"+method]
	svc, known := legyServices[service]
	if !ok || !known {
		return nil, fmt.Errorf("%s/%s is not available over LEGY", service, method)
	}
	call := legyCall{path: svc.path, method: method}
	if route, ok := legyRoutes[service+"/"+method]; ok {
		call.path, call.access = route.path, route.access
	}
	if len(args) == 0 {
		args = legyDefaultArgs[service+"/"+method]
	}
	if call.fields, err = encodeLEGYArgs(m, args); err != nil {
		return nil, err
	}
	reply, err := c.callLEGY(ctx, call, svc.exception)
	if err != nil {
		return nil, err
	}
	var data any
	if v, ok := reply[0]; ok && m.result.kind != kindVoid {
		if data, err = fromThrift(m.result, v, method); err != nil {
			return nil, requestFailure("response_decode", err)
		}
	}
	return json.Marshal(map[string]any{"code": 0, "message": "OK", "data": data})
}
