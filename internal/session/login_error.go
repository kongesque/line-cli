package session

import (
	"context"
	"errors"
	"fmt"

	gen "github.com/kongesque/line-cli/pkg"
	"github.com/kongesque/line-cli/pkg/line"
)

type LoginStage string

const (
	LoginLocal         LoginStage = "local"
	LoginBeforeScan    LoginStage = "before_scan"
	LoginCertificate   LoginStage = "certificate"
	LoginPhoneApproval LoginStage = "phone_approval"
	LoginFinal         LoginStage = "final"
	LoginSetup         LoginStage = "setup"
	LoginSave          LoginStage = "save"
)

// LoginError tracks remote and local outcomes independently. Its text never
// includes the underlying error, which can contain remote response data.
type LoginError struct {
	Stage         LoginStage
	Dispatched    bool
	Approved      bool
	SaveUncertain bool
	// Transport is the endpoint the login used; it selects which kind of
	// existing LINE session the login may have displaced.
	Transport line.Transport
	cause     error
}

func (e *LoginError) Unwrap() error { return e.cause }

func (e *LoginError) Error() string {
	displaced := " LINE may already have replaced the previous Chrome-style session."
	if e.Transport == line.TransportLEGY {
		displaced = " LINE may already have signed out another secondary-device session."
	}
	if !e.Dispatched && errors.Is(e.cause, context.Canceled) {
		return "Cancelled. Your saved session was not changed."
	}
	if e.Stage == LoginLocal {
		return "Login could not start. LINE was not contacted. Check local session storage with line auth status --check, then retry."
	}
	if e.SaveUncertain {
		return "Local storage changed, but persistence across a crash is uncertain. Run line auth status --check for local storage diagnostics." + displaced
	}
	if e.Stage == LoginSave {
		return "LINE approved login, but this device could not save the new session. Run line auth status --check for local storage diagnostics." + displaced
	}
	if e.Approved {
		if errors.Is(e.cause, ErrSavedKeysNotCurrent) {
			return "LINE accepted this device's saved certificate but sent no Letter Sealing keys, and the saved keys are not the account's current keys. The new session was not saved." + displaced +
				" Run line login --email you@example.com --require-pin to verify with a PIN and get fresh keys."
		}
		var metadata *line.QRMetadataError
		if errors.As(e.cause, &metadata) {
			// Diagnostic holds only fixed words and a count, never server text.
			return "LINE approved login, but returned no usable Letter Sealing keys. The new session was not saved." + displaced +
				" Retrying QR login can replace it again. If this account has an email and password, use line login --email you@example.com." +
				" Diagnostic: qrCodeLoginV2 metadata (" + metadata.Diagnostic() + ")."
		}
		message := "LINE approved login, but local setup failed. The new session was not saved." + displaced
		var keychain *gen.KeyChainError
		if errors.As(e.cause, &keychain) {
			// Diagnostic holds only fixed words and counts, never key data or IDs.
			message += " Retrying can sign it out again. Diagnostic: login keychain (" + keychain.Diagnostic() + ")."
		}
		return message
	}
	if e.Dispatched {
		return "Login's outcome could not be confirmed. Your saved session was not changed." + displaced
	}
	if e.Stage == LoginCertificate {
		message := "QR certificate verification failed. PIN fallback is not available for this response. Your saved session was not changed. Close the phone prompt and use line login --email you@example.com."
		var response *line.QRServiceError
		if errors.As(e.cause, &response) {
			// Only numeric fields and safe uppercase enum tokens are displayed.
			// Never format arbitrary server text or method/name strings.
			message += fmt.Sprintf(" Diagnostic: verifyCertificate (HTTP %d, gateway %d, status %d", response.HTTPStatus, response.Code, response.StatusCode)
			if response.ServiceCode != nil {
				message += fmt.Sprintf(", service %d", *response.ServiceCode)
			}
			if reason := response.Detail.SafeReason(); reason != "" {
				message += ", reason " + reason
			}
			message += ")."
		}
		return message
	}
	if e.Stage == LoginPhoneApproval {
		message := "Phone approval could not be confirmed. Your saved session was not changed. Wait for the phone prompt to close, then retry line login."
		var response *line.QRServiceError
		if errors.As(e.cause, &response) {
			message += fmt.Sprintf(" Diagnostic: checkPinCodeVerified (HTTP %d, gateway %d, status %d", response.HTTPStatus, response.Code, response.StatusCode)
			if response.ServiceCode != nil {
				message += fmt.Sprintf(", service %d", *response.ServiceCode)
			}
			if reason := response.Detail.SafeReason(); reason != "" {
				message += ", reason " + reason
			}
			message += ")."
		}
		return message
	}
	if errors.Is(e.cause, line.ErrQRCodeExpired) && e.Stage == LoginBeforeScan {
		return "QR login expired after 3 attempts. Your saved session was not changed. Retry line login, or use line login --email you@example.com."
	}
	return "QR login did not complete. Your saved session was not changed. Retry line login."
}
