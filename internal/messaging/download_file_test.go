package messaging

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kongesque/line-cli/internal/fault"
	"github.com/kongesque/line-cli/internal/session"
	"github.com/kongesque/line-cli/pkg/line"
)

// hookAPI replaces the object transfer of a media fixture.
type hookAPI struct {
	*fileAPI
	transfer func(io.Writer, line.OBSDownloadOptions) error
}

func (a *hookAPI) DownloadOBSTo(_ context.Context, w io.Writer, _, _, _ string, opts line.OBSDownloadOptions) error {
	a.downloads++
	return a.transfer(w, opts)
}

func (a *hookAPI) RefreshAccessToken(string) (*line.TokenV3IssueResult, error) {
	return &line.TokenV3IssueResult{AccessToken: "refreshed", RefreshToken: "rotated"}, nil
}

// downloadToTemp calls DownloadToFile as the CLI does and reports what it left in
// the destination and in the rest of the directory.
func downloadToTemp(t *testing.T, ctx context.Context, c *Client, opts DownloadOptions) (written []byte, size int64, err error) {
	t.Helper()
	dir := t.TempDir()
	dst, createErr := os.CreateTemp(dir, ".line-download-*")
	if createErr != nil {
		t.Fatal(createErr)
	}
	defer dst.Close()
	size, err = c.DownloadToFile(ctx, "u-peer", "123", dst, opts)
	entries, readErr := os.ReadDir(dir)
	if readErr != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(dst.Name()) {
		t.Fatalf("download left extra temporary files: %v %v", entries, readErr)
	}
	written, readErr = os.ReadFile(dst.Name())
	if readErr != nil {
		t.Fatal(readErr)
	}
	return written, size, err
}

func faultCode(err error) string {
	var typed *fault.Error
	if errors.As(err, &typed) {
		return typed.Code
	}
	return ""
}

// sealMedia encrypts data for the fixture's message type and installs the key.
func sealMedia(t *testing.T, c *Client, data []byte, video bool) []byte {
	t.Helper()
	sealed, key, err := encryptFile(data)
	if err != nil {
		t.Fatal(err)
	}
	c.crypto.(*fakeCrypto).payload = `{"keyMaterial":"` + key + `"}`
	if video {
		sealed = videoTag(t, sealed, key)
	}
	return sealed
}

// videoTag replaces the tag with LINE's video MAC, over 128 KiB chunk hashes.
func videoTag(t *testing.T, sealed []byte, key string) []byte {
	t.Helper()
	material, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		t.Fatal(err)
	}
	_, macKey, _, err := fileKeys(material)
	if err != nil {
		t.Fatal(err)
	}
	body := sealed[:len(sealed)-sha256.Size]
	mac := hmac.New(sha256.New, macKey)
	for chunk := range slices.Chunk(body, 128<<10) {
		digest := sha256.Sum256(chunk)
		mac.Write(digest[:])
	}
	return mac.Sum(body)
}

