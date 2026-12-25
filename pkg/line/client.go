package line

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	gen "github.com/kongesque/line-cli/pkg"
	"github.com/kongesque/line-cli/pkg/line/password"
)

const (
	BaseURL               = "https://line-chrome-gw.line-apps.com/api/talk/thrift/Talk"
	ShopBaseURL           = "https://line-chrome-gw.line-apps.com/api/shop/thrift/ShopService"
	ExtensionVersion      = "3.7.2"
	UserAgent             = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36"
	rpcClientTimeout      = 30 * time.Second
	obsMaxRetries         = 5
	lineApplicationHeader = "CHROMEOS\t" + ExtensionVersion + "\tChrome_OS\t"
	// OBS uploads have always sent the header without the trailing tab.
	chromeOBSUploadApplication = "CHROMEOS\t3.7.2\tChrome_OS"
	albumPreviewChannelID      = "1341209850"
	albumPreviewTID            = "f482x482"
)

var (
	obsRetryDelay = 2 * time.Second

	ErrOBSObjectNotFound     = errors.New("LINE OBS object not found")
	ErrOBSEncodingIncomplete = errors.New("LINE OBS object encoding incomplete")
	ErrOBSObjectValidation   = errors.New("LINE OBS object validation failed")
	ErrOBSSizeLimit          = errors.New("OBS object exceeds download size limit")
)

type Client struct {
	HTTPClient        *http.Client
	OBSClient         *http.Client
	PublicMediaClient *http.Client
	AccessToken       string

	// Transport selects the LINE for Chrome gateway (default) or LEGY.
	Transport Transport
	// Device overrides the LEGY device profile; LEGYBaseURL overrides the
	// LEGY host (tests only).
	Device      DeviceProfile
	LEGYBaseURL string

	// qrSession and qrNonce carry the LEGY QR nonce to the final login.
	qrSession, qrNonce string

	channelTokenMu    sync.Mutex
	channelTokenCache map[string]cachedChannelAccessToken

	obsTokenMu     sync.Mutex
	obsTokenCache  string
	obsTokenExpiry time.Time

	clockMu     sync.Mutex
	serverClock time.Time
	localClock  time.Time
	// nextAccess records only that a LEGY response carried x-line-next-access;
	// nextAccessChecked, that any LEGY response arrived. The header's value is
	// never read or kept.
	nextAccess, nextAccessChecked bool
}

// ResponseClock returns the Date header of the latest gateway response and
// the local time it arrived, for clock-skew diagnostics. ok is false when no
// response carried a valid Date header.
func (c *Client) ResponseClock() (server, local time.Time, ok bool) {
	c.clockMu.Lock()
	defer c.clockMu.Unlock()
	return c.serverClock, c.localClock, !c.serverClock.IsZero()
}

// NextAccessHeader reports whether any LEGY response to this client carried an
// x-line-next-access header. ok is false until a LEGY response arrives. linejs
// switches to that token; line-cli does not, and records the header's presence
// to learn whether LEGY sends it.
func (c *Client) NextAccessHeader() (seen, ok bool) {
	c.clockMu.Lock()
	defer c.clockMu.Unlock()
	return c.nextAccess, c.nextAccessChecked
}

func (c *Client) recordNextAccess(h http.Header) {
	c.clockMu.Lock()
	defer c.clockMu.Unlock()
	c.nextAccessChecked = true
	if h.Get("x-line-next-access") != "" {
		c.nextAccess = true
	}
}

func (c *Client) recordClock(h http.Header) {
	server, err := http.ParseTime(h.Get("Date"))
	if err != nil {
		return
	}
	c.clockMu.Lock()
	c.serverClock, c.localClock = server, time.Now()
	c.clockMu.Unlock()
}

type OBSDownloadOptions struct {
	// MaxBytes bounds the downloaded object when positive; zero uses 20 MiB plus the authentication tag.
	MaxBytes int64
	TID      string
	OBSPop   string
}

type cachedChannelAccessToken struct {
	token     string
	expiresAt time.Time
}

func NewClient(token string) *Client {
	return &Client{
		HTTPClient:  &http.Client{Timeout: rpcClientTimeout},
		OBSClient:   &http.Client{},
		AccessToken: token,
	}
}

func (c *Client) obsHTTPClient() *http.Client {
	if c.OBSClient != nil {
		return c.OBSClient
	}
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{}
}

