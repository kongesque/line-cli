package line

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const obsTokenBuffer = 30 * time.Second

const defaultChannelTokenLifetime = 5 * time.Minute

// LoginV2 performs the loginV2 RPC call to authenticate a user
func (c *Client) LoginV2(email, password, certificate, secret string) ([]byte, error) {
	return c.LoginV2WithType(2, email, password, certificate, secret)
}

func (c *Client) LoginV2WithType(loginType int, email, password, certificate, secret string) ([]byte, error) {
	if c.legy() {
		return c.callRPC("AuthService", "loginV2", c.legyLoginRequest(loginType, email, password, certificate, "", secret))
	}
	req := LoginRequest{
		Type:             loginType,
		IdentityProvider: 1,
		Identifier:       email,
		Password:         password,
		KeepLoggedIn:     false,
		AccessLocation:   "",
		SystemName:       "Chrome",
		ModelName:        "",
		Certificate:      certificate,
		Verifier:         "",
		Secret:           secret, // PIN for Secret for type 2
		E2EEVersion:      1,
	}
	return c.callRPC("AuthService", "loginV2", req)
}

// LoginV2WithVerifier finalizes login using the verifier (post-E2EE confirm flow)
func (c *Client) LoginV2WithVerifier(verifier string) (*LoginResult, error) {
	var req any = LoginRequest{
		Type:             1,
		IdentityProvider: 1,
		Identifier:       "",
		Password:         "",
		KeepLoggedIn:     false,
		AccessLocation:   "",
		SystemName:       "Chrome",
		ModelName:        "",
		Certificate:      "",
		Verifier:         verifier,
		Secret:           "",
		E2EEVersion:      1,
	}
	if c.legy() {
		req = c.legyLoginRequest(1, "", "", "", verifier, "")
	}

	respBytes, err := c.callRPC("AuthService", "loginV2", req)
	if err != nil {
		return nil, err
	}

	var wrapper struct {
		Code    int         `json:"code"`
		Message string      `json:"message"`
		Data    LoginResult `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse loginV2 (verifier) response: %w", err)
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("loginV2 with verifier failed: %s", wrapper.Message)
	}

	// Prefer the V3 token if present, otherwise fall back to legacy authToken
	if wrapper.Data.TokenV3IssueResult != nil && wrapper.Data.TokenV3IssueResult.AccessToken != "" {
		wrapper.Data.AuthToken = wrapper.Data.TokenV3IssueResult.AccessToken
		c.AccessToken = wrapper.Data.TokenV3IssueResult.AccessToken
	} else if wrapper.Data.AuthToken != "" {
		c.AccessToken = wrapper.Data.AuthToken
	}

	return &wrapper.Data, nil
}

// LogoutContext revokes the current session on LINE's servers: AuthService/logoutV2
// on the gateway, AuthService/logoutZ on LEGY.
func (c *Client) LogoutContext(ctx context.Context) error {
	// LINE did not revoke a live LEGY session with logoutV2 (2026-12-07).
	// linejs signs LEGY sessions out with logoutZ alone, and beeper/line uses
	// it when logoutV2 fails. Each transport sends exactly one call.
	var resp []byte
	var err error
	if c.legy() {
		resp, err = c.callRPCContext(ctx, "AuthService", "logoutZ")
	} else {
		resp, err = c.callRPCContext(ctx, "AuthService", "logoutV2")
	}
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

// GetProfile fetches the user's profile information
func (c *Client) GetProfile() (*Profile, error) {
	return c.GetProfileContext(context.Background())
}

func (c *Client) GetProfileContext(ctx context.Context) (*Profile, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getProfile", 2)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int     `json:"code"`
		Message string  `json:"message"`
		Data    Profile `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("getProfile failed: %s", wrapper.Message)
	}
	return &wrapper.Data, nil
}

// GetEncryptedIdentityV3 fetches wrapped nonce and KDF params used to derive storage key.
func (c *Client) GetEncryptedIdentityV3() (*EncryptedIdentityV3, error) {
	return c.GetEncryptedIdentityV3Context(context.Background())
}

func (c *Client) GetEncryptedIdentityV3Context(ctx context.Context) (*EncryptedIdentityV3, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getEncryptedIdentityV3")
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int                 `json:"code"`
		Message string              `json:"message"`
		Data    EncryptedIdentityV3 `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid encrypted identity response")
	}
	if wrapper.Code != 0 {
		return nil, errors.New("encrypted identity request failed")
	}
	return &wrapper.Data, nil
}

func (c *Client) GetE2EEGroupSharedKey(chatMid string, groupKeyID int) (*E2EEGroupSharedKey, error) {
	return c.GetE2EEGroupSharedKeyContext(context.Background(), chatMid, groupKeyID)
}

func (c *Client) GetE2EEGroupSharedKeyContext(ctx context.Context, chatMid string, groupKeyID int) (*E2EEGroupSharedKey, error) {
	// args: [1, chatMid, groupKeyID]
	resp, err := c.callRPCContext(ctx, "TalkService", "getE2EEGroupSharedKey", 1, chatMid, groupKeyID)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    *int            `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing getE2EEGroupSharedKey response code")
	}
	if *wrapper.Code != 0 {
		return nil, parseE2EEGroupKeyError("getE2EEGroupSharedKey", wrapper.Message, wrapper.Data)
	}
	var data E2EEGroupSharedKey
	if err := json.Unmarshal(wrapper.Data, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) GetLastE2EEGroupSharedKey(chatMid string) (*E2EEGroupSharedKey, error) {
	return c.GetLastE2EEGroupSharedKeyContext(context.Background(), chatMid)
}

