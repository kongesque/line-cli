package line

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/kongesque/line-cli/pkg/ltsm"
	"github.com/kongesque/line-cli/pkg/thrift"
)

type chainKey struct {
	id        int32
	priv, pub []byte
}

func newChainKey(t *testing.T, id int32) chainKey {
	t.Helper()
	priv, pub, err := ltsm.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	return chainKey{id, priv, pub}
}

// unwrapChain encrypts keys as LINE does for a login, then unwraps them.
func unwrapChain(t *testing.T, chain ...chainKey) ([]UnwrappedKey, error) {
	t.Helper()
	var items []any
	for _, k := range chain {
		items = append(items, []thrift.Field{
			{ID: 1, Type: thrift.TypeI32, Value: int32(1)},
			{ID: 2, Type: thrift.TypeI32, Value: k.id},
			{ID: 4, Type: thrift.TypeString, Value: k.pub},
			{ID: 5, Type: thrift.TypeString, Value: k.priv},
		})
	}
	plain, err := thrift.WriteStruct([]thrift.Field{{ID: 1, Type: thrift.TypeList, Value: thrift.List{ElemType: thrift.TypeStruct, Items: items}}})
	if err != nil {
		t.Fatal(err)
	}
	login, server := newChainKey(t, 1), newChainKey(t, 2)
	ch, err := ltsm.NewChannel(server.priv, login.pub)
	if err != nil {
		t.Fatal(err)
	}
	key := sha256.Sum256(append(ch.SharedSecret[:], "Key"...))
	wide := sha256.Sum256(append(ch.SharedSecret[:], "IV"...))
	iv := make([]byte, aes.BlockSize)
	for i := range iv {
		iv[i] = wide[i] ^ wide[i+aes.BlockSize]
	}
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	for range pad {
		plain = append(plain, byte(pad))
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		t.Fatal(err)
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(plain, plain)
	r := NewGoRunner()
	r.loginPrivKey = login.priv
	return r.LoginUnwrapKeyChain(base64.StdEncoding.EncodeToString(server.pub), base64.StdEncoding.EncodeToString(plain))
}

func TestLoginKeyChainRepeatedKey(t *testing.T) {
	a, b, c := newChainKey(t, 101), newChainKey(t, 102), newChainKey(t, 103)
	// An unclamped private key is another encoding of the same key.
	again := chainKey{a.id, append([]byte(nil), a.priv...), a.pub}
	again.priv[0] |= 1
	keys, err := unwrapChain(t, a, again, b, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 3 || keys[0].RawKeyID != 101 || keys[1].RawKeyID != 102 || keys[2].RawKeyID != 103 {
		t.Fatalf("got %d keys", len(keys))
	}
}

func TestLoginKeyChainConflictingKey(t *testing.T) {
	_, err := unwrapChain(t, newChainKey(t, 101), newChainKey(t, 101))
	if err == nil || !strings.Contains(err.Error(), "reuses a key ID") {
		t.Fatalf("accepted two keys under one ID: %v", err)
	}
}
