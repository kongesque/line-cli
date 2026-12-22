package e2ee

import (
	"testing"

	"github.com/kongesque/line-cli/pkg/line"
)

const (
	memberChat = "c00000000000000000000000000000000"
	memberSelf = "u00000000000000000000000000000000"
	memberA    = "u11111111111111111111111111111111"
	memberB    = "u22222222222222222222222222222222"
)

type groupMember struct {
	*Manager
	mid, pub string
	rawKeyID int
}

func newGroupMember(t *testing.T, mid string, rawKeyID int) groupMember {
	t.Helper()
	m, _, pub := goAccount(t, int32(rawKeyID))
	m.SetOwnMID(mid)
	return groupMember{Manager: m, mid: mid, pub: pub, rawKeyID: rawKeyID}
}

// know registers other's key the way a client does after fetching it for that member.
func (g groupMember) know(others ...groupMember) {
	for _, other := range others {
		g.RegisterMemberPublicKey(other.mid, other.rawKeyID, other.pub)
	}
}

// shareGroupKey creates group key id as creator and returns the copy wrapped for
// each member.
func shareGroupKey(t *testing.T, id int, creator groupMember, members ...groupMember) map[string]*line.E2EEGroupSharedKey {
	t.Helper()
	key, err := creator.GenerateGroupKey()
	if err != nil {
		t.Fatal(err)
	}
	shared := make(map[string]*line.E2EEGroupSharedKey)
	for _, member := range members {
		wrapped, err := creator.WrapGroupKeyForMember(member.pub, key)
		if err != nil {
			t.Fatal(err)
		}
		shared[member.mid] = &line.E2EEGroupSharedKey{GroupKeyID: id, Creator: creator.mid, CreatorKeyID: creator.rawKeyID, ReceiverKeyID: member.rawKeyID, EncryptedSharedKey: wrapped}
	}
	return shared
}

func (g groupMember) unwrap(t *testing.T, shared map[string]*line.E2EEGroupSharedKey) {
	t.Helper()
	if _, err := g.UnwrapGroupSharedKey(memberChat, shared[g.mid]); err != nil {
		t.Fatal(err)
	}
}

func (g groupMember) say(t *testing.T, version int, text string) *line.Message {
	t.Helper()
	chunks, err := g.EncryptGroupMessageVersion(memberChat, g.mid, version, text)
	if err != nil {
		t.Fatal(err)
	}
	return &line.Message{From: g.mid, To: memberChat, ToType: 2, Chunks: chunks}
}

func (g groupMember) reads(t *testing.T, msg *line.Message, text string) {
	t.Helper()
	payload, _, err := g.DecryptGroupMessage(msg, memberChat)
	if err != nil || payload != `{"text":"`+text+`"}` {
		t.Fatalf("%s could not read %q from %s: payload=%q err=%v", g.mid, text, msg.From, payload, err)
	}
}

func (g groupMember) cannotRead(t *testing.T, msg *line.Message) {
	t.Helper()
	if payload, _, err := g.DecryptGroupMessage(msg, memberChat); err == nil || payload != "" {
		t.Fatalf("%s read a message it has no key for: payload=%q err=%v", g.mid, payload, err)
	}
}

func TestGroupMembersSharingKeyIDBothDecrypt(t *testing.T) {
	for _, version := range []int{1, 2} {
		self, a, b := newGroupMember(t, memberSelf, 2002), newGroupMember(t, memberA, 5001), newGroupMember(t, memberB, 5001)
		shared := shareGroupKey(t, 7, a, self, a, b)
		self.know(a)
		b.know(a)
		for _, member := range []groupMember{self, a, b} {
			member.unwrap(t, shared)
		}
		fromA, fromB := a.say(t, version, "from A"), b.say(t, version, "from B")

		self.reads(t, fromA, "from A")
		// A's cached key and channel must not stand in for B's.
		if self.HasMemberPublicKey(memberB, 5001) {
			t.Fatal("another member's key counted as cached")
		}
		self.cannotRead(t, fromB)

		self.know(b)
		self.reads(t, fromB, "from B")
		self.reads(t, a.say(t, version, "A again"), "A again")

		// Neither key may authenticate a message attributed to the other member.
		forged := *fromB
		forged.From = memberA
		self.cannotRead(t, &forged)
	}
}