func (c *Client) GetLastE2EEGroupSharedKeyContext(ctx context.Context, chatMid string) (*E2EEGroupSharedKey, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getLastE2EEGroupSharedKey", 1, chatMid)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    *int            `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing getLastE2EEGroupSharedKey response code")
	}
	if *wrapper.Code != 0 {
		return nil, parseE2EEGroupKeyError("getLastE2EEGroupSharedKey", wrapper.Message, wrapper.Data)
	}
	var data E2EEGroupSharedKey
	if err := json.Unmarshal(wrapper.Data, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// NegotiateE2EEPublicKey fetches (or renews) the public key of the person you're talking to (E2EE).
func (c *Client) NegotiateE2EEPublicKey(mid string) (*E2EEPublicKey, error) {
	return c.NegotiateE2EEPublicKeyContext(context.Background(), mid)
}

func (c *Client) NegotiateE2EEPublicKeyContext(ctx context.Context, mid string) (*E2EEPublicKey, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "negotiateE2EEPublicKey", mid)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    *int            `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing negotiateE2EEPublicKey response code")
	}
	if *wrapper.Code != 0 {
		return nil, responseError(200, resp)
	}
	return parseE2EEPublicKey(wrapper.Data)
}

func parseE2EEPublicKey(rawData []byte) (*E2EEPublicKey, error) {
	var data map[string]any
	if err := json.Unmarshal(rawData, &data); err != nil {
		return nil, err
	}
	if version, ok := data["specVersion"].(float64); ok && version == -1 {
		return nil, fmt.Errorf("%w: %w", ErrNoUsableE2EEPublicKey, ErrE2EEDisabled)
	}
	if allowed, ok := data["allowedTypes"].([]any); ok && len(allowed) == 0 {
		return nil, fmt.Errorf("%w: %w", ErrNoUsableE2EEPublicKey, ErrE2EEDisabled)
	}

	var findString func(any) string
	findString = func(v any) string {
		switch t := v.(type) {
		case string:
			return t
		case map[string]any:
			for _, val := range t {
				if s := findString(val); s != "" {
					return s
				}
			}
		case []any:
			for _, val := range t {
				if s := findString(val); s != "" {
					return s
				}
			}
		}
		return ""
	}

	var findInt64 func(any) int64
	findInt64 = func(v any) int64 {
		switch t := v.(type) {
		case json.Number:
			if n, err := t.Int64(); err == nil {
				return n
			}
		case float64:
			return int64(t)
		case int64:
			return t
		case int:
			return int64(t)
		case string:
			if t == "" {
				return 0
			}
			if n, err := strconv.ParseInt(t, 10, 64); err == nil {
				return n
			}
		case map[string]any:
			for _, val := range t {
				if n := findInt64(val); n != 0 {
					return n
				}
			}
		case []any:
			for _, val := range t {
				if n := findInt64(val); n != 0 {
					return n
				}
			}
		}
		return 0
	}

	var findBool func(any) bool
	findBool = func(v any) bool {
		switch t := v.(type) {
		case bool:
			return t
		case string:
			b, err := strconv.ParseBool(t)
			return err == nil && b
		case map[string]any:
			for _, val := range t {
				if b := findBool(val); b {
					return true
				}
			}
		case []any:
			for _, val := range t {
				if b := findBool(val); b {
					return true
				}
			}
		}
		return false
	}

	pub := ""
	keyID := int64(0)
	if pk, ok := data["publicKey"].(map[string]any); ok {
		// Try keyData as a direct string first (most common LINE response shape).
		switch kd := pk["keyData"].(type) {
		case string:
			pub = kd
		case map[string]any:
			// Nested object — check known field names deterministically before
			// falling back to the non-deterministic recursive findString.
			for _, name := range []string{"keyData", "publicKey", "key", "data", "value"} {
				if s, ok := kd[name].(string); ok && s != "" {
					pub = s
					break
				}
			}
			if pub == "" {
				pub = findString(kd)
			}
		default:
			// keyData is absent or an unexpected type; findString on the whole pk object.
			pub = findString(pk)
		}
		if keyID == 0 {
			keyID = findInt64(pk["keyId"])
		}
	}
	if pub == "" {
		if kd, ok := data["keyData"].(string); ok {
			pub = kd
		} else {
			pub = findString(data["publicKey"])
		}
	}
	if keyID == 0 {
		keyID = findInt64(data["keyId"])
	}
	if keyID == 0 {
		keyID = findInt64(data)
	}
	if pub == "" || keyID == 0 {
		return nil, fmt.Errorf("%w: missing fields (pub=%t keyID=%d raw=%s)", ErrNoUsableE2EEPublicKey, pub != "", keyID, string(rawData))
	}

	// Reject obviously invalid public keys that the recursive search may pick up.
	if _, err := base64.StdEncoding.DecodeString(pub); err != nil {
		if _, err2 := base64.URLEncoding.DecodeString(pub); err2 != nil {
			return nil, fmt.Errorf("%w: public key is not valid base64: %v", ErrNoUsableE2EEPublicKey, err)
		}
	}

	return &E2EEPublicKey{
		KeyID:        json.Number(strconv.FormatInt(keyID, 10)),
		PublicKey:    pub,
		E2EEVersion:  int(findInt64(data["e2eeVersion"])),
		Expired:      findBool(data["expired"]),
		CreatedTime:  json.Number(strconv.FormatInt(findInt64(data["createdTime"]), 10)),
		RenewalCount: int(findInt64(data["renewalCount"])),
		SpecVersion:  int(findInt64(data["specVersion"])),
	}, nil
}

func (c *Client) GetE2EEPublicKey(mid string, keyVersion, keyID int) (*E2EEPublicKey, error) {
	return c.GetE2EEPublicKeyContext(context.Background(), mid, keyVersion, keyID)
}

func (c *Client) GetE2EEPublicKeyContext(ctx context.Context, mid string, keyVersion, keyID int) (*E2EEPublicKey, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getE2EEPublicKey", mid, keyVersion, keyID)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    *int            `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing getE2EEPublicKey response code")
	}
	if *wrapper.Code != 0 {
		return nil, responseError(200, resp)
	}

	return parseE2EEPublicKey(wrapper.Data)
}

