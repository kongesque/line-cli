package line

// LEGY email login, login polling, and token refresh. Request shapes follow
// beeper/line PR #372 (d9e01e1) and evex-dev/linejs.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	gen "github.com/kongesque/line-cli/pkg"
	"github.com/kongesque/line-cli/pkg/thrift"
)

// legyLoginRequest omits an empty certificate, verifier, and secret, as
// beeper/line does; identifier and password are always sent.
type legyLoginRequest struct {
	Type             int    `json:"type"`
	IdentityProvider int    `json:"identityProvider"`
	Identifier       string `json:"identifier"`
	Password         string `json:"password"`
	KeepLoggedIn     bool   `json:"keepLoggedIn"`
	AccessLocation   string `json:"accessLocation"`
	SystemName       string `json:"systemName"`
	Certificate      string `json:"certificate,omitempty"`
	Verifier         string `json:"verifier,omitempty"`
	Secret           string `json:"secret,omitempty"`
	E2EEVersion      int    `json:"e2eeVersion"`
	ModelName        string `json:"modelName"`
}

func (c *Client) legyLoginRequest(loginType int, identifier, password, certificate, verifier, secret string) legyLoginRequest {
	dev := c.device()
	return legyLoginRequest{
		Type: loginType, IdentityProvider: 1, Identifier: identifier, Password: password,
		KeepLoggedIn: true, SystemName: dev.Name, Certificate: certificate, Verifier: verifier,
		Secret: secret, E2EEVersion: 1, ModelName: dev.ModelName,
	}
}

// loginSecret creates the email-login key in the runtime the transport uses.
func (c *Client) loginSecret() (*gen.SecretResult, error) {
	if c.legy() {
		return gen.GetGoRunner().GenerateE2EESecret()
	}
	r, err := gen.GetRunner()
	if err != nil {
		return nil, err
	}
	return r.GenerateE2EESecret()
}

// legyLoginPoll waits for the phone to approve an email login. LEGY answers
// with the result JSON directly rather than in a gateway envelope.
func (c *Client) legyLoginPoll(verifier, path string, wait time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), wait+20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.legyBaseURL()+path, nil)
	if err != nil {
		return nil, err
	}
	c.setClientIdentity(req, "")
	req.Header.Set("x-lal", "en_US")
	req.Header.Set("x-lpv", "1")
	req.Header.Set("x-lhm", http.MethodGet)
	req.Header.Set("x-line-access", verifier)
	req.Header.Set("x-lst", fmt.Sprint(wait.Milliseconds()))
	resp, err := doLINERequest(c.loginPollHTTPClient(wait+20*time.Second), req)
	if err != nil {
		return nil, requestFailure("transport", err)
	}
	body, err := readResponseBody(resp, maxRPCResponseBytes)
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return body, nil
	case http.StatusGone, http.StatusRequestTimeout:
		return nil, ErrLoginVerificationExpired
	}
	return nil, &ResponseError{Status: resp.StatusCode}
}

