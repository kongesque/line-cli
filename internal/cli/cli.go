package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/kongesque/line-cli/internal/fault"
	"github.com/kongesque/line-cli/internal/session"
	"github.com/kongesque/line-cli/pkg/line"
)

const help = `Read and send LINE messages from your terminal.

Usage:
  line <command> [options]
  line help <command>

Account commands:
  login       Sign in with a QR code, or --email ADDRESS
  whoami      Show the signed-in account
  logout      Sign out on this device only
  auth        Check or migrate local session storage

Message commands:
  chats       List recent chats (--unread, --search NAME)
  messages    Read a chat (never sends read receipts)
  send        Send text, a file, or an image
  watch       Stream new messages and events as they arrive
  download    Save an image, video, audio, file, or album preview
  read        Mark a chat as read (others see "Read")
  react       Add or remove a reaction
  unsend      Retract a message you sent

People and group commands:
  contacts    Find friends (--search NAME) or look up people (--mid MID)
  members     List a group's members and invitees
  invites     List, accept, or reject group invitations

Setup commands:
  doctor      Diagnose install, storage, sign-in, keys, and clock
  update      Update line-cli (--check to preview)
  completion  Print a shell completion script
  version     Show the installed version
  help        Show help for a command

Global options (put them before the command):
  --read-only          Block sends and other changes; reads still work.
                       Same as LINE_CLI_READ_ONLY=1.
  --error-format json  Print errors to stderr as JSON and never prompt

Examples:
  line chats --unread
  line messages "Alice"
  line send "Alice" --text "Hello!"
  line send "Alice" --file report.pdf
  line --read-only messages CHAT_ID --json

Scripts and agents:
  Add --json for JSON on stdout. Errors and notes go to stderr.
  --json, --stdin, and --error-format json turn prompts off.
  Name chats by ID (add --show-ids to see them). A name must match one chat.
  Each send is attempted once. If it fails, check the chat before resending.
  Exit codes: 0 success, 1 error, 65-78 storage, 130 or 143 interrupted.

Learn more:
  Run line help <command> for its options and examples.
  In a terminal, line asks for anything you leave out. Ctrl-C cancels.
  Docs: ` + docsURL + `
`

type App struct {
	JSONErrors       bool
	readOnly         bool
	errorStage       string
	errorMutation    *fault.Mutation
	Interactive      bool
	StdoutIsTerminal bool
	input            *bufio.Reader
	promptAccount    *promptAccount
	loginSnapshot    *session.LoginSnapshot
	LoginQR          func(context.Context, func(session.QRLoginEvent) error) (*line.Profile, error)
	RenderQR         QRRenderer
	QRTerminal       func() QRTerminal
	Context          context.Context
	WatchLock        func() (func(), error)
	In               io.Reader
	Out              io.Writer
	Err              io.Writer
	Manager          *session.Manager
	Lock             func() (func(), error)
	Password         func() (string, error)
	Continue         func() error
	Version          string
	Distribution     string
	Updater          updater
	NewHeadlessLogin func() (session.LoginStorage, error)
	MigrateHeadless  func(bool) error
	// Getenv reads LINE_CLI_READ_ONLY, PATH, HOME, NO_COLOR, and TERM; nil ignores the
	// environment (tests).
	Getenv func(string) string
	// Executable and LoadKeys default to os.Executable and the Letter Sealing
	// runtime; tests replace them for line doctor.
	Executable func() (string, error)
	LoadKeys   func(map[string]string) error
}