func TestDownloadToFileStreamsAboveMemoryLimit(t *testing.T) {
	want := bytes.Repeat([]byte("0123456789abcdef"), (MaxAttachmentBytes+3<<20)/16)
	for _, kind := range []int{2, 14} {
		for _, encrypted := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/encrypted=%v", kind, encrypted), func(t *testing.T) {
				c, files, _, msg := mediaFixture(t, kind, "u-peer", encrypted)
				msg.ContentMetadata["FILE_SIZE"] = fmt.Sprint(len(want))
				files.data = want
				if encrypted {
					files.data = sealMedia(t, c, want, kind == 2)
				}
				largestWrite := 0
				c.Session.NewClient = func(string) session.API {
					return &hookAPI{fileAPI: files, transfer: func(w io.Writer, opts line.OBSDownloadOptions) error {
						src := io.LimitReader(bytes.NewReader(files.data), opts.MaxBytes+1)
						n, err := io.CopyBuffer(struct{ io.Writer }{writerFunc(func(p []byte) (int, error) { largestWrite = max(largestWrite, len(p)); return w.Write(p) })}, struct{ io.Reader }{src}, make([]byte, 64<<10))
						if n > opts.MaxBytes {
							return line.ErrOBSSizeLimit
						}
						return err
					}}
				}
				got, size, err := downloadToTemp(t, context.Background(), c, DownloadOptions{MaxBytes: 100 << 20})
				if err != nil || size != int64(len(want)) || !bytes.Equal(got, want) {
					t.Fatalf("size=%d written=%d err=%v", size, len(got), err)
				}
				if files.downloads != 1 || largestWrite > 64<<10 {
					t.Fatalf("downloads=%d largest write=%d", files.downloads, largestWrite)
				}

				// The default limit still applies without an explicit one.
				if got, _, err := downloadToTemp(t, context.Background(), c, DownloadOptions{}); faultCode(err) != "attachment_too_large" || len(got) != 0 || files.downloads != 1 {
					t.Fatalf("default limit: %v", err)
				}
			})
		}
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestDownloadToFileNeverWritesUnverifiedPlaintext(t *testing.T) {
	plain := bytes.Repeat([]byte("private plaintext "), 20_000)
	for _, kind := range []int{1, 2, 14} {
		for _, damage := range []string{"first byte", "last chunk", "tag", "truncated", "empty", "wrong MAC mode"} {
			t.Run(fmt.Sprintf("%d/%s", kind, damage), func(t *testing.T) {
				c, files, _, _ := mediaFixture(t, kind, "u-peer", true)
				files.data = sealMedia(t, c, plain, (kind == 2) != (damage == "wrong MAC mode"))
				switch damage {
				case "first byte":
					files.data[0] ^= 1
				case "last chunk":
					files.data[len(files.data)-40] ^= 1
				case "tag":
					files.data[len(files.data)-1] ^= 1
				case "truncated":
					files.data = files.data[:len(files.data)-1]
				case "empty":
					files.data = nil
				}
				written, size, err := downloadToTemp(t, context.Background(), c, DownloadOptions{})
				if faultCode(err) != "decryption_failed" || size != 0 || len(written) != 0 || files.downloads != 1 {
					t.Fatalf("unverified data: size=%d written=%d downloads=%d err=%v", size, len(written), files.downloads, err)
				}
			})
		}
	}
}

func TestDownloadToFileFailuresRemoveTemporaryFiles(t *testing.T) {
	for _, encrypted := range []bool{false, true} {
		for _, failure := range []string{"transfer", "limit", "cancelled"} {
			t.Run(fmt.Sprintf("%s/encrypted=%v", failure, encrypted), func(t *testing.T) {
				c, files, _, _ := mediaFixture(t, 14, "u-peer", encrypted)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				c.Session.NewClient = func(string) session.API {
					return &hookAPI{fileAPI: files, transfer: func(w io.Writer, _ line.OBSDownloadOptions) error {
						if _, err := io.WriteString(w, "partial"); err != nil {
							return err
						}
						switch failure {
						case "limit":
							return &line.OBSSizeLimitError{}
						case "cancelled":
							cancel()
							return ctx.Err()
						}
						return errors.New("private connection reset")
					}}
				}
				_, _, err := downloadToTemp(t, ctx, c, DownloadOptions{})
				if err == nil || strings.Contains(err.Error(), "private") {
					t.Fatalf("unsafe failure: %v", err)
				}
				if failure == "cancelled" && !errors.Is(err, context.Canceled) || failure == "limit" && faultCode(err) != "attachment_too_large" {
					t.Fatalf("%s: %v", failure, err)
				}
			})
		}
	}
}

// Authentication recovery repeats the read. The second attempt must replace what
// the first one wrote instead of appending to it.
func TestDownloadToFileRestartsAfterTokenRefresh(t *testing.T) {
	for _, encrypted := range []bool{false, true} {
		c, files, _, _ := mediaFixture(t, 14, "u-peer", encrypted)
		store := c.Session.Store.(*memStore)
		store.state.RefreshToken = "refresh"
		want := []byte("complete object")
		files.data = want
		if encrypted {
			files.data = sealMedia(t, c, want, false)
		}
		c.Session.NewClient = func(string) session.API {
			return &hookAPI{fileAPI: files, transfer: func(w io.Writer, _ line.OBSDownloadOptions) error {
				if files.downloads == 1 {
					_, _ = io.WriteString(w, "stale bytes from the first attempt")
					return &line.ResponseError{Status: 401}
				}
				_, err := w.Write(files.data)
				return err
			}}
		}
		got, size, err := downloadToTemp(t, context.Background(), c, DownloadOptions{})
		if err != nil || !bytes.Equal(got, want) || size != int64(len(want)) || files.downloads != 2 {
			t.Fatalf("encrypted=%v: got %q (%d) after %d downloads: %v", encrypted, got, size, files.downloads, err)
		}
	}
}

