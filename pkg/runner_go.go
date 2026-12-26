package line

// GoRunner is the pure-Go Letter Sealing runtime for LEGY sessions. It holds
// raw Curve25519 keys in process memory instead of the LTSM white-box runtime
// the Chrome extension uses. Adapted from beeper/line PR #372 (pkg/runner.go
// at d9e01e1); its method set matches Runner so pkg/e2ee can use either.

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"

	"github.com/kongesque/line-cli/pkg/ltsm"
	"github.com/kongesque/line-cli/pkg/thrift"
)

// Exported LEGY keys are base64 of "LKEY" || version || raw key ID ||
// private key || public key, with big-endian 32-bit integers.
const (
	exportedKeyMagic = "LKEY"
	exportedKeySize  = 4 + 4 + 4 + 32 + 32
)

// ErrLegacyKeyFormat means saved keys came from a LINE for Chrome session.
var ErrLegacyKeyFormat = errors.New("saved Letter Sealing keys are from a LINE for Chrome session; run line login")

// KeyChainError reports why a login keychain could not be used. Its text holds
// only fixed words and counts, so it is safe to show.
type KeyChainError struct {
	Entry, Entries int // 1-based position and total; Entry is 0 for the whole keychain
	Reason         string
	cause          error
}

func (e *KeyChainError) Unwrap() error { return e.cause }

func (e *KeyChainError) Error() string { return "login keychain: " + e.Diagnostic() }

func (e *KeyChainError) Diagnostic() string {
	if e.Entry == 0 {
		return e.Reason
	}
	return fmt.Sprintf("entry %d of %d %s", e.Entry, e.Entries, e.Reason)
}

type goKey struct {
	version  int
	rawKeyID int
	privKey  []byte
	pubKey   []byte
}

type GoRunner struct {
	mu           sync.Mutex
	loginPrivKey []byte
	qrLoginOwner *GoQRLoginKey
	keys         map[int]*goKey
	channels     map[int]*ltsm.Channel
	nextID       int
}

var (
	globalGoRunner *GoRunner
	goRunnerOnce   sync.Once
)

// GetGoRunner returns the process-wide pure-Go runner.
func GetGoRunner() *GoRunner {
	goRunnerOnce.Do(func() { globalGoRunner = NewGoRunner() })
	return globalGoRunner
}

func NewGoRunner() *GoRunner {
	return &GoRunner{keys: make(map[int]*goKey), channels: make(map[int]*ltsm.Channel), nextID: 1}
}

// IsGoExportedKey reports whether an exported key uses the LEGY format.
func IsGoExportedKey(b64 string) bool {
	raw, err := base64.StdEncoding.DecodeString(b64)
	return err == nil && len(raw) == exportedKeySize && string(raw[:4]) == exportedKeyMagic
}

func encodeExportedKey(k *goKey) string {
	var buf [exportedKeySize]byte
	copy(buf[0:4], exportedKeyMagic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(k.version))
	binary.BigEndian.PutUint32(buf[8:12], uint32(k.rawKeyID))
	copy(buf[12:44], k.privKey)
	copy(buf[44:76], k.pubKey)
	return base64.StdEncoding.EncodeToString(buf[:])
}

func decodeExportedKey(b64 string) (*goKey, error) {
	if !IsGoExportedKey(b64) {
		return nil, ErrLegacyKeyFormat
	}
	raw, _ := base64.StdEncoding.DecodeString(b64)
	k := &goKey{
		version:  int(binary.BigEndian.Uint32(raw[4:8])),
		rawKeyID: int(binary.BigEndian.Uint32(raw[8:12])),
		privKey:  bytes.Clone(raw[12:44]),
		pubKey:   bytes.Clone(raw[44:76]),
	}
	derived, err := ltsm.PublicKeyFromPrivate(k.privKey)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(derived, k.pubKey) || k.rawKeyID <= 0 {
		return nil, errors.New("invalid saved Letter Sealing key")
	}
	return k, nil
}

