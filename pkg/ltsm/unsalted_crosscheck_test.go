package ltsm

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"testing"

	"github.com/kongesque/line-cli/pkg/thrift"
)

// The LEGY transport replaces the LTSM runtime with pure-Go key handling.
// These tests check the pure-Go keychain, group-key, and confirm-hash code
// against the LTSM runtime the Chrome extension ships.

// wasmGoChannels returns an LTSM channel and the equivalent Go channel
// between a runtime-held curve key and a Go key pair.
func wasmGoChannels(t *testing.T, rt *Runtime) (wasmChan uint32, goChan *Channel) {
	t.Helper()
	wasmKey, err := rt.Curve25519KeyGenerate()
	if err != nil {
		t.Fatal(err)
	}
	wasmPub, err := rt.Curve25519KeyGetPublicKey(wasmKey)
	if err != nil {
		t.Fatal(err)
	}
	goPriv, goPub, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	if wasmChan, err = rt.Curve25519KeyCreateChannel(wasmKey, goPub); err != nil {
		t.Fatal(err)
	}
	if goChan, err = NewChannel(goPriv, wasmPub); err != nil {
		t.Fatal(err)
	}
	return wasmChan, goChan
}

func TestConfirmHashMatchesRuntime(t *testing.T) {
	rt := newTestRuntime(t)
	wasmChan, goChan := wasmGoChannels(t, rt)
	enc := make([]byte, 96)
	_, _ = rand.Read(enc)
	want, err := rt.E2EEChannelGenerateConfirmHash(wasmChan, enc)
	if err != nil {
		t.Fatal(err)
	}
	got, err := goChan.GenerateConfirmHash(enc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("confirm hash %x, runtime %x", got, want)
	}
}

func TestGroupKeyWrapMatchesRuntime(t *testing.T) {
	rt := newTestRuntime(t)
	wasmChan, goChan := wasmGoChannels(t, rt)

	// Runtime wraps, Go unwraps.
	groupKey, err := rt.Curve25519KeyGenerate()
	if err != nil {
		t.Fatal(err)
	}
	groupPub, err := rt.Curve25519KeyGetPublicKey(groupKey)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := rt.E2EEChannelWrapGroupSharedKey(wasmChan, groupKey)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := goChan.UnwrapGroupSharedKey(wrapped)
	if err != nil {
		t.Fatal(err)
	}
	if pub, _ := PublicKeyFromPrivate(priv); !bytes.Equal(pub, groupPub) {
		t.Fatal("Go unwrapped a different group key than the runtime wrapped")
	}

	// Go wraps, runtime unwraps.
	goGroupPriv, goGroupPub, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	goWrapped, err := goChan.WrapGroupSharedKey(goGroupPriv)
	if err != nil {
		t.Fatal(err)
	}
	unwrapped, err := rt.E2EEChannelUnwrapGroupSharedKey(wasmChan, goWrapped)
	if err != nil {
		t.Fatal(err)
	}
	if pub, err := rt.Curve25519KeyGetPublicKey(unwrapped); err != nil || !bytes.Equal(pub, goGroupPub) {
		t.Fatalf("runtime unwrapped a different group key: %v", err)
	}
}

func TestKeyChainLayoutMatchesRuntime(t *testing.T) {
	rt := newTestRuntime(t)
	wasmChan, goChan := wasmGoChannels(t, rt)
	type entry struct {
		version, keyID int32
		priv, pub      []byte
	}
	var entries []entry
	var items []any
	for _, id := range []int32{1001, 1002} {
		priv, pub, err := GenerateKeyPair()
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, entry{1, id, priv, pub})
		items = append(items, []thrift.Field{
			{ID: 1, Type: thrift.TypeI32, Value: int32(1)},
			{ID: 2, Type: thrift.TypeI32, Value: id},
			{ID: 4, Type: thrift.TypeString, Value: pub},
			{ID: 5, Type: thrift.TypeString, Value: priv},
		})
	}
	plain, err := thrift.WriteStruct([]thrift.Field{{ID: 1, Type: thrift.TypeList, Value: thrift.List{ElemType: thrift.TypeStruct, Items: items}}})
	if err != nil {
		t.Fatal(err)
	}
	enc := encryptUnsaltedForTest(t, goChan, plain)

	if got, err := goChan.DecryptKeyChain(enc); err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("Go keychain round trip failed: %v", err)
	}
	kc, err := rt.E2EEChannelUnwrapKeyChain(wasmChan, enc)
	if err != nil {
		t.Fatalf("runtime rejected the Go keychain layout: %v", err)
	}
	size, err := rt.E2EEKeychainSize(kc)
	if err != nil || size != len(entries) {
		t.Fatalf("keychain size = %d, %v", size, err)
	}
	for i, want := range entries {
		key, err := rt.E2EEKeychainGet(kc, i)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := rt.E2EEKeyGetKeyId(key)
		version, _ := rt.E2EEKeyGetVersion(key)
		pub, _ := rt.E2EEKeyGetPublicKey(key)
		if id != int(want.keyID) || version != int(want.version) || !bytes.Equal(pub, want.pub) {
			t.Fatalf("entry %d: id=%d version=%d", i, id, version)
		}
	}
}

func encryptUnsaltedForTest(t *testing.T, ch *Channel, plain []byte) []byte {
	t.Helper()
	key := deriveKeyV1(ch.SharedSecret[:], nil)
	iv := deriveIVV1(ch.SharedSecret[:], nil)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		t.Fatal(err)
	}
	padded := pkcs7Pad(plain, aes.BlockSize)
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv[:]).CryptBlocks(out, padded)
	return out
}

func newTestRuntime(t *testing.T) *Runtime {
	t.Helper()
	rt, err := NewRuntime()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rt.Close)
	return rt
}
