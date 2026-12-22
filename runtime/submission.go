package runtime

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	// RecordSubmission durably admits an input before execution.
	RecordSubmission RecordKind = "submission"
	// RecordSubmissionState records delivery and settlement of an input.
	RecordSubmissionState RecordKind = "submission_state"
)

// BusyPolicy specifies how a durable input waits for a run.
type BusyPolicy string

const (
	// BusyQueue executes after the current turn finishes.
	BusyQueue BusyPolicy = "queue"
	// BusyReject refuses input while this runner executes the run.
	BusyReject BusyPolicy = "reject"
	// BusySteer durably records input before injection into the active turn.
	// If the process stops before placement, recovery delivers it as a follow-up.
	BusySteer BusyPolicy = "steer"
)

// SubmissionState describes delivery of a durable input.
type SubmissionState string

const (
	// SubmissionQueued means the input has not started.
	SubmissionQueued SubmissionState = "queued"
	// SubmissionRunning means delivery started and may need recovery.
	SubmissionRunning SubmissionState = "running"
	// SubmissionDone means the input reached a turn boundary, including a human wait.
	SubmissionDone SubmissionState = "done"
	// SubmissionAborted means the input was withdrawn before execution.
	SubmissionAborted SubmissionState = "aborted"
	// SubmissionFailed means execution returned an error and is not retried automatically.
	SubmissionFailed SubmissionState = "failed"
)

// Submission is an accepted input that can be found after a restart.
// RequestID deduplicates admission within one run. It is not an external
// service idempotency key. A waiting human response still uses Runner.Resume.
type Submission struct {
	ID        string          `json:"id"`
	RunID     string          `json:"run_id"`
	RequestID string          `json:"request_id,omitempty"`
	Input     Input           `json:"input"`
	State     SubmissionState `json:"state"`
	Error     string          `json:"error,omitempty"`
	Policy    BusyPolicy      `json:"policy,omitempty"`
}

// Submit stores an input in the run's inbox. RunScheduler executes it.
// One process must own the journal. Multiple runners must not schedule the
// same journal concurrently; SQLite write locks are not execution leases.
func (r *Runner) Submit(ctx context.Context, runID, requestID string, in Input, policy BusyPolicy) (*Submission, error) {
	if runID == "" || IsReservedRun(runID) {
		return nil, errors.New("bonnie: invalid submission run ID")
	}
	if policy != "" && policy != BusyQueue && policy != BusyReject && policy != BusySteer {
		return nil, errors.New("bonnie: unsupported busy policy")
	}
	if policy == BusySteer && (len(in.Files) > 0 || len(in.Context) > 0) {
		return nil, errors.New("bonnie: durable steering supports text only")
	}
	r.workMu.Lock()
	defer r.workMu.Unlock()
	items, err := r.Submissions(ctx, runID)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if requestID != "" && item.RequestID == requestID {
			return &item, nil
		}
	}
	state, err := r.journal.State(ctx, runID)
	if err != nil && !errors.Is(err, ErrRunNotFound) {
		return nil, err
	}
	if state == RunRetired {
		return nil, ErrRunRetired
	}
	if !errors.Is(err, ErrRunNotFound) {
		recs, replayErr := r.journal.Replay(ctx, runID)
		if replayErr != nil {
			return nil, replayErr
		}
		for _, rec := range recs {
			if rec.Kind == RecordOwnerCancel {
				return nil, errors.New("bonnie: run ownership is cancelled")
			}
		}
	}
	if policy == BusyReject && (r.IsActive(runID) || state == RunWaiting) {
		return nil, ErrRunActive
	}
	item := Submission{ID: rand.Text(), RunID: runID, RequestID: requestID, Input: in, State: SubmissionQueued, Policy: policy}
	if err := r.writeSubmission(ctx, RecordSubmission, item); err != nil {
		return nil, err
	}
	if policy == BusySteer {
		if err := r.Steer(runID, steerText(item)); err != nil && !errors.Is(err, ErrRunNotActive) {
			return nil, err
		}
	}
	return &item, nil
}

func (r *Runner) writeSubmission(ctx context.Context, kind RecordKind, item Submission) error {
	b, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("bonnie: encode submission: %w", err)
	}
	_, err = r.journal.Append(ctx, Record{RunID: item.RunID, Kind: kind, Timestamp: now(), Payload: b})
	return err
}

// Submissions returns the inbox and its settled inputs in admission order.
func (r *Runner) Submissions(ctx context.Context, runID string) ([]Submission, error) {
	recs, err := replayKinds(ctx, r.journal, runID, RecordSubmission, RecordSubmissionState)
	if err != nil {
		return nil, err
	}
	var items []Submission
	index := map[string]int{}
	for _, rec := range recs {
		if rec.Kind != RecordSubmission && rec.Kind != RecordSubmissionState {
			continue
		}
		var item Submission
		if err := json.Unmarshal(rec.Payload, &item); err != nil {
			return nil, fmt.Errorf("bonnie: decode submission: %w", err)
		}
		if i, ok := index[item.ID]; ok {
			items[i] = item
		} else {
			index[item.ID] = len(items)
			items = append(items, item)
		}
	}
	return items, nil
}

