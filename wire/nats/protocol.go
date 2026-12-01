// Package nats defines the task protocol that channel/nats serves and
// client/nats speaks: the JSON messages, the subject rules, and the stream
// names. Like package wire, it does not import the executor, the journal, or a
// server channel, so a client that imports it stays small.
//
// The raw protocol is JSON: version 1 Task on the task subject, Result on the
// result subject, and Answer on the answer subject plus "." plus the agent ID.
// Status and control use StatusEvent, StatusRequest, and Status.
package nats

import (
	"time"

	"github.com/mark3labs/bonnie/wire"
)

// Task starts one independent run. Context is journalled separately from Text.
type Task struct {
	// Version is 1 in JetStream. Core also accepts legacy version 0.
	Version int      `json:"version,omitempty"`
	TaskID  string   `json:"task_id"`
	Text    string   `json:"text"`
	Context []string `json:"context,omitempty"`
}

// Answer resumes a waiting task at the specified suspension.
type Answer struct {
	// Version is 1 in JetStream. MessageID is a stable answer identity.
	Version   int    `json:"version,omitempty"`
	MessageID string `json:"message_id,omitempty"`
	// RunID and AgentID select the waiting attempt in JetStream.
	RunID      string               `json:"run_id,omitempty"`
	AgentID    string               `json:"agent_id,omitempty"`
	TaskID     string               `json:"task_id"`
	ToolCallID string               `json:"tool_call_id"`
	Responses  []wire.InputResponse `json:"responses"`
}

// Result is one task outcome or a rejected message. Error is set on failure.
// Malformed JSON can produce a result with no task_id or run_id.
type Result struct {
	// Version is 1 in JetStream. AttemptID identifies the independent task
	// attempt and stays the same when an answer resumes that attempt.
	Version   int    `json:"version,omitempty"`
	AttemptID string `json:"attempt_id,omitempty"`
	AgentID   string `json:"agent_id,omitempty"`
	// AnswerSubject is the agent route. Clients must check it against their
	// configured answer base before publishing an answer.
	AnswerSubject string               `json:"answer_subject,omitempty"`
	TaskID        string               `json:"task_id"`
	RunID         string               `json:"run_id,omitempty"`
	State         wire.RunState        `json:"state,omitempty"`
	Response      string               `json:"response,omitempty"`
	Suspend       *wire.SuspendRequest `json:"suspend,omitempty"`
	Error         string               `json:"error,omitempty"`
}

// Target selects an exact attempt on its owning agent. All fields are required.
type Target struct {
	TaskID    string `json:"task_id"`
	AttemptID string `json:"attempt_id"`
	RunID     string `json:"run_id"`
	AgentID   string `json:"agent_id"`
}

// StatusEvent reports durable acceptance or a journalled run-state change.
// Delivery is at least once. EventID is stable across publication retries.
// Seq is a per-run journal cursor; acceptance uses zero. No agent activity,
// prompts, tool arguments, or response text are included.
type StatusEvent struct {
	Version int `json:"version"`
	Target
	EventID string        `json:"event_id"`
	Type    string        `json:"type"`
	Seq     int           `json:"seq"`
	Time    time.Time     `json:"time"`
	State   wire.RunState `json:"state"`
}

// StatusRequest queries an exact attempt. Queries use NATS request/reply.
type StatusRequest struct {
	Version int `json:"version"`
	Target
	// TurnID optionally scopes cancellation to the observed turn.
	TurnID string `json:"turn_id,omitempty"`
}

// CancelRequest requests cancellation of an active or parked turn. It cannot
// undo external effects. Finished runs are harmless no-ops.
type CancelRequest = StatusRequest

// Status is a current attempt snapshot. Active means this process is executing
// it; a saved running state with Active false is interrupted, not proof of work.
// Error reports a rejected query or command. CancelRequested is not completion.
type Status struct {
	Version int `json:"version"`
	Target
	State           wire.RunState        `json:"state,omitempty"`
	Active          bool                 `json:"active"`
	Seq             int                  `json:"seq"`
	Suspend         *wire.SuspendRequest `json:"suspend,omitempty"`
	CancelStatus    string               `json:"cancel_status,omitempty"`
	TurnID          string               `json:"turn_id,omitempty"`
	CancelRequested bool                 `json:"cancel_requested,omitempty"`
	Error           string               `json:"error,omitempty"`
}