func (r *GoRunner) putKey(k *goKey) int {
	id := r.nextID
	r.nextID++
	r.keys[id] = k
	return id
}

func (r *GoRunner) key(id int) (*goKey, error) {
	k, ok := r.keys[id]
	if !ok {
		return nil, fmt.Errorf("unknown key: %d", id)
	}
	return k, nil
}

func (r *GoRunner) channel(id int) (*ltsm.Channel, error) {
	ch, ok := r.channels[id]
	if !ok {
		return nil, fmt.Errorf("unknown channel: %d", id)
	}
	return ch, nil
}

// ResetEpoch is constant: pure-Go handles never become invalid.
func (r *GoRunner) ResetEpoch() uint64 { return 0 }

// --- login keys ---

// GoQRLoginKey reserves the runner's login key for one QR flow, like QRLoginKey.
type GoQRLoginKey struct{ runner *GoRunner }

func (r *GoRunner) BeginQRLoginKey() (*GoQRLoginKey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.qrLoginOwner != nil || r.loginPrivKey != nil {
		return nil, ErrLoginKeyBusy
	}
	k := &GoQRLoginKey{runner: r}
	r.qrLoginOwner = k
	return k, nil
}

// Generate replaces the flow's ephemeral key and returns its base64 public key.
func (k *GoQRLoginKey) Generate() (string, error) {
	if k == nil || k.runner == nil {
		return "", ErrQRLoginKeyClosed
	}
	r := k.runner
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.qrLoginOwner != k {
		return "", ErrQRLoginKeyClosed
	}
	clear(r.loginPrivKey)
	priv, pub, err := ltsm.GenerateKeyPair()
	if err != nil {
		r.loginPrivKey = nil
		return "", errors.New("could not generate QR login key")
	}
	r.loginPrivKey = priv
	return base64.StdEncoding.EncodeToString(pub), nil
}

// Close releases the key and ownership; it is idempotent.
func (k *GoQRLoginKey) Close() error {
	if k == nil || k.runner == nil {
		return nil
	}
	r := k.runner
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.qrLoginOwner == k {
		r.qrLoginOwner = nil
		clear(r.loginPrivKey)
		r.loginPrivKey = nil
	}
	return nil
}

// ClearLoginKey releases an email login key.
func (r *GoRunner) ClearLoginKey() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.qrLoginOwner != nil {
		return ErrLoginKeyBusy
	}
	clear(r.loginPrivKey)
	r.loginPrivKey = nil
	return nil
}

// GenerateE2EESecret creates the email-login key and its PIN-wrapped secret.
func (r *GoRunner) GenerateE2EESecret() (*SecretResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.qrLoginOwner != nil {
		return nil, ErrLoginKeyBusy
	}
	priv, pub, err := ltsm.GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	pin, err := generateLoginPIN()
	if err != nil {
		clear(priv)
		return nil, err
	}
	secret, err := buildLoginSecret(pin, pub)
	if err != nil {
		clear(priv)
		return nil, err
	}
	clear(r.loginPrivKey)
	r.loginPrivKey = priv
	return &SecretResult{Secret: secret, Pin: pin, PublicKeyHex: hex.EncodeToString(pub)}, nil
}

func (r *GoRunner) loginChannelLocked(serverPubB64 string) (*ltsm.Channel, error) {
	if len(r.loginPrivKey) != 32 {
		return nil, errors.New("login key not initialized")
	}
	normalized, err := normalizeServerPublicKeyB64(serverPubB64)
	if err != nil {
		return nil, err
	}
	serverPub, _ := base64.StdEncoding.DecodeString(normalized)
	return ltsm.NewChannel(r.loginPrivKey, serverPub)
}

// GenerateConfirmHash returns the base64 hash confirmE2EELogin sends.
func (r *GoRunner) GenerateConfirmHash(serverPubB64, encryptedKeyChainB64 string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, err := r.loginChannelLocked(serverPubB64)
	if err != nil {
		return "", err
	}
	enc, err := base64.StdEncoding.DecodeString(encryptedKeyChainB64)
	if err != nil {
		return "", fmt.Errorf("invalid encrypted key chain: %w", err)
	}
	hash, err := ch.GenerateConfirmHash(enc)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(hash), nil
}