func TestGroupMemberKeyIDEqualToOwnKeyID(t *testing.T) {
	self, a, b := newGroupMember(t, memberSelf, 2002), newGroupMember(t, memberA, 5001), newGroupMember(t, memberB, 2002)
	shared := shareGroupKey(t, 7, a, self, a, b)
	self.know(a)
	a.know(self, b)
	b.know(a, self)
	for _, member := range []groupMember{self, a, b} {
		member.unwrap(t, shared)
	}
	fromB := b.say(t, 2, "from B")

	if self.HasMemberPublicKey(memberB, 2002) {
		t.Fatal("own key counted as the member's key")
	}
	self.cannotRead(t, fromB)
	self.know(b)
	self.reads(t, fromB, "from B")

	// Our own keys survive the collision: outgoing messages, our own echoes, and
	// messages without a sender still use them.
	if raw, pub, err := self.MyPublicKey(); err != nil || raw != 2002 || pub != self.pub || !self.IsMyKey(2002) {
		t.Fatalf("own key changed: id=%d err=%v", raw, err)
	}
	mine := self.say(t, 2, "from me")
	self.reads(t, mine, "from me")
	a.reads(t, mine, "from me")
	b.reads(t, mine, "from me")
	if !self.HasMemberPublicKey("", 2002) || self.HasMemberPublicKey("", 5001) {
		t.Fatal("an unknown sender must resolve to our own keys only")
	}
}

func TestGroupKeyCreatedByMemberSharingKeyID(t *testing.T) {
	for _, tc := range []struct {
		name       string
		aKey, bKey int
	}{{"ID shared with another member", 5001, 5001}, {"ID equal to our own", 5001, 2002}} {
		t.Run(tc.name, func(t *testing.T) {
			self, a, b := newGroupMember(t, memberSelf, 2002), newGroupMember(t, memberA, tc.aKey), newGroupMember(t, memberB, tc.bKey)
			self.know(a)
			shared := shareGroupKey(t, 8, b, self, b)
			b.unwrap(t, shared)
			if _, err := self.UnwrapGroupSharedKey(memberChat, shared[memberSelf]); err == nil || self.HasGroupKey(memberChat, 8) {
				t.Fatalf("unwrapped with a key that is not the creator's: %v", err)
			}
			if chunks, err := self.EncryptGroupMessage(memberChat, memberSelf, "synthetic"); err == nil || chunks != nil {
				t.Fatal("encrypted without a group key")
			}
			self.know(b)
			self.unwrap(t, shared)
			self.reads(t, b.say(t, 2, "from B"), "from B")
		})
	}
}

// 1:1 chats look up keys by raw ID alone, so a direct peer can still take an ID
// that a group member or one of our own keys uses. Groups must not notice.
func TestDirectPeerKeysDoNotAffectGroups(t *testing.T) {
	self, a, other := newGroupMember(t, memberSelf, 2002), newGroupMember(t, memberA, 5001), newGroupMember(t, memberB, 9009)
	shared := shareGroupKey(t, 7, a, self, a)
	self.know(a)
	a.know(self)
	self.RegisterPeerPublicKey(5001, other.pub)
	self.RegisterPeerPublicKey(2002, other.pub)
	self.unwrap(t, shared)
	a.unwrap(t, shared)
	self.reads(t, a.say(t, 2, "from A"), "from A")
	a.reads(t, self.say(t, 2, "from me"), "from me")

	// In turn, member keys are never visible to 1:1 lookups.
	self.RegisterMemberPublicKey(memberB, 9009, other.pub)
	if self.HasPeerPublicKey(9009) {
		t.Fatal("member registration changed the 1:1 key cache")
	}
	self.RegisterMemberPublicKey("", 9009, other.pub)
	if self.HasMemberPublicKey("", 9009) {
		t.Fatal("registered a key without its member")
	}
}
