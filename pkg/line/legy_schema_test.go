package line

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// Gateway methods line-cli defines but does not serve over LEGY. They are
// unused by the CLI; calling them over LEGY fails before sending.
var legyUnsupported = map[string]bool{
	"TalkService/createChat":                true,
	"TalkService/inviteIntoChat":            true,
	"TalkService/sendChatRemoved":           true,
	"TalkService/updateSettingsAttributes2": true,
	"TalkService/getEncryptedIdentityV3":    true, // LINE for Chrome key storage only.
	"BuddyService/getBuddyProfile":          true, // Reported unavailable; callers fall back.
	"ShopService/getOwnedProductSummaries":  true,
}

func TestLEGYSchemaCoversGatewayCalls(t *testing.T) {
	schema, err := loadLEGYSchema()
	if err != nil {
		t.Fatal(err)
	}
	call := regexp.MustCompile(`call(?:Shop)?RPC\w*\((?:ctx, )?"(\w+)", "(\w+)"`)
	files, _ := filepath.Glob("*.go")
	seen := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range call.FindAllStringSubmatch(string(src), -1) {
			key := m[1] + "/" + m[2]
			seen++
			if _, ok := schema.methods[key]; !ok && !legyUnsupported[key] {
				t.Errorf("%s calls %s, which the LEGY schema does not define", name, key)
			}
		}
	}
	if seen < 30 {
		t.Fatalf("found only %d gateway calls; the pattern is stale", seen)
	}
}

// Schema structs decoded into line-cli types must use those types' JSON names.
func TestLEGYSchemaNamesMatchStructs(t *testing.T) {
	schema, err := loadLEGYSchema()
	if err != nil {
		t.Fatal(err)
	}
	for name, typ := range map[string]any{
		"Profile": Profile{}, "Message": Message{}, "Location": MessageLocation{}, "Reaction": MessageReaction{},
		"ReactionType": ReactionType{}, "PaidReactionType": PaidReactionType{}, "E2EEGroupSharedKey": E2EEGroupSharedKey{},
		"Contact": Contact{}, "ContactEntry": ContactWrapper{}, "GetContactsV2Request": GetContactsV2Request{},
		"GetContactsV2Response": ContactsResponse{}, "GroupExtra": GroupExtra{}, "ChatExtra": ChatExtra{}, "Chat": Chat{},
		"GetChatsRequest": GetChatsRequest{}, "GetChatsResponse": GetChatsResponse{}, "GetAllChatMidsRequest": GetAllChatMidsRequest{},
		"GetAllChatMidsResponse": GetAllChatMidsResponse{}, "Room": Room{}, "MessageBoxListRequest": MessageBoxesOptions{},
		"MessageIDWrapper": MessageIDWrapper{}, "MessageBox": MessageBox{}, "MessageBoxList": MessageBoxesResponse{},
		"ReactRequest": ReactRequest{}, "CancelReactionRequest": CancelReactionRequest{}, "ChatInvitationRequest": ChatInvitationRequest{},
		"DetermineMediaMessageFlowResponse": MediaMessageFlowResponse{}, "RSAKeyInfo": RSAKeyInfo{}, "LoginRequest": legyLoginRequest{},
		"TokenV3IssueResult": TokenV3IssueResult{}, "RefreshApiRetryPolicy": RefreshApiRetryPolicy{}, "LoginResult": LoginResult{},
		"Operation": Operation{},
	} {
		st, ok := schema.structs[name]
		if !ok {
			t.Errorf("schema has no struct %s", name)
			continue
		}
		tags := map[string]bool{}
		rt := reflect.TypeOf(typ)
		for i := range rt.NumField() {
			tag, _, _ := strings.Cut(rt.Field(i).Tag.Get("json"), ",")
			tags[tag] = true
		}
		for _, f := range st.fields {
			// Some gateway structs omit fields only the IDL has.
			if !tags[f.name] && !(name == "MessageBoxListRequest" && f.name == "maxChatId") {
				t.Errorf("schema %s.%s has no matching JSON field in %s", name, f.name, rt.Name())
			}
		}
	}
}