func (c *Client) SendMessage(reqSeq int64, msg *Message) (*Message, error) {
	return c.SendMessageContext(context.Background(), reqSeq, msg)
}

func (c *Client) SendMessageContext(ctx context.Context, reqSeq int64, msg *Message) (*Message, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "sendMessage", reqSeq, msg)
	if err != nil {
		return nil, err
	}
	if err := mutationResponse(resp); err != nil {
		return nil, err
	}

	var wrapper struct {
		Data *Message `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, requestFailure("message_decode", err)
	}
	if wrapper.Data == nil || wrapper.Data.ID == "" {
		return nil, ErrMissingMessageReceipt
	}
	return wrapper.Data, nil
}

// UpdateSettingsAttributes2Context updates the selected account settings. The
// request shape matches LINE Chrome: [reqSeq, attribute IDs, settings].
func (c *Client) UpdateSettingsAttributes2Context(ctx context.Context, reqSeq int64, attributes []int, settings Settings) error {
	resp, err := c.callRPCContext(ctx, "TalkService", "updateSettingsAttributes2", reqSeq, attributes, settings)
	if err != nil {
		return err
	}
	var wrapper struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return fmt.Errorf("failed to parse updateSettingsAttributes2 response: %w", err)
	}
	if wrapper.Code != 0 {
		// Preserve the response data because TalkException details contain the
		// error code used by caller-level auth recovery.
		return fmt.Errorf("updateSettingsAttributes2 failed: code %d message %s data %s", wrapper.Code, wrapper.Message, string(wrapper.Data))
	}
	return nil
}

func (c *Client) React(reqSeq int64, messageID string, reactionType ReactionType) error {
	return c.ReactContext(context.Background(), reqSeq, messageID, reactionType)
}

func (c *Client) ReactContext(ctx context.Context, reqSeq int64, messageID string, reactionType ReactionType) error {
	req := ReactRequest{
		ReqSeq:       int(reqSeq),
		MessageID:    messageID,
		ReactionType: reactionType,
	}
	resp, err := c.callRPCContext(ctx, "TalkService", "react", req)
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

func (c *Client) CancelReaction(reqSeq int64, messageID string) error {
	return c.CancelReactionContext(context.Background(), reqSeq, messageID)
}

func (c *Client) CancelReactionContext(ctx context.Context, reqSeq int64, messageID string) error {
	req := CancelReactionRequest{
		ReqSeq:    int(reqSeq),
		MessageID: messageID,
	}
	resp, err := c.callRPCContext(ctx, "TalkService", "cancelReaction", req)
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

// SendChatChecked marks a chat read up to messageID. Callers pass a persisted
// request sequence; see docs/protocol/endpoints/read-receipts.md.
func (c *Client) SendChatChecked(reqSeq int64, chatMid, messageID string) error {
	return c.SendChatCheckedContext(context.Background(), reqSeq, chatMid, messageID)
}

// SendChatCheckedContext sends Chrome's four positional arguments: request
// sequence, chat MID, newest read message ID, and a literal 0. The void
// response must carry an explicit success code.
func (c *Client) SendChatCheckedContext(ctx context.Context, reqSeq int64, chatMid, messageID string) error {
	resp, err := c.callRPCContext(ctx, "TalkService", "sendChatChecked", reqSeq, chatMid, messageID, 0)
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

// GetContactsV2 fetches contact details for a list of MIDs.
func (c *Client) GetContactsV2(mids []string) (*ContactsResponse, error) {
	return c.GetContactsV2Context(context.Background(), mids)
}

func (c *Client) GetContactsV2Context(ctx context.Context, mids []string) (*ContactsResponse, error) {
	req := GetContactsV2Request{TargetUserMids: mids}
	resp, err := c.callRPCContext(ctx, "TalkService", "getContactsV2", req, 2)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Contacts map[string]*struct {
				Contact json.RawMessage `json:"contact"`
			} `json:"contacts"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		// Decoder errors can include private map keys from the response.
		return nil, errors.New("getContactsV2 returned an invalid contacts response")
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("getContactsV2 failed: %s", wrapper.Message)
	}
	if wrapper.Data.Contacts == nil {
		return nil, errors.New("getContactsV2 returned no contacts map")
	}
	result := &ContactsResponse{Contacts: make(map[string]ContactWrapper, len(wrapper.Data.Contacts))}
	for mid, entry := range wrapper.Data.Contacts {
		// LINE can return a missing or explicit null profile for a chat whose
		// contact is unavailable. Treat either like an omitted map entry, not an
		// empty profile. A null wrapper is still a malformed response.
		if entry == nil {
			return nil, errors.New("getContactsV2 returned a null contact wrapper")
		}
		if len(entry.Contact) == 0 || string(entry.Contact) == "null" {
			continue
		}
		var contact Contact
		if err := json.Unmarshal(entry.Contact, &contact); err != nil {
			return nil, errors.New("getContactsV2 returned an invalid contact profile")
		}
		result.Contacts[mid] = ContactWrapper{Contact: contact}
	}
	return result, nil
}

