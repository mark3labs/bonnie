package runsui

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	kit "github.com/mark3labs/kit/pkg/kit"

	"github.com/mark3labs/bonnie/runtime"
)

// SpanKind classifies a [Span]. The names follow the spans that package
// observe exports, so the console and a tracing backend tell one story.
type SpanKind string

// Span kinds.
const (
	SpanAgent   SpanKind = "invoke_agent"
	SpanChat    SpanKind = "chat"
	SpanTool    SpanKind = "execute_tool"
	SpanSuspend SpanKind = "suspend"
	SpanEvent   SpanKind = "event"
)

// SpanStatus is the outcome of a span.
type SpanStatus string

// Span outcomes.
const (
	StatusOK      SpanStatus = "ok"
	StatusError   SpanStatus = "error"
	StatusUnknown SpanStatus = "unknown"
	StatusOpen    SpanStatus = "open"
)

// Attr is one key and value of a span's detail.
type Attr struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Span is one bar of a turn's waterfall. The console rebuilds spans from
// journal timestamps, so they show what the journal saw: a chat span ends
// when its first tool starts or its step is checkpointed, and a tool span
// runs from its intent record to its outcome.
type Span struct {
	Name   string     `json:"name"`
	Kind   SpanKind   `json:"kind"`
	Depth  int        `json:"depth"`
	Start  time.Time  `json:"start"`
	End    time.Time  `json:"end"`
	Status SpanStatus `json:"status"`
	Attrs  []Attr     `json:"attrs,omitempty"`
	// Seq is the journal record that opened the span.
	Seq int `json:"seq"`
}

// Instant reports whether the span is a point event, not an interval.
func (s Span) Instant() bool { return s.Kind == SpanEvent }

// Duration is End-Start.
func (s Span) Duration() time.Duration {
	if s.End.Before(s.Start) {
		return 0
	}
	return s.End.Sub(s.Start)
}

// Trace is the span tree of one turn, flattened in display order.
type Trace struct {
	Turn    Turn      `json:"turn"`
	TraceID string    `json:"trace_id,omitempty"`
	Start   time.Time `json:"start"`
	End     time.Time `json:"end"`
	Spans   []Span    `json:"spans"`
}

// Duration is the length of the whole turn.
func (t Trace) Duration() time.Duration {
	if t.End.Before(t.Start) {
		return 0
	}
	return t.End.Sub(t.Start)
}

// BuildTrace rebuilds the spans of one turn of r. An open turn ends at now.
func BuildTrace(r Run, turn Turn, now time.Time) Trace {
	end := turn.End
	if end.IsZero() {
		end = now
	}
	if end.Before(turn.Start) {
		end = turn.Start
	}

	rootStatus := StatusOK
	switch turn.State {
	case runtime.RunFailed, runtime.RunInterrupted, runtime.RunCancelled:
		rootStatus = StatusError
	}
	if turn.Open() {
		rootStatus = StatusOpen
	}
	root := Span{
		Name: string(SpanAgent), Kind: SpanAgent, Start: turn.Start, End: end,
		Status: rootStatus, Seq: r.Records[turn.First].Seq,
		Attrs: []Attr{{"turn.id", turn.ID}, {"turn.state", string(turn.State)}},
	}
	if turn.TraceID != "" {
		root.Attrs = append(root.Attrs, Attr{"trace.id", turn.TraceID}, Attr{"span.id", turn.SpanID})
	}
	if turn.Prompt != "" {
		root.Attrs = append(root.Attrs, Attr{"input", turn.Prompt})
	}

	b := traceBuilder{
		turn: turn, end: end, spans: []Span{root},
		toolAt: map[string]int{}, cursor: turn.Start, suspend: -1,
	}
	for i := turn.First + 1; i <= turn.Last && i < len(r.Records); i++ {
		b.record(r.Records[i])
	}
	b.finish(rootStatus, r.Records[turn.Last].Seq)
	return Trace{Turn: turn, TraceID: turn.TraceID, Start: turn.Start, End: end, Spans: b.spans}
}