// LoginUnwrapKeyChain decrypts the login keychain with the active login key.
func (r *GoRunner) LoginUnwrapKeyChain(serverPubB64, encryptedKeyChainB64 string) ([]UnwrappedKey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, err := r.loginChannelLocked(serverPubB64)
	if err != nil {
		return nil, err
	}
	enc, err := base64.StdEncoding.DecodeString(encryptedKeyChainB64)
	if err != nil {
		return nil, &KeyChainError{Reason: "is not valid base64", cause: err}
	}
	plain, err := ch.DecryptKeyChain(enc)
	if err != nil {
		return nil, &KeyChainError{Reason: "could not be decrypted", cause: err}
	}
	// Keys below are cloned out of plain before it is cleared.
	defer clear(plain)
	root, err := thrift.ReadStruct(plain)
	if err != nil {
		return nil, &KeyChainError{Reason: "could not be decoded", cause: err}
	}
	entries := root.List(1)
	if len(entries) == 0 {
		return nil, &KeyChainError{Reason: "is empty"}
	}
	seen := make(map[int][]byte, len(entries))
	keys := make([]UnwrappedKey, 0, len(entries))
	for i, item := range entries {
		bad := func(reason string) error { return &KeyChainError{Entry: i + 1, Entries: len(entries), Reason: reason} }
		st, ok := item.(thrift.Struct)
		if !ok {
			return nil, bad("is malformed")
		}
		k := &goKey{version: int(st.I32(1)), rawKeyID: int(st.I32(2)), pubKey: bytes.Clone(st.Bytes(4)), privKey: bytes.Clone(st.Bytes(5))}
		if k.rawKeyID <= 0 || len(k.privKey) != 32 || len(k.pubKey) != 32 {
			return nil, bad("is malformed")
		}
		if derived, err := ltsm.PublicKeyFromPrivate(k.privKey); err != nil || !bytes.Equal(derived, k.pubKey) {
			return nil, bad("has a private key that does not match its public key")
		}
		// LINE can list one key more than once. The pair is verified above, so an
		// equal public key means an equivalent private key: keep the first entry.
		if pub, dup := seen[k.rawKeyID]; dup {
			if !bytes.Equal(pub, k.pubKey) {
				return nil, bad("reuses a key ID for another key")
			}
			clear(k.privKey)
			continue
		}
		seen[k.rawKeyID] = k.pubKey
		keys = append(keys, UnwrappedKey{KeyID: r.putKey(k), Exported: encodeExportedKey(k), Version: k.version, RawKeyID: k.rawKeyID})
	}
	return keys, nil
}

// --- keys and channels ---

func (r *GoRunner) KeyLoad(b64Key string) (int, error) {
	k, err := decodeExportedKey(b64Key)
	if err != nil {
		return 0, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.putKey(k), nil
}

func (r *GoRunner) KeyGetID(keyID int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k, err := r.key(keyID)
	if err != nil {
		return 0, err
	}
	return k.rawKeyID, nil
}

func (r *GoRunner) KeyGetPublic(keyID int) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k, err := r.key(keyID)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(k.pubKey), nil
}

