package messaging

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kongesque/line-cli/internal/fault"
	"github.com/kongesque/line-cli/internal/session"
	"github.com/kongesque/line-cli/pkg/line"
)

func imageFixture(t *testing.T) *PreparedImage {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 8, 4))); err != nil {
		t.Fatal(err)
	}
	img, err := PrepareImage(context.Background(), Attachment{Name: "screenshot.png", Data: b.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

type imageAPI struct {
	*fakeAPI
	flow                   int
	flowErr                error
	full, preview, plain   []byte
	order                  []string
	fail, cancelAt         string
	cancel                 context.CancelFunc
	emptyOID, emptyReceipt bool
}

func (f *imageAPI) DetermineMediaMessageFlowContext(context.Context, string) (*line.MediaMessageFlowResponse, error) {
	return &line.MediaMessageFlowResponse{FlowMap: map[string]int{"1": f.flow}}, f.flowErr
}
func (f *imageAPI) step(stage string) error {
	f.order = append(f.order, stage)
	if stage == f.cancelAt {
		f.cancel()
	}
	if stage == f.fail {
		return errors.New("private server body")
	}
	return nil
}
func (f *imageAPI) UploadOBSWithSIDContext(_ context.Context, data []byte, sid string) (string, error) {
	if sid != "emi" {
		panic("wrong image SID")
	}
	f.full = append([]byte(nil), data...)
	err := f.step("attachment_upload")
	if f.emptyOID {
		return "", err
	}
	return "image-object", err
}
func (f *imageAPI) UploadOBSWithOIDAndSIDContext(_ context.Context, data []byte, oid, sid string) error {
	if oid != "image-object__ud-preview" || sid != "emi" {
		panic("wrong preview target")
	}
	f.preview = append([]byte(nil), data...)
	return f.step("preview_upload")
}
func (f *imageAPI) UploadOBSPlainContext(_ context.Context, data []byte, oid, kind string) error {
	if oid != "server-id" || kind != "image" {
		panic("wrong plaintext image target")
	}
	f.plain = append([]byte(nil), data...)
	return f.step("attachment_upload")
}
func (f *imageAPI) SendMessageContext(_ context.Context, seq int64, msg *line.Message) (*line.Message, error) {
	result, err := f.fakeAPI.SendMessage(seq, msg)
	if err != nil {
		return result, err
	}
	err = f.step("send")
	if f.emptyReceipt {
		return nil, err
	}
	return result, err
}
func imageSetup(t *testing.T, flow int) (*Client, *imageAPI, *fileCrypto, *memStore) {
	t.Helper()
	c, f, crypto, store := setup(t, false)
	f.group = &line.E2EEGroupSharedKey{GroupKeyID: 33, Creator: "u-self", CreatorKeyID: 11, ReceiverKeyID: 11, EncryptedSharedKey: "wrapped"}
	api := &imageAPI{fakeAPI: f, flow: flow}
	crypt := &fileCrypto{fakeCrypto: crypto}
	c.crypto = crypt
	c.Session.NewClient = func(string) session.API { return api }
	return c, api, crypt, store
}

func TestPlainImageSend(t *testing.T) {
	img := imageFixture(t)
	for _, chat := range []string{"u-peer", "c-group", "r-room"} {
		t.Run(chat, func(t *testing.T) {
			c, api, _, _ := imageSetup(t, 1)
			result, err := c.SendImageWithOptionsContext(context.Background(), chat, *img, "", SendOptions{AllowPlaintext: true})
			if err != nil || result.Encrypted || result.ID != "server-id" || api.sent.ContentType != 1 || !bytes.Equal(api.plain, img.file.Data) || len(api.sent.ContentMetadata) != 0 {
				t.Fatal("incorrect plaintext image flow", err)
			}
		})
	}
}

func TestEncryptedImageSend(t *testing.T) {
	img := imageFixture(t)
	for _, chat := range []string{"u-peer", "c-group", "r-room"} {
		t.Run(chat, func(t *testing.T) {
			c, api, crypt, store := imageSetup(t, 2)
			// The zero-value options require end-to-end encryption, like --require-e2ee.
			result, err := c.SendImageContext(context.Background(), chat, *img, "")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(api.order, []string{"attachment_upload", "preview_upload", "send"}) {
				t.Fatal("wrong upload order", api.order)
			}
			if !result.Encrypted || result.ID != "server-id" || result.ChatID != chat || result.RequestSequence != store.state.LastReqSeq {
				t.Fatalf("receipt = %+v", result)
			}
			// Different ciphertexts under one key would reuse the keystream.
			if !bytes.Equal(api.preview, api.full) {
				t.Fatal("preview ciphertext differs from the full image ciphertext")
			}
			var payload map[string]string
			if err := json.Unmarshal(crypt.payloadSent, &payload); err != nil {
				t.Fatal(err)
			}
			plain, err := decryptFile(api.full, payload["keyMaterial"])
			if err != nil || !bytes.Equal(plain, img.file.Data) || payload["fileName"] != "screenshot.jpg" {
				t.Fatal("upload does not decrypt to the prepared image", err)
			}
			want, _ := json.Marshal(map[string]string{
				"OID": "image-object", "SID": "emi", "FILE_SIZE": strconv.Itoa(len(img.file.Data)),
				"MEDIA_THUMB_INFO": `{"height":4,"width":8}`, "e2eeVersion": "2",
			})
			sent := api.sent
			got, _ := json.Marshal(sent.ContentMetadata)
			if !bytes.Equal(got, want) || crypt.contentType != 1 || sent.ContentType != 1 || !sent.HasContent || len(sent.Chunks) != 5 || sent.Text != "" {
				t.Fatalf("metadata = %s, want %s", got, want)
			}
			receipt, _ := json.Marshal(result)
			outer, _ := json.Marshal(sent)
			if bytes.Contains(append(receipt, outer...), []byte(payload["keyMaterial"])) {
				t.Fatal("image key left the encrypted payload")
			}
		})
	}
}

func TestEncryptedImagesUseFreshKeys(t *testing.T) {
	img := imageFixture(t)
	c, api, _, _ := imageSetup(t, 2)
	var uploads [][]byte
	for range 2 {
		if _, err := c.SendImageContext(context.Background(), "u-peer", *img, ""); err != nil {
			t.Fatal(err)
		}
		uploads = append(uploads, api.full)
	}
	if bytes.Equal(uploads[0], uploads[1]) {
		t.Fatal("two sends shared a key")
	}
}

func TestEncryptedImageNeverDowngrades(t *testing.T) {
	img := imageFixture(t)
	for _, chat := range []string{"u-peer", "c-group"} {
		for _, allow := range []bool{false, true} {
			t.Run(chat+"/allow="+strconv.FormatBool(allow), func(t *testing.T) {
				c, api, _, store := imageSetup(t, 2)
				api.negotiateErr, api.groupErr = line.ErrE2EEDisabled, line.ErrE2EEDisabled
				_, err := c.SendImageWithOptionsContext(context.Background(), chat, *img, "", SendOptions{AllowPlaintext: allow})
				var safe *fault.Error
				if !errors.As(err, &safe) || safe.Code != "encryption_required" {
					t.Fatal("expected encryption_required", err)
				}
				if len(api.order) != 0 || api.sends != 0 || api.registrations != 0 || store.state.LastReqSeq != 0 {
					t.Fatal("remote action before refusing", api.order)
				}
			})
		}
	}
}

func TestPlainImageChatHonoursRequiredEncryption(t *testing.T) {
	c, api, _, store := imageSetup(t, 1)
	_, err := c.SendImageContext(context.Background(), "u-peer", *imageFixture(t), "")
	var safe *fault.Error
	if !errors.As(err, &safe) || safe.Code != "encryption_required" || len(api.order) != 0 || store.state.LastReqSeq != 0 {
		t.Fatal("strict send reached a chat without encrypted images", err)
	}
}

func TestImageFailuresAndCancellationNeverReplay(t *testing.T) {
	img := imageFixture(t)
	for _, flow := range []int{1, 2} {
		stages := []string{"send", "attachment_upload"}
		if flow == 2 {
			stages = append(stages, "preview_upload")
		}
		for _, stage := range stages {
			for _, cancel := range []bool{false, true} {
				c, f, crypto, _ := setup(t, false)
				ctx, stop := context.WithCancel(context.Background())
				api := &imageAPI{fakeAPI: f, flow: flow, cancel: stop}
				if cancel {
					api.cancelAt = stage
				} else {
					api.fail = stage
				}
				c.crypto = &fileCrypto{fakeCrypto: crypto}
				c.Session.NewClient = func(string) session.API { return api }
				result, err := c.SendImageWithOptionsContext(ctx, "u-peer", *img, "", SendOptions{AllowPlaintext: true})
				stop()
				// Cancellation after the final confirmed stage preserves success.
				if cancel && ((flow == 1 && stage == "attachment_upload") || (flow == 2 && stage == "send")) {
					if err != nil || result == nil {
						t.Fatal("lost confirmed image receipt", err)
					}
					continue
				}
				var mutation *MutationError
				if !errors.As(err, &mutation) || strings.Contains(err.Error(), "private") {
					t.Fatalf("unsafe/missing image outcome: %v", err)
				}
				if flow == 1 && stage == "attachment_upload" || flow == 1 && cancel && stage == "send" {
					if mutation.Mutation.Outcome != fault.Confirmed || mutation.Mutation.MessageID != "server-id" {
						t.Fatal("lost created image message")
					}
				} else if stage == "send" && !cancel {
					if mutation.Mutation.Outcome != fault.Unknown {
						t.Fatal("lost unknown send outcome")
					}
				} else if f.sends != 0 {
					t.Fatal("sent after failed or cancelled upload")
				}
				seen := map[string]bool{}
				for _, step := range api.order {
					if seen[step] {
						t.Fatal("mutation replayed")
					}
					seen[step] = true
				}
			}
		}
	}
}
func TestImageCapabilitiesAndValidationFailClosed(t *testing.T) {
	img := imageFixture(t)
	// AllowPlaintext is the CLI default. It must not turn a failure into plaintext.
	for _, options := range []SendOptions{{}, {AllowPlaintext: true}} {
		for _, mode := range []string{"missing-flow", "invalid-flow", "flow-error", "missing-key", "bad-key", "incomplete-members", "reply", "already-cancelled", "missing-oid", "missing-receipt"} {
			t.Run(fmt.Sprintf("%s/allow-plaintext=%t", mode, options.AllowPlaintext), func(t *testing.T) {
				c, f, crypto, store := setup(t, false)
				api := &imageAPI{fakeAPI: f, flow: 2}
				c.crypto = &fileCrypto{fakeCrypto: crypto}
				c.Session.NewClient = func(string) session.API { return api }
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				chat, reply := "u-peer", ""
				switch mode {
				case "missing-flow":
					api.flow = 0
				case "invalid-flow":
					api.flow = 3
				case "flow-error":
					api.flowErr = errors.New("transport failure")
				case "missing-key":
					f.key = nil
				case "bad-key":
					f.key.PublicKey = "bad"
				case "incomplete-members":
					chat = "c-group"
					f.groupErr = line.ErrGroupKeyNotFound
				case "reply":
					reply = "123"
				case "already-cancelled":
					cancel()
				case "missing-oid":
					api.emptyOID = true
				case "missing-receipt":
					api.emptyReceipt = true
				}
				_, err := c.SendImageWithOptionsContext(ctx, chat, *img, reply, options)
				if err == nil {
					t.Fatal("unsafe image send accepted")
				}
				var mutation *MutationError
				if mode == "missing-receipt" {
					if !errors.As(err, &mutation) || mutation.Mutation.Outcome != fault.Unknown || f.sends != 1 {
						t.Fatal("missing receipt outcome", err)
					}
					return
				}
				if f.sends != 0 || f.registrations != 0 || store.state.LastReqSeq != 0 {
					t.Fatal("mutation after invalid preparation")
				}
				if mode == "missing-oid" {
					var safe *fault.Error
					if !errors.As(err, &safe) || safe.Code != "remote_failed" || !errors.As(err, &mutation) || mutation.Mutation.Steps[0].Outcome != fault.Unknown || !slices.Equal(api.order, []string{"attachment_upload"}) {
						t.Fatal("missing upload receipt classification", err)
					}
					return
				}
				if len(api.order) != 0 {
					t.Fatal("upload after invalid preparation")
				}
			})
		}
	}
}
func TestImagePreparation(t *testing.T) {
	var b bytes.Buffer
	src := image.NewNRGBA(image.Rect(0, 0, 2000, 1000))
	if err := png.Encode(&b, src); err != nil {
		t.Fatal(err)
	}
	img, err := PrepareImage(context.Background(), Attachment{Name: "wrong.extension", Data: b.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(img.file.Data))
	if err != nil || format != "jpeg" || cfg.Width*cfg.Height > 1280*1280 || cfg.Width != 1810 || cfg.Height != 905 || img.width != cfg.Width || img.height != cfg.Height || img.file.Name != "wrong.jpg" {
		t.Fatal("bad normalized image dimensions", cfg, err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(img.file.Data))
	if err != nil {
		t.Fatal(err)
	}
	r, g, bv, _ := decoded.At(0, 0).RGBA()
	if r < 65000 || g < 65000 || bv < 65000 {
		t.Fatal("transparent pixels must be white")
	}
	data := b.Bytes()
	animated := append([]byte(nil), data[:33]...)
	chunk := make([]byte, 20)
	binary.BigEndian.PutUint32(chunk, 8)
	copy(chunk[4:], "acTL")
	binary.BigEndian.PutUint32(chunk[8:], 2)
	binary.BigEndian.PutUint32(chunk[16:], crc32.ChecksumIEEE(chunk[4:16]))
	animated = append(animated, chunk...)
	animated = append(animated, data[33:]...)
	oversized := append([]byte(nil), data...)
	binary.BigEndian.PutUint32(oversized[16:], 20000)
	binary.BigEndian.PutUint32(oversized[29:], crc32.ChecksumIEEE(oversized[12:29]))
	pixels := append([]byte(nil), data...)
	binary.BigEndian.PutUint32(pixels[16:], 10000)
	binary.BigEndian.PutUint32(pixels[20:], 5000)
	binary.BigEndian.PutUint32(pixels[29:], crc32.ChecksumIEEE(pixels[12:29]))
	for _, bad := range [][]byte{nil, []byte("not an image"), []byte("GIF89a"), data[:len(data)/2], animated, oversized, pixels, make([]byte, MaxAttachmentBytes+1)} {
		if _, err := PrepareImage(context.Background(), Attachment{Name: "bad.png", Data: bad}); err == nil {
			t.Fatal("invalid/animated/oversized image accepted")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := PrepareImage(ctx, Attachment{Name: "image.png", Data: data}); !errors.Is(err, context.Canceled) {
		t.Fatal("image preparation ignored cancellation")
	}
}
func TestImageEXIFOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 20, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 20; x++ {
			v := uint8(0)
			if x >= 10 {
				v = 255
			}
			src.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, src, nil); err != nil {
		t.Fatal(err)
	}
	for orientation := 1; orientation <= 8; orientation++ {
		exif := []byte{'E', 'x', 'i', 'f', 0, 0, 'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 1, 3, 0, 1, 0, 0, 0, byte(orientation), 0, 0, 0, 0, 0, 0, 0}
		data := append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, byte(len(exif) + 2)}, exif...)
		data = append(data, b.Bytes()[2:]...)
		if jpegOrientation(data) != orientation {
			t.Fatal("EXIF orientation lost")
		}
		img, err := PrepareImage(context.Background(), Attachment{Name: "camera.jpg", Data: data})
		if err != nil {
			t.Fatal(err)
		}
		dec, err := jpeg.Decode(bytes.NewReader(img.file.Data))
		if err != nil {
			t.Fatal(err)
		}
		if orientation >= 5 && dec.Bounds().Dx() != 10 || orientation < 5 && dec.Bounds().Dx() != 20 {
			t.Fatal("orientation dimensions incorrect")
		}
		r, _, _, _ := dec.At(0, 0).RGBA()
		white := orientation == 2 || orientation == 3 || orientation == 7 || orientation == 8
		if white != (r > 32767) {
			t.Fatal("orientation pixels incorrect", orientation)
		}
		if bytes.Contains(img.file.Data, []byte("Exif")) {
			t.Fatal("private EXIF metadata retained")
		}
	}
}