// AbortSubmission withdraws an input that has not started. Active work must
// be stopped with CancelOwned or Runner.Cancel.
func (r *Runner) AbortSubmission(ctx context.Context, runID, id string) error {
	r.workMu.Lock()
	defer r.workMu.Unlock()
	items, err := r.Submissions(ctx, runID)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.ID != id {
			continue
		}
		if item.State != SubmissionQueued {
			return errors.New("bonnie: submission already delivered")
		}
		item.State = SubmissionAborted
		return r.writeSubmission(ctx, RecordSubmissionState, item)
	}
	return ErrRunNotFound
}

// WaitSubmission waits for settlement. Cancelling the wait does not cancel
// execution. The caller must run RunScheduler separately.
func (r *Runner) WaitSubmission(ctx context.Context, runID, id string) (*Submission, error) {
	delay := 20 * time.Millisecond
	timer := time.NewTimer(delay)
	defer timer.Stop()
	var previous SubmissionState
	for {
		items, err := r.Submissions(ctx, runID)
		if err != nil {
			return nil, err
		}
		found := false
		for _, item := range items {
			if item.ID == id {
				found = true
				if item.State != previous {
					delay = 20 * time.Millisecond
				}
				previous = item.State
				if item.State != SubmissionQueued && item.State != SubmissionRunning {
					return &item, nil
				}
			}
		}
		if !found {
			return nil, ErrRunNotFound
		}
		timer.Reset(delay)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timer.C:
			delay = min(delay*2, 500*time.Millisecond)
		}
	}
}

// RunScheduler delivers durable submissions, including work left running or
// interrupted by a previous process. It leaves human waits parked. It does
// not retry failed work. Runs that have no submission record are continued
// by [Runner.Recover]. Call it once per journal owner. Cancellation stops
// admission of more work and interrupts owned turns: their submissions stay
// running, and the next scheduler continues them.
func (r *Runner) RunScheduler(ctx context.Context) error {
	r.workMu.Lock()
	if r.scheduling {
		r.workMu.Unlock()
		return errors.New("bonnie: scheduler already running")
	}
	r.scheduling = true
	r.workMu.Unlock()
	defer func() { r.workMu.Lock(); r.scheduling = false; r.workMu.Unlock() }()
	taskCtx, cancel := context.WithCancel(ctx)
	var tasks sync.WaitGroup
	defer tasks.Wait()
	defer cancel()
	busy := sync.Map{}
	failures := make(chan error, 1)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ids, err := r.schedulerCandidates(ctx)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if IsReservedRun(id) || r.IsActive(id) {
				continue
			}
			if _, loaded := busy.LoadOrStore(id, true); loaded {
				continue
			}
			tasks.Go(func() {
				defer busy.Delete(id)
				if err := r.recoverOwnedCancellation(taskCtx, id); err != nil {
					select {
					case failures <- err:
					default:
					}
					return
				}
				if err := r.deliverSubmission(taskCtx, id); err != nil {
					select {
					case failures <- err:
					default:
					}
				}
			})
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-failures:
			return err
		case <-tick.C:
		}
	}
}

// submissionStart owns the acquired turn after the planning lock is released.
type submissionStart struct {
	item    Submission
	input   Input
	turnCtx context.Context
	act     *activeTurn
}

// planSubmission settles work that needs no turn, or acquires a turn and writes
// its running marker. Failure after acquire releases the turn.
func (r *Runner) planSubmission(ctx context.Context, runID string) (_ *submissionStart, err error) {
	r.workMu.Lock()
	defer r.workMu.Unlock()
	items, err := r.Submissions(ctx, runID)
	if err != nil {
		return nil, err
	}
	aborted, err := r.abortOnOwnerCancel(ctx, runID, items)
	if err != nil || aborted {
		return nil, err
	}
	item, ok := nextPendingSubmission(items)
	if !ok {
		return nil, nil
	}
	settled, err := r.settleSubmissionBeforeTurn(ctx, runID, item)
	if err != nil || settled {
		return nil, err
	}
	turnCtx, act, acquireErr := r.acquire(ctx, runID)
	if acquireErr != nil {
		if errors.Is(acquireErr, ErrRunActive) || errors.Is(acquireErr, ErrRunnerDraining) {
			return nil, nil
		}
		return nil, acquireErr
	}
	defer func() {
		if err != nil {
			r.release(runID)
		}
	}()
	// The marker precedes Start. Recovery checks messages after this marker to
	// avoid placing the original user input twice after a process crash.
	input, item, err := r.prepareSubmissionInput(ctx, runID, item)
	if err != nil {
		return nil, err
	}
	return &submissionStart{item: item, input: input, turnCtx: turnCtx, act: act}, nil
}

func (r *Runner) abortOnOwnerCancel(ctx context.Context, runID string, items []Submission) (bool, error) {
	recs, err := replayKinds(ctx, r.journal, runID, RecordOwnerCancel)
	if err != nil {
		return false, err
	}
	for _, rec := range recs {
		if rec.Kind != RecordOwnerCancel {
			continue
		}
		for _, item := range items {
			if item.State == SubmissionQueued || item.State == SubmissionRunning {
				item.State = SubmissionAborted
				if err := r.writeSubmission(ctx, RecordSubmissionState, item); err != nil {
					return false, err
				}
			}
		}
		return true, nil
	}
	return false, nil
}

