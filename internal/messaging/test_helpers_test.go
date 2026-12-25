package messaging

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/kongesque/line-cli/internal/session"
	"github.com/kongesque/line-cli/pkg/line"
)

// Shared synthetic fixtures for package tests.
var testPublicKey = base64.StdEncoding.EncodeToString(make([]byte, 32))

type memStore struct {
	state   *session.State
	saveErr error
}

func (s *memStore) Load() (*session.State, error) {
	data, _ := json.Marshal(s.state)
	var copy session.State
	_ = json.Unmarshal(data, &copy)
	return &copy, nil
}

func (s *memStore) Save(state *session.State) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.state = state
	return nil
}

func (s *memStore) Delete() error { return nil }

type fakeAPI struct {
	session.API
	history           []*line.Message
	blocked           []string
	blockErr          error
	negotiateErr      error
	key               *line.E2EEPublicKey
	lookupIDs         []int
	lookupErr         error
	group             *line.E2EEGroupSharedKey
	groupErr          error
	groupIDs          []int
	groupPublicKeys   map[string]line.E2EEPeerPublicKey
	groupPublicKeyErr error
	chats             *line.GetChatsResponse
	rooms             []line.Room
	roomErr           error
	registrations     int
	registeredMembers []string
	registeredKeys    []int
	registeredWrapped []string
	sends             int
	sent              *line.Message
	sequence          int64
	sendErr           error
	store             *memStore
}

func (f *fakeAPI) GetRecentMessagesV2(string, int) ([]*line.Message, error) { return f.history, nil }

func (f *fakeAPI) GetBlockedContactIds() ([]string, error) { return f.blocked, f.blockErr }

func (f *fakeAPI) NegotiateE2EEPublicKey(string) (*line.E2EEPublicKey, error) {
	return f.key, f.negotiateErr
}

func (f *fakeAPI) GetE2EEPublicKey(_ string, _ int, id int) (*line.E2EEPublicKey, error) {
	f.lookupIDs = append(f.lookupIDs, id)
	return f.key, f.lookupErr
}

func (f *fakeAPI) GetLastE2EEPublicKeysContext(_ context.Context, _ string) (map[string]line.E2EEPeerPublicKey, error) {
	return f.groupPublicKeys, f.groupPublicKeyErr
}

func (f *fakeAPI) GetE2EEGroupSharedKey(_ string, id int) (*line.E2EEGroupSharedKey, error) {
	f.groupIDs = append(f.groupIDs, id)
	return f.group, f.groupErr
}

func (f *fakeAPI) GetLastE2EEGroupSharedKey(string) (*line.E2EEGroupSharedKey, error) {
	return f.group, f.groupErr
}

func (f *fakeAPI) GetChats([]string, bool, bool) (*line.GetChatsResponse, error) { return f.chats, nil }

func (f *fakeAPI) RegisterE2EEGroupKey(_ int, _ string, members []string, keys []int, wrapped []string) error {
	f.registrations++
	f.registeredMembers, f.registeredKeys, f.registeredWrapped = members, keys, wrapped
	f.groupErr = nil
	return nil
}

func (f *fakeAPI) SendMessage(seq int64, msg *line.Message) (*line.Message, error) {
	f.sends++
	f.sequence, f.sent = seq, msg
	if f.store.state.LastReqSeq != seq {
		panic("send before sequence persistence")
	}
	return &line.Message{ID: "server-id"}, f.sendErr
}

type fakeCrypto struct {
	Crypto
	payload      string
	decryptErr   error
	encryptErr   error
	unwrapErr    error
	loadErr      error
	loaded       map[string]string
	registered   []int
	unwrapped    []int
	groupKeys    map[string]bool
	releasedKeys []int
	decryptCalls int
	groupVersion int
	// directVersion is the 1:1 encryption version the last send used.
	directVersion int
}

func (f *fakeCrypto) LoadMyKeyFromExportedMap(keys map[string]string) error {
	f.loaded = keys
	return f.loadErr
}

func (f *fakeCrypto) MyKeyIDs() (int, int, error) { return 11, 111, nil }

func (f *fakeCrypto) MyPublicKey() (int, string, error) { return 11, testPublicKey, nil }

func (f *fakeCrypto) IsMyKey(id int) bool { return id == 11 || id == 10 }

func (f *fakeCrypto) SetOwnMID(string) {}

func (f *fakeCrypto) HasPeerPublicKey(int) bool { return false }

func (f *fakeCrypto) HasMemberPublicKey(mid string, id int) bool {
	return (mid == "" || mid == "u-self") && f.IsMyKey(id)
}

func (f *fakeCrypto) RegisterMemberPublicKey(string, int, string) {}

