package messaging

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/kongesque/line-cli/internal/session"
	"github.com/kongesque/line-cli/pkg/e2ee"
	"github.com/kongesque/line-cli/pkg/line"
	"github.com/kongesque/line-cli/pkg/ltsm"
)

// testAccount is a synthetic LEGY account with real Letter Sealing keys.
type testAccount struct {
	*e2ee.Manager
	mid, pub string
	rawKeyID int
	exported map[string]string
}

func newTestAccount(t *testing.T, mid string, rawKeyID int) testAccount {
	t.Helper()
	private, public, err := ltsm.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	key := binary.BigEndian.AppendUint32([]byte("LKEY"), 1)
	key = binary.BigEndian.AppendUint32(key, uint32(rawKeyID))
	key = append(append(key, private...), public...)
	account := testAccount{Manager: e2ee.NewGoManager(), mid: mid, pub: base64.StdEncoding.EncodeToString(public), rawKeyID: rawKeyID,
		exported: map[string]string{fmt.Sprint(rawKeyID): base64.StdEncoding.EncodeToString(key)}}
	account.SetOwnMID(mid)
	if err := account.LoadMyKeyFromExportedMap(account.exported); err != nil {
		t.Fatal(err)
	}
	return account
}

// memberKeyAPI serves each member's own key, as LINE does, and group key 33
// created by creator for self.
type memberKeyAPI struct {
	*fakeAPI
	members map[string]testAccount
	fetched []string
}

func (a *memberKeyAPI) GetE2EEPublicKeyContext(_ context.Context, mid string, _ int, id int) (*line.E2EEPublicKey, error) {
	a.fetched = append(a.fetched, mid)
	member, ok := a.members[mid]
	if !ok || member.rawKeyID != id {
		return nil, fmt.Errorf("no key %d for %s", id, mid)
	}
	return &line.E2EEPublicKey{KeyID: json.Number(fmt.Sprint(id)), PublicKey: member.pub}, nil
}

func TestGroupHistoryDecryptsMembersSharingKeyIDs(t *testing.T) {
	const chat = "c-group"
	for _, tc := range []struct {
		name       string
		aKey, bKey int
		creatorB   bool
	}{
		{"members share an ID", 5001, 5001, false},
		{"second member created the group key", 5001, 5001, true},
		{"member ID equals our own", 5001, 2002, false},
		{"creator ID equals our own", 5001, 2002, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			self, a, b := newTestAccount(t, "u-self", 2002), newTestAccount(t, "u-a", tc.aKey), newTestAccount(t, "u-b", tc.bKey)
			creator := a
			if tc.creatorB {
				creator = b
			}
			groupKey, err := creator.GenerateGroupKey()
			if err != nil {
				t.Fatal(err)
			}
			share := func(member testAccount) *line.E2EEGroupSharedKey {
				wrapped, err := creator.WrapGroupKeyForMember(member.pub, groupKey)
				if err != nil {
					t.Fatal(err)
				}
				return &line.E2EEGroupSharedKey{GroupKeyID: 33, Creator: creator.mid, CreatorKeyID: creator.rawKeyID, ReceiverKeyID: member.rawKeyID, EncryptedSharedKey: wrapped, SpecVersion: 2}
			}
			say := func(member testAccount, text string) *line.Message {
				chunks, err := member.EncryptGroupMessageVersion(chat, member.mid, 2, text)
				if err != nil {
					t.Fatal(err)
				}
				return &line.Message{ID: "1", From: member.mid, To: chat, ToType: 2, Chunks: chunks, ContentMetadata: map[string]string{"e2eeVersion": "2"}}
			}
			for _, member := range []testAccount{a, b} {
				member.RegisterMemberPublicKey(creator.mid, creator.rawKeyID, creator.pub)
				if _, err := member.UnwrapGroupSharedKey(chat, share(member)); err != nil {
					t.Fatal(err)
				}
			}

			_, f, _, store := setup(t, false)
			store.state.ExportedKeys = self.exported
			api := &memberKeyAPI{fakeAPI: f, members: map[string]testAccount{"u-a": a, "u-b": b}}
			f.group = share(self)
			f.history = []*line.Message{say(a, "from A"), say(b, "from B"), say(a, "A again"), say(b, "B again")}
			m := session.NewManager(store)
			m.NewClient = func(string) session.API { return api }
			c, err := newClient(m, nil)
			if err != nil {
				t.Fatal(err)
			}
			messages, err := c.History(chat, 20)
			if err != nil {
				t.Fatal(err)
			}
			for i, want := range []string{"from A", "from B", "A again", "B again"} {
				if messages[i].Status != "decrypted" || messages[i].Text != want {
					t.Fatalf("message %d = %q (%s %s), want %q", i, messages[i].Text, messages[i].Status, messages[i].Error, want)
				}
			}
			slices.Sort(api.fetched)
			if !slices.Equal(api.fetched, []string{"u-a", "u-b"}) {
				t.Fatalf("fetched keys for %v, want each member once", api.fetched)
			}

			// Sends still use our own key, and stay encrypted.
			result, err := c.Send(chat, "from me")
			if err != nil || !result.Encrypted || f.sent.Text != "" || f.registrations != 0 {
				t.Fatalf("group send = %+v, %v", result, err)
			}
			a.RegisterMemberPublicKey("u-self", 2002, self.pub)
			sent := *f.sent
			if payload, _, err := a.DecryptGroupMessage(&sent, chat); err != nil || payload != `{"text":"from me"}` {
				t.Fatalf("member could not read our message: %q %v", payload, err)
			}
		})
	}
}
