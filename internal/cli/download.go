package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/kongesque/line-cli/internal/messaging"
)

func (a *App) downloadCommand(args []string) error {
	var chat string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		chat, args = args[0], args[1:]
	}
	fs := newFlagSet("download")
	timeout := fs.Duration("timeout", 2*time.Minute, "time limit for the whole command, e.g. 30s; 0 means none")
	h := commandHelp{Command: "download", Usage: []string{"line download CHAT --message ID --output PATH [--preview N] [--json]", "line download CHAT --message ID --output - [--preview N] | COMMAND"},
		About:    "Download an image, video, audio, file, or album preview thumbnail (up to\n20 MiB, or --max-size with --output PATH). Use line messages CHAT --details\n--json to find message IDs and album preview counts. Existing files are never\noverwritten. Encrypted media is verified before it is saved.",
		Groups:   []flagGroup{{"Target", []string{"message", "preview"}}, {"Output", []string{"output", "max-size", "json"}}, {"Request", []string{"timeout"}}},
		Examples: []string{`line download "Alice" --message MESSAGE_ID --output ./photo.jpg`, `line download "Trip" --message ALBUM_ID --preview 2 --output ./thumb.jpg`, `line download "Work" --message MESSAGE_ID --output a.zip --max-size 100MiB`, "line download CHAT_ID --message MESSAGE_ID --output - | consumer"}}
	id := fs.String("message", "", "attachment or album message ID (searched in the latest 1000 messages)")
	preview := fs.Int("preview", 0, "1-based album thumbnail index (defaults to 1 when omitted)")
	output := fs.String("output", "", "destination path (never overwritten), or - for binary stdout")
	maxSize := fs.String("max-size", "", "largest file to save with --output PATH, e.g. 100MiB, up to 1GiB (default 20MiB); a large file may also need a longer --timeout")
	jsonOutput := fs.Bool("json", false, "write JSON summary")
	if shown, err := a.parseFlags(fs, h, args); shown || err != nil {
		return err
	}
	restore, err := a.commandDeadline(*timeout)
	if err != nil {
		return err
	}
	defer restore()
	if chat == "" && fs.NArg() == 1 {
		chat = fs.Arg(0)
	} else if fs.NArg() != 0 {
		return errors.New("unexpected download arguments")
	}
	previewSet, maxSizeSet := false, false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "preview":
			previewSet = true
		case "max-size":
			maxSizeSet = true
		}
	})
	if previewSet && *preview < 1 {
		return errors.New("--preview must be a positive integer starting at 1")
	}
	var opts messaging.DownloadOptions
	if maxSizeSet {
		if opts.MaxBytes, err = parseDownloadSize(*maxSize); err != nil {
			return err
		}
		if *output == "-" {
			return errors.New("--max-size needs --output PATH; --output - is limited to 20 MiB")
		}
	}
	if err := a.validateDownloadOutput(*output, *jsonOutput); err != nil {
		return err
	}
	guided := a.Interactive && !*jsonOutput && *output != "-"
	if chat != "" || !guided {
		if err := validateSelector(chat); err != nil {
			return err
		}
	}
	if *id != "" || !guided {
		if err := messaging.ValidateMessageID(*id); err != nil {
			return err
		}
	}
	if *output == "" && !guided {
		return errors.New("download requires --output PATH")
	}
	if guided && chat != "" {
		if chat, _, err = a.chooseChat(chat); err != nil {
			return err
		}
	}
	if guided && (chat == "" || *id == "" || *output == "") {
		var err error
		chat, _, err = a.selectChat(chat)
		if err != nil {
			return err
		}
		if *id == "" {
			selected, err := a.selectMessageDetail(chat, "download")
			if err != nil {
				return err
			}
			*id = selected.ID
			if !previewSet && selected.Content.Post != nil && selected.Content.Post.Type == "album" && selected.Content.Post.PreviewCount != nil && *selected.Content.Post.PreviewCount > 1 {
				maxPreview := *selected.Content.Post.PreviewCount
				answer, err := a.ask(fmt.Sprintf("Preview number (1-%d) [1]: ", maxPreview))
				if err != nil {
					return err
				}
				answer = strings.TrimSpace(answer)
				if answer == "" {
					*preview = 1
					previewSet = true
				} else {
					n, err := strconv.Atoi(answer)
					if err != nil || n < 1 || n > maxPreview {
						return fmt.Errorf("choose a preview number between 1 and %d", maxPreview)
					}
					*preview = n
					previewSet = true
				}
			}
		}
		if *output == "" {
			*output, err = a.ask("Save file to: ")
			if err != nil {
				return err
			}
			if *output == "" {
				return errors.New("output path cannot be empty")
			}
			if err := a.validateDownloadOutput(*output, *jsonOutput); err != nil {
				return err
			}
			if *output == "-" {
				return errors.New("binary stdout requires explicit options: line download CHAT --message ID --output -")
			}
		}
	}
	var f *os.File
	if *output != "-" {
		if _, err := os.Lstat(*output); err == nil {
			return errors.New("output already exists; choose a new path")
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		var err error
		f, err = os.CreateTemp(filepath.Dir(*output), ".line-download-*")
		if err != nil {
			return err
		}
		defer os.Remove(f.Name())
		defer f.Close()
	}
	unlock, err := a.lock()
	if err != nil {
		return err
	}
	defer unlock()
	chat, err = a.resolveChat(chat)
	if err != nil {
		return err
	}
	c, err := messaging.New(a.Manager)
	if err != nil {
		return err
	}
	ctx := a.loginContext()
	if previewSet {
		p := *preview
		opts.Preview = &p
	}
	if *output == "-" {
		data, err := c.DownloadFileWithOptions(ctx, chat, *id, opts)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := a.Out.Write(data)
		if err == nil && n != len(data) {
			err = io.ErrShortWrite
		}
		return err
	}
	size, err := c.DownloadToFile(ctx, chat, *id, f, opts)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	// Same-directory linking atomically publishes the complete file and fails
	// if another process created the destination while the download was running.
	if err = os.Link(f.Name(), *output); err != nil {
		return fmt.Errorf("save downloaded file without overwriting: %w", err)
	}
	if *jsonOutput {
		return a.json(struct {
			Path      string `json:"path"`
			Bytes     int64  `json:"bytes"`
			MessageID string `json:"message_id"`
		}{*output, size, *id})
	}
	_, err = fmt.Fprintf(a.Out, "Saved %d bytes to %s\n", size, terminalText(*output))
	return err
}

