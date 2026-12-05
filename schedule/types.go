// Package schedule starts durable agent or host work from code-defined cron jobs.
package schedule

import (
	"context"
	"encoding/json"
	"time"

	"github.com/mark3labs/bonnie/channel"
	"github.com/mark3labs/bonnie/runtime"
)

// Definition declares a job. Exactly one of Prompt, Prepare, and Run is required.
// Prepare and Run execute on the host, not in the agent sandbox. Both must be
// safe to repeat if the process stops before their results are saved. Use the
// stable Fire.ID to prevent repeated external effects.
// Run starts no agent dispatches. A nil error completes the occurrence; an
// error fails it. Prepare returning no dispatches skips the occurrence.
// CatchUp accepts "skip" (default) or "latest". Overlap accepts "skip"
// (default) or "allow". Waiting runs count as unfinished work.
type Definition struct {
	Name        string                                          `json:"name"`
	Cron        string                                          `json:"cron"`
	TimeZone    string                                          `json:"time_zone,omitempty"`
	Revision    string                                          `json:"revision,omitempty"`
	Prompt      string                                          `json:"-"`
	Destination Destination                                     `json:"destination"`
	Prepare     func(context.Context, Fire) ([]Dispatch, error) `json:"-"`
	Run         func(context.Context, Fire) error               `json:"-"`
	CatchUp     string                                          `json:"catch_up,omitempty"`
	Overlap     string                                          `json:"overlap,omitempty"`
}

// Destination selects a mounted tracked channel. An empty Channel starts
// a background run. Target must be JSON-serializable. On replay, targets
// are decoded into generic JSON values; adapters must accept this shape.
type Destination struct {
	Channel string `json:"channel,omitempty"`
	Target  any    `json:"target,omitempty"`
}

// Dispatch is a prepared turn. Key must be unique within its occurrence.
// Files are not supported for scheduled dispatches in this release.
type Dispatch struct {
	Key         string             `json:"key"`
	Input       runtime.Input      `json:"input"`
	Destination Destination        `json:"destination"`
	Auth        *channel.Principal `json:"auth,omitempty"`
}

// Fire identifies an occurrence. ID is stable across retries.
type Fire struct {
	Name        string    `json:"name"`
	ID          string    `json:"id"`
	ScheduledAt time.Time `json:"scheduled_at"`
	Kind        string    `json:"kind"`
}

// State describes an occurrence, not a conversation's lifetime.
type State string

const (
	// Pending means preparation or the host callback result has not been saved.
	Pending State = "pending"
	// Running means work or delivery is unfinished.
	Running State = "running"
	// Waiting means at least one run needs external input.
	Waiting State = "waiting"
	// Completed means the host callback succeeded, or all dispatched turns
	// and initial deliveries finished.
	Completed State = "completed"
	// Failed means preparation or execution failed. A saved failure is not retried.
	Failed State = "failed"
	// Skipped means overlap policy or preparation produced no work.
	Skipped State = "skipped"
)

// Work is the saved execution and delivery state of one dispatch.
// Delivery is at least once: a crash after a successful post can repeat it.
type Work struct {
	Dispatch  Dispatch                `json:"dispatch"`
	Receipt   channel.DispatchReceipt `json:"receipt"`
	Reserved  bool                    `json:"reserved"`
	Result    *runtime.Run            `json:"result,omitempty"`
	Delivered bool                    `json:"delivered"`
	Error     string                  `json:"error,omitempty"`
	RetryAt   time.Time               `json:"retry_at,omitzero"`
	Attempts  int                     `json:"attempts,omitempty"`
}

// UnmarshalJSON reads a saved Work. Releases through v0.39.0 could save a
// failed run with its error value, which encodes as a JSON object and cannot
// be decoded. The value is dropped here so those journals still load; the
// occurrence's Error holds the message.
func (w *Work) UnmarshalJSON(data []byte) error {
	type plain Work
	aux := struct {
		*plain
		Result json.RawMessage `json:"result,omitempty"`
	}{plain: (*plain)(w)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	w.Result = nil
	if len(aux.Result) == 0 || string(aux.Result) == "null" {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(aux.Result, &fields); err != nil {
		return err
	}
	delete(fields, "Err")
	result, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	w.Result = &runtime.Run{}
	return json.Unmarshal(result, w.Result)
}

// Occurrence is an append-only snapshot of a schedule firing.
// Prepared means dispatches or a successful host callback result were saved.
type Occurrence struct {
	Fire     Fire   `json:"fire"`
	Revision string `json:"revision,omitempty"`
	State    State  `json:"state"`
	Work     []Work `json:"work,omitempty"`
	Prepared bool   `json:"prepared"`
	Error    string `json:"error,omitempty"`
}