// GetBuddyProfile fetches the profile of a LINE official/business account (buddy).
func (c *Client) GetBuddyProfile(mid string) (*BuddyProfile, error) {
	return c.GetBuddyProfileContext(context.Background(), mid)
}

func (c *Client) GetBuddyProfileContext(ctx context.Context, mid string) (*BuddyProfile, error) {
	resp, err := c.callRPCContext(ctx, "BuddyService", "getBuddyProfile", mid)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid getBuddyProfile response")
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing getBuddyProfile response code")
	}
	if *wrapper.Code != 0 {
		return nil, responseError(200, resp)
	}
	trimmed := strings.TrimSpace(string(wrapper.Data))
	if trimmed == "" || trimmed == "null" {
		return nil, ErrBuddyNotFound
	}
	var profile BuddyProfile
	if err := json.Unmarshal(wrapper.Data, &profile); err != nil {
		return nil, errors.New("invalid getBuddyProfile profile data")
	}
	return &profile, nil
}

// GetSticonOwnershipByMid fetches sticon ownership entries for a user.
// Tries multiple method name variants since the exact LINE API endpoint may vary.
func (c *Client) GetSticonOwnershipByMid(mid string) ([]SticonOwnership, error) {
	attempts := []struct {
		client  func(service, method string, args ...any) ([]byte, error)
		service string
		method  string
		args    []any
	}{
		{c.callRPC, "TalkService", "getSticonOwnershipByMid", []any{1, mid}},
		{c.callRPC, "TalkService", "getSticonOwnershipByMid", []any{mid}},
		{c.callShopRPC, "ShopService", "getSticonOwnershipByMid", []any{mid}},
		{c.callShopRPC, "ShopService", "getOwnedProductSummaries", []any{mid}},
	}

	for _, a := range attempts {
		resp, err := a.client(a.service, a.method, a.args...)
		if err != nil {
			continue
		}
		var wrapper struct {
			Code    int             `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(resp, &wrapper); err != nil {
			continue
		}
		if wrapper.Code != 0 {
			continue
		}

		var ownerships []SticonOwnership
		if err := json.Unmarshal(wrapper.Data, &ownerships); err != nil {
			var wrapped struct {
				Ownerships []SticonOwnership `json:"ownerships"`
			}
			if err2 := json.Unmarshal(wrapper.Data, &wrapped); err2 != nil {
				continue
			}
			ownerships = wrapped.Ownerships
		}
		if len(ownerships) > 0 {
			return ownerships, nil
		}
	}

	return nil, fmt.Errorf("getSticonOwnershipByMid: all method variants failed for mid=%s", mid)
}

// OwnedProductSummary represents a product owned by the user.
type OwnedProductSummary struct {
	ProductID string `json:"productId"`
	Type      int    `json:"type"`
}

// GetOwnedProductSummaries fetches owned product summaries for a user.
func (c *Client) GetOwnedProductSummaries(mid string) ([]OwnedProductSummary, error) {
	resp, err := c.callShopRPC("ShopService", "getOwnedProductSummaries", mid)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse getOwnedProductSummaries response: %w", err)
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("getOwnedProductSummaries failed: %s", wrapper.Message)
	}
	var products []OwnedProductSummary
	if err := json.Unmarshal(wrapper.Data, &products); err != nil {
		return nil, fmt.Errorf("failed to unmarshal product summaries: %w", err)
	}
	return products, nil
}

func (c *Client) GetAllChatMids(withMemberChats, withInvitedChats bool) (*GetAllChatMidsResponse, error) {
	return c.GetAllChatMidsContext(context.Background(), withMemberChats, withInvitedChats)
}

// GetAllChatMidsContext lists joined and/or invited group MIDs. It requires an
// explicit success code and a data object; an omitted list is empty. Errors
// never include the server message. See docs/protocol/endpoints/chat-invitations.md.
func (c *Client) GetAllChatMidsContext(ctx context.Context, withMemberChats, withInvitedChats bool) (*GetAllChatMidsResponse, error) {
	req := GetAllChatMidsRequest{
		WithMemberChats:  withMemberChats,
		WithInvitedChats: withInvitedChats,
	}
	resp, err := c.callRPCContext(ctx, "TalkService", "getAllChatMids", req, 2)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code *int                    `json:"code"`
		Data *GetAllChatMidsResponse `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid getAllChatMids response")
	}
	if wrapper.Code == nil || *wrapper.Code != 0 {
		return nil, errors.New("getAllChatMids failed")
	}
	if wrapper.Data == nil {
		return nil, errors.New("missing getAllChatMids response")
	}
	return wrapper.Data, nil
}

func (c *Client) GetChats(mids []string, withMembers, withInvitees bool) (*GetChatsResponse, error) {
	return c.GetChatsContext(context.Background(), mids, withMembers, withInvitees)
}

func (c *Client) GetChatsContext(ctx context.Context, mids []string, withMembers, withInvitees bool) (*GetChatsResponse, error) {
	req := GetChatsRequest{
		ChatMids:     mids,
		WithMembers:  withMembers,
		WithInvitees: withInvitees,
	}
	resp, err := c.callRPCContext(ctx, "TalkService", "getChats", req, 2)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    *int              `json:"code"`
		Message string            `json:"message"`
		Data    *GetChatsResponse `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid getChats response")
	}
	if wrapper.Code == nil || *wrapper.Code != 0 {
		return nil, errors.New("getChats failed")
	}
	if wrapper.Data == nil || wrapper.Data.Chats == nil {
		return nil, errors.New("missing getChats response")
	}
	return wrapper.Data, nil
}

// GetRoomsV2 fetches metadata and member lists for legacy multi-person rooms (r...).
func (c *Client) GetRoomsV2(mids []string) ([]Room, error) {
	return c.GetRoomsV2Context(context.Background(), mids)
}

func (c *Client) GetRoomsV2Context(ctx context.Context, mids []string) ([]Room, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getRoomsV2", mids)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid getRoomsV2 response")
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing getRoomsV2 response code")
	}
	if *wrapper.Code != 0 {
		return nil, responseError(200, resp)
	}
	var rooms []Room
	if err := json.Unmarshal(wrapper.Data, &rooms); err != nil {
		return nil, errors.New("invalid getRoomsV2 response")
	}
	if rooms == nil {
		return nil, errors.New("missing getRoomsV2 response")
	}
	return rooms, nil
}

func (c *Client) GetLastOpRevision() (int64, error) {
	return c.GetLastOpRevisionContext(context.Background())
}

func (c *Client) GetLastOpRevisionContext(ctx context.Context) (int64, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getLastOpRevision")
	if err != nil {
		return 0, err
	}
	var wrapper struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    string `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return 0, err
	}
	if wrapper.Code != 0 {
		return 0, fmt.Errorf("getLastOpRevision failed: %s", wrapper.Message)
	}
	if wrapper.Data == "" {
		return 0, fmt.Errorf("getLastOpRevision returned empty data")
	}
	rev, err := strconv.ParseInt(wrapper.Data, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("getLastOpRevision invalid data: %w", err)
	}
	return rev, nil
}

