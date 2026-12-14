package line

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	SSEEventOpen          = "open"
	SSEEventPing          = "ping"
	SSEEventReconnect     = "reconnect"
	SSEEventTalkException = "talkException"
)

// NewSSETalkException wraps an SSE talkException payload in LINE's standard
// gateway 10051 RESPONSE_ERROR envelope so auth/logout/refresh classifiers
// treat it identically to RPC TalkExceptions without exposing raw server bodies.
func NewSSETalkException(data string) error {
	trimmed := strings.TrimSpace(data)
	if trimmed != "" {
		var existing struct {
			Code int             `json:"code"`
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal([]byte(trimmed), &existing) == nil && existing.Code == 10051 && len(existing.Data) > 0 {
			return &ResponseError{Status: http.StatusOK, code: 10051, body: trimmed}
		}
	}

	var rawMap map[string]any
	if trimmed != "" && json.Unmarshal([]byte(trimmed), &rawMap) == nil && rawMap != nil {
		if name, ok := rawMap["name"].(string); !ok || strings.TrimSpace(name) == "" {
			rawMap["name"] = "TalkException"
		}
	} else {
		rawMap = map[string]any{
			"name":   "TalkException",
			"reason": trimmed,
		}
	}
	payload, err := json.Marshal(struct {
		Code    int            `json:"code"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}{
		Code:    10051,
		Message: "RESPONSE_ERROR",
		Data:    rawMap,
	})
	if err != nil {
		return &ResponseError{Status: http.StatusOK, code: 10051}
	}
	return &ResponseError{Status: http.StatusOK, code: 10051, body: string(payload)}
}

// sseHTTPClient is a dedicated HTTP client for SSE connections with no timeout.
// Reused across reconnects to avoid allocating a new transport pool each time.
var sseHTTPClient = &http.Client{}

var ErrSSEIdleTimeout = errors.New("SSE idle timeout")

const maxSSEErrorBodyBytes = maxErrorResponseBytes

// LINE advertises a 140s polling timeout. The extra 10s lets a normal
// server-driven close arrive before the client declares the stream idle.
const defaultSSEIdleTimeout = 150 * time.Second

var sseIdleTimeout = defaultSSEIdleTimeout

// ListenSSE connects to the Event Stream and blocks
func (c *Client) ListenSSE(ctx context.Context, localRev int64, callback func(event, data string)) error {
	if c.legy() {
		return c.legyListen(ctx, localRev, callback)
	}
	q := url.Values{}
	q.Set("localRev", strconv.FormatInt(localRev, 10))
	q.Set("version", ExtensionVersion)
	q.Set("lastPartialFullSyncs", "{}")
	q.Set("language", "en_US")

	fullURL := fmt.Sprintf("https://line-chrome-gw.line-apps.com/api/operation/receive?%s", q.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	if c.AccessToken != "" {
		req.Header.Set("x-line-access", c.AccessToken)
		req.Header.Set("Cookie", fmt.Sprintf("lct=%s", c.AccessToken))
	}

	resp, err := doLINERequest(sseHTTPClient, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, readErr := readBounded(resp.Body, maxSSEErrorBodyBytes)
		if readErr != nil {
			return readErr
		}
		if bodyText := strings.TrimSpace(string(body)); bodyText != "" {
			return fmt.Errorf("SSE error: %d: %s", resp.StatusCode, bodyText)
		}
		return fmt.Errorf("SSE error: %d", resp.StatusCode)
	}

	reader := bufio.NewReader(resp.Body)
	idleTimeout := sseIdleTimeout
	var idleTimedOut atomic.Bool
	var idleTimer *time.Timer
	if idleTimeout > 0 {
		idleTimer = time.AfterFunc(idleTimeout, func() {
			idleTimedOut.Store(true)
			_ = resp.Body.Close()
		})
		defer idleTimer.Stop()
	}
	stopContextClose := context.AfterFunc(ctx, func() {
		_ = resp.Body.Close()
	})
	defer stopContextClose()

	callback(SSEEventOpen, "")
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}

	var currentEvent string
	var dataLines []string
	eventBytes, eventLines := 0, 0

	flush := func() {
		if len(dataLines) == 0 && currentEvent == "" {
			return
		}
		data := strings.Join(dataLines, "\n")
		eventType := currentEvent
		if eventType == "" {
			eventType = "operation"
		}
		if data != "" && data != "null" {
			callback(eventType, data)
		} else if eventType == SSEEventPing || eventType == SSEEventReconnect || eventType == SSEEventOpen {
			callback(eventType, "")
		}
		currentEvent = ""
		dataLines = nil
	}

	for {
		lineBytes, err := readSSELine(reader)
		if err != nil {
			if idleTimedOut.Load() {
				return fmt.Errorf("%w after %s", ErrSSEIdleTimeout, idleTimeout)
			}
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if idleTimer != nil {
			idleTimer.Reset(idleTimeout)
		}

		line := strings.TrimRight(string(lineBytes), "\r\n")
		if line == "" {
			flush()
			eventBytes, eventLines = 0, 0
			continue
		}

		eventBytes += len(lineBytes)
		eventLines++
		if eventBytes > maxSSEEventBytes || eventLines > maxSSEEventLines {
			return &ResponseLimitError{Limit: maxSSEEventBytes}
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		field := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch field {
		case "event":
			currentEvent = value
		case "data":
			// data may be multi-line
			dataLines = append(dataLines, value)
		default:
			// ignore other fields for now
		}
	}
}
