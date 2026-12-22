// Package runtime is BONNIE's durable execution layer (L1).
//
// It turns a Kit agent turn — which is an in-process for-loop — into a durable
// run that survives process death and can park indefinitely awaiting human
// input without holding compute.
//
// The layer is built entirely on Kit's public SDK. It uses four seams:
//
//   - [kit.SessionManager] via [Session], so every appended message is
//     journalled before it is kept.
//   - Kit.OnStepFinish, to checkpoint at the agent-step boundary.
//   - Kit.OnContextPrepare, to put a turn's context in front of its prompt.
//   - kit.ToolOutput{Halt, FinalValue}, as the suspension contract.
//
// None of these require access to Kit's internal packages. BONNIE is a
// separate Go module precisely so the compiler enforces that.
package runtime

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	kit "github.com/mark3labs/kit/pkg/kit"

	"github.com/mark3labs/bonnie/wire"
)

// Agent is the slice of Kit that the runner drives. *kit.Kit satisfies it.
// Keeping it an interface makes the durable executor testable without a live
// model, and documents exactly how small BONNIE's dependency on Kit is.
type Agent interface {
	PromptResult(ctx context.Context, message string) (*kit.TurnResult, error)
	InjectSteer(message string)
	Close() error
}

// ContinuationAgent can resume generation from the restored conversation without
// adding a user message. Agents need this interface to recover durable input.
// The factory must resolve pending tool calls before continuation.
type ContinuationAgent interface {
	ContinueResult(context.Context) (*kit.TurnResult, error)
}

// ErrContinuationUnsupported means an agent cannot continue saved input safely.
var ErrContinuationUnsupported = errors.New("bonnie: agent does not support saved conversation continuation")

var _ ContinuationAgent = (*kit.Kit)(nil)

// Compile-time proof that the real Kit satisfies the seam. If Kit changes one
// of these signatures, the build breaks here rather than at a call site.
var _ Agent = (*kit.Kit)(nil)

// AgentFactory builds an agent bound to a restored session. The runner calls
// it once per Start or Resume, so a run that resumes in a fresh process gets a
// fresh agent wired to the replayed conversation.
type AgentFactory func(ctx context.Context, s *Session) (Agent, error)

// KitAgent is the [AgentFactory] that builds a bare Kit instance with the
// BONNIE session installed and the HITL tools registered.
//
// # It is not sandboxed
//
// The agent it builds runs Kit's core tools — shell, read, write, edit — **in
// this process**, with its files, its network, and its credentials. It is the
// low-level seam, not the default: `bonnie.New()` wraps it in
// [sandbox.Agent], which replaces those tools with a set that proxies into a
// sandbox, and there is no configuration of BONNIE's own serving path that
// reaches this function directly.
//
// Call it only when the host owns the isolation itself — for example a
// process that is already inside a container it controls. Rooting the tools
// at a directory with kit.WithWorkDir is NOT isolation: a working directory
// is consulted for relative paths only, and an absolute path walks straight
// out of it. A live agent did exactly that and read its own journal.
// Prefer [sandbox.Agent].
//
// # Why it applies options this way
//
// It deliberately applies the options to a [kit.Options] value and calls
// [kit.New], rather than calling [kit.NewAgent] and then SetSessionManager.
// NewAgent builds its own file-backed session during construction, so the
// later replacement would leave a stray Kit session file behind on every run.
// Passing SessionManager up front means Kit never creates one.
func KitAgent(opts ...kit.Option) AgentFactory {
	return kitAgent(true, opts...)
}

// KitAgentWithoutHumanInput is [KitAgent] without BONNIE's ask_human and
// request_approval tools. It does not remove caller-supplied tools or prevent
// a custom tool from suspending a run. The host must provide isolation, as
// described by [KitAgent].
func KitAgentWithoutHumanInput(opts ...kit.Option) AgentFactory {
	return kitAgent(false, opts...)
}

// KitSetup configures a Kit instance after BONNIE installs its session, human
// input tools (if enabled), and checkpoint hooks, but before the first prompt.
// The factory calls it once per agent build. It must finish its work before it
// returns. On error, the factory closes Kit and returns no agent.
// On success, the caller owns the agent and must close it.
type KitSetup func(context.Context, *kit.Kit, *Session) error

// KitAgentWithSetup is [KitAgent] with a managed setup callback. humanInput
// selects BONNIE's ask_human and request_approval tools. A nil setup does
// nothing. Setup runs with the factory's context and restored session.
// The host must provide isolation, as described by [KitAgent].
func KitAgentWithSetup(humanInput bool, setup KitSetup, opts ...kit.Option) AgentFactory {
	return func(ctx context.Context, s *Session) (Agent, error) {
		streaming := true
		o := &kit.Options{Streaming: &streaming}
		for _, fn := range opts {
			fn(o)
		}

		// BONNIE owns persistence. Kit must not open a session of its own.
		o.SessionManager = s
		if humanInput {
			o.ExtraTools = append(o.ExtraTools, AskTool(), ApprovalTool())
		}

		k, err := kit.New(ctx, o)
		if err != nil {
			return nil, fmt.Errorf("bonnie: build agent: %w", err)
		}
		attachCheckpoints(k, s)
		if setup != nil {
			if err := setup(ctx, k, s); err != nil {
				setupErr := fmt.Errorf("bonnie: setup agent: %w", err)
				if closeErr := k.Close(); closeErr != nil {
					return nil, errors.Join(setupErr, fmt.Errorf("bonnie: close agent after setup failure: %w", closeErr))
				}
				return nil, setupErr
			}
		}
		if err := recoverTools(ctx, k, s); err != nil {
			return nil, errors.Join(fmt.Errorf("bonnie: recover tools: %w", err), k.Close())
		}
		attachToolRecovery(k, s)
		return k, nil
	}
}