// traceBuilder holds the state of [BuildTrace] while it reads the records of
// one turn in journal order. A step's chat span and its tool spans are
// buffered until the step ends, because the records that complete them
// arrive later.
type traceBuilder struct {
	turn Turn
	// end is where a span that is still open stops.
	end time.Time
	// spans are the finished spans, in display order.
	spans []Span
	// chat is the open chat span, or nil between steps.
	chat *Span
	// tools are the spans that belong to chat: its tool calls, and the
	// decisions made in the step.
	tools []Span
	// toolAt maps a tool call ID to its index in tools.
	toolAt map[string]int
	// cursor is where the next step begins.
	cursor time.Time
	// step numbers the chat spans.
	step int
	// suspend is the index in spans of the suspension that has no answer
	// yet, or -1.
	suspend int
}

// record adds one journal record to the trace.
func (b *traceBuilder) record(rec runtime.Record) {
	switch rec.Kind {
	case kindToolIntent:
		b.toolIntent(rec)
	case kindToolOutcome:
		b.toolOutcome(rec)
	case runtime.RecordMessage:
		b.message(rec)
	case runtime.RecordStep:
		b.openChat(rec.Seq)
		if model := runtime.StepModel(rec); model != "" {
			b.chat.Attrs = append([]Attr{{"model", model}}, b.chat.Attrs...)
		}
		b.flush(rec.Timestamp, rec.Text)
		b.cursor = rec.Timestamp
	case runtime.RecordSuspend:
		b.suspended(rec)
	case runtime.RecordResume:
		if b.suspend >= 0 {
			s := &b.spans[b.suspend]
			s.End = rec.Timestamp
			s.Status = StatusOK
			s.Attrs = append(s.Attrs, Attr{"answer", rec.Text})
			b.suspend = -1
		}
		b.spans = append(b.spans, event(rec, "resumed", Attr{"answer", rec.Text}))
		b.cursor = rec.Timestamp
	case runtime.RecordDecision:
		b.decision(rec)
	case runtime.RecordSandbox:
		b.spans = append(b.spans, event(rec, "sandbox", Attr{"detail", rec.Text}))
	case runtime.RecordCompaction:
		b.spans = append(b.spans, event(rec, "compaction", Attr{"detail", rec.Text}))
	case runtime.RecordModelChange:
		b.spans = append(b.spans, event(rec, "model change", Attr{"model", modelLabel(rec)}))
	case runtime.RecordRepair:
		b.spans = append(b.spans, event(rec, "torn-write repair", Attr{"detail", string(rec.Payload)}))
	case runtime.RecordCancel:
		b.spans = append(b.spans, event(rec, "cancel requested", Attr{"detail", rec.Text}))
	case runtime.RecordClear:
		b.spans = append(b.spans, event(rec, "context cleared"))
	case runtime.RecordState:
		if rec.State != runtime.RunRunning && rec.State != runtime.RunPending {
			b.flush(rec.Timestamp, "")
		}
	}
}

// openChat starts the chat span of the next step, unless one is open.
func (b *traceBuilder) openChat(seq int) {
	if b.chat != nil {
		return
	}
	b.step++
	b.chat = &Span{
		Name: fmt.Sprintf("chat · step %d", b.step), Kind: SpanChat, Depth: 1,
		Start: b.cursor, End: b.end, Status: StatusOpen, Seq: seq,
	}
}

// flush moves the open chat span and its tool spans to the finished spans.
// A chat span that is still open ends at at, unless at is zero.
func (b *traceBuilder) flush(at time.Time, finish string) {
	if b.chat == nil {
		return
	}
	if b.chat.Status == StatusOpen && !at.IsZero() {
		b.chat.End = at
		b.chat.Status = StatusOK
	}
	if finish != "" {
		b.chat.Attrs = append([]Attr{{"finish_reason", finish}}, b.chat.Attrs...)
	}
	b.spans = append(b.spans, *b.chat)
	for _, t := range b.tools {
		if t.Status == StatusOpen && !b.turn.Open() {
			// An intent with no outcome in a closed turn: the process
			// stopped mid-call, and the call's effect is unknown.
			t.End = b.end
			t.Status = StatusUnknown
			t.Attrs = append(t.Attrs, Attr{"outcome", "unknown: no outcome was journalled"})
		}
		b.spans = append(b.spans, t)
	}
	b.chat, b.tools = nil, nil
	b.toolAt = map[string]int{}
}

