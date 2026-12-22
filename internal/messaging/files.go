package messaging

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/hkdf"

	"github.com/kongesque/line-cli/internal/fault"
	"github.com/kongesque/line-cli/internal/session"
	"github.com/kongesque/line-cli/pkg/line"
)

// MaxAttachmentBytes bounds attachments held in memory (sends, and downloads to
// stdout) and is the default limit for downloads to a file.
const MaxAttachmentBytes = 20 << 20

// MaxDownloadBytes is the highest limit a download to a file can ask for. Such
// downloads are streamed, so memory is not the constraint; this keeps a sender
// from filling the disk (an encrypted file briefly needs twice its size) and
// stays far below 64 GiB, where LINE's 32-bit AES-CTR block counter wraps.
const MaxDownloadBytes = 1 << 30

// IsDownloadable reports whether a message type has a supported OBS attachment.
func IsDownloadable(contentType int) bool { return attachmentSID(contentType) != "" }

// IsDownloadableMessage reports whether a decoded message is eligible for
// download (media attachments or same-chat album posts with preview thumbnails).
func IsDownloadableMessage(m Message) bool {
	if IsDownloadable(m.ContentType) {
		return true
	}
	return m.Content.Post != nil && m.Content.Post.Type == "album" && m.Content.Post.PreviewCount != nil && *m.Content.Post.PreviewCount > 0
}

// DownloadOptions configures optional download parameters.
type DownloadOptions struct {
	// Preview selects the 1-based album preview thumbnail index when set.
	Preview *int
	// MaxBytes bounds the downloaded file; zero means MaxAttachmentBytes. Only
	// DownloadToFile accepts a higher limit, up to MaxDownloadBytes.
	MaxBytes int64
}

func attachmentSID(contentType int) string {
	switch contentType {
	case 1:
		return "emi"
	case 2:
		return "emv"
	case 3:
		return "ema"
	case 14:
		return "emf"
	default:
		return ""
	}
}

type Attachment struct {
	Name string
	Data []byte
}

func (f Attachment) Validate() error {
	if f.Name == "" || len(f.Name) > 255 || !utf8.ValidString(f.Name) || strings.ContainsAny(f.Name, "/\\") || strings.ContainsFunc(f.Name, unicode.IsControl) {
		return errors.New("attachment needs a valid file name without path separators or control characters")
	}
	if len(f.Data) > MaxAttachmentBytes {
		return attachmentTooLarge("validation", "attachment", int64(len(f.Data)), MaxAttachmentBytes, "")
	}
	return nil
}

// attachmentTooLarge reports the limit and, when size is known (above zero), the
// file's size. Both stay in the message; the code alone tells scripts not to retry.
func attachmentTooLarge(stage, item string, size, limit int64, hint string) error {
	message := fmt.Sprintf("This %s is larger than the limit of %s.", item, describeBytes(limit))
	if size > 0 {
		message = fmt.Sprintf("This %s is %s, larger than the limit of %s.", item, describeBytes(size), describeBytes(limit))
	}
	return fault.New("attachment_too_large", stage, message+hint, nil)
}

func describeBytes(n int64) string {
	mib := strings.TrimSuffix(strconv.FormatFloat(float64(n)/(1<<20), 'f', 1, 64), ".0")
	return fmt.Sprintf("%d bytes (%s MiB)", n, mib)
}

// LINE file encryption uses FileEncryption HKDF, AES-CTR, then HMAC-SHA256.
func fileKeys(material []byte) (cipher.Block, []byte, []byte, error) {
	if len(material) != 32 {
		return nil, nil, nil, errors.New("invalid attachment key material")
	}
	derived := make([]byte, 76)
	if _, err := io.ReadFull(hkdf.New(sha256.New, material, nil, []byte("FileEncryption")), derived); err != nil {
		return nil, nil, nil, err
	}
	block, err := aes.NewCipher(derived[:32])
	counter := make([]byte, 16)
	copy(counter, derived[64:])
	return block, derived[32:64], counter, err
}
func encryptFile(data []byte) ([]byte, string, error) {
	material := make([]byte, 32)
	if _, err := rand.Read(material); err != nil {
		return nil, "", err
	}
	defer clear(material)
	data, err := encryptFileWithMaterial(data, material)
	return data, base64.StdEncoding.EncodeToString(material), err
}

func encryptFileWithMaterial(data, material []byte) ([]byte, error) {
	block, macKey, counter, err := fileKeys(material)
	if err != nil {
		return nil, err
	}
	encrypted := make([]byte, len(data))
	cipher.NewCTR(block, counter).XORKeyStream(encrypted, data)
	mac := hmac.New(sha256.New, macKey)
	mac.Write(encrypted)
	return append(encrypted, mac.Sum(nil)...), nil
}
func decryptFile(data []byte, key string) ([]byte, error) {
	return decryptAttachment(data, key, false)
}

