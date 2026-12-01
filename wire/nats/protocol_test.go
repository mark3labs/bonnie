package nats

import (
	"encoding/json"
	"testing"

	"github.com/mark3labs/bonnie/wire"
)

// The JSON names are the protocol. A raw-JSON publisher and the typed client
// must agree on them, so a rename here is a breaking change.
func TestProtocolJSON(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value any
		want  string
	}{
		{Task{Version: 1, TaskID: "t", Text: "do", Context: []string{"c"}}, `{"version":1,"task_id":"t","text":"do","context":["c"]}`},
		{Answer{Version: 1, MessageID: "m", RunID: "r", AgentID: "a", TaskID: "t", ToolCallID: "c", Responses: []wire.InputResponse{wire.Approve("ok")}},
			`{"version":1,"message_id":"m","run_id":"r","agent_id":"a","task_id":"t","tool_call_id":"c","responses":[{"text":"ok","approved":true}]}`},
		{Result{Version: 1, AttemptID: "x", AgentID: "a", AnswerSubject: "answers.a", TaskID: "t", RunID: "r", State: wire.RunCompleted, Response: "done"},
			`{"version":1,"attempt_id":"x","agent_id":"a","answer_subject":"answers.a","task_id":"t","run_id":"r","state":"completed","response":"done"}`},
		{StatusRequest{Version: 1, TaskID: "t", AttemptID: "x", RunID: "r", AgentID: "a", TurnID: "u"},
			`{"version":1,"task_id":"t","attempt_id":"x","run_id":"r","agent_id":"a","turn_id":"u"}`},
		{Status{Version: 1, TaskID: "t", AttemptID: "x", RunID: "r", AgentID: "a", State: wire.RunWaiting, Seq: 3},
			`{"version":1,"task_id":"t","attempt_id":"x","run_id":"r","agent_id":"a","state":"waiting","active":false,"seq":3}`},
	} {
		raw, err := json.Marshal(tc.value)
		if err != nil {
			t.Fatal(err)
		}
		if string(raw) != tc.want {
			t.Errorf("%T:\n got %s\nwant %s", tc.value, raw, tc.want)
		}
	}
}

// A root fills each empty subject, and an explicit subject wins.
func TestResolveSubjects(t *testing.T) {
	t.Parallel()
	s, err := ResolveSubjects("app", Subjects{Tasks: "custom.tasks"})
	if err != nil {
		t.Fatal(err)
	}
	want := Subjects{Tasks: "custom.tasks", Results: "app.results", Answers: "app.answers", Events: "app.events", Commands: "app.commands", Queries: "app.queries"}
	if s != want {
		t.Fatalf("got %+v, want %+v", s, want)
	}
	for name, bad := range map[string]struct {
		root string
		s    Subjects
	}{
		"wildcard root":    {"app.*", Subjects{}},
		"missing subjects": {"", Subjects{Tasks: "tasks"}},
		"same subject":     {"", Subjects{Tasks: "a", Results: "a", Answers: "b"}},
		"answer in result": {"", Subjects{Tasks: "a", Results: "b.c", Answers: "b"}},
	} {
		if _, err := ResolveSubjects(bad.root, bad.s); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A protocol route inside the targeted task namespace would be consumed as a
// task.
func TestValidateTargetedSubjects(t *testing.T) {
	t.Parallel()
	ok := Subjects{Tasks: "app.tasks", Results: "app.results", Answers: "app.answers"}
	if err := ValidateTargetedSubjects(ok); err != nil {
		t.Fatal(err)
	}
	bad := ok
	bad.Results = "app.tasks.agent.results"
	if err := ValidateTargetedSubjects(bad); err == nil {
		t.Fatal("a result subject inside the targeted task namespace was accepted")
	}
}

// Stream names are stable and differ by purpose, so one subject can never
// name two streams.
func TestDefaultStreamNames(t *testing.T) {
	t.Parallel()
	in, out, ev := DefaultInputStreamName("s"), DefaultResultStreamName("s"), DefaultEventStreamName("s")
	if in == out || in == ev || out == ev {
		t.Fatal("stream names collide")
	}
	if in != DefaultInputStreamName("s") || in == DefaultInputStreamName("t") {
		t.Fatal("stream name is not a stable function of the subject")
	}
}