// toolIntent opens a tool span. The first intent of a step ends the model
// call.
func (b *traceBuilder) toolIntent(rec runtime.Record) {
	var in struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Args string `json:"args"`
		Safe bool   `json:"safe"`
	}
	_ = json.Unmarshal(rec.Payload, &in)
	b.openChat(rec.Seq)
	if b.chat.Status == StatusOpen && len(b.tools) == 0 {
		b.chat.End = rec.Timestamp
		b.chat.Status = StatusOK
	}
	span := Span{
		Name: string(SpanTool) + " " + in.Name, Kind: SpanTool, Depth: 2,
		Start: rec.Timestamp, End: b.end, Status: StatusOpen, Seq: rec.Seq,
		Attrs: []Attr{{"tool.name", in.Name}, {"tool.call_id", in.ID}},
	}
	if in.Safe {
		span.Attrs = append(span.Attrs, Attr{"tool.replay_safe", "true"})
	}
	if in.Args != "" {
		span.Attrs = append(span.Attrs, Attr{"tool.arguments", in.Args})
	}
	b.toolAt[in.ID] = len(b.tools)
	b.tools = append(b.tools, span)
}

// toolOutcome closes the tool span of its intent.
func (b *traceBuilder) toolOutcome(rec runtime.Record) {
	var out struct {
		ID      string `json:"id"`
		Result  string `json:"result"`
		IsError bool   `json:"is_error"`
		Unknown bool   `json:"unknown"`
	}
	_ = json.Unmarshal(rec.Payload, &out)
	j, ok := b.toolAt[out.ID]
	if !ok {
		return
	}
	t := &b.tools[j]
	t.End = rec.Timestamp
	t.Status = StatusOK
	switch {
	case out.Unknown:
		t.Status = StatusUnknown
	case out.IsError:
		t.Status = StatusError
	}
	t.Attrs = append(t.Attrs, Attr{"tool.result", out.Result})
}

// message adds an assistant message to the chat span, and marks the tool
// spans whose results a tool message reports as errors.
func (b *traceBuilder) message(rec runtime.Record) {
	msg, ok := decodeMessage(rec.Payload)
	if !ok {
		return
	}
	switch rec.Role {
	case "assistant":
		b.openChat(rec.Seq)
		for _, part := range msg.Content {
			switch p := part.(type) {
			case kit.LLMReasoningPart:
				if strings.TrimSpace(p.Text) != "" {
					b.chat.Attrs = append(b.chat.Attrs, Attr{"reasoning", p.Text})
				}
			case kit.LLMTextPart:
				if strings.TrimSpace(p.Text) != "" {
					b.chat.Attrs = append(b.chat.Attrs, Attr{"output", p.Text})
				}
			case kit.LLMToolCallPart:
				b.chat.Attrs = append(b.chat.Attrs, Attr{"tool_call", p.ToolName + " " + p.Input})
			}
		}
	case "tool":
		// A tool error that the outcome hook did not mark is still
		// an error result in the lossless message.
		for _, id := range failedResults(rec.Payload) {
			if j, ok := b.toolAt[id]; ok {
				b.tools[j].Status = StatusError
			}
		}
	}
}

// suspended ends the step and opens a suspension span.
func (b *traceBuilder) suspended(rec runtime.Record) {
	b.flush(rec.Timestamp, "")
	req := suspendOf(rec)
	s := Span{
		Name: "suspended · " + req.Kind, Kind: SpanSuspend, Depth: 1,
		Start: rec.Timestamp, End: b.end, Status: StatusOpen, Seq: rec.Seq,
		Attrs: []Attr{{"kind", req.Kind}, {"prompt", req.Prompt}},
	}
	if len(req.Options) > 0 {
		s.Attrs = append(s.Attrs, Attr{"options", strings.Join(req.Options, ", ")})
	}
	if !b.turn.Open() {
		s.Status = StatusOK
	}
	b.suspend = len(b.spans)
	b.spans = append(b.spans, s)
	b.cursor = rec.Timestamp
}