func kitAgent(humanInput bool, opts ...kit.Option) AgentFactory {
	return KitAgentWithSetup(humanInput, nil, opts...)
}

// attachCheckpoints wires Kit's hooks to the journal. This is where durability
// actually happens.
func attachCheckpoints(k *kit.Kit, s *Session) {
	// Checkpoint at the step boundary. Completed journalled steps are not
	// repeated. Tool intent records cover the earlier external-action window.
	k.OnStepFinish(func(e kit.StepFinishEvent) {
		_, _ = s.journal.Append(context.Background(), Record{
			RunID:     s.runID,
			Kind:      RecordStep,
			Timestamp: now(),
			Text:      e.FinishReason,
			Payload: encodeStep(stepPayload{
				Kind:   "step",
				Prompt: fmt.Sprintf("step %d", e.StepNumber),
				Model:  e.Model,
			}),
		})
	})

	// The context-prepare hook is where a turn's context reaches the model.
	// The replayed session already holds the full conversation, so the
	// window is correct as assembled; the hook adds the per-turn context and
	// the run's origin in front of the prompt, for this one call. A turn
	// with neither returns nil, which keeps Kit's window unchanged.
	k.OnContextPrepare(kit.HookPriorityHigh,
		func(h kit.ContextPrepareHook) *kit.ContextPrepareResult {
			msgs := prepareContext(h.Messages, s.Origin(), s.TurnContext())
			if msgs == nil {
				return nil
			}
			return &kit.ContextPrepareResult{Messages: msgs}
		})
}

// Trigger identifies the event that started a turn.
type Trigger struct {
	ScheduleName string    `json:"schedule_name,omitempty"`
	OccurrenceID string    `json:"occurrence_id,omitempty"`
	DispatchID   string    `json:"dispatch_id,omitempty"`
	ScheduledAt  time.Time `json:"scheduled_at"`
	Kind         string    `json:"kind,omitempty"`
}

// Caller is the identity that sent a turn's input. The channel layer sets it;
// the runtime journals it with the turn and restores it on resume. It is
// bound to the admitted turn, so a later message from another sender cannot
// change the identity a turn's tools see.
type Caller struct {
	// Authenticator names the verifier or platform that produced the
	// identity, such as "slack" or the name an HTTP authenticator gives.
	Authenticator string `json:"authenticator,omitempty"`
	// Kind is "user", "app", or "runtime".
	Kind string `json:"kind,omitempty"`
	// ID is stable for the lifetime of the identity.
	ID string `json:"id,omitempty"`
	// Attributes carries profile claims such as email or team.
	Attributes map[string]any `json:"attributes,omitempty"`
	// Verified reports that the channel proved the identity: a configured
	// HTTP authenticator, or a platform's signed event. An identity that a
	// caller only claimed, such as the auth field of an unauthenticated
	// HTTP request, is not verified. Gate on it before you trust ID.
	Verified bool `json:"verified,omitempty"`
}

// Input supplies new input to Start or redelivery data to StartRetry.
// Any nonzero field is explicit input to Start, including whitespace Text.
// Empty slices and zero-value metadata do not count. Input{} retains legacy recovery.
type Input struct {
	// Text is the user's message: the one thing that enters the
	// conversation as a user turn.
	Text string `json:"text"`
	// Files carries file parts through FileAgent. An agent that does not
	// implement FileAgent refuses non-empty files with ErrFilesUnsupported.
	Files []kit.LLMFilePart `json:"files,omitempty"`
	// Context is what the model should know for this turn and this turn
	// only: the event that fired, the diff a comment refers to, who is
	// speaking. It is journalled as a [RecordContext] and shown to the
	// model in front of Text; it never becomes conversation history.
	Context []string `json:"context,omitempty"`
	// Title names the run in operator-facing listings. It is recorded on
	// the first turn that carries one and ignored after that.
	Title string `json:"title,omitempty"`
	// Origin says where the conversation lives. It is recorded on the
	// first turn that carries one and ignored after that.
	Origin Origin `json:"origin,omitzero"`
	// Trigger is structured provenance for this turn.
	Trigger *Trigger `json:"trigger,omitempty"`
	// Caller is who sent this input, or nil. New input replaces the
	// previous turn's caller; recovery without a caller keeps it.
	Caller *Caller `json:"caller,omitempty"`
	// Trace is the W3C trace context ("traceparent", "tracestate") of the
	// request that delivered the input. An [Observer] makes the turn a
	// child of it. It is journalled with a submission, so a queued or
	// spawned input keeps its parent after a restart. Trace alone is not
	// input: it does not start a turn.
	Trace map[string]string `json:"trace,omitempty"`
}

// Run is a snapshot of a durable run after a turn boundary.
type Run = wire.Run

// Runner executes durable runs against a [Journal].
//
// One Runner owns the runs it is executing: [Runner.Cancel] and
// [Runner.Steer] reach only into turns this Runner started. A run suspended
// by one Runner is resumed by another through the journal, which is the whole
// point of L1.
type Runner struct {
	journal         Journal
	factory         AgentFactory
	bus             *EventBus
	activityLogger  ActivityLogger
	completionHook  CompletionHook
	completionLimit int
	observer        Observer

	mu         sync.Mutex
	active     map[string]*activeTurn
	draining   bool
	workMu     sync.Mutex
	scheduling bool
}

// activeTurn is the handle a Runner keeps on a turn it is executing, so an
// operator can steer or stop it from another goroutine.
type activeTurn struct {
	cancel    context.CancelFunc
	control   sync.Mutex
	turnID    string
	finished  bool
	interrupt bool
	ready     chan struct{}
	readyOnce sync.Once

	// What the next turn tells the observer. The turn reads them under
	// control before its turn record is written.
	kind      TurnKind
	trace     map[string]string
	responses []InputResponse

	mu    sync.Mutex
	agent Agent
}