func (f *fakeCrypto) HasGroupKey(chat string, id int) bool {
	if f.groupKeys == nil {
		return false
	}
	return f.groupKeys[fmt.Sprintf("%s:%d", chat, id)]
}

func (f *fakeCrypto) RegisterPeerPublicKey(id int, _ string) { f.registered = append(f.registered, id) }

func (f *fakeCrypto) UnwrapGroupSharedKey(chat string, key *line.E2EEGroupSharedKey) (int, error) {
	if f.unwrapErr != nil {
		return 0, f.unwrapErr
	}
	f.unwrapped = append(f.unwrapped, key.GroupKeyID)
	if f.groupKeys == nil {
		f.groupKeys = make(map[string]bool)
	}
	f.groupKeys[fmt.Sprintf("%s:%d", chat, key.GroupKeyID)] = true
	return 333, nil
}

func (f *fakeCrypto) DecryptMessageV2(*line.Message) (string, error) {
	f.decryptCalls++
	return f.payload, f.decryptErr
}

func (f *fakeCrypto) DecryptGroupMessage(*line.Message, string) (string, int, error) {
	f.decryptCalls++
	return f.payload, 33, f.decryptErr
}

func (f *fakeCrypto) EncryptMessageVersion(_ string, _ string, _ int, _ string, _ int, _ int, version int, _ string) ([]string, error) {
	f.directVersion = version
	return encryptedChunks(11, 22), f.encryptErr
}

func (f *fakeCrypto) EncryptGroupMessage(string, string, string) ([]string, error) {
	return encryptedChunks(11, 33), f.encryptErr
}

func (f *fakeCrypto) EncryptGroupMessageVersion(chat, from string, version int, text string) ([]string, error) {
	f.groupVersion = version
	return f.EncryptGroupMessage(chat, from, text)
}

func (f *fakeCrypto) GenerateGroupKey() (int, error) { return 33, nil }

func (f *fakeCrypto) ReleaseGroupKey(id int) error {
	f.releasedKeys = append(f.releasedKeys, id)
	return nil
}

func (f *fakeCrypto) WrapGroupKeyForMember(string, int) (string, error) { return "wrapped", nil }

func (f *fakeCrypto) WrapRegistrationGroupKey(pubs []string) ([]string, error) {
	out := make([]string, len(pubs))
	for i := range pubs {
		out[i] = "wrapped"
	}
	return out, nil
}

func encryptedChunks(sender, receiver int) []string {
	encode := func(id int) string {
		b := make([]byte, 4)
		binary.BigEndian.PutUint32(b, uint32(id))
		return base64.StdEncoding.EncodeToString(b)
	}
	return []string{"header", "ciphertext", "tag", encode(sender), encode(receiver)}
}

func setup(t *testing.T, noE2EE bool) (*Client, *fakeAPI, *fakeCrypto, *memStore) {
	t.Helper()
	s := &memStore{state: &session.State{Version: 1, MID: "u-self", AccessToken: "secret", NoE2EE: noE2EE, ExportedKeys: map[string]string{"11": "export"}}}
	f := &fakeAPI{key: &line.E2EEPublicKey{KeyID: "22", PublicKey: testPublicKey}, store: s}
	crypto := &fakeCrypto{payload: `{"text":"decrypted hello"}`}
	m := session.NewManager(s)
	m.NewClient = func(string) session.API { return f }
	m.Now = func() time.Time { return time.UnixMilli(12345) }
	c, err := newClient(m, func() (Crypto, error) { return crypto, nil })
	if err != nil {
		t.Fatal(err)
	}
	return c, f, crypto, s
}

func (f *fakeAPI) GetRecentMessagesV2Context(_ context.Context, arg0 string, arg1 int) ([]*line.Message, error) {
	return f.GetRecentMessagesV2(arg0, arg1)
}

func (f *fakeAPI) GetBlockedContactIdsContext(_ context.Context) ([]string, error) {
	return f.GetBlockedContactIds()
}

func (f *fakeAPI) NegotiateE2EEPublicKeyContext(_ context.Context, arg0 string) (*line.E2EEPublicKey, error) {
	return f.NegotiateE2EEPublicKey(arg0)
}

func (f *fakeAPI) GetE2EEPublicKeyContext(_ context.Context, arg0 string, arg1 int, id int) (*line.E2EEPublicKey, error) {
	return f.GetE2EEPublicKey(arg0, arg1, id)
}

func (f *fakeAPI) GetE2EEGroupSharedKeyContext(_ context.Context, arg0 string, id int) (*line.E2EEGroupSharedKey, error) {
	return f.GetE2EEGroupSharedKey(arg0, id)
}

func (f *fakeAPI) GetLastE2EEGroupSharedKeyContext(_ context.Context, arg0 string) (*line.E2EEGroupSharedKey, error) {
	return f.GetLastE2EEGroupSharedKey(arg0)
}

