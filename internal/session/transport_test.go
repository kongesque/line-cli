package session

import (
	"context"
	"strings"
	"testing"

	"github.com/kongesque/line-cli/pkg/line"
)

// transportAPI records the transport ClientFor selects.
type transportAPI struct {
	*fakeAPI
	transports *[]line.Transport
}

func (a transportAPI) SetTransport(t line.Transport) { *a.transports = append(*a.transports, t) }

func TestLEGYLoginSavesTransportAndSkipsChromeCredentials(t *testing.T) {
	s := &memoryStore{state: emailCertState()} // a LINE for Chrome session
	f := &fakeAPI{loginResults: []*line.LoginResult{{Verifier: "v"}}, waitResult: &line.LoginResult{
		TokenV3IssueResult: &line.TokenV3IssueResult{AccessToken: "legy-token", RefreshToken: "r"},
		EncryptedKeyChain:  "chain", E2EEPublicKey: "pub",
	}}
	m := testManager(s, f)
	var transports []line.Transport
	m.NewClient = func(string) API { return transportAPI{f, &transports} }
	m.LoginTransport = line.TransportLEGY
	m.CheckSavedKeys = func(context.Context, API, string, map[string]string) error {
		t.Fatal("Chrome keys were considered for a LEGY login")
		return nil
	}
	exported := 0
	m.ExportKeys = func(context.Context, API, *line.LoginResult) (map[string]string, error) {
		exported++
		return map[string]string{"9": "legy-key"}, nil
	}
	if _, err := m.Login("a@example.com", "pw", func(string, bool) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if strings.Join(f.loginCerts, ",") != "" {
		t.Fatalf("Chrome certificate sent to LEGY: %q", f.loginCerts)
	}
	if s.state.Transport != line.TransportLEGY || s.state.AccessToken != "legy-token" || s.state.ExportedKeys["9"] != "legy-key" || exported != 1 {
		t.Fatalf("state = %+v", s.state)
	}
	for _, tr := range transports {
		if tr != line.TransportLEGY {
			t.Fatalf("login used transport %q", tr)
		}
	}

	// Later commands use the saved transport.
	transports = nil
	if err := m.Do(func(API) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if len(transports) != 1 || transports[0] != line.TransportLEGY {
		t.Fatalf("command transports = %v", transports)
	}
}

func TestChromeLoginDoesNotReuseLEGYCredentials(t *testing.T) {
	prior := emailCertState()
	prior.Transport = line.TransportLEGY
	s := &memoryStore{state: prior}
	f := &fakeAPI{loginResults: []*line.LoginResult{certTokenOnly()}}
	m := testManager(s, f)
	m.CheckSavedKeys = func(context.Context, API, string, map[string]string) error {
		t.Fatal("LEGY keys were considered for a Chrome login")
		return nil
	}
	_, err := m.Login("a@example.com", "pw", func(string, bool) error { return nil })
	if err == nil || s.saves != 0 {
		t.Fatalf("err = %v, saves = %d", err, s.saves)
	}
	if strings.Join(f.loginCerts, ",") != "" {
		t.Fatalf("LEGY certificate sent to Chrome: %q", f.loginCerts)
	}
}

// versionAPI records the LEGY app version ClientFor applies.
type versionAPI struct {
	transportAPI
	versions *[]string
}

func (a versionAPI) SetLEGYAppVersion(v string) { *a.versions = append(*a.versions, v) }

func TestClientForAppliesLEGYAppVersionOnlyToLEGY(t *testing.T) {
	var transports []line.Transport
	var versions []string
	m := testManager(&memoryStore{}, &fakeAPI{})
	m.NewClient = func(string) API { return versionAPI{transportAPI{&fakeAPI{}, &transports}, &versions} }
	m.ClientFor("t", line.TransportLEGY)
	m.LEGYAppVersion = "26.7.1"
	m.ClientFor("t", line.TransportChrome)
	m.ClientFor("t", line.TransportLEGY)
	if strings.Join(versions, ",") != "26.7.1" {
		t.Fatalf("versions = %v", versions)
	}
}