func (a *activeTurn) setAgent(ag Agent) {
	a.mu.Lock()
	a.agent = ag
	a.mu.Unlock()
}

func (a *activeTurn) steer(msg string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.agent == nil {
		return false
	}
	a.agent.InjectSteer(msg)
	return true
}

// ErrRunActive is returned when a run is already executing.
var ErrRunActive = errors.New("bonnie: run already active")

// ErrRunnerDraining is returned when a turn would start after
// [Runner.BeginDrain]. The process is stopping; the caller keeps its input
// and sends it again to the next process.
var ErrRunnerDraining = errors.New("bonnie: runner is shutting down")

// ErrRunNotActive is returned when Cancel, Interrupt, or Steer targets a run that this
// Runner is not currently executing.
var ErrRunNotActive = errors.New("bonnie: run is not active")

// ErrRunWaiting is returned when Start targets a suspended run. Use Resume instead.
var ErrRunWaiting = errors.New("bonnie: run is waiting for input")

// ErrFilesUnsupported is returned when an agent cannot accept file input.
var ErrFilesUnsupported = errors.New("bonnie: the agent cannot accept files")

// FileAgent is the optional public Kit interface for file input.
type FileAgent interface {
	PromptResultWithFiles(context.Context, string, []kit.LLMFilePart) (*kit.TurnResult, error)
}

var _ FileAgent = (*kit.Kit)(nil)

// ErrNotWaiting is returned when Resume targets a run that is not suspended.
var ErrNotWaiting = errors.New("bonnie: run is not waiting for input")

// RunnerOption configures a [Runner].
type RunnerOption func(*Runner)

// NewRunner returns a runner. A nil journal defaults to [MemoryJournal]; a nil
// factory defaults to [KitAgent] with no extra options.
func NewRunner(j Journal, f AgentFactory, opts ...RunnerOption) *Runner {
	if j == nil {
		j = NewMemoryJournal()
	}
	if f == nil {
		f = KitAgent()
	}
	r := &Runner{
		journal: j,
		factory: f,
		bus:     NewEventBus(DefaultEventBuffer),
		active:  make(map[string]*activeTurn),
	}
	for _, opt := range opts {
		opt(r)
	}
	r.bus.logger = r.activityLogger
	r.bus.Anchor(r.durableSeq)
	return r
}

// durableSeq reports the journal position for a run, or 0 when the journal
// cannot say. It is what anchors events to records; a journal without
// [Positioner] leaves its events unstamped, and the stream then serves the
// live backlog only.
func (r *Runner) durableSeq(runID string) int {
	p, ok := r.journal.(Positioner)
	if !ok {
		return 0
	}
	n, err := p.Position(context.Background(), runID)
	if err != nil {
		return 0
	}
	return n
}

// WithEventBuffer sets how many recent events per run the bus keeps for
// reconnecting clients. The default is [DefaultEventBuffer]. A cursor that
// has fallen further behind is served from the journal, so a smaller buffer
// costs memory, not correctness.
func WithEventBuffer(n int) RunnerOption {
	return func(r *Runner) { r.bus = NewEventBus(n) }
}

// Journal exposes the underlying journal.
func (r *Runner) Journal() Journal { return r.journal }

// Events exposes the run event bus. Transports subscribe to it to stream a
// run; nothing in L1 requires a subscriber.
func (r *Runner) Events() *EventBus { return r.bus }

// StreamEvents yields a run's events after the given cursor, with no gap.
//
// When the cursor still reaches the in-memory backlog, this is the bus and
// nothing else. When it has fallen off the edge — the client was away longer
// than [DefaultEventBuffer] events, or the whole process restarted — the
// journal is replayed first and the live stream is joined afterwards,
// dropping events whose Seq the replay already covered. Every event is
// anchored to a journal position, so the two paths produce the same event at
// the same Seq and the handoff is a filter, not a negotiation.
//
// What replay cannot revive is ephemeral by nature: the deltas and
// progress events forwarded from Kit mid-turn are live-only. A client that
// needs the conversation reads it from the run or the journal; the events
// tell it where the run stands.
//
// The returned function unsubscribes and closes the channel. Call it when
// the client goes away: it also releases the forwarding goroutine, which may
// be parked on a send the client stopped reading.
func (r *Runner) StreamEvents(runID string, after int) (<-chan Event, func()) {
	out := make(chan Event)
	live, unsubscribe := r.bus.Subscribe(runID, after)

	// done releases every send this stream owns. An HTTP client that
	// disconnects between two events leaves the forwarder parked on
	// out <- ev, and the subscriber's pump parked behind it, so a server
	// that streams to the outside world leaked two goroutines and their
	// queued events per disconnect. Closing the channel is what a reader
	// going away has to mean.
	done := make(chan struct{})
	var once sync.Once
	stop := func() {
		once.Do(func() { close(done) })
		unsubscribe()
	}

	// Journal-backed catch-up only applies when the journal can anchor a
	// position; otherwise this is the live backlog, exactly as before.
	position := r.durableSeq(runID)
	oldest := r.bus.Oldest(runID)
	needReplay := position > after && (oldest == 0 || after+1 < oldest)

	go func() {
		defer close(out)
		emitted := after

		if needReplay {
			switch err := r.replayEvents(runID, out, done, &emitted); {
			case errors.Is(err, errStreamClosed):
				// The client left during catch-up. Nothing to serve.
				return
			case err != nil:
				// The journal could not be read; degrade to the live
				// backlog rather than fail a stream that may still
				// deliver everything from here on. Observability, not
				// truth, is what a lost event costs.
				_ = err
			}
		}

		// Without replay, preserve the bus order. Several live Kit events can
		// share one journal anchor, so advancing emitted after the first one
		// would hide every later event at that anchor (usually tool calls).
		// After a replay, live events anchored before the watermark cannot be
		// placed correctly in the replayed history and are filtered. At the
		// watermark only replayed types are duplicates; live-only events
		// anchored there follow the replay and are delivered.
		// Only the replay watermark suppresses live events. Several live
		// events, including the response, can share a later anchor.
		replayCovered := emitted
		for ev := range live {
			if needReplay && coveredByReplay(ev, replayCovered) {
				continue
			}
			if !needReplay && ev.Seq != 0 && ev.Seq <= after {
				continue
			}
			if ev.Seq > emitted {
				emitted = ev.Seq
			}
			if !sendEvent(out, done, ev) {
				return
			}
		}
	}()

	return out, stop
}