func (c *Client) legyWaitForLogin(verifier string, noE2EE bool) (*LoginResult, error) {
	if noE2EE {
		body, err := c.legyLoginPoll(verifier, "/Q", 180*time.Second)
		if err != nil {
			return nil, err
		}
		var parsed struct {
			Result struct {
				Verifier  string `json:"verifier"`
				AuthPhase string `json:"authPhase"`
			} `json:"result"`
		}
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, errors.New("failed to parse login polling response")
		}
		if parsed.Result.AuthPhase != "QRCODE_VERIFIED" {
			return nil, fmt.Errorf("login polling: unexpected authPhase %q", parsed.Result.AuthPhase)
		}
		final := strings.TrimSpace(parsed.Result.Verifier)
		if final == "" {
			final = verifier
		}
		res, err := c.LoginV2WithVerifier(final)
		if err != nil {
			return nil, fmt.Errorf("non-E2EE login finalization failed: %w", err)
		}
		res.NoE2EE = true
		return res, nil
	}
	body, err := c.legyLoginPoll(verifier, "/LF1", 110*time.Second)
	if err != nil {
		return nil, err
	}
	var parsed LoginPollingResult
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, errors.New("failed to parse login polling response")
	}
	meta := parsed.Result.Metadata
	if meta.EncryptedKeyChain == "" || meta.PublicKey == "" {
		// A certificate login can finish without a keychain; the session layer
		// then requires saved keys that hold the account's current key.
		if meta.AuthToken != "" || meta.Certificate != "" {
			return &LoginResult{AuthToken: meta.AuthToken, Certificate: meta.Certificate}, nil
		}
		return c.LoginV2WithVerifier(verifier)
	}
	confirmed, err := c.legyConfirmE2EELogin(verifier, meta.PublicKey, meta.EncryptedKeyChain)
	if err != nil {
		return nil, fmt.Errorf("E2EE login confirmation failed: %w", err)
	}
	res, err := c.LoginV2WithVerifier(confirmed)
	if err != nil {
		return nil, fmt.Errorf("E2EE login finalization failed: %w", err)
	}
	res.EncryptedKeyChain = meta.EncryptedKeyChain
	res.E2EEPublicKey = meta.PublicKey
	res.E2EEVersion = meta.E2EEVersion
	res.E2EEKeyID = meta.KeyID
	return res, nil
}

// legyConfirmE2EELogin returns the verifier LINE issues for the final login.
func (c *Client) legyConfirmE2EELogin(verifier, serverPublicKeyB64, encryptedKeyChainB64 string) (string, error) {
	hash, err := gen.GetGoRunner().GenerateConfirmHash(serverPublicKeyB64, encryptedKeyChainB64)
	if err != nil {
		return "", fmt.Errorf("failed to derive confirm hash: %w", err)
	}
	resp, err := c.callLEGYRPC(context.Background(), "AuthService", "confirmE2EELogin", []any{verifier, hash})
	if err != nil {
		return "", err
	}
	var wrapper struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil || wrapper.Data == "" {
		return "", errors.New("confirmE2EELogin returned no verifier")
	}
	return wrapper.Data, nil
}

// legyRefreshAccessToken calls the LEGY token refresh service. Exceptions are
// reported as AccessTokenRefreshException envelopes.
func (c *Client) legyRefreshAccessToken(ctx context.Context, refreshToken string) (*TokenV3IssueResult, error) {
	reply, err := c.callLEGY(ctx, legyCall{
		path:   legyTokenRefreshPath,
		method: "refresh",
		fields: []thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: []thrift.Field{{ID: 1, Type: thrift.TypeString, Value: refreshToken}}}},
	}, "AccessTokenRefreshException")
	if err != nil {
		if isExceptionCode(err, "AccessTokenRefreshException", refreshExceptionRetryRequired) {
			return nil, err // RETRY_REQUIRED is not a rejection.
		}
		return nil, refreshFailure(err)
	}
	st := reply.Struct(0)
	if st == nil || st.Str(1) == "" {
		return nil, requestFailure("response_envelope", errors.New("refresh response missing access token"))
	}
	res := &TokenV3IssueResult{
		AccessToken:             st.Str(1),
		DurationUntilRefreshSec: fmt.Sprint(st.I64(2)),
		TokenIssueTimeEpochSec:  fmt.Sprint(st.I64(4)),
		RefreshToken:            st.Str(5),
	}
	res.RefreshApiRetryPolicy = legyRetryPolicy(st.Struct(3))
	return res, nil
}

// legyRetryPolicy decodes a RetryPolicy. Non-finite doubles become zero so
// the saved session stays encodable as JSON.
func legyRetryPolicy(rp thrift.Struct) *RefreshApiRetryPolicy {
	if rp == nil {
		return nil
	}
	finite := func(v any) float64 {
		f, _ := v.(float64)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0
		}
		return f
	}
	return &RefreshApiRetryPolicy{
		InitialDelayInMillis: fmt.Sprint(rp.I64(1)),
		MaxDelayInMillis:     fmt.Sprint(rp.I64(2)),
		Multiplier:           finite(rp[3]),
		JitterRate:           finite(rp[4]),
	}
}
