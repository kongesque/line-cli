package cli

import (
	"strings"
	"testing"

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
		{"default", nil, "", line.TransportChrome, true},
		{"flag", []string{"--transport", "legy"}, "", line.TransportLEGY, true},
		{"environment", nil, "legy", line.TransportLEGY, true},
		{"flag overrides environment", []string{"--transport", "chrome"}, "legy", line.TransportChrome, true},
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
