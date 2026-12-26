package e2ee

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"testing"

	"golang.org/x/crypto/curve25519"

	gen "github.com/kongesque/line-cli/pkg"
	"github.com/kongesque/line-cli/pkg/line"
	"github.com/kongesque/line-cli/pkg/ltsm"
	"github.com/kongesque/line-cli/pkg/thrift"
)

// goAccount logs in through a synthetic keychain and returns a pure-Go manager
// holding the account's key.
func goAccount(t *testing.T, rawKeyID int32) (m *Manager, exported map[string]string, pub string) {
	t.Helper()
	priv, public, err := ltsm.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	m, exported, err = goLogin(t, []keyChainEntry{{rawKeyID, public, priv}})
	if err != nil {
		t.Fatal(err)
	}
	return m, exported, base64.StdEncoding.EncodeToString(public)
}

type keyChainEntry struct {
	rawKeyID  int32
	pub, priv []byte
}

// goLogin unwraps a synthetic login keychain that lists entries in order.
func goLogin(t *testing.T, entries []keyChainEntry) (*Manager, map[string]string, error) {
	t.Helper()
	m := newManager(gen.NewGoRunner())
	secret, err := m.runner.(*gen.GoRunner).GenerateE2EESecret()
	if err != nil {
		t.Fatal(err)
	}
	loginPub, _ := hex.DecodeString(secret.PublicKeyHex)
	serverPriv, serverPub, err := ltsm.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	var items []any
	for _, e := range entries {
		items = append(items, []thrift.Field{
			{ID: 1, Type: thrift.TypeI32, Value: int32(1)},
			{ID: 2, Type: thrift.TypeI32, Value: e.rawKeyID},
			{ID: 4, Type: thrift.TypeString, Value: e.pub},
			{ID: 5, Type: thrift.TypeString, Value: e.priv},
		})
	}
	plain, err := thrift.WriteStruct([]thrift.Field{{ID: 1, Type: thrift.TypeList, Value: thrift.List{ElemType: thrift.TypeStruct, Items: items}}})
	if err != nil {
		t.Fatal(err)
	}
	shared, _ := curve25519.X25519(serverPriv, loginPub)
	exported, err := m.InitFromLoginKeyChain(base64.StdEncoding.EncodeToString(serverPub), base64.StdEncoding.EncodeToString(encryptKeyChain(t, shared, plain)))
	return m, exported, err
}

// LINE can list the same key more than once in a login keychain (issue #58).
func TestGoLoginKeyChainRepeatedKeys(t *testing.T) {
	entry := func(rawKeyID int32) keyChainEntry {
		priv, pub, err := ltsm.GenerateKeyPair()
		if err != nil {
			t.Fatal(err)
		}
		return keyChainEntry{rawKeyID, pub, priv}
	}
	old, current := entry(1001), entry(2002)

	t.Run("same key", func(t *testing.T) {
		for name, entries := range map[string][]keyChainEntry{
			"old repeated":     {old, old, current},
			"current repeated": {current, old, current},
		} {
			m, exported, err := goLogin(t, entries)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if len(exported) != 2 || exported["1001"] == "" || exported["2002"] == "" {
				t.Fatalf("%s: exported %d keys", name, len(exported))
			}
			if raw, pub, err := m.MyPublicKey(); err != nil || raw != 2002 || pub != base64.StdEncoding.EncodeToString(current.pub) {
				t.Fatalf("%s: my key = %d, %v", name, raw, err)
			}
		}
	})
	t.Run("one ID for two keys", func(t *testing.T) {
		_, exported, err := goLogin(t, []keyChainEntry{old, current, entry(1001)})
		var bad *gen.KeyChainError
		if !errors.As(err, &bad) || bad.Diagnostic() != "entry 3 of 3 reuses a key ID for another key" || exported != nil {
			t.Fatalf("shared key ID: %v", err)
		}
	})
	t.Run("repeat with another private key", func(t *testing.T) {
		_, exported, err := goLogin(t, []keyChainEntry{current, {2002, current.pub, old.priv}})
		var bad *gen.KeyChainError
		if !errors.As(err, &bad) || bad.Diagnostic() != "entry 2 of 2 has a private key that does not match its public key" || exported != nil {
			t.Fatalf("mismatched repeat: %v", err)
		}
	})
}

func encryptKeyChain(t *testing.T, shared, plain []byte) []byte {
	t.Helper()
	key := sha256.Sum256(append(append([]byte{}, shared...), "Key"...))
	ivHash := sha256.Sum256(append(append([]byte{}, shared...), "IV"...))
	var iv [16]byte
	for i := range iv {
		iv[i] = ivHash[i] ^ ivHash[i+16]
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		t.Fatal(err)
	}
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	for range pad {
		plain = append(plain, byte(pad))
	}
	out := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, iv[:]).CryptBlocks(out, plain)
	return out
}