// Run validates command arguments before accessing Keychain or the network.
func (a *App) run(args []string) error {
	a.input, a.promptAccount, a.loginSnapshot = nil, nil, nil
	if len(args) == 0 {
		return a.writeHelp(help)
	}
	command := args[0]
	if command == "--help" || command == "-h" {
		command = "help"
	}
	if command == "--version" {
		command = "version"
	}
	switch command {
	case "update":
		return a.updateCommand(args[1:])
	case "login":
		return a.loginCommand(args[1:])
	case "auth":
		return a.authCommand(args[1:])
	case "download":
		return a.downloadCommand(args[1:])
	case "react", "unsend":
		return a.actionCommand(command, args[1:])
	case "read":
		return a.readCommand(args[1:])
	case "invites":
		return a.invitesCommand(args[1:])
	case "doctor":
		return a.doctorCommand(args[1:])
	case "completion":
		return a.completionCommand(args[1:])
	case "watch":
		return a.watchCommand(args[1:])
	case "members":
		return a.membersCommand(args[1:])
	case "contacts":
		return a.contactsCommand(args[1:])
	case "chats":
		return a.chatCommand(args[1:])
	case "messages", "send":
		return a.messageCommand(command, args[1:])
	case "help":
		return a.helpCommand(args[1:])
	case "version":
		if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
			return a.writeHelp("Usage: line version\n\nShow the installed version. line --version is the same.\n" + docsLine("version"))
		}
		if len(args) != 1 {
			return errors.New("unexpected arguments; run line version --help")
		}
		_, err := fmt.Fprintln(a.Out, "line "+a.Version)
		return err
	case "whoami", "logout":
	default:
		return unknownCommand(command)
	}
	fs := newFlagSet(command)
	var timeout time.Duration
	var jsonOutput bool
	var showIDs bool
	var localOnly bool
	if command == "whoami" {
		fs.DurationVar(&timeout, "timeout", 0, "time limit for the whole command, e.g. 30s; 0 means none")
		fs.BoolVar(&showIDs, "show-ids", false, "show your account ID")
		fs.BoolVar(&jsonOutput, "json", false, "write JSON to stdout")
	} else if command == "logout" {
		fs.BoolVar(&localOnly, "local-only", false, "remove saved credentials on this device without contacting LINE")
		fs.DurationVar(&timeout, "timeout", 15*time.Second, "command deadline for remote revocation, e.g. 15s; 0 disables it")
	}
	h := commandHelp{Command: "whoami", Usage: []string{"line whoami [options]"}, About: "Show the account this device is signed in to.",
		Groups:   []flagGroup{{"Output", []string{"json", "show-ids"}}, {"Request", []string{"timeout"}}},
		Examples: []string{"line whoami", "line whoami --json"}}
	if command == "logout" {
		h = commandHelp{Command: "logout", Usage: []string{"line logout [options]"},
			About:    "Revoke this device's LINE session on LINE's servers and delete saved\ncredentials from this device. Signing out here does not sign out\nyour phone or other devices, and your LINE account stays active.\nUse --local-only to delete local credentials offline.",
			Groups:   []flagGroup{{"Mode", []string{"local-only"}}, {"Request", []string{"timeout"}}},
			Examples: []string{"line logout", "line logout --local-only"}}
	}
	if shown, err := a.parseFlags(fs, h, args[1:]); shown || err != nil {
		return err
	}
	if command == "logout" {
		if err := a.refuseReadOnly("logout"); err != nil {
			return err
		}
	}
	restore, err := a.commandDeadline(timeout)
	if err != nil {
		return err
	}
	defer restore()
	if fs.NArg() != 0 {
		return errors.New("unexpected arguments; run line " + command + " --help")
	}
	unlock, err := a.lock()
	if err != nil {
		return err
	}
	defer unlock()
	if command == "logout" {
		if !localOnly {
			if err := a.Manager.LogoutContext(a.loginContext()); err != nil {
				return fmt.Errorf("could not revoke LINE session remotely: %w; retry or run line logout --local-only to remove local credentials offline", err)
			}
		}
		if err := a.Manager.Store.Delete(); err != nil {
			return err
		}
		if localOnly {
			_, err := fmt.Fprintln(a.Out, "Signed out on this device (local credentials removed without contacting LINE). Your LINE account remains active on your phone.")
			return err
		}
		_, err := fmt.Fprintln(a.Out, "Signed out and revoked this device's LINE session. Your LINE account remains active on your phone.")
		return err
	}

	switch command {
	case "whoami":
		var profile *line.Profile
		err := a.Manager.DoContext(a.loginContext(), func(api session.API) (err error) { profile, err = api.GetProfileContext(a.loginContext()); return })
		if err != nil {
			return err
		}
		if profile == nil {
			return errors.New("LINE returned no profile")
		}
		if jsonOutput {
			return a.json(profile)
		}
		_, err = fmt.Fprintf(a.Out, "Signed in as %s\nSession saved securely on this device.\n", terminalText(profile.DisplayName))
		if err == nil && showIDs {
			_, err = fmt.Fprintf(a.Out, "ID: %s\n", terminalText(profile.Mid))
		}
		return err
	}
	return nil
}