func (f *fakeAPI) GetChatsContext(_ context.Context, arg0 []string, arg1 bool, arg2 bool) (*line.GetChatsResponse, error) {
	return f.GetChats(arg0, arg1, arg2)
}

func (f *fakeAPI) GetRoomsV2Context(_ context.Context, _ []string) ([]line.Room, error) {
	return f.rooms, f.roomErr
}

func (f *fakeAPI) RegisterE2EEGroupKeyContext(_ context.Context, arg0 int, arg1 string, members []string, keys []int, wrapped []string) error {
	return f.RegisterE2EEGroupKey(arg0, arg1, members, keys, wrapped)
}

func (f *fakeAPI) SendMessageContext(_ context.Context, seq int64, msg *line.Message) (*line.Message, error) {
	return f.SendMessage(seq, msg)
}

type fileAPI struct {
	*fakeAPI
	order                            []string
	uploaded                         []byte
	data                             []byte
	options                          line.OBSDownloadOptions
	requestSID, requestOID, talkMeta string
	uploadErr, plainErr              error
	downloadErr                      error
	downloads                        int
	albumPreviewCalls                int
	albumOID, albumChatID, albumID   string
	albumData                        []byte
	albumErr                         error
	publicCalls                      int
	publicURL                        string
	publicOptions                    line.OBSDownloadOptions
	publicData                       []byte
	publicErr                        error
}

func (f *fileAPI) UploadOBSWithSID(data []byte, sid string) (string, error) {
	f.order = append(f.order, "upload")
	f.uploaded = append([]byte(nil), data...)
	if sid != "emf" {
		panic("wrong file SID")
	}
	return "object-id", f.uploadErr
}

func (f *fileAPI) UploadOBSPlain(data []byte, oid, kind string) error {
	f.order = append(f.order, "plain_upload")
	f.uploaded = append([]byte(nil), data...)
	if oid != "server-id" || kind != "file" {
		panic("wrong post-send upload target")
	}
	return f.plainErr
}

func (f *fileAPI) SendMessage(seq int64, msg *line.Message) (*line.Message, error) {
	f.order = append(f.order, "send")
	return f.fakeAPI.SendMessage(seq, msg)
}

func (f *fileAPI) DownloadOBSTo(_ context.Context, w io.Writer, oid, message, sid string, opts line.OBSDownloadOptions) error {
	f.downloads++
	f.options = opts
	f.requestOID, f.talkMeta, f.requestSID = oid, message, sid
	return serveObject(w, f.data, opts.MaxBytes, f.downloadErr)
}

// serveObject streams like pkg/line: a limit or transfer error can follow
// partial data.
func serveObject(w io.Writer, data []byte, limit int64, failure error) error {
	if int64(len(data)) > limit {
		data, failure = data[:limit+1], line.ErrOBSSizeLimit
	}
	if _, err := w.Write(data); err != nil {
		return err
	}
	return failure
}

func (f *fileAPI) DownloadAlbumPreview(_ context.Context, oid, chatID, albumID string) ([]byte, error) {
	f.albumPreviewCalls++
	f.albumOID, f.albumChatID, f.albumID = oid, chatID, albumID
	if f.albumData != nil || f.albumErr != nil {
		return f.albumData, f.albumErr
	}
	return f.data, f.downloadErr
}

func (f *fileAPI) DownloadOBSPublicResourceTo(_ context.Context, w io.Writer, resourceURL string, opts line.OBSDownloadOptions) error {
	f.publicCalls++
	f.publicURL = resourceURL
	f.publicOptions = opts
	if f.publicData != nil || f.publicErr != nil {
		return serveObject(w, f.publicData, opts.MaxBytes, f.publicErr)
	}
	return serveObject(w, f.data, opts.MaxBytes, f.downloadErr)
}

func (f *fileAPI) UploadOBSWithSIDContext(_ context.Context, data []byte, sid string) (string, error) {
	return f.UploadOBSWithSID(data, sid)
}

func (f *fileAPI) UploadOBSPlainContext(_ context.Context, data []byte, oid, kind string) error {
	return f.UploadOBSPlain(data, oid, kind)
}

func (f *fileAPI) SendMessageContext(_ context.Context, seq int64, msg *line.Message) (*line.Message, error) {
	return f.SendMessage(seq, msg)
}

func (f *fakeAPI) GetPreviousMessagesV2Context(context.Context, string, line.MessageIDWrapper, int) ([]*line.Message, error) {
	return nil, nil
}

func (f *fakeAPI) DetermineMediaMessageFlowContext(context.Context, string) (*line.MediaMessageFlowResponse, error) {
	return &line.MediaMessageFlowResponse{FlowMap: map[string]int{"1": 2, "14": 2}}, nil
}
