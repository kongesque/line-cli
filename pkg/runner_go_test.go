package line

import (
	"errors"
	"testing"
)

func TestGoRunnerLoginKeyLease(t *testing.T) {
	r := NewGoRunner()
	lease, err := r.BeginQRLoginKey()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.BeginQRLoginKey(); !errors.Is(err, ErrLoginKeyBusy) {
		t.Fatalf("second lease: %v", err)
	}
	if _, err := r.GenerateE2EESecret(); !errors.Is(err, ErrLoginKeyBusy) {
		t.Fatalf("email key during QR lease: %v", err)
	}
	first, err := lease.Generate()
	if err != nil {
		t.Fatal(err)
	}
	second, err := lease.Generate()
	if err != nil || second == first {
		t.Fatal("Generate did not replace the login key")
	}
	if err := lease.Close(); err != nil || lease.Close() != nil {
		t.Fatal("Close is not idempotent")
	}
	if _, err := lease.Generate(); !errors.Is(err, ErrQRLoginKeyClosed) {
		t.Fatalf("closed lease: %v", err)
	}
	if _, err := r.GenerateConfirmHash("AAAA", "AAAA"); err == nil {
		t.Fatal("confirm hash without a login key")
	}
	if _, err := r.GenerateE2EESecret(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.BeginQRLoginKey(); !errors.Is(err, ErrLoginKeyBusy) {
		t.Fatal("QR lease replaced an email login key")
	}
	if err := r.ClearLoginKey(); err != nil {
		t.Fatal(err)
	}
}