func decryptAttachment(data []byte, key string, video bool) ([]byte, error) {
	var plain bytes.Buffer
	if _, err := decryptAttachmentTo(context.Background(), &plain, bytes.NewReader(data), int64(len(data)), key, video); err != nil {
		return nil, err
	}
	return plain.Bytes(), nil
}

// decryptAttachmentTo authenticates all size bytes of src before it writes any
// plaintext to dst, and returns the number of plaintext bytes written. It reads
// src twice instead of holding the attachment in memory.
func decryptAttachmentTo(ctx context.Context, dst io.Writer, src io.ReaderAt, size int64, key string, video bool) (int64, error) {
	material, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return 0, errors.New("invalid attachment key material")
	}
	defer clear(material)
	block, macKey, counter, err := fileKeys(material)
	if err != nil {
		return 0, err
	}
	bodySize := size - sha256.Size
	if bodySize < 0 {
		return 0, errors.New("encrypted attachment is truncated")
	}
	body := func() io.Reader { return contextReader{ctx, io.NewSectionReader(src, 0, bodySize)} }
	mac := newAttachmentMAC(macKey, video)
	if n, err := io.Copy(mac, body()); err != nil {
		return 0, err
	} else if n != bodySize {
		return 0, errors.New("encrypted attachment is truncated")
	}
	tag := make([]byte, sha256.Size)
	if _, err := io.ReadFull(io.NewSectionReader(src, bodySize, sha256.Size), tag); err != nil {
		return 0, errors.New("encrypted attachment is truncated")
	}
	if !hmac.Equal(tag, mac.sum()) {
		return 0, errors.New("attachment authentication failed; no data was output")
	}
	n, err := io.Copy(dst, cipher.StreamReader{S: cipher.NewCTR(block, counter), R: body()})
	if err == nil && n != bodySize {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

// attachmentMAC authenticates attachment ciphertext. Full videos authenticate
// hashes of 128 KiB ciphertext chunks. Other media authenticate the ciphertext
// directly. See docs/protocol/endpoints/media-download.md.
type attachmentMAC struct {
	mac     hash.Hash
	chunk   hash.Hash // nil unless the attachment is a full video
	pending int       // bytes written to chunk
}

const videoMACChunkBytes = 128 << 10

func newAttachmentMAC(key []byte, video bool) *attachmentMAC {
	m := &attachmentMAC{mac: hmac.New(sha256.New, key)}
	if video {
		m.chunk = sha256.New()
	}
	return m
}

func (m *attachmentMAC) Write(p []byte) (int, error) {
	if m.chunk == nil {
		return m.mac.Write(p)
	}
	for rest := p; len(rest) > 0; {
		n := min(videoMACChunkBytes-m.pending, len(rest))
		m.chunk.Write(rest[:n])
		m.pending += n
		rest = rest[n:]
		if m.pending == videoMACChunkBytes {
			m.flushChunk()
		}
	}
	return len(p), nil
}

func (m *attachmentMAC) flushChunk() {
	m.mac.Write(m.chunk.Sum(nil))
	m.chunk.Reset()
	m.pending = 0
}

func (m *attachmentMAC) sum() []byte {
	if m.pending > 0 {
		m.flushChunk()
	}
	return m.mac.Sum(nil)
}

// contextReader stops a long local read when the command is cancelled.
type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func (c *Client) uploadFile(ctx context.Context, file *Attachment, metadata map[string]string, op *fault.Mutation) ([]byte, error) {
	data, key, err := encryptFile(file.Data)
	if err != nil {
		return nil, err
	}
	var oid string
	if err := c.attempt(ctx, op, "attachment_upload", false, func(api session.API) (err error) { oid, err = api.UploadOBSWithSIDContext(ctx, data, "emf"); return }); err != nil {
		return nil, fmt.Errorf("attachment upload did not return success; an uploaded file may remain; inspect LINE before retrying: %w", err)
	}
	if oid == "" {
		op.Steps[len(op.Steps)-1].Outcome = fault.Unknown
		return nil, errors.New("file upload returned no object ID")
	}
	metadata["OID"], metadata["SID"] = oid, "emf"
	// Chrome gL/EL put secrets only in the authenticated Letter Sealing payload.
	delete(metadata, "ENC_KM")
	delete(metadata, "FILE_NAME")
	return json.Marshal(map[string]string{"keyMaterial": key, "fileName": file.Name})
}

// DownloadFile downloads images, videos, audio, generic files, and the first
// preview thumbnail of same-chat album posts. Encrypted attachments are
// authenticated before returning bytes; keys/URLs stay private.
func (c *Client) DownloadFile(ctx context.Context, chat, id string) ([]byte, error) {
	return c.DownloadFileWithOptions(ctx, chat, id, DownloadOptions{})
}

// DownloadFileWithOptions downloads media attachments or a selected 1-based
// preview thumbnail from a same-chat album post notification into memory.
func (c *Client) DownloadFileWithOptions(ctx context.Context, chat, id string, opts DownloadOptions) ([]byte, error) {
	if opts.MaxBytes > MaxAttachmentBytes {
		return nil, fault.New("invalid_arguments", "validation", "a download above 20 MiB must be saved to a file", nil)
	}
	object, err := c.findDownload(ctx, chat, id, opts)
	if err != nil {
		return nil, err
	}
	var received memorySink
	if err := object.fetch(ctx, &received); err != nil {
		return nil, err
	}
	data := received.Bytes()
	if object.key != "" {
		if data, err = decryptAttachment(data, object.key, object.video); err != nil {
			return nil, attachmentDecryptionFailed(err)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return data, nil
}

// DownloadToFile streams an attachment into dst and returns its size. dst must be
// an empty temporary file in the destination directory: it can hold partial data
// after an error, so the caller publishes it only on success and otherwise
// removes it. Encrypted attachments are first saved, still encrypted, to a second
// temporary file, and dst stays empty until all of it is authenticated.
func (c *Client) DownloadToFile(ctx context.Context, chat, id string, dst *os.File, opts DownloadOptions) (int64, error) {
	object, err := c.findDownload(ctx, chat, id, opts)
	if err != nil {
		return 0, err
	}
	out := &fileSink{file: dst}
	if object.key == "" {
		if err := object.fetch(ctx, out); err != nil {
			return 0, err
		}
		return out.size, ctx.Err()
	}
	sealed, err := os.CreateTemp(filepath.Dir(dst.Name()), ".line-download-*")
	if err != nil {
		return 0, downloadWriteFailed(err)
	}
	defer os.Remove(sealed.Name())
	defer sealed.Close()
	received := &fileSink{file: sealed}
	if err := object.fetch(ctx, received); err != nil {
		return 0, err
	}
	size, err := decryptAttachmentTo(ctx, out, sealed, received.size, object.key, object.video)
	switch {
	case ctx.Err() != nil:
		return 0, ctx.Err()
	case out.err != nil:
		return 0, downloadWriteFailed(out.err)
	case err != nil:
		return 0, attachmentDecryptionFailed(err)
	}
	return size, nil
}

func attachmentDecryptionFailed(err error) error {
	return fault.New("decryption_failed", "decode", "Could not authenticate or decrypt the attachment.", err)
}

func downloadWriteFailed(err error) error {
	return fault.New("output_failed", "output", "Could not write the downloaded file; check the folder's free space and permissions.", err)
}

// downloadSink receives one object. Reset discards what an earlier attempt wrote.
type downloadSink interface {
	io.Writer
	Reset() error
	// writeErr reports a local write failure, which is not a LINE request failure.
	writeErr() error
}

type memorySink struct{ bytes.Buffer }

func (s *memorySink) Reset() error    { s.Buffer.Reset(); return nil }
func (s *memorySink) writeErr() error { return nil }

type fileSink struct {
	file *os.File
	size int64
	err  error
}

func (s *fileSink) Write(p []byte) (int, error) {
	n, err := s.file.Write(p)
	s.size += int64(n)
	if err != nil {
		s.err = err
	}
	return n, err
}

func (s *fileSink) Reset() error {
	s.size = 0
	if s.err = s.file.Truncate(0); s.err == nil {
		_, s.err = s.file.Seek(0, io.SeekStart)
	}
	return s.err
}

func (s *fileSink) writeErr() error { return s.err }

// downloadObject is a message attachment that passed every check needed before
// its bytes are requested. A nonempty key means the object is encrypted and must
// be authenticated before use.
type downloadObject struct {
	key   string
	video bool
	fetch func(context.Context, downloadSink) error
}

// findDownload finds the message and prepares its attachment without fetching it.
func (c *Client) findDownload(ctx context.Context, chat, id string, opts DownloadOptions) (*downloadObject, error) {
	if opts.Preview != nil && *opts.Preview < 1 {
		return nil, fault.New("invalid_arguments", "validation", "--preview must be a positive integer starting at 1", nil)
	}
	limit := opts.MaxBytes
	if limit == 0 {
		limit = MaxAttachmentBytes
	}
	if limit < 0 || limit > MaxDownloadBytes {
		return nil, fault.New("invalid_arguments", "validation", "the download limit must be between 1 byte and 1 GiB", nil)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	msg, err := c.findMessage(ctx, chat, id)
	if err != nil {
		return nil, err
	}
	if !IsDownloadable(msg.ContentType) {
		if isPostNotificationMessage(msg) {
			return c.albumPreviewDownload(chat, msg, opts.Preview, min(limit, MaxAttachmentBytes))
		}
		return nil, fault.New("unsupported_content", "lookup", "download supports image, video, audio, file, and album preview messages only", nil)
	}
	if opts.Preview != nil {
		return nil, fault.New("invalid_arguments", "lookup", "--preview is only supported for album preview messages", nil)
	}
	if n, err := strconv.ParseInt(msg.ContentMetadata["FILE_SIZE"], 10, 64); err == nil && (n < 0 || n > limit) {
		return nil, downloadTooLarge(n, limit)
	}
	if downloadURL := msg.ContentMetadata["DOWNLOAD_URL"]; downloadURL != "" {
		return c.publicMediaDownload(msg, downloadURL, limit)
	}
	oid, sid, talkMeta := msg.ContentMetadata["OID"], attachmentSID(msg.ContentType), msg.ID
	advertisedSID := msg.ContentMetadata["SID"]
	var key string
	if oid == "" {
		if len(msg.Chunks) > 0 || msg.ContentMetadata["e2eeVersion"] != "" || msg.ContentMetadata["ENC_KM"] != "" || strings.HasPrefix(advertisedSID, "em") {
			return nil, errors.New("encrypted attachment has no object ID")
		}
		if advertisedSID != "" && advertisedSID != "m" {
			return nil, errors.New("attachment storage metadata does not match its content type")
		}
		oid, sid, talkMeta = msg.ID, "m", ""
	} else {
		if advertisedSID != "" && advertisedSID != sid {
			return nil, errors.New("encrypted attachment storage metadata does not match its content type")
		}
		payload, err := c.decryptPayload(ctx, chat, msg)
		if err != nil {
			return nil, fault.New("decryption_failed", "decode", "Could not decrypt the attachment metadata.", err)
		}
		var body struct {
			Key string `json:"keyMaterial"`
		}
		if json.Unmarshal([]byte(payload), &body) != nil || body.Key == "" {
			return nil, errors.New("attachment decryption key is unavailable")
		}
		key = body.Key
		material, err := base64.StdEncoding.DecodeString(key)
		validKey := err == nil && len(material) == 32
		clear(material)
		if !validKey {
			return nil, errors.New("invalid attachment key material")
		}
		if advertisedKey := msg.ContentMetadata["ENC_KM"]; advertisedKey != "" && advertisedKey != key {
			return nil, errors.New("encrypted attachment key metadata is inconsistent")
		}
	}
	// An encrypted object carries its authentication tag after the ciphertext.
	overhead := int64(0)
	if key != "" {
		overhead = sha256.Size
	}
	obsOpts := line.OBSDownloadOptions{OBSPop: msg.ContentMetadata["OBS_POP"], MaxBytes: limit + overhead}
	if sid == "m" {
		var info struct {
			Category string `json:"category"`
		}
		if json.Unmarshal([]byte(msg.ContentMetadata["MEDIA_CONTENT_INFO"]), &info) == nil && info.Category == "original" {
			obsOpts.TID = "original"
		}
	}
	fetch := func(ctx context.Context, dst downloadSink) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		// Authentication recovery can call this again, so start over each time.
		err := c.Session.DoContext(ctx, func(api session.API) error {
			if err := dst.Reset(); err != nil {
				return err
			}
			return api.DownloadOBSTo(ctx, dst, oid, talkMeta, sid, obsOpts)
		})
		if err != nil {
			if safe := knownDownloadError(err, dst, "attachment", func(size int64) error { return downloadTooLarge(size-overhead, limit) }); safe != nil {
				return safe
			}
			return err
		}
		return nil
	}
	return &downloadObject{key: key, video: msg.ContentType == 2, fetch: fetch}, nil
}

func downloadTooLarge(size, limit int64) error {
	hint := ""
	if limit < MaxDownloadBytes && size <= MaxDownloadBytes {
		hint = " Use --output PATH with --max-size to allow up to 1 GiB."
	}
	return attachmentTooLarge("lookup", "attachment", size, limit, hint)
}

// knownDownloadError returns a safe error for failures that every download source
// shares, or nil. tooLarge receives the object's declared size, or zero or less
// when it is unknown.
func knownDownloadError(err error, dst downloadSink, item string, tooLarge func(int64) error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case dst.writeErr() != nil:
		return downloadWriteFailed(dst.writeErr())
	case errors.Is(err, line.ErrOBSObjectNotFound):
		return fmt.Errorf("%s is no longer available from LINE", item)
	case errors.Is(err, line.ErrOBSEncodingIncomplete):
		return fmt.Errorf("LINE is still processing this %s; try again later", item)
	case errors.Is(err, line.ErrOBSSizeLimit):
		var sized *line.OBSSizeLimitError
		if errors.As(err, &sized) {
			return tooLarge(sized.Size)
		}
		return tooLarge(0)
	}
	return nil
}

func (c *Client) publicMediaDownload(msg *line.Message, downloadURL string, limit int64) (*downloadObject, error) {
	advertisedSID := msg.ContentMetadata["SID"]
	if len(msg.Chunks) > 0 || msg.ContentMetadata["e2eeVersion"] != "" || msg.ContentMetadata["ENC_KM"] != "" || msg.ContentMetadata["OID"] != "" || strings.HasPrefix(advertisedSID, "em") {
		return nil, fault.New("unsupported_content", "lookup", "encrypted attachments cannot use an external media URL", nil)
	}
	fetch := func(ctx context.Context, dst downloadSink) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := dst.Reset(); err != nil {
			return downloadWriteFailed(err)
		}
		// Public OBS and external DOWNLOAD_URL fetches send no LINE auth headers.
		// Run outside Manager.DoContext so untrusted external URLs or transport
		// errors can never trigger LINE auth classification, token refresh, or
		// session invalidation.
		api := c.Session.ClientFor("", c.state.Transport)
		err := api.DownloadOBSPublicResourceTo(ctx, dst, downloadURL, line.OBSDownloadOptions{MaxBytes: limit})
		if err == nil {
			return nil
		}
		if safe := knownDownloadError(err, dst, "attachment", func(size int64) error { return downloadTooLarge(size, limit) }); safe != nil {
			return safe
		}
		switch {
		case errors.Is(err, line.ErrPublicMediaBlocked):
			return fault.New("unsupported_content", "lookup", "external media URL is blocked by network safety policy", err)
		case errors.Is(err, line.ErrPublicMediaRedirectLimit):
			return errors.New("external media download exceeded the redirect limit")
		}
		var statusErr *line.PublicMediaStatusError
		if errors.As(err, &statusErr) {
			return fmt.Errorf("external media download failed (status %d)", statusErr.Status)
		}
		return errors.New("external media download failed")
	}
	return &downloadObject{fetch: fetch}, nil
}

// albumPreviewDownload prepares a thumbnail. LINE's thumbnails are small, so they
// keep the in-memory limit even when a larger one was chosen.
func (c *Client) albumPreviewDownload(chat string, msg *line.Message, preview *int, limit int64) (*downloadObject, error) {
	parsed := parsePostNotification(chat, msg)
	if parsed.status == "unsupported" || parsed.post == nil || parsed.post.Type != "album" {
		return nil, fault.New("unsupported_content", "lookup", "download supports image, video, audio, file, and album preview messages only", nil)
	}
	if len(parsed.oids) == 0 {
		return nil, fault.New("unsupported_content", "lookup", "this album post has no downloadable previews for this chat", nil)
	}
	index := 1
	if preview != nil {
		index = *preview
	}
	if index > len(parsed.oids) {
		unit := "previews"
		if len(parsed.oids) == 1 {
			unit = "preview"
		}
		return nil, fault.New("invalid_arguments", "lookup", fmt.Sprintf("album has %d downloadable %s; choose --preview between 1 and %d", len(parsed.oids), unit, len(parsed.oids)), nil)
	}
	oid := parsed.oids[index-1]
	tooLarge := func(size int64) error { return attachmentTooLarge("lookup", "album preview", size, limit, "") }
	fetch := func(ctx context.Context, dst downloadSink) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		var data []byte
		if err := c.Session.DoContext(ctx, func(api session.API) (err error) {
			data, err = api.DownloadAlbumPreview(ctx, oid, parsed.chatID, parsed.albumID)
			return
		}); err != nil {
			if safe := knownDownloadError(err, dst, "album preview", tooLarge); safe != nil {
				return safe
			}
			return err
		}
		if int64(len(data)) > limit {
			return tooLarge(int64(len(data)))
		}
		if _, err := dst.Write(data); err != nil {
			return downloadWriteFailed(err)
		}
		return nil
	}
	return &downloadObject{fetch: fetch}, nil
}