// this token is used to encrypt images, videos, and files uploaded to LINE's OBS storage
func (c *Client) AcquireEncryptedAccessToken() (string, error) {
	return c.AcquireEncryptedAccessTokenContext(context.Background())
}

func (c *Client) AcquireEncryptedAccessTokenContext(ctx context.Context) (string, error) {
	c.obsTokenMu.Lock()
	if c.obsTokenCache != "" && time.Now().Before(c.obsTokenExpiry) {
		cached := c.obsTokenCache
		c.obsTokenMu.Unlock()
		return cached, nil
	}
	c.obsTokenMu.Unlock()

	// 2 = FeatureType::OBS_Authorization.
	resp, err := c.callRPCContext(ctx, "TalkService", "acquireEncryptedAccessToken", 2)
	if err != nil {
		return "", err
	}

	var wrapper struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    string `json:"data"` // Format: "expirySeconds\x1eToken"
	}

	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return "", fmt.Errorf("failed to decode acquireEncryptedAccessToken response: %w", err)
	}

	if wrapper.Code != 0 {
		return "", fmt.Errorf("acquireEncryptedAccessToken API error: %s", wrapper.Message)
	}

	parts := strings.Split(wrapper.Data, "\x1e")
	if len(parts) < 2 {
		return "", fmt.Errorf("invalid encrypted token format: missing separator")
	}

	token := parts[1]
	if expirySec, err := strconv.Atoi(parts[0]); err == nil && expirySec > 0 {
		c.obsTokenMu.Lock()
		c.obsTokenCache = token
		c.obsTokenExpiry = time.Now().Add(time.Duration(expirySec)*time.Second - obsTokenBuffer)
		c.obsTokenMu.Unlock()
	}

	return token, nil
}

// AcquireChannelAccessToken returns a cached token for an official LINE
// channel, issuing one through ChannelService when necessary.
func (c *Client) AcquireChannelAccessToken(channelID string) (string, error) {
	return c.AcquireChannelAccessTokenContext(context.Background(), channelID)
}

