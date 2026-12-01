# AGENTS.md

Guidance for coding agents that work in this repository. Human contributors
read [`README.md`](README.md) and [`CONTRIBUTING.md`](CONTRIBUTING.md).

Write and speak in ASD-STE100 Simplified Technical English.

## Project overview

BONNIE makes an agent run durable. It wraps the
[Kit](https://github.com/mark3labs/kit) agent SDK. A run continues after a
crash, waits days for a human answer, and replies over HTTP.

- Module: `github.com/mark3labs/bonnie`
- Language: Go 1.27
- Entry point for an agent tree: `bonnie.New().Serve()`

**The code is the spec.** There is no separate behavioral specification.
`Taskfile.yml` defines development commands, not runtime behavior.
The godoc on each exported symbol, and the comments on the tests, carry the
reasoning — many of them record a real defect and why the shape is what it is.
Read them before you change the shape.

When you learn that a comment is wrong, **correct the comment in the same
commit**. A stale comment is worse than none.

Open work is ad hoc or a
[GitHub issue](https://github.com/mark3labs/bonnie/issues).

Layout:

| Path | Function |
|---|---|
| `bonnie.go`, `options.go`, `run.go`, `serve.go` | root package: serve, options, run API |
| `runtime/` | durable run executor and SQLite journal |
| `channel/` | inbound transports: `http`, `chat`, `slack`, `discord`, `telegram`, `github`, `nats`, `iroh`, `natsapi` |
| `channeltest/` | conformance suite for channel adapters |
| `wire/` | shared transport types (`wire`) and the NATS task protocol (`wire/nats`); imports no executor, journal, or channel |
| `client/` | Go clients: HTTP wire API (`client`), JetStream (`client/nats`), HTTP transports (`client/iroh`, `client/natsapi`) |
| `presence/` | agent presence records; memory and NATS KV registries |
| `schedule/` | durable cron jobs |
| `observe/` | OpenTelemetry tracing of turns (`runtime.Observer`); `observe/langfuse` adapter |
| `eval/` | evals: drive an agent in a Go test and grade it with run checks and judges (`bonnie eval`) |
| `selfmod/` | self-modification tools: `Local` (`bonnie dev`) and `Remote` (draft pull request) |
| `web/` | optional operator web UI (templ) |
| `agent/` | agent-tree scaffold and code generation |
| `sandbox/` | tool sandboxes: local, exec, docker, landlock, microsandbox |
| `internal/` | shared TUI (`tui`, `runsui`, `evalui`, `termtheme`), operator commands, NATS wire rules, skill discovery, the `presencesmoke` command, test helpers |
| `cmd/bonnie/` | CLI (`init`, `dev`, `chat`, `serve`, `build`, `eval`, `runs`, `schedules`, `sandbox`, `auth`, `update`, `version`) |
| `examples/` | `github-bot`, `slack-bot`, `triage-desk`, `refund-desk`, `self-contained-agent`: agent trees, each its own module (see below) |
| `scripts/` | build and release scripts, with Go tests |
| `www/` | documentation site and Open Graph image generator |

## The one rule that matters

**BONNIE imports the public Kit SDK only: `github.com/mark3labs/kit/pkg/kit`.**

- Never import `github.com/mark3labs/kit/internal/...`, also not in a test.
- Never import `charm.land/fantasy`, also not in a test. Kit re-exports each
  model type as an alias (`kit.LLMMessage`, `kit.LLMToolCallPart`,
  `kit.LLMToolResultOutputContentText`). This includes
  `kit.LLMLanguageModel` and each type its methods take (`kit.LLMCall`,
  `kit.LLMResponse`, `kit.LLMStreamResponse`, ...), so a scripted model for
  a real Kit (`kit.WithProvider`) needs `kit` types only. `fantasy` is
  `// indirect` in `go.mod`.
- To script a model in a test, use `internal/fakemodel`. Shipped code must
  never import it.
- Do not vendor Kit, copy internal code, or merge the two repositories.

If Kit exports a type but not a helper for it, write the small helper in
BONNIE. See `messageText` in `runtime/util.go`.

If the public API cannot do the task:

1. Examine the public API again. Usually it can.
2. Open an issue on `mark3labs/kit` to export what you need.
3. Only then write a local workaround, and mark it `// TODO(kit):`.

Three layers enforce the rule. The order they fire in is not the order of
authority:

| Layer | Where | Fires |
|---|---|---|
| Kit extension | `.kit/extensions/kit-boundary.go` | before a `write`/`edit` lands, in this checkout only |
| Go compiler | BONNIE's module path is not a prefix of Kit's | at build time |
| `depguard` | `.golangci.yml` | in `task lint` and the CI `lint` job |

**`depguard` is the authority.** The extension is only a guard-rail: it does
not see an edit from an editor, a different tool, or a dependency bump. Do not
delete the `depguard` rule because the extension exists. There is no
`boundary` CI job any more: `depguard` denies both paths by prefix whatever
the module layout, so the job added nothing. Three `depguard` rules carry the
boundary: `public-kit-api-only` and `no-fantasy` (every file), and
`fakemodel-in-tests-only` (every file that is not test code).

## Setup commands

Use `task` (see [`Taskfile.yml`](Taskfile.yml)). Nix users get the full tool
set with `direnv allow` or `devenv shell` (`devenv.nix`).

- Build the binary: `task build`
- Install the CLI: `task install`
- Run the CLI: `task dev -- serve --journal .bonnie`
- Tidy modules: `task tidy`

Work against the pinned Kit by default. `go.mod` names the version, and each
test uses it. To work against Kit HEAD, add an **uncommitted** replace:

```bash
go mod edit -replace github.com/mark3labs/kit=../kit
# ... work ...
go mod edit -dropreplace github.com/mark3labs/kit
```

Never commit a `replace` directive. CI builds against the pinned version, so a
release is always proven against the version a user gets.

## Build and test commands

- Full quality loop: `task check` (format check, lint, test)
- Local pre-push checks: `task ci` (includes more checks than hosted CI)
- Build: `go build ./...`
- Test all: `go test -race ./...`
- Test one test: `go test -race ./runtime -run TestResumeAcrossProcessBoundary`
- Lint: `golangci-lint run ./...`
- Vet: `go vet ./...`
- Format: `go fmt ./...`
- Coverage report: `task test-cover`

Correct each test failure, lint message, and type error before you finish a
task.

### Do not walk the tree with a raw file globber

The dev shell (`devenv.nix`) puts `GOPATH` in `.direnv/`, **inside the repository**. A command
that walks the working directory therefore reads the whole Go module cache:
`gofmt -l .` reports thousands of vendored files, and `grep -r` and bare
`find` are equally noisy.

Go's `./...` pattern skips directories that start with `.`, so `go build`,
`go vet`, `go test`, and `golangci-lint run ./...` are all safe as written
above. When you need a list of files, ask git:

```bash
git ls-files --cached --others --exclude-standard '*.go'
```

`--others` adds a file you have just written but not staged — without it a
new package is never checked — and `--exclude-standard` honours
`.gitignore`, which is what keeps `.direnv/` out. `task fmt-check` uses
exactly this command. BONNIE's sandbox-backed `grep` and `find` tools do not honour `.gitignore`.
They prune `.git` directories and bound traversal; use a narrow path or glob.
Do not confuse these tools with Kit's host core tools, which remain disabled.

The CGO-free build is proven, not assumed:

```bash
CGO_ENABLED=0 go build ./...
```

## Testing instructions

- CI is in [`.github/workflows/ci.yml`](.github/workflows/ci.yml). The `test`
  job builds, vets, tests with `-race`, and builds again with `CGO_ENABLED=0`.
  Hosted CI skips `TestBrowserLiveState` and `TestBrowserEndToEnd`; local
  `task check` and `task ci` do not. Browser, Docker, Landlock and KVM checks
  depend on host support; report skips and setup failures, not assumed passes.
  The `lint` job runs `golangci-lint`.
- Use `t.Parallel()` by default.
- Use `fakeAgent` from `runtime/runner_test.go` to test the executor. Do not
  call a live model in a standard test.
- To test what a real Kit does with BONNIE's options and hooks, use
  `internal/fakemodel`: `fakemodel.New(replies...).Option()` builds a real
  `*kit.Kit` whose model answers from a script and records each request.
  See `runtime/kit_seams_test.go` and `sandbox/kit_discovery_test.go`. Make
  the Kit hermetic (no `~/.kit.yml`, context files, skills, extensions or
  agents) unless that discovery is what the test is about.
- Each durability claim needs a test that crosses a process boundary in
  spirit: make a second `Runner` that shares the journal only. See
  `TestResumeAcrossProcessBoundary`.
- Live-model tests use the `integration` build tag and a provider key
  (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, or `GEMINI_API_KEY`). The
  decision-model test uses `OPENROUTER_API_KEY` or
  `BONNIE_TEST_DECISION_MODEL`. They must skip cleanly without a key, never
  fail. Run them with `task test-live`.
- Add or update tests for the code you change, also when nobody asks.
- Disable an intermittent test with `flaky.Skip(t, "<symptom>")` from
  `internal/flaky`; do not delete it or loop on re-runs. Run the disabled
  tests with `BONNIE_RUN_FLAKY=1`. When you fix one, delete its `Skip` call.
  `depguard` (`flaky-in-tests-only`) keeps the package out of shipped code.

## Code style

- **Imports**: stdlib → third-party → local, with a blank line between groups.
- **Naming**: camelCase for unexported, PascalCase for exported.
- **Errors**: always examine them. Wrap with
  `fmt.Errorf("bonnie: context: %w", err)`.
- **Sentinel errors**: declare at package level, test with `errors.Is`.
- **Types**: prefer `any` to `interface{}`.
- **JSON**: snake_case tags, with `omitempty` where it applies.
- **Context**: the first parameter of each blocking operation.
- **Godoc**: each exported symbol gets a doc comment. BONNIE is a public
  framework; the doc comment is part of the API.

## Architecture notes

```
L4  CLI, evals, traces                 CLI and evals (eval/) implemented
L3  channel/    inbound transports     http, chat, slack, discord, telegram,
                                       github, nats, iroh, natsapi implemented
L2  discovery   agent/ tree + codegen  default layout, init, codegen, dev,
                                       build; configuration is code
L1  runtime/    durable run executor   implemented
L0  kit/pkg/kit                        upstream, unmodified
```

The root package is the entry point an agent tree calls. It owns the serving
and the default layout constants, and the CLI calls the same code, so the two
cannot drift.

### Durability seams (`runtime/`)

BONNIE gets durability from four public Kit extension points. Learn them
before you change `runtime/`.

| Need | Kit public API | BONNIE file |
|---|---|---|
| Journal each message | `Options.SessionManager` | `session.go` |
| Checkpoint each step | `Kit.OnStepFinish` | `runner.go` |
| Inject replayed context | `Kit.OnContextPrepare` | `runner.go` |
| Suspend for human input | `ToolOutput{Halt, FinalValue}` | `suspend.go` |

- **`Halt` ends the agent loop** from Kit `v0.113.3`
  ([mark3labs/kit#147](https://github.com/mark3labs/kit/issues/147)). Before
  it, Kit asked the model again with every tool, and `request_approval` held
  nothing back. Do not lower the Kit pin below `v0.113.3`. Guard tests:
  `TestKitApprovalBlocksTheActionUntilAnswered` and
  `TestKitSuspendAndResumeAcrossProcessBoundary`, which require exactly one
  model call in the turn that halts.
- `Session` implements all 20 methods of `kit.SessionManager` (the count was
  recorded as 21 until `v0.106.0` was verified; it was wrong). The assertion
  `var _ kit.SessionManager = (*Session)(nil)` in `session.go` is a deliberate
  tripwire: if Kit breaks the v0.x freeze and widens the interface, the build
  breaks here first. `Session` also implements `kit.StepAppender`
  (`AppendStep`), so a tool-calling step reaches the journal as one atomic
  write.
- `Agent` (`runtime/runner.go`) is an interface, not `*kit.Kit`. This keeps
  the executor testable without credentials, and documents how small the Kit
  surface actually is. Do not replace it with a concrete type.
- Records are append-only. `Replay` must be deterministic.
- **Replay must stay lossless.** `Record.Payload` holds the JSON-encoded
  `kit.LLMMessage`. `Record.Text` is a display-only projection. Never rebuild
  a message from `Text` alone, because that drops tool calls silently. Guard
  test: `runtime/replay_fidelity_test.go`.
- **Decisions are journalled metadata.** `Session.Decide`
  (`runtime/decision.go`) writes one `RecordDecision` for each call that
  reaches the `Decider`, also for a failure. Restore skips it. A keyed call
  returns the stored answer, also in a new process; a key reused with
  different input is an error. The record never holds the state or a
  provider error body. Guard tests: `TestDecideKeyAcrossProcessBoundary`,
  `TestDecideToolRecoversFromJournal`.
- **Tracing is an observer, not a Kit seam.** `runtime.Observer` sees live
  turns only; replay, snapshots, and rebuilt streams must never reach it. The
  runtime imports no tracing library: package `observe` implements the
  interface with OpenTelemetry. A `RecordTurn` payload holds the turn's W3C
  trace carrier, so a recovering process continues the trace. A turn record
  without a payload stays valid. Guard tests: `runtime/observer_test.go`,
  `observe/observe_test.go`.

### The journal is SQLite and must stay CGO-free

`runtime/sqlitejournal.go` keeps one `<root>/journal.db` with WAL and one
transaction per step. The driver is `modernc.org/sqlite`, which is pure Go.

- Never use `github.com/mattn/go-sqlite3` or another driver that needs C.
  `bonnie build` promises one static binary, and `goreleaser` cross-compiles
  four targets from one machine.
- Put settings in the DSN, not in a `PRAGMA` after `sql.Open`. A pragma
  applies to one pooled connection, not to the pool.
- Do not delete the torn-write repair (`runtime/repair.go`). Runs imported
  from the older JSONL format, and third-party journals, still have the shape
  it corrects.

### Configuration is code

There is no manifest file. A setting is a file at a fixed path or a Go option,
never both. Do not add a configuration file.

### Examples are agent trees, managed with the CLI

Each directory under `examples/` is an agent tree made with
`bonnie init <name>`: its own Go module with `instructions.md`, `main.go`,
`bonnie_gen.go`, `skills/`, `context/`, `go.mod`, and `go.sum`. A user runs it
with `bonnie dev` and ships it with `bonnie build`. It is **never** a
package in BONNIE's module run with `go run` — that was the old shape, and it
showed readers a way to run BONNIE that no user uses.

- Context files under `context/` are copied into each run; they are not prompt
  text.
- The prompt is `instructions.md`. `main.go` must not call
  `WithSystemPrompt`, `WithInstructions`, `WithSkills`, or `WithContextFiles`.
- `go.mod` pins a released bonnie and has no `replace`.
- `bonnie_gen.go` is committed and current: `task examples-gen`.
- After a release is tagged, `task examples-pin TAG=vX.Y.Z` (see
  `docs/RELEASE.md`).

`examples/examples_test.go` enforces all of this in `go test ./...`, and
compiles every tree against the checkout, because `./...` does not reach a
nested module. The CI `examples` job builds each tree as a user does: with
`bonnie build` against its pinned release. Do not weaken the guard to make an
example easier to write; change the example.

### Evals are Go tests

Package `eval` drives an agent in process (`Agent.WithRuntime`) and grades
it. An eval is a test in an agent tree, in a `*_eval_test.go` file with
`//go:build eval`, so `go test ./...` never calls a live model. `bonnie eval`
runs `go test -tags eval -json` and reads the score lines.

- The checks read the journal, never a parsed stream.
- The decision model is the recommended judge; a chat model is the second.
  A judge never falls back to the agent's own `WithDecisionModel`, and a
  judgment that cannot ask a model fails the eval. It never skips.
- Judge calls are not journalled. They grade the run; they are not part of it.
- `cmd/bonnie` and `internal/evalui` do not import `eval`, because `eval`
  imports `testing`. `internal/evalui` copies the record shapes and the
  variable names; `TestNamesMatchEval` keeps the copies equal.
- `bonnie eval` keeps each run in `.bonnie/evals/<id>`: `results.json` and
  each eval's journal (`BONNIE_EVAL_DIR`). The interface (`internal/evalui`)
  is the default on a terminal; it opens a journal in `internal/runsui`.
- A scaffolded `main.go` builds the agent in `newAgent`, so an eval tests the
  options the binary ships.

### Terminal rendering

BONNIE shares its terminal interface between `bonnie dev`, `bonnie chat`,
and compiled agents' `chat` commands (`internal/tui`, charm's
bubbletea/bubbles/lipgloss v2, with herald-md for assistant markdown).
Shared operator commands live in `internal/agentcmd`; the run inspector lives
in `internal/inspect`. The CLI and compiled agent's `Agent.Serve` use Cobra
and Fang for flags, help, and startup errors. `Agent.Run` and the
layered framework packages stay terminal-free. A host that wants an off-screen
conversation uses the HTTP channel. The hard boundary is the public-Kit-SDK rule above, and it extends
here: the TUI talks to the wire the channel exposes, never to Kit internals.
`internal/tui` imports `wire` and `client`, not `runtime`.

### Clients stay small

Packages `wire`, `wire/nats`, and `client/...` do not import `runtime`,
`channel/...`, or `sandbox` in shipped code, so a program that only talks to
an agent does not link the executor or the SQLite journal. The server packages
keep their names as aliases (`runtime.Run = wire.Run`,
`channel/nats.Task = wire/nats.Task`). `depguard` (`clients-stay-small`)
enforces this.

## Commit and PR instructions

- Use conventional commits: `feat:`, `fix:`, `docs:`, `test:`, `chore:`,
  `refactor:`. Add `!` for a breaking change.
- Write what changed and why, not the process you followed.
- Branch from `master`.
- Run `task check` before each commit.
- Make sure no new import of `kit/internal/*` or `charm.land/fantasy` exists,
  and no import of `internal/fakemodel` outside test code.
- Complete each box in the PR template.
- Release steps are in [`docs/RELEASE.md`](docs/RELEASE.md). Keep
  `CHANGELOG.md` current.