func TestDownloadToFileReportsLocalWriteFailure(t *testing.T) {
	c, _, _, _ := mediaFixture(t, 14, "u-peer", false)
	path := filepath.Join(t.TempDir(), "readonly")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	dst, err := os.Open(path) // Opened read-only, so every write fails.
	if err != nil {
		t.Fatal(err)
	}
	defer dst.Close()
	if _, err := c.DownloadToFile(context.Background(), "u-peer", "123", dst, DownloadOptions{}); faultCode(err) != "output_failed" {
		t.Fatalf("local write failure = %v", err)
	}
}

func TestAttachmentTooLargeIsTyped(t *testing.T) {
	limit := "20971520 bytes (20 MiB)"
	for _, tc := range []struct {
		name     string
		size     string // advertised FILE_SIZE
		failure  error
		opts     DownloadOptions
		want     []string
		unwanted string
		fetched  bool
	}{
		{name: "advertised size", size: "21054502", want: []string{"21054502 bytes (20.1 MiB)", limit, "--max-size"}},
		{name: "above the highest limit", size: "2147483648", want: []string{"2147483648 bytes (2048 MiB)", limit}, unwanted: "--max-size"},
		{name: "chosen limit", size: "2000", opts: DownloadOptions{MaxBytes: 1000}, want: []string{"2000 bytes", "1000 bytes"}},
		{name: "invalid size", size: "-1", want: []string{limit}, unwanted: "-1"},
		{name: "declared by the server", failure: &line.OBSSizeLimitError{Size: 30 << 20}, want: []string{"31457280 bytes (30 MiB)", limit}, fetched: true},
		{name: "unknown size", failure: fmt.Errorf("read failed: %w", line.ErrOBSSizeLimit), want: []string{limit, "--max-size"}, fetched: true},
	} {
		for _, encrypted := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/encrypted=%v", tc.name, encrypted), func(t *testing.T) {
				c, files, _, msg := mediaFixture(t, 14, "u-peer", encrypted)
				msg.ContentMetadata["FILE_SIZE"] = tc.size
				files.downloadErr = tc.failure
				if sized, ok := tc.failure.(*line.OBSSizeLimitError); ok && encrypted {
					files.downloadErr = &line.OBSSizeLimitError{Size: sized.Size + 32} // the object includes its tag
				}
				data, err := c.DownloadFileWithOptions(context.Background(), "u-peer", "123", tc.opts)
				if faultCode(err) != "attachment_too_large" || data != nil || (files.downloads != 0) != tc.fetched {
					t.Fatalf("err=%v downloads=%d", err, files.downloads)
				}
				for _, part := range tc.want {
					if !strings.Contains(err.Error(), part) {
						t.Fatalf("%q does not mention %q", err, part)
					}
				}
				if tc.unwanted != "" && strings.Contains(err.Error(), tc.unwanted) {
					t.Fatalf("%q mentions %q", err, tc.unwanted)
				}
				if _, _, err := downloadToTemp(t, context.Background(), c, tc.opts); faultCode(err) != "attachment_too_large" {
					t.Fatalf("file download: %v", err)
				}
			})
		}
	}
	if err := (Attachment{Name: "large", Data: make([]byte, MaxAttachmentBytes+1)}).Validate(); faultCode(err) != "attachment_too_large" {
		t.Fatalf("oversized send: %v", err)
	}
}

func TestDownloadLimitBounds(t *testing.T) {
	c, files, _, _ := mediaFixture(t, 14, "u-peer", false)
	for _, limit := range []int64{-1, MaxDownloadBytes + 1} {
		if _, _, err := downloadToTemp(t, context.Background(), c, DownloadOptions{MaxBytes: limit}); faultCode(err) != "invalid_arguments" {
			t.Fatalf("limit %d: %v", limit, err)
		}
	}
	if _, err := c.DownloadFileWithOptions(context.Background(), "u-peer", "123", DownloadOptions{MaxBytes: MaxAttachmentBytes + 1}); faultCode(err) != "invalid_arguments" || files.downloads != 0 {
		t.Fatalf("in-memory download above its limit: %v", err)
	}
}