// errStreamClosed reports that the reader of a stream went away. It is not a
// fault: it ends the catch-up quietly.
var errStreamClosed = errors.New("bonnie: event stream closed by its reader")

// sendEvent delivers one event unless the stream's reader has gone. It
// reports whether the send happened.
func sendEvent(out chan<- Event, done <-chan struct{}, ev Event) bool {
	select {
	case out <- ev:
		return true
	case <-done:
		return false
	}
}

// replayEvents projects journal records into events and pushes them to out,
// advancing *emitted past every record covered. It stops at the journal's
// current end; the live stream takes over from there. It returns
// [errStreamClosed] when the reader of out went away.
//
// The projection is the durable counterpart of the runner's own publishes:
// a state record becomes an EventState; a suspend record becomes
// EventSuspend with its payload; a resume record becomes EventResume. A
// response is emitted where the runner publishes it — at the end of a
// completed turn — as the last assistant text before the closing state
// record, anchored to the last message record of the turn. Everything else
// in the journal is conversation state, not an event.
func (r *Runner) replayEvents(runID string, out chan<- Event, done <-chan struct{}, emitted *int) error {
	return r.replayEventsContext(context.Background(), runID, out, done, emitted)
}

func (r *Runner) replayEventsContext(ctx context.Context, runID string, out chan<- Event, done <-chan struct{}, emitted *int) error {
	recs, err := r.journal.Replay(ctx, runID)
	if err != nil {
		return err
	}

	var (
		lastMsgSeq   int
		lastResponse string
		turnID       string
	)
	for i := range recs {
		rec := recs[i]
		switch rec.Kind {
		case RecordTurn, RecordCancel:
			typ := EventCancelRequested
			if rec.Kind == RecordTurn {
				turnID = rec.Text
				typ = EventTurn
			}
			if rec.Seq > *emitted {
				if !sendEvent(out, done, Event{RunID: runID, TurnID: rec.Text, Type: typ, Seq: rec.Seq}) {
					return errStreamClosed
				}
				*emitted = rec.Seq
			}
		case RecordMessage:
			if rec.Seq > *emitted {
				lastMsgSeq = rec.Seq
			}
			if rec.Role == "assistant" {
				msg, derr := decodeMessage(rec)
				if derr != nil {
					return derr
				}
				lastResponse = messageText(msg)
			}

		case RecordSuspend:
			if rec.Seq <= *emitted {
				continue
			}
			ev := Event{
				RunID: runID, TurnID: turnID, Type: EventSuspend, Seq: rec.Seq,
				Text: rec.Text, Data: rec.Payload,
			}
			if !sendEvent(out, done, ev) {
				return errStreamClosed
			}
			*emitted = rec.Seq

		case RecordResume:
			if rec.Seq <= *emitted {
				continue
			}
			ev := Event{RunID: runID, Type: EventResume, Seq: rec.Seq, Text: rec.Text}
			if !sendEvent(out, done, ev) {
				return errStreamClosed
			}
			*emitted = rec.Seq

		case RecordState:
			// The response of a completed turn is published just before
			// its closing state, anchored to the last message record —
			// replay reproduces that order and those Seqs exactly.
			if rec.State == RunCompleted && lastResponse != "" && lastMsgSeq > *emitted {
				ev := Event{RunID: runID, TurnID: turnID, Type: EventResponse, Seq: lastMsgSeq, Text: lastResponse}
				if !sendEvent(out, done, ev) {
					return errStreamClosed
				}
				*emitted = lastMsgSeq
			}
			if rec.Seq > *emitted {
				ev := Event{RunID: runID, TurnID: turnID, Type: EventState, Seq: rec.Seq, State: rec.State}
				if !sendEvent(out, done, ev) {
					return errStreamClosed
				}
				*emitted = rec.Seq
			}
			lastResponse = ""
		}
	}
	return nil
}

// Start begins a new logical turn on a fresh or closed conversation.
// Nonempty input, including text equal to an earlier message, is new input.
// If unfinished work owns the conversation, Start returns a nil Run and
// ErrInputDeferred before restoring the session or writing input metadata.
// The caller must retain that input as undelivered, recover with StartRetry,
// then submit it again only after recovery closes the logical turn. If recovery
// waits for human input, use Resume first. Do not cancel unless intended.
//
// Input{} retains legacy recovery behavior; it is not an admission signal.
// A previously saved cancellation command is applied before admission and can
// write cancellation bookkeeping even when inspecting saved work.
func (r *Runner) Start(ctx context.Context, runID string, in Input) (*Run, error) {
	turnCtx, act, err := r.acquire(ctx, runID)
	if err != nil {
		return nil, err
	}
	intent := startNewInput
	if !in.nonempty() {
		intent = startRecovery
	}
	return r.startAcquired(turnCtx, act, runID, in, intent)
}