// parseDownloadSize reads a --max-size value: a whole number of bytes, or one
// followed by a decimal (KB, MB, GB) or binary (KiB, MiB, GiB) unit.
func parseDownloadSize(value string) (int64, error) {
	invalid := errors.New("--max-size needs a whole number with an optional unit (KB, MB, GB, KiB, MiB, or GiB), such as 100MiB")
	digits := strings.TrimRight(value, "BKMGIbkmgi")
	scale, ok := map[string]int64{"": 1, "b": 1, "kb": 1e3, "mb": 1e6, "gb": 1e9, "kib": 1 << 10, "mib": 1 << 20, "gib": 1 << 30}[strings.ToLower(value[len(digits):])]
	if !ok || digits == "" || strings.Trim(digits, "0123456789") != "" {
		return 0, invalid
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || n > messaging.MaxDownloadBytes/scale {
		return 0, errors.New("--max-size cannot be more than 1GiB")
	}
	if n < 1 {
		return 0, errors.New("--max-size must be at least 1 byte")
	}
	return n * scale, nil
}

func (a *App) validateDownloadOutput(output string, jsonOutput bool) error {
	if output != "-" {
		return nil
	}
	if jsonOutput {
		return errors.New("--output - cannot be combined with --json; binary bytes and a JSON summary cannot share stdout")
	}
	if a.StdoutIsTerminal {
		return errors.New("refusing to write binary data to a terminal; use --output PATH or pipe stdout to another command")
	}
	return nil
}