// AcquireChannelAccessTokenContext returns a cached token for an official LINE
// channel, releasing channelTokenMu during the network call so canceled
// concurrent callers never stall behind an in-flight RPC.
func (c *Client) AcquireChannelAccessTokenContext(ctx context.Context, channelID string) (string, error) {
	if channelID == "" {
		return "", fmt.Errorf("channel ID is required")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	c.channelTokenMu.Lock()
	if cached, ok := c.channelTokenCache[channelID]; ok &&
		cached.token != "" &&
		time.Now().Before(cached.expiresAt) {
		c.channelTokenMu.Unlock()
		return cached.token, nil
	}
	c.channelTokenMu.Unlock()

	resp, err := c.callRPCContext(ctx, "ChannelService", "issueChannelToken", channelID)
	if err != nil {
		return "", err
	}
	var wrapper struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			ChannelAccessToken string          `json:"channelAccessToken"`
			Expiration         json.RawMessage `json:"expiration"`
		} `json:"data"`
	}
	if err = json.Unmarshal(resp, &wrapper); err != nil {
		return "", fmt.Errorf("failed to decode issueChannelToken response: %w", err)
	}
	if wrapper.Code != 0 {
		return "", fmt.Errorf("issueChannelToken API error: %s", wrapper.Message)
	}
	if wrapper.Data.ChannelAccessToken == "" {
		return "", fmt.Errorf("issueChannelToken returned an empty token")
	}

	expiresAt := parseChannelTokenExpiration(wrapper.Data.Expiration, time.Now())
	c.channelTokenMu.Lock()
	if c.channelTokenCache == nil {
		c.channelTokenCache = make(map[string]cachedChannelAccessToken)
	}
	c.channelTokenCache[channelID] = cachedChannelAccessToken{
		token:     wrapper.Data.ChannelAccessToken,
		expiresAt: expiresAt,
	}
	c.channelTokenMu.Unlock()
	return wrapper.Data.ChannelAccessToken, nil
}

func parseChannelTokenExpiration(raw json.RawMessage, now time.Time) time.Time {
	fallback := now.Add(defaultChannelTokenLifetime)
	if len(raw) == 0 || string(raw) == "null" {
		return fallback
	}

	var numericValue int64
	if err := json.Unmarshal(raw, &numericValue); err != nil {
		var stringValue string
		if err = json.Unmarshal(raw, &stringValue); err != nil {
			return fallback
		}
		if parsedTime, parseErr := time.Parse(time.RFC3339, stringValue); parseErr == nil {
			return parsedTime.Add(-obsTokenBuffer)
		}
		numericValue, err = strconv.ParseInt(stringValue, 10, 64)
		if err != nil {
			return fallback
		}
	}

	var expiresAt time.Time
	switch {
	case numericValue > 100_000_000_000:
		expiresAt = time.UnixMilli(numericValue)
	case numericValue > 1_000_000_000:
		expiresAt = time.Unix(numericValue, 0)
	case numericValue > 0:
		expiresAt = now.Add(time.Duration(numericValue) * time.Second)
	default:
		return fallback
	}
	if expiresAt.Before(now.Add(obsTokenBuffer)) {
		return fallback
	}
	return expiresAt.Add(-obsTokenBuffer)
}

func (c *Client) GetMessageBoxes(options MessageBoxesOptions) (*MessageBoxesResponse, error) {
	return c.GetMessageBoxesContext(context.Background(), options)
}

func (c *Client) GetMessageBoxesContext(ctx context.Context, options MessageBoxesOptions) (*MessageBoxesResponse, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getMessageBoxes", options, 2)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int                  `json:"code"`
		Message string               `json:"message"`
		Data    MessageBoxesResponse `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("getMessageBoxes failed: %s", wrapper.Message)
	}
	return &wrapper.Data, nil
}

func (c *Client) GetRecentMessagesV2(chatMid string, limit int) ([]*Message, error) {
	return c.GetRecentMessagesV2Context(context.Background(), chatMid, limit)
}

func (c *Client) GetRecentMessagesV2Context(ctx context.Context, chatMid string, limit int) ([]*Message, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getRecentMessagesV2", chatMid, limit)
	if err != nil {
		return nil, err
	}
	return decodeHistoryResponse(resp, limit)
}

func (c *Client) UnsendMessage(reqSeq int64, messageID string) error {
	return c.UnsendMessageContext(context.Background(), reqSeq, messageID)
}

func (c *Client) UnsendMessageContext(ctx context.Context, reqSeq int64, messageID string) error {
	resp, err := c.callRPCContext(ctx, "TalkService", "unsendMessage", reqSeq, messageID)
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

func (c *Client) SendChatRemoved(reqSeq int64, chatMid, lastReadMessageId string, lastReadMessageTime int64) error {
	_, err := c.callRPC("TalkService", "sendChatRemoved", reqSeq, chatMid, lastReadMessageId, lastReadMessageTime)
	return err
}

// CreateChat creates a new LINE group chat with the given members and name.
// The returned Chat will have a ChatMid starting with "c" (group) or "r" (room).
func (c *Client) CreateChat(mids []string, name string, chatType int) (*Chat, error) {
	req := CreateChatRequest{
		ReqSeq:         int(time.Now().UnixMilli() % 1_000_000_000),
		Type:           chatType,
		Name:           name,
		TargetUserMids: mids,
	}
	resp, err := c.callRPC("TalkService", "createChat", req)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int                 `json:"code"`
		Message string              `json:"message"`
		Data    CreateChatResponse2 `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse createChat response: %w", err)
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("createChat failed: %s", wrapper.Message)
	}
	return &wrapper.Data.Chat, nil
}