// StartRetry retries previously admitted input. It returns a cancelled snapshot
// instead of starting a new turn if the current turn was explicitly cancelled.
// The cancellation check and start share one run reservation. Like Start, this
// method requires one Runner owner per run; it does not provide a process lease.
// Use Start for new input that can continue a cancelled conversation. Input
// is recovery data, not a new message; supply the original admitted input when
// it might not be saved yet. This is not generic idempotency after completion.
func (r *Runner) StartRetry(ctx context.Context, runID string, in Input) (*Run, error) {
	turnCtx, act, err := r.acquire(ctx, runID)
	if err != nil {
		return nil, err
	}
	if err := r.recoverCancellation(turnCtx, runID); err != nil {
		r.release(runID)
		return nil, err
	}
	state, err := r.journal.State(turnCtx, runID)
	if err != nil && !errors.Is(err, ErrRunNotFound) {
		r.release(runID)
		return nil, err
	}
	if state == RunCancelled {
		defer r.release(runID)
		return r.Snapshot(turnCtx, runID)
	}
	return r.startAcquired(turnCtx, act, runID, in, startRecovery)
}

// ErrInputDeferred means new input was not admitted because saved unfinished
// work must be recovered first. The caller must retain the input; BONNIE does
// not queue it. Use errors.Is to inspect this error and StartRetry to recover.
var ErrInputDeferred = errors.New("bonnie: input deferred until saved work is recovered")

type startIntent uint8

const (
	startRecovery startIntent = iota
	startNewInput
)

func (in Input) nonempty() bool {
	return in.Text != "" || len(in.Files) != 0 || len(in.Context) != 0 ||
		in.Title != "" || in.Origin != (Origin{}) || in.Trigger != nil || in.Caller != nil
}

func (r *Runner) startAcquired(turnCtx context.Context, act *activeTurn, runID string, in Input, intent startIntent) (*Run, error) {
	defer r.release(runID)
	if err := r.recoverCancellation(turnCtx, runID); err != nil {
		return nil, err
	}
	state, err := r.journal.State(turnCtx, runID)
	if err != nil && !errors.Is(err, ErrRunNotFound) {
		return nil, err
	}
	if state == RunRetired {
		return nil, fmt.Errorf("%w: %s", ErrRunRetired, runID)
	}
	if state == RunWaiting {
		return nil, fmt.Errorf("%w: %s", ErrRunWaiting, runID)
	}

	// Inspect records without Restore: session repair itself can append records.
	if intent == startNewInput {
		if state == RunInterrupted {
			return nil, fmt.Errorf("%w: %s", ErrInputDeferred, runID)
		}
		recs, err := r.journal.Replay(turnCtx, runID)
		if err != nil && !errors.Is(err, ErrRunNotFound) {
			return nil, fmt.Errorf("bonnie: inspect input admission: %w", err)
		}
		c, err := replayCompletion(recs)
		if err != nil {
			return nil, err
		}
		if c != nil {
			return nil, fmt.Errorf("%w: %s", ErrInputDeferred, runID)
		}
	}

	s, err := r.session(turnCtx, runID)
	if err != nil {
		return nil, err
	}
	if err := s.recordTitle(in.Title); err != nil {
		return nil, err
	}
	if err := s.recordOrigin(in.Origin); err != nil {
		return nil, err
	}
	if in.Trigger != nil || s.CurrentTrigger() != nil {
		payload, err := json.Marshal(in.Trigger)
		if err != nil {
			return nil, fmt.Errorf("bonnie: encode trigger: %w", err)
		}
		if _, err := s.journal.Append(turnCtx, Record{RunID: runID, Kind: RecordTrigger, Timestamp: now(), Payload: payload}); err != nil {
			return nil, err
		}
	}
	s.mu.Lock()
	s.trigger = in.Trigger
	s.mu.Unlock()
	// New input names its sender, also when that is nobody. Recovery with
	// no caller continues the turn that already has one.
	if intent == startNewInput || in.Caller != nil {
		if err := s.recordCaller(turnCtx, in.Caller); err != nil {
			return nil, err
		}
	}
	if err := s.journalContext(turnCtx, in.Context); err != nil {
		return nil, err
	}
	s.SetTurnContext(in.Context)
	act.control.Lock()
	act.trace = in.Trace
	act.control.Unlock()
	// Continue an interrupted turn without adding input that is already
	// durable. RunRunning here is also interrupted work: acquire proved this
	// Runner does not execute the run, and one Runner owns a journal, so the
	// owner that wrote "running" is dead. Without this, a retry after a crash
	// sent the original input a second time.
	if (state == RunInterrupted || state == RunRunning) && intent == startRecovery {
		// Kit may have been interrupted before it appended the user message.
		// Reuse the caller input only when replay confirms it is not durable.
		prompt := ""
		var files []kit.LLMFilePart
		continueSaved := hasUserMessage(turnCtx, r.journal, runID, in.Text)
		if !continueSaved {
			prompt, files = in.Text, in.Files
		}
		act.control.Lock()
		act.kind = TurnRecovery
		act.control.Unlock()
		return r.turn(turnCtx, act, s, prompt, files, false, continueSaved)
	}
	return r.turn(turnCtx, act, s, in.Text, in.Files, false, false)
}

func hasUserMessage(ctx context.Context, journal Journal, runID, text string) bool {
	// Empty text is recovery without the original input (Input{}): any user
	// message of the logical turn is the durable input to continue from.
	recs, err := journal.Replay(ctx, runID)
	if err != nil {
		return false
	}
	// Interruptions create new execution turns, but do not close the logical
	// input. Only a terminal state or clear starts a new input boundary.
	turnStarted := false
	found := false
	for _, rec := range recs {
		if rec.Kind == RecordClear || (rec.Kind == RecordState && (rec.State == RunCompleted || rec.State == RunFailed || rec.State == RunCancelled || rec.State == RunRetired)) {
			turnStarted = false
			found = false
		}
		if rec.Kind == RecordTurn {
			turnStarted = true
		}
		if turnStarted && rec.Kind == RecordMessage && rec.Role == "user" && (rec.Text == text || text == "") {
			found = true
		}
	}
	return found
}