func (c *Client) Login(email, pass, certificate string) (*LoginResult, error) {
	// 1. Get RSA Key Info
	rsaKey, err := c.GetRSAKeyInfo()
	if err != nil {
		return nil, fmt.Errorf("failed to get RSA key info: %w", err)
	}

	// 2. Encrypt Password
	encryptedPass, err := password.EncryptPassword(email, pass, rsaKey.SessionKey, rsaKey.NValue, rsaKey.EValue)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt password: %w", err)
	}

	// 3. Generate E2EE Secret
	secretRes, err := c.loginSecret()
	if err != nil {
		return nil, fmt.Errorf("failed to generate e2ee secret: %w", err)
	}

	// 4. LoginV2
	// Identifier is KeyName when using RSA; certificate allows skipping PIN verification
	noE2EE := false
	respBytes, err := c.LoginV2(rsaKey.KeyName, encryptedPass, certificate, secretRes.Secret)
	if err != nil && isLoginNotSupported(err) {
		// LSOFF: E2EE login not supported, retry without secret using fresh RSA key
		log.Printf("[LINE] E2EE login not supported, retrying without secret (LSOFF)")
		noE2EE = true
		rsaKey2, err2 := c.GetRSAKeyInfo()
		if err2 != nil {
			return nil, fmt.Errorf("failed to get RSA key info for LSOFF retry: %w", err2)
		}
		encryptedPass2, err2 := password.EncryptPassword(email, pass, rsaKey2.SessionKey, rsaKey2.NValue, rsaKey2.EValue)
		if err2 != nil {
			return nil, fmt.Errorf("failed to encrypt password for LSOFF retry: %w", err2)
		}
		// LINEJS sends the saved certificate on this type-0 login too.
		respBytes, err = c.LoginV2WithType(0, rsaKey2.KeyName, encryptedPass2, certificate, "")
	}
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}

	var wrapper struct {
		Code    int         `json:"code"`
		Message string      `json:"message"`
		Data    LoginResult `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse login response: %w", err)
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("loginV2 failed: %s (code %d)", wrapper.Message, wrapper.Code)
	}
	res := wrapper.Data
	if res.PinCode != "" {
		res.Pin = res.PinCode
	} else {
		res.Pin = secretRes.Pin // Store locally for display
	}

	res.NoE2EE = noE2EE

	// Prefer the V3 token if present, otherwise fall back to legacy authToken.
	// LINE returns only the V3 token when re-authenticating with a stored
	// certificate, so callers that key on AuthToken would otherwise fall into
	// the PIN flow despite the login succeeding.
	if res.TokenV3IssueResult != nil && res.TokenV3IssueResult.AccessToken != "" {
		res.AuthToken = res.TokenV3IssueResult.AccessToken
		c.AccessToken = res.TokenV3IssueResult.AccessToken
	} else if res.AuthToken != "" {
		c.AccessToken = res.AuthToken
	}
	return &res, nil
}

// ClearLoginKey releases the email flow's ephemeral key after completion or
// failure. Call only after keychain export. An active QR lease cannot be cleared.
func (c *Client) ClearLoginKey() error {
	if c.legy() {
		return gen.GetGoRunner().ClearLoginKey()
	}
	r, err := gen.GetRunner()
	if err != nil {
		return err
	}
	return r.ClearLoginKey()
}

func isLoginNotSupported(err error) bool {
	if err == nil {
		return false
	}
	if isExceptionCode(err, "TalkException", 89) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "\"code\":89") || strings.Contains(msg, "not supported")
}

func (c *Client) WaitForLogin(verifier string, noE2EE bool) (*LoginResult, error) {
	if c.legy() {
		return c.legyWaitForLogin(verifier, noE2EE)
	}
	if noE2EE {
		return c.waitForLoginJQ(verifier)
	}
	return c.waitForLoginLF1(verifier)
}

// waitForLoginJQ polls the JQ endpoint for LSOFF accounts (no E2EE).
func (c *Client) waitForLoginJQ(verifier string) (*LoginResult, error) {
	url := "https://line-chrome-gw.line-apps.com/api/talk/long-polling/JQ"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("x-line-chrome-version", ExtensionVersion)
	req.Header.Set("x-lal", "en_US")
	req.Header["X-Line-Session-ID"] = []string{verifier}
	req.Header["X-LST"] = []string{"180000"}

	hmacRunner, err := gen.GetRunner()
	if err != nil {
		return nil, fmt.Errorf("failed to get HMAC runner: %w", err)
	}

	path := strings.Split(url, "https://line-chrome-gw.line-apps.com")[1]
	signature, err := hmacRunner.GetSignature(path, "", c.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to generate HMAC for polling: %w", err)
	}
	req.Header.Set("x-hmac", signature)

	pollClient := c.loginPollHTTPClient(200 * time.Second)
	resp, err := doLINERequest(pollClient, req)
	if err != nil {
		return nil, err
	}

	body, err := readResponseBody(resp, maxRPCResponseBytes)
	if err != nil {
		return nil, err
	}
	if err := checkLoginPollingStatus(resp.StatusCode, body); err != nil {
		return nil, err
	}

	// JQ response: {"data":{"result":{"verifier":"...","authPhase":"QRCODE_VERIFIED",...}}}
	var wrapper struct {
		Code    *int   `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Result struct {
				Verifier  string `json:"verifier"`
				AuthPhase string `json:"authPhase"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse JQ polling response: %w", err)
	}
	if wrapper.Code != nil && *wrapper.Code != 0 {
		return nil, loginPollingError(resp.StatusCode, body)
	}

	if wrapper.Data.Result.AuthPhase != "QRCODE_VERIFIED" {
		return nil, fmt.Errorf("JQ polling: unexpected authPhase %q", wrapper.Data.Result.AuthPhase)
	}

	finalVerifier := strings.TrimSpace(wrapper.Data.Result.Verifier)
	if finalVerifier == "" {
		finalVerifier = verifier
	}
	log.Printf("[LINE] JQ poll verified, finalizing non-E2EE login")
	res, err := c.LoginV2WithVerifier(finalVerifier)
	if err != nil {
		return nil, fmt.Errorf("non-E2EE login finalization failed: %w", err)
	}
	res.NoE2EE = true
	return res, nil
}

func (c *Client) loginPollHTTPClient(timeout time.Duration) *http.Client {
	pollClient := &http.Client{Timeout: timeout}
	if c.HTTPClient != nil && c.HTTPClient.Transport != nil {
		pollClient.Transport = c.HTTPClient.Transport
	}
	return pollClient
}

// checkLoginPollingStatus detects gateway 10052 + nested statusCode 410
// (verification expired) or non-200 HTTP failures on LF1/JQ polling without
// leaking raw server bodies.
func checkLoginPollingStatus(httpStatus int, body []byte) error {
	var envelope struct {
		Code *int `json:"code"`
		Data struct {
			StatusCode int `json:"statusCode"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &envelope) == nil && envelope.Code != nil && *envelope.Code == 10052 && envelope.Data.StatusCode == http.StatusGone {
		return ErrLoginVerificationExpired
	}
	if httpStatus != http.StatusOK {
		return loginPollingError(httpStatus, body)
	}
	return nil
}

