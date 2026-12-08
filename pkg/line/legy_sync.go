package line

// LEGY operation stream. The gateway's SSE stream is replaced by /SYNC4
// long polls (evex-dev/linejs polling/mod.ts; beeper/line PR #372 Sync),
// emitted through the same ListenSSE callback events.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/kongesque/line-cli/pkg/thrift"
)

const (
	legySyncBatch = 100
	// LEGY holds a sync call until operations arrive or its own timeout.
	legySyncTimeout = 180 * time.Second
)

// legySyncIdleDelay paces polls that made no progress, so a server that
// answers at once cannot make watch spin (evex-dev/linejs#223).
var legySyncIdleDelay = time.Second

func (c *Client) legySyncClient() *http.Client {
	client := http.Client{}
	if c.HTTPClient != nil {
		client = *c.HTTPClient
	}
	client.Timeout = legySyncTimeout
	return &client
}

// legyListen polls /SYNC4 until ctx ends or a call fails. Each reply emits
// fullSync and operation events in revision order, then a ping.
func (c *Client) legyListen(ctx context.Context, localRev int64, callback func(event, data string)) error {
	schema, err := loadLEGYSchema()
	if err != nil {
		return err
	}
	method := schema.methods["SyncService/sync"]
	rev, globalRev, individualRev := localRev, int64(0), int64(0)
	opened := false
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		reply, err := c.callLEGY(ctx, legyCall{
			path:   legySyncPath,
			method: "sync",
			client: c.legySyncClient(),
			fields: []thrift.Field{{ID: 1, Type: thrift.TypeStruct, Value: []thrift.Field{
				{ID: 1, Type: thrift.TypeI64, Value: rev},
				{ID: 2, Type: thrift.TypeI32, Value: int32(legySyncBatch)},
				{ID: 3, Type: thrift.TypeI64, Value: globalRev},
				{ID: 4, Type: thrift.TypeI64, Value: individualRev},
			}}},
		}, "TalkException")
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			// A non-authentication TalkException ends the stream the way the
			// gateway's talkException event does; authentication failures
			// (HTTP 401) return directly for recovery.
			var response *ResponseError
			if errors.As(err, &response) && response.Status == http.StatusBadRequest && response.code == 10051 {
				callback(SSEEventTalkException, response.body)
				return nil
			}
			return err
		}
		if !opened {
			opened = true
			callback(SSEEventOpen, "")
		}
		decoded, err := fromThrift(method.result, reply.Struct(0), "sync")
		if err != nil {
			return requestFailure("response_decode", err)
		}
		raw, _ := json.Marshal(decoded)
		var res struct {
			OperationResponse struct {
				Operations       []json.RawMessage                  `json:"operations"`
				GlobalEvents     struct{ LastRevision json.Number } `json:"globalEvents"`
				IndividualEvents struct{ LastRevision json.Number } `json:"individualEvents"`
			} `json:"operationResponse"`
			FullSyncResponse *struct {
				NextRevision json.Number `json:"nextRevision"`
			} `json:"fullSyncResponse"`
		}
		if err := json.Unmarshal(raw, &res); err != nil {
			return requestFailure("response_decode", err)
		}
		start := rev
		progressed := len(res.OperationResponse.Operations) > 0
		if fs := res.FullSyncResponse; fs != nil {
			if next, err := fs.NextRevision.Int64(); err == nil && next > rev {
				rev, progressed = next, true
				callback("fullSync", `{"nextRevision":"`+strconv.FormatInt(next, 10)+`"}`)
			}
		}
		if n, err := res.OperationResponse.GlobalEvents.LastRevision.Int64(); err == nil && n > 0 {
			globalRev = n
		}
		if n, err := res.OperationResponse.IndividualEvents.LastRevision.Int64(); err == nil && n > 0 {
			individualRev = n
		}
		for _, op := range res.OperationResponse.Operations {
			var head struct {
				Revision json.Number `json:"revision"`
			}
			if json.Unmarshal(op, &head) != nil {
				return requestFailure("response_decode", errors.New("invalid operation"))
			}
			if n, err := head.Revision.Int64(); err == nil && n > rev {
				rev = n
			}
			callback("operation", string(op))
			if ctx.Err() != nil {
				return ctx.Err()
			}
		}
		callback(SSEEventPing, "")
		if !progressed || rev == start {
			timer := time.NewTimer(legySyncIdleDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
}