func (a *App) loginEmail(email string, options session.EmailLoginOptions) error {
	if err := a.prepareLogin(); err != nil {
		return err
	}
	password, err := a.Password()
	if err != nil {
		return err
	}
	unlock, err := a.lock()
	if err != nil {
		return err
	}
	defer unlock()
	if err := a.Manager.CheckLogin(a.loginContext(), a.loginSnapshot); err != nil {
		return err
	}
	profile, err := a.Manager.EmailLoginContext(a.loginContext(), email, password, options, func(pin string, wait bool) error {
		if pin != "" {
			fmt.Fprintf(a.Err, "Open LINE on your phone and enter PIN: %s\n", terminalText(pin))
		} else {
			fmt.Fprintln(a.Err, "Open LINE on your phone and approve this login.")
		}
		if wait {
			return a.Continue()
		}
		fmt.Fprintln(a.Err, "Waiting for phone verification…")
		return nil
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(a.Out, "Signed in as %s. Session saved securely.\nNext: line chats\n", terminalText(profile.DisplayName))
	return err
}

func (a *App) loginContext() context.Context {
	if a.Context != nil {
		return a.Context
	}
	return context.Background()
}

func (a *App) prepareLogin() error {
	if a.loginSnapshot != nil {
		return nil
	}
	unlock, err := a.lock()
	if err != nil {
		return err
	}
	defer unlock()
	a.loginSnapshot, err = a.Manager.PrepareLogin(a.loginContext())
	return err
}

func (a *App) json(value any) error {
	enc := json.NewEncoder(a.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

// Chat deliberately excludes LastMessages: this command lists conversations
// without presenting encrypted message payloads as if they were decoded text.
type Chat struct {
	UnreadKnown bool        `json:"-"`
	ID          string      `json:"id"`
	Type        int         `json:"type"`
	UnreadCount json.Number `json:"unread_count"`
	Name        string      `json:"name,omitempty"`
	UpdatedAt   int64       `json:"updated_at,omitempty"`
}

func (a *App) chatBoxes(active, recent bool) ([]Chat, error) {
	result := make([]Chat, 0)
	seen := make(map[string]bool)
	cursors := make(map[string]bool)
	options := line.MessageBoxesOptions{MessageBoxCountLimit: 100, WithUnreadCount: true, ActiveOnly: active}
	if recent {
		options.LastMessagesPerMessageBoxCount = 1
	}
	for {
		var response *line.MessageBoxesResponse
		if err := a.Manager.DoContext(a.loginContext(), func(api session.API) (err error) {
			response, err = api.GetMessageBoxesContext(a.loginContext(), options)
			return
		}); err != nil {
			return nil, err
		}
		if response == nil {
			return nil, errors.New("LINE returned an empty chat response")
		}
		for _, box := range response.MessageBoxes {
			if !seen[box.ID] {
				unread := box.UnreadCount
				if unread == "" {
					unread = "0"
				}
				chat := Chat{UnreadKnown: box.UnreadCount != "", ID: box.ID, Type: box.MidType, UnreadCount: unread}
				if recent {
					if box.LastDeliveredMessageID != nil {
						chat.UpdatedAt, _ = box.LastDeliveredMessageID.DeliveredTime.Int64()
					}
					for _, message := range box.LastMessages {
						ts, _ := message.CreatedTime.Int64()
						chat.UpdatedAt = max(chat.UpdatedAt, ts)
					}
				}
				result = append(result, chat)
				seen[box.ID] = true
			}
		}
		if !response.HasNext {
			return result, nil
		}
		if len(response.MessageBoxes) == 0 {
			return nil, errors.New("LINE chat pagination returned an empty page before completion")
		}
		next := response.MessageBoxes[len(response.MessageBoxes)-1].ID
		if next == "" || cursors[next] {
			return nil, errors.New("LINE chat pagination did not advance; retry the command")
		}
		cursors[next] = true
		options.MinChatID = next
	}
}

// LINE names are untrusted text. Prevent terminal escape/control injection while
// preserving Unicode names; JSON output retains the original data, escaped.
func terminalText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

// helpCommand prints the overview, or one command's help: line help COMMAND.
func (a *App) helpCommand(args []string) error {
	if len(args) == 0 {
		return a.writeHelp(help)
	}
	switch args[0] {
	case "help", "--help", "-h":
		if len(args) == 1 {
			return a.writeHelp("Usage: line help [COMMAND [SUBCOMMAND]]\n\nShow the command overview, or one command's options and examples.\n\nExamples:\n  line help\n  line help send\n  line help auth status\n")
		}
	}
	if len(args) > 2 || strings.HasPrefix(args[0], "-") {
		return errors.New("unexpected arguments; use line help COMMAND")
	}
	name := args[0]
	if !slices.Contains(commandNames(completionSpec()), name) {
		return unknownCommand(name)
	}
	return a.run(append(append([]string{}, args...), "--help"))
}

func unknownCommand(command string) error {
	if strings.HasPrefix(command, "-") {
		name := strings.TrimLeft(command, "-")
		if best := closest(name, []string{"error-format", "read-only", "help", "version"}); best != "" {
			return fmt.Errorf("unknown global option %s; did you mean --%s? Run line help", safeWord(command), best)
		}
		return fmt.Errorf("unknown global option %s; global options are --error-format and --read-only. Run line help", safeWord(command))
	}
	if best := closest(command, commandNames(completionSpec())); best != "" {
		return fmt.Errorf("unknown command %q; did you mean line %s? Run line help", safeWord(command), best)
	}
	return fmt.Errorf("unknown command %q; run line help", safeWord(command))
}
