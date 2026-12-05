package schedule

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/bonnie/runtime"
	kit "github.com/mark3labs/kit/pkg/kit"
)

// failAgent fails every turn, as a model provider that refuses the call does.
type failAgent struct{ err error }

func (a failAgent) PromptResult(context.Context, string) (*kit.TurnResult, error) {
	return nil, a.err
}
func (failAgent) InjectSteer(string) {}
func (failAgent) Close() error       { return nil }

// A failed run must leave an occurrence that the next process can read. The
// run returns its error as a value; saving that value wrote a record that no
// later History call could decode, so the agent could not start again.
func TestEngineFailedRunSurvivesSQLiteReopen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	factory := func(context.Context, *runtime.Session) (runtime.Agent, error) {
		return failAgent{err: errors.New("forbidden: access denied")}, nil
	}
	def := Definition{Name: "poll", Cron: "* * * * *", TimeZone: "UTC", Prompt: "triage"}

	j, err := runtime.OpenSQLiteJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(runtime.NewRunner(j, factory), nil, def)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Trigger(ctx, "poll", "failing", time.Now(), "manual"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		recs, err := j.Replay(ctx, journalID)
		if err != nil {
			return false
		}
		for _, r := range recs {
			if r.ExtType == "schedule.occurrence" && strings.Contains(string(r.Payload), `"state":"failed"`) {
				return true
			}
		}
		return false
	})
	if err := e.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}

	j2, err := runtime.OpenSQLiteJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := j2.Close(); err != nil {
			t.Error(err)
		}
	}()
	e2, err := New(runtime.NewRunner(j2, factory), nil, def)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := e2.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()
	if err := e2.Reconcile(ctx); err != nil {
		t.Fatalf("Reconcile after a failed run: %v", err)
	}
	h, err := e2.History(ctx, "poll")
	if err != nil {
		t.Fatalf("History after a failed run: %v", err)
	}
	if len(h) != 1 || h[0].State != Failed || !strings.Contains(h[0].Error, "forbidden: access denied") {
		t.Fatalf("history = %+v, want one failed occurrence with the run's error", h)
	}
	if len(h[0].Work) != 1 || h[0].Work[0].Result == nil || h[0].Work[0].Result.State != runtime.RunFailed || h[0].Work[0].Result.Err != nil {
		t.Fatalf("work = %+v, want a failed result without an error value", h[0].Work)
	}
}

// Journals written through v0.39.0 can hold a result whose error was encoded
// as an object. They must still load.
func TestOccurrenceDecodesLegacyResultError(t *testing.T) {
	t.Parallel()
	const raw = `{"fire":{"name":"poll","id":"f1","scheduled_at":"2026-12-05T09:00:00Z","kind":"cron"},"state":"failed","work":[{"dispatch":{},"receipt":{},"reserved":true,"result":{"ID":"run-1","TurnID":"","State":"failed","Response":"","Suspend":null,"Usage":null,"Err":{}},"delivered":false},{"dispatch":{},"receipt":{},"reserved":true,"delivered":false,"attempts":2}],"prepared":true,"error":"forbidden"}`
	var o Occurrence
	if err := json.Unmarshal([]byte(raw), &o); err != nil {
		t.Fatal(err)
	}
	if len(o.Work) != 2 {
		t.Fatalf("work = %+v", o.Work)
	}
	first := o.Work[0]
	if !first.Reserved || first.Result == nil || first.Result.ID != "run-1" || first.Result.State != runtime.RunFailed || first.Result.Err != nil {
		t.Fatalf("legacy work = %+v, result = %+v", first, first.Result)
	}
	if second := o.Work[1]; second.Result != nil || second.Attempts != 2 || !second.Reserved {
		t.Fatalf("work without a result = %+v", second)
	}
	out, err := json.Marshal(o)
	if err != nil {
		t.Fatal(err)
	}
	var again Occurrence
	if err := json.Unmarshal(out, &again); err != nil {
		t.Fatalf("re-encoded occurrence does not decode: %v", err)
	}
}
