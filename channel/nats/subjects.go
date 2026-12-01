package nats

import (
	"context"

	gonats "github.com/nats-io/nats.go"

	protocol "github.com/mark3labs/bonnie/wire/nats"
)

// The subject and stream rules are in package wire/nats, which the client
// shares. A client therefore does not import this package, the executor, or
// the journal. The names below keep this package's API.

// Subjects contains the literal protocol subjects. Answers, Commands, and
// Queries are bases whose agent routes append a single agent token.
type Subjects = protocol.Subjects

// ResolveSubjects fills empty subjects from root and validates the final routes.
// Explicit subjects win. A root enables the complete status/control protocol.
func ResolveSubjects(root string, s Subjects) (Subjects, error) {
	return protocol.ResolveSubjects(root, s)
}

// ValidateTargetedSubjects rejects protocol routes inside the targeted task
// namespace. This prevents a result or answer from being consumed as a task.
func ValidateTargetedSubjects(s Subjects) error { return protocol.ValidateTargetedSubjects(s) }

// DefaultInputStreamName returns the stable input stream name for a task subject.
func DefaultInputStreamName(subject string) string { return protocol.DefaultInputStreamName(subject) }

// DefaultResultStreamName returns the stable output stream name for a result subject.
func DefaultResultStreamName(subject string) string {
	return protocol.DefaultResultStreamName(subject)
}

// DefaultEventStreamName returns the stable status stream name for an event subject.
func DefaultEventStreamName(subject string) string { return protocol.DefaultEventStreamName(subject) }

// EnsureStream creates a missing file-backed stream only when create is true.
// Existing resources must contain all subjects with limits retention; they are
// never changed. Operators can provision different limits and replication.
func EnsureStream(ctx context.Context, js gonats.JetStreamContext, name string, subjects []string, create bool) error {
	return protocol.EnsureStream(ctx, js, name, subjects, create)
}