func loginPollingError(httpStatus int, body []byte) error {
	if err := responseError(httpStatus, body); err != nil {
		return err
	}
	return &ResponseError{Status: httpStatus}
}

// waitForLoginLF1 polls the LF1 endpoint for LSON accounts (E2EE).
func (c *Client) waitForLoginLF1(verifier string) (*LoginResult, error) {
	url := "https://line-chrome-gw.line-apps.com/api/talk/long-polling/LF1"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("x-line-chrome-version", ExtensionVersion)
	req.Header.Set("x-lal", "en_US")
	req.Header["X-Line-Session-ID"] = []string{verifier}
	req.Header["X-LST"] = []string{"110000"}

	hmacRunner, err := gen.GetRunner()
	if err != nil {
		return nil, fmt.Errorf("failed to get HMAC runner: %w", err)
	}

	path := strings.Split(url, "https://line-chrome-gw.line-apps.com")[1]
	signature, err := hmacRunner.GetSignature(path, "", c.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to generate HMAC for polling: %w", err)
	}
	req.Header.Set("x-hmac", signature)

	pollClient := c.loginPollHTTPClient(120 * time.Second)
	resp, err := doLINERequest(pollClient, req)
	if err != nil {
		return nil, err
	}

	body, err := readResponseBody(resp, maxRPCResponseBytes)
	if err != nil {
		return nil, err
	}
	if err := checkLoginPollingStatus(resp.StatusCode, body); err != nil {
		return nil, err
	}

	var wrapper struct {
		Code    *int               `json:"code"`
		Message string             `json:"message"`
		Data    LoginPollingResult `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse LF1 polling response: %w", err)
	}
	if wrapper.Code != nil && *wrapper.Code != 0 {
		return nil, loginPollingError(resp.StatusCode, body)
	}

	meta := wrapper.Data.Result.Metadata

	// LSON path: confirm E2EE handshake first, then finalize with verifier
	if meta.EncryptedKeyChain != "" && meta.PublicKey != "" {
		if err := c.ConfirmE2EELogin(verifier, meta.PublicKey, meta.EncryptedKeyChain); err != nil {
			log.Printf("[LINE] ConfirmE2EELogin failed: %v", err)
		} else {
			if res, err := c.LoginV2WithVerifier(verifier); err != nil {
				log.Printf("[LINE] LoginV2WithVerifier failed: %v", err)
			} else {
				res.EncryptedKeyChain = meta.EncryptedKeyChain
				res.E2EEPublicKey = meta.PublicKey
				res.E2EEVersion = meta.E2EEVersion
				res.E2EEKeyID = meta.KeyID
				return res, nil
			}
		}
	}

	// Direct token in LF1 response (some login flows)
	if meta.AuthToken != "" || meta.Certificate != "" {
		return &LoginResult{
			AuthToken:   meta.AuthToken,
			Certificate: meta.Certificate,
		}, nil
	}

	// Fallback: try finalizing with verifier directly
	log.Printf("[LINE] No E2EE key chain in LF1 response, attempting direct login")
	if res, err := c.LoginV2WithVerifier(verifier); err != nil {
		return nil, fmt.Errorf("login finalization failed: %w", err)
	} else {
		return res, nil
	}
}

func (c *Client) GetRSAKeyInfo() (*RSAKeyInfo, error) {
	// callRPC args marshals to [1]
	resp, err := c.callRPC("TalkService", "getRSAKeyInfo", 1)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int        `json:"code"`
		Message string     `json:"message"`
		Data    RSAKeyInfo `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

func (c *Client) callRPC(service, method string, args ...interface{}) ([]byte, error) {
	return c.callRPCContext(context.Background(), service, method, args...)
}

func (c *Client) callRPCContext(ctx context.Context, service, method string, args ...interface{}) ([]byte, error) {
	return c.callRPCWithBaseURLContext(ctx, BaseURL, service, method, args...)
}

func (c *Client) callShopRPC(service, method string, args ...interface{}) ([]byte, error) {
	return c.callRPCWithBaseURL(ShopBaseURL, service, method, args...)
}

func (c *Client) callRPCWithBaseURL(baseURL, service, method string, args ...interface{}) ([]byte, error) {
	return c.callRPCWithBaseURLContext(context.Background(), baseURL, service, method, args...)
}

func (c *Client) callRPCWithBaseURLContext(ctx context.Context, baseURL, service, method string, args ...interface{}) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.legy() {
		if baseURL != BaseURL {
			return nil, fmt.Errorf("%s/%s is not available over LEGY", service, method)
		}
		return c.callLEGYRPC(ctx, service, method, args)
	}
	url := fmt.Sprintf("%s/%s/%s", baseURL, service, method)

	var bodyBytes []byte
	if len(args) == 0 {
		bodyBytes = []byte("[]")
	} else {
		var err error
		bodyBytes, err = json.Marshal(args)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal args: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("x-line-chrome-version", ExtensionVersion)
	req.Header.Set("x-line-application", "CHROMEOS\t3.7.2\tChrome_OS")
	req.Header.Set("x-lal", "en_US")
	if c.AccessToken != "" {
		req.Header.Set("x-line-access", c.AccessToken)
		req.Header.Set("Cookie", fmt.Sprintf("lct=%s", c.AccessToken))
	}

	hmacRunner, err := gen.GetRunner()
	if err != nil {
		return nil, fmt.Errorf("failed to get HMAC runner: %w", err)
	}

	signature, err := hmacRunner.GetSignature(strings.Split(url, "https://line-chrome-gw.line-apps.com")[1], string(bodyBytes), c.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to generate HMAC signature: %w", err)
	}
	req.Header.Set("x-hmac", signature)

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	resp, err := doLINERequest(c.HTTPClient, req)
	if err != nil {
		return nil, requestFailure("transport", err)
	}
	c.recordClock(resp.Header)

	respBody, err := readResponseBody(resp, maxRPCResponseBytes)
	if err != nil {
		return nil, requestFailure("response_read", err)
	}
	if err := responseError(resp.StatusCode, respBody); err != nil && (resp.StatusCode != 200 || IsAuthError(err)) {
		return nil, err
	}
	// Non-authentication envelopes retain the method-specific capability handling.
	return respBody, nil
}

// ConfirmE2EELogin completes the E2EE handshake after LF1 by hashing the encrypted key
// chain and posting it alongside the verifier.
func (c *Client) ConfirmE2EELogin(verifier, serverPublicKeyB64, encryptedKeyChainB64 string) error {
	runner, err := gen.GetRunner()
	if err != nil {
		return fmt.Errorf("failed to init runner: %w", err)
	}

	hash, err := runner.GenerateConfirmHash(serverPublicKeyB64, encryptedKeyChainB64)
	if err != nil {
		return fmt.Errorf("failed to derive confirm hash: %w", err)
	}

	bodyBytes, err := json.Marshal([]string{verifier, hash})
	if err != nil {
		return fmt.Errorf("failed to marshal confirm payload: %w", err)
	}

	url := "https://line-chrome-gw.line-apps.com/api/talk/thrift/Talk/AuthService/confirmE2EELogin"
	respBytes, err := c.postWithHMAC(url, bodyBytes)
	if err != nil {
		return err
	}

	var wrapper struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    string `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &wrapper); err != nil {
		return fmt.Errorf("failed to parse confirmE2EELogin response: %w", err)
	}
	if wrapper.Code != 0 {
		return fmt.Errorf("confirmE2EELogin failed: %s", wrapper.Message)
	}

	return nil
}

// postWithHMAC is a small helper for non-standard RPC endpoints that still expect
// the same headers and HMAC signature as the Talk endpoints.
func (c *Client) postWithHMAC(fullURL string, body []byte) ([]byte, error) {
	return c.postWithHMACContext(context.Background(), fullURL, body)
}

func (c *Client) postWithHMACContext(ctx context.Context, fullURL string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("x-line-chrome-version", ExtensionVersion)
	req.Header.Set("x-line-application", "CHROMEOS\t3.7.2\tChrome_OS")
	req.Header.Set("x-lal", "en_US")
	if c.AccessToken != "" {
		req.Header.Set("x-line-access", c.AccessToken)
		req.Header.Set("Cookie", fmt.Sprintf("lct=%s", c.AccessToken))
	}

	hmacRunner, err := gen.GetRunner()
	if err != nil {
		return nil, fmt.Errorf("failed to get HMAC runner: %w", err)
	}

	path := strings.Split(fullURL, "https://line-chrome-gw.line-apps.com")[1]
	signature, err := hmacRunner.GetSignature(path, string(body), c.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to generate HMAC signature: %w", err)
	}
	req.Header.Set("x-hmac", signature)

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	resp, err := doLINERequest(c.HTTPClient, req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	respBody, err := readResponseBody(resp, maxRPCResponseBytes)
	if err != nil {
		return nil, fmt.Errorf("read LINE response: %w", err)
	}
	if err := responseError(resp.StatusCode, respBody); err != nil {
		return nil, err
	}
	return respBody, nil
}

func (c *Client) RefreshAccessToken(refreshToken string) (*TokenV3IssueResult, error) {
	return c.RefreshAccessTokenContext(context.Background(), refreshToken, 0)
}

func (c *Client) RefreshAccessTokenContext(ctx context.Context, refreshToken string, retryCount int) (*TokenV3IssueResult, error) {
	if c.legy() {
		return c.legyRefreshAccessToken(ctx, refreshToken)
	}
	url := "https://line-chrome-gw.line-apps.com/api/auth/tokenRefresh"

	reqBody := RefreshAccessTokenRequest{
		RefreshToken: refreshToken,
		RetryCount:   retryCount,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal refresh request: %w", err)
	}

	respBytes, err := c.postWithHMACContext(ctx, url, bodyBytes)
	if err != nil {
		return nil, refreshFailure(err)
	}
	// Other gateway calls reply with a {code, message, data} envelope, and
	// beeper/line#260 decodes a wrapped refresh reply; accept that and the bare
	// token. A reply dropped here may already have rotated the refresh token on
	// the server, stranding the session (kongesque/line-cli#29).
	res, err := parseTokenRefresh(respBytes)
	if err != nil {
		return nil, err
	}

	// The session owner publishes credentials only after persistence.

	return res, nil
}

func parseTokenRefresh(body []byte) (*TokenV3IssueResult, error) {
	var envelope struct {
		TokenV3IssueResult
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, requestFailure("response_envelope", fmt.Errorf("failed to parse refresh response: %w", err))
	}
	res := envelope.TokenV3IssueResult
	if data := bytes.TrimSpace(envelope.Data); len(data) > 0 && !bytes.Equal(data, []byte("null")) {
		res = TokenV3IssueResult{}
		if err := json.Unmarshal(data, &res); err != nil {
			return nil, requestFailure("response_envelope", fmt.Errorf("failed to parse refresh response: %w", err))
		}
	}
	// A success reply without an access token must not clear credentials; the
	// caller keeps the saved session and reports the failure.
	if res.AccessToken == "" {
		return nil, requestFailure("response_envelope", errors.New("refresh response missing access token"))
	}
	return &res, nil
}

const OBSBaseURL = "https://obs.line-apps.com"

// obsTypeFromSID maps the OBS SID to the correct "type" field in X-Obs-Params.
// Encrypted endpoints (emi/emv/emf/ema) expect "file" since the data is opaque binary.
// The plain "m" endpoint defaults to "image" — use UploadOBSPlain for other types.
func obsTypeFromSID(sid string) string {
	if sid == "m" {
		return "image"
	}
	return "file"
}

// UploadOBSPlain uploads plain (non-E2EE) media to a specific OID via the "m" endpoint.
// obsType should be "image", "video", "audio", or "file".
func (c *Client) UploadOBSPlain(data []byte, oid string, obsType string) error {
	return c.UploadOBSPlainContext(context.Background(), data, oid, obsType)
}

func (c *Client) UploadOBSPlainContext(ctx context.Context, data []byte, oid string, obsType string) error {
	obsToken, err := c.AcquireEncryptedAccessTokenContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire OBS token: %w", err)
	}

	url := fmt.Sprintf("%s/r/talk/m/%s", OBSBaseURL, oid)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create OBS request: %w", err)
	}

	name := fmt.Sprintf("%d", time.Now().UnixMilli())
	if obsType == "image" {
		name += ".jpg"
	}
	obsParams := map[string]string{
		"ver":  "2.0",
		"name": name,
		"type": obsType,
	}
	obsParamsJSON, _ := json.Marshal(obsParams)
	obsParamsB64 := base64.StdEncoding.EncodeToString(obsParamsJSON)

	c.setClientIdentity(req, chromeOBSUploadApplication)
	req.Header.Set("x-lal", "en_US")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Obs-Params", obsParamsB64)
	req.Header.Set("x-line-access", obsToken)

	if err := ctx.Err(); err != nil {
		return err
	}
	resp, err := doLINERequest(c.obsHTTPClient(), req)
	if err != nil {
		return fmt.Errorf("OBS upload request failed: %w", err)
	}

	_, err = readResponseBody(resp, maxOBSMetadataBytes)
	if err != nil {
		return err
	}

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return fmt.Errorf("OBS upload failed (%d)", resp.StatusCode)
	}

	return nil
}

// UploadOBS uploads media to LINE's Object Storage and returns the Object ID (OID).
// Default uses "emi" SID for images
func (c *Client) UploadOBS(data []byte) (string, error) {
	return c.UploadOBSWithSID(data, "emi")
}

// SID: emi (images), emv (videos), ema (audio), emf (files)
func (c *Client) UploadOBSWithSID(data []byte, sid string) (string, error) {
	return c.UploadOBSWithSIDContext(context.Background(), data, sid)
}

func (c *Client) UploadOBSWithSIDContext(ctx context.Context, data []byte, sid string) (string, error) {
	// First, acquire the OBS-specific encrypted access token
	obsToken, err := c.AcquireEncryptedAccessTokenContext(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to acquire OBS token: %w", err)
	}

	// Generate a random Request ID (UUID-like)
	reqIDBytes := make([]byte, 16)
	if _, err := rand.Read(reqIDBytes); err != nil {
		return "", fmt.Errorf("failed to generate reqID: %w", err)
	}
	reqID := fmt.Sprintf("%x-%x-%x-%x-%x", reqIDBytes[0:4], reqIDBytes[4:6], reqIDBytes[6:8], reqIDBytes[8:10], reqIDBytes[10:])

	url := fmt.Sprintf("%s/r/talk/%s/reqid-%s", OBSBaseURL, sid, reqID)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("failed to create OBS request: %w", err)
	}

	// Construct X-Obs-Params header (base64 encoded JSON)
	obsParams := map[string]string{
		"ver":  "2.0",
		"name": fmt.Sprintf("%d", time.Now().UnixMilli()),
		"type": obsTypeFromSID(sid),
	}
	obsParamsJSON, _ := json.Marshal(obsParams)
	obsParamsB64 := base64.StdEncoding.EncodeToString(obsParamsJSON)

	c.setClientIdentity(req, chromeOBSUploadApplication)
	req.Header.Set("x-lal", "en_US")
	// OBS expects application/octet-stream for binary uploads
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Obs-Params", obsParamsB64)

	// Use the OBS-specific access token
	req.Header.Set("x-line-access", obsToken)

	if err := ctx.Err(); err != nil {
		return "", err
	}
	resp, err := doLINERequest(c.obsHTTPClient(), req)
	if err != nil {
		return "", fmt.Errorf("OBS upload request failed: %w", err)
	}

	_, err = readResponseBody(resp, maxOBSMetadataBytes)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return "", fmt.Errorf("OBS upload failed (%d)", resp.StatusCode)
	}

	// The OID is typically returned in the x-obs-oid header
	oid := resp.Header.Get("x-obs-oid")
	if oid == "" {
		// Fallback: checks if reqID is used as OID or if body contains it (rare for this endpoint)
		return "", fmt.Errorf("OBS upload succeeded but no x-obs-oid header returned")
	}

	return oid, nil
}

// UploadOBSWithOID uploads data to a specific OID (used for preview/thumbnail uploads)
func (c *Client) UploadOBSWithOID(data []byte, oid string) error {
	return c.UploadOBSWithOIDAndSID(data, oid, "emi")
}

// UploadOBSWithOIDAndSID uploads data to a specific OID with a specific SID
func (c *Client) UploadOBSWithOIDAndSID(data []byte, oid string, sid string) error {
	return c.UploadOBSWithOIDAndSIDContext(context.Background(), data, oid, sid)
}

// UploadOBSWithOIDAndSIDContext uploads a prepared encrypted preview once.
func (c *Client) UploadOBSWithOIDAndSIDContext(ctx context.Context, data []byte, oid string, sid string) error {
	obsToken, err := c.AcquireEncryptedAccessTokenContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire OBS token: %w", err)
	}

	url := fmt.Sprintf("%s/r/talk/%s/%s", OBSBaseURL, sid, oid)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create OBS request: %w", err)
	}

	// Construct X-Obs-Params header (base64 encoded JSON)
	obsParams := map[string]string{
		"ver":  "2.0",
		"name": fmt.Sprintf("%d", time.Now().UnixMilli()),
		"type": obsTypeFromSID(sid),
	}
	obsParamsJSON, _ := json.Marshal(obsParams)
	obsParamsB64 := base64.StdEncoding.EncodeToString(obsParamsJSON)

	c.setClientIdentity(req, chromeOBSUploadApplication)
	req.Header.Set("x-lal", "en_US")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-Obs-Params", obsParamsB64)
	req.Header.Set("x-line-access", obsToken)

	if err := ctx.Err(); err != nil {
		return err
	}
	resp, err := doLINERequest(c.obsHTTPClient(), req)
	if err != nil {
		return fmt.Errorf("OBS upload request failed: %w", err)
	}

	_, err = readResponseBody(resp, maxOBSMetadataBytes)
	if err != nil {
		return err
	}

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return fmt.Errorf("OBS upload failed (%d)", resp.StatusCode)
	}

	return nil
}

// DownloadOBS retrieves media from LINE's Object Storage using the OID.
func (c *Client) DownloadOBS(ctx context.Context, oid string, messageID string) ([]byte, error) {
	return c.DownloadOBSWithSID(ctx, oid, messageID, "emi")
}

func (c *Client) DownloadOBSWithOptions(ctx context.Context, oid string, messageID string, opts OBSDownloadOptions) ([]byte, error) {
	return c.DownloadOBSWithSIDOptions(ctx, oid, messageID, "emi", opts)
}

func (c *Client) DownloadOBSWithSID(ctx context.Context, oid string, messageID string, sid string) ([]byte, error) {
	return c.DownloadOBSWithSIDOptions(ctx, oid, messageID, sid, OBSDownloadOptions{})
}

func (c *Client) DownloadOBSWithSIDOptions(ctx context.Context, oid string, messageID string, sid string, opts OBSDownloadOptions) ([]byte, error) {
	return inMemory(func(w io.Writer) error { return c.DownloadOBSTo(ctx, w, oid, messageID, sid, opts) })
}

// DownloadOBSTo streams a talk object to w. Nothing is written before the server
// starts sending the object, but w can hold part of it when an error is returned.
func (c *Client) DownloadOBSTo(ctx context.Context, w io.Writer, oid, messageID, sid string, opts OBSDownloadOptions) error {
	return c.downloadOBSWithServiceAndSIDOptions(ctx, w, "talk", sid, oid, messageID, opts)
}

// inMemory collects a streamed download and never returns a partial object.
func inMemory(download func(io.Writer) error) ([]byte, error) {
	var body bytes.Buffer
	if err := download(&body); err != nil {
		return nil, err
	}
	return body.Bytes(), nil
}

// DownloadOBSPublicResource downloads a public OBS resource referenced by
// message content metadata. Relative paths starting with "/" are fetched from
// OBSBaseURL; absolute http(s) URLs are fetched via the SSRF-hardened public
// media client without LINE authentication headers.
func (c *Client) DownloadOBSPublicResource(ctx context.Context, resourceURL string) ([]byte, error) {
	return c.DownloadOBSPublicResourceWithOptions(ctx, resourceURL, OBSDownloadOptions{})
}

func (c *Client) DownloadOBSPublicResourceWithOptions(ctx context.Context, resourceURL string, opts OBSDownloadOptions) ([]byte, error) {
	return inMemory(func(w io.Writer) error { return c.DownloadOBSPublicResourceTo(ctx, w, resourceURL, opts) })
}

// DownloadOBSPublicResourceTo streams a public OBS resource path or external
// http(s) DOWNLOAD_URL to w while enforcing opts.MaxBytes and network safety
// policies. LINE auth headers are never sent. w can hold part of the resource
// when an error is returned.
func (c *Client) DownloadOBSPublicResourceTo(ctx context.Context, w io.Writer, resourceURL string, opts OBSDownloadOptions) error {
	parsed, err := url.Parse(resourceURL)
	if err != nil {
		return fmt.Errorf("%w: invalid resource URL", ErrPublicMediaBlocked)
	}
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = maxMediaResponseBytes
	}
	var (
		resp *http.Response
	)
	if parsed.IsAbs() {
		if _, _, err := validatePublicMediaURL(parsed); err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, resourceURL, nil)
		if err != nil {
			return fmt.Errorf("failed to create public media request: %w", err)
		}
		req.Header.Set("User-Agent", UserAgent)
		if err := ctx.Err(); err != nil {
			return err
		}
		resp, err = c.publicMediaHTTPClient(maxBytes).Do(req)
		if err != nil {
			return err
		}
	} else {
		if parsed.Host != "" || !strings.HasPrefix(parsed.Path, "/") || strings.HasPrefix(resourceURL, "//") {
			return fmt.Errorf("%w: public resource must be an absolute path or http(s) URL", ErrPublicMediaBlocked)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, OBSBaseURL+resourceURL, nil)
		if err != nil {
			return fmt.Errorf("failed to create public OBS resource request: %w", err)
		}
		req.Header.Set("User-Agent", c.userAgent())
		if err := ctx.Err(); err != nil {
			return err
		}
		resp, err = doLINERequest(c.obsHTTPClient(), req)
		if err != nil {
			return fmt.Errorf("public OBS resource request failed: %w", err)
		}
	}
	switch resp.StatusCode {
	case http.StatusOK:
		if err := copyMediaBody(w, resp, maxBytes); err != nil {
			return fmt.Errorf("failed to read public resource response: %w", err)
		}
		return nil
	case http.StatusAccepted:
		_, _ = readResponseBody(resp, maxErrorResponseBytes)
		return ErrOBSEncodingIncomplete
	case http.StatusNotFound:
		_, _ = readResponseBody(resp, maxErrorResponseBytes)
		return ErrOBSObjectNotFound
	default:
		_, _ = readResponseBody(resp, maxErrorResponseBytes)
		return &PublicMediaStatusError{Status: resp.StatusCode}
	}
}

// DownloadOBSResource retrieves a non-talk resource using the service, SID,
// and OID supplied by LINE metadata. Album post previews use service "album"
// and SID "a".
func (c *Client) DownloadOBSResource(ctx context.Context, service, sid, oid, messageID string) ([]byte, error) {
	return inMemory(func(w io.Writer) error {
		return c.downloadOBSWithServiceAndSIDOptions(ctx, w, service, sid, oid, messageID, OBSDownloadOptions{})
	})
}

// DownloadAlbumPreview retrieves the thumbnail referenced by an album post
// notification. Album thumbnails use a dedicated TID and are authorized by the
// notification's chatId through LINE's Chrome home channel token.
func (c *Client) DownloadAlbumPreview(ctx context.Context, oid, chatID, albumID string) ([]byte, error) {
	if err := validateAlbumPreviewInputs(oid, chatID, albumID); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	channelToken, err := c.AcquireChannelAccessTokenContext(ctx, albumPreviewChannelID)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire album preview channel token: %w", err)
	}

	requestURL := fmt.Sprintf(
		"%s/r/album/a/%s/%s",
		OBSBaseURL,
		url.PathEscape(oid),
		albumPreviewTID,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create album preview request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent())
	req.Header.Set("X-Line-ChannelToken", channelToken)
	req.Header.Set("X-Line-Mid", chatID)
	if albumID != "" {
		req.Header.Set("X-Line-Album", albumID)
	}
	if c.AccessToken != "" {
		req.Header.Set("X-Line-Access", c.AccessToken)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	resp, err := doLINERequest(c.obsHTTPClient(), req)
	if err != nil {
		return nil, fmt.Errorf("OBS download request failed: %w", err)
	}
	body, readErr := readResponseBody(resp, maxAlbumPreviewBytes)
	switch resp.StatusCode {
	case http.StatusOK:
		if errors.Is(readErr, ErrResponseTooLarge) {
			return nil, ErrOBSSizeLimit
		}
		if readErr != nil {
			return nil, fmt.Errorf("failed to read OBS response body: %w", readErr)
		}
		return body, nil
	case http.StatusAccepted:
		return nil, ErrOBSEncodingIncomplete
	case http.StatusNotFound:
		return nil, ErrOBSObjectNotFound
	default:
		// Preserve status classification (including 401/403 recovery) without
		// exposing raw OBS error bodies or misclassifying >4 KiB error pages.
		return nil, &ResponseError{Status: resp.StatusCode}
	}
}

func validateAlbumPreviewInputs(oid, chatID, albumID string) error {
	if oid == "" || len(oid) > 256 || !utf8.ValidString(oid) ||
		oid == "." || strings.Contains(oid, "..") || strings.ContainsAny(oid, "/\\") ||
		strings.ContainsFunc(oid, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) {
		return errors.New("invalid album preview OID")
	}
	if chatID == "" || len(chatID) > 256 || !isHeaderSafeToken(chatID) {
		return errors.New("invalid album preview chat ID")
	}
	if albumID != "" && (len(albumID) > 256 || !isHeaderSafeToken(albumID)) {
		return errors.New("invalid album preview album ID")
	}
	return nil
}

func isHeaderSafeToken(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 0x21 || r > 0x7E {
			return false
		}
	}
	return true
}

func (c *Client) downloadOBSWithServiceAndSIDOptions(ctx context.Context, w io.Writer, service, sid, oid, messageID string, opts OBSDownloadOptions) error {
	if service == "" || sid == "" || oid == "" {
		return errors.New("OBS service, SID, and OID are required")
	}

	// URL structure: https://obs.line-apps.com/r/{service}/{SID}/{OID}
	obsURL := fmt.Sprintf(
		"%s/r/%s/%s/%s",
		OBSBaseURL,
		url.PathEscape(service),
		url.PathEscape(sid),
		url.PathEscape(oid),
	)
	objectInfoURL := obsURL
	if opts.TID != "" {
		obsURL += "/" + url.PathEscape(opts.TID)
	}
	if opts.OBSPop != "" {
		query := "?p=" + url.QueryEscape(opts.OBSPop)
		objectInfoURL += query
		obsURL += query
	}

	obsToken, err := c.AcquireEncryptedAccessTokenContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to acquire encrypted access token: %w", err)
	}

	// Chrome preflights object_info.obs before downloading media. This is
	// important because a missing object and an object that is still encoding
	// require different client behavior.
	for attempt := 0; attempt <= obsMaxRetries; attempt++ {
		err = c.checkOBSObjectReady(ctx, objectInfoURL, obsToken, messageID)
		if err == nil {
			// Only HTTP status errors are retried here, and those write nothing.
			err = c.downloadOBSObject(ctx, w, obsURL, obsToken, messageID, opts.MaxBytes)
			if err != nil && opts.TID == "original" && isOBSHTTPStatus(err, http.StatusNotFound) {
				err = c.downloadOBSObject(ctx, w, objectInfoURL, obsToken, messageID, opts.MaxBytes)
			}
			if err == nil {
				return nil
			}
		}
		if !errors.Is(err, ErrOBSEncodingIncomplete) {
			return err
		}
		if attempt >= obsMaxRetries {
			return fmt.Errorf("%w after %d retries", ErrOBSEncodingIncomplete, obsMaxRetries)
		}
		if err = waitForOBSRetry(ctx); err != nil {
			return err
		}
	}

	return fmt.Errorf("%w after %d retries", ErrOBSEncodingIncomplete, obsMaxRetries)
}

type obsObjectInfo struct {
	Status       string `json:"status"`
	EncodeStatus string `json:"encodeStatus"`
}

func (c *Client) checkOBSObjectReady(ctx context.Context, obsURL, obsToken, messageID string) error {
	parsedURL, err := url.Parse(obsURL)
	if err != nil {
		return fmt.Errorf("failed to parse OBS object URL: %w", err)
	}
	parsedURL.Path = strings.TrimSuffix(parsedURL.Path, "/") + "/object_info.obs"

	req, err := c.newOBSDownloadRequest(ctx, parsedURL.String(), obsToken, messageID)
	if err != nil {
		return fmt.Errorf("failed to create OBS object info request: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	resp, err := doLINERequest(c.obsHTTPClient(), req)
	if err != nil {
		return fmt.Errorf("OBS object info request failed: %w", err)
	}
	body, readErr := readResponseBody(resp, maxOBSMetadataBytes)
	if readErr != nil {
		return fmt.Errorf("failed to read OBS object info response: %w", readErr)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("OBS object info failed (%d): %s", resp.StatusCode, string(body))
	}

	var info obsObjectInfo
	if err = json.Unmarshal(body, &info); err != nil {
		return fmt.Errorf("%w: invalid response: %v", ErrOBSObjectValidation, err)
	}
	switch info.Status {
	case "notexist":
		return ErrOBSObjectNotFound
	case "exist":
		if info.EncodeStatus == "ing" {
			return ErrOBSEncodingIncomplete
		}
		return nil
	default:
		return fmt.Errorf("%w: unexpected status %q", ErrOBSObjectValidation, info.Status)
	}
}

type obsHTTPStatusError struct {
	status int
	body   string
}

func (e *obsHTTPStatusError) Error() string {
	return fmt.Sprintf("OBS download failed (%d): %s", e.status, e.body)
}

func isOBSHTTPStatus(err error, status int) bool {
	var statusErr *obsHTTPStatusError
	return errors.As(err, &statusErr) && statusErr.status == status
}

func (c *Client) downloadOBSObject(ctx context.Context, w io.Writer, obsURL, obsToken, messageID string, maxBytes int64) error {
	req, err := c.newOBSDownloadRequest(ctx, obsURL, obsToken, messageID)
	if err != nil {
		return fmt.Errorf("failed to create OBS download request: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	resp, err := doLINERequest(c.obsHTTPClient(), req)
	if err != nil {
		return fmt.Errorf("OBS download request failed: %w", err)
	}
	switch resp.StatusCode {
	case http.StatusOK:
		if maxBytes == 0 {
			maxBytes = maxMediaResponseBytes
		}
		if err := copyMediaBody(w, resp, maxBytes); err != nil {
			return fmt.Errorf("failed to read OBS response body: %w", err)
		}
		return nil
	case http.StatusAccepted:
		_, _ = readResponseBody(resp, maxOBSMetadataBytes)
		return ErrOBSEncodingIncomplete
	default:
		body, _ := readResponseBody(resp, maxOBSMetadataBytes)
		return &obsHTTPStatusError{status: resp.StatusCode, body: string(body)}
	}
}

func (c *Client) newOBSDownloadRequest(ctx context.Context, requestURL, obsToken, messageID string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}
	c.setClientIdentity(req, lineApplicationHeader)
	if obsToken != "" {
		req.Header.Set("x-line-access", obsToken)
	}
	if messageID != "" {
		req.Header.Set("x-talk-meta", c.constructTalkMeta(messageID))
	}
	return req, nil
}

func waitForOBSRetry(ctx context.Context) error {
	if obsRetryDelay <= 0 {
		return nil
	}
	timer := time.NewTimer(obsRetryDelay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// this builds x-talk-meta
// base64(json({"message": base64(thrift_message)}))
func (c *Client) constructTalkMeta(messageID string) string {
	// [field_type][field_id_16bit][string_length_32bit][string_bytes]...[stop_byte]
	var buf bytes.Buffer

	// Field 4 (id) - STRING type (0x0B)
	buf.WriteByte(0x0B)                                          // TType.STRING
	binary.Write(&buf, binary.BigEndian, uint16(4))              // field ID = 4
	binary.Write(&buf, binary.BigEndian, uint32(len(messageID))) // string length
	buf.WriteString(messageID)                                   // message ID

	// required to send a valid struct
	buf.WriteByte(0x0F)                              // TType.LIST
	binary.Write(&buf, binary.BigEndian, uint16(27)) // field ID = 27
	buf.WriteByte(0x0C)                              // element type = STRUCT
	binary.Write(&buf, binary.BigEndian, uint32(0))  // list size = 0

	buf.WriteByte(0x00)

	thriftB64 := base64.StdEncoding.EncodeToString(buf.Bytes())

	metaJSON := map[string]string{"message": thriftB64}
	metaBytes, _ := json.Marshal(metaJSON)

	return base64.StdEncoding.EncodeToString(metaBytes)
}

func (c *Client) GetPageInfo(url string) (*PageInfoResult, error) {
	if c.legy() {
		return nil, errors.New("GetPageInfo is not available over LEGY")
	}
	apiURL := "https://legy-jp.line-apps.com/sc/api/v2/pageinfo/get"
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("url", url)
	q.Add("caller", "LINE_CHROME")
	req.URL.RawQuery = q.Encode()

	req.Header.Set("User-Agent", UserAgent)
	if c.AccessToken != "" {
		req.Header.Set("x-line-access", c.AccessToken)
		req.Header.Set("Cookie", fmt.Sprintf("lct=%s", c.AccessToken))
	}

	resp, err := doLINERequest(c.HTTPClient, req)
	if err != nil {
		return nil, err
	}

	body, err := readResponseBody(resp, maxRPCResponseBytes)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("pageinfo request failed: %d", resp.StatusCode)
	}

	var wrapper PageInfoResponse
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, err
	}

	if wrapper.Code != 0 {
		return nil, fmt.Errorf("pageinfo API error: %s", wrapper.Message)
	}

	return &wrapper.Result, nil
}