func nextPendingSubmission(items []Submission) (Submission, bool) {
	for _, item := range items {
		if item.State == SubmissionQueued || item.State == SubmissionRunning {
			return item, true
		}
	}
	return Submission{}, false
}

func (r *Runner) settleSubmissionBeforeTurn(ctx context.Context, runID string, item Submission) (bool, error) {
	if item.Policy == BusySteer && item.State == SubmissionQueued {
		placed, err := r.steerPlaced(ctx, item)
		if err != nil {
			return false, err
		}
		if placed {
			item.State = SubmissionDone
			return true, r.writeSubmission(ctx, RecordSubmissionState, item)
		}
	}
	state, err := r.journal.State(ctx, runID)
	if err != nil {
		return false, err
	}
	if item.State == SubmissionRunning && (state.IsTerminal() || state == RunWaiting) {
		item.State = SubmissionDone
		if state != RunCompleted && state != RunWaiting {
			item.State = SubmissionFailed
		}
		return true, r.writeSubmission(ctx, RecordSubmissionState, item)
	}
	if state == RunRetired {
		item.State = SubmissionAborted
		return true, r.writeSubmission(ctx, RecordSubmissionState, item)
	}
	return state == RunWaiting, nil
}

func (r *Runner) prepareSubmissionInput(ctx context.Context, runID string, item Submission) (Input, Submission, error) {
	input := item.Input
	if item.State == SubmissionRunning {
		recs, err := r.journal.Replay(ctx, runID)
		if err != nil {
			return Input{}, item, err
		}
		marker := 0
		for _, rec := range recs {
			if rec.Kind == RecordSubmissionState {
				var x Submission
				if err := json.Unmarshal(rec.Payload, &x); err != nil {
					return Input{}, item, err
				}
				if x.ID == item.ID {
					marker = rec.Seq
				}
			}
		}
		for _, rec := range recs {
			if rec.Seq > marker && rec.Kind == RecordMessage && rec.Role == "user" {
				input.Text = "Continue the interrupted work from the saved conversation. Do not repeat completed external actions."
				input.Files = nil
				break
			}
		}
		return input, item, nil
	}
	item.State = SubmissionRunning
	j, ok := r.journal.(StepJournal)
	if !ok {
		return Input{}, item, errors.New("bonnie: scheduler requires atomic step journal")
	}
	payload, err := json.Marshal(item)
	if err != nil {
		return Input{}, item, err
	}
	if _, err := j.AppendStep(ctx, []Record{
		{RunID: runID, Kind: RecordSubmissionState, Timestamp: now(), Payload: payload},
		{RunID: runID, Kind: RecordState, Timestamp: now(), State: RunPending},
	}); err != nil {
		return Input{}, item, err
	}
	return input, item, nil
}

func (r *Runner) deliverSubmission(ctx context.Context, runID string) error {
	start, err := r.planSubmission(ctx, runID)
	if err != nil || start == nil {
		return err
	}
	// Release workMu before starting: a turn can call Submit.
	return r.runSubmission(ctx, runID, start)
}

func (r *Runner) runSubmission(ctx context.Context, runID string, start *submissionStart) error {
	item, input, turnCtx, act := start.item, start.input, start.turnCtx, start.act
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			// Stopping the scheduler is a shutdown, not a decision about the
			// work. Interrupt, so the submission stays running and the next
			// process continues it. A cancel here aborted the submission for
			// good on every graceful restart.
			act.interruptTurn()
		case <-done:
		}
	}()
	run, startErr := r.startAcquired(turnCtx, act, runID, input, startRecovery)
	close(done)
	if errors.Is(startErr, ErrRunActive) || errors.Is(startErr, ErrRunWaiting) {
		return nil
	}
	if run != nil && run.State == RunInterrupted {
		return nil
	}
	if startErr != nil && run == nil && ctx.Err() != nil {
		// The turn stopped before it could record a state. The submission
		// stays running for the next scheduler.
		return nil
	}
	item.State = SubmissionDone
	if startErr != nil {
		item.State, item.Error = SubmissionFailed, startErr.Error()
	} else if run != nil && run.State == RunCancelled {
		item.State = SubmissionAborted
	}
	r.workMu.Lock()
	defer r.workMu.Unlock()
	latest, err := r.Submissions(context.WithoutCancel(ctx), runID)
	if err != nil {
		return err
	}
	for _, current := range latest {
		if current.ID == item.ID && current.State == SubmissionAborted {
			return nil
		}
	}
	return r.writeSubmission(context.WithoutCancel(ctx), RecordSubmissionState, item)
}

func (r *Runner) schedulerCandidates(ctx context.Context) ([]string, error) {
	if kr, ok := r.journal.(KindReader); ok {
		return kr.RunsWithKinds(ctx, RecordSubmission, RecordSubmissionState, RecordOwnerCancel)
	}
	return r.journal.Runs(ctx, "")
}
