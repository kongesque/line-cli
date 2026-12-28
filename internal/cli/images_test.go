package cli

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kongesque/line-cli/internal/messaging"
	"github.com/kongesque/line-cli/internal/session"
	"github.com/kongesque/line-cli/pkg/line"
)

type imageSendAPI struct {
	messageAPI
	uploads int
	kind    string
	data    []byte
	err     error
}

func (f *imageSendAPI) UploadOBSPlainContext(_ context.Context, data []byte, id, kind string) error {
	if id != "message-id" {
		panic("wrong image message id")
	}
	f.uploads++
	f.kind = kind
	f.data = append([]byte(nil), data...)
	return f.err
}
func cliImageFixture(t *testing.T) string {
	t.Helper()
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewNRGBA(image.Rect(0, 0, 8, 4))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "screenshot.png")
	if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestImageArgumentsBeforeSession(t *testing.T) {
	path := cliImageFixture(t)
	bad := filepath.Join(t.TempDir(), "bad.png")
	if err := os.WriteFile(bad, []byte("invalid image"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, options := range [][]string{
		{"--image", ""}, {"--image", "missing"}, {"--image", bad}, {"--image", t.TempDir()},
		{"--image", path, "--text", "caption"}, {"--image", path, "--stdin"}, {"--image", path, "--file", path},
		{"--image", path, "--mentions", "[]"}, {"--image", path, "--reply-to", "123"},
	} {
		t.Run(strings.Join(options, " "), func(t *testing.T) {
			a, _, _ := testApp(nil)
			a.Lock = func() (func(), error) { t.Fatal("image validation accessed session"); return nil, nil }
			if err := a.Run(append([]string{"send", "Alice"}, options...)); err == nil {
				t.Fatal("accepted invalid image options")
			}
		})
	}
}
func TestImageAndGenericFileRemainDistinct(t *testing.T) {
	path := cliImageFixture(t)
	for _, flag := range []string{"--image", "--file"} {
		a, out, diagnostics := testApp(nil)
		api := &imageSendAPI{}
		a.Manager.Store = &testStore{state: &session.State{MID: "u-self", AccessToken: "synthetic", NoE2EE: true}}
		a.Manager.NewClient = func(string) session.API { return api }
		if err := a.Run([]string{"send", "id:u-peer", flag, path, "--json"}); err != nil {
			t.Fatal(err)
		}
		var result messaging.SendResult
		if json.Unmarshal(out.Bytes(), &result) != nil || result.ID != "message-id" || result.Encrypted || result.ChatID != "u-peer" || api.uploads != 1 || diagnostics.Len() != 0 {
			t.Fatal("incorrect image/file receipt")
		}
		_, format, err := image.DecodeConfig(bytes.NewReader(api.data))
		if err != nil {
			t.Fatal(err)
		}
		if flag == "--image" {
			if api.sent.ContentType != 1 || api.kind != "image" || format != "jpeg" {
				t.Fatal("image sent as generic file")
			}
		} else if api.sent.ContentType != 14 || api.kind != "file" || format != "png" {
			t.Fatal("generic file changed")
		}
	}
}
func TestPlainImageUploadFailurePreservesJSONReceipt(t *testing.T) {
	path := cliImageFixture(t)
	a, out, diagnostics := testApp(nil)
	api := &imageSendAPI{err: errors.New("private raw body")}
	a.Manager.Store = &testStore{state: &session.State{MID: "u-self", AccessToken: "synthetic", NoE2EE: true}}
	a.Manager.NewClient = func(string) session.API { return api }
	err := a.Run([]string{"--error-format=json", "send", "id:u-peer", "--image", path, "--json"})
	if err == nil || out.Len() != 0 || api.uploads != 1 {
		t.Fatal("incorrect failed-upload result")
	}
	detail := machineDetail(t, err)
	body, marshalErr := json.Marshal(detail)
	if marshalErr != nil {
		t.Fatal(marshalErr)
	}
	if diagnostics.Len() != 0 || strings.Contains(string(body), "private raw body") || !strings.Contains(string(body), `"message_id":"message-id"`) || !strings.Contains(string(body), `"outcome":"confirmed"`) {
		t.Fatal("missing or unsafe confirmed image receipt", string(body))
	}
}

type encryptedImageAPI struct {
	imageSendAPI
	peerKey       string
	full, preview []byte
}

func (f *encryptedImageAPI) DetermineMediaMessageFlowContext(context.Context, string) (*line.MediaMessageFlowResponse, error) {
	return &line.MediaMessageFlowResponse{FlowMap: map[string]int{"1": 2}}, nil
}

func (f *encryptedImageAPI) NegotiateE2EEPublicKeyContext(context.Context, string) (*line.E2EEPublicKey, error) {
	return &line.E2EEPublicKey{KeyID: "22", PublicKey: f.peerKey, SpecVersion: 2}, nil
}

func (f *encryptedImageAPI) UploadOBSWithSIDContext(_ context.Context, data []byte, _ string) (string, error) {
	f.uploads++
	f.full = append([]byte(nil), data...)
	return "image-object", nil
}

func (f *encryptedImageAPI) UploadOBSWithOIDAndSIDContext(_ context.Context, data []byte, _, _ string) error {
	f.uploads++
	f.preview = append([]byte(nil), data...)
	return nil
}

// legyKey returns a synthetic key pair as a saved LEGY key and a public key.
func legyKey(t *testing.T, id uint32) (exported, public string) {
	t.Helper()
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	data := binary.BigEndian.AppendUint32([]byte("LKEY"), 1)
	data = binary.BigEndian.AppendUint32(data, id)
	data = append(append(data, key.Bytes()...), key.PublicKey().Bytes()...)
	return base64.StdEncoding.EncodeToString(data), base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
}

func TestEncryptedImageSend(t *testing.T) {
	path := cliImageFixture(t)
	own, _ := legyKey(t, 11)
	_, peer := legyKey(t, 22)
	for _, strict := range []bool{false, true} {
		a, out, _ := testApp(nil)
		api := &encryptedImageAPI{peerKey: peer}
		a.Manager.Store = &testStore{state: &session.State{MID: "u-self", AccessToken: "synthetic", Transport: line.TransportLEGY, ExportedKeys: map[string]string{"11": own}}}
		a.Manager.NewClient = func(string) session.API { return api }
		args := []string{"send", "id:u-peer", "--image", path, "--json"}
		if strict {
			args = append(args, "--require-e2ee")
		}
		if err := a.Run(args); err != nil {
			t.Fatal(err)
		}
		var result messaging.SendResult
		if json.Unmarshal(out.Bytes(), &result) != nil || !result.Encrypted || api.sent == nil || len(api.sent.Chunks) != 5 {
			t.Fatal("image was not sent encrypted", out.String())
		}
		if api.uploads != 2 || len(api.full) == 0 || !bytes.Equal(api.preview, api.full) {
			t.Fatal("preview ciphertext differs from the full image ciphertext")
		}
	}
}