// Resume delivers input to a suspended run and continues it. The run may have
// been suspended by a different process.
func (r *Runner) Resume(ctx context.Context, runID string, responses []InputResponse) (*Run, error) {
	turnCtx, act, err := r.acquire(ctx, runID)
	if err != nil {
		return nil, err
	}
	defer r.release(runID)
	if err := r.recoverCancellation(turnCtx, runID); err != nil {
		return nil, err
	}
	state, err := r.journal.State(turnCtx, runID)
	if err != nil {
		return nil, err
	}
	if state == RunRetired {
		return nil, fmt.Errorf("%w: %s", ErrRunRetired, runID)
	}
	if state != RunWaiting {
		return nil, fmt.Errorf("%w: %s is %s", ErrNotWaiting, runID, state)
	}

	s, err := Restore(turnCtx, runID, r.journal)
	if err != nil {
		return nil, err
	}

	recs, err := r.journal.Replay(turnCtx, runID)
	if err != nil {
		return nil, err
	}
	turnID, _, _ := cancellationState(recs)
	for _, response := range responses {
		if response.TurnID != "" && response.TurnID != turnID {
			return nil, fmt.Errorf("%w: stale input for %s", ErrNotWaiting, runID)
		}
	}
	answer := renderResponses(responses)
	seq, err := r.journal.Append(turnCtx, Record{
		RunID: runID, Kind: RecordResume, Timestamp: now(), Text: answer,
	})
	if err != nil {
		return nil, err
	}
	r.bus.Publish(Event{RunID: runID, Type: EventResume, Seq: seq, Text: answer})
	act.control.Lock()
	act.kind, act.responses = TurnResume, responses
	act.control.Unlock()
	return r.turn(turnCtx, act, s, answer, nil, true, false)
}

// Cancel stops the turn a run is executing now. Completed steps stay in the
// journal — Kit persists a step's messages before it checks the context — so
// a cancelled run restores to a provider-valid conversation and can be
// continued with [Runner.Start].
//
// It returns [ErrRunNotActive] when this Runner is not executing the run.
func (r *Runner) Cancel(runID string) error {
	r.mu.Lock()
	act, ok := r.active[runID]
	r.mu.Unlock()

	if !ok {
		return fmt.Errorf("%w: %s", ErrRunNotActive, runID)
	}
	act.control.Lock()
	defer act.control.Unlock()
	if act.finished {
		return fmt.Errorf("%w: %s", ErrRunNotActive, runID)
	}
	act.cancel()
	return nil
}

// Interrupt stops an active turn for lifecycle recovery. Unlike Cancel, it
// does not record an explicit cancellation. The run records [RunInterrupted],
// and [Runner.Continue] or StartRetry continues it from the durable
// conversation. It returns ErrRunNotActive if this Runner does not own the run.
func (r *Runner) Interrupt(runID string) error {
	r.mu.Lock()
	act, ok := r.active[runID]
	r.mu.Unlock()
	if !ok {
		return fmt.Errorf("%w: %s", ErrRunNotActive, runID)
	}
	if !act.interruptTurn() {
		return fmt.Errorf("%w: %s", ErrRunNotActive, runID)
	}
	return nil
}

// interruptTurn marks the turn interrupted and stops it. It reports false
// when the turn already finished.
func (a *activeTurn) interruptTurn() bool {
	a.control.Lock()
	defer a.control.Unlock()
	if a.finished {
		return false
	}
	a.interrupt = true
	a.cancel()
	return true
}

// BeginDrain prepares the Runner for process shutdown. It refuses each new
// turn with [ErrRunnerDraining] and interrupts each active turn, so the turn
// records [RunInterrupted] at its next context check instead of a stop reason.
// The next process continues those runs with [Runner.Recover].
//
// A turn that runs to a provider's own deadline is the alternative, and a
// graceful stop that waits for it either hangs the deploy or ends in a kill
// that leaves the run with no state at all. Draining is irreversible.
func (r *Runner) BeginDrain() {
	r.mu.Lock()
	r.draining = true
	turns := make([]*activeTurn, 0, len(r.active))
	for _, act := range r.active {
		turns = append(turns, act)
	}
	r.mu.Unlock()
	for _, act := range turns {
		act.interruptTurn()
	}
}

// Drain calls [Runner.BeginDrain] and waits until no turn is active, or until
// ctx ends. Call it before the journal closes, so each interrupted turn can
// write its state.
func (r *Runner) Drain(ctx context.Context) error {
	r.BeginDrain()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		r.mu.Lock()
		idle := len(r.active) == 0
		r.mu.Unlock()
		if idle {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("bonnie: drain turns: %w", ctx.Err())
		case <-tick.C:
		}
	}
}

// Steer injects a message into a turn that is already running, so the next
// step of the agent loop sees it. This is the cheap half of a steer policy:
// the turn keeps its work instead of restarting.
//
// It returns [ErrRunNotActive] when this Runner is not executing the run.
func (r *Runner) Steer(runID, message string) error {
	r.mu.Lock()
	act, ok := r.active[runID]
	r.mu.Unlock()

	if !ok || !act.steer(message) {
		return fmt.Errorf("%w: %s", ErrRunNotActive, runID)
	}
	return nil
}

// IsActive reports whether this Runner is executing a turn for the run.
func (r *Runner) IsActive(runID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.active[runID]
	return ok
}

// Snapshot reports what the journal knows about a run without executing
// anything. Transports use it to answer "where is this run now?" — including
// for a run this process never started.
//
// It returns [ErrRunNotFound] when the run is unknown.
func (r *Runner) Snapshot(ctx context.Context, runID string) (*Run, error) {
	recs, err := r.journal.Replay(ctx, runID)
	if err != nil {
		return nil, err
	}

	// State and result must come from the same replay. A separate State
	// read can describe the previous turn while these records describe the next.
	state := RunPending
	for _, rec := range recs {
		if rec.Kind == RecordState {
			state = rec.State
		}
	}
	turnID, _, requested := cancellationState(recs)
	if requested {
		state = RunCancelled
	}
	run := &Run{ID: runID, TurnID: turnID, State: state}
	for _, rec := range slices.Backward(recs) {
		if run.Response == "" && rec.Kind == RecordMessage && rec.Role == "assistant" {
			run.Response = rec.Text
		}
		if state == RunWaiting && run.Suspend == nil && rec.Kind == RecordSuspend {
			var sus SuspendRequest
			if err := json.Unmarshal(rec.Payload, &sus); err == nil {
				run.Suspend = &sus
			}
		}
		if run.Response != "" && (state != RunWaiting || run.Suspend != nil) {
			break
		}
	}
	return run, nil
}