// decision adds a decision event.
func (b *traceBuilder) decision(rec runtime.Record) {
	d, err := runtime.DecodeDecisionRecord(rec)
	if err != nil {
		return
	}
	span := event(rec, "decide "+d.Model,
		Attr{"decision.key", d.Key}, Attr{"decision.source", d.Source},
		Attr{"decision.answers", decisionSummary(d)}, Attr{"decision.error", d.Error},
		Attr{"decision.input_tokens", fmt.Sprint(d.Usage.InputTokens)})
	if d.Error != "" {
		span.Status = StatusError
	}
	// A decision in a step follows the step's buffered chat and
	// tool spans; one made by a tool sits under that tool.
	switch _, inTool := b.toolAt[d.ToolCallID]; {
	case inTool:
		span.Depth = 3
		b.tools = append(b.tools, span)
	case b.chat != nil:
		span.Depth = 2
		b.tools = append(b.tools, span)
	default:
		b.spans = append(b.spans, span)
	}
}

// finish closes the trace after the last record. rootStatus is the status of
// the turn, and lastSeq is the sequence number of its last record.
func (b *traceBuilder) finish(rootStatus SpanStatus, lastSeq int) {
	// A chat span still open at the end is the model call in flight, or the
	// call a crash interrupted.
	if b.chat != nil {
		if !b.turn.Open() {
			b.chat.Status = StatusUnknown
		}
		b.flush(time.Time{}, "")
		return
	}
	if rootStatus == StatusOK || b.end.Sub(b.cursor) <= time.Second || b.suspend >= 0 {
		return
	}
	// The turn ended badly after its last checkpoint, with no record
	// of what it was doing: a model call in flight, most likely. Show
	// the gap rather than leave the time unaccounted for.
	b.step++
	status := StatusUnknown
	if b.turn.Open() {
		status = StatusOpen
	}
	b.spans = append(b.spans, Span{
		Name: fmt.Sprintf("chat · step %d", b.step), Kind: SpanChat, Depth: 1,
		Start: b.cursor, End: b.end, Status: status, Seq: lastSeq,
		Attrs: []Attr{{"note", "no step was journalled after this point"}},
	})
}

// decisionSummary is one line of a decision's answers, for example
// "risky=0.80 team=billing urgency=high", or its error class.
func decisionSummary(d runtime.DecisionRecord) string {
	if d.Error != "" {
		return "error: " + d.Error
	}
	levels := map[string][]string{}
	for _, q := range d.Questions {
		levels[q.ID] = q.Levels
	}
	parts := make([]string, 0, len(d.Answers))
	for _, a := range d.Answers {
		var v string
		switch {
		case a.Refused:
			v = "refused"
		case a.Type == kit.DecisionBoolean:
			v = fmt.Sprintf("%.2f", a.Probability)
		case a.Type == kit.DecisionChoice:
			v = a.Choice
		case a.Type == kit.DecisionScore && a.Level >= 0 && a.Level < len(levels[a.ID]):
			v = levels[a.ID][a.Level]
		default:
			v = fmt.Sprintf("%.2f", a.Score)
		}
		parts = append(parts, a.ID+"="+v)
	}
	return strings.Join(parts, " ")
}

func event(rec runtime.Record, name string, attrs ...Attr) Span {
	var keep []Attr
	for _, a := range attrs {
		if a.Value != "" {
			keep = append(keep, a)
		}
	}
	return Span{Name: name, Kind: SpanEvent, Depth: 1, Start: rec.Timestamp, End: rec.Timestamp, Status: StatusOK, Seq: rec.Seq, Attrs: keep}
}