// GetLastE2EEPublicKeys fetches the latest E2EE public keys for all members of a chat.
// Returns a map of member MID → {keyId, keyData}.
func (c *Client) GetLastE2EEPublicKeys(chatMid string) (map[string]E2EEPeerPublicKey, error) {
	return c.GetLastE2EEPublicKeysContext(context.Background(), chatMid)
}

func (c *Client) GetLastE2EEPublicKeysContext(ctx context.Context, chatMid string) (map[string]E2EEPeerPublicKey, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getLastE2EEPublicKeys", chatMid)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    *int            `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid getLastE2EEPublicKeys response")
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing getLastE2EEPublicKeys response code")
	}
	if *wrapper.Code != 0 {
		return nil, responseError(200, resp)
	}
	var keys map[string]E2EEPeerPublicKey
	if err := json.Unmarshal(wrapper.Data, &keys); err != nil {
		return nil, errors.New("invalid getLastE2EEPublicKeys response")
	}
	if keys == nil {
		return nil, errors.New("missing getLastE2EEPublicKeys response")
	}
	return keys, nil
}

// RegisterE2EEGroupKey registers a shared E2EE group key with the server.
// This must be called after creating a group so that members can decrypt group messages.
// The LINE API expects 5 positional arguments: keyVersion, chatMid, members, keyIds, encryptedSharedKeys.
func (c *Client) RegisterE2EEGroupKey(keyVersion int, chatMid string, members []string, keyIds []int, encryptedSharedKeys []string) error {
	return c.RegisterE2EEGroupKeyContext(context.Background(), keyVersion, chatMid, members, keyIds, encryptedSharedKeys)
}

func (c *Client) RegisterE2EEGroupKeyContext(ctx context.Context, keyVersion int, chatMid string, members []string, keyIds []int, encryptedSharedKeys []string) error {
	resp, err := c.callRPCContext(ctx, "TalkService", "registerE2EEGroupKey", keyVersion, chatMid, members, keyIds, encryptedSharedKeys)
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

// InviteIntoChat invites users into an existing LINE group chat.
func (c *Client) InviteIntoChat(chatMid string, mids []string) error {
	_, err := c.callRPC("TalkService", "inviteIntoChat", 1, chatMid, mids)
	return err
}

// ChatInvitationRequest is the single struct argument taken by acceptChatInvitation and
// rejectChatInvitation. The Chrome extension calls them as `mutate([{reqSeq, chatMid}])`, i.e. a
// single request struct (unlike inviteIntoRoom, which uses positional scalar args).
type ChatInvitationRequest struct {
	ReqSeq  int64  `json:"reqSeq"`
	ChatMid string `json:"chatMid"`
}

// AcceptChatInvitation accepts a pending invitation into a LINE group chat (the account
// joins the chat).
func (c *Client) AcceptChatInvitation(reqSeq int64, chatMid string) error {
	return c.AcceptChatInvitationContext(context.Background(), reqSeq, chatMid)
}

// AcceptChatInvitationContext joins a group with a persisted request sequence.
// It never registers or fetches group keys; the void response needs code 0.
func (c *Client) AcceptChatInvitationContext(ctx context.Context, reqSeq int64, chatMid string) error {
	resp, err := c.callRPCContext(ctx, "TalkService", "acceptChatInvitation", ChatInvitationRequest{ReqSeq: reqSeq, ChatMid: chatMid})
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

// RejectChatInvitation declines a pending invitation into a LINE group chat.
func (c *Client) RejectChatInvitation(reqSeq int64, chatMid string) error {
	return c.RejectChatInvitationContext(context.Background(), reqSeq, chatMid)
}

// RejectChatInvitationContext declines a group invitation with a persisted
// request sequence; the void response needs code 0.
func (c *Client) RejectChatInvitationContext(ctx context.Context, reqSeq int64, chatMid string) error {
	resp, err := c.callRPCContext(ctx, "TalkService", "rejectChatInvitation", ChatInvitationRequest{ReqSeq: reqSeq, ChatMid: chatMid})
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

// FindContactByUserid looks up a LINE user by their user ID (not MID).
func (c *Client) FindContactByUserid(userid string) (*Contact, error) {
	return c.FindContactByUseridContext(context.Background(), userid)
}

func (c *Client) FindContactByUseridContext(ctx context.Context, userid string) (*Contact, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "findContactByUserid", userid)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid findContactByUserid response")
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing findContactByUserid response code")
	}
	if *wrapper.Code != 0 {
		return nil, responseError(200, resp)
	}
	if len(wrapper.Data) == 0 || string(wrapper.Data) == "null" {
		return nil, ErrContactNotFound
	}
	var contact Contact
	if err := json.Unmarshal(wrapper.Data, &contact); err != nil {
		return nil, errors.New("invalid findContactByUserid response")
	}
	if contact.Mid == "" {
		return nil, ErrContactNotFound
	}
	return &contact, nil
}

// FindContactByPhone looks up a LINE user by phone number formatted as
// "+<countryCode> <nationalNumber>" via TalkService/findContactsByPhone.
func (c *Client) FindContactByPhone(phone string) (*Contact, error) {
	return c.FindContactByPhoneContext(context.Background(), phone)
}

func (c *Client) FindContactByPhoneContext(ctx context.Context, phone string) (*Contact, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "findContactsByPhone", []string{phone})
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid findContactsByPhone response")
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing findContactsByPhone response code")
	}
	if *wrapper.Code != 0 {
		return nil, responseError(200, resp)
	}
	if len(wrapper.Data) == 0 || string(wrapper.Data) == "null" {
		return nil, ErrContactNotFound
	}
	var contacts map[string]Contact
	if err := json.Unmarshal(wrapper.Data, &contacts); err != nil {
		return nil, errors.New("invalid findContactsByPhone response")
	}
	if exact, ok := contacts[phone]; ok && exact.Mid != "" {
		return &exact, nil
	}
	var keys []string
	for k := range contacts {
		keys = append(keys, k)
	}
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	for _, k := range keys {
		contact := contacts[k]
		if contact.Mid != "" {
			return &contact, nil
		}
	}
	return nil, ErrContactNotFound
}