// cancelledState classifies a cancelled turn context as interrupted or
// cancelled. Caller holds act.control.
func (r *Runner) cancelledState(book context.Context, act *activeTurn, runID string) RunState {
	state := RunCancelled
	if act.interrupt {
		state = RunInterrupted
	}
	if recs, err := r.journal.Replay(book, runID); err == nil {
		if _, _, requested := cancellationState(recs); requested {
			state = RunCancelled
		}
	}
	return state
}

// turn runs one agent turn and classifies the outcome.
func (r *Runner) turn(ctx context.Context, act *activeTurn, s *Session, prompt string, files []kit.LLMFilePart, resumed, continueSaved bool) (run *Run, err error) {
	runID := s.runID
	// Terminal bookkeeping must outlive a cancelled turn, or a cancel would
	// leave the run stuck in "running" for ever.
	book := context.WithoutCancel(ctx)
	ctx, obs := r.observe(ctx, act, s, prompt)
	defer func() { obs.End(TurnEnd{Run: run, Err: err}) }()
	if do, ok := obs.(DecisionObservation); ok {
		s.observeDecisions(do)
		defer s.observeDecisions(nil)
	}
	act.control.Lock()
	seq, turnErr := r.journal.Append(book, Record{RunID: runID, Text: act.turnID, Kind: RecordTurn, Timestamp: now(), Payload: encodeTurnPayload(obs.Carrier())})
	if turnErr == nil {
		r.bus.Publish(Event{RunID: runID, TurnID: act.turnID, Type: EventTurn, Seq: seq})
	}
	act.readyOnce.Do(func() { close(act.ready) })
	act.control.Unlock()
	if turnErr != nil {
		return nil, turnErr
	}

	completion, err := r.restoreCompletion(book, s)
	if err != nil {
		return nil, err
	}
	if err := r.checkpoint(book, runID, RunRunning); err != nil {
		return nil, err
	}

	agent, err := r.factory(ctx, s)
	if err != nil {
		if ctx.Err() != nil {
			act.control.Lock()
			state := r.cancelledState(book, act, runID)
			act.control.Unlock()
			if cerr := r.checkpoint(book, runID, state); cerr != nil {
				return nil, cerr
			}
			return &Run{ID: runID, TurnID: act.turnID, State: state}, nil
		}
		_ = r.checkpoint(book, runID, RunFailed)
		return nil, err
	}
	defer func() { _ = agent.Close() }()
	act.setAgent(agent)
	defer obs.Attach(agent)()

	stop := forwardAgentEvents(agent, r.bus, runID, act.turnID)
	defer stop()

	res, err := r.completionTurn(ctx, s, agent, prompt, files, completion, resumed, continueSaved)
	if err == nil && res != nil {
		if _, parked := suspensionFrom(res); !parked {
			err = r.WaitChildren(ctx, runID)
		}
	}
	if err != nil || ctx.Err() != nil {
		// An interrupted parent continues after the restart and still owns
		// its children, so only a turn that stops for good cancels them.
		act.control.Lock()
		interrupted := act.interrupt
		act.control.Unlock()
		var children []ChildRun
		var childErr error
		if !interrupted {
			children, childErr = r.Children(book, runID)
		}
		if childErr != nil {
			err = errors.Join(err, childErr)
		}
		for _, child := range children {
			if !child.Background {
				err = errors.Join(err, r.CancelOwned(book, child.ID, false))
			}
		}
	}
	act.control.Lock()
	defer act.control.Unlock()
	defer func() { act.finished = true }()
	if err == nil {
		err = ctx.Err()
		if err == nil && res == nil {
			err = errors.New("bonnie: agent returned no turn result")
		}
	}
	if err != nil {
		if cerr := ctx.Err(); cerr != nil {
			state := r.cancelledState(book, act, runID)
			if cerr := r.checkpoint(book, runID, state); cerr != nil {
				return nil, cerr
			}
			return &Run{ID: runID, TurnID: act.turnID, State: state}, nil
		}
		if _, ok := errors.AsType[*completionWriteError](err); ok {
			return &Run{ID: runID, State: RunRunning, Err: err}, err
		}
		if cerr := r.checkpoint(book, runID, RunFailed); cerr != nil {
			return nil, errors.Join(err, cerr)
		}
		return &Run{ID: runID, State: RunFailed, Err: err}, err
	}

	if sus, ok := suspensionFrom(res); ok {
		sus.TurnID = act.turnID
		sseq, aerr := r.journal.Append(book, Record{
			RunID: runID, Kind: RecordSuspend, Timestamp: now(),
			Text: sus.Prompt, Payload: encodeSuspend(sus),
		})
		if aerr != nil {
			return nil, aerr
		}
		susData, _ := json.Marshal(sus)
		r.bus.Publish(Event{
			RunID: runID, TurnID: act.turnID, Type: EventSuspend, Seq: sseq,
			Text: sus.Prompt, Data: susData,
		})
		if cerr := r.checkpoint(book, runID, RunWaiting); cerr != nil {
			return nil, cerr
		}
		return &Run{
			ID: runID, TurnID: act.turnID, State: RunWaiting,
			Response: res.Response, Suspend: &sus, Usage: res.TotalUsage,
		}, nil
	}

	// The response anchors to the message record the turn's last text
	// belongs to. The replay projection derives the same event from that
	// record, so a reconnecting client sees the same response at the same
	// Seq whichever path served it.
	r.bus.Publish(Event{
		RunID: runID, TurnID: act.turnID, Type: EventResponse,
		Seq: s.LastMessageSeq(), Text: res.Response,
	})
	if err := r.checkpoint(book, runID, RunCompleted); err != nil {
		return nil, err
	}
	return &Run{
		ID: runID, TurnID: act.turnID, State: RunCompleted,
		Response: res.Response, Usage: res.TotalUsage,
	}, nil
}

