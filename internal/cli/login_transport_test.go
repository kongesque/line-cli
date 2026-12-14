package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/kongesque/line-cli/internal/session"
	"github.com/kongesque/line-cli/pkg/line"
)

func TestLoginTransportSelection(t *testing.T) {
	for _, tt := range []struct {
		name  string
		args  []string
		env   string
		want  line.Transport
		legal bool
	}{
		{"default", nil, "", line.TransportLEGY, true},
		{"flag", []string{"--transport", "chrome"}, "", line.TransportChrome, true},
		{"environment", nil, "chrome", line.TransportChrome, true},
		{"flag overrides environment", []string{"--transport", "legy"}, "chrome", line.TransportLEGY, true},
		{"blank environment", nil, "  ", line.TransportLEGY, true},
		{"blank flag", []string{"--transport", " "}, "", line.TransportLEGY, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a, _, _, diagnostics, calls, _ := qrApp(t, "")
			a.Getenv = func(name string) string {
				if name == "LINE_CLI_TRANSPORT" {
					return tt.env
				}
				return ""
			}
			if err := a.Run(append([]string{"login", "--qr-url"}, tt.args...)); err != nil {
				t.Fatal(err)
			}
			if *calls != 1 || a.Manager.LoginTransport != tt.want {
				t.Fatalf("calls=%d transport=%q", *calls, a.Manager.LoginTransport)
			}
			legyNote := strings.Contains(diagnostics.String(), "secondary Android")
			if legyNote != (tt.want == line.TransportLEGY) {
				t.Fatalf("login note = %q", diagnostics.String())
			}
		})
	}
}

func TestLoginReplacementPromptNamesTransportSession(t *testing.T) {
	for _, tt := range []struct {
		transport string
		want      string
		absent    string
	}{
		{"chrome", "replace the active LINE Chrome-style session", "secondary-device session"},
		{"legy", "sign out another LINE secondary-device session", "Chrome-style session"},
	} {
		t.Run(tt.transport, func(t *testing.T) {
			a, _, _, diagnostics, calls, _ := qrApp(t, "\n")
			a.Manager.Store = &testStore{state: &session.State{AccessToken: "old", Generation: "old", MID: "old"}}
			if err := a.Run([]string{"login", "--transport", tt.transport}); err != nil {
				t.Fatal(err)
			}
			if *calls != 0 {
				t.Fatalf("declined replacement still logged in: calls=%d", *calls)
			}
			got := diagnostics.String()
			if !strings.Contains(got, tt.want) || strings.Contains(got, tt.absent) {
				t.Fatalf("prompt = %q", got)
			}
		})
	}
}

func TestLEGYAppVersionEnvironment(t *testing.T) {
	env := func(value string) func(string) string {
		return func(name string) string {
			if name == LEGYAppVersionEnv {
				return value
			}
			return ""
		}
	}
	a, _, _, _, calls, _ := qrApp(t, "")
	a.Getenv = env("26.6.2\tiOS")
	a.Lock = func() (func(), error) { t.Fatal("invalid app version took the session lock"); return nil, nil }
	a.Manager.NewClient = func(string) session.API { t.Fatal("invalid app version reached a client"); return nil }
	err := a.Run([]string{"--error-format=json", "whoami", "--json"})
	var machine *MachineError
	if !errors.As(err, &machine) || machine.Detail.Code != "invalid_arguments" || machine.Detail.Stage != "validation" {
		t.Fatalf("err = %v", err)
	}
	if *calls != 0 {
		t.Fatal("invalid app version logged in")
	}

	a, _, _, _, _, _ = qrApp(t, "")
	a.Getenv = env("26.7.1")
	if err := a.Run([]string{"login", "--qr-url", "--transport", "legy"}); err != nil {
		t.Fatal(err)
	}
	if a.Manager.LEGYAppVersion != "26.7.1" {
		t.Fatalf("LEGYAppVersion = %q", a.Manager.LEGYAppVersion)
	}
	a.Getenv = env("")
	if err := a.Run([]string{"version"}); err != nil || a.Manager.LEGYAppVersion != "" {
		t.Fatalf("unset variable kept %q (%v)", a.Manager.LEGYAppVersion, err)
	}
}