// GetAllContactIds returns the MIDs of all contacts.
func (c *Client) GetAllContactIds() ([]string, error) {
	return c.GetAllContactIdsContext(context.Background())
}

func (c *Client) GetAllContactIdsContext(ctx context.Context) ([]string, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getAllContactIds")
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int      `json:"code"`
		Message string   `json:"message"`
		Data    []string `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse getAllContactIds response: %w", err)
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("getAllContactIds failed: %s", wrapper.Message)
	}
	return wrapper.Data, nil
}

// GetBlockedContactIds returns the MIDs of all contacts blocked by the user.
func (c *Client) GetBlockedContactIds() ([]string, error) {
	return c.GetBlockedContactIdsContext(context.Background())
}

func (c *Client) GetBlockedContactIdsContext(ctx context.Context) ([]string, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getBlockedContactIds")
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    int      `json:"code"`
		Message string   `json:"message"`
		Data    []string `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse getBlockedContactIds response: %w", err)
	}
	if wrapper.Code != 0 {
		return nil, fmt.Errorf("getBlockedContactIds failed: %s", wrapper.Message)
	}
	return wrapper.Data, nil
}

// GetBlockedRecommendationIds returns the MIDs of blocked recommended contacts.
func (c *Client) GetBlockedRecommendationIds() ([]string, error) {
	return c.GetBlockedRecommendationIdsContext(context.Background())
}

func (c *Client) GetBlockedRecommendationIdsContext(ctx context.Context) ([]string, error) {
	resp, err := c.callRPCContext(ctx, "TalkService", "getBlockedRecommendationIds")
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, errors.New("invalid getBlockedRecommendationIds response")
	}
	if wrapper.Code == nil {
		return nil, errors.New("missing getBlockedRecommendationIds response code")
	}
	if *wrapper.Code != 0 {
		return nil, responseError(200, resp)
	}
	if len(wrapper.Data) == 0 || string(wrapper.Data) == "null" {
		return []string{}, nil
	}
	var ids []string
	if err := json.Unmarshal(wrapper.Data, &ids); err != nil {
		return nil, errors.New("invalid getBlockedRecommendationIds response")
	}
	return ids, nil
}

// SetContactBlocked blocks or unblocks a contact on LINE.
func (c *Client) SetContactBlocked(reqSeq int64, mid string, blocked bool) error {
	return c.SetContactBlockedContext(context.Background(), reqSeq, mid, blocked)
}

func (c *Client) SetContactBlockedContext(ctx context.Context, reqSeq int64, mid string, blocked bool) error {
	var (
		resp []byte
		err  error
	)
	if blocked {
		resp, err = c.callRPCContext(ctx, "TalkService", "blockContact", reqSeq, mid)
	} else {
		resp, err = c.callRPCContext(ctx, "TalkService", "unblockContact", reqSeq, mid, "")
	}
	if err != nil {
		return err
	}
	return mutationResponse(resp)
}

// DetermineMediaMessageFlow asks the server which upload path to use for media
// in a given chat. Flow value 2 = E2EE encrypted upload, 1 = plain upload.
func (c *Client) DetermineMediaMessageFlow(chatMid string) (*MediaMessageFlowResponse, error) {
	return c.DetermineMediaMessageFlowContext(context.Background(), chatMid)
}

func (c *Client) DetermineMediaMessageFlowContext(ctx context.Context, chatMid string) (*MediaMessageFlowResponse, error) {
	req := map[string]string{"chatMid": chatMid}
	resp, err := c.callRPCContext(ctx, "TalkService", "determineMediaMessageFlow", req)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Code    *int                      `json:"code"`
		Message string                    `json:"message"`
		Data    *MediaMessageFlowResponse `json:"data"`
	}
	if err := json.Unmarshal(resp, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to parse determineMediaMessageFlow response: %w", err)
	}
	if wrapper.Code == nil || *wrapper.Code != 0 {
		return nil, errors.New("determineMediaMessageFlow returned no success")
	}
	if wrapper.Data == nil || len(wrapper.Data.FlowMap) == 0 {
		return nil, errors.New("media flow response has no capabilities")
	}
	return wrapper.Data, nil
}