// KeyGenerate creates a fresh group key.
func (r *GoRunner) KeyGenerate() (int, error) {
	priv, pub, err := ltsm.GenerateKeyPair()
	if err != nil {
		return 0, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.putKey(&goKey{version: 1, privKey: priv, pubKey: pub}), nil
}

func (r *GoRunner) ReleaseGroupKey(keyID int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if k, ok := r.keys[keyID]; ok {
		clear(k.privKey)
		delete(r.keys, keyID)
	}
	return nil
}

func (r *GoRunner) ReleaseChannel(channelID int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ch, ok := r.channels[channelID]; ok {
		clear(ch.SharedSecret[:])
		delete(r.channels, channelID)
	}
	return nil
}

func (r *GoRunner) ChannelCreate(keyID int, peerPublicB64 string) (int, error) {
	normalized, err := NormalizePeerPublicKeyB64(peerPublicB64)
	if err != nil {
		return 0, fmt.Errorf("invalid peer public key: %w", err)
	}
	peerPub, _ := base64.StdEncoding.DecodeString(normalized)
	r.mu.Lock()
	defer r.mu.Unlock()
	k, err := r.key(keyID)
	if err != nil {
		return 0, err
	}
	ch, err := ltsm.NewChannel(k.privKey, peerPub)
	if err != nil {
		return 0, err
	}
	id := r.nextID
	r.nextID++
	r.channels[id] = ch
	return id, nil
}

func (r *GoRunner) ChannelUnwrapGroupSharedKey(channelID int, encryptedSharedKeyB64 string) (int, error) {
	enc, err := base64.StdEncoding.DecodeString(encryptedSharedKeyB64)
	if err != nil {
		return 0, fmt.Errorf("invalid encrypted shared key: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, err := r.channel(channelID)
	if err != nil {
		return 0, err
	}
	priv, err := ch.UnwrapGroupSharedKey(enc)
	if err != nil {
		return 0, err
	}
	pub, err := ltsm.PublicKeyFromPrivate(priv)
	if err != nil {
		return 0, err
	}
	return r.putKey(&goKey{version: 1, privKey: priv, pubKey: pub}), nil
}

func (r *GoRunner) ChannelWrapGroupSharedKey(channelID, keyID int) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, err := r.channel(channelID)
	if err != nil {
		return "", err
	}
	k, err := r.key(keyID)
	if err != nil {
		return "", err
	}
	wrapped, err := ch.WrapGroupSharedKey(k.privKey)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(wrapped), nil
}

func (r *GoRunner) ChannelEncryptV1(channelID int, plaintext string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, err := r.channel(channelID)
	if err != nil {
		return "", err
	}
	ct, err := ch.EncryptV1([]byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ct), nil
}

func (r *GoRunner) ChannelEncryptV2(channelID int, to, from string, senderKeyID, receiverKeyID, contentType, seq int, plaintext string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, err := r.channel(channelID)
	if err != nil {
		return "", err
	}
	ct, err := ch.EncryptV2(to, from, senderKeyID, receiverKeyID, contentType, int64(seq), []byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ct), nil
}

func (r *GoRunner) ChannelDecryptV1(channelID, senderKeyID, receiverKeyID int, ciphertext string) (string, string, error) {
	ct, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", "", fmt.Errorf("invalid ciphertext: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, err := r.channel(channelID)
	if err != nil {
		return "", "", err
	}
	pt, err := ch.DecryptV1(ct)
	if err != nil {
		return "", "", err
	}
	return string(pt), base64.StdEncoding.EncodeToString(pt), nil
}

func (r *GoRunner) ChannelDecryptV2(channelID int, to, from string, senderKeyID, receiverKeyID, contentType int, ciphertext string) (string, string, error) {
	ct, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", "", fmt.Errorf("invalid ciphertext: %w", err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, err := r.channel(channelID)
	if err != nil {
		return "", "", err
	}
	pt, err := ch.DecryptV2(to, from, senderKeyID, receiverKeyID, contentType, ct)
	if err != nil {
		return "", "", err
	}
	return string(pt), base64.StdEncoding.EncodeToString(pt), nil
}

// LEGY sessions have no Chrome key storage.
var errNoGoStorage = errors.New("LINE for Chrome key storage is not used by LEGY sessions")

func (r *GoRunner) StorageInit(string, string, string) error { return errNoGoStorage }
func (r *GoRunner) StorageDecrypt(string) (string, error)    { return "", errNoGoStorage }
func (r *GoRunner) StorageEncrypt(string) (string, error)    { return "", errNoGoStorage }