func TestGoManagerLoginAndMessaging(t *testing.T) {
	const aliceMid = "u11111111111111111111111111111111"
	const bobMid = "u22222222222222222222222222222222"
	const chat = "c00000000000000000000000000000000"
	_, aliceKeys, alicePub := goAccount(t, 1001)
	bob, bobKeys, bobPub := goAccount(t, 2002)
	bob.SetOwnMID(bobMid)
	for _, k := range aliceKeys {
		if !gen.IsGoExportedKey(k) {
			t.Fatal("exported key is not in the LEGY format")
		}
	}

	// A later command reloads the saved keys.
	alice, err := NewManagerForKeys(aliceKeys)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := alice.runner.(*gen.GoRunner); !ok {
		t.Fatal("LEGY keys did not select the pure-Go runtime")
	}
	alice.SetOwnMID(aliceMid)
	if err := alice.LoadMyKeyFromExportedMap(aliceKeys); err != nil {
		t.Fatal(err)
	}
	if raw, pub, err := alice.MyPublicKey(); err != nil || raw != 1001 || pub != alicePub {
		t.Fatalf("my key = %d %q %v", raw, pub, err)
	}
	_ = bobKeys

	// 1:1 Letter Sealing V2.
	_, aliceRunnerKey, err := alice.MyKeyIDs()
	if err != nil {
		t.Fatal(err)
	}
	chunks, err := alice.EncryptMessageV2(bobMid, aliceMid, aliceRunnerKey, bobPub, 1001, 2002, 0, "synthetic")
	if err != nil {
		t.Fatal(err)
	}
	bob.RegisterPeerPublicKey(1001, alicePub)
	got, err := bob.DecryptMessageV2(&line.Message{From: aliceMid, To: bobMid, Chunks: chunks, ContentMetadata: map[string]string{"e2eeVersion": "2"}})
	if err != nil || got != `{"text":"synthetic"}` {
		t.Fatalf("decrypt = %q, %v", got, err)
	}

	// Group key distribution and a group message.
	group, err := alice.GenerateGroupKey()
	if err != nil {
		t.Fatal(err)
	}
	bob.RegisterMemberPublicKey(aliceMid, 1001, alicePub)
	share := func(m *Manager, receiverPub string, receiverKey int) {
		wrapped, err := alice.WrapGroupKeyForMember(receiverPub, group)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := m.UnwrapGroupSharedKey(chat, &line.E2EEGroupSharedKey{GroupKeyID: 7, Creator: aliceMid, CreatorKeyID: 1001, ReceiverKeyID: receiverKey, EncryptedSharedKey: wrapped}); err != nil {
			t.Fatal(err)
		}
	}
	share(alice, alicePub, 1001)
	share(bob, bobPub, 2002)
	groupChunks, err := alice.EncryptGroupMessageVersion(chat, aliceMid, 2, "group synthetic")
	if err != nil {
		t.Fatal(err)
	}
	payload, key, err := bob.DecryptGroupMessage(&line.Message{From: aliceMid, To: chat, ToType: 2, Chunks: groupChunks, ContentMetadata: map[string]string{"e2eeVersion": "2"}}, chat)
	if err != nil || key != 7 || payload != `{"text":"group synthetic"}` {
		t.Fatalf("group decrypt = %q %d %v", payload, key, err)
	}
}

func TestGoManagerRejectsChromeKeys(t *testing.T) {
	m := NewGoManager()
	err := m.LoadMyKeyFromExportedMap(map[string]string{"1001": base64.StdEncoding.EncodeToString(make([]byte, 48))})
	if !errors.Is(err, gen.ErrLegacyKeyFormat) {
		t.Fatalf("err = %v", err)
	}
}

func TestEncryptMessageRawVersionMatchesLabel(t *testing.T) {
	const aliceMid = "u11111111111111111111111111111111"
	const bobMid = "u22222222222222222222222222222222"
	alice, aliceKeys, alicePub := goAccount(t, 1001)
	bob, _, bobPub := goAccount(t, 2002)
	_ = aliceKeys
	_, aliceRunnerKey, err := alice.MyKeyIDs()
	if err != nil {
		t.Fatal(err)
	}
	bob.RegisterPeerPublicKey(1001, alicePub)
	for _, version := range []int{1, 2} {
		chunks, err := alice.EncryptMessageVersion(bobMid, aliceMid, aliceRunnerKey, bobPub, 1001, 2002, version, "synthetic")
		if err != nil {
			t.Fatal(err)
		}
		got, err := bob.DecryptMessageV2(&line.Message{From: aliceMid, To: bobMid, Chunks: chunks, ContentMetadata: map[string]string{"e2eeVersion": strconv.Itoa(version)}})
		if err != nil || got != `{"text":"synthetic"}` {
			t.Fatalf("version %d: decrypt = %q, %v", version, got, err)
		}
	}
	if _, err := alice.EncryptMessageVersion(bobMid, aliceMid, aliceRunnerKey, bobPub, 1001, 2002, 3, "synthetic"); err == nil {
		t.Fatal("version 3 encrypted")
	}
}

// failingV2Runner fails V2 encryption and fails the test if V1 is attempted.
type failingV2Runner struct {
	cryptoRunner
	t *testing.T
}

func (r failingV2Runner) ChannelEncryptV2(int, string, string, int, int, int, int, string) (string, error) {
	return "", errors.New("synthetic V2 failure")
}

func (r failingV2Runner) ChannelEncryptV1(int, string) (string, error) {
	r.t.Fatal("V2 failure fell back to V1")
	return "", nil
}

func TestEncryptMessageRawVersionNeverFallsBackToV1(t *testing.T) {
	const aliceMid = "u11111111111111111111111111111111"
	const bobMid = "u22222222222222222222222222222222"
	alice, _, _ := goAccount(t, 1001)
	_, _, bobPub := goAccount(t, 2002)
	_, aliceRunnerKey, err := alice.MyKeyIDs()
	if err != nil {
		t.Fatal(err)
	}
	alice.runner = failingV2Runner{cryptoRunner: alice.runner, t: t}
	chunks, err := alice.EncryptMessageRawVersion(bobMid, aliceMid, aliceRunnerKey, bobPub, 1001, 2002, 2, 0, []byte(`{"text":"synthetic"}`))
	if err == nil || chunks != nil {
		t.Fatalf("V2 failure = %v, %d chunks", err, len(chunks))
	}
}