// observe assigns the turn its identity and starts its observation. The
// observer learns how the turn relates to the run's last turn from the
// journal, so a turn that a second process recovers continues the trace of
// the turn that the first process left.
func (r *Runner) observe(ctx context.Context, act *activeTurn, s *Session, prompt string) (context.Context, TurnObservation) {
	// Hold control only to take the turn's identity: Cancel and Interrupt
	// take it too, and must not wait for the journal or the observer.
	act.control.Lock()
	act.turnID = rand.Text()
	start := TurnStart{
		RunID: s.runID, TurnID: act.turnID, Kind: act.kind,
		Title: s.Title(), Origin: s.Origin(), Prompt: prompt,
		Parent: act.trace, Responses: act.responses,
	}
	act.kind, act.trace, act.responses = "", nil, nil
	act.control.Unlock()
	if r.observer == nil {
		return ctx, nopObservation{}
	}
	if start.Kind == "" {
		start.Kind = TurnNew
	}
	if recs, err := replayKinds(ctx, r.journal, s.runID, RecordTurn); err == nil {
		start.Previous = lastTurnCarrier(recs)
	}
	obsCtx, obs := r.observer.StartTurn(ctx, start)
	if obsCtx == nil || obs == nil {
		return ctx, nopObservation{}
	}
	return obsCtx, obs
}

// checkpoint moves the run state in the journal and announces it. The state
// event anchors to the state record, so a replay lands on the same event.
func (r *Runner) checkpoint(ctx context.Context, runID string, state RunState) error {
	if err := r.journal.Checkpoint(ctx, runID, state); err != nil {
		return err
	}
	recs, err := r.journal.Replay(ctx, runID)
	if err != nil {
		return err
	}
	turnID, _, _ := cancellationState(recs)
	r.bus.Publish(Event{RunID: runID, TurnID: turnID, Type: EventState, Seq: r.durableSeq(runID), State: state})
	return nil
}

// session restores an existing run or creates a new one.
func (r *Runner) session(ctx context.Context, runID string) (*Session, error) {
	s, err := Restore(ctx, runID, r.journal)
	if errors.Is(err, ErrRunNotFound) {
		return NewSession(runID, r.journal), nil
	}
	return s, err
}

// acquire claims the run for one turn and returns a context that
// [Runner.Cancel] can stop.
//
// The turn's context is deliberately detached from the caller's with
// [context.WithoutCancel]: a durable run must not die because whoever
// started it went away. An HTTP client that hangs up mid-turn, a webhook
// handler that returns, a CLI that is interrupted — none of them is a
// decision to stop the agent, and a turn killed halfway leaves the journal
// at the last checkpoint instead of at an answer.
//
// Stopping a turn is an explicit act: [Runner.Cancel] cancels the context
// this function derives, which is why the cancel is kept on the activeTurn
// rather than left to the caller's context tree. Deadlines the caller set
// are dropped with the cancellation, so a caller that wants a bounded turn
// bounds it with Cancel.
func (r *Runner) acquire(ctx context.Context, runID string) (context.Context, *activeTurn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.acquireLocked(ctx, runID)
}

func (r *Runner) acquireLocked(ctx context.Context, runID string) (context.Context, *activeTurn, error) {
	if r.draining {
		return nil, nil, fmt.Errorf("%w: %s", ErrRunnerDraining, runID)
	}
	if _, busy := r.active[runID]; busy {
		return nil, nil, fmt.Errorf("%w: %s", ErrRunActive, runID)
	}
	turnCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	act := &activeTurn{cancel: cancel, ready: make(chan struct{})}
	r.active[runID] = act
	return turnCtx, act, nil
}

func (r *Runner) release(runID string) {
	r.mu.Lock()
	act, ok := r.active[runID]
	delete(r.active, runID)
	r.mu.Unlock()

	if ok {
		act.readyOnce.Do(func() { close(act.ready) })
		act.cancel() // release the context's resources
	}
}

// The words an approval answer reaches the model as. They are a fixed
// vocabulary rather than the responder's phrasing, so a tool that asked for
// approval reads the same verdict whether the answer arrived from a button,
// a JSON field, or a person typing.
const (
	approvedWord = "approved"
	rejectedWord = "rejected"
)

// renderResponses turns the answers to a suspension into the message that
// resumes the turn.
//
// An approval verdict leads, and the responder's own words follow it when
// there are any: the agent asked "may I?", so "rejected: too risky" answers
// the question and explains it, while "too risky" alone leaves the verdict
// to be inferred from prose. A response that says nothing about approval is
// its text and nothing else, which is what a question-kind suspension gets.
func renderResponses(responses []InputResponse) string {
	switch len(responses) {
	case 0:
		return ""
	case 1:
		return renderResponse(responses[0])
	}
	var out strings.Builder
	for i, resp := range responses {
		if i > 0 {
			out.WriteString("\n")
		}
		out.WriteString(renderResponse(resp))
	}
	return out.String()
}

func renderResponse(resp InputResponse) string {
	if resp.Approved == nil {
		return resp.Text
	}
	verdict := rejectedWord
	if *resp.Approved {
		verdict = approvedWord
	}
	if resp.Text == "" {
		return verdict
	}
	return verdict + ": " + resp.Text
}
