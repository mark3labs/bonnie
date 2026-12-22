# Changelog

All notable changes to BONNIE are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.39.2] — 2026-12-22

**NATS JetStream pull workers stay on pull consumers, and Go dependencies are
updated.** This is a PATCH release: it fixes NATS pull-fetch rotation and
interrupted-turn cancellation classification, refactors internal helpers from a
code audit, and updates Go dependencies including Kit (`v0.151.0`), `templ`
(`v0.3.1118`), `modernc.org/sqlite` (`v1.64.0`), and `go-iroh` (`v0.7.0`). The
Go directive in `go.mod` moves to `1.27.4`. No exported Go symbol is added,
removed, or changed. The journal format and the run executor do not change.
BONNIE remains early and experimental. No release is proven in production. Do
not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. A keyed
  decision is answered from the journal after a restart. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Fixed

- **NATS JetStream workers no longer rotate through control subscriptions
  (#67).** `bindJetStreamConsumers` now returns pull subscriptions separately
  from `c.subs`, so workers fetch only from JetStream pull consumers while
  shutdown still drains every subscription.
- **Runtime cancellation classification on interrupted turns (#67).** A
  cancelled turn context now checks journalled cancellation requests before
  classifying the run as `RunInterrupted`, matching the factory error path so
  an explicit cancellation is recorded as `RunCancelled`.

### Changed

- **Go toolchain and dependencies updated.** `go.mod` moves to Go `1.27.4`,
  `github.com/mark3labs/kit` to `v0.151.0`, `github.com/a-h/templ` to
  `v0.3.1118` (with regenerated `web/views_templ.go`), `modernc.org/sqlite` to
  `v1.64.0`, and `github.com/tmc/go-iroh` to `v0.7.0`.
- **Internal code audit refactoring (#67).** Decomposed internal helpers across
  `channel/nats`, `client/nats`, `runtime`, `sandbox`,
  `internal/workspaceskills`, and the terminal UI packages.

### Known limits

- **Webhook delivery claims are in memory.** `chat.Claims` holds at most 4096
  delivery IDs and starts again from empty when it is full. A restart forgets
  them. A repeated delivery after either event is admitted again.
- **Evals call live models and run real tools.** `bonnie eval` sends real
  requests to the agent's model and to the judge, and each request can cost
  money. Judge calls are not journalled. There are no tool stubs and no remote
  targets: an eval runs the agent's own tools in its sandbox, with their real
  effects. A judge score is a model's opinion, not a proof. The saved runs in
  `.bonnie/evals` hold each eval's full journal; protect them.
- **A dynamic agent binary names a fixed loader.** `bonnie build` names the
  standard glibc loader, or the musl one on a musl host. A host with no
  loader at that path, such as NixOS without nix-ld, needs a binary built
  with `--native-loader`, and that binary runs only where the toolchain's
  loader path exists. A static binary does not name a loader.
- **The self-contained example is not one static binary.** Its model runs
  through Kronk and llama.cpp, so `bonnie build` makes a binary that loads
  `libffi` and llama.cpp's shared libraries when it starts. The first start
  downloads about 2 GB into `~/.kronk` and needs a network connection. The
  model has its own license, not Apache 2.0.
- **The model database refresh changes a shared cache.** `update models`
  writes Kit's per-user cache outside every sandbox, and other agents of that
  user read it on their next load. Use only trusted catalog sources. A
  cancellation or an output error does not undo an update that Kit committed.
  Running agents must restart to use it. Disabling the command does not stop
  Kit from reading the cache.
- **Mouse copy needs OSC 52.** A terminal without OSC 52, such as GNOME
  Terminal, does not get the selection, except inside tmux. Use Shift+drag
  there. On the trace and journal tabs of `bonnie runs` a selection marks
  screen cells, so a scroll or a key drops it. In `bonnie eval` a key, the
  wheel, or another eval drops the selection in the detail.
- **A decision is a probability, not an authorization.** Enforce access rules
  in host code; keep the sandbox and the network policy as the hard limits. A
  keyed decision is not exactly once: if the process stops after the model
  answers and before the record is written, the next call asks again and can
  cost money. `Agent.Decide` has no run and writes no record. The startup
  check proves that Kit can call the model, not that its credentials or URL
  settings work. The `decide` tool takes text only, at most 32 KiB and 16
  questions. Captured decision answers are output content.
- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Each built-in sandbox supports it; a custom sandbox must implement
  `sandbox.SkillDiscovery`. Local and Landlock need Linux `openat2`. Docker and
  Microsandbox scan in the guest and need `sh`, `stat` and `head` in the image.
  The guest can replace its own programs, so the guest checks are weaker than
  the host ones; the host applies each limit again to the reply. Over-limit
  skills are skipped, not truncated; a scan that fails or times out keeps the
  last complete catalogue. Saved catalogues hold instruction text, so protect
  the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept; publish output before completion. CLI serve does not sweep
  sandboxes. Locks are local to one Runner; deletion callbacks must be safe to
  repeat. Shared directories and custom factories cannot use automatic cleanup.
  Only Landlock and Local support shared directories; use one server and no
  context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** `auth login <provider>`
  stores an API key in Kit's per-user store, outside every sandbox, and other
  agents of that user read it. Protect and persist the store. A stored key
  takes precedence over the provider's environment variable. The only OAuth
  login is OpenAI ChatGPT/Codex; it needs a loopback callback on port 1455
  with no manual fallback. GitHub Copilot login is refused. A key is not
  checked against the provider when it is stored. Restart agents to load
  changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.
- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.39.1] — 2026-12-05

**A failed scheduled run no longer stops the agent from starting.** This is a
PATCH release: it corrects the record that the schedule engine saves for a
failed run, and it reads journals that already hold the bad record. No
exported Go symbol is removed or changed; `schedule.Work` gets an
`UnmarshalJSON` method. The journal format and the run executor do not
change. BONNIE remains early and experimental. No release is proven in
production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. A keyed
  decision is answered from the journal after a restart. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Fixed

- **A failed scheduled run no longer stops the agent from starting.** The
  schedule engine saved a failed run with its error value, which encodes as a
  JSON object and cannot be decoded. Every later start replayed that record
  and exited with `schedule: decode occurrence`. The engine now saves the
  message only, in the occurrence's `Error`, and reads journals that already
  hold such a record.

### Known limits

- **Webhook delivery claims are in memory.** `chat.Claims` holds at most 4096
  delivery IDs and starts again from empty when it is full. A restart forgets
  them. A repeated delivery after either event is admitted again.
- **Evals call live models and run real tools.** `bonnie eval` sends real
  requests to the agent's model and to the judge, and each request can cost
  money. Judge calls are not journalled. There are no tool stubs and no remote
  targets: an eval runs the agent's own tools in its sandbox, with their real
  effects. A judge score is a model's opinion, not a proof. The saved runs in
  `.bonnie/evals` hold each eval's full journal; protect them.
- **A dynamic agent binary names a fixed loader.** `bonnie build` names the
  standard glibc loader, or the musl one on a musl host. A host with no
  loader at that path, such as NixOS without nix-ld, needs a binary built
  with `--native-loader`, and that binary runs only where the toolchain's
  loader path exists. A static binary does not name a loader.
- **The self-contained example is not one static binary.** Its model runs
  through Kronk and llama.cpp, so `bonnie build` makes a binary that loads
  `libffi` and llama.cpp's shared libraries when it starts. The first start
  downloads about 2 GB into `~/.kronk` and needs a network connection. The
  model has its own license, not Apache 2.0.
- **The model database refresh changes a shared cache.** `update models`
  writes Kit's per-user cache outside every sandbox, and other agents of that
  user read it on their next load. Use only trusted catalog sources. A
  cancellation or an output error does not undo an update that Kit committed.
  Running agents must restart to use it. Disabling the command does not stop
  Kit from reading the cache.
- **Mouse copy needs OSC 52.** A terminal without OSC 52, such as GNOME
  Terminal, does not get the selection, except inside tmux. Use Shift+drag
  there. On the trace and journal tabs of `bonnie runs` a selection marks
  screen cells, so a scroll or a key drops it. In `bonnie eval` a key, the
  wheel, or another eval drops the selection in the detail.
- **A decision is a probability, not an authorization.** Enforce access rules
  in host code; keep the sandbox and the network policy as the hard limits. A
  keyed decision is not exactly once: if the process stops after the model
  answers and before the record is written, the next call asks again and can
  cost money. `Agent.Decide` has no run and writes no record. The startup
  check proves that Kit can call the model, not that its credentials or URL
  settings work. The `decide` tool takes text only, at most 32 KiB and 16
  questions. Captured decision answers are output content.
- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Each built-in sandbox supports it; a custom sandbox must implement
  `sandbox.SkillDiscovery`. Local and Landlock need Linux `openat2`. Docker and
  Microsandbox scan in the guest and need `sh`, `stat` and `head` in the image.
  The guest can replace its own programs, so the guest checks are weaker than
  the host ones; the host applies each limit again to the reply. Over-limit
  skills are skipped, not truncated; a scan that fails or times out keeps the
  last complete catalogue. Saved catalogues hold instruction text, so protect
  the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** `auth login <provider>`
  stores an API key in Kit's per-user store, outside every sandbox, and other
  agents of that user read it. Protect and persist the store. A stored key
  takes precedence over the provider's environment variable. The only OAuth
  login is OpenAI ChatGPT/Codex; it needs a loopback callback on port 1455
  with no manual fallback. GitHub Copilot login is refused. A key is not
  checked against the provider when it is stored. Restart agents to load
  changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.39.0] — 2026-12-01

**`auth login` stores provider API keys, and workspace skills work in each
built-in sandbox.** This is a MINOR release under the pre-1.0 convention: it
adds API key storage to `auth login <provider>`, workspace skill discovery in
Docker and Microsandbox, package `wire/nats`, and `chat.Claims`. No exported
Go symbol is removed: the NATS names in `channel/nats` and `client/nats` are
aliases of the `wire/nats` types. The `bonnie-skillfs` helper is removed; no
code installed it. The journal format and the run executor do not change.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. A keyed
  decision is answered from the journal after a restart. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Added

- `auth login <provider>` stores an API key for any provider in Kit's model
  database, in the CLI and in each compiled agent. The key comes from a hidden
  prompt or from standard input (`--api-key-stdin`), never from an argument.
  `--region` stores the region of an `amazon-bedrock` key.
  `auth login openai --api-key-stdin` stores an OpenAI API key; without the
  flag, `auth login openai` is still ChatGPT/Codex OAuth.
- Package `wire/nats` holds the NATS task protocol: `Task`, `Answer`,
  `Result`, `Target`, `StatusEvent`, `StatusRequest`, `CancelRequest`,
  `Status`, `Subjects`, the subject rules, the default stream names, and
  `EnsureStream`. It imports no executor, journal, or server channel.
- `chat.Claims` is a bounded set of platform delivery IDs. The Slack, GitHub,
  and Discord channels use it to refuse a repeated webhook delivery; an
  adapter of your own can use it too.
- **Workspace skills work in Docker and Microsandbox.** `WithWorkspaceSkills`
  now scans the workspace of these sandboxes in the guest, through the
  execution path that the tools use. The image needs `sh`, `stat` and `head`.
  Before, these sandboxes returned an unsupported error.

### Changed

- **`client/nats` no longer links the executor or the SQLite journal.** It
  imports `wire` and `wire/nats`, not `runtime` and `channel/nats`. The names
  in `channel/nats` and `client/nats` are aliases of the `wire/nats` types, and
  the `channel/nats` functions call the `wire/nats` ones, so code that uses
  them does not change. `depguard` (`clients-stay-small`) keeps `wire/...` and
  `client/...` free of `runtime`, `channel/...`, and `sandbox`.
- The terminal interface (`internal/tui`) imports `wire`, not `runtime`.
  `bonnie runs` and `bonnie eval` take their palette and panel layout from one
  internal package. No screen changes.
- **The development shell is [devenv](https://devenv.sh), not the flake.**
  `devenv.nix` and `devenv.yaml` replace `devShells` in `flake.nix`; enter the
  shell with `devenv shell`, or `direnv allow` through `.envrc`. The tools,
  `GOPATH` under `.direnv/`, and `LD_LIBRARY_PATH` do not change. The flake
  still supplies the packages, apps, and overlay that a user installs.

### Removed

- The `bonnie-skillfs` guest helper, `scripts/build-skillfs.sh`, and the two
  helper binaries that each release embedded. No code installed them.

### Fixed

- The documentation site serves visible static HTML for each page, not hidden
  page text, and its JSON-LD stays valid when the `SearchAction` is removed.

### Known limits

- **Webhook delivery claims are in memory.** `chat.Claims` holds at most 4096
  delivery IDs and starts again from empty when it is full. A restart forgets
  them. A repeated delivery after either event is admitted again.
- **Evals call live models and run real tools.** `bonnie eval` sends real
  requests to the agent's model and to the judge, and each request can cost
  money. Judge calls are not journalled. There are no tool stubs and no remote
  targets: an eval runs the agent's own tools in its sandbox, with their real
  effects. A judge score is a model's opinion, not a proof. The saved runs in
  `.bonnie/evals` hold each eval's full journal; protect them.
- **A dynamic agent binary names a fixed loader.** `bonnie build` names the
  standard glibc loader, or the musl one on a musl host. A host with no
  loader at that path, such as NixOS without nix-ld, needs a binary built
  with `--native-loader`, and that binary runs only where the toolchain's
  loader path exists. A static binary does not name a loader.
- **The self-contained example is not one static binary.** Its model runs
  through Kronk and llama.cpp, so `bonnie build` makes a binary that loads
  `libffi` and llama.cpp's shared libraries when it starts. The first start
  downloads about 2 GB into `~/.kronk` and needs a network connection. The
  model has its own license, not Apache 2.0.
- **The model database refresh changes a shared cache.** `update models`
  writes Kit's per-user cache outside every sandbox, and other agents of that
  user read it on their next load. Use only trusted catalog sources. A
  cancellation or an output error does not undo an update that Kit committed.
  Running agents must restart to use it. Disabling the command does not stop
  Kit from reading the cache.
- **Mouse copy needs OSC 52.** A terminal without OSC 52, such as GNOME
  Terminal, does not get the selection, except inside tmux. Use Shift+drag
  there. On the trace and journal tabs of `bonnie runs` a selection marks
  screen cells, so a scroll or a key drops it. In `bonnie eval` a key, the
  wheel, or another eval drops the selection in the detail.
- **A decision is a probability, not an authorization.** Enforce access rules
  in host code; keep the sandbox and the network policy as the hard limits. A
  keyed decision is not exactly once: if the process stops after the model
  answers and before the record is written, the next call asks again and can
  cost money. `Agent.Decide` has no run and writes no record. The startup
  check proves that Kit can call the model, not that its credentials or URL
  settings work. The `decide` tool takes text only, at most 32 KiB and 16
  questions. Captured decision answers are output content.
- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Each built-in sandbox supports it; a custom sandbox must implement
  `sandbox.SkillDiscovery`. Local and Landlock need Linux `openat2`. Docker and
  Microsandbox scan in the guest and need `sh`, `stat` and `head` in the image.
  The guest can replace its own programs, so the guest checks are weaker than
  the host ones; the host applies each limit again to the reply. Over-limit
  skills are skipped, not truncated; a scan that fails or times out keeps the
  last complete catalogue. Saved catalogues hold instruction text, so protect
  the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** `auth login <provider>`
  stores an API key in Kit's per-user store, outside every sandbox, and other
  agents of that user read it. Protect and persist the store. A stored key
  takes precedence over the provider's environment variable. The only OAuth
  login is OpenAI ChatGPT/Codex; it needs a loopback callback on port 1455
  with no manual fallback. GitHub Copilot login is refused. A key is not
  checked against the provider when it is stored. Restart agents to load
  changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.38.0] — 2026-10-30

**Each step names its model, and `bonnie eval` has a reference example.**
This is a MINOR release under the pre-1.0 convention: it adds
`runtime.StepModel` and a `model` field in the `step` record payload, and the
`examples/refund-desk` agent tree. `bonnie runs` and `bonnie eval` show the
model, and the `bonnie eval` interface takes the mouse. No exported Go symbol
is removed. An older journal stays valid: its step records have no model. The
run executor changes only the step payload; the channels and package `eval`
do not change. BONNIE remains early and experimental. No release is proven
in production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. A keyed
  decision is answered from the journal after a restart. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Added

- **`examples/refund-desk`**, the reference for `bonnie eval`: a refund
  assistant with `lookup_order` and `issue_refund`, and evals that use a
  dataset, run checks, a `Choice` and a `Bool` judge, `JudgeAll` on the
  transcript, the language-model judge, and an approval across `Restart`.
- **Each step record names its model.** The `step` payload adds `model`,
  the `provider/model` that Kit reports for the step, and
  `runtime.StepModel` reads it. The payload keeps its `kind` and `prompt`,
  so a reader that decodes a `SuspendRequest` is not changed. An older step
  record has no model.
- **`bonnie runs` shows the model.** Overview names the model of the latest
  step, and the Trace and Journal tabs name the model of each step. Before,
  the Overview line showed only a model change in the middle of a run.
- **`bonnie eval` shows the models.** The Scores tab names the agent's model,
  from the steps in the eval's journal, and the model of each decision and
  language-model judge. The Conversation tab names the agent's model.
- **The `bonnie eval` interface takes the mouse.** A click selects an eval or
  a tab and moves the focus, the wheel scrolls the panel under the pointer,
  and a drag over the detail copies its text, as in `bonnie runs`.

### Changed

- `task examples` and `TestExamplesBuildAgainstThisCheckout` vet each tree
  with the `eval` build tag, so an example's `*_eval_test.go` files compile
  against the checkout and the pinned release. Before, no check compiled
  them.

### Known limits

- **Evals call live models and run real tools.** `bonnie eval` sends real
  requests to the agent's model and to the judge, and each request can cost
  money. Judge calls are not journalled. There are no tool stubs and no remote
  targets: an eval runs the agent's own tools in its sandbox, with their real
  effects. A judge score is a model's opinion, not a proof. The saved runs in
  `.bonnie/evals` hold each eval's full journal; protect them.
- **A dynamic agent binary names a fixed loader.** `bonnie build` names the
  standard glibc loader, or the musl one on a musl host. A host with no
  loader at that path, such as NixOS without nix-ld, needs a binary built
  with `--native-loader`, and that binary runs only where the toolchain's
  loader path exists. A static binary does not name a loader.
- **The self-contained example is not one static binary.** Its model runs
  through Kronk and llama.cpp, so `bonnie build` makes a binary that loads
  `libffi` and llama.cpp's shared libraries when it starts. The first start
  downloads about 2 GB into `~/.kronk` and needs a network connection. The
  model has its own license, not Apache 2.0.
- **The model database refresh changes a shared cache.** `update models`
  writes Kit's per-user cache outside every sandbox, and other agents of that
  user read it on their next load. Use only trusted catalog sources. A
  cancellation or an output error does not undo an update that Kit committed.
  Running agents must restart to use it. Disabling the command does not stop
  Kit from reading the cache.
- **Mouse copy needs OSC 52.** A terminal without OSC 52, such as GNOME
  Terminal, does not get the selection, except inside tmux. Use Shift+drag
  there. On the trace and journal tabs of `bonnie runs` a selection marks
  screen cells, so a scroll or a key drops it. In `bonnie eval` a key, the
  wheel, or another eval drops the selection in the detail.
- **A decision is a probability, not an authorization.** Enforce access rules
  in host code; keep the sandbox and the network policy as the hard limits. A
  keyed decision is not exactly once: if the process stops after the model
  answers and before the record is written, the next call asks again and can
  cost money. `Agent.Decide` has no run and writes no record. The startup
  check proves that Kit can call the model, not that its credentials or URL
  settings work. The `decide` tool takes text only, at most 32 KiB and 16
  questions. Captured decision answers are output content.
- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Only Local, Landlock, and custom `sandbox.SkillDiscovery` implementations
  support it; built-in Docker and Microsandbox discovery returns an unsupported
  error, and the packaged `bonnie-skillfs` helper does not enable it. Linux
  `openat2` is required. Over-limit skills are skipped, not truncated; a scan
  that fails or times out keeps the last complete catalogue. Saved catalogues
  hold instruction text, so protect the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.37.0] — 2026-10-29

**An agent tree can grade its agent with evals.** This is a MINOR release
under the pre-1.0 convention: it adds package `eval`, the `bonnie eval`
command, and `bonnie build --native-loader`. `bonnie init` writes `main.go`
with a `newAgent` function. No exported Go symbol is removed. The run
executor, the journal, and the channels do not change. BONNIE remains early
and experimental. No release is proven in production. Do not use it for work
whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. A keyed
  decision is answered from the journal after a restart. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Fixed

- **`bonnie build` names the standard Linux loader.** A tree that loads a C
  library at run time through purego (`examples/self-contained-agent`) is
  dynamically linked, also with `CGO_ENABLED=0`. With the Go toolchain from
  nixpkgs, the binary named a loader in `/nix/store` and stopped on other
  hosts with `cannot execute: required file not found`. For a Linux target,
  `bonnie build` now passes the linker `-I` with the loader that upstream Go
  names for the target `GOARCH` (`/lib64/ld-linux-x86-64.so.2` on amd64), or
  the musl one on a host that has only musl. `-I` wins over the toolchain
  default in each toolchain; `GO_LDSO` in the build environment does not,
  because only the nixpkgs linker reads it. The `-I` is added to the
  `-ldflags` in `GOFLAGS`, and a `-I` there is kept. A static binary does not
  change.

### Added

- **`bonnie build --native-loader`** keeps the Go toolchain's own loader, for
  a binary that runs on a NixOS host without nix-ld.
- **Evals: package `eval` and `bonnie eval`.** An eval is a Go test in an
  agent tree (`*_eval_test.go`, `//go:build eval`). `eval.New` opens the real
  agent in process on a temporary journal. `Send`, `Respond` and `Restart`
  drive one run; `Restart` opens a new runtime that shares only the journal.
  Run checks on `eval.Turn` (`Succeeded`, `Suspended`, `CalledTool`,
  `CalledToolWith`, `NotCalledTool`, `NoFailedTools`, `MaxSteps`) and
  `e.Check` with matchers are gates, and read the journal. A `Score` is soft
  by default: `AtLeast`/`AtMost` set a threshold, `Gate` makes it fatal, and
  strict mode (`--strict`, `BONNIE_EVAL_STRICT`) makes each miss fatal. The
  recommended judge is a decision model (`Judge`, `JudgeAll` with `Bool`,
  `Rubric` and `Choice` questions); `JudgeLLM` asks a chat model for a score
  and a reason. `turn.Decided` grades the agent's own decision records. A
  judgment with no model fails the eval. `bonnie eval` generates the wiring,
  runs `go test -tags eval -json`, prints each eval and score, and fails on a
  tree with no evals. Tool stubs and remote targets are not included.
- **`bonnie eval` has a terminal interface, and keeps each run.** On a
  terminal it shows the evals live, then each score, failure and
  conversation; `o` opens an eval's journal in the run console. `--tui=false`,
  `--json`, or output that is not a terminal give the plain table. Each run
  is saved in `.bonnie/evals/<id>` with each eval's journal
  (`BONNIE_EVAL_DIR`); `bonnie eval show` and `bonnie eval list` read them,
  and `--keep` (default 10) limits how many are kept. In the interface, `r`
  reruns the selected eval and `R` each failed eval, as a new saved run that
  names the run it came from. A rerun keeps the whole suite: it replaces only
  the results of the evals it runs, marks the others with the run that made
  them, and counts the whole suite. Prune keeps a run that a kept run
  carries results from. A rerun runs `go test` once for each package
  and parent test with an anchored `-run` pattern, because one pattern
  cannot name subtests of two parents without their cross product.
- **`bonnie init` writes `main.go` with a `newAgent` function** that `main`
  serves and each eval calls, so an eval tests the options the binary ships.
  An existing tree keeps working; move the `bonnie.New` call into `newAgent`
  before you write evals.

### Changed

- **No BONNIE code imports `charm.land/fantasy`, also not a test.** Kit
  `v0.139.0` aliases `fantasy.LanguageModel` as `kit.LLMLanguageModel`, and
  each type its methods take (`kit.LLMCall`, `kit.LLMResponse`,
  `kit.LLMStreamResponse`, ...). `internal/fakemodel` and the tests now use
  these aliases. `fantasy` is `// indirect` in `go.mod`. The `depguard` rule
  `fantasy-in-tests-only` is now `no-fantasy`, which denies the import in
  every file. The earlier statement that Kit does not alias the types of
  `LanguageModel` was wrong for this pin.
- **The Nix package installs the newest release, not `master`.** `flake.nix`
  pins a `bonnie-release` input to a tag, and `nix/bonnie.nix` builds that
  source with its version (it reported `0.7.0` before). The installed `msb`
  comes from the same release. The dev shell still uses the working tree. A
  new `nix-release-pin` job in `release.yml` moves the pin, `flake.lock`, and
  `vendorHash` after each tag, with `scripts/bump-flake-release-pin.sh` and
  `scripts/update-flake-vendor-hash.sh`. The Nix build no longer runs the
  tests: CI tested the release, and the Nix sandbox has no network for the
  tests that build an agent module.

### Known limits

- **Evals call live models and run real tools.** `bonnie eval` sends real
  requests to the agent's model and to the judge, and each request can cost
  money. Judge calls are not journalled. There are no tool stubs and no remote
  targets: an eval runs the agent's own tools in its sandbox, with their real
  effects. A judge score is a model's opinion, not a proof. The saved runs in
  `.bonnie/evals` hold each eval's full journal; protect them.
- **A dynamic agent binary names a fixed loader.** `bonnie build` names the
  standard glibc loader, or the musl one on a musl host. A host with no
  loader at that path, such as NixOS without nix-ld, needs a binary built
  with `--native-loader`, and that binary runs only where the toolchain's
  loader path exists. A static binary does not name a loader.
- **The self-contained example is not one static binary.** Its model runs
  through Kronk and llama.cpp, so `bonnie build` makes a binary that loads
  `libffi` and llama.cpp's shared libraries when it starts. The first start
  downloads about 2 GB into `~/.kronk` and needs a network connection. The
  model has its own license, not Apache 2.0.
- **The model database refresh changes a shared cache.** `update models`
  writes Kit's per-user cache outside every sandbox, and other agents of that
  user read it on their next load. Use only trusted catalog sources. A
  cancellation or an output error does not undo an update that Kit committed.
  Running agents must restart to use it. Disabling the command does not stop
  Kit from reading the cache.
- **Mouse copy needs OSC 52.** A terminal without OSC 52, such as GNOME
  Terminal, does not get the selection, except inside tmux. Use Shift+drag
  there. On the trace and journal tabs of `bonnie runs` a selection marks
  screen cells, so a scroll or a key drops it.
- **A decision is a probability, not an authorization.** Enforce access rules
  in host code; keep the sandbox and the network policy as the hard limits. A
  keyed decision is not exactly once: if the process stops after the model
  answers and before the record is written, the next call asks again and can
  cost money. `Agent.Decide` has no run and writes no record. The startup
  check proves that Kit can call the model, not that its credentials or URL
  settings work. The `decide` tool takes text only, at most 32 KiB and 16
  questions. Captured decision answers are output content.
- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Only Local, Landlock, and custom `sandbox.SkillDiscovery` implementations
  support it; built-in Docker and Microsandbox discovery returns an unsupported
  error, and the packaged `bonnie-skillfs` helper does not enable it. Linux
  `openat2` is required. Over-limit skills are skipped, not truncated; a scan
  that fails or times out keeps the last complete catalogue. Saved catalogues
  hold instruction text, so protect the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.36.0] — 2026-10-28

**An agent can run its model on the CPU, and `bonnie dev` keeps its output
in the transcript.** This is a MINOR release under the pre-1.0 convention: it
removes the `install.sh --no-checks` flag, raises the `go` line in `go.mod` to
`1.27.2`, raises the Kit pin to `v0.139.0`, and adds
`examples/self-contained-agent`. No exported Go symbol is added or removed.
The run executor, the journal, and the channels do not change. BONNIE remains
early and experimental. No release is proven in production. Do not use it for
work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. A keyed
  decision is answered from the journal after a restart. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Added

- `examples/self-contained-agent`: the customer FAQ assistant of a computer
  repair shop. Its model, LiquidAI's LFM2.5-2.6B, runs on the CPU in the
  agent's process with Kronk. It registers fantasy's Kronk provider with Kit as a custom
  provider. It needs no provider key and no GPU.

### Changed

- `install.sh` installs the binary only. It no longer examines Landlock,
  provider keys, or Go; `bonnie` reports a missing prerequisite when it
  starts. The `--no-checks` flag is removed.
- The Kit pin is `v0.139.0`. Kit `v0.139.0` and fantasy `v0.45.5` need
  Go 1.27.2, thus `go.mod` now asks for `go 1.27.2`. Other dependencies are
  at their newest release. templ stays at `v0.3.1070`, because
  `shadcn-templ` v2.0.0-beta.15 does not compile with templ `v0.3.1100`.

### Fixed

- In `bonnie chat` and `bonnie dev`, reasoning, question, and assistant lines
  longer than 100 cells lost their tail. The styles set a maximum width, which
  truncates. The transcript already wraps to the terminal width, so the lines
  now wrap.
- `bonnie dev` with the TUI no longer prints its messages across the
  screen. The loop's rebuild messages, the `go build` output, and the
  child's startup and shutdown lines now show in the transcript as dim
  lines. Lines written before the TUI starts are kept and shown when it
  starts. After the TUI closes, output goes to stderr again.

### Breaking changes

- `install.sh --no-checks` is removed. A script that passes it must drop the
  flag; the installer no longer runs the checks it skipped.
- A module that requires BONNIE now needs Go 1.27.2 or newer. With
  `GOTOOLCHAIN=local` and an older Go, the build stops with
  `go.mod requires go >= 1.27.2`.

### Known limits

- **The self-contained example is not one static binary.** Its model runs
  through Kronk and llama.cpp, so `bonnie build` makes a binary that loads
  `libffi` and llama.cpp's shared libraries when it starts. The first start
  downloads about 2 GB into `~/.kronk` and needs a network connection. The
  model has its own license, not Apache 2.0.
- **The model database refresh changes a shared cache.** `update models`
  writes Kit's per-user cache outside every sandbox, and other agents of that
  user read it on their next load. Use only trusted catalog sources. A
  cancellation or an output error does not undo an update that Kit committed.
  Running agents must restart to use it. Disabling the command does not stop
  Kit from reading the cache.
- **Mouse copy needs OSC 52.** A terminal without OSC 52, such as GNOME
  Terminal, does not get the selection, except inside tmux. Use Shift+drag
  there. On the trace and journal tabs of `bonnie runs` a selection marks
  screen cells, so a scroll or a key drops it.
- **A decision is a probability, not an authorization.** Enforce access rules
  in host code; keep the sandbox and the network policy as the hard limits. A
  keyed decision is not exactly once: if the process stops after the model
  answers and before the record is written, the next call asks again and can
  cost money. `Agent.Decide` has no run and writes no record. The startup
  check proves that Kit can call the model, not that its credentials or URL
  settings work. The `decide` tool takes text only, at most 32 KiB and 16
  questions. Captured decision answers are output content.
- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Only Local, Landlock, and custom `sandbox.SkillDiscovery` implementations
  support it; built-in Docker and Microsandbox discovery returns an unsupported
  error, and the packaged `bonnie-skillfs` helper does not enable it. Linux
  `openat2` is required. Over-limit skills are skipped, not truncated; a scan
  that fails or times out keeps the last complete catalogue. Saved catalogues
  hold instruction text, so protect the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.35.0] — 2026-10-26

**Operator commands refresh the model database, and the terminal interfaces
select text.** This is a MINOR release under the pre-1.0 convention: it adds
`WithUpdateCommand` and the `update models` command group, adds mouse
selection and a growing input to `bonnie chat`, `bonnie dev`, and
`bonnie runs`, and raises the Kit pin to `v0.137.0`. No exported Go symbol is
removed. The run executor, the journal, and the channels do not change.
BONNIE remains early and experimental. No release is proven in production. Do
not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. A keyed
  decision is answered from the journal after a restart. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Added

- `bonnie update models [source]` and compiled agents refresh Kit's shared model
  database through its public SDK. `WithUpdateCommand(false)` disables the group.
- `examples/triage-desk` routes a sample support inbox with a decision model:
  keyed, journalled routing in a tool, and the `decide` tool for the model.
- `bonnie chat`, `bonnie dev`, and `bonnie runs` select text with the mouse.
  The interfaces capture the mouse so that the wheel scrolls, which stopped the
  terminal from selecting text. Drag to select; release to copy with OSC 52.
  Inside tmux the copy also uses `tmux load-buffer -w`, because tmux drops
  OSC 52 from an application at its default `set-clipboard external`.
  Chat copies a wrapped paragraph as one line, and a drag past the edge of the
  transcript scrolls it. In `bonnie runs` a selection stays inside the main
  panel. On the overview and conversation tabs it stays on its text when the
  panel scrolls, a drag past the panel scrolls it, and a wrapped message copies
  as one line without the bar at its left.
- The `bonnie chat` and `bonnie dev` input grows with its text, up to 8 rows
  or half of a short screen, so a multi-line paste shows every line. Longer
  text scrolls inside the input.

### Fixed

- In `bonnie runs`, the mouse wheel over the detail pane of the trace and
  journal tabs scrolls the span detail or the record payload. Before, the
  wheel moved the cursor everywhere, so a long detail could not be read with
  the mouse. On the trace tab, `pgdown`/`pgup` and `ctrl+d`/`ctrl+u` scroll
  the detail by a page; `J`/`K` still scroll one line.
- A paste in `bonnie chat` and `bonnie dev` was dropped. The terminal sends a
  bracketed paste as one message, and the chat model did not give it to the
  input. A paste now reaches the input with its newlines and does not send the
  message. The `bonnie runs` filter, search, and dialogs also accept a paste.

### Changed

- The Kit pin is `v0.137.0`, which the model database refresh uses.

### Known limits

- **The model database refresh changes a shared cache.** `update models`
  writes Kit's per-user cache outside every sandbox, and other agents of that
  user read it on their next load. Use only trusted catalog sources. A
  cancellation or an output error does not undo an update that Kit committed.
  Running agents must restart to use it. Disabling the command does not stop
  Kit from reading the cache.
- **Mouse copy needs OSC 52.** A terminal without OSC 52, such as GNOME
  Terminal, does not get the selection, except inside tmux. Use Shift+drag
  there. On the trace and journal tabs of `bonnie runs` a selection marks
  screen cells, so a scroll or a key drops it.
- **A decision is a probability, not an authorization.** Enforce access rules
  in host code; keep the sandbox and the network policy as the hard limits. A
  keyed decision is not exactly once: if the process stops after the model
  answers and before the record is written, the next call asks again and can
  cost money. `Agent.Decide` has no run and writes no record. The startup
  check proves that Kit can call the model, not that its credentials or URL
  settings work. The `decide` tool takes text only, at most 32 KiB and 16
  questions. Captured decision answers are output content.
- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Only Local, Landlock, and custom `sandbox.SkillDiscovery` implementations
  support it; built-in Docker and Microsandbox discovery returns an unsupported
  error, and the packaged `bonnie-skillfs` helper does not enable it. Linux
  `openat2` is required. Over-limit skills are skipped, not truncated; a scan
  that fails or times out keeps the last complete catalogue. Saved catalogues
  hold instruction text, so protect the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.34.0] — 2026-10-23

**Decision models are a durable primitive.** This is a MINOR release under the
pre-1.0 convention: it adds `WithDecisionModel`, `WithDecisionTool`,
`WithDecider`, `RunScope.Decide`, `Agent.Decide`, and the `decision` journal
record, and raises the Kit pin to `v0.136.0`. No exported Go symbol is
removed. `RunScope` gains a `Decide` field, so a `RunScope` literal with
positional fields no longer compiles. BONNIE remains early and experimental.
No release is proven in production. Do not use it for work whose loss would
hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. A keyed
  decision is answered from the journal after a restart. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Added

- **Decision models are a primitive.** `WithDecisionModel` sets a Kit
  decision model, which answers typed boolean, choice, and score questions
  with probabilities. `RunScope.Decide` gives it to tool factories, Kit setup
  callbacks, and completion hooks; `Agent.Decide` gives it to host code with
  no run, such as a schedule's `Prepare`; `WithDecisionTool` gives the model
  a `decide` tool. BONNIE decides no policy.
- **Each decision in a run is journalled.** A `decision` record holds the
  model, questions, answers, usage, and an input hash, or the error class of
  a failed call. It never holds the state or a provider error body. A call
  with a `Key` is idempotent in the run, also after a restart: the stored
  answer is returned and the model is not asked again. The `decide` tool
  uses its tool call ID as the key and is replay-safe.
- `WithDecider` replaces the provider call, for tests and for models Kit
  cannot call.
- The run console shows decisions in the Journal and Trace tabs, and
  `observe` records a `decide` span. Answers are output content.

### Changed

- The Kit pin is `v0.136.0`, which adds the Decide API.

### Known limits

- **A decision is a probability, not an authorization.** Enforce access rules
  in host code; keep the sandbox and the network policy as the hard limits. A
  keyed decision is not exactly once: if the process stops after the model
  answers and before the record is written, the next call asks again and can
  cost money. `Agent.Decide` has no run and writes no record. The startup
  check proves that Kit can call the model, not that its credentials or URL
  settings work. The `decide` tool takes text only, at most 32 KiB and 16
  questions. Captured decision answers are output content.
- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Only Local, Landlock, and custom `sandbox.SkillDiscovery` implementations
  support it; built-in Docker and Microsandbox discovery returns an unsupported
  error, and the packaged `bonnie-skillfs` helper does not enable it. Linux
  `openat2` is required. Over-limit skills are skipped, not truncated; a scan
  that fails or times out keeps the last complete catalogue. Saved catalogues
  hold instruction text, so protect the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.33.0] — 2026-10-22

**Inspect and act on runs from the terminal.** This is a MINOR release under
the pre-1.0 convention: it adds the interactive `bonnie runs` console and its
action commands, and puts the `chat` span into the provider request context.
No exported Go symbol is removed or changed. Two command outputs change: the
`runs inspect` keys, and `turns` in `runs list --json`, which now counts turns.
BONNIE remains early and experimental. No release is proven in production. Do
not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.
  The `runs` console and its commands act on runs through the same API.

### Added

- **`bonnie runs` is a run console.** On a terminal, `runs` with no
  subcommand opens a full-screen console: runs and their turns on the left,
  and Overview, Conversation, Trace, and Journal tabs on the right. The Trace
  tab draws each turn as a waterfall of `invoke_agent`, `chat`, and
  `execute_tool` spans rebuilt from journal times. The console refreshes
  live, searches, filters by text and state, sorts, copies IDs, and works
  with the mouse. When the HTTP channel at `--addr` answers, it also answers,
  sends to, cancels, retires, clears, and compacts the selected run. Without
  a terminal, `runs` prints the list.
- **`runs trace`, `answer`, `send`, `cancel`, `retire`, `clear`, and
  `compact`.** `trace` prints a turn's waterfall, or its spans with `--json`.
  The others are the console's actions as commands for scripts.

### Changed

- **`runs inspect` opens the new console.** Its keys changed; `?` lists
  them. `runs list` sorts by last update and adds TURNS and UPDATED columns.
  In its JSON, `turns` now counts turns; it used to count step records,
  which are now in `steps`. The JSON also adds `origin`, `updated`, and
  `waiting`.
- **`agentcmd.NewRunsCommand` takes the default server address.** Agents
  built with `Agent.Serve` pass their own.
- Correct security and durability limits, provider login and compiled-agent
  command guidance, root option coverage, and contributor test instructions.
  Add contract tests for option references and the custom `runs` example.
- **The `chat` span is in the provider request context.** `observe` opens
  each step's `chat` span in Kit's step-context hook
  ([mark3labs/kit#248](https://github.com/mark3labs/kit/issues/248)), so a
  provider HTTP span from `bonnie.WithKit(kit.WithHTTPTransport(...))` with
  `otelhttp` is its child. A span that a tool starts itself is now also a
  child of `chat`.
- **The model on a `chat` span is the model of that step.** It comes from
  Kit's step events, so a model change during a turn is shown.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Only Local, Landlock, and custom `sandbox.SkillDiscovery` implementations
  support it; built-in Docker and Microsandbox discovery returns an unsupported
  error, and the packaged `bonnie-skillfs` helper does not enable it. Linux
  `openat2` is required. Over-limit skills are skipped, not truncated; a scan
  that fails or times out keeps the last complete catalogue. Saved catalogues
  hold instruction text, so protect the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans appear only with an
  instrumented transport, such as `kit.WithHTTPTransport` with `otelhttp`.
  Inbound `traceparent` is accepted from every caller that passes the channel's
  authentication. Captured content can hold personal or secret data; capture is
  off by default. Langfuse can show an approval score up to ten minutes late,
  and a failed score does not fail the run.
- **The run console reads the journal; its actions use the HTTP channel.** The
  Trace tab is rebuilt from journal times, not from exported spans, so it shows
  no provider HTTP spans. A call with no journalled outcome reads as unknown.
  Actions need a reachable HTTP channel at `--addr`. A `--token` value is
  visible in the process list. Read access to the journal shows full
  conversations; protect it.

## [0.32.0] — 2026-10-22

**Let an agent change itself, and trace its turns.** This is a MINOR release
under the pre-1.0 convention: it adds the `selfmod` package, OpenTelemetry
tracing with a Langfuse adapter, and a journalled caller for each turn. No
existing public symbol is removed or changed. One fix changes behaviour: two
`WithReplaySafeTools` options now declare the union of their tools. BONNIE
remains early and experimental. No release is proven in production. Do not use
it for work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. The sender of a
  turn and its trace context are journalled with the turn and restored on
  resume, so a recovered turn keeps its caller and its trace. Unsaved input
  cannot be recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.

### Added

- Package `selfmod`: an agent can change its own source. `selfmod.Local` adds
  `modify_agent` under `bonnie dev`, which installs it by default. A subagent
  edits a staged copy of the authored files with sandbox tools, the change
  must generate and build (`go build -overlay` in the tree), and then each
  changed file is written with one atomic rename. A file that changed in the
  tree meanwhile is a conflict, and nothing is written. The dev loop rebuilds,
  and the next message on the run is answered by the new build.
- `selfmod.Remote` adds `propose_agent_change` for a deployed agent: it clones
  the repository, stages and builds the change when the host has Go, pushes
  its own branch, and opens a draft pull request. It never changes the running
  deployment. `Authorize` and `Credentials` are required, and the tool is
  hidden from an unverified sender before `Authorize` runs. The token stays in
  the BONNIE process; the subagent's sandbox holds only a copy of the
  authored files.
- `bonnie dev --no-self-modify` leaves the default tool out of the dev build.
  The dev child gets `BONNIE_DEV_ROOT` (`bonnie.DevRootEnv`).
- `bonnie.WithNamedToolFactory`: a later factory with the same name replaces
  the earlier one in place.
- `bonnie.RegisterDefaults`: options that `New` applies before its own. A
  default tool factory is dropped, not refused, beside `WithAgentFactory`.
- `runtime.Caller`, `Input.Caller`, and `Session.Caller()`: the sender of a
  turn is journalled with the turn (`RecordCaller`) and restored on resume.
  `channel.SendOptions.AuthVerified` and `chat.Turn.AuthVerified` mark an
  identity the channel proved: an HTTP authenticator, or a platform's signed
  event. An identity in an unauthenticated HTTP body is not verified.
- `runtime.Session.AddReplaySafeTools` adds to the replay-safe set.
- OpenTelemetry tracing with `WithTracing`. Package `observe` records each
  turn as an `invoke_agent` span, with a `chat` span per model step and an
  `execute_tool` span per tool call, in GenAI semantic-convention names. Spans
  carry metadata only unless `observe.WithCapture` allows content.
  `observe.NewExporter` filters or redacts what one destination receives.
- Package `observe/langfuse`: an OTLP exporter and tracer provider for
  Langfuse that map turns to agent, generation, and tool observations and the
  run to a session, and a `Scorer` that records approvals as scores.
- `runtime.Observer` and `runtime.WithObserver`, the tracing seam of the
  runner. A turn record now journals its trace context, so a turn that another
  process recovers continues the same trace. A resume after a human answer
  starts a new trace with a link to the turn that waited.
- `runtime.Input.Trace` carries W3C trace context. The HTTP and NATS channels
  read `traceparent`, and a submission or spawned child run journals it.
  The NATS API transport now accepts `Traceparent` and `Tracestate` headers.

### Changed

- Upgrade Kit to v0.135.0, `modernc.org/sqlite` to v1.61.0, and the other
  Go dependencies to their latest compatible versions.

### Fixed

- Two `WithReplaySafeTools` options now declare the union of their tools.
  Before, the last option replaced the set of the first.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Only Local, Landlock, and custom `sandbox.SkillDiscovery` implementations
  support it; built-in Docker and Microsandbox discovery returns an unsupported
  error, and the packaged `bonnie-skillfs` helper does not enable it. Linux
  `openat2` is required. Over-limit skills are skipped, not truncated; a scan
  that fails or times out keeps the last complete catalogue. Saved catalogues
  hold instruction text, so protect the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

- **Self-modification output is not reviewed for you.** Read the diff before
  you commit a local change or merge a pull request; a change to `main.go` can
  change the model, channels, and sandbox. The subagent cannot download a
  module, so a change that needs a new dependency fails to build. Calls on one
  tree run one after the other. A remote proposal from a host without `go` is
  not built before it is proposed. `Remote` hides its tool from an unverified
  caller; a `Local` authorizer must check `Verified` itself. The subagent is a
  `Kit.Subagent` call, not a durable run: an interrupted attempt is repeated,
  not resumed.
- **Tracing is incomplete.** Provider HTTP spans are not children of the
  `chat` span ([mark3labs/kit#248](https://github.com/mark3labs/kit/issues/248)).
  A model change during a turn is not shown. Inbound `traceparent` is accepted
  from every caller that passes the channel's authentication. Captured content
  can hold personal or secret data; capture is off by default. Langfuse can
  show an approval score up to ten minutes late, and a failed score does not
  fail the run.

## [0.31.0] — 2026-10-21

**Discover skills in the run workspace.** This is a MINOR release under the
pre-1.0 convention: it adds opt-in workspace skill discovery and the `wire`
package, and moves the HTTP and Iroh clients off the runtime. Existing caller
types remain compatible. BONNIE remains early and experimental. No release is
proven in production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. Selected workspace
  skill versions are journalled before the request that uses them, and a
  resumed run restores them before tool recovery. Unsaved input cannot be
  recovered; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.

### Added

- Opt-in `WithWorkspaceSkills` for bounded recursive repository skill discovery
  before model requests. Qualified identities, Git ignore boundaries, metadata
  budgets and no-follow sandbox I/O keep workspace sources separate from authored
  tree skills. Bodies remain on-demand and assets remain live sandbox files.
- Append-only selected skill versions restore before tool recovery and the first
  resumed request, even when source files changed or disappeared.
- `bonnie-skillfs`, a Linux amd64/arm64 guest discovery helper that `task
  build` and GoReleaser package. It is scaffolding for future remote sandbox
  discovery and does not enable discovery in Docker or Microsandbox.
- `runtime.RecordWorkspaceSkills` and `runtime.WorkspaceSkillVersion` for the
  journalled skill catalogue.

### Changed

- Move shared transport types to `wire`, with compatible aliases in `runtime`.
  The HTTP and Iroh clients no longer import the runtime or server channels,
  which removes SQLite and go-git from their dependencies. Kit types remain
  part of the client API. The NATS client is unchanged.
- Upgrade Kit to v0.131.1 for public dynamic, content-backed activation and
  request preparation errors, while retaining file-backed tree activation.

### Fixed

- NATS JetStream shutdown no longer reports a journal read or save that it
  cancelled as a channel failure. `Shutdown` returned errors such as
  "result cache save failed" when it stopped a handler after a run completed.
  The delivery still stays unacknowledged for redelivery.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`. Workspace skills are the
  exception: their assets are live sandbox files, not journal snapshots.
- **Workspace skills are untrusted input.** Repository descriptions and bodies
  enter model context and can contain hostile instructions; activation does not
  authorize execution. Discovery is opt-in and opens sandbox compute at startup.
  Only Local, Landlock, and custom `sandbox.SkillDiscovery` implementations
  support it; built-in Docker and Microsandbox discovery returns an unsupported
  error, and the packaged `bonnie-skillfs` helper does not enable it. Linux
  `openat2` is required. Over-limit skills are skipped, not truncated; a scan
  that fails or times out keeps the last complete catalogue. Saved catalogues
  hold instruction text, so protect the journal.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.
- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

## [0.30.0] — 2026-10-16

**Continue unfinished runs after a crash or a restart.** This is a MINOR
release under the pre-1.0 convention: it adds public recovery and shutdown
APIs and changes interrupted-run and shutdown behavior. BONNIE remains early
and experimental. No release is proven in production. Do not use it for work
whose loss would hurt.

### The claims

- **A run survives process death.** A served agent continues unfinished runs
  at startup from the journalled conversation, including typed tool calls and
  results. SQLite commits each tool-calling step atomically. An answer or
  human-input wait already saved can close the turn without a model call.
  Unsaved input cannot be recovered. Uncertain external effects need
  verification, not blind replay; execution is not exactly once.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.

### Added

- `runtime.Runner.Continue` continues one run whose turn has no stop reason
  (`running` from a dead process, or `interrupted`) with no new input. It
  closes a turn whose answer or human-input wait is already durable without a
  model call, sends a durable answer the model has not seen, and otherwise
  continues the saved conversation. A run whose input never became durable
  fails with `runtime.ErrRecoveryInputLost`.
- `runtime.Runner.Recover`, `Unfinished`, `RecoverOptions`, and
  `RecoveredRun`, `DefaultRecoverConcurrency`, and `ErrNothingToContinue` continue every such run with bounded concurrency.
  `Agent.Run` and `Agent.Serve` call it at startup.
- `runtime.Runner.BeginDrain`, `Drain`, and `ErrRunnerDraining`: shutdown
  interrupts each turn and refuses new ones, so the next process continues them.
- `channel.Recoverer`: Slack, Discord, Telegram, and GitHub post the result of
  a continued run in the conversation that started it (`chat.Core.DeliverRecovered`,
  `chat.AddressMap.AddressesOf`). GitHub needs `GITHUB_INSTALLATION_ID` for it.
- `channel.RecoveryOwner`: NATS JetStream keeps its runs for broker redelivery.

### Changed

- **Breaking:** `RunInterrupted.IsTerminal()` is now false. Sandbox cleanup no
  longer deletes the files of an interrupted run.
- **Breaking:** `Agent.Run` interrupts in-flight turns at shutdown instead of
  waiting for them. `WithShutdownTimeout` bounds how long each turn has to
  record `interrupted`.
- `RunScheduler` cancellation interrupts its turns. Their submissions stay
  `running`, and the next scheduler continues them; before, they were aborted.
- `StartRetry` on a `running` run from a dead process continues the saved
  input, as it does for `interrupted`, and does not send it a second time.
- An interrupted parent turn no longer cancels the child runs it owns.
- The schedule engine continues an interrupted dispatch and does not save the
  interruption as its result. A dispatch held by another owner is retried, not
  failed.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting and interrupted
  runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. The scheduler recovers recorded
  submissions; the served host recovers unfinished synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Served hosts recover interrupted HTTP
  work at startup; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  the host continues interrupted runs, but does not retry result publication.
  Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.

- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.
- **Automatic recovery needs durable input and a mounted owner.** Input lost
  before it reached the journal must be sent again. Pending, waiting, failed,
  and cancelled runs are not automatically executed. Opening a journal alone
  executes nothing; custom hosts must call `Runner.Recover` and `Runner.Drain`.
  Keep agent configuration stable after restart. Recovery delivery is
  fire-and-log, not a durable outbox. GitHub needs `GITHUB_INSTALLATION_ID` to
  post a recovered reply. Core NATS results can remain only in the journal.

## [0.29.0] — 2026-10-15

**Search and edit inside the sandbox; separate new input from recovery.**
This is a MINOR release under the pre-1.0 convention: it adds sandbox tools
and public directory-reading APIs, and changes new-input admission during
interrupted work. BONNIE remains early and experimental. No release is proven
in production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Recover admitted work with `StartRetry` before
  new input. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  and the optional `/web` interface use the same channel and run executor.
  Iroh serves the HTTP wire API over authenticated QUIC streams for approved
  peers. The same authenticated API is also reachable over Core NATS subjects.

### Added

- Default sandbox-backed `grep`, `find`, and exact `edit` tools. Search uses
  bounded JSON results and portable directory enumeration; core host tools
  remain disabled. Search includes dotfiles but does not honor `.gitignore`.
- Optional `sandbox.DirectoryReader` capability, `sandbox.DirectoryEntry`, and
  `sandbox.ErrNotDirectory`, preserved by environment and seed wrappers without
  changing the required `Sandbox` interface.
- A cancellable mutation gate for `edit` and `write_file` callbacks from one
  tool set. It does not coordinate shell commands or external writers.

### Changed

- **Breaking:** Nonempty `runtime.Runner.Start` input is now always new input, including
  identical text and metadata-only input. It returns a nil Run and the public
  `ErrInputDeferred` sentinel while saved unfinished work owns the conversation.
  Callers must retain the undelivered command, recover with `StartRetry`, then
  submit it after the old logical turn closes. Migrate nonempty crash-recovery
  calls from Start to StartRetry. Zero-value Start keeps legacy recovery.
  The durable scheduler's admission semantics are unchanged.
- **Breaking:** `grep`, `find`, and `edit` are now built-in sandbox tool names.
  Rename extra tools that use these names to avoid Kit tool-name collisions.

### Fixed

- Saved chat and scheduled dispatches use `StartRetry` to recover admitted work
  rather than submit it as new input. Durable scheduler admission is unchanged.
- Sandbox documentation now states Local's actual path policy: no isolation.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. Recovery covers recorded
  submissions, not older synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Interrupted synchronous HTTP
  work needs explicit recovery; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  interrupted work is not retried automatically. Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.

- **Search can be partial.** `grep` and `find` ignore `.gitignore`, include
  dotfiles, and stop at entry, time, result, or response limits. Files above
  1 MiB make grep results partial. Whole-file reads do not bound backend memory.
- **File mutations are not transactions.** The mutation gate covers `edit` and
  `write_file` in one tool set only, not shell commands or external writers.
  Writes do not promise rollback or exactly-once effects after a crash. Check
  current content before retrying an uncertain edit.
- **New input is not queued by Start.** Retain `ErrInputDeferred` commands
  durably, recover admitted work with `StartRetry`, and submit new input only
  after the old logical turn closes. Zero-value Start keeps legacy recovery.

## [0.28.0] — 2026-10-14

**Read control records by kind.**
This is a MINOR release under the pre-1.0 convention: it adds the public
`runtime.KindReader` interface and `presence.Filter.Match`. A NATS presence
filter with an empty label value no longer matches an absent key. BONNIE
remains early and experimental. No release is proven in production. Do not
use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Saved input continues without an empty or repeated
  user message. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  loads saved history and continues the selected run through the HTTP channel.
  The optional `/web` interface uses the same channel and run executor. Iroh
  serves the HTTP wire API over authenticated QUIC streams for approved peers.
  The same authenticated API is also reachable over Core NATS subjects.

### Added

- Optional `runtime.KindReader` journal interface for filtered record reads.
  SQLite and memory journals implement it; other journals retain the fallback.
- `presence.Filter.Match` reports whether a record satisfies a filter, for
  third-party registries.

### Fixed

- The scheduler and child lookup read indexed control records instead of full
  conversation history. Settled owner cancellation does not repeat the walk.
  Child and submission waits back off to 500 ms when state does not change.
- New chat input after `/cancel` no longer restores the cancelled turn's
  completion prompt or candidate. Cancellation resets completion work;
  process interruption still keeps it for recovery.
- `bonnie runs` truncates titles and messages at rune boundaries, so multi-byte
  text remains valid UTF-8.
- **presence/nats: an empty label value no longer matches an absent key.**
  `Discover` and `Watch` on the NATS store read a missing label as "", so a
  filter such as `{"zone": ""}` also returned records without a zone. Both
  registries now use the new `presence.Filter.Match`, the rule `MemoryStore`
  already applied. A caller that relied on the old NATS result must register
  the label explicitly.

### Changed

- Simplify the host serve exit, durable submission planning lock, and JetStream
  admission and acknowledgement paths without changing their behaviour.
- Share NATS wire ID validation between the client and server, and sandbox
  provider forwarding between environment and seed wrappers. No behavior or
  public API changes.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. Recovery covers recorded
  submissions, not older synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Interrupted synchronous HTTP
  work needs explicit recovery; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  interrupted work is not retried automatically. Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.

## [0.27.0] — 2026-10-13

**Reach the run API over NATS.**
This is a MINOR release under the pre-1.0 convention: it adds public APIs for
the run API over Core NATS and for a host with no TCP listener. The Kit
minimum moves to `v0.129.0`. BONNIE remains early and experimental. No release
is proven in production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Saved input continues without an empty or repeated
  user message. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  loads saved history and continues the selected run through the HTTP channel.
  The optional `/web` interface uses the same channel and run executor. Iroh
  serves the HTTP wire API over authenticated QUIC streams for approved peers.
  The same authenticated API is now also reachable over Core NATS subjects.

### Added

- `bonnie.WithNATSAPI` with `channel/natsapi` and `client/natsapi`: the
  authenticated run API over agent-specific Core NATS subjects. The
  `client/natsapi` transport is an `http.RoundTripper` for the existing Go
  client. It supports snapshots, same-run messages, explicit suspension answers,
  framed NDJSON streams with cursor resume, renewable leases, and
  capability-protected cancellation. NATS task delivery is unchanged. See
  `docs/NATS_API.md`.
- `bonnie.WithHTTPListenerDisabled` for hosts with no TCP API or webhook port.
  It refuses the web UI, an injected listener, and channels with TCP routes.
- `channel.HostPreparer` and `channel.HostInfo`, which bind host metadata and
  outbound dispatch to a channel before it starts.
- `runtime.Runner.StreamEventsBounded` and `runtime.ErrEventOverflow`: an event
  observer with a queue budget that ends the observation on overflow. Default
  HTTP observers keep their existing behaviour.

### Fixed

- After a journal replay, an event stream delivers live-only events anchored at
  the replay watermark. Before, it dropped them. Only replayed event types at
  that anchor are suppressed as duplicates.

### Changed

- Update all module dependencies. Kit goes from `v0.127.0` to `v0.129.0`;
  NATS server goes from `v2.12.0` to `v2.15.1`; NATS client goes from
  `v1.47.0` to `v1.54.0`.
- Keep `charm.land/fantasy` at `v0.45.2`. `v0.45.3` removes
  `fantasy.ToolExecutionError`, and Kit `v0.129.0` still uses it. Do not
  update fantasy past the version that Kit requires.
- Both example trees pin the published v0.26.0 release. They move to v0.27.0
  only after publication. Go remains at 1.27.0.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. Recovery covers recorded
  submissions, not older synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Interrupted synchronous HTTP
  work needs explicit recovery; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  interrupted work is not retried automatically. Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **The NATS run API is operator access, not tenant isolation.** API access
  covers all runs; per-run ownership authorization is not supplied. It needs an
  HTTP authenticator and restrictive broker ACLs and TLS; broker authentication
  alone does not identify a publisher. Assign one bridge per journal-owning agent
  subject; it is not a shared worker queue. Requests are not retried, reply loss
  does not prove failure, and API delivery is not durable. Missed live-only
  activity cannot be replayed.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.

## [0.26.0] — 2026-10-13

**Continue terminal chat by run ID.**
This is a MINOR release under the pre-1.0 convention: `chat --run` changes
from a conversation address to an existing run ID. BONNIE remains early and
experimental. No release is proven in production. Do not use it for work whose
loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Saved input continues without an empty or repeated
  user message. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. Terminal chat
  loads saved history and continues the selected run through the HTTP channel.
  The optional `/web` interface uses the same channel and run executor. Iroh
  serves the HTTP wire API over authenticated QUIC streams for approved peers.

### Fixed

- `bonnie chat --run <run-id>` loads the selected run and its saved history.
  It no longer treats the run ID as a conversation address. Unknown IDs show
  an error and do not create a new run. Chat without `--run` keeps the default
  conversation address.

### Changed

- **Breaking:** `chat --run` accepts an existing run ID, not a conversation
  address. This applies to the BONNIE CLI and compiled agents. Remove
  `--run tui-default` to keep the default conversation behavior. Use `runs list`
  to find an existing run ID before passing it to `--run`.
- CLI examples now show run-ID selection. The CLI reference also documents
  the existing `--token` flag for bearer authentication.
- Both example trees pin the published v0.25.0 release. They move to v0.26.0
  only after publication. Kit remains at v0.127.0 and Go remains at 1.27.0.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. Recovery covers recorded
  submissions, not older synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Interrupted synchronous HTTP
  work needs explicit recovery; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  interrupted work is not retried automatically. Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.

## [0.25.0] — 2026-10-13

**Paired Iroh transport and reliable guest completion.**
This is a MINOR release: it adds public transport APIs under the pre-1.0
minor-release convention. BONNIE remains early and experimental. No release is
proven in production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Saved input continues without an empty or repeated
  user message. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. The optional
  `/web` interface uses the same HTTP channel and run executor. Iroh now serves
  the HTTP wire API over authenticated QUIC streams for approved peers.

### Added

- `bonnie.WithIroh` and `channel/iroh` using go-iroh v0.3.0. The channel serves
  HTTP/1.1 and NDJSON streams with the `bonnie/http/1` ALPN. Public APIs include
  `Config`, `New`, `Pair`, `Unpair`, `Ticket`, `Start`, and `Shutdown`.
  Pairing is explicit, local, and programmatic; it grants operator access to
  all runs. An empty peer list denies all requests, including health.
- `client/iroh.NewHTTPClient` connects the existing Go wire client to an endpoint
  ticket. The ticket pins server identity, but grants no permission. Requests use
  caller contexts; dialing is bounded to 30 seconds, with no overall timeout.
- `channel/http.WithNamespace` selects the address namespace without changing
  route paths. HTTP keeps its `http` default; Iroh uses a separate `iroh`
  namespace. Exact run IDs still refer to the same journal.

### Fixed

- Guest shell jobs publish exit records through an atomic rename, so status
  readers do not see partial records. Status checks recheck completion after
  failed process identity validation, so a job that finishes during the check
  is not incorrectly reported as unknown. Regression tests cover the transition,
  zero and nonzero exit codes, work-directory failure, and cancellation.

### Changed

- Documentation explains Iroh setup, stable endpoint identities, peer approval,
  revocation, client connections, and the separate TCP HTTP access limits.
- Both example trees pin the published v0.24.0 release. They move to v0.25.0
  only after publication. Kit remains at v0.127.0 and Go remains at 1.27.0.
- No incompatible changes to existing public interfaces were identified.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64. The default needs
  kernel 5.13 or newer with Landlock enabled; otherwise select Docker.
- **Containment is not isolation.** Landlock confines files, not the network,
  and shares the host kernel. Do not run as a user in the `docker` group:
  access to its socket permits host escape. Docker uses namespaces, not a
  separate kernel. Microsandbox needs Linux and KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses policies it
  cannot enforce. Microsandbox policy is fixed at creation; reattachment with a
  different policy fails. Automatic runtime installation needs network access
  and does not upgrade existing installations or remove runtime requirements.
- **Custom tools and completion callbacks are trusted host code.** Use scoped
  `Exec` for commands; do not retain scopes after execution. Use `Kit.Subagent`,
  not `Kit.Prompt`, from active tools. Closure state is not durable; interrupted
  calls and checks can repeat. Child model calls are not durable BONNIE runs.
  Enforce authorization and idempotency in tool code. Keep completion policy and
  limits stable after restart. Usage can be undercounted; unsaved attachments
  are lost, accepted events can repeat, and drafts can appear before acceptance.
  Checks skip suspension and model failure. Managed setup, scoped factories, and
  completion options cannot use `WithAgentFactory`.
- **A halt stops the turn, not the step.** Sibling tool calls still run before
  suspension. Omitting human-input tools does not change permissions.
- **A skill's bundled files stay on the host.** Put required text in the skill
  body and required sandbox files in `context/`.
- **HTTP authentication is opt-in.** Protect TCP HTTP separately; Iroh approval
  does not authenticate or disable it. Health remains public on TCP HTTP.
  Verified ownership is required for `operation_id`. CSRF checks do not replace
  authentication. Chat webhooks verify the platform, not the person.
- **Iroh pairing grants access to all runs, not tenant isolation.** Verify peer
  IDs out of band. Persist approved IDs and stable endpoint keys on the host;
  pairing and revocation are process-local. Revocation blocks later requests,
  not requests already accepted. Tickets provide reachability, not permission.
  There is no built-in Iroh CLI, pairing command, or presence advertisement.
  Loopback tests do not prove Internet relays or Rust-client interoperability.
- **Run ownership is per host.** Use one process and one submission scheduler per
  journal. SQLite protects transactions, not execution coordination. Do not mix
  direct Start and scheduler delivery to the same run. Network filesystems need
  reliable POSIX locks and are unsafe for the journal.
- **Events are journal-anchored.** Durable events replay; transient assistant
  deltas do not. Web chat does not show reasoning deltas. Another process's
  writes do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** Waiting runs are kept;
  publish output before completion. CLI serve does not sweep sandboxes. Locks
  are local to one Runner; deletion callbacks must be safe to repeat. Shared
  directories and custom factories cannot use automatic cleanup. Only Landlock
  and Local support shared directories; use one server and no context seeding.
- **Tool recovery is not exactly once.** Saved and current policies must allow
  replay; no tool is replay-safe by default. Replay bypasses interactive approval
  hooks. Different arguments can evade uncertain-action blocks. Outcomes saved
  before a step retain text, not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not effects.** Human waits park
  inputs; failed work is not retried automatically. Recovery covers recorded
  submissions, not older synchronous runs. Steering supports text only. Atomic
  markers and child creation need `runtime.StepJournal`. Background children do
  not keep parents busy or grant approval. Unsaved callbacks can repeat.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Synchronous logging can
  delay runs; replay does not log events again.
- **Authoring needs Go and public module access.** Static agents need neither Go
  nor BONNIE installed, but their sandbox can need a separate runtime. Scoped
  command operations own resources; do not retain them after return.
- **Cancellation is cooperative, not rollback.** Models, tools, and callbacks
  must observe contexts. Detached children can escape process-group signals.
  Route controls to the execution owner. Legacy text answers cannot identify
  delayed questions; chat retry can repeat effects. Interrupted synchronous HTTP
  work needs explicit recovery; address and operation_id cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. Other connection
  options need a caller-supplied connection. Core NATS can lose tasks and results;
  interrupted work is not retried automatically. Ordinary subscribers get copies.
- **JetStream delivery is at least once.** Recovery needs the original journal,
  sandbox data, unique agent identity, and one owner. Waiting runs need their
  original agent. Deduplication and retention are bounded; there is no global
  attempt lookup. Consumer changes can replay messages. Targeted tasks have no
  fallback; task IDs deduplicate per route, not across routes.
- **Publish receipts confirm storage, not execution.** Existing streams are not
  changed. Filter task IDs and respect cancellation; invalid messages need
  correction. Deduplicate status event IDs and order by sequence. Statuses and
  results have no cross-stream ordering. Queries and cancellation are not durable
  commands; timeouts do not prove failure. Custom reply prefixes are unsupported.
- **Schedules have one journal owner.** Change Revision when policy changes.
  Waiting work blocks default overlap. Latest catch-up needs saved cron history,
  not every missed occurrence. Delivery and callbacks can repeat. Only mounted
  tracked chat receivers are supported, not scheduled files or NATS. Execution
  has 16 active occurrences. Manual and HTTP triggers need separate authorization.
- **Browser validation is incomplete.** CI excludes the live-state and end-to-end
  browser tests. They need Chromium and Node WebSocket support and otherwise skip.
  CI green does not prove other browsers or production authentication.
- **Presence is advisory, not execution ownership.** Polling can miss changes;
  expiry does not prove work stopped. It adds no scheduler, routing, or failover.
  Protect registries; labels are not authorization. Keep caller-owned connections
  open through shutdown. Existing storage and history are not validated. Memory
  presence is process-local with no default renewal; readiness is local only.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  need one owner and provide no process lease or reversal of effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. Fresh providers cannot establish
  unfinished host job outcomes. Guest reconnection needs files and identity;
  stopping a sandbox need not preserve jobs.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported. Protect and persist credentials; they can override
  environment keys. Login needs a loopback callback on port 1455 with no manual
  fallback. Restart agents to load changes. Logout does not revoke provider access.

## [0.24.0] — 2026-10-12

**Scoped custom tools and readable web payloads.**
This is a MINOR release: it adds public scoped-tool APIs under the pre-1.0
minor-release convention. BONNIE remains early and experimental. No release is
proven in production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Saved input continues without an empty or repeated
  user message. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. The optional
  `/web` interface uses the same HTTP channel and run executor.

### Added

- Public `ToolScope`, `ToolFactory`, and `WithToolFactory` APIs for tools bound to
  the current Kit instance and run. `ToolScope` embeds `RunScope` and adds `Kit`.
  `Tree.ToolFactory` registers discovered scoped tools; `agent.Tool.Scoped`
  identifies their constructors.
- Discovered tools can export `Tool(bonnie.ToolScope) kit.Tool`. Existing
  zero-argument constructors remain supported. Discovered factories run first,
  then application factories in registration order, then `WithKitSetup` callbacks.
  Factories run again on Start or Resume. Errors, nil factories, and nil returned
  tools stop construction. `WithToolFactory` cannot use `WithAgentFactory`.

### Changed

- Web chat tool blocks show formatted, syntax-colored JSON and separate shell
  stdout, stderr, and metadata. Output sections can be collapsed and long blocks
  scroll. A separate disclosure keeps the raw result payload available.
- Web chat Message content disclosures use JSON syntax colors and stronger
  foreground, background, and border contrast. Source text is escaped before
  fixed syntax spans are rendered.
- Documentation explains scoped tool construction and child model calls, and
  corrects the sandbox claim: built-in file and command tools run in a sandbox;
  custom Go tool code runs on the host.
- **Source compatibility:** public struct field additions can affect external
  unkeyed literals. Existing zero-argument tools need no change.
- Both example trees now pin the published v0.23.0 release. They move to v0.24.0
  only after publication. The framework's Kit requirement stays at v0.127.0.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without it, BONNIE refuses to start; select `--sandbox docker` instead.
- **Containment is not isolation.** Landlock confines filesystem access, not the
  network, and shares the host kernel. Do not run BONNIE as a user in the `docker`
  group: access to `/var/run/docker.sock` permits a full host escape. Docker uses
  namespaces, not a separate kernel. Use microsandbox for hostile code; it is
  verified on Linux with KVM. Local provides no isolation.
- **Sandbox egress is open** until a policy is set. Landlock refuses a policy it
  cannot enforce. Microsandbox policy is fixed at creation; a different policy
  on reattachment returns `ErrPolicyMismatch`. Automatic runtime installation
  needs network access when the runtime is absent; it does not upgrade existing
  installations or remove the Linux/KVM requirement.
- **Custom tools are trusted host code.** Use `ToolScope.Exec` for sandbox
  commands. Do not retain a scope after execution ends. Use `Kit.Subagent`, not
  `Kit.Prompt`, from an active tool. Factories and their closure state are not
  durable. Child calls are not durable BONNIE runs; interrupted calls can repeat
  and incur another charge. Tool code must enforce authorization and idempotency.
- **A halt stops the turn, not the step.** A sibling tool call in the same step
  as `request_approval` still runs. Approval gates the next step. Omitting built-in
  human-input tools does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Sandbox tools cannot open host
  paths named by activation. Put required text in the skill body and files in
  `context/`.
- **HTTP authentication is opt-in.** Configure `WithHTTPAuthenticator` or
  authenticate in front of BONNIE. Health remains public; `operation_id` needs
  verified ownership. Web CSRF checks do not replace caller authentication.
  Chat webhooks verify the platform, not the person, and require credentials.
- **Run ownership is per host.** Use one process and one submission scheduler
  per journal. SQLite protects transactions, not turn coordination or external
  execution. Do not mix direct `Start` with scheduler delivery to the same run.
  Network filesystems are unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Durable events replay after restart; live-only
  deltas do not. Web reconnects do not replay transient assistant text; reasoning
  deltas are not shown. Direct writes from another process do not publish live
  events in this host.
- **Cleanup is opt-in and deletes files, not history.** CLI `serve` does not sweep
  sandboxes. Waiting runs are kept. Publish output before completion; later turns
  on cleaned-up runs start without earlier files. Locks are local to one Runner;
  deletion callbacks must be safe to repeat. Shared directories and custom agent
  factories cannot use automatic cleanup. Only Landlock and Local support shared
  directories; use one server, do not combine them with `WithContextFiles`, and
  do not expect locks to coordinate separate processes. Pruning keeps them.
- **Tool recovery is not exactly once.** No tool is replay-safe by default. Both
  saved and current policies must permit replay. Replay bypasses interactive Kit
  approval hooks. Unknown actions with the same tool and arguments are blocked
  until verified, but different arguments can evade the block. An outcome saved
  before its step keeps only the hook's text projection, not media. Custom
  factories need their own recovery.
- **Submission deduplication covers admission, not external effects.** Human waits
  park queued inputs. Failed work is not retried automatically. Recovery resumes
  recorded submissions, not older synchronous runs. Steering supports text only.
  Atomic delivery markers and child creation need `runtime.StepJournal`.
  Background children do not keep parents busy; cancellation cannot undo effects.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for commands.
  Closure state is not durable; interrupted checks can repeat. Keep policy and
  limits stable after restart. Usage can be undercounted, unsaved initial
  attachments are lost, and accepted response events can repeat. Checks skip
  suspension and model failure; drafts can appear before acceptance. Managed
  setup and completion options cannot use `WithAgentFactory`.
- **Logs can contain sensitive data.** Info includes final responses; Debug
  includes prompts, arguments, results, and reasoning. Logging is synchronous
  and can delay runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** The static agent needs
  neither Go nor BONNIE installed, but its sandbox can need a separate runtime.
  Scoped command operations own their resources; do not retain them after return.
- **Cancellation is cooperative, not rollback or forced isolation.** Models,
  tools, and callbacks must observe context cancellation. A child that creates a
  new session can escape process-group cancellation. Completed effects remain.
  Route controls to the execution owner. Legacy text answers cannot identify the
  question shown to a delayed client. Chat retry is a new turn and can repeat
  effects; stop an active turn first. Interrupted synchronous HTTP operations
  need explicit recovery; `address` and `operation_id` cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. JWT and other
  connection options need a caller-supplied authenticated connection. Core NATS
  can lose tasks and results; interrupted execution and publication are not
  retried automatically. Ordinary subscribers each receive a copy.
- **JetStream delivery is at least once.** Another agent can repeat execution.
  Recovery needs the original journal and sandbox data; waiting runs need their
  original agent. Each agent needs a unique stable identity and one data owner.
  Broker deduplication is bounded; there is no global attempt lookup. Consumer
  changes can replay retained messages; shared consumers divide work. Targeted
  tasks have no fallback and need support on both client and agent. Retention
  limits bound offline storage; streams and permissions need agent subjects.
  Task IDs deduplicate per route, not across routes.
- **A publish receipt confirms storage, not execution.** Provision streams or
  permit creation; existing resources are not changed. Result handlers must
  filter task IDs and respect cancellation. Invalid messages need correction.
  Statuses can repeat and expire; deduplicate `event_id` and order by `seq`.
  Statuses and results have no cross-stream ordering. Queries and cancellation
  are request/reply, not durable commands. Timeouts do not prove failure;
  `CancelRequested` is not final. Custom reply inbox prefixes are unsupported.
- **Schedules have one journal owner.** A file lock refuses another scheduler.
  Change `Revision` when instructions or callback behaviour change. Waiting work
  blocks default overlap. Latest catch-up needs prior cron history and does not
  replay every missed occurrence. Delivery and callbacks can repeat; posts,
  thread creation, and multipart delivery have duplicate windows. Only mounted
  tracked Slack, Telegram, Discord, and GitHub receivers are supported, not
  scheduled files or NATS. Execution has 16 active occurrence executions.
  Preparation and `Definition.Run` are trusted host code and must be safe to
  repeat. Unsaved results repeat with the same fire ID. Manual and HTTP triggers
  need a separate trigger authorizer. Background work grants no approval.
- **Browser validation is incomplete.** CI excludes `TestBrowserLiveState` and
  `TestBrowserEndToEnd`. Browser tests need Chromium and Node WebSocket support
  and otherwise skip. CI green does not prove these flows, other browser engines,
  or a production authentication deployment.
- **Presence is advisory, not execution ownership.** Polling can miss short-lived
  changes. Expiry or deletion does not prove that work stopped; do not reassign
  work automatically. Presence adds no scheduler, task routing, or failover.
  Protect the registry with NATS permissions; labels are not authorization claims.
  Keep the caller-owned connection available through shutdown. Existing buckets
  must match the TTL, but storage type and history are not validated. Memory
  presence is process-local and has no default lease renewal. Endpoint readiness
  is not remote platform health; set public URLs through endpoint overrides.
- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent` and resolve pending tool calls first. Retry APIs
  preserve cancellation only with a single owner; they do not provide a process
  lease or undo completed effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved files can fill storage. A fresh provider cannot establish the
  outcome of unfinished host jobs. Guest reconnection needs saved files and
  process identity. Stopping a sandbox need not preserve jobs; detached children
  can escape process-group cancellation.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported, not general OpenAI API OAuth. Protect and persist Kit's
  credential store; stored credentials can take precedence over environment keys.
  Login needs a reachable loopback callback on port 1455 and has no manual
  code-entry fallback. Restart agents to load changes. Logout removes stored
  credentials, not provider-side access.

## [0.23.0] — 2026-10-12

**Asynchronous shell jobs and provider login.**
This is a MINOR release: it adds public job APIs and provider login commands,
and changes shell completion behaviour under the pre-1.0 minor-release
convention. BONNIE remains early and experimental. No release is proven in
production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Saved input continues without an empty or repeated
  user message. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. The optional
  `/web` interface uses the same HTTP channel and run executor.

### Added

- Optional `sandbox.JobSandbox` and `sandbox.JobOutputReader` capabilities,
  `JobStatus`, `ErrJobNotFound`, and `ErrJobUnknown` for asynchronous commands.
  Local, Landlock, Docker, and microsandbox support jobs. `shell_status`,
  `shell_wait`, and `shell_cancel` expose output and targeted cancellation.
  Completed host-job results survive reopening with a fresh provider;
  unfinished host jobs report an unknown outcome rather than repeat commands.
- Shared `auth` commands in the BONNIE CLI and compiled agents for OpenAI
  ChatGPT/Codex login, credential status, and logout. `WithAuthCommand(false)`
  removes the commands from compiled agents. Login does not start a server
  or select a model.

### Changed

- **Breaking behaviour:** on job-capable backends, `shell` waits up to 30 seconds
  by default, then returns a running job instead of stopping the command or
  waiting for completion. Its result uses job JSON. Prompts and callers must
  inspect the status and use job-control tools when work remains active.
  Custom backends without `JobSandbox` keep synchronous execution; the base
  `Sandbox` interface is unchanged.
- Local and Landlock `Stop` cancel tracked jobs. Closing a handle alone does
  not cancel jobs. Asynchronous CLI jobs reject `Command.Timeout`; Local and
  Landlock accept it as an execution deadline.
- Kit's required version moves from v0.126.0 to v0.127.0 for its public provider
  login API. Both example trees pin the published v0.22.1 release and move to
  v0.23.0 only after publication.
- Web views load only the data they display and share one composer template.

### Fixed

- Environment-injected and seeded sandboxes preserve the optional job and
  output-reading capabilities. Injected environment values also apply to jobs;
  unsupported backends do not advertise job support.
- Guest job cancellation uses portable process-group signals. Shells such as
  Dash no longer reject the signal command's unsupported `--` option while
  leaving the job running. A regression test covers that shell behaviour.
- Web chat keeps text and tool parts in their original order and rejects queued
  text already covered by a newer snapshot. Equal-cursor live text still streams.
- Tool names stay on one line, with horizontal scrolling for very long names.
  Action completion no longer enables controls disabled by the run state.

### Removed

- Unused deprecated HTTP client aliases from the internal terminal package.
  This is not an externally importable package.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without it, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel. Do not run
  BONNIE as a user in the `docker` group: access to `/var/run/docker.sock` permits
  a full host escape. Docker uses namespaces, not a separate kernel. Use
  microsandbox for hostile code; it is verified on Linux with KVM.
- **Sandbox egress is open** until a policy is set. Landlock refuses a policy
  it cannot enforce. Microsandbox policy is fixed at creation; a different
  policy on reattachment returns `ErrPolicyMismatch`. Local provides no isolation.
  Automatic runtime installation needs network access when the runtime is absent;
  it does not upgrade existing installations or remove the Linux/KVM requirement.
- **A halt stops the turn, not the step.** A sibling tool call in the same step
  as `request_approval` still runs. Approval gates the next step. Omitting built-in
  human-input tools does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Sandbox tools cannot open the
  host paths named by activation. Put required text in the skill body and files
  in `context/`.
- **HTTP authentication is opt-in.** Configure `WithHTTPAuthenticator` or
  authenticate in front of BONNIE. Health remains public; `operation_id` is
  refused without verified ownership. Web CSRF checks do not replace caller
  authentication. Chat webhooks verify the platform, not the person, and require
  verification credentials.
- **Run ownership is per host.** Use one process and one submission scheduler
  per journal. SQLite protects transactions, not turn coordination or external
  execution. Do not mix direct `Start` with scheduler delivery to the same run.
  Network filesystems are unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Durable events replay after restart;
  live-only deltas do not. Web SSE shows transient assistant text as well as durable
  records. Reconnects do not replay transient text; reasoning deltas are not shown.
  Direct journal writes from another process do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** CLI `serve` does not
  sweep sandboxes. Waiting runs are kept. Publish output before completion;
  later turns on cleaned-up runs start without earlier files. Locks are local
  to one Runner and deletion callbacks must be safe to repeat. Shared directories
  and custom agent factories cannot use automatic cleanup.
- **Shared directories do not coordinate separate processes.** Only Landlock
  and Local support them. One provider rejects overlapping opens; use one server.
  Do not combine them with `WithContextFiles`. Pruning keeps shared directories.
- **Tool recovery is not exactly once.** No tool is replay-safe by default.
  Both saved and current policies must permit replay. Replay calls implementations
  directly, without interactive Kit approval hooks; tools must enforce their own
  authorization and external idempotency. Unknown actions with the same tool and
  arguments are blocked until verified, but different arguments can evade that
  block. An outcome saved before its step retains only the hook's text projection,
  not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not external effects.** Human
  waits park queued inputs. Failed work is not retried automatically. Recovery
  resumes recorded submissions, not older synchronous runs. Steering supports
  text only. Atomic delivery markers and child creation need `runtime.StepJournal`.
  Background children do not keep parents busy; cancellation cannot undo effects.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can repeat. Keep
  policy and limits stable after restart. Usage can be undercounted, unsaved
  initial attachments are lost, and accepted response events can repeat. Checks
  skip suspension and model failure. Drafts can appear before acceptance. Managed
  setup and completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, arguments, results, and reasoning. Logging is synchronous
  and can delay runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** The static agent needs
  neither Go nor BONNIE installed, but its sandbox can need a separate runtime.
  Scoped command operations own their resources; do not retain them after return.
- **Cancellation is cooperative, not rollback or forced isolation.** Models,
  tools, and callbacks must observe context cancellation. Local and Landlock stop
  a process group; a child that creates a new session can escape it. Completed
  effects remain. Route controls to the execution owner. Legacy text answers
  cannot identify the question shown to a delayed client.
- **Chat retry is a new turn.** `/retry` can repeat effects; `/new` keeps the old
  run. Stop an active turn first. Interrupted synchronous HTTP operations still
  need explicit recovery; `address` and `operation_id` cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. JWT and other
  connection options need a caller-supplied authenticated connection.
- **Core NATS can lose tasks and results.** Offline subscribers, overflow, and
  process failure can lose delivery. Interrupted tasks and result publication are
  not retried automatically. Ordinary subscribers each receive a copy.
- **JetStream delivery is at least once.** Another agent can repeat execution;
  redelivery to the same agent reuses its saved local attempt and run. Recovery
  needs the original journal and sandbox data. Broker deduplication is bounded. Each
  agent needs a unique stable identity, journal, and sandbox data with one owner.
  Waiting runs need their original agent. There is no global attempt lookup.
  Consumer changes can replay retained messages; shared consumers divide work.
- **Targeted tasks have no fallback.** Enable them on both client and agent.
  Retention limits bound offline storage. Existing streams and permissions need
  the agent subjects. Task IDs deduplicate per route, not across routes.
- **A publish receipt confirms storage, not execution.** Provision streams or
  permit creation; existing resources are not changed. Result handlers must
  filter task IDs and respect cancellation. Invalid messages need correction.
- **Statuses can repeat and expire.** Deduplicate `event_id` and order by `seq`.
  Statuses and results have no cross-stream ordering. Queries and cancellation
  use request/reply, not durable commands. Timeouts do not prove failure;
  `CancelRequested` is not a final state. Custom reply inbox prefixes are unsupported.
- **Schedules have one journal owner.** A file lock refuses another scheduler.
  Definitions are code; change `Revision` when instructions or callback behaviour
  change. Waiting work blocks default overlap. Latest catch-up needs prior cron
  history and does not replay every missed occurrence.
- **Schedule delivery and callbacks can repeat.** Posts, thread creation, and
  multipart delivery have duplicate windows. Delivery retries saved results.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported,
  not scheduled files or NATS. Execution has 16 active occurrence executions.
  Preparation and `Definition.Run` are trusted host code and must be safe to
  repeat; unsaved callback results repeat with the same fire ID. Manual and HTTP
  triggers need a separate trigger authorizer. Background work grants no approval.
- **Browser validation is incomplete.** CI excludes `TestBrowserLiveState` and
  `TestBrowserEndToEnd` because they fail there. Browser tests require Chromium
  and Node WebSocket support and otherwise skip. CI green does not prove these
  flows, other browser engines, or a production authentication deployment.

- **Presence is advisory, not execution ownership.** Discovery watches poll and
  can miss short-lived changes. Expiry or deletion does not prove a process or
  its tools stopped; do not reassign work automatically. Presence adds no
  scheduler, task routing, or failover. Protect the registry with NATS permissions;
  labels are not authorization claims. The caller owns the NATS connection and
  must keep it available through shutdown. Existing buckets must match the TTL,
  but storage type and history are not validated. The memory store is local to
  one process and has no default lease renewal. Endpoint readiness is not remote
  platform health; provide public URLs through explicit endpoint overrides.

- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent`, and their factories must resolve pending tool
  calls first. Retry APIs preserve cancellation only under the single-owner
  requirement; they do not provide a process lease or undo completed effects.
- **Job output has no disk-use limit.** Model output is bounded to 32 KiB per
  stream, but saved output files can fill storage. A fresh provider cannot
  establish the outcome of unfinished host jobs. Guest reconnection needs its
  saved files and process identity. Stopping a sandbox need not preserve jobs;
  process-group cancellation cannot contain children that deliberately detach.
- **Provider login uses a shared credential store.** Only OpenAI ChatGPT/Codex
  login is supported, not general OpenAI API OAuth. Protect and persist Kit's
  credential store; stored credentials can take precedence over environment
  keys. Login needs a reachable loopback callback on port 1455 and has no manual
  code-entry fallback. Restart agents to load changes. Logout removes stored
  credentials, not the account grant, environment keys, or loaded credentials.

## [0.22.1] — 2026-10-10

**Completion-hook recovery fixes.**
This is a PATCH release: saved-conversation continuation and JetStream shutdown
fixes restore existing behaviour without changing public signatures. The custom
agent continuation requirement is unchanged from v0.22.0. BONNIE remains early
and experimental. No release is proven in production. Do not use it for work
whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Saved input continues without an empty or repeated
  user message. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. The optional
  `/web` interface uses the same HTTP channel and run executor.

### Fixed

- JetStream shutdown no longer reports a cancelled result-size lookup as a
  channel failure. Unacknowledged input remains available for redelivery.
- `WithCompletionHook` now forwards saved-conversation continuation to the
  managed agent. Interrupted runs can recover through targeted JetStream
  redelivery without a repeated or empty user prompt. Agents without this
  capability return `runtime.ErrContinuationUnsupported` (#18).
- Run the build dry-run test serially because its stdout capture changes
  `os.Stdout`. This prevents a data race with parallel CLI tests in CI.

### Changed

- Both example trees pin the published v0.22.0 release. They move to v0.22.1
  only after publication.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without it, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel. Do not run
  BONNIE as a user in the `docker` group: access to `/var/run/docker.sock` permits
  a full host escape. Docker uses namespaces, not a separate kernel. Use
  microsandbox for hostile code; it is verified on Linux with KVM.
- **Sandbox egress is open** until a policy is set. Landlock refuses a policy
  it cannot enforce. Microsandbox policy is fixed at creation; a different
  policy on reattachment returns `ErrPolicyMismatch`. Local provides no isolation.
  Automatic runtime installation needs network access when the runtime is absent;
  it does not upgrade existing installations or remove the Linux/KVM requirement.
- **A halt stops the turn, not the step.** A sibling tool call in the same step
  as `request_approval` still runs. Approval gates the next step. Omitting built-in
  human-input tools does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Sandbox tools cannot open the
  host paths named by activation. Put required text in the skill body and files
  in `context/`.
- **HTTP authentication is opt-in.** Configure `WithHTTPAuthenticator` or
  authenticate in front of BONNIE. Health remains public; `operation_id` is
  refused without verified ownership. Web CSRF checks do not replace caller
  authentication. Chat webhooks verify the platform, not the person, and require
  verification credentials.
- **Run ownership is per host.** Use one process and one submission scheduler
  per journal. SQLite protects transactions, not turn coordination or external
  execution. Do not mix direct `Start` with scheduler delivery to the same run.
  Network filesystems are unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Durable events replay after restart;
  live-only deltas do not. Web SSE shows transient assistant text as well as durable
  records. Reconnects do not replay transient text; reasoning deltas are not shown.
  Direct journal writes from another process do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** CLI `serve` does not
  sweep sandboxes. Waiting runs are kept. Publish output before completion;
  later turns on cleaned-up runs start without earlier files. Locks are local
  to one Runner and deletion callbacks must be safe to repeat. Shared directories
  and custom agent factories cannot use automatic cleanup.
- **Shared directories do not coordinate separate processes.** Only Landlock
  and Local support them. One provider rejects overlapping opens; use one server.
  Do not combine them with `WithContextFiles`. Pruning keeps shared directories.
- **Tool recovery is not exactly once.** No tool is replay-safe by default.
  Both saved and current policies must permit replay. Replay calls implementations
  directly, without interactive Kit approval hooks; tools must enforce their own
  authorization and external idempotency. Unknown actions with the same tool and
  arguments are blocked until verified, but different arguments can evade that
  block. An outcome saved before its step retains only the hook's text projection,
  not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not external effects.** Human
  waits park queued inputs. Failed work is not retried automatically. Recovery
  resumes recorded submissions, not older synchronous runs. Steering supports
  text only. Atomic delivery markers and child creation need `runtime.StepJournal`.
  Background children do not keep parents busy; cancellation cannot undo effects.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can repeat. Keep
  policy and limits stable after restart. Usage can be undercounted, unsaved
  initial attachments are lost, and accepted response events can repeat. Checks
  skip suspension and model failure. Drafts can appear before acceptance. Managed
  setup and completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, arguments, results, and reasoning. Logging is synchronous
  and can delay runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** The static agent needs
  neither Go nor BONNIE installed, but its sandbox can need a separate runtime.
  Scoped command operations own their resources; do not retain them after return.
- **Cancellation is cooperative, not rollback or forced isolation.** Models,
  tools, and callbacks must observe context cancellation. Local and Landlock stop
  a process group; a child that creates a new session can escape it. Completed
  effects remain. Route controls to the execution owner. Legacy text answers
  cannot identify the question shown to a delayed client.
- **Chat retry is a new turn.** `/retry` can repeat effects; `/new` keeps the old
  run. Stop an active turn first. Interrupted synchronous HTTP operations still
  need explicit recovery; `address` and `operation_id` cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. JWT and other
  connection options need a caller-supplied authenticated connection.
- **Core NATS can lose tasks and results.** Offline subscribers, overflow, and
  process failure can lose delivery. Interrupted tasks and result publication are
  not retried automatically. Ordinary subscribers each receive a copy.
- **JetStream delivery is at least once.** Another agent can repeat execution;
  redelivery to the same agent reuses its saved local attempt and run. Recovery
  needs the original journal and sandbox data. Broker deduplication is bounded. Each
  agent needs a unique stable identity, journal, and sandbox data with one owner.
  Waiting runs need their original agent. There is no global attempt lookup.
  Consumer changes can replay retained messages; shared consumers divide work.
- **Targeted tasks have no fallback.** Enable them on both client and agent.
  Retention limits bound offline storage. Existing streams and permissions need
  the agent subjects. Task IDs deduplicate per route, not across routes.
- **A publish receipt confirms storage, not execution.** Provision streams or
  permit creation; existing resources are not changed. Result handlers must
  filter task IDs and respect cancellation. Invalid messages need correction.
- **Statuses can repeat and expire.** Deduplicate `event_id` and order by `seq`.
  Statuses and results have no cross-stream ordering. Queries and cancellation
  use request/reply, not durable commands. Timeouts do not prove failure;
  `CancelRequested` is not a final state. Custom reply inbox prefixes are unsupported.
- **Schedules have one journal owner.** A file lock refuses another scheduler.
  Definitions are code; change `Revision` when instructions or callback behaviour
  change. Waiting work blocks default overlap. Latest catch-up needs prior cron
  history and does not replay every missed occurrence.
- **Schedule delivery and callbacks can repeat.** Posts, thread creation, and
  multipart delivery have duplicate windows. Delivery retries saved results.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported,
  not scheduled files or NATS. Execution has 16 active occurrence executions.
  Preparation and `Definition.Run` are trusted host code and must be safe to
  repeat; unsaved callback results repeat with the same fire ID. Manual and HTTP
  triggers need a separate trigger authorizer. Background work grants no approval.
- **Browser validation is incomplete.** CI excludes `TestBrowserLiveState` and
  `TestBrowserEndToEnd` because they fail there. Browser tests require Chromium
  and Node WebSocket support and otherwise skip. CI green does not prove these
  flows, other browser engines, or a production authentication deployment.

- **Presence is advisory, not execution ownership.** Discovery watches poll and
  can miss short-lived changes. Expiry or deletion does not prove a process or
  its tools stopped; do not reassign work automatically. Presence adds no
  scheduler, task routing, or failover. Protect the registry with NATS permissions;
  labels are not authorization claims. The caller owns the NATS connection and
  must keep it available through shutdown. Existing buckets must match the TTL,
  but storage type and history are not validated. The memory store is local to
  one process and has no default lease renewal. Endpoint readiness is not remote
  platform health; provide public URLs through explicit endpoint overrides.

- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent`, and their factories must resolve pending tool
  calls first. Retry APIs preserve cancellation only under the single-owner
  requirement; they do not provide a process lease or undo completed effects.

## [0.22.0] — 2026-10-10

**Saved-input recovery and durable cancellation.**
This is a MINOR release because it adds public continuation and retry APIs and
changes recovery requirements for custom agents under the pre-1.0 minor-release
convention. BONNIE remains early and experimental. No release is proven in
production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Saved input continues without an empty or repeated
  user message. Uncertain external effects need verification, not blind replay.
  Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. The optional
  `/web` interface uses the same HTTP channel and run executor.

### Added

- `runtime.ContinuationAgent` continues generation from a restored conversation
  without adding user input. `runtime.ErrContinuationUnsupported` identifies
  agents that cannot safely continue saved input.
- `runtime.Runner.StartRetry` and `chat.Ref.SendRetry` retry admitted input
  without starting a replacement turn after explicit cancellation. The check
  and start share one run reservation. Use normal `Start` or `Send` for new input.

### Changed

- **Breaking: custom agents that recover saved input must implement
  `runtime.ContinuationAgent`.** Unsupported agents return
  `runtime.ErrContinuationUnsupported` instead of adding empty or repeated input.
  Factories must resolve pending tool calls before continuation.
- Kit is pinned to v0.126.0 for `ContinueResult`. Related indirect dependencies
  are updated; the required Go version remains 1.27.
- Both example trees pin the already-published v0.21.0 before this release.
  They move to v0.22.0 only after publication.

### Fixed

- Durable cancellation accepts inactive interrupted turns and running turns
  left by a dead owner. JetStream task retries keep cancelled admissions
  cancelled, including a crash before the cancellation checkpoint. Turn scope
  and the single-owner requirement remain unchanged; external effects cannot
  be undone. New input can still continue a cancelled conversation.
- Interrupted runs use Kit's saved-conversation continuation API instead of
  adding an empty or repeated user prompt. Repeated restarts keep the original
  input once, including during completion checks. Tool recovery rules are unchanged.
- Sandbox agent wrappers forward saved-conversation continuation, including
  its result and error.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without it, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel. Do not run
  BONNIE as a user in the `docker` group: access to `/var/run/docker.sock` permits
  a full host escape. Docker uses namespaces, not a separate kernel. Use
  microsandbox for hostile code; it is verified on Linux with KVM.
- **Sandbox egress is open** until a policy is set. Landlock refuses a policy
  it cannot enforce. Microsandbox policy is fixed at creation; a different
  policy on reattachment returns `ErrPolicyMismatch`. Local provides no isolation.
  Automatic runtime installation needs network access when the runtime is absent;
  it does not upgrade existing installations or remove the Linux/KVM requirement.
- **A halt stops the turn, not the step.** A sibling tool call in the same step
  as `request_approval` still runs. Approval gates the next step. Omitting built-in
  human-input tools does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Sandbox tools cannot open the
  host paths named by activation. Put required text in the skill body and files
  in `context/`.
- **HTTP authentication is opt-in.** Configure `WithHTTPAuthenticator` or
  authenticate in front of BONNIE. Health remains public; `operation_id` is
  refused without verified ownership. Web CSRF checks do not replace caller
  authentication. Chat webhooks verify the platform, not the person, and require
  verification credentials.
- **Run ownership is per host.** Use one process and one submission scheduler
  per journal. SQLite protects transactions, not turn coordination or external
  execution. Do not mix direct `Start` with scheduler delivery to the same run.
  Network filesystems are unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Durable events replay after restart;
  live-only deltas do not. Web SSE shows transient assistant text as well as durable
  records. Reconnects do not replay transient text; reasoning deltas are not shown.
  Direct journal writes from another process do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** CLI `serve` does not
  sweep sandboxes. Waiting runs are kept. Publish output before completion;
  later turns on cleaned-up runs start without earlier files. Locks are local
  to one Runner and deletion callbacks must be safe to repeat. Shared directories
  and custom agent factories cannot use automatic cleanup.
- **Shared directories do not coordinate separate processes.** Only Landlock
  and Local support them. One provider rejects overlapping opens; use one server.
  Do not combine them with `WithContextFiles`. Pruning keeps shared directories.
- **Tool recovery is not exactly once.** No tool is replay-safe by default.
  Both saved and current policies must permit replay. Replay calls implementations
  directly, without interactive Kit approval hooks; tools must enforce their own
  authorization and external idempotency. Unknown actions with the same tool and
  arguments are blocked until verified, but different arguments can evade that
  block. An outcome saved before its step retains only the hook's text projection,
  not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not external effects.** Human
  waits park queued inputs. Failed work is not retried automatically. Recovery
  resumes recorded submissions, not older synchronous runs. Steering supports
  text only. Atomic delivery markers and child creation need `runtime.StepJournal`.
  Background children do not keep parents busy; cancellation cannot undo effects.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can repeat. Keep
  policy and limits stable after restart. Usage can be undercounted, unsaved
  initial attachments are lost, and accepted response events can repeat. Checks
  skip suspension and model failure. Drafts can appear before acceptance. Managed
  setup and completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, arguments, results, and reasoning. Logging is synchronous
  and can delay runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** The static agent needs
  neither Go nor BONNIE installed, but its sandbox can need a separate runtime.
  Scoped command operations own their resources; do not retain them after return.
- **Cancellation is cooperative, not rollback or forced isolation.** Models,
  tools, and callbacks must observe context cancellation. Local and Landlock stop
  a process group; a child that creates a new session can escape it. Completed
  effects remain. Route controls to the execution owner. Legacy text answers
  cannot identify the question shown to a delayed client.
- **Chat retry is a new turn.** `/retry` can repeat effects; `/new` keeps the old
  run. Stop an active turn first. Interrupted synchronous HTTP operations still
  need explicit recovery; `address` and `operation_id` cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. JWT and other
  connection options need a caller-supplied authenticated connection.
- **Core NATS can lose tasks and results.** Offline subscribers, overflow, and
  process failure can lose delivery. Interrupted tasks and result publication are
  not retried automatically. Ordinary subscribers each receive a copy.
- **JetStream delivery is at least once.** Another agent can repeat execution;
  redelivery to the same agent reuses its saved local attempt and run. Recovery
  needs the original journal and sandbox data. Broker deduplication is bounded. Each
  agent needs a unique stable identity, journal, and sandbox data with one owner.
  Waiting runs need their original agent. There is no global attempt lookup.
  Consumer changes can replay retained messages; shared consumers divide work.
- **Targeted tasks have no fallback.** Enable them on both client and agent.
  Retention limits bound offline storage. Existing streams and permissions need
  the agent subjects. Task IDs deduplicate per route, not across routes.
- **A publish receipt confirms storage, not execution.** Provision streams or
  permit creation; existing resources are not changed. Result handlers must
  filter task IDs and respect cancellation. Invalid messages need correction.
- **Statuses can repeat and expire.** Deduplicate `event_id` and order by `seq`.
  Statuses and results have no cross-stream ordering. Queries and cancellation
  use request/reply, not durable commands. Timeouts do not prove failure;
  `CancelRequested` is not a final state. Custom reply inbox prefixes are unsupported.
- **Schedules have one journal owner.** A file lock refuses another scheduler.
  Definitions are code; change `Revision` when instructions or callback behaviour
  change. Waiting work blocks default overlap. Latest catch-up needs prior cron
  history and does not replay every missed occurrence.
- **Schedule delivery and callbacks can repeat.** Posts, thread creation, and
  multipart delivery have duplicate windows. Delivery retries saved results.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported,
  not scheduled files or NATS. Execution has 16 active occurrence executions.
  Preparation and `Definition.Run` are trusted host code and must be safe to
  repeat; unsaved callback results repeat with the same fire ID. Manual and HTTP
  triggers need a separate trigger authorizer. Background work grants no approval.
- **Browser validation is incomplete.** CI excludes `TestBrowserLiveState` and
  `TestBrowserEndToEnd` because they fail there. Browser tests require Chromium
  and Node WebSocket support and otherwise skip. CI green does not prove these
  flows, other browser engines, or a production authentication deployment.

- **Presence is advisory, not execution ownership.** Discovery watches poll and
  can miss short-lived changes. Expiry or deletion does not prove a process or
  its tools stopped; do not reassign work automatically. Presence adds no
  scheduler, task routing, or failover. Protect the registry with NATS permissions;
  labels are not authorization claims. The caller owns the NATS connection and
  must keep it available through shutdown. Existing buckets must match the TTL,
  but storage type and history are not validated. The memory store is local to
  one process and has no default lease renewal. Endpoint readiness is not remote
  platform health; provide public URLs through explicit endpoint overrides.

- **Saved-input continuation needs agent support.** Custom agents must implement
  `runtime.ContinuationAgent`, and their factories must resolve pending tool
  calls first. Retry APIs preserve cancellation only under the single-owner
  requirement; they do not provide a process lease or undo completed effects.

## [0.21.0] — 2026-10-09

**Live web updates, theme control, and interruption recovery.**
This is a MINOR release because it adds public event and interruption APIs
and new web features, and changes identity APIs and wire formats under its
pre-1.0 minor-release convention. BONNIE remains early and experimental. No release is
proven in production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Uncertain external effects need verification,
  not blind replay. Execution is not exactly once; callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, events, durable submissions, and owned child runs. The optional
  `/web` interface uses the same HTTP channel and run executor.

### Added

- `runtime.EventBus.SubscribeAll` provides a live-only stream across runs.
- `runtime.Runner.Interrupt` stops an active turn for lifecycle recovery.
  `runtime.RunInterrupted` distinguishes this state from operator cancellation;
  `Start` continues the durable conversation.
- Web theme control with System, Light, and Dark settings. The browser saves
  the choice and keeps it across live view updates.
- Web assistant text streams before the durable reply. Transient text is escaped
  plain text; completed messages use safe Markdown from the durable snapshot.

### Changed

- **Breaking: agent terminology replaces the former identity names.** Public
  configuration and protocol fields use `AgentID`; the optional channel interface
  and method use `AgentIdentity`. Presence identity and filter fields use `Agent`.
  There are no deprecated aliases. BONNIE is an agent framework; task execution
  is one use, not the definition of an agent.
- **Breaking: NATS and presence formats change.** Identity JSON uses `agent_id`
  in NATS and `agent` in presence. Targeted task subjects use
  `<task-subject>.agent.<agent-id>` and presence KV keys use the `a_` prefix.
  Upgrade clients, publishers, stream subjects, and broker permissions together.
  Drain the old deployment and back up journals before upgrade. Old persisted
  NATS result, admission, and status payloads need an explicit offline migration
  that preserves run data, or a new journal for new work. Re-register presence
  after old instances stop. Do not delete journals with unfinished runs.
- Web views use event-driven Datastar SSE patches instead of snapshot polling.
  Navigation, trace filters, and first-message run creation do not reload the
  document. View changes release live subscriptions; idle streams do not read
  the journal.
- **Web DOM compatibility:** custom integrations must use
  `#application[data-view]` instead of `body[data-view]`. Live connection IDs
  are view-specific.
- **Run-state compatibility:** clients must handle the new `interrupted` state.
  It is terminal for active execution but permits continuation with `Start`.
  NATS shutdown and connection loss interrupt turns instead of recording an
  operator cancellation.

### Fixed

- Open the live connection before sending the first message, so the first turn
  can stream. Disconnects and view changes release their subscriptions.
- Preserve the admitted local JetStream attempt and run identity on redelivery
  after interruption. Retry fetch errors during transport recovery.
- Check only the interrupted turn for a saved user prompt. An identical prompt
  in an earlier turn no longer hides unsaved input. Recovery keeps caller-supplied
  attachments when the input was not saved.
- Reject external schedule triggers without both an occurrence ID and scheduled
  time before contacting the server.
- Correct the root README's stale statements about transient model text and
  JetStream interruption recovery.
- Prepare the Docker test image before parallel CI tests, with bounded retries
  and a public mirror fallback. Image download failures retain full diagnostics;
  Docker tests are not skipped.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without it, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel. Do not run
  BONNIE as a user in the `docker` group: access to `/var/run/docker.sock` permits
  a full host escape. Docker uses namespaces, not a separate kernel. Use
  microsandbox for hostile code; it is verified on Linux with KVM.
- **Sandbox egress is open** until a policy is set. Landlock refuses a policy
  it cannot enforce. Microsandbox policy is fixed at creation; a different
  policy on reattachment returns `ErrPolicyMismatch`. Local provides no isolation.
  Automatic runtime installation needs network access when the runtime is absent;
  it does not upgrade existing installations or remove the Linux/KVM requirement.
- **A halt stops the turn, not the step.** A sibling tool call in the same step
  as `request_approval` still runs. Approval gates the next step. Omitting built-in
  human-input tools does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Sandbox tools cannot open the
  host paths named by activation. Put required text in the skill body and files
  in `context/`.
- **HTTP authentication is opt-in.** Configure `WithHTTPAuthenticator` or
  authenticate in front of BONNIE. Health remains public; `operation_id` is
  refused without verified ownership. Web CSRF checks do not replace caller
  authentication. Chat webhooks verify the platform, not the person, and require
  verification credentials.
- **Run ownership is per host.** Use one process and one submission scheduler
  per journal. SQLite protects transactions, not turn coordination or external
  execution. Do not mix direct `Start` with scheduler delivery to the same run.
  Network filesystems are unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Durable events replay after restart;
  live-only deltas do not. Web SSE shows transient assistant text as well as durable
  records. Reconnects do not replay transient text; reasoning deltas are not shown.
  Direct journal writes from another process do not publish live events in this host.
- **Cleanup is opt-in and deletes files, not history.** CLI `serve` does not
  sweep sandboxes. Waiting runs are kept. Publish output before completion;
  later turns on cleaned-up runs start without earlier files. Locks are local
  to one Runner and deletion callbacks must be safe to repeat. Shared directories
  and custom agent factories cannot use automatic cleanup.
- **Shared directories do not coordinate separate processes.** Only Landlock
  and Local support them. One provider rejects overlapping opens; use one server.
  Do not combine them with `WithContextFiles`. Pruning keeps shared directories.
- **Tool recovery is not exactly once.** No tool is replay-safe by default.
  Both saved and current policies must permit replay. Replay calls implementations
  directly, without interactive Kit approval hooks; tools must enforce their own
  authorization and external idempotency. Unknown actions with the same tool and
  arguments are blocked until verified, but different arguments can evade that
  block. An outcome saved before its step retains only the hook's text projection,
  not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not external effects.** Human
  waits park queued inputs. Failed work is not retried automatically. Recovery
  resumes recorded submissions, not older synchronous runs. Steering supports
  text only. Atomic delivery markers and child creation need `runtime.StepJournal`.
  Background children do not keep parents busy; cancellation cannot undo effects.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can repeat. Keep
  policy and limits stable after restart. Usage can be undercounted, unsaved
  initial attachments are lost, and accepted response events can repeat. Checks
  skip suspension and model failure. Drafts can appear before acceptance. Managed
  setup and completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, arguments, results, and reasoning. Logging is synchronous
  and can delay runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** The static agent needs
  neither Go nor BONNIE installed, but its sandbox can need a separate runtime.
  Scoped command operations own their resources; do not retain them after return.
- **Cancellation is cooperative, not rollback or forced isolation.** Models,
  tools, and callbacks must observe context cancellation. Local and Landlock stop
  a process group; a child that creates a new session can escape it. Completed
  effects remain. Route controls to the execution owner. Legacy text answers
  cannot identify the question shown to a delayed client.
- **Chat retry is a new turn.** `/retry` can repeat effects; `/new` keeps the old
  run. Stop an active turn first. Interrupted synchronous HTTP operations still
  need explicit recovery; `address` and `operation_id` cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. JWT and other
  connection options need a caller-supplied authenticated connection.
- **Core NATS can lose tasks and results.** Offline subscribers, overflow, and
  process failure can lose delivery. Interrupted tasks and result publication are
  not retried automatically. Ordinary subscribers each receive a copy.
- **JetStream delivery is at least once.** Another agent can repeat execution;
  redelivery to the same agent reuses its saved local attempt and run. Recovery
  needs the original journal and sandbox data. Broker deduplication is bounded. Each
  agent needs a unique stable identity, journal, and sandbox data with one owner.
  Waiting runs need their original agent. There is no global attempt lookup.
  Consumer changes can replay retained messages; shared consumers divide work.
- **Targeted tasks have no fallback.** Enable them on both client and agent.
  Retention limits bound offline storage. Existing streams and permissions need
  the agent subjects. Task IDs deduplicate per route, not across routes.
- **A publish receipt confirms storage, not execution.** Provision streams or
  permit creation; existing resources are not changed. Result handlers must
  filter task IDs and respect cancellation. Invalid messages need correction.
- **Statuses can repeat and expire.** Deduplicate `event_id` and order by `seq`.
  Statuses and results have no cross-stream ordering. Queries and cancellation
  use request/reply, not durable commands. Timeouts do not prove failure;
  `CancelRequested` is not a final state. Custom reply inbox prefixes are unsupported.
- **Schedules have one journal owner.** A file lock refuses another scheduler.
  Definitions are code; change `Revision` when instructions or callback behaviour
  change. Waiting work blocks default overlap. Latest catch-up needs prior cron
  history and does not replay every missed occurrence.
- **Schedule delivery and callbacks can repeat.** Posts, thread creation, and
  multipart delivery have duplicate windows. Delivery retries saved results.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported,
  not scheduled files or NATS. Execution has 16 active occurrence executions.
  Preparation and `Definition.Run` are trusted host code and must be safe to
  repeat; unsaved callback results repeat with the same fire ID. Manual and HTTP
  triggers need a separate trigger authorizer. Background work grants no approval.
- **Browser validation is incomplete.** CI excludes `TestBrowserLiveState` and
  `TestBrowserEndToEnd` because they fail there. Browser tests require Chromium
  and Node WebSocket support and otherwise skip. CI green does not prove these
  flows, other browser engines, or a production authentication deployment.

- **Presence is advisory, not execution ownership.** Discovery watches poll and
  can miss short-lived changes. Expiry or deletion does not prove a process or
  its tools stopped; do not reassign work automatically. Presence adds no
  scheduler, task routing, or failover. Protect the registry with NATS permissions;
  labels are not authorization claims. The caller owns the NATS connection and
  must keep it available through shutdown. Existing buckets must match the TTL,
  but storage type and history are not validated. The memory store is local to
  one process and has no default lease renewal. Endpoint readiness is not remote
  platform health; provide public URLs through explicit endpoint overrides.

## [0.20.0] — 2026-10-09

**Agent presence and operator commands in deployed agents.**
This is a MINOR release because it adds public presence APIs and agent commands.
The pre-1.0 command surface changes; check custom command names before upgrading.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Tool intents record calls before execution;
  uncertain external effects need verification, not blind replay. Execution is
  not exactly once. Completion and schedule callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. Cleanup skips waiting runs; queued inputs remain
  parked until the human wait ends. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, an NDJSON event stream, durable submissions, and owned child runs.
  The optional `/web` interface uses the same HTTP channel and run executor.
  Presence adds no HTTP discovery route and does not change authentication.

### Added

- Agent binaries include `chat`, `runs list/show/inspect`, `schedules`, and
  `version` by default, plus an explicit `serve` command. Code options can
  disable each operator command. Commands share their implementation with the
  BONNIE CLI and use the agent's configured address and journal defaults.
- Terminal chat accepts a bearer token with `--token`.
- Branded 1200 × 630 social preview image with the BONNIE logo, plus page-specific
  Open Graph and Twitter card metadata on the documentation site. Build checks
  verify the image and tags without an optional renderer.
- Optional agent presence with stable agent and process instance identities,
  labels, endpoint capabilities, and discovery watches.
- NATS JetStream KV registry with TTL expiry and revision-checked ownership.
- `WithPresence` host lifecycle integration and presence endpoint reporting for
  HTTP, NATS, Slack, Discord, Telegram, and GitHub. Presence does not schedule
  work or authorize automatic reassignment.

### Changed

- **Command-name compatibility:** `Agent.Serve` now includes `chat`, `runs`,
  `schedules`, `version`, and `serve`. Check custom commands for name conflicts.
  Disable operator commands with `WithChatCommand(false)`,
  `WithRunsCommand(false)`, `WithSchedulesCommand(false)`, or
  `WithVersionCommand(false)` before adding a conflicting custom command.
  Default invocation still serves the agent. Disabling commands does not
  restrict HTTP routes or journal access, or remove binary dependencies.
- Move runs and schedules commands into a shared internal package for use by
  the CLI and agent binaries. Run commands use the command context and output
  writer, and return journal close errors.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without it, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel. Do not run
  BONNIE as a user in the `docker` group: access to `/var/run/docker.sock` permits
  a full host escape. Docker uses namespaces, not a separate kernel. Use
  microsandbox for hostile code; it is verified on Linux with KVM.
- **Sandbox egress is open** until a policy is set. Landlock refuses a policy
  it cannot enforce. Microsandbox policy is fixed at creation; a different
  policy on reattachment returns `ErrPolicyMismatch`. Local provides no isolation.
  Automatic runtime installation needs network access when the runtime is absent;
  it does not upgrade existing installations or remove the Linux/KVM requirement.
- **A halt stops the turn, not the step.** A sibling tool call in the same step
  as `request_approval` still runs. Approval gates the next step. Omitting built-in
  human-input tools does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Sandbox tools cannot open the
  host paths named by activation. Put required text in the skill body and files
  in `context/`.
- **HTTP authentication is opt-in.** Configure `WithHTTPAuthenticator` or
  authenticate in front of BONNIE. Health remains public; `operation_id` is
  refused without verified ownership. Web CSRF checks do not replace caller
  authentication. Chat webhooks verify the platform, not the person, and require
  verification credentials.
- **Run ownership is per host.** Use one process and one submission scheduler
  per journal. SQLite protects transactions, not turn coordination or external
  execution. Do not mix direct `Start` with scheduler delivery to the same run.
  Network filesystems are unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Durable events replay after restart;
  live-only deltas do not. Web SSE shows durable records, not token deltas.
- **Cleanup is opt-in and deletes files, not history.** CLI `serve` does not
  sweep sandboxes. Waiting runs are kept. Publish output before completion;
  later turns on cleaned-up runs start without earlier files. Locks are local
  to one Runner and deletion callbacks must be safe to repeat. Shared directories
  and custom agent factories cannot use automatic cleanup.
- **Shared directories do not coordinate separate processes.** Only Landlock
  and Local support them. One provider rejects overlapping opens; use one server.
  Do not combine them with `WithContextFiles`. Pruning keeps shared directories.
- **Tool recovery is not exactly once.** No tool is replay-safe by default.
  Both saved and current policies must permit replay. Replay calls implementations
  directly, without interactive Kit approval hooks; tools must enforce their own
  authorization and external idempotency. Unknown actions with the same tool and
  arguments are blocked until verified, but different arguments can evade that
  block. An outcome saved before its step retains only the hook's text projection,
  not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not external effects.** Human
  waits park queued inputs. Failed work is not retried automatically. Recovery
  resumes recorded submissions, not older synchronous runs. Steering supports
  text only. Atomic delivery markers and child creation need `runtime.StepJournal`.
  Background children do not keep parents busy; cancellation cannot undo effects.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can repeat. Keep
  policy and limits stable after restart. Usage can be undercounted, unsaved
  initial attachments are lost, and accepted response events can repeat. Checks
  skip suspension and model failure. Drafts can appear before acceptance. Managed
  setup and completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, arguments, results, and reasoning. Logging is synchronous
  and can delay runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** The static agent needs
  neither Go nor BONNIE installed, but its sandbox can need a separate runtime.
  Scoped command operations own their resources; do not retain them after return.
- **Cancellation is cooperative, not rollback or forced isolation.** Models,
  tools, and callbacks must observe context cancellation. Local and Landlock stop
  a process group; a child that creates a new session can escape it. Completed
  effects remain. Route controls to the execution owner. Legacy text answers
  cannot identify the question shown to a delayed client.
- **Chat retry is a new turn.** `/retry` can repeat effects; `/new` keeps the old
  run. Stop an active turn first. Interrupted synchronous HTTP operations still
  need explicit recovery; `address` and `operation_id` cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. JWT and other
  connection options need a caller-supplied authenticated connection.
- **Core NATS can lose tasks and results.** Offline subscribers, overflow, and
  process failure can lose delivery. Interrupted tasks and result publication are
  not retried automatically. Ordinary subscribers each receive a copy.
- **JetStream delivery is at least once.** Another agent can repeat execution;
  interrupted tasks start fresh attempts. Broker deduplication is bounded. Each
  agent needs a unique stable identity, journal, and sandbox data with one owner.
  Waiting runs need their original agent. There is no global attempt lookup.
  Consumer changes can replay retained messages; shared consumers divide work.
- **Targeted tasks have no fallback.** Enable them on both client and agent.
  Retention limits bound offline storage. Existing streams and permissions need
  the agent subjects. Task IDs deduplicate per route, not across routes.
- **A publish receipt confirms storage, not execution.** Provision streams or
  permit creation; existing resources are not changed. Result handlers must
  filter task IDs and respect cancellation. Invalid messages need correction.
- **Statuses can repeat and expire.** Deduplicate `event_id` and order by `seq`.
  Statuses and results have no cross-stream ordering. Queries and cancellation
  use request/reply, not durable commands. Timeouts do not prove failure;
  `CancelRequested` is not a final state. Custom reply inbox prefixes are unsupported.
- **Schedules have one journal owner.** A file lock refuses another scheduler.
  Definitions are code; change `Revision` when instructions or callback behaviour
  change. Waiting work blocks default overlap. Latest catch-up needs prior cron
  history and does not replay every missed occurrence.
- **Schedule delivery and callbacks can repeat.** Posts, thread creation, and
  multipart delivery have duplicate windows. Delivery retries saved results.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported,
  not scheduled files or NATS. Execution has 16 active occurrence executions.
  Preparation and `Definition.Run` are trusted host code and must be safe to
  repeat; unsaved callback results repeat with the same fire ID. Manual and HTTP
  triggers need a separate trigger authorizer. Background work grants no approval.
- **Browser validation is incomplete.** CI excludes `TestBrowserLiveState` and
  `TestBrowserEndToEnd` because they fail there. Browser tests require Chromium
  and Node WebSocket support and otherwise skip. CI green does not prove these
  flows, other browser engines, or a production authentication deployment.

- **Presence is advisory, not execution ownership.** Discovery watches poll and
  can miss short-lived changes. Expiry or deletion does not prove a process or
  its tools stopped; do not reassign work automatically. Presence adds no
  scheduler, task routing, or failover. Protect the registry with NATS permissions;
  labels are not authorization claims. The caller owns the NATS connection and
  must keep it available through shutdown. Existing buckets must match the TTL,
  but storage type and history are not validated. The memory store is local to
  one process and has no default lease renewal. Endpoint readiness is not remote
  platform health; provide public URLs through explicit endpoint overrides.

## [0.19.0] — 2026-10-08

**Durable work, agent commands, scheduled callbacks, and a web interface.**
This is a MINOR release because it adds public APIs and HTTP routes.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls and results. SQLite commits each
  tool-calling step atomically. Tool intents now record calls before execution;
  uncertain external effects need verification, not blind replay. Execution is
  not exactly once. Completion and schedule callbacks can run again.
- **A run parks indefinitely.** A human-input wait needs no live agent process
  or running sandbox compute. Resume supplies the answer after restart. Keep
  the journal and sandbox data. Cleanup skips waiting runs; queued inputs remain
  parked until the human wait ends. JetStream waits need their original agent.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose runs,
  snapshots, an NDJSON event stream, durable submissions, and owned child runs.
  The optional `/web` interface uses the same HTTP channel and run executor.

### Added

- Add `WithCommand` for agent-specific Cobra commands, root flags, and hooks
  in built binaries. Add `Agent.Configure` for parsed options before startup.
- Add scoped `Agent.WithJournal` and `Agent.WithRuntime` operations without
  starting an HTTP server. See `docs/AGENT_COMMANDS.md` for resource rules.
- Add `schedule.Definition.Run` for durable host callbacks with no agent
  dispatches. Recovery repeats unsaved results with the same fire ID. Callbacks
  must be safe to repeat.
- Add `bonnie runs inspect [run-id]` for read-only terminal inspection of a
  local journal. Use Bubbles for run filtering, detail scrolling, loading,
  and keyboard help. Show record payloads on demand and refresh live runs.
- Store tool intents before execution and recover interrupted calls with an
  explicit replay-safe policy. Unknown external actions are not repeated.
- Add durable submissions with request-ID deduplication, queued input,
  text steering, withdrawal, and restart recovery. The service starts a
  submission scheduler and leaves human-input waits parked.
- Add durable child runs with stable creation keys, foreground waits,
  background ownership, and cancellation of owned descendants.
- Add HTTP submission and child-run routes. See `docs/DURABLE_WORK.md` for
  usage and the single-process ownership requirement.
- Add a repeatable Chromium web test with the actual SQLite journal, Runner,
  HTTP channel, and hermetic Kit scripted model. Check live updates, conversation
  actions, trace controls, and approval. Add an opt-in offline web demo server
  with a durable journal and no model credentials.
- Add `WithWebUI`, `--web` for serving, and `bonnie dev --web`. Serve a
  chat-first templ, shadcn-templ, and Datastar interface at `/web` with the
  BONNIE palette, separate run controls, and a striped journal trace table.
  Embed browser assets and use the HTTP authenticator with CSRF checks.
  The dev loop waits for health readiness and opens a browser instead of
  the default TUI. Web streams close on shutdown and reconnect after reload.
- Add a short VHS recording below the documentation home-page logo. Show agent
  creation with `openai/gpt-6.1-sol`, a personality edit of `instructions.md`,
  and a live Knight Rider-themed conversation through `bonnie dev`.
  Keep the tape and recording script for updates.
- Add a Tome documentation site in `www` with getting-started guides, channel
  setup, operating procedures, and CLI and Go API references. Use the BONNIE
  artwork's cyan, pink, and navy colors. Validate and publish the static site
  through GitHub Pages, with custom-domain setup for `go-bonnie.dev`.

### Changed

- Exclude the failing web browser tests from CI. Keep them available for local
  runs and continue to run all other tests with the race detector.
- Restyle the web UI as a flat, matte terminal: monospaced text, square
  corners, and no shadows or gradients. Add the BONNIE logo to the header,
  favicon, and new-chat screen. Add tabbed view navigation, colored run-state
  tags, a composer that grows with the draft, and a transcript that follows new
  messages. Clear and reset show as destructive actions. The palette does not
  change.

### Fixed

- Resolve the journal-local Microsandbox runtime during sandbox prune, without
  downloading a runtime. Require confirmed absence after Microsandbox deletion
  and reject ambiguous missing-sandbox errors. Failed cleanup remains retryable.
- Add `bonnie sandbox prune --recheck` to retry terminal-run cleanup despite an
  existing `workspace_deleted` record. Dry-run now respects cleanup records and
  reports the same eligibility as deletion. Keep the stored record name unchanged.

### Known limits

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without it, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel. Do not run
  BONNIE as a user in the `docker` group: access to `/var/run/docker.sock` permits
  a full host escape. Docker uses namespaces, not a separate kernel. Use
  microsandbox for hostile code; it is verified on Linux with KVM.
- **Sandbox egress is open** until a policy is set. Landlock refuses a policy
  it cannot enforce. Microsandbox policy is fixed at creation; a different
  policy on reattachment returns `ErrPolicyMismatch`. Local provides no isolation.
  Automatic runtime installation needs network access when the runtime is absent;
  it does not upgrade existing installations or remove the Linux/KVM requirement.
- **A halt stops the turn, not the step.** A sibling tool call in the same step
  as `request_approval` still runs. Approval gates the next step. Omitting built-in
  human-input tools does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Sandbox tools cannot open the
  host paths named by activation. Put required text in the skill body and files
  in `context/`.
- **HTTP authentication is opt-in.** Configure `WithHTTPAuthenticator` or
  authenticate in front of BONNIE. Health remains public; `operation_id` is
  refused without verified ownership. Web CSRF checks do not replace caller
  authentication. Chat webhooks verify the platform, not the person, and require
  verification credentials.
- **Run ownership is per host.** Use one process and one submission scheduler
  per journal. SQLite protects transactions, not turn coordination or external
  execution. Do not mix direct `Start` with scheduler delivery to the same run.
  Network filesystems are unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Durable events replay after restart;
  live-only deltas do not. Web SSE shows durable records, not token deltas.
- **Cleanup is opt-in and deletes files, not history.** CLI `serve` does not
  sweep sandboxes. Waiting runs are kept. Publish output before completion;
  later turns on cleaned-up runs start without earlier files. Locks are local
  to one Runner and deletion callbacks must be safe to repeat. Shared directories
  and custom agent factories cannot use automatic cleanup.
- **Shared directories do not coordinate separate processes.** Only Landlock
  and Local support them. One provider rejects overlapping opens; use one server.
  Do not combine them with `WithContextFiles`. Pruning keeps shared directories.
- **Tool recovery is not exactly once.** No tool is replay-safe by default.
  Both saved and current policies must permit replay. Replay calls implementations
  directly, without interactive Kit approval hooks; tools must enforce their own
  authorization and external idempotency. Unknown actions with the same tool and
  arguments are blocked until verified, but different arguments can evade that
  block. An outcome saved before its step retains only the hook's text projection,
  not media. Custom factories need their own recovery.
- **Submission deduplication covers admission, not external effects.** Human
  waits park queued inputs. Failed work is not retried automatically. Recovery
  resumes recorded submissions, not older synchronous runs. Steering supports
  text only. Atomic delivery markers and child creation need `runtime.StepJournal`.
  Background children do not keep parents busy; cancellation cannot undo effects.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can repeat. Keep
  policy and limits stable after restart. Usage can be undercounted, unsaved
  initial attachments are lost, and accepted response events can repeat. Checks
  skip suspension and model failure. Drafts can appear before acceptance. Managed
  setup and completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, arguments, results, and reasoning. Logging is synchronous
  and can delay runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** The static agent needs
  neither Go nor BONNIE installed, but its sandbox can need a separate runtime.
  Scoped command operations own their resources; do not retain them after return.
- **Cancellation is cooperative, not rollback or forced isolation.** Models,
  tools, and callbacks must observe context cancellation. Local and Landlock stop
  a process group; a child that creates a new session can escape it. Completed
  effects remain. Route controls to the execution owner. Legacy text answers
  cannot identify the question shown to a delayed client.
- **Chat retry is a new turn.** `/retry` can repeat effects; `/new` keeps the old
  run. Stop an active turn first. Interrupted synchronous HTTP operations still
  need explicit recovery; `address` and `operation_id` cannot be combined.
- **NATS credentials and routes need protection.** Use TLS, broker permissions,
  and one authentication method. Payloads do not verify identity. JWT and other
  connection options need a caller-supplied authenticated connection.
- **Core NATS can lose tasks and results.** Offline subscribers, overflow, and
  process failure can lose delivery. Interrupted tasks and result publication are
  not retried automatically. Ordinary subscribers each receive a copy.
- **JetStream delivery is at least once.** Another agent can repeat execution;
  interrupted tasks start fresh attempts. Broker deduplication is bounded. Each
  agent needs a unique stable identity, journal, and sandbox data with one owner.
  Waiting runs need their original agent. There is no global attempt lookup.
  Consumer changes can replay retained messages; shared consumers divide work.
- **Targeted tasks have no fallback.** Enable them on both client and agent.
  Retention limits bound offline storage. Existing streams and permissions need
  the agent subjects. Task IDs deduplicate per route, not across routes.
- **A publish receipt confirms storage, not execution.** Provision streams or
  permit creation; existing resources are not changed. Result handlers must
  filter task IDs and respect cancellation. Invalid messages need correction.
- **Statuses can repeat and expire.** Deduplicate `event_id` and order by `seq`.
  Statuses and results have no cross-stream ordering. Queries and cancellation
  use request/reply, not durable commands. Timeouts do not prove failure;
  `CancelRequested` is not a final state. Custom reply inbox prefixes are unsupported.
- **Schedules have one journal owner.** A file lock refuses another scheduler.
  Definitions are code; change `Revision` when instructions or callback behaviour
  change. Waiting work blocks default overlap. Latest catch-up needs prior cron
  history and does not replay every missed occurrence.
- **Schedule delivery and callbacks can repeat.** Posts, thread creation, and
  multipart delivery have duplicate windows. Delivery retries saved results.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported,
  not scheduled files or NATS. Execution has 16 active occurrence executions.
  Preparation and `Definition.Run` are trusted host code and must be safe to
  repeat; unsaved callback results repeat with the same fire ID. Manual and HTTP
  triggers need a separate trigger authorizer. Background work grants no approval.
- **Browser validation is incomplete.** CI excludes `TestBrowserLiveState` and
  `TestBrowserEndToEnd` because they fail there. Browser tests require Chromium
  and Node WebSocket support and otherwise skip. CI green does not prove these
  flows, other browser engines, or a production authentication deployment.

## [0.18.0] — 2026-10-08

**Automatic microsandbox installation and removal of deprecated workspace APIs.**
This is a MINOR release: it adds public runtime-installation APIs and removes
public workspace APIs. Move seed files to `context/`, use the replacement names
from v0.17.0, and regenerate agent registration before upgrading.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process restores the journalled
  conversation, including typed tool calls, image results, and completion state.
  SQLite commits each tool-calling step atomically. An external effect before
  its step commits can repeat after a crash; execution is not exactly once.
  Completion callbacks can also run again after interruption.
- **A run parks indefinitely.** A waiting run needs no live agent process or
  running sandbox compute. Resume supplies the answer after a restart. Keep its
  journal and sandbox data. Cleanup skips waiting runs. A waiting JetStream run
  needs its original agent and stored state.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs, conversation snapshots, and an NDJSON event stream. The optional NATS
  transport uses the same run executor.

### Added

- Install the tracked microsandbox CLI release at startup when the selected
  backend has no `msb` in `PATH` or the journal directory. Verify pinned
  SHA-256 hashes and install the runtime library with the binary. Existing
  installations stay unchanged. `WithSandboxDownload(false)` disables downloads.
  Export `sandbox.MicrosandboxVersion` (v0.7.7) and
  `MicrosandboxProvider.EnsureInstalled` for startup installation.

### Changed

- Generated registration uses `Tree.ContextFiles`. Both examples pin v0.17.0;
  they will move to v0.18.0 after publication.

### Fixed

- Update the Nix microsandbox package from v0.6.18 to v0.7.7, matching the
  startup installer. The older development-shell binary could not open a runtime
  database migrated by a newer installation. Add a test that checks both pins.

### Removed

- Remove the deprecated workspace APIs: `DefaultWorkspace`, `WithWorkspace`,
  `Tree.Workspace`, `WithPersistentWorkspace`, `WorkspaceCleanupPolicy`,
  `WithRunWorkspaceCleanup`, `runtime.Runner.CleanupWorkspaces`,
  `runtime.RecordWorkspaceDeleted`, `sandbox.Workspace`,
  `sandbox.ErrOutsideWorkspace`, `sandbox.WithLocalSharedWorkspace`, and
  the Local and Landlock providers' `UseSharedWorkspace` methods.
  Use the context-file, shared-directory, and sandbox-cleanup names added in
  v0.17.0. This is a breaking source change.
- Remove the authored `workspace/` fallback from the runtime, generator, and
  development watcher. Move seed files to `context/` and regenerate agent wiring.
  Generated code now uses `Tree.ContextFiles`. Storage paths `/workspace` and
  `.bonnie/workspaces`, and stored journal record values, stay unchanged.

### Known limits

These limits apply to this release. Automatic runtime installation does not
remove the Linux/KVM requirement or upgrade existing installations. Installation
needs network access when the runtime is absent; disable downloads for an
offline deployment and supply the runtime yourself.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access permits a full host
  escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it. Local provides no host
  filesystem or network isolation.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call. `WithoutHumanInput` omits
  built-in human-input tools; it does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `context/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Cleanup is opt-in and deletes files, not history.** Compiled agents can use
  retention-based cleanup; CLI `serve` does not sweep workspaces. Waiting runs
  are kept. A later turn on a cleaned-up run starts without its earlier files;
  publish output before completion. Cleanup locks are local to one Runner.
  Deletion callbacks must be safe to repeat after a crash. Shared directories
  and custom agent factories cannot use automatic cleanup.
- **A shared directory shares files across runs.** Only Landlock and Local
  support it. Overlapping opens are rejected through one provider, but separate
  processes and provider instances are not coordinated. Use one server.
  Do not combine it with `WithContextFiles`. Pruning preserves the shared directory.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can run again.
  Keep the same policy and limit after restart. Usage can be undercounted after
  interruption; unsaved initial attachments cannot be restored, and accepted
  response events can repeat. Checks skip suspension and model failure. Live
  events and snapshots can show a draft before acceptance. Managed setup and
  completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, tool arguments, results, and reasoning. Logging is
  synchronous, so a slow writer delays runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **Chat retry is a new turn, not a rollback.** `/retry` can repeat external
  effects. `/new` keeps the old run on the server. Stop an active turn before
  either command.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.
- **NATS credentials need protection.** Use TLS to protect tokens and passwords
  in transit. Keep credentials out of source code, logs, and the sandbox
  environment. Use one authentication method, including environment fallbacks.
  JWT credentials and other connection options need a caller-supplied
  authenticated `Config.Conn`.
- **Core NATS can lose tasks and results.** Offline subscribers, buffer overflow,
  and process failure can lose delivery. There is no automatic retry of
  interrupted tasks or result publication. Use one owner per task namespace;
  ordinary subscribers each receive a copy and can repeat the work.
- **NATS payloads do not verify identity.** Connection authentication does not
  replace broker permissions. Restrict publishers, subscribers, agent routes,
  reply inboxes, and stream administration. Answer route validation does not
  authenticate an agent.
- **JetStream delivery is at least once, not exactly once.** Redelivery to
  another agent can execute a task again. Interrupted tasks start fresh
  attempts. Broker deduplication has a bounded window. Make external effects
  and result handlers safe to repeat, and track task, attempt, and run IDs.
- **JetStream agents do not share run state.** Each needs a unique, stable
  AgentID and its own journal and sandbox data, with one live owner. A waiting
  run needs its original agent to answer. There is no global attempt lookup.
  Changing consumer names can replay retained tasks, results, or statuses.
  Shared consumers divide work; separate consumers are required for applications
  that each need all outcomes or statuses.
- **Targeted tasks have no fallback.** Enable `TargetedTasks` on both client and
  agent. Offline tasks remain only within stream retention limits. Add
  `<task-subject>.agent.*` to existing input streams and permit the routes in
  broker permissions. Task IDs are deduplicated per route: the same ID sent to
  shared work or another agent is a separate submission and can execute again.
- **A publish receipt confirms broker storage, not execution.** Provision the
  required streams, or explicitly permit their creation. Root configuration
  needs JetStream and stream administration permissions for creation. Existing
  streams and consumers are not changed. The result handler must select its
  task IDs and respect cancellation. Invalid messages need operator correction.
- **Status delivery can repeat and retention can remove old events.** Discard
  duplicate `event_id` values and order each run by `seq`. Acceptance confirms
  a saved attempt mapping, not execution. Statuses and results use independent
  streams; do not assume ordering between them.
- **Status queries and cancellation are not durable queued commands.** They
  use agent-routed request/reply. A timeout does not prove task failure.
  A saved running state with `Active: false` means interruption, not execution.
  `CancelRequested` confirms only the request; the final state arrives separately.
  Parked turns can be cancelled; finished runs are harmless no-ops. Cancellation
  does not undo external effects. Replies require `_INBOX.*`; custom inbox prefixes are not
  supported.
- **Schedules have one journal owner.** A file lock refuses a second scheduler.
  Definitions are code, not agent-created jobs. Change `Revision` when instructions
  change; code changes without a revision change cannot be detected. Waiting work
  blocks new occurrences under the default overlap policy. Latest catch-up needs
  prior cron history and does not replay every missed occurrence.
- **Schedule delivery is at least once.** A crash after a platform post but before
  saving its receipt can repeat the post. Thread creation and multipart delivery
  also have duplicate windows. Delivery retries use saved results with backoff.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported;
  scheduled files and NATS destinations are not. Execution is limited to 16 active
  occurrence executions; excess accepted work stays in the journal.
- **Schedule callbacks are trusted host code.** Preparation can repeat before its
  output is saved. Callbacks must be safe to repeat and observe context cancellation.
  Manual and external HTTP triggers need a configured trigger authorizer, separate
  from the normal HTTP authenticator. Background runs do not grant automatic approval.
- **Cancellation is cooperative and turn-scoped, not a rollback or forced kill.**
  Models, tools, and callbacks must observe their context. Completed effects remain.
  Route HTTP controls to the execution owner; a shared SQLite journal does not
  coordinate cancellation across processes. Legacy text answers cannot identify
  which question a user saw; use turn-scoped responses for delayed clients.

## [0.17.0] — 2026-10-07

**Clear context-file names with v0.16.0 compatibility.**
This is a MINOR release because it adds public context-file, shared-directory,
and sandbox-cleanup API names. The old public names remain supported and
deprecated; they are not removed in this release.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process can restore the full
  journalled conversation, including typed tool calls, image results, and
  completion state. SQLite commits a tool-calling step as one transaction.
  Restore does not repeat an external effect recorded in a completed step.
  An effect before its step commits can repeat after a crash; execution is not
  exactly once. Completion callbacks can also run again after interruption.
- **A run parks indefinitely.** A waiting run needs no live agent process or
  running sandbox compute. Resume supplies the answer, also after a restart.
  Keep its journal and sandbox data. Automatic cleanup skips waiting runs.
  A waiting JetStream run needs its original agent and stored state.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs, conversation snapshots, and an NDJSON event stream. The optional NATS
  transport uses the same run executor.

### Added

- Add the clearer public names for context files, shared directories, and sandbox
  cleanup described below, including `runtime.Runner.CleanupSandboxes`.

### Changed

- Prefer authored `context/` files over the legacy `workspace/` layout; they are
  copied into each run and are not prompt text. Rename `WithWorkspace` to
  `WithContextFiles`, `DefaultWorkspace` to `DefaultContextFiles`, and
  `Tree.Workspace` to `Tree.ContextFiles`. Rename `sandbox.Workspace` and
  `sandbox.ErrOutsideWorkspace` to `sandbox.WorkDir` and
  `sandbox.ErrOutsideWorkDir`. Rename shared-directory APIs to
  `WithSharedDirectory`, `UseSharedDirectory`, and
  `WithLocalSharedDirectory`. Rename workspace cleanup APIs and records to
  `SandboxCleanupPolicy`, `WithRunSandboxCleanup`, and `RecordSandboxDeleted`.
  Keep all old public names as deprecated aliases or wrappers. Existing
  `workspace/` trees remain supported when `context/` is absent. A nonempty
  `Tree.ContextFiles` takes precedence over `Tree.Workspace`. Generated wiring
  uses `Tree.Workspace` so examples still build against v0.16.0.
  `/workspace` and `.bonnie/workspaces` remain storage paths.

- Record the confirmed v0.16.0 release and pin both examples to v0.16.0.
  The examples will move to v0.17.0 after publication.

### Fixed

- Show the checked sandbox provider in the startup message. A provider selected
  from `WithSandboxes` or with `--sandbox` no longer appears as the default
  Landlock backend.

### Known limits

These limits were checked against the current `README.md` and public API
comments. Schedules and cancellation do not make external effects exactly once.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access permits a full host
  escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it. Local provides no host
  filesystem or network isolation.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call. `WithoutHumanInput` omits
  built-in human-input tools; it does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `context/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Cleanup is opt-in and deletes files, not history.** Compiled agents can use
  retention-based cleanup; CLI `serve` does not sweep workspaces. Waiting runs
  are kept. A later turn on a cleaned-up run starts without its earlier files;
  publish output before completion. Cleanup locks are local to one Runner.
  Deletion callbacks must be safe to repeat after a crash. Shared directories
  and custom agent factories cannot use automatic cleanup.
- **A shared directory shares files across runs.** Only Landlock and Local
  support it. Overlapping opens are rejected through one provider, but separate
  processes and provider instances are not coordinated. Use one server.
  Do not combine it with `WithContextFiles`. Pruning preserves the shared directory.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can run again.
  Keep the same policy and limit after restart. Usage can be undercounted after
  interruption; unsaved initial attachments cannot be restored, and accepted
  response events can repeat. Checks skip suspension and model failure. Live
  events and snapshots can show a draft before acceptance. Managed setup and
  completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, tool arguments, results, and reasoning. Logging is
  synchronous, so a slow writer delays runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **Chat retry is a new turn, not a rollback.** `/retry` can repeat external
  effects. `/new` keeps the old run on the server. Stop an active turn before
  either command.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.
- **NATS credentials need protection.** Use TLS to protect tokens and passwords
  in transit. Keep credentials out of source code, logs, and the sandbox
  environment. Use one authentication method, including environment fallbacks.
  JWT credentials and other connection options need a caller-supplied
  authenticated `Config.Conn`.
- **Core NATS can lose tasks and results.** Offline subscribers, buffer overflow,
  and process failure can lose delivery. There is no automatic retry of
  interrupted tasks or result publication. Use one owner per task namespace;
  ordinary subscribers each receive a copy and can repeat the work.
- **NATS payloads do not verify identity.** Connection authentication does not
  replace broker permissions. Restrict publishers, subscribers, agent routes,
  reply inboxes, and stream administration. Answer route validation does not
  authenticate an agent.
- **JetStream delivery is at least once, not exactly once.** Redelivery to
  another agent can execute a task again. Interrupted tasks start fresh
  attempts. Broker deduplication has a bounded window. Make external effects
  and result handlers safe to repeat, and track task, attempt, and run IDs.
- **JetStream agents do not share run state.** Each needs a unique, stable
  AgentID and its own journal and sandbox data, with one live owner. A waiting
  run needs its original agent to answer. There is no global attempt lookup.
  Changing consumer names can replay retained tasks, results, or statuses.
  Shared consumers divide work; separate consumers are required for applications
  that each need all outcomes or statuses.
- **Targeted tasks have no fallback.** Enable `TargetedTasks` on both client and
  agent. Offline tasks remain only within stream retention limits. Add
  `<task-subject>.agent.*` to existing input streams and permit the routes in
  broker permissions. Task IDs are deduplicated per route: the same ID sent to
  shared work or another agent is a separate submission and can execute again.
- **A publish receipt confirms broker storage, not execution.** Provision the
  required streams, or explicitly permit their creation. Root configuration
  needs JetStream and stream administration permissions for creation. Existing
  streams and consumers are not changed. The result handler must select its
  task IDs and respect cancellation. Invalid messages need operator correction.
- **Status delivery can repeat and retention can remove old events.** Discard
  duplicate `event_id` values and order each run by `seq`. Acceptance confirms
  a saved attempt mapping, not execution. Statuses and results use independent
  streams; do not assume ordering between them.
- **Status queries and cancellation are not durable queued commands.** They
  use agent-routed request/reply. A timeout does not prove task failure.
  A saved running state with `Active: false` means interruption, not execution.
  `CancelRequested` confirms only the request; the final state arrives separately.
  Parked turns can be cancelled; finished runs are harmless no-ops. Cancellation
  does not undo external effects. Replies require `_INBOX.*`; custom inbox prefixes are not
  supported.
- **Schedules have one journal owner.** A file lock refuses a second scheduler.
  Definitions are code, not agent-created jobs. Change `Revision` when instructions
  change; code changes without a revision change cannot be detected. Waiting work
  blocks new occurrences under the default overlap policy. Latest catch-up needs
  prior cron history and does not replay every missed occurrence.
- **Schedule delivery is at least once.** A crash after a platform post but before
  saving its receipt can repeat the post. Thread creation and multipart delivery
  also have duplicate windows. Delivery retries use saved results with backoff.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported;
  scheduled files and NATS destinations are not. Execution is limited to 16 active
  occurrence executions; excess accepted work stays in the journal.
- **Schedule callbacks are trusted host code.** Preparation can repeat before its
  output is saved. Callbacks must be safe to repeat and observe context cancellation.
  Manual and external HTTP triggers need a configured trigger authorizer, separate
  from the normal HTTP authenticator. Background runs do not grant automatic approval.
- **Cancellation is cooperative and turn-scoped, not a rollback or forced kill.**
  Models, tools, and callbacks must observe their context. Completed effects remain.
  Route HTTP controls to the execution owner; a shared SQLite journal does not
  coordinate cancellation across processes. Legacy text answers cannot identify
  which question a user saw; use turn-scoped responses for delayed clients.

## [0.16.0] — 2026-10-07

**Durable schedules and turn-scoped cancellation.**
This is a MINOR release because it adds public scheduling and cancellation APIs
and changes the SessionRef interface and HTTP cancellation responses.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process can restore the full
  journalled conversation, including typed tool calls, image results, and
  completion state. SQLite commits a tool-calling step as one transaction.
  Restore does not repeat an external effect recorded in a completed step.
  An effect before its step commits can repeat after a crash; execution is not
  exactly once. Completion callbacks can also run again after interruption.
- **A run parks indefinitely.** A waiting run needs no live agent process or
  running sandbox compute. Resume supplies the answer, also after a restart.
  Keep its journal and sandbox data. Automatic cleanup skips waiting runs.
  A waiting JetStream run needs its original agent and stored state.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs, conversation snapshots, and an NDJSON event stream. The optional NATS
  transport uses the same run executor.

### Added

- Add the `schedule` package and `bonnie.WithSchedule`, `WithScheduleClock`,
  and `WithScheduleTriggerAuthorizer`. Define five-field cron schedules in code
  with time zones, durable occurrences, revisions, overlap and catch-up policies.
  Run background turns through the normal agent factory, including human approval.
- Add schedule list, history, and authorized trigger routes under
  `/bonnie/v1/schedules`, plus `bonnie schedules list`, `show`, `history`, and
  `trigger`. Keep the clock off in `bonnie dev` unless `--schedule-clock` is set.
- Add `channel.TrackedReceiver` and `DispatchReceipt`. Slack, Telegram, Discord,
  and GitHub save dispatch bindings and retry failed delivery from saved results,
  without a fresh model turn. Add `runtime.Trigger` and `Session.CurrentTrigger`
  to keep schedule provenance separate from identity and conversation origin.
- Add `runtime.Runner.RequestCancel`, `CancelResult`, HTTP client `RequestCancel`,
  and NATS client `CancelTurn`. Save cancellation before acknowledgement and
  recover it after process death. Cancel active or parked turns and withdraw
  pending human input. Optional turn IDs protect later turns from delayed controls.
- Expose turn identity in run responses, snapshots, suspension requests, scoped
  answers, and events. Add durable `run_turn` and `run_cancel_requested` events.
- Add native Telegram and Discord cancellation controls and a signed Slack command
  route. Support cancellation while waiting in terminal chat and dev. Keep GitHub
  admission rules and all platform verification rules in force. See
  [`docs/CANCELLATION.md`](docs/CANCELLATION.md) and
  [`docs/SCHEDULES.md`](docs/SCHEDULES.md).

### Changed

- **Breaking:** `channel.SessionRef` adds `RequestCancel`; custom implementations
  must add this method.
- **Breaking:** HTTP cancellation returns 202 for a saved request and 200 for idle
  or stale targets, instead of 204/409. An unknown run is a no-op, not a new run.
  Chat acknowledges “Cancellation requested.”; a cancelled state confirms the
  outcome separately. NATS cancellation can also withdraw a parked turn.
- Document compiled-agent sandbox selection and styled help. `WithSandboxes`,
  Cobra and Fang support were already released in v0.15.0; they are not new APIs
  in this release.
- Record the confirmed v0.15.0 release and pin both examples to v0.15.0.
  The examples will move to v0.16.0 after this tag is published.

### Fixed

- Close the schedule HTTP test client's idle connections before server shutdown.
  A newly idle keep-alive connection can delay Go HTTP shutdown for five seconds,
  which previously raced the test's five-second deadline. Clean up the restarted
  server context even if an assertion fails.

### Known limits

These limits were checked against the current `README.md` and public API
comments. Schedules and cancellation do not make external effects exactly once.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access permits a full host
  escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it. Local provides no host
  filesystem or network isolation.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call. `WithoutHumanInput` omits
  built-in human-input tools; it does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `workspace/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Cleanup is opt-in and deletes files, not history.** Compiled agents can use
  retention-based cleanup; CLI `serve` does not sweep workspaces. Waiting runs
  are kept. A later turn on a cleaned-up run starts without its earlier files;
  publish output before completion. Cleanup locks are local to one Runner.
  Deletion callbacks must be safe to repeat after a crash. Shared workspaces
  and custom agent factories cannot use automatic cleanup.
- **A persistent workspace shares files across runs.** Only Landlock and Local
  support it. Overlapping opens are rejected through one provider, but separate
  processes and provider instances are not coordinated. Use one server.
  Do not combine it with `WithWorkspace`. Pruning preserves the shared directory.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can run again.
  Keep the same policy and limit after restart. Usage can be undercounted after
  interruption; unsaved initial attachments cannot be restored, and accepted
  response events can repeat. Checks skip suspension and model failure. Live
  events and snapshots can show a draft before acceptance. Managed setup and
  completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, tool arguments, results, and reasoning. Logging is
  synchronous, so a slow writer delays runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **Chat retry is a new turn, not a rollback.** `/retry` can repeat external
  effects. `/new` keeps the old run on the server. Stop an active turn before
  either command.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.
- **NATS credentials need protection.** Use TLS to protect tokens and passwords
  in transit. Keep credentials out of source code, logs, and the sandbox
  environment. Use one authentication method, including environment fallbacks.
  JWT credentials and other connection options need a caller-supplied
  authenticated `Config.Conn`.
- **Core NATS can lose tasks and results.** Offline subscribers, buffer overflow,
  and process failure can lose delivery. There is no automatic retry of
  interrupted tasks or result publication. Use one owner per task namespace;
  ordinary subscribers each receive a copy and can repeat the work.
- **NATS payloads do not verify identity.** Connection authentication does not
  replace broker permissions. Restrict publishers, subscribers, agent routes,
  reply inboxes, and stream administration. Answer route validation does not
  authenticate an agent.
- **JetStream delivery is at least once, not exactly once.** Redelivery to
  another agent can execute a task again. Interrupted tasks start fresh
  attempts. Broker deduplication has a bounded window. Make external effects
  and result handlers safe to repeat, and track task, attempt, and run IDs.
- **JetStream agents do not share run state.** Each needs a unique, stable
  AgentID and its own journal and sandbox data, with one live owner. A waiting
  run needs its original agent to answer. There is no global attempt lookup.
  Changing consumer names can replay retained tasks, results, or statuses.
  Shared consumers divide work; separate consumers are required for applications
  that each need all outcomes or statuses.
- **Targeted tasks have no fallback.** Enable `TargetedTasks` on both client and
  agent. Offline tasks remain only within stream retention limits. Add
  `<task-subject>.agent.*` to existing input streams and permit the routes in
  broker permissions. Task IDs are deduplicated per route: the same ID sent to
  shared work or another agent is a separate submission and can execute again.
- **A publish receipt confirms broker storage, not execution.** Provision the
  required streams, or explicitly permit their creation. Root configuration
  needs JetStream and stream administration permissions for creation. Existing
  streams and consumers are not changed. The result handler must select its
  task IDs and respect cancellation. Invalid messages need operator correction.
- **Status delivery can repeat and retention can remove old events.** Discard
  duplicate `event_id` values and order each run by `seq`. Acceptance confirms
  a saved attempt mapping, not execution. Statuses and results use independent
  streams; do not assume ordering between them.
- **Status queries and cancellation are not durable queued commands.** They
  use agent-routed request/reply. A timeout does not prove task failure.
  A saved running state with `Active: false` means interruption, not execution.
  `CancelRequested` confirms only the request; the final state arrives separately.
  Parked turns can be cancelled; finished runs are harmless no-ops. Cancellation
  does not undo external effects. Replies require `_INBOX.*`; custom inbox prefixes are not
  supported.
- **Schedules have one journal owner.** A file lock refuses a second scheduler.
  Definitions are code, not agent-created jobs. Change `Revision` when instructions
  change; code changes without a revision change cannot be detected. Waiting work
  blocks new occurrences under the default overlap policy. Latest catch-up needs
  prior cron history and does not replay every missed occurrence.
- **Schedule delivery is at least once.** A crash after a platform post but before
  saving its receipt can repeat the post. Thread creation and multipart delivery
  also have duplicate windows. Delivery retries use saved results with backoff.
  Only mounted tracked Slack, Telegram, Discord, and GitHub receivers are supported;
  scheduled files and NATS destinations are not. Execution is limited to 16 active
  occurrence executions; excess accepted work stays in the journal.
- **Schedule callbacks are trusted host code.** Preparation can repeat before its
  output is saved. Callbacks must be safe to repeat and observe context cancellation.
  Manual and external HTTP triggers need a configured trigger authorizer, separate
  from the normal HTTP authenticator. Background runs do not grant automatic approval.
- **Cancellation is cooperative and turn-scoped, not a rollback or forced kill.**
  Models, tools, and callbacks must observe their context. Completed effects remain.
  Route HTTP controls to the execution owner; a shared SQLite journal does not
  coordinate cancellation across processes. Legacy text answers cannot identify
  which question a user saw; use turn-scoped responses for delayed clients.

## [0.15.0] — 2026-10-07

**Targeted NATS tasks, responsive chat, and the sandbox shell tool.**
This is a MINOR release because it adds public NATS APIs and chat features,
and breaks the model-facing sandbox tool name.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process can restore the full
  journalled conversation, including typed tool calls, image results, and
  completion state. SQLite commits a tool-calling step as one transaction.
  Restore does not repeat an external effect recorded in a completed step.
  An effect before its step commits can repeat after a crash; execution is not
  exactly once. Completion callbacks can also run again after interruption.
- **A run parks indefinitely.** A waiting run needs no live agent process or
  running sandbox compute. Resume supplies the answer, also after a restart.
  Keep its journal and sandbox data. Automatic cleanup skips waiting runs.
  A waiting JetStream run needs its original agent and stored state.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs, conversation snapshots, and an NDJSON event stream. The optional NATS
  transport uses the same run executor.

### Added

- Use Cobra and Fang in compiled agents for styled help and startup errors.
  Keep host-registered Go flags and single-dash long flags working. Sandbox
  help lists permitted providers and the default. `Agent.Run` stays unchanged.
- Add `bonnie.WithSandboxes` to declare permitted sandbox providers. Compiled
  agents accept `--sandbox` to select one without losing its configured options.
  The first provider is the default. Reject invalid lists and unknown names;
  never fall back when the selected backend is unavailable.
- Add opt-in NATS targeted task delivery with channel and client configuration
  `TargetedTasks`, `client/nats.Client.SubmitTo`, and
  `channel/nats.ValidateTargetedSubjects`. Agents read shared tasks and their
  own durable task route. Reject overlapping protocol routes. Offline targets
  retain tasks within stream limits, without fallback.
- Use the full terminal width in chat, with resize support and an
  alternate-screen Bubbles viewport. Keep the input fixed while the transcript
  scrolls. Support Page Up/Down, the mouse wheel, and Ctrl+Home/End. Follow new
  output only when the reader is at the bottom.
- Add local chat commands `/help`, `/new`, `/retry`, `/cancel`, `/exit`, and
  `/quit`. A new conversation keeps the old run on the server. Retry sends the
  last user text as a new turn; it does not undo tool effects.

### Changed

- **Breaking:** Rename the sandbox `bash` tool to `shell`. Update prompts and
  scripted tool calls to use the new name. Prefer Bash inside the sandbox, with `sh` as a
  fallback when Bash is absent. Keep lazy startup and report the selected shell
  in each result. Never retry a failed command under another shell.
- Require an explicit, stable `AgentID` in JetStream channel configuration.
  Existing input streams must include `<task-subject>.agent.*` before targeted
  delivery is enabled; BONNIE does not change existing streams.
- Record the confirmed v0.14.0 release and pin both examples to v0.14.0.
  The examples will move to v0.15.0 after this tag is published.

### Fixed

- Bound NATS journal cache keys to 200 bytes. Hash oversized input, run,
  status, and answer keys, including the answer message ID. Keep existing
  short keys unchanged. Long stream and consumer names no longer block result
  storage, publication, and task acknowledgement after a run finishes.
- Give local chat command help its own heading.

### Known limits

These limits were checked against the current `README.md` and public API
comments. New task routes do not make external effects exactly once.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access permits a full host
  escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it. Local provides no host
  filesystem or network isolation.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call. `WithoutHumanInput` omits
  built-in human-input tools; it does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `workspace/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Cleanup is opt-in and deletes files, not history.** Compiled agents can use
  retention-based cleanup; CLI `serve` does not sweep workspaces. Waiting runs
  are kept. A later turn on a cleaned-up run starts without its earlier files;
  publish output before completion. Cleanup locks are local to one Runner.
  Deletion callbacks must be safe to repeat after a crash. Shared workspaces
  and custom agent factories cannot use automatic cleanup.
- **A persistent workspace shares files across runs.** Only Landlock and Local
  support it. Overlapping opens are rejected through one provider, but separate
  processes and provider instances are not coordinated. Use one server.
  Do not combine it with `WithWorkspace`. Pruning preserves the shared directory.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can run again.
  Keep the same policy and limit after restart. Usage can be undercounted after
  interruption; unsaved initial attachments cannot be restored, and accepted
  response events can repeat. Checks skip suspension and model failure. Live
  events and snapshots can show a draft before acceptance. Managed setup and
  completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, tool arguments, results, and reasoning. Logging is
  synchronous, so a slow writer delays runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **Chat retry is a new turn, not a rollback.** `/retry` can repeat external
  effects. `/new` keeps the old run on the server. Stop an active turn before
  either command.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.
- **NATS credentials need protection.** Use TLS to protect tokens and passwords
  in transit. Keep credentials out of source code, logs, and the sandbox
  environment. Use one authentication method, including environment fallbacks.
  JWT credentials and other connection options need a caller-supplied
  authenticated `Config.Conn`.
- **Core NATS can lose tasks and results.** Offline subscribers, buffer overflow,
  and process failure can lose delivery. There is no automatic retry of
  interrupted tasks or result publication. Use one owner per task namespace;
  ordinary subscribers each receive a copy and can repeat the work.
- **NATS payloads do not verify identity.** Connection authentication does not
  replace broker permissions. Restrict publishers, subscribers, agent routes,
  reply inboxes, and stream administration. Answer route validation does not
  authenticate an agent.
- **JetStream delivery is at least once, not exactly once.** Redelivery to
  another agent can execute a task again. Interrupted tasks start fresh
  attempts. Broker deduplication has a bounded window. Make external effects
  and result handlers safe to repeat, and track task, attempt, and run IDs.
- **JetStream agents do not share run state.** Each needs a unique, stable
  AgentID and its own journal and sandbox data, with one live owner. A waiting
  run needs its original agent to answer. There is no global attempt lookup.
  Changing consumer names can replay retained tasks, results, or statuses.
  Shared consumers divide work; separate consumers are required for applications
  that each need all outcomes or statuses.
- **Targeted tasks have no fallback.** Enable `TargetedTasks` on both client and
  agent. Offline tasks remain only within stream retention limits. Add
  `<task-subject>.agent.*` to existing input streams and permit the routes in
  broker permissions. Task IDs are deduplicated per route: the same ID sent to
  shared work or another agent is a separate submission and can execute again.
- **A publish receipt confirms broker storage, not execution.** Provision the
  required streams, or explicitly permit their creation. Root configuration
  needs JetStream and stream administration permissions for creation. Existing
  streams and consumers are not changed. The result handler must select its
  task IDs and respect cancellation. Invalid messages need operator correction.
- **Status delivery can repeat and retention can remove old events.** Discard
  duplicate `event_id` values and order each run by `seq`. Acceptance confirms
  a saved attempt mapping, not execution. Statuses and results use independent
  streams; do not assume ordering between them.
- **Status queries and cancellation are not durable queued commands.** They
  use agent-routed request/reply. A timeout does not prove task failure.
  A saved running state with `Active: false` means interruption, not execution.
  `CancelRequested` confirms only the request; the final state arrives separately.
  Waiting and finished runs return not-active. Cancellation does not undo
  external effects. Replies require `_INBOX.*`; custom inbox prefixes are not
  supported.

## [0.14.0] — 2026-10-06

**Durable NATS statuses, agent controls, and root-subject defaults.**
This is a MINOR release because it adds public NATS channel and client APIs.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process can restore the full
  journalled conversation, including typed tool calls, image results, and
  completion state. SQLite commits a tool-calling step as one transaction.
  Restore does not repeat an external effect recorded in a completed step.
  An effect before its step commits can repeat after a crash; execution is not
  exactly once. Completion callbacks can also run again after interruption.
- **A run parks indefinitely.** A waiting run needs no live agent process or
  running sandbox compute. Resume supplies the answer, also after a restart.
  Keep its journal and sandbox data. Automatic cleanup skips waiting runs.
  A waiting JetStream run needs its original agent and stored state.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs, conversation snapshots, and an NDJSON event stream. The optional NATS
  transport uses the same run executor.

### Added

- Add `RootSubject` to NATS channel and client configuration. Derive task,
  result, event, answer, command, and query subjects, with explicit overrides.
  A channel root enables JetStream. With a root, `CreateStream` permits input,
  result, and status stream creation; existing resources are not changed.
  Add stream overrides, `channel/nats.Subjects`, `ResolveSubjects`,
  `DefaultInputStreamName`, `DefaultResultStreamName`, `DefaultEventStreamName`,
  and `EnsureStream`.
- Add journal-backed `task_accepted` and `run_state` events over JetStream,
  with stable event identities and restart recovery. Save publication cursors
  only after broker confirmation. Events contain correlation IDs, timestamps,
  states, and journal cursors, not internal agent activity or response text.
  Add `EventSubject`, `EventStream`, and client `EventConsumer` configuration,
  `client/nats.DefaultEventConsumerName`, and `Client.ConsumeEvents`.
- Add agent-routed status queries and active-turn cancellation through
  `QuerySubject` and `CommandSubject`. Expose channel `Target`, `StatusEvent`,
  `StatusRequest`, `CancelRequest`, and `Status`, with client aliases for
  `Target`, `StatusEvent`, and `Status`. Add `Client.Status` and `Client.Cancel`
  for exact attempts, including active state and waiting input requests.

### Changed

- Let `bonnie.WithNATS` accept root-derived subjects as well as explicit
  subjects. Existing explicit-subject configurations remain supported.
- Record the confirmed v0.13.0 release and pin both examples to v0.13.0.
  The examples will move to v0.14.0 after this tag is published.

### Known limits

These limits were checked against the current `README.md` and completion
API documentation. NATS statuses do not provide exactly-once external effects.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access permits a full host
  escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it. Local provides no host
  filesystem or network isolation.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call. `WithoutHumanInput` omits
  built-in human-input tools; it does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `workspace/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Cleanup is opt-in and deletes files, not history.** Compiled agents can use
  retention-based cleanup; CLI `serve` does not sweep workspaces. Waiting runs
  are kept. A later turn on a cleaned-up run starts without its earlier files;
  publish output before completion. Cleanup locks are local to one Runner.
  Deletion callbacks must be safe to repeat after a crash. Shared workspaces
  and custom agent factories cannot use automatic cleanup.
- **A persistent workspace shares files across runs.** Only Landlock and Local
  support it. Overlapping opens are rejected through one provider, but separate
  processes and provider instances are not coordinated. Use one server.
  Do not combine it with `WithWorkspace`. Pruning preserves the shared directory.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can run again.
  Keep the same policy and limit after restart. Usage can be undercounted after
  interruption; unsaved initial attachments cannot be restored, and accepted
  response events can repeat. Checks skip suspension and model failure. Live
  events and snapshots can show a draft before acceptance. Managed setup and
  completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, tool arguments, results, and reasoning. Logging is
  synchronous, so a slow writer delays runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.
- **NATS credentials need protection.** Use TLS to protect tokens and passwords
  in transit. Keep credentials out of source code, logs, and the sandbox
  environment. Use one authentication method, including environment fallbacks.
  JWT credentials and other connection options need a caller-supplied
  authenticated `Config.Conn`.
- **Core NATS can lose tasks and results.** Offline subscribers, buffer overflow,
  and process failure can lose delivery. There is no automatic retry of
  interrupted tasks or result publication. Use one owner per task namespace;
  ordinary subscribers each receive a copy and can repeat the work.
- **NATS payloads do not verify identity.** Connection authentication does not
  replace broker permissions. Restrict publishers, subscribers, agent routes,
  reply inboxes, and stream administration. Answer route validation does not
  authenticate an agent.
- **JetStream delivery is at least once, not exactly once.** Redelivery to
  another agent can execute a task again. Interrupted tasks start fresh
  attempts. Broker deduplication has a bounded window. Make external effects
  and result handlers safe to repeat, and track task, attempt, and run IDs.
- **JetStream agents do not share run state.** Each needs a unique, stable
  AgentID and its own journal and sandbox data, with one live owner. A waiting
  run needs its original agent to answer. There is no global attempt lookup.
  Changing consumer names can replay retained tasks, results, or statuses.
  Shared consumers divide work; separate consumers are required for applications
  that each need all outcomes or statuses.
- **A publish receipt confirms broker storage, not execution.** Provision the
  required streams, or explicitly permit their creation. Root configuration
  needs JetStream and stream administration permissions for creation. Existing
  streams and consumers are not changed. The result handler must select its
  task IDs and respect cancellation. Invalid messages need operator correction.
- **Status delivery can repeat and retention can remove old events.** Discard
  duplicate `event_id` values and order each run by `seq`. Acceptance confirms
  a saved attempt mapping, not execution. Statuses and results use independent
  streams; do not assume ordering between them.
- **Status queries and cancellation are not durable queued commands.** They
  use agent-routed request/reply. A timeout does not prove task failure.
  A saved running state with `Active: false` means interruption, not execution.
  `CancelRequested` confirms only the request; the final state arrives separately.
  Waiting and finished runs return not-active. Cancellation does not undo
  external effects. Replies require `_INBOX.*`; custom inbox prefixes are not
  supported.

## [0.13.0] — 2026-10-06

**Managed completion checks, image reads, workspace policies, and activity logs.**
This is a MINOR release because it adds public root, runtime, and sandbox APIs.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process can restore the full
  journalled conversation, including typed tool calls, image results, and
  completion state. SQLite commits a tool-calling step as one transaction.
  Restore does not repeat an external effect recorded in a completed step.
  An effect before its step commits can repeat after a crash; execution is not
  exactly once. Completion callbacks can also run again after interruption.
- **A run parks indefinitely.** A waiting run needs no live agent process or
  running sandbox compute. Resume supplies the answer, also after a restart.
  Keep its journal and sandbox data. Automatic cleanup skips waiting runs.
  A waiting JetStream run needs its original agent and stored state.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs, conversation snapshots, and an NDJSON event stream. The optional NATS
  transport uses the same run executor.

### Added

- Let sandbox `read_file` return PNG, JPEG, GIF, and WebP images to vision-capable
  models. Use Kit's image validation and automatic resize limits. Text reads and
  tool inputs stay unchanged. Image payloads survive journal replay.
- Add `WithKitSetup` and `WithCompletionHook` for managed setup and completion
  checks that share the agent's sandbox. Completion checks can request bounded
  additional model turns before the final outcome. Add root API tests and
  [completion API documentation](docs/completion.md), including recovery limits.
  Expose `RunScope`, `KitSetup`, `CompletionPolicy`, `CompletionHookFactory`,
  `CompletionCandidate`, `CompletionFeedback`, `CompletionHook`, and
  `ErrContinuationLimit`. Low-level hosts can use `runtime.CompletionAgent`,
  `runtime.WithCompletionHook`, `runtime.WithCompletionLimit`,
  `runtime.KitSetup`, `runtime.KitAgentWithSetup`, and `sandbox.AgentWithSetup`.
- Add `WithRunWorkspaceCleanup` for automatic retention-based cleanup in compiled
  agents. Keep shared persistent workspaces protected, preserve run history, and
  record deletion for restart recovery. Cleanup shares the runner's turn lock.
  Expose `WorkspaceCleanupPolicy`, `runtime.Runner.CleanupWorkspaces`,
  `runtime.RecordWorkspaceDeleted`, and `sandbox.RunCleanupValidator`.
- Add `WithPersistentWorkspace` for one shared development directory with
  Landlock or Local. Keep Landlock confinement by default, reject overlapping
  opens through one provider, and preserve shared files during run pruning.
  Isolated per-run workspaces remain the default. Low-level hosts can use
  `sandbox.WithLocalSharedWorkspace` and the Local and Landlock providers'
  `UseSharedWorkspace` methods.
- Add `WithoutHumanInput` to omit the built-in `ask_human` and
  `request_approval` tools. Both remain enabled by default. Sandbox permissions
  and caller-supplied tools do not change. Low-level hosts can use
  `sandbox.AgentWithoutHumanInput` or `runtime.KitAgentWithoutHumanInput`.
- Add opt-in activity logging for all channels through `WithActivityLogger`.
  `NewActivityLogger` uses `charmbracelet/log`, with stdout as the default
  output. Info logs report run states, tool calls, and responses; Debug logs
  include raw lifecycle payloads. Hosts can supply a `runtime.ActivityLogger`.

### Changed

- Make `github.com/charmbracelet/log` a direct dependency. The Kit minimum
  stays at v0.120.0.

### Fixed

- Correct the README's manual-only cleanup limit: compiled agents now support
  opt-in retention-based cleanup. CLI `serve` still does not sweep workspaces.
- Forward file prompts and Kit event subscriptions through the sandbox agent
  wrapper, including managed completion checks.
- Use the journal's workspace root for Local and Landlock CLI pruning. Share
  cleanup receipts with the automatic cleanup service.
- Keep sandbox tools available when `WithTools` adds caller-supplied tools.
  The extra tools now append to the sandbox tool set instead of replacing it.

### Known limits

These limits were checked against the current `README.md` and completion
API documentation. New options do not provide exactly-once external effects.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access permits a full host
  escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it. Local provides no host
  filesystem or network isolation.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call. `WithoutHumanInput` omits
  built-in human-input tools; it does not change permissions or custom tools.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `workspace/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Cleanup is opt-in and deletes files, not history.** Compiled agents can use
  retention-based cleanup; CLI `serve` does not sweep workspaces. Waiting runs
  are kept. A later turn on a cleaned-up run starts without its earlier files;
  publish output before completion. Cleanup locks are local to one Runner.
  Deletion callbacks must be safe to repeat after a crash. Shared workspaces
  and custom agent factories cannot use automatic cleanup.
- **A persistent workspace shares files across runs.** Only Landlock and Local
  support it. Overlapping opens are rejected through one provider, but separate
  processes and provider instances are not coordinated. Use one server.
  Do not combine it with `WithWorkspace`. Pruning preserves the shared directory.
- **Completion callbacks are trusted host code.** Use `RunScope.Exec` for sandbox
  commands. Closure state is not durable; interrupted checks can run again.
  Keep the same policy and limit after restart. Usage can be undercounted after
  interruption; unsaved initial attachments cannot be restored, and accepted
  response events can repeat. Checks skip suspension and model failure. Live
  events and snapshots can show a draft before acceptance. Managed setup and
  completion options cannot be combined with `WithAgentFactory`.
- **Activity logs can contain sensitive data.** Info includes final responses;
  Debug includes prompts, tool arguments, results, and reasoning. Logging is
  synchronous, so a slow writer delays runs. Replay does not log events again.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.
- **NATS credentials need protection.** Use TLS to protect tokens and passwords
  in transit. Keep credentials out of source code, logs, and the sandbox
  environment. Use one authentication method, including environment fallbacks.
  JWT credentials and other connection options need a caller-supplied
  authenticated `Config.Conn`.
- **Core NATS can lose tasks and results.** Offline subscribers, buffer overflow,
  and process failure can lose delivery. There is no automatic retry of
  interrupted tasks or result publication. Use one owner per task namespace;
  ordinary subscribers each receive a copy and can repeat the work.
- **NATS payloads do not verify identity.** Connection authentication does not
  replace broker permissions. Restrict publishers, subscribers, and stream
  administration. Answer route validation does not authenticate an agent.
- **JetStream delivery is at least once, not exactly once.** Redelivery to
  another agent can execute a task again. Interrupted tasks start fresh
  attempts. Broker deduplication has a bounded window. Make external effects
  and result handlers safe to repeat, and track task, attempt, and run IDs.
- **JetStream agents do not share run state.** Each needs a unique, stable
  AgentID and its own journal and sandbox data. A waiting run needs its
  original agent to answer. Changing consumer names can replay retained
  tasks or results. Shared consumers divide work; separate consumers are
  required for applications that each need all outcomes.
- **A publish receipt confirms broker storage, not execution.** Provision the
  required streams, or explicitly permit their creation. Existing streams
  and consumers are not changed. The result handler must select its task IDs
  and respect cancellation. Invalid messages need operator correction.

## [0.12.0] — 2026-10-06

**NATS authentication with user NKey seeds, bearer tokens, and user/password.**
This is a MINOR release because it adds public NATS channel configuration fields.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process can restore the full
  journalled conversation, including typed tool calls and results. SQLite
  commits a tool-calling step as one transaction. Restore does not repeat an
  external effect recorded in a completed step. An effect that occurs before
  its step commits can repeat after a crash; execution is not exactly once.
- **A run parks indefinitely.** A waiting run needs no live agent process or
  running sandbox compute. Resume supplies the answer, also after a restart.
  Keep its journal and sandbox data. A waiting JetStream run needs its original
  agent and stored state; lost agent state requires a new task.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs, conversation snapshots, and an NDJSON event stream. The optional NATS
  transport uses the same run executor.

### Added

- Add user NKey seed authentication through `channel/nats.Config.NKeySeed`
  and the `NATS_NKEY_SEED` fallback in `bonnie.WithNATS`. The seed is a value,
  not a file path. Validate malformed and non-user seeds without exposing them
  in errors. Support both Core NATS and JetStream connections.
- Add bearer token and user/password authentication through
  `channel/nats.Config.Token`, `Username`, and `Password`, with `NATS_TOKEN`,
  `NATS_USERNAME`, and `NATS_PASSWORD` fallbacks in `bonnie.WithNATS`.
  A username is required when a password is set; an empty password is permitted.
- Add real-broker authentication tests and tests for environment fallbacks,
  conflicting methods, invalid seeds, and credential-safe errors.

### Changed

- Reject mixed authentication methods and conflicts between URL credentials
  and authentication fields. Explicit nonempty fields override their related
  environment fallbacks. When `Config.Conn` is supplied, reject URL and
  authentication fields, skip all connection environment fallbacks, and leave
  the connection lifetime with the caller.
- Make `github.com/nats-io/nkeys` a direct dependency. The Kit minimum stays
  at v0.120.0.

### Fixed

- Restore the published 0.11.0 changelog section. The new authentication
  entries belong to 0.12.0, not to the earlier release.

### Known limits

These limits were checked against the current `README.md`, including its NATS
section. Authentication does not change the delivery or sandbox guarantees.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access to that socket permits
  a full host escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `workspace/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Sandbox lifecycle is journalled, and reclamation is manual.**
  `bonnie sandbox prune` deletes sandboxes of finished runs. `serve` does not
  sweep them.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.
- **NATS credentials need protection.** Use TLS to protect tokens and passwords
  in transit. Keep seeds and other credentials out of source code, logs, and
  the agent sandbox environment. Use only one authentication method, including
  environment fallbacks. JWT credentials and other connection options need a
  caller-supplied authenticated `Config.Conn`.
- **Core NATS can lose tasks and results.** Offline subscribers, buffer overflow,
  and process failure can lose delivery. There is no automatic retry of
  interrupted tasks or result publication. Use one owner per task namespace;
  ordinary subscribers each receive a copy and can repeat the work.
- **NATS payloads do not verify identity.** Connection authentication does not
  replace broker permissions. Restrict publishers, subscribers, and stream
  administration. Answer route validation does not authenticate an agent.
- **JetStream delivery is at least once, not exactly once.** Redelivery to
  another agent can execute a task again. Interrupted tasks start fresh
  attempts. Broker deduplication has a bounded window. Make external effects
  and result handlers safe to repeat, and track task, attempt, and run IDs.
- **JetStream agents do not share run state.** Each needs a unique, stable
  AgentID and its own journal and sandbox data. A waiting run needs its
  original agent to answer. Changing consumer names can replay retained
  tasks or results. Shared consumers divide work; separate consumers are
  required for applications that each need all outcomes.
- **A publish receipt confirms broker storage, not execution.** Provision the
  required streams, or explicitly permit their creation. Existing streams
  and consumers are not changed. The result handler must select its task IDs
  and respect cancellation. Invalid messages need operator correction.

## [0.11.0] — 2026-10-06

**Asynchronous NATS tasks, JetStream delivery, and a typed NATS client.**
This is a MINOR release because it adds public channel and client APIs.
BONNIE remains early and experimental. No release is proven in production.
Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process can restore the full
  journalled conversation, including typed tool calls and results. SQLite
  commits a tool-calling step as one transaction. Restore does not repeat an
  external effect recorded in a completed step. An effect that occurs before
  its step commits can repeat after a crash; execution is not exactly once.
- **A run parks indefinitely.** A waiting run needs no live agent process or
  running sandbox compute. Resume supplies the answer, also after a restart.
  Keep its journal and sandbox data. A waiting JetStream run needs its original
  agent and stored state; lost agent state requires a new task.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs, conversation snapshots, and an NDJSON event stream. The new NATS
  transport is optional and uses the same run executor.

### Added

- Default the NATS client's result stream and consumer to stable names derived
  from ResultSubject, with explicit overrides and opt-in stream creation.
- Default the JetStream task consumer to a stable subject-derived name. Keep
  explicit Consumer overrides for existing consumers and separate agent groups.
- Add optional JetStream delivery with shared durable task consumers,
  agent-specific answer routes, acknowledgement progress, and confirmed result
  publication before input acknowledgement. Save local outcomes for publication
  retry, and record answer admission before resume. Delivery is at least once;
  another agent can start a new attempt with its own journal.
- Add `client/nats` with typed Submit, Consume, and Answer operations. Confirm
  input storage and acknowledge results only after handler success. Share the
  versioned wire types with the channel, and validate agent answer routes.
- Add real-broker JetStream tests and a typed-client live test with
  `opencode/kimi-k3` and Landlock.
- Add a Core NATS task channel and `WithNATS`. Each task ID starts an
  independent run. Results and input requests are published to a configured
  subject; explicit answers resume waiting runs. Tasks are not retained by
  Core NATS, and result publication has no durable retry queue.
- Add `channel.Lifecycle` with Start and Shutdown for non-HTTP transports.
  Start channels after binding the HTTP listener. Clean up constructed channels
  on startup failure and use bounded shutdown before the journal closes.
- Add local NATS end-to-end tests and an integration-tag live test with
  `opencode/kimi-k3` and Landlock.
- Export `channel/nats` configuration, task, answer, result, and channel APIs,
  `DefaultConsumerName`, and `bonnie.WithNATS`. `NATS_URL` supplies an unset URL.
- Export the JetStream-only `client/nats` configuration and client APIs,
  shared wire type aliases, and default result stream and consumer name helpers.

### Changed

- Add NATS Go client v1.47.0 and the test broker v2.12.0 as module dependencies.
  The Kit minimum stays at v0.120.0.
- Report journal and channel shutdown errors from `Agent.Run`. Close the
  listener on startup failure and close active HTTP connections if graceful
  shutdown reaches its deadline.

### Known limits

These limits come from the current `README.md`, including its NATS section.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access to that socket permits
  a full host escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `workspace/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Sandbox lifecycle is journalled, and reclamation is manual.**
  `bonnie sandbox prune` deletes sandboxes of finished runs. `serve` does not
  sweep them.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.
- **Core NATS can lose tasks and results.** Offline subscribers, buffer overflow,
  and process failure can lose delivery. There is no automatic retry of
  interrupted tasks or result publication. Use one owner per task namespace;
  ordinary subscribers each receive a copy and can repeat the work.
- **NATS payloads do not verify identity.** Use broker permissions to restrict
  publishers, subscribers, and stream administration. Answer route validation
  does not authenticate an agent.
- **JetStream delivery is at least once, not exactly once.** Redelivery to
  another agent can execute a task again. Interrupted tasks start fresh
  attempts. Broker deduplication has a bounded window. Make external effects
  and result handlers safe to repeat, and track task, attempt, and run IDs.
- **JetStream agents do not share run state.** Each needs a unique, stable
  AgentID and its own journal and sandbox data. A waiting run needs its
  original agent to answer. Changing consumer names can replay retained
  tasks or results. Shared consumers divide work; separate consumers are
  required for applications that each need all outcomes.
- **A publish receipt confirms broker storage, not execution.** Provision the
  required streams, or explicitly permit their creation. Existing streams
  and consumers are not changed. The result handler must select its task IDs
  and respect cancellation. Invalid messages need operator correction.

## [0.10.0] — 2026-10-05

**Durable conversation snapshots, stronger sandbox checks, and recovery fixes.**
This is a MINOR release because it adds public APIs, despite the `fix:` commit
prefix. BONNIE remains early and experimental. No release is proven in
production. Do not use it for work whose loss would hurt.

### The claims

- **A run survives process death.** Another process can restore the full
  journalled conversation, including typed tool calls and results. SQLite
  commits a tool-calling step as one transaction. Restore does not repeat a
  side effect recorded in a completed step. This is not exactly-once execution
  of external effects: an effect that occurs before its step commits can be
  repeated after a crash.
- **A run parks indefinitely.** A run waiting for a human needs no live agent
  process or running sandbox compute. Resume supplies the answer, including
  after a restart. Start now refuses a waiting run with `ErrRunWaiting`.
  Approval stops the next step, not another tool call in the same step.
- **A run is reachable over HTTP.** Routes under `/bonnie/v1` expose durable
  runs and an NDJSON event stream. The new snapshot endpoint restores history,
  state, and approval prompts before a client joins the stream. Slack,
  Discord, Telegram, and GitHub adapters use the same durable runs.

### Changed

- Update dependencies in the framework and both example modules. Kit moves to
  v0.120.0 and SQLite to v1.60.1. Update the Nix input and vendor hash. The
  examples keep their released BONNIE pin and contain no replace directives.
- Sandbox names reserve an encoded namespace. Unsafe legacy workspace
  adoption is refused when ownership cannot be proved. Docker adoption checks
  identity, network policy, image, user, memory, and isolation controls.
- Command cancellation stops Docker and microsandbox compute. On Unix, Local
  and Landlock cancel the command process group. A child that starts a new
  session can escape that group; these backends do not provide process isolation.

### Added

- `GET /bonnie/v1/runs/{id}/snapshot`, `http.SnapshotResponse`,
  `client.Snapshot`, and `Client.Snapshot`. The snapshot preserves typed
  message parts and returns a cursor from the same journal replay. The
  terminal UI restores history, run state, and approval prompts before joining
  the stream. Successful client responses are no longer limited to 1 MiB.
- `runtime.FileAgent` and `runtime.ErrFilesUnsupported` make file input an
  explicit optional agent capability. `runtime.ErrRunWaiting` identifies a
  Start call that must use Resume instead.
- `channel.AddressMap.UnbindRun` removes ordinary address bindings for a run
  within a channel prefix.
- Regression tests for sandbox containment, controls, cancellation, operation
  retries, snapshots, journal ownership, state races, and second-Runner recovery.

### Fixed

- Shell fixtures wait for executable readiness before sandbox and installer
  tests use them. A bounded probe retries only ETXTBSY and does not run the
  fixture body. Production commands are not retried.
- Landlock file operations use contained directory handles. Workspace and
  scratch names cannot overlap, and command access uses pinned directories.
- Sandbox stop and delete failures are reported. Microsandbox lookup failures
  are not treated as proof of absence. Failed lazy opens remain retryable, and
  file listing uses the backend's working-directory mapping.
- Waiting runs require Resume. Run state checks occur under the local run
  slot. Sandbox-loss metadata and notes commit together on atomic journals;
  older interrupted notifications recover on restore.
- Memory journals copy payload buffers and apply state records consistently.
  Restored message anchors and branch selections remain durable. File input
  reaches capable agents and is explicitly refused by agents without support.
- Event replay joins live Kit events without dropping events with a shared
  anchor. Session entries become visible only after their journal write succeeds.
- Dev startup returns build failures, shutdown waits for child cleanup, and
  new directories enter the watch set. Builds disable CGO and report the actual
  output path. CLI sandbox workspaces follow the selected journal root.
- Tool discovery examines the returned constructor across package files.
  Embed discovery follows Go's file eligibility rules. Scaffold creation
  refuses symlinks and uses exclusive file creation. Custom factories do not
  require unused tree instructions or skills.
- Correct sandbox, workspace, skills, SQLite, CLI, and example documentation.
  Remove unused terminal state and move test-only runtime helpers into tests.

- HTTP operation keys use a separate internal namespace and unambiguous
  principal identity encoding. A retry reads durable state instead of
  starting another turn, including after failure or a server restart.
  `address` and `operation_id` cannot be used together. A pending operation
  left by a crash needs explicit recovery through the run API.
- Reset frees all ordinary address bindings for the run in the same channel,
  including when reset uses a run ID. Internal HTTP operation bindings stay
  bound, so reset cannot cause an operation retry to execute again.
- The standalone HTTP handler returns stable JSON errors for unknown routes
  and unsupported methods. Unknown turn policies fail before creating a run.

### Known limits

These limits come from the current `README.md`. The cancellation and HTTP
operation limits are also stated here because they affect the changes above.

- **Linux only.** Releases support linux/amd64 and linux/arm64, not macOS or
  Windows. The default needs kernel 5.13 or newer with Landlock enabled.
  Without Landlock, BONNIE refuses to start; select `--sandbox docker` instead.
- **The default sandbox is containment, not isolation.** Landlock confines
  filesystem access, not the network, and shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock does not
  prevent a connection to `/var/run/docker.sock`. Access to that socket permits
  a full host escape. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM. Its network policy is fixed at
  creation; a different policy on reattachment returns `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set. The default backend cannot
  enforce one and refuses it instead of ignoring it.
- **A halt stops the turn, not the step.** A tool called in the same step as
  `request_approval` or another halting tool still runs before the run parks.
  Approval gates the next step, not a sibling call.
- **A skill's bundled files stay on the host.** Activation names `scripts/`,
  `references/`, and `assets/` through host paths that sandbox tools cannot
  open. Put required text in the skill body and required files in `workspace/`.
- **The HTTP channel verifies a caller only when configured.**
  `http.WithAuthenticator` or `bonnie.WithHTTPAuthenticator` checks every
  route except health. Without it, authenticate in front of BONNIE;
  `operation_id` is refused. Chat webhooks verify the platform, not the person,
  and each adapter refuses to serve without its verification credential.
- **Run ownership is per host.** The journal does not refuse a second writer.
  SQLite protects transaction integrity, not turn coordination. Two servers
  executing one run can interleave the conversation. Network filesystems are
  unsafe because SQLite needs working POSIX locks.
- **Events are journal-anchored.** Reconnects can replay durable events after a
  restart. Live-only deltas are marked and are not replayed.
- **Sandbox lifecycle is journalled, and reclamation is manual.**
  `bonnie sandbox prune` deletes sandboxes of finished runs. `serve` does not
  sweep them.
- **Agent authoring needs Go and public module access.** Scaffolds resolve
  BONNIE and Kit from the public proxy without `GOPRIVATE`. The static agent
  binary needs neither Go nor BONNIE installed on its destination host, but
  the selected sandbox backend can need its own runtime.
- **Cancellation is not process isolation.** Local and Landlock stop a Unix
  process group. A child that starts a new session can escape that group.
- **An interrupted HTTP operation needs explicit recovery.** A pending
  operation left by a crash does not automatically execute again; recover it
  through the run API. `address` and `operation_id` cannot be combined.

## [0.9.1] — 2026-09-29

**A parked run on the docker sandbox no longer holds its caller for 10 s, and
BONNIE moves to Kit v0.114.0.** No exported signature changed.

### The claims

Still what BONNIE is for. All three hold as they did at `0.9.0`:

- **A run survives process death.** The conversation is journalled as it
  happens, so another process — after a crash, on another machine — resumes
  the run with the whole history, including which tools it already called, so
  a side effect is not repeated. A tool-calling step commits as one SQLite
  transaction: whole, or absent. Kit moves to v0.114.0 and the compile-time
  tripwire on `kit.SessionManager` held (20 methods). An image that Kit's
  `read` tool now returns as a media result also survives a resume whole.
- **A run parks indefinitely.** A run waiting on a person holds no process and
  no compute — the sandbox opens lazily, so a parked run costs a row in a
  database. The turn ends at the halting tool, so the model cannot act until
  the run resumes with the answer. **New in this release:** on the docker
  backend, to park a run stops its container at once, not after 10 s.
- **A run is reachable over HTTP.** `channel/http` mounts its routes under
  `/bonnie/v1`, with an NDJSON event stream that survives a reconnect and a
  restart; the Slack, Discord, Telegram, and GitHub adapters carry the same
  durable run into a thread, and each refuses to start without the
  credential that verifies its webhook.

The limits are under **Known limits** below, stated as plainly. A framework
that hides its limits gets deployed into situations it cannot handle.

### Changed

- **Dependency floor:** BONNIE now requires Kit v0.114.0 or later. A module
  that pinned an older Kit is moved up by Go's minimum version selection.
  The Halt contract that `request_approval` needs is unchanged in v0.114.0.
- Dependencies updated. Kit moves to v0.114.0, and `modernc.org/sqlite` to
  v1.60.0. The example trees take the same versions. From Kit v0.114.0 the
  built-in `read` tool gives an image file to the model as a media tool
  result, not as text. The journal keeps that result whole across a resume.
  Guard test: `TestReplayPreservesMediaToolResults`.
- CI actions move to their current majors (`checkout` v7, `setup-go` v7,
  `golangci-lint-action` v9, `setup-task` v2, `goreleaser-action` v7), and
  `golangci-lint` to v2.14.0. The Nix flake input is updated, so the local
  linter is the same version as CI.
- The test suite is faster: `go test -race ./...` goes from about 25 s to
  about 15 s, and `task examples` from about 12 s to about 5 s. A test that
  claims a tree compiles no longer links it (`treetest.Compile`), a test
  binary is linked without DWARF, and `task examples` builds its trees in
  parallel.

### Fixed

- The docker sandbox stops at once. Its entrypoint shell ran as PID 1 and
  ignored SIGTERM, so `docker stop` waited its full 10 s grace period and
  each parked run held its caller for 10 s. Guard test:
  `TestDockerStopIsPrompt`. A container made by an earlier release keeps its
  old entrypoint until it is deleted: `bonnie sandbox prune` deletes those of
  finished runs.

### Known limits

Stated as plainly as the claims, and taken from the current
[`README.md`](README.md#limits) rather than carried forward. Each was checked
against the code at this tag, including Kit v0.114.0. None changed since
`0.9.0`.

- **Linux only.** The floor is the Landlock LSM, so a release builds
  `linux/amd64` and `linux/arm64` and nothing else. macOS and Windows are not
  supported. A kernel older than 5.13, or one booted with Landlock disabled,
  has no default sandbox: BONNIE refuses to start rather than run a tool
  unconfined — use `--sandbox docker` there.
- **The default sandbox is containment, not isolation.** Landlock confines the
  filesystem and keeps host credentials away from a command. It does **not**
  confine the network, and it shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock mediates
  opening a file, not connecting to a socket, so a tool call reaches
  `/var/run/docker.sock` whenever the process can — a full host escape. No
  path setting closes it. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM; its network policy is fixed when
  the sandbox is made, and reattaching under a different one fails with
  `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set, and the default backend
  cannot set one — it refuses the policy instead of ignoring it.
- **A halt stops the turn, not the step.** Kit runs the tool calls of one
  step together, so a tool the model calls in the **same** step as
  `request_approval` (or any halting tool) still runs before the run parks.
  Approval gates the next step, not a sibling call. Kit v0.114.0's
  `ToolOutput.Halt` godoc still states this.
- **A skill's bundled files stay on the host.** Kit v0.114.0 still names a
  skill's `scripts/`, `references/`, and `assets/` files in the activation
  text with a host path the sandbox does not have, so the model is told about
  a file it cannot open. Put what it must read in the skill body, and a file
  it must open in `workspace/`.
- **The HTTP channel verifies a caller only when you configure one.**
  `http.WithAuthenticator` (or `bonnie.WithHTTPAuthenticator`) checks every
  route but `GET /bonnie/v1/health`. Without one the channel carries a
  `Principal` it does not examine, so authenticate in front of it, and
  `operation_id` is refused. The chat channels each verify their platform's
  signature and refuse to be built without the credential. That verifies the
  platform and not the person: a user ID in a verified Slack event is Slack's
  word.
- **Run ownership is per host, and the journal does not refuse a second
  writer.** SQLite serialises write transactions and rejects a reused sequence
  number, so two processes that write one run cannot corrupt it. That is
  journal integrity and not turn coordination: two servers that both execute
  the same run still interleave the conversation. SQLite locking needs POSIX
  locks that work, so a journal on a network filesystem is unsafe.
- **Events are journal-anchored.** A reconnect — also after a restart — is
  served from the journal past the in-memory backlog, so the stream has no
  gap. Live-only deltas are the exception, and they are marked.
- **Sandbox lifecycle is journalled, and reclamation is manual.**
  `bonnie sandbox prune` deletes the sandboxes of finished runs; `serve` does
  not sweep them.
- **The mark3labs modules are publicly fetchable.** A scaffolded module
  resolves `bonnie` and `kit` from the proxy; no `GOPRIVATE`. Authoring an
  agent needs Go on your machine. The binary that `bonnie build` makes, and
  the one `install.sh` installs, need nothing on the host.

## [0.9.0] — 2026-09-25

**Security: `request_approval` now holds the action back until a person
answers, and a sandboxed agent no longer takes configuration from files Kit
finds on the host.** Upgrade from any earlier release.

### The claims

Still what BONNIE is for. All three hold as they did at `0.8.0`; this release
makes the second one mean what it says:

- **A run survives process death.** The conversation is journalled as it
  happens, so another process — after a crash, on another machine — resumes
  the run with the whole history, including which tools it already called, so
  a side effect is not repeated. A tool-calling step commits as one SQLite
  transaction: whole, or absent. Kit moves to v0.113.3 and the compile-time
  tripwire on `kit.SessionManager` held (20 methods). The four Kit seams are
  now also proven against a real `*kit.Kit` in the standard test run, not
  only behind the `integration` tag.
- **A run parks indefinitely.** A run waiting on a person holds no process and
  no compute — the sandbox opens lazily, so a parked run costs a row in a
  database. Exit the process and answer tomorrow. **New in this release:**
  the turn ends at the halting tool, so the model is not asked again, and
  cannot act, until the run resumes with the answer.
- **A run is reachable over HTTP.** `channel/http` mounts its routes under
  `/bonnie/v1`, with an NDJSON event stream that survives a reconnect and a
  restart; the Slack, Discord, Telegram, and GitHub adapters carry the same
  durable run into a thread, and each refuses to start without the
  credential that verifies its webhook.

The limits are under **Known limits** below, stated as plainly. A framework
that hides its limits gets deployed into situations it cannot handle.

### Security

- **`request_approval` now holds the action back until the operator
  answers.** Before Kit v0.113.3, Kit did not end the agent loop on
  `ToolOutput.Halt`, in any release BONNIE has used: it asked the model
  again, with every tool, in the same turn. The run still parked, so this was
  invisible from the outside, but a model that asked for approval and then
  went ahead ran the action before anyone approved it. Kit v0.113.3 ends the
  turn at a halting tool
  ([mark3labs/kit#147](https://github.com/mark3labs/kit/issues/147)), and
  BONNIE now requires it. This covers a host's own halting tool too. A tool
  called in the same step as the halting tool still runs.
- **A sandboxed agent no longer takes configuration from files Kit finds on
  the host.** `sandbox.Agent`, and thus `bonnie.New()`, turns off Kit's
  context files, named agent definitions and extensions. Kit read
  `AGENTS.md` from the sandbox's working directory, which on the default
  landlock backend the model can write, so a model could put instructions
  into its own next system prompt. Extensions from `.kit/extensions`,
  `~/.config/kit/extensions` and `/usr/share/kit/extensions` ran in the
  BONNIE process, outside the sandbox. A host that wants one back passes
  `WithKit(kit.WithContextFiles())`, `kit.WithAgents()` or
  `kit.WithExtensions()`. `~/.kit.yml` is still read.

### Added

- `internal/fakemodel`, a scripted model for tests that drive a real Kit
  through `kit.WithProvider`, with no network and no key. New tests use it to
  prove the four Kit seams and the sandbox's options against a real
  `*kit.Kit`; before, only the live tests behind the `integration` tag did.
  It reproduced both defects above, and guards against their return.

### Changed

- **Breaking (behaviour):** `sandbox.Agent`, and thus `bonnie.New()`, no
  longer loads Kit's context files (`AGENTS.md`), named agent definitions, or
  extensions. See *Security* for why. Nothing fails to compile: a host that
  relied on one of them loses it silently, and gets it back with
  `WithKit(kit.WithContextFiles())`, `kit.WithAgents()`, or
  `kit.WithExtensions()`. The tree's `instructions.md` and skills are
  unaffected.
- **Breaking (dependency):** BONNIE now requires Kit v0.113.3 or later. A
  module that pinned an older Kit is moved up by Go's minimum version
  selection. This is deliberate: an older Kit does not end the turn on
  `Halt`.
- **Test code may import `charm.land/fantasy`.** A `_test.go` file and
  `internal/fakemodel` may; shipped code still may not, and may not import
  `internal/fakemodel` either. depguard enforces both with per-file rules, and
  the `kit-boundary` extension follows. `fantasy` is now a direct requirement
  in `go.mod`; users get the same version as before.

- Dependencies updated. Kit moves to v0.113.3, the first release that ends
  the turn on `Halt`, and `charm.land/bubbletea/v2` to v2.0.10;
  `anthropic-sdk-go`, `mcp-go`, `gax-go` and the AWS and Google clients move
  transitively. `charm.land/fantasy` moves to v0.45.2, Kit's own version. The
  examples take the same set and stay pinned to bonnie v0.8.0.
  `kit.SessionManager` still has exactly 20 methods, and the CGO-free build
  still passes. From Kit v0.113.0, an agent that BONNIE builds no longer
  writes a default `~/.kit.yml` into the home directory of the host that
  serves it.

### Fixed

- **`task examples-pin` passes on its own pin.** It changed each example's
  `go.mod` and `go.sum` and then ran `task examples`, whose
  `git diff --exit-code -- examples/` failed on the pin itself, so the
  post-release step in `docs/RELEASE.md` could never pass. The task now
  stages the pin first, so the check sees only what `bonnie build` changed.

### Known limits

Stated as plainly as the claims, and taken from the current
[`README.md`](README.md#limits) rather than carried forward. Each was checked
against the code at this tag, including the Kit it now requires.

- **Linux only.** The floor is the Landlock LSM, so a release builds
  `linux/amd64` and `linux/arm64` and nothing else. macOS and Windows are not
  supported. A kernel older than 5.13, or one booted with Landlock disabled,
  has no default sandbox: BONNIE refuses to start rather than run a tool
  unconfined — use `--sandbox docker` there.
- **The default sandbox is containment, not isolation.** Landlock confines the
  filesystem and keeps host credentials away from a command. It does **not**
  confine the network, and it shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock mediates
  opening a file, not connecting to a socket, so a tool call reaches
  `/var/run/docker.sock` whenever the process can — a full host escape. No
  path setting closes it. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM; its network policy is fixed when
  the sandbox is made, and reattaching under a different one fails with
  `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set, and the default backend
  cannot set one — it refuses the policy instead of ignoring it.
- **A halt stops the turn, not the step.** **New in this release.** Kit runs
  the tool calls of one step together, so a tool the model calls in the
  **same** step as `request_approval` (or any halting tool) still runs
  before the run parks. Approval gates the next step, not a sibling call.
  Put the action that needs approval behind the answer, not beside the
  question.
- **A skill's bundled files stay on the host.** Kit v0.113.3 still names a
  skill's `scripts/`, `references/`, and `assets/` files in the activation
  text with a host path the sandbox does not have, so the model is told about
  a file it cannot open. Put what it must read in the skill body, and a file
  it must open in `workspace/`.
- **The HTTP channel verifies a caller only when you configure one.**
  `http.WithAuthenticator` (or `bonnie.WithHTTPAuthenticator`) checks every
  route but `GET /bonnie/v1/health`. Without one the channel carries a
  `Principal` it does not examine, so authenticate in front of it, and
  `operation_id` is refused. The chat channels each verify their platform's
  signature and refuse to be built without the credential. That verifies the
  platform and not the person: a user ID in a verified Slack event is Slack's
  word.
- **Run ownership is per host, and the journal does not refuse a second
  writer.** SQLite serialises write transactions and rejects a reused sequence
  number, so two processes that write one run cannot corrupt it. That is
  journal integrity and not turn coordination: two servers that both execute
  the same run still interleave the conversation. SQLite locking needs POSIX
  locks that work, so a journal on a network filesystem is unsafe.
- **Events are journal-anchored.** A reconnect — also after a restart — is
  served from the journal past the in-memory backlog, so the stream has no
  gap. Live-only deltas are the exception, and they are marked.
- **Sandbox lifecycle is journalled, and reclamation is manual.**
  `bonnie sandbox prune` deletes the sandboxes of finished runs; `serve` does
  not sweep them.
- **The mark3labs modules are publicly fetchable.** A scaffolded module
  resolves `bonnie` and `kit` from the proxy; no `GOPRIVATE`. Authoring an
  agent needs Go on your machine. The binary that `bonnie build` makes, and
  the one `install.sh` installs, need nothing on the host.

## [0.8.0] — 2026-09-23

**Breaking: a chat adapter will not build without the credential that proves
a delivery came from the platform.**

### The claims

Still what BONNIE is for. All three hold as they did at `0.7.0`; this release
makes the third one harder to misconfigure:

- **A run survives process death.** The conversation is journalled as it
  happens, so another process — after a crash, on another machine — resumes
  the run with the whole history, including which tools it already called, so
  a side effect is not repeated. A tool-calling step commits as one SQLite
  transaction: whole, or absent. Kit moves to v0.110.0 and the compile-time
  tripwire on `kit.SessionManager` held, so the seams the journal rests on did
  not move.
- **A run parks indefinitely.** A run waiting on a person holds no process and
  no compute — the sandbox opens lazily, so a parked run costs a row in a
  database. Exit the process and answer tomorrow.
- **A run is reachable over HTTP.** `channel/http` mounts its routes under
  `/bonnie/v1`, with an NDJSON event stream that survives a reconnect and a
  restart; the Slack, Discord, Telegram, and GitHub adapters carry the same
  durable run into a thread. **Every chat adapter now refuses to start without
  the credential that verifies its webhook**, so a reachable adapter is never
  one that believes whoever calls it.

The limits are under **Known limits** below, stated as plainly. A framework
that hides its limits gets deployed into situations it cannot handle.

### Added

- **`install.sh`, an install script for the CLI.**
  `curl -fsSL https://raw.githubusercontent.com/mark3labs/bonnie/master/install.sh | bash`
  downloads the release archive for the host, verifies it against the
  release's SHA-256 checksum file, and installs `bonnie`. It refuses a
  binary that it cannot verify, and it refuses macOS and other platforms
  before it downloads. It warns when the host has no Landlock, no provider
  key, or no Go. `scripts/install_test.go` runs it against a fake release,
  and fails when `.goreleaser.yaml` changes the asset names that the script
  expects.
- **`chat.Delivery` and `chat.BearerHeader`**, the delivery helper the four
  chat adapters now share (see *Changed*). `Delivery.PostJSON` marshals,
  posts, reads a bounded body, closes it, and logs a failure under the
  adapter's prefix; any 2xx counts as delivered. They are exported so an
  out-of-tree adapter gets the same behaviour.
- **`channel.ErrUnverifiedWebhook`**, the sentinel a chat adapter's `New`
  returns when it has no verification credential. Test it with `errors.Is`.
- **The wire error code `conversation_corrupt`** (HTTP 409). See *Fixed*.
- **`task examples`, `task examples-gen`, and `task examples-pin TAG=…`**, and
  a CI `examples` job that builds each example tree against its pinned
  release.

### Changed

- **Breaking:** `slack.New` and `telegram.New` now return
  `(*Channel, error)`. Both refuse a config with no verification credential,
  as `discord.New` and `github.New` — which already returned an error — now
  do too. The new sentinel is `channel.ErrUnverifiedWebhook`.

  A host that builds an adapter through `bonnie.WithSlack` and friends is
  unaffected: those options already required the credential from the
  environment and refused a mount without it. A host that calls the adapter
  package directly gets a compile error, then a startup error naming the
  variable to set.

  Why it is a refusal and not a warning: every webhook handler MINTS a
  `channel.Principal` from what its signature check proved, and the run is
  journalled under that identity. An adapter with no credential therefore
  did not degrade to "anonymous", it degraded to "whoever can reach the URL
  is whoever they say they are" — while `channel/http`'s own doc claimed
  each adapter "MINTS the principal from what the check proved". The
  sandbox layer has always refused a control it cannot enforce; the channel
  layer now does the same.

  A bot TOKEN stays optional. An adapter without one receives messages and
  runs turns but cannot write back, which is what the conformance suite
  drives.
- The four chat adapters share one delivery helper, `chat.Delivery`. It
  replaces the same twenty lines copied into each: marshal, build, set the
  content type, authorise, send, log the transport error, close the body,
  check the status, log that too. A 2xx now counts as delivered — `201` and
  `204` were previously logged as failures by a bare `!= 200`.
- `runtime.Record.Payload`'s doc link for the torn-write repair points at
  `Session.repairTail`, the production path, rather than the pure helper.
  `repairTrailingOrphan`'s own doc no longer claims Kit v0.106.0 appends a
  step as two calls — it appends it as one, which `Session.AppendStep`
  already documented. The repair stays for the journals BONNIE inherited.
- Dependencies updated. Kit moves to v0.110.0 and `modernc.org/sqlite` to
  v1.59.0; the transitive set moves with them. No BONNIE source changed:
  `kit.SessionManager` still has exactly 20 methods, so the compile-time
  tripwire in `runtime/session.go` held, and the CGO-free build still
  passes. `charm.land/fantasy` stays `// indirect`, and its OpenAI provider
  now pulls `github.com/charmbracelet/openai-go` in place of
  `github.com/openai/openai-go/v3` — both transitive, neither named by
  BONNIE.
- **`examples/github-bot` and `examples/slack-bot` are agent trees.** Each
  was made with `bonnie init`, is its own Go module pinned to a released
  bonnie, and is run with `bonnie dev` and shipped with `bonnie build` — the
  way a user runs their own agent. They were packages in BONNIE's module,
  run with `go run`, and each README told the reader to rebuild the example
  as a tree by hand. The prompt is now `instructions.md`, not a
  `WithSystemPrompt` constant. `examples/examples_test.go` refuses a drift
  back to the old shape and compiles every tree against the checkout, and a
  new CI `examples` job (`task examples`) builds each tree against its pin.
  After each release, `task examples-pin TAG=…` moves the pins.

### Removed

- **`go run ./examples/github-bot` and `go run ./examples/slack-bot`.** The
  examples are no longer packages in BONNIE's module; each is its own agent
  tree with its own `go.mod`. Run one with `bonnie dev` from its directory.
  `go build ./...` in BONNIE no longer builds them.
- **The Nix flake no longer offers `bonnie` on `aarch64-darwin`.** The
  release has been Linux-only since `0.7.0`; the flake now agrees.
  `aarch64-darwin` keeps `microsandbox` and the dev shell.

### Fixed

- **`bonnie_gen.go` is gofmt-clean.** A tree with no tools generated its
  empty `Tools` literal across two lines, so every such tree failed a
  `gofmt -l` check on a file its author is told never to edit. The
  generator now formats its output with `go/format`. The examples, now
  committed trees, found it.
- **The Nix flake builds again.** `nix/bonnie.nix` had a stale
  `vendorHash`, so `nix profile add github:mark3labs/bonnie` and `nix run`
  failed on `master` and at `v0.7.0`. The hash is refreshed, and the
  package now reports its release version instead of `0.1.0`. Two
  `cmd/bonnie` tests that run `go build` on a scaffolded module need the
  network, so the Nix build skips them. The flake now gives `bonnie` on
  Linux only, as the release does. `aarch64-darwin` keeps `microsandbox`
  and the dev shell.
- **A data race on the event anchor.** `Session.AppendMessage` wrote the
  journal sequence onto a tree entry outside the session lock, while
  `Session.LastMessageSeq` read it under the read lock.
  `Session.AppendStep` already took the lock for the same write.
- **The event bus no longer holds its lock across a journal read.**
  `EventBus.Publish` resolved an event's anchor — for `SQLiteJournal`, a
  real query — while holding `b.mu`. Every live Kit event takes that path,
  one per streamed delta, so a streaming turn serialised thousands of
  database reads against every other publisher and against `Subscribe` and
  its unsubscribe: an HTTP client connecting or disconnecting waited behind
  a disk read.
- **`runtime.ErrCorruptConversation` reaches the wire as 409, not 500.** A
  journal that `Restore` refuses to rewrite fell through to an opaque
  `"internal"` 500, which invites a retry that cannot help. It now carries
  the stable code `conversation_corrupt`, the same treatment
  `ErrRunOwnedElsewhere` gets and for the same reason. A repairable torn
  write is unaffected: it is still repaired and the turn still runs.
- **`Seeded` and `EnvInjected` forward `sandbox.Imaged`.** Both wrappers
  dropped it, and `bonnie.Run` applies both to the default backend before
  the agent sees it, so a host asking which image was in force was told the
  backend runs none. The capability is mirrored, not invented: a wrapper
  over a backend that runs no image still does not claim `Imaged`.
- **A sandbox CLI that never ran is reported as itself.** `DeleteRun`,
  container start, and container create collapsed "the CLI failed to run"
  with "the CLI ran and refused" into one branch that quoted stderr — so a
  missing `docker` binary was reported as `rm bonnie-x: no output`, and the
  cause could not be reached with `errors.Is`.

### Security

- Each adapter's signature check now fails CLOSED. A `Channel` holding no
  credential refuses every delivery instead of accepting every delivery.
  `New` makes that state unreachable, so this is defence in depth: the guard
  that remains if the constructor's is ever lost.
- Telegram compares its webhook secret in constant time. A plain `==` on a
  secret leaks its prefix through timing to anyone who can POST repeatedly,
  which a public webhook URL invites by definition.

### Known limits

Stated as plainly as the claims, and taken from the current
[`README.md`](README.md#limits) rather than carried forward.

- **Linux only.** The floor is the Landlock LSM, so a release builds
  `linux/amd64` and `linux/arm64` and nothing else. macOS and Windows are not
  supported. A kernel older than 5.13, or one booted with Landlock disabled,
  has no default sandbox: BONNIE refuses to start rather than run a tool
  unconfined — use `--sandbox docker` there. `install.sh` refuses any other
  platform before it downloads.
- **The default sandbox is containment, not isolation.** Landlock confines the
  filesystem and keeps host credentials away from a command. It does **not**
  confine the network, and it shares the host kernel.
- **Do not run BONNIE as a user in the `docker` group.** Landlock mediates
  opening a file, not connecting to a socket, so a tool call reaches
  `/var/run/docker.sock` whenever the process can — a full host escape. No
  path setting closes it. Use an unprivileged user, or microsandbox.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM; its network policy is fixed when
  the sandbox is made, and reattaching under a different one fails with
  `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set, and the default backend
  cannot set one — it refuses the policy instead of ignoring it.
- **A skill's bundled files stay on the host.** Kit names a skill's
  `scripts/`, `references/`, and `assets/` files in the activation text with a
  host path the sandbox does not have, so the model is told about a file it
  cannot open. Put what it must read in the skill body, and a file it must
  open in `workspace/`. (This limit had dropped out of `README.md` though it
  still holds; it is restored there in this release.)
- **The HTTP channel verifies a caller only when you configure one.**
  `http.WithAuthenticator` (or `bonnie.WithHTTPAuthenticator`) checks every
  route but `GET /bonnie/v1/health`. Without one the channel carries a
  `Principal` it does not examine, so authenticate in front of it, and
  `operation_id` is refused. The chat channels are different: each verifies
  its platform's signature, and — **new in this release, enforced by `New`** —
  a chat channel with no credential refuses to be built. That verifies the
  platform and not the person: a user ID in a verified Slack event is Slack's
  word.
- **Run ownership is per host, and the journal does not refuse a second
  writer.** SQLite serialises write transactions and rejects a reused sequence
  number, so two processes that write one run cannot corrupt it. That is
  journal integrity and not turn coordination: two servers that both execute
  the same run still interleave the conversation. SQLite locking needs POSIX
  locks that work, so a journal on a network filesystem is unsafe.
- **Events are journal-anchored.** A reconnect — also after a restart — is
  served from the journal past the in-memory backlog, so the stream has no
  gap. Live-only deltas are the exception, and they are marked: a client that
  is not subscribed when a turn runs cannot recover them.
- **Sandbox lifecycle is journalled, and reclamation is manual.**
  `bonnie sandbox prune` deletes the sandboxes of finished runs; `serve` does
  not sweep them.
- **The mark3labs modules are publicly fetchable.** A scaffolded module
  resolves `bonnie` and `kit` from the proxy; no `GOPRIVATE`. Authoring an
  agent needs Go on your machine. The binary that `bonnie build` makes, and
  the one `install.sh` installs, need nothing on the host.

## [0.7.0] — 2026-09-16

**Breaking: every tool call now runs in a sandbox, BONNIE is Linux-only, and a
turn no longer dies with the caller that started it.**

### The claims

Still what BONNIE is for. Two of the three moved this release:

- **A run survives process death.** The conversation is journalled as it
  happens, so another process — after a crash, on another machine — resumes
  the run with the whole history, including which tools it already called, so
  a side effect is not repeated. A tool-calling step commits as one SQLite
  transaction: whole, or absent. A turn now survives the **caller** going away
  as well: an HTTP client that hangs up no longer stops the run, and the
  mandatory `channeltest` case *"a turn survives the caller going away"* holds
  that for all five transports.
- **A run parks indefinitely.** A run waiting on a person holds no process and
  no compute — the sandbox opens lazily, so a parked run costs a row in a
  database. Exit the process and answer tomorrow. The answer now carries the
  verdict: a run parked on an approval resumes knowing what the human decided,
  and on Discord the person answers by pressing a button.
- **A run is reachable over HTTP.** `channel/http` mounts its routes under
  `/bonnie/v1` — health, info, idempotent start, stable error codes, session
  controls — and an NDJSON event stream that survives a reconnect and a
  restart; the Slack, Discord, Telegram, and GitHub adapters carry the same
  durable run into a thread. A host can now put an authenticator in front of
  every route, and `client` speaks the whole contract from Go.

The limits are under **Known limits** below, stated as plainly. A framework
that hides its limits gets deployed into situations it cannot handle.

### Added

- **`sandbox.Landlock()`** — the floor backend, and the default. It confines
  tool calls to the run's own workspace with the Linux Landlock LSM and needs
  nothing installed: no daemon, no image, no KVM, no root.

  Because a Landlock domain is irreversible and process-wide, BONNIE cannot
  restrict its own server — that would take away the journal. Each command
  runs in a child that re-executes BONNIE's binary, restricts itself, and only
  then becomes the command. The restriction survives `execve` and is inherited,
  so **a subshell cannot escape it**. It also builds the child's environment
  from nothing, so a provider API key in the server's environment never reaches
  a model-chosen command.

  It passes all 18 conformance cases. One new dependency,
  `github.com/landlock-lsm/go-landlock`, which issues the syscalls with no cgo
  — `CGO_ENABLED=0` still produces a single static binary.

- `sandbox.ErrOutsideWorkspace`, returned by the file tools when a path would
  leave the workspace, including through a symlink the agent created.

- `sandbox.WorkingDirReporter`, implemented by a backend whose commands do not
  run at `/workspace`. It is how the system prompt learns the real working
  directory; `sandbox.Seeded` and `sandbox.EnvInjected` forward it.

- **`sandbox.EnvInjected` and `bonnie.WithSandboxEnv`** put a fixed set of
  `KEY=value` pairs into every command a sandbox runs, so a run gets a
  credential or a setting **the model must not choose**. The wrapper injects
  over the `Command.Env` seam every backend already honours, so one
  implementation covers Local, Docker, microsandbox, and Landlock alike.
  Injected values are appended last, so an operator-fixed value wins over a
  per-command variable of the same name and cannot be clobbered. It conflicts
  with `WithAgentFactory`, which owns the agent and would otherwise accept the
  setting and ignore it.

- **The tree's `skills/` directory is loaded.** It was embedded by codegen
  from the first release and read by nothing, which `bonnie.Tree.Skills`
  admitted in its own doc comment. `Agent.Run` now resolves it and hands it to
  Kit as `Options.SkillsDir`: each skill's name and description reach the
  system prompt, and the body arrives when the model calls `activate_skill`.

  The path is resolved the way the instructions file is — the tree on disk
  first, the copy codegen embedded second. Kit takes a path, so a built binary
  on a bare host unpacks the embedded skills beside its journal, into
  `<journal>/skills`. That copy is replaced on each start rather than kept: a
  skill is authored data the model never writes, so a skill withdrawn from the
  tree must not survive in the prompt.

- **`bonnie.WithSkills(dir)`**, the option that replaces the tree's skills
  directory, beside `WithInstructions` and `WithWorkspace`. `WithSkills("")`
  is a host with no tree, and is what `bonnie serve` passes.

  A tree with no skills now says so to Kit (`Options.NoSkills`) instead of
  leaving auto-discovery on. Kit would otherwise load `~/.agents/skills` — the
  operator's own editor skills — and the `.agents/skills` under
  `Options.SessionDir`, which `sandbox.Agent` points at the sandbox root. A
  served agent must not take instructions from a directory it merely sits
  beside. Skills a host configured itself through `WithKit` are untouched.

- **A `.env` in the working directory is loaded at startup.** `Agent.Run`
  reads `.env` before it builds the agent or mounts a channel, so a provider
  key (`ANTHROPIC_API_KEY`) or a channel credential (`SLACK_SIGNING_SECRET`)
  can live in a file instead of a shell `export`. An exported variable still
  wins over the file — the file fills a gap, the same rule the channel
  credentials already follow — and a missing `.env` is not an error, while a
  file that cannot be parsed is, named at startup rather than surfacing later
  as an agent with no credentials. The startup banner names the file when it
  loaded one. It is not a manifest: it sets no BONNIE setting, only the
  environment BONNIE already reads.

- **`client` — a public Go client for the wire API.** It speaks the whole
  `/bonnie/v1` contract: health, info, address lookup and bind, start, send,
  respond, get, cancel, reset, clear, compact, and the NDJSON event stream
  with cursor resume. It is terminal-free and holds no conversation state.

  BONNIE's own TUI is now one of its callers rather than a privileged path
  into the server, which is what keeps the client honest: a capability the
  wire cannot express is one the TUI cannot show.

- **`runtime.Approve` and `runtime.Reject`** build an approval answer without
  making a caller take the address of a bool literal, and
  **`client.Client.RespondWith`** puts one on the wire.

- **`http.WithAuthenticator`** verifies every request except
  `GET /bonnie/v1/health` and makes the principal it returns the run's
  identity. It is the HTTP channel's equivalent of the signature check every
  webhook adapter already runs — Slack's HMAC, Discord's Ed25519, GitHub's
  HMAC — for a transport that carries no platform signature. With one
  configured the body's `auth` field is **ignored rather than merged**, so a
  caller cannot add claims to a verified identity. `ErrUnauthenticated`
  refuses a caller with 401; any other error from a verifier is a 500,
  because a verifier that broke has not proved the caller is an impostor.

- **`bonnie.WithHTTPAuthenticator`** passes that verifier from an agent tree.
  Without it the option was unreachable for the way most hosts run BONNIE:
  `Serve` built the framework's HTTP channel with a fixed option list.

- **`channel.RouteHandler`** names the type a `channel.Route` carries, so an
  adapter can wrap one — an authentication check, a rate limit, a trace span
  — without spelling the signature out inline.

- **Chat surfaces gain the controls HTTP already had.** `/cancel`, `/clear`,
  `/compact` and `/help` join `/new`, and every adapter that dispatches
  through `chat.Dispatch` — Slack, Discord, Telegram, GitHub — honours them,
  so a control means the same thing wherever a person is standing.

  Until now a chat user could start a conversation over but could not stop a
  turn, drop the context, or compact it, all three of which an HTTP client
  reached as routes. `/cancel` in particular was unreachable by any means: the
  default turn policy steers a mid-turn message into the running turn, so
  anything typed while the agent worked was read by the model rather than
  acted on. A control is now matched before the policy is consulted.

  The match is the whole trimmed message and is case-insensitive, so "should I
  use /new?" is still a question for the model and "/New" from a phone
  keyboard is still a reset.

- **A parked run can be answered by pressing, not only by typing.**
  `chat.Choices` says what controls a suspension offers and `chat.Answer`
  resolves a press back into the responses that resume the run — one
  vocabulary, so a press means the same thing on every surface.
  `chat.DispatchAnswer` is the inbound counterpart of `chat.Dispatch` for an
  answer that is already resolved.

  **Discord renders them.** An approval arrives with Approve and Reject
  buttons, a question with options gets one button per option, and a press
  lands on the adapter's existing interactions route — no new endpoint and no
  change in the Developer Portal. An approval answers with a *verdict*, never
  with the word on the button, so the agent that asked "may I?" is not left
  interpreting prose.

  A token carries the halting tool call, so a button in an old message cannot
  answer the question the run is parked on today. Pressing replaces the
  message without its buttons, which is the double-press guard. Slack and
  Telegram still answer in text; the shared layer is what they will use.

- **A chat thread shows what the agent is doing while a turn runs.**
  `chat.WithActivity` and `chat.ActivityFunc` report Thinking…, Working…, the
  line of reasoning the model is following, and the tool it called with its
  most telling argument — `read_file runner.go`, `bash go test ./...`, plus
  `+N more` when the model asked for several at once. Slack renders it and
  chooses the surface with `Config.Activity`; the default edits one italic
  placeholder in place and needs no scope the channel does not already have.

  The reducer lives in `channel/chat`, so Discord and Telegram get the same
  statuses when their renderers are written. L1 is untouched: the statuses come
  from Kit's lifecycle events the runner already puts on `Runner.Events`, so an
  indicator costs no extra model work and writes **no journal record**.
  Clearing waits for the watching goroutine to return, because a status still
  in flight would otherwise strand "Working…" above the answer for ever — the
  one failure a thread keeps.

- **The GitHub channel starts a coding run from a label.** `OnIssue` and
  `OnPullRequest` now see every `issues` and `pull_request` action, so the hook
  owns the filter and a maintainer adding `agent-fix` can start a run.
  `IssueCtx` and `PullRequestCtx` gain `State`, `Body`, `Labels`, `Label`,
  `Assignees`, a pull request's `BaseRef`, `HeadRef` and `HeadSHA`, and `Raw` —
  the exact webhook body, for a field the typed layer omits.

  Every issue, pull-request, and comment turn carries a **checkout descriptor**
  in its context — clone URL, default branch, and a pull request's base, head,
  and SHA — so a coding agent clones and branches with the bash tool it has. It
  is public repository metadata and never a token, so it is safe in a
  `RecordContext` that a replay re-injects; a guard test asserts it never lands
  in a `RecordMessage`.

- **`github.Config.OnComment`** replaces the channel's hardwired
  mention-or-bound gate, so a host can admit a comment on its own terms —
  "answer only repository admins" was impossible without forking the channel.
  `CommentCtx` carries the sender, kind, body, and the `Mentioned`/`Bound`
  booleans the default gate uses, so a hook extends the default instead of
  re-deriving it. With no hook the behaviour is unchanged.

- **`channeltest` gains capabilities and a durability case.** An adapter
  declares what it cannot do in `Fixture.Unsupported`, and the suite skips
  exactly those cases with a message naming the capability — so the set of
  skips across the adapters reads as a parity matrix instead of scattered
  `t.Skip` calls. `CapCompaction` is the first, because compaction needs an
  agent that implements `runtime.Compactor`. The new mandatory case, *"a turn
  survives the caller going away"*, holds the durability claim above for every
  transport; all five adapters pass it.

- **`examples/github-bot` and `examples/slack-bot`** — each a runnable agent
  tree in this module, with a README that walks through creating the GitHub App
  or Slack app by hand and live-testing with `bonnie dev`. The scaffold's
  channel menu now lists `bonnie.WithGitHub` beside the others.

### Changed

- **There is no unsandboxed mode.** `bonnie.WithSandbox` now *selects* a
  backend rather than enabling one. A host that configures nothing gets the
  new `sandbox.Landlock` backend instead of this process's filesystem.
  `hostWorkspaceOptions`, which rooted Kit's core tools at the workspace with
  `kit.WithWorkDir`, is deleted.

  The rooting was not enough, and the reason is the whole point: a working
  directory is consulted for **relative** paths only. A live Slack agent ran
  `find /home/<user>/Workspace/my-agent -type f` and read `main.go`,
  `instructions.md`, and `.bonnie/journal.db` — the journal that made its own
  runs durable. Nothing refused it.

- **`--sandbox none` is refused by name**, with a message naming the
  replacement. It was the default, so it lives in scripts and unit files; a
  silent change of behaviour would be worse than a failure. The default for
  `--sandbox` is now `landlock`.

- **The startup banner's no-sandbox warning is gone**, because the condition
  it warned about is gone. The banner names the backend in force instead.

- **The system prompt now names the directory the tools actually use.**
  `sandbox.Agent` sets Kit's `Options.SessionDir` to the directory the chosen
  backend really runs commands at: `/workspace` under Docker or microsandbox,
  the run's host directory under Landlock or Local. Kit's environment block
  otherwise reports the **process** directory, and the model believes the
  prompt over its own `pwd`.

- **Linux only.** Releases build `linux/amd64` and `linux/arm64`. macOS and
  Windows are no longer supported and are off the roadmap. Restoring macOS
  needs a seatbelt backend of equal strength first, not one more build target.

- **A GitHub hook now fires on actions it never saw.** `OnIssue` and
  `OnPullRequest` ran on `opened` only; they run on `labeled`, `edited`,
  `closed`, and the rest as well. A hook written against the old behaviour must
  filter on `Action` itself or it will start runs it did not before.

- **`README.md` was rewritten against the code**, and `AGENTS.md`
  restructured to the agents.md format.

### Deprecated

- `cmd/bonnie/tui.HTTP` and `tui.NewHTTP` remain as aliases for the `client`
  package. Use `client.Client` and `client.New`.

### Removed

- **`examples/minimal` and `examples/hitl-restart`.** The two starter examples
  demonstrated the library rather than a deployment; `github-bot` and
  `slack-bot` replace them, and park-and-resume across a real process kill is
  proven by the live smoke procedure instead of by an example.
- **The spec documents** (`docs/SPEC.md`, `docs/L2.md`, `docs/CHANNELS.md`,
  `docs/SANDBOX.md`, `docs/TASKS.md`, `docs/HANDOVER.md`, `docs/UPSTREAM.md`).
  The code is the spec: the godoc on each exported symbol and the comments on
  the tests carry the reasoning. `docs/RELEASE.md` stays, because the release
  procedure is the one thing that is not in the code.

### Fixed

- **An address now resolves to a run that exists.** `POST
  /bonnie/v1/addresses/{address}` journalled the binding but not the run, so
  the ID it handed back answered 404 on every ID-addressed route until the
  first turn happened to write a record — defeating the route's whole purpose,
  which is to give a client a usable run ID *before* it speaks. A run created
  through the address map is now journalled as `pending` first, so the ID
  works straight away.

  Two visible consequences: such a run carries one extra journal record, and a
  stream read from cursor 0 now opens with a `pending` state event.

### Security

- **A turn is no longer killed by the caller that started it.**
  `runtime.Runner` now derives a turn's context with `context.WithoutCancel`,
  so an HTTP client that hangs up, a webhook handler that returns, or a CLI a
  person interrupts no longer stops a durable run. The journal kept such a run
  at its last checkpoint instead of at an answer. Stopping a turn is
  `Runner.Cancel` and nothing else; a caller's deadline no longer bounds how
  long the agent may think.

- **The authenticator is applied in `Routes`, not in the mux wrapper.** It was
  applied by `HandlerWithOutbound`, but `Routes()` has a second consumer:
  BONNIE's own `Serve` mounts the same routes on a mux of its own, and that
  path never saw the check. An authenticator therefore protected a hand-wired
  host and left the framework's own server wide open — health and info answered
  200 with no credential. Every unit test used `Handler()`, so every unit test
  passed; a live run against a scaffolded tree found it in one request. The
  guard now belongs to the channel's single definition of its own surface, so
  both mounting paths are covered by construction.

- **`operation_id` now requires a principal an authenticator proved.** The
  idempotency key is namespaced by the caller's identity, but the HTTP channel
  derived that identity from the request body, which the caller writes. Any
  caller could name another principal, guess an operation ID, and be handed
  that principal's run. A start that carries `operation_id` without
  `http.WithAuthenticator` configured is now refused with 400 and a message
  naming what is missing.

- **Unmapped errors no longer reach the client verbatim.** `writeError`
  returned `err.Error()` for anything it did not recognise, which sent journal
  paths, driver messages, and SQL to whoever could reach the API. A 500 now
  carries the stable `"internal"` code and nothing else; the detail goes to
  stderr. The mapped sentinels keep their exact wording, which is contract.

- **An approval verdict now reaches the model.** `InputResponse.Approved` was
  declared and read by nothing: only `Text` ever reached the agent, so a run
  parked by `runtime.ApprovalTool` and answered with a bare
  `{"approved": true}` resumed with an **empty message** and the agent had to
  guess what the human decided. Any structured approval — a button, a
  checkbox, an API field — had no way to say yes.

  The field is now `*bool`, because a plain bool cannot say "rejected": false
  is its zero value, so a refusal and an answer that never mentioned approval
  were the same value. An approval resumes the turn as `approved`,
  `rejected`, or the verdict followed by the responder's own words
  (`rejected: that drops production`).

### Known limits

Stated as plainly as the claims, and taken from the current
[`README.md`](README.md#limits) rather than carried forward.

- **Linux only.** The floor is the Landlock LSM, so a release builds
  `linux/amd64` and `linux/arm64` and nothing else. A kernel older than 5.13,
  or one booted with Landlock disabled, has no default sandbox: BONNIE refuses
  to start rather than run a tool unconfined, naming `--sandbox docker`.
- **The default backend is containment, not isolation.** `Landlock` confines
  the filesystem and withholds host credentials. It does **not** confine the
  network and it shares the host kernel, so a local privilege-escalation bug
  is not contained. It therefore does not implement `sandbox.Networked`: a
  network policy given to it is **refused**, naming the backends that can
  enforce one. For untrusted or hostile code use `sandbox.Docker()` or
  `sandbox.Microsandbox()`.
- **Do not run BONNIE as a user in the `docker` group.** Landlock mediates
  opening a file, not connecting to a socket, so a tool call can reach
  `/var/run/docker.sock` whenever the BONNIE process can — and
  `docker run -v /:/host` then defeats the jail completely. No path setting
  closes this; withholding `/var/run` was tried and does not. Use a dedicated
  unprivileged user, or microsandbox. Found by a live model, which named the
  vector itself after every filesystem technique was refused.
- **Docker is namespaces, not a kernel.** Use microsandbox for hostile code.
  microsandbox is verified on Linux with KVM, and its network policy is fixed
  when the sandbox is made: reattaching under a different policy fails with
  `ErrPolicyMismatch`.
- **Sandbox egress is open** until a policy is set, and the default backend
  cannot set one.
- `sandbox.Local()` still exists and still provides **no** containment. It is
  no longer reachable by accident: it has to be named.
- **A skill's bundled files stay on the host.** Kit names a skill's
  `scripts/`, `references/`, and `assets/` files in the text it injects when
  the skill is activated, with a host path. The tools run in a sandbox that
  does not have that path, so the model is told about a file it cannot open.
  Put what the model must read in the skill body, and put a file it must open
  in `workspace/`, which is copied into the sandbox.
- **The HTTP channel verifies a caller only when a host configures one.**
  `http.WithAuthenticator` is new and off by default; without it the body's
  `auth` field is self-asserted, trusted only as far as the deployment's own
  network boundary, and `operation_id` is refused outright. The chat channels
  are different: each verifies its platform's signature, and a channel with no
  credentials refuses to serve. That verifies the platform and not the person:
  a user ID in a verified Slack event is Slack's word.
- **Run ownership is per host, and the journal does not refuse a second
  writer.** SQLite serialises write transactions and rejects a reused sequence
  number, so two processes that write one run cannot corrupt it. That is
  journal integrity and not turn coordination: two servers that both execute
  the same run still interleave the conversation. SQLite locking also needs
  POSIX locks that work, so a journal on a network filesystem is unsafe.
- **Events are journal-anchored, and mid-turn deltas are not.** A reconnect —
  also after a restart — is served from the journal past the in-memory backlog,
  so the stream has no gap. Kit's reasoning and tool deltas stay live-only, and
  the activity indicator above is built from them: a client that is not
  subscribed when a turn runs cannot recover that turn's deltas afterwards.
  Bind the address, open the stream, then send.
- **Sandbox lifecycle is journalled, and reclamation is manual.**
  `bonnie sandbox prune` deletes the sandboxes of finished runs; `serve` does
  not sweep them.
- **The mark3labs modules are publicly fetchable.** A scaffolded module runs
  `go mod tidy` and resolves `bonnie` and `kit` from the proxy; no `GOPRIVATE`.
  Authoring an agent needs Go on your machine. The binary that `bonnie build`
  makes needs nothing on the host.

## [0.6.0] — 2026-09-15

A fix for the first thing a new user sees. `bonnie dev` rendered the first
turn of a fresh agent as a bare answer — no thinking, no tool calls — and
rendered every later turn in full, so the same agent looked broken until you
quit and reopened it. The cause was an ordering mistake, and the cure is a new
endpoint that lets a client subscribe before it speaks.

### The claims

Unchanged by this release, and still what BONNIE is for:

- **A run survives process death.** The conversation is journalled as it
  happens, so another process — after a crash, on another machine — resumes
  the run with the whole history, including which tools it already called, so
  a side effect is not repeated. A tool-calling step commits as one SQLite
  transaction: whole, or absent.
- **A run parks indefinitely.** A run waiting on a person holds no process and
  no compute — the sandbox opens lazily, so a parked run costs a row in a
  database. Exit the process and answer tomorrow.
- **A run is reachable over HTTP.** `channel/http` mounts its routes under
  `/bonnie/v1` — health, info, idempotent start, stable error codes, session
  controls — and an NDJSON event stream that survives a reconnect and a
  restart; the Slack, Discord, Telegram, and GitHub adapters carry the same
  durable run into a thread.

The limits are under **Known limits** below, stated as plainly. A framework
that hides its limits gets deployed into situations it cannot handle.

### Added

- **`POST /bonnie/v1/addresses/{address}`** resolves an address to its run,
  creating and binding one when the address is new, and **runs no turn**. It
  is idempotent: an address that already owns a run returns that run.

  It exists because a turn's reasoning deltas and tool events are live-only —
  the journal keeps the conversation, not the mid-turn deltas — so a client
  that learns its run ID from the *reply* to its first message has already
  missed that turn, and no replay recovers it. Any client that wants a turn's
  live events needs its run ID before it sends the turn. This is how it gets
  one. The read-only `GET` on the same path is unchanged and still creates
  nothing.

### Fixed

- **`bonnie dev` showed no reasoning and no tool calls on the first run of a
  new tree**, then showed both after a quit and restart. The TUI learned its
  run ID from the reply to the first message, so it opened the event stream
  after that turn had already finished. A restart found the address already
  bound, resolved the run at startup, and streamed normally — which is why
  the same agent appeared to work the second time, and why the defect
  survived the earlier fix that only covered reopening.

  The TUI now holds the first message, resolves the run, opens the stream,
  and only then dispatches the turn: **it subscribes before it speaks.** A
  turn is no longer dispatched from a fresh session's send path; it is
  dispatched once the stream is live, so a turn cannot outrun the
  subscription meant to observe it. A stream that fails to open no longer
  strands the message — it is sent anyway and the stream reconnects, because
  a degraded transcript beats a dropped turn.

- **The release-notes guard checked a fixed version.** The check that every
  release states the claims and the limits (added in `0.5.0`) named `0.5.0`
  literally, so it would have passed forever while inspecting a section that
  had already shipped — the exact failure it was written to prevent. It now
  tracks the newest released section in `CHANGELOG.md`.

### Changed

- `cmd/bonnie/tui.Client` gains an `Ensure` method. The package is the CLI's
  own chat surface rather than a framework API, but the interface is
  exported, so an out-of-tree implementation of it needs the new method.

### Known limits

Stated as plainly as the claims. Full detail in [`README.md`](README.md#limits).

- Sandboxing is opt-in. Without it, tool calls run as the host process.
- Docker isolates with namespaces, not a guest kernel. Use microsandbox when
  the threat model includes hostile code.
- microsandbox is verified on Linux with KVM only, not on macOS with Apple
  Silicon, and its network policy is fixed at create time; reattaching under
  a different policy fails with `ErrPolicyMismatch`.
- Sandbox egress is open unless a policy is set.
- **The HTTP channel carries a `Principal` but does not verify it.**
  Authenticate in front of it. The chat channels are different: each verifies
  its platform's signature — Slack, Discord, Telegram, and GitHub's
  `X-Hub-Signature-256` — and a channel without its credentials refuses to
  serve. That verifies the platform, not the person: a user ID inside a
  verified event is the platform's word.
- **Run ownership is per host, and the journal does not refuse a second
  writer.** SQLite serialises write transactions and rejects a reused
  sequence number, so two processes writing one run cannot corrupt it. That
  is journal integrity, not turn coordination: two servers that both execute
  the same run still interleave the conversation. SQLite's locking needs
  working POSIX locks, so a journal on a network filesystem is unsafe.
- **Events are journal-anchored, and mid-turn deltas are not.** A reconnect
  past the in-memory backlog is served from the journal, so the stream has no
  gap. Kit's reasoning and tool deltas stay live-only: a client that is not
  subscribed when a turn runs cannot recover that turn's deltas afterwards.
  Bind the address, open the stream, then send.
- Reclaiming the sandboxes of finished runs is a command
  (`bonnie sandbox prune`), not a background sweep.
- The mark3labs modules are publicly fetchable; authoring an agent needs Go
  on your machine, while the binary `bonnie build` produces needs nothing on
  the host.

## [0.5.0] — 2026-09-15

The channels increment. A run now reaches a person wherever they already are:
a GitHub App joins Slack, Discord, and Telegram, and an agent can **open** a
conversation instead of only answering one. Two breaking changes land with
it — the HTTP channel moves under `/bonnie/v1`, and the adapter-facing `chat`
API takes a normalised turn.

### The claims

Unchanged by this release, and still what BONNIE is for:

- **A run survives process death.** The conversation is journalled as it
  happens, so another process — after a crash, on another machine — resumes
  the run with the whole history, including which tools it already called, so
  a side effect is not repeated. A tool-calling step commits as one SQLite
  transaction: whole, or absent.
- **A run parks indefinitely.** A run waiting on a person holds no process and
  no compute — the sandbox opens lazily, so a parked run costs a row in a
  database. Exit the process and answer tomorrow. A parked run now also parks
  in a GitHub thread, and the reply that wakes it needs no mention.
- **A run is reachable over HTTP.** `channel/http` mounts its routes and an
  NDJSON event stream that survives a reconnect and a restart, now under
  `/bonnie/v1` with health, info, idempotent start, and stable error codes;
  the Slack, Discord, Telegram, and GitHub adapters carry the same durable
  run into a thread.

The limits are under **Known limits** below, stated as plainly. A framework
that hides its limits gets deployed into situations it cannot handle.

### Breaking changes

1. **The HTTP channel lives under `/bonnie/v1`.** `POST /runs` is now
   `POST /bonnie/v1/runs`, and every other route moved the same way.
   `/bonnie/` is the framework's reserved namespace: a channel that mounts a
   route under it is refused at startup with an error naming the channel and
   the path, instead of a mux panic or a silent shadow. `bonnie chat` and the
   TUI follow the new paths. **Update any client that calls the old paths;
   they no longer exist.** (T-030)
2. **Breaking for adapter authors:** `chat.NewCore` takes the channel's name;
   `chat.Dispatch` and `chat.Route` take a `chat.Turn`; the core applies the
   address prefix itself, so adapters pass the bare platform key;
   `channel.SessionRef` gains `Reset`, `Clear`, and `Compact`; route handlers
   take a `channel.Outbound` beside their `Inbound`. An out-of-tree adapter
   must be updated to compile. (T-028, T-032, T-033)

### Added

- **Cross-channel hand-offs and proactive sessions.** Route handlers get
  `channel.Outbound` beside their `Inbound`, and any mounted channel that
  implements `channel.Receiver` can be asked to start a conversation with
  no inbound message. Slack opens a thread and threads the reply; Discord,
  Telegram, and GitHub post where their target says. The address is bound
  before the turn runs, so a reply that arrives mid-turn continues the
  run, and a hand-off to an address that already carries a conversation
  joins it rather than replacing it. The initiating principal is recorded
  on the destination run. `GITHUB_INSTALLATION_ID` is the installation a
  GitHub hand-off posts with. (T-033)
- **GitHub channel.** `channel/github` and `bonnie.WithGitHub`: a GitHub
  App whose webhooks turn comments into turns. A `@<bot>` mention on an
  issue, a PR, or a review thread starts or continues a run bound to that
  thread (a review thread is its own conversation); a reply in an
  already-bound thread continues it with no mention; the PR's title, base,
  head, and changed-file patches reach the model as per-turn context, with
  generated files dropped and the block capped. Delivery is a comment on
  the thread, split at GitHub's limit, with an `eyes` reaction on the
  triggering comment. Deliveries are verified (`X-Hub-Signature-256`) and
  deduplicated (`X-GitHub-Delivery`); the installation token is minted per
  event and never reaches a run. `OnIssue`, `OnPullRequest`, and
  `OnCheckSuite` hooks dispatch the events a maintainer agent wants on its
  own. (T-029)
- **Idempotent start and stable error codes.** `POST /bonnie/v1/runs`
  accepts `operation_id`: the same ID from the same authenticated principal
  returns the run the first call created instead of dispatching again (it
  is an entry in the journalled address map, so it survives a restart).
  Without a principal it is refused. Every error body carries a stable
  `code` beside the message — `run_not_found`, `run_retired`,
  `run_owned_elsewhere`, `compaction_unsupported`, `bad_request`, and
  friends — so a client switches on it instead of parsing prose. (T-031)
- **Session controls.** `channel.SessionRef` gains `Reset`, `Clear`, and
  `Compact`; the runner implements them once (`runtime/controls.go`) and
  every transport shares them. `POST /bonnie/v1/runs/{id}/reset` retires a
  run for good (`retired` is the only terminal state a run cannot leave;
  the address is freed, the history stays readable), `/clear` drops the
  conversation from the model's context and keeps the run, `/compact`
  summarises on demand through Kit's public `Compact`. Chat surfaces get
  the same thing by typing `/new` in the thread. The address map is
  prefixed by the core with the channel's name — two channels cannot bind
  the same key, and an adapter never spells its own prefix. (T-032)
- **Per-turn context and a normalised turn.** `runtime.Input` gains
  `Context` (facts for the model on this turn only — journalled as a
  `RecordContext`, shown in front of the prompt through Kit's
  context-prepare hook, never kept as history), `Title`, and `Origin`
  (channel and kind, recorded once). `chat.Turn` is the one shape every
  adapter normalises a platform event to; `chat.Dispatch` and `chat.Route`
  take it. Slack, Discord, and Telegram set a kind and a title and pass the
  sender as context. The HTTP channel accepts `context` and `kind`.
  `runs list` shows the title. (T-028)
- `GET /bonnie/v1/health` answers `{"ok":true,"status":"ready"}` before any
  run exists and without touching the journal. `GET /bonnie/v1/info` reports
  the agent name, the BONNIE version, and the mounted channels. (T-030)
- **Two options**: `bonnie.WithName` sets the agent name that
  `GET /bonnie/v1/info` reports, and `bonnie.WithGitHub` mounts the GitHub
  channel. (T-029, T-030)

### Changed

- **A tag publishes the release notes, not a commit list.** `release.yml`
  slices the tag's section out of `CHANGELOG.md` (`scripts/release-notes.sh`)
  and passes it to `goreleaser --release-notes`, so the published body states
  the three claims and the limits with no human edit. That edit was done by
  hand at `v0.1.0` and again at `v0.4.0`; a manual step after every tag is
  eventually skipped, and the failure is silent — the release simply stops
  saying what BONNIE cannot do. A tag whose version has no matching section
  now **fails the release workflow**, naming the missing heading, rather than
  publishing an empty body. (T-027)

- **The public-API boundary is a Kit extension, not a CI job.**
  `.kit/extensions/kit-boundary.go` blocks a `write` or `edit` that would add
  `github.com/mark3labs/kit/internal/...` or `charm.land/fantasy` to a `.go`
  file in this repository, and names the import, the file, and the way out in
  the refusal, so the agent corrects itself in the same turn instead of
  learning about it minutes later in CI. It is scoped to this repository: a
  sibling checkout has its own rules, and Kit's own code must import Kit's
  internals. The `boundary` CI job is removed: `depguard` in the `lint` job
  already denies both paths by prefix, whatever the module layout, so the
  rule loses no coverage. `depguard` remains the authority; the extension
  only runs when a person drives Kit in this checkout. (T-034)

### Fixed

- **The microsandbox conformance suite is reliable again** (20/20 runs, was
  ~0/10). Two defects. The suite built a sandbox provider per test case, so
  parallel cases issued ~20 concurrent `msb create` calls and locked msb's
  own SQLite store — a load BONNIE never produces, because a host shares one
  provider whose mutex serialises every create. And `msb ps --all`
  intermittently reports an empty list while sandboxes are running, so the
  adapter thought a live sandbox was absent and tried to recreate it; `Open`
  now adopts a sandbox that already exists, still refusing one whose network
  policy does not match. An `msb` failure also keeps its own cause now
  instead of only the headline. (T-026)

### Known limits

Stated as plainly as the claims. Full detail in [`README.md`](README.md#limits).

- Sandboxing is opt-in. Without it, tool calls run as the host process.
- Docker isolates with namespaces, not a guest kernel. Use microsandbox when
  the threat model includes hostile code.
- microsandbox is verified on Linux with KVM only, not on macOS with Apple
  Silicon, and its network policy is fixed at create time; reattaching under
  a different policy fails with `ErrPolicyMismatch`.
- Sandbox egress is open unless a policy is set.
- **The HTTP channel carries a `Principal` but does not verify it.**
  Authenticate in front of it. The chat channels are different: each verifies
  its platform's signature — Slack, Discord, Telegram, and GitHub's
  `X-Hub-Signature-256` — and a channel without its credentials refuses to
  serve. That verifies the platform, not the person: a user ID inside a
  verified event is the platform's word.
- **Run ownership is per host, and the journal does not refuse a second
  writer.** SQLite serialises write transactions and rejects a reused
  sequence number, so two processes writing one run cannot corrupt it. That
  is journal integrity, not turn coordination: two servers that both execute
  the same run still interleave the conversation. SQLite's locking needs
  working POSIX locks, so a journal on a network filesystem is unsafe.
- Events are journal-anchored: a reconnect past the in-memory backlog is
  served from the journal, and Kit's mid-turn deltas stay live-only.
- Reclaiming the sandboxes of finished runs is a command
  (`bonnie sandbox prune`), not a background sweep.
- The mark3labs modules are publicly fetchable; authoring an agent needs Go
  on your machine, while the binary `bonnie build` produces needs nothing on
  the host.

## [0.4.0] — 2026-09-14

The configuration-is-code increment, and the journal becomes a database.
Three breaking changes land together: the manifest is gone, the root package
`bonnie` owns the serving path, and the journal is SQLite instead of one JSONL
file per run. The TUI renders assistant messages as markdown, the agent's
files are rooted in its workspace, and the defects a read-only audit found are
closed.

### The claims

Unchanged by this release, and still what BONNIE is for:

- **A run survives process death.** The conversation is journalled as it
  happens, so another process — after a crash, on another machine — resumes
  the run with the whole history, including which tools it already called, so
  a side effect is not repeated. A tool-calling step now commits as one SQLite
  transaction: whole, or absent.
- **A run parks indefinitely.** A run waiting on a person holds no process and
  no compute — the sandbox opens lazily, so a parked run costs a row in a
  database. Exit the process and answer tomorrow.
- **A run is reachable over HTTP.** `channel/http` mounts six routes and an
  NDJSON event stream that survives a reconnect and a restart; the Slack,
  Discord, and Telegram adapters carry the same durable run into a chat
  thread.

The limits are under **Known limits** below, stated as plainly. A framework
that hides its limits gets deployed into situations it cannot handle.

### Breaking changes

1. **The manifest is gone. Configuration is code.** `agent.yaml` (and
   `agent.toml`, `agent.json`) no longer exist. A tree's data lives at fixed
   paths and everything else is a Go option on `bonnie.New`, so a setting that
   does not exist is a compile error rather than a key nothing reads. See
   **Migration** below.
2. **`bonnie.New().Serve()` replaces `bonnie.Main()`.** The root package is
   new in this release and owns the serving path.
3. **The journal is SQLite.** `runtime.FileJournal` and
   `runtime.OpenFileJournal` are replaced by `runtime.SQLiteJournal` and
   `runtime.OpenSQLiteJournal`. One `<root>/journal.db` holds every run
   instead of one JSONL file per run plus a lock file per run. The driver is
   pure Go (`modernc.org/sqlite`), so BONNIE still builds and cross-compiles
   with `CGO_ENABLED=0` and `bonnie build` still ships one static binary.

**Your existing runs are migrated, not lost.** A `.bonnie` that still holds
`runs/*.jsonl` is imported the first time the new journal opens it: records
keep their sequence numbers, and each source file is renamed to
`<run>.jsonl.imported` rather than deleted. The import is idempotent.

### Added

- **The root package `github.com/mark3labs/bonnie`.** `bonnie.New().Serve()`
  is a complete agent: it reads `instructions.md`, roots the agent's files in
  `workspace/`, journals to `.bonnie`, serves the HTTP channel, and drains
  in-flight turns on a signal. The scaffolded `main.go` is now one call.

  ```go
  package main

  import "github.com/mark3labs/bonnie"

  func main() { bonnie.New().Serve() }
  ```

- **Options for everything that is not a file**, passed to `New`: `WithModel`,
  `WithSystemPrompt`, `WithSandbox`, `WithNetwork`, `WithTools`, `WithKit`,
  `WithSlack`, `WithDiscord`, `WithTelegram`, `WithChannel`, `WithWorkspace`,
  `WithInstructions`, `WithJournal`, `WithAddr`, `WithListener`,
  `WithShutdownTimeout`, and `WithAgentFactory` for a host that brings its own
  agent.
- **`Agent.Run(ctx) error`** is `Serve` without the process — no flags, no
  signal handler, no exit — for a host that already owns those.
- **The default layout as exported constants**: `DefaultInstructions`,
  `DefaultWorkspace`, `DefaultSkills`, `DefaultJournal`, `DefaultAddr`. The
  scaffold, codegen, the dev loop, and the runtime all read them, so the
  layout is defined once.
- **`bonnie.Register` / `Registered` / `Tree`.** The generated
  `bonnie_gen.go` registers the tree's tools and embedded data from `init`, so
  `main.go` never names a tool or an embed.
- `-addr` and `-model` are operator flags on every serving binary, applied
  after the options, so one binary can move port or model without a rebuild.
- Assistant messages render as **markdown** in `bonnie dev` and `bonnie chat`
  (a T-021 extension): headings, bold, lists, tables, and code blocks render
  through herald-md — the same typography stack upstream Kit's TUI uses — in
  the TUI's existing palette. Streaming text renders live, so the answer
  arrives already shaped; user messages, tool lines, and reasoning stay as
  they were, because typed text is not markdown.
- `sandbox.Imaged`, the optional interface a provider implements to report the
  image it really runs. It is what makes the image testable and the banner
  honest.
- `chat.DeliveryText` and `chat.FirstLine`: the rule for what a person sees at
  the end of a turn, which lived three times, byte for byte, in the Slack,
  Discord, and Telegram adapters.
- `TestCancelledRunContinuesInASecondRunner`: `Runner.Cancel` promises a
  cancelled run can be continued, and every durability claim needs a test that
  crosses a process boundary. This one had only a same-process `Restore`.

### Changed

- **`bonnie init`** scaffolds `main.go`, `instructions.md`, `go.mod`,
  `bonnie_gen.go`, `skills/`, `workspace/`. `--model` writes the option into
  `main.go`. `--format` and `--title` are gone.
- **`bonnie build`** names its output from the module path in `go.mod`.
- **`bonnie serve`** is the flag-only generic host, for running an agent with
  no tree. `--agent` and `--config` are gone: a tree's configuration is Go in
  its own `main.go`, so a tree is served by running it.
- **The startup banner reports the address actually bound**, so `-addr :0`
  names the real port.
- **Chat channels mount through options** rather than manifest keys. Their
  credentials still come only from the environment, and a missing one is still
  a startup error naming the variable.
- **The agent's root is now the workspace.** A tool call's relative path
  resolves inside the tree's `workspace/` (or `bonnie.WithWorkspace`) instead
  of wherever the server was started from. Serving a tree used to drop a
  model's files on the tree itself — beside `instructions.md` and `.bonnie/`,
  the journal a run's durability depends on. A sandboxed run already rooted
  everything at `/workspace`, so the two modes now agree. The banner names the
  resolved workspace. Serving without a tree is unchanged: the process's own
  directory stays the root. Note that this is a root, not a jail — an absolute
  path still escapes, which is what the sandbox is for.
- `gopkg.in/yaml.v3` and `github.com/pelletier/go-toml/v2` return to indirect
  dependencies. `go.sum` is unchanged.

#### The journal

- **A tool-calling step is one transaction.** The "torn single write" window
  the JSONL journal documented is closed, not narrowed: a step commits whole
  or is absent. `Restore`'s torn-write repair stays, because imported runs and
  third-party journals can still carry the shape.
- **Concurrent writers are safe instead of refused.** SQLite serialises write
  transactions across processes and the `(run_id, seq)` primary key makes a
  reused sequence number a constraint violation. The per-run `flock`, the
  `.lock` files, and the refusal they produced are gone.
  `runtime.ErrRunOwnedElsewhere` stays exported for journals backed by a store
  that admits one writer — `channel/http` still maps it to 409 — but the
  built-in journal never returns it. **Journal integrity is not turn
  coordination:** two servers executing the same run still interleave the
  conversation, and `SECURITY.md` says so.
- **A read of an unknown run costs nothing.** There is no per-run handle to
  create, so the growth the previous release had to fix cannot recur.
- **`FsyncInterval` is now `FsyncRelaxed`, and `WithFsyncInterval` is
  removed.** SQLite's `synchronous=NORMAL` fsyncs at write-ahead-log
  checkpoints, not on a clock, so the old name promised something the store
  cannot deliver. `WithFsync(FsyncAlways)` is still the default and still
  means every commit is on the platter.
- **A record payload that is not valid JSON is refused at write time.** The
  JSONL encoder caught this for free; a blob column does not.
- **A store written by a newer BONNIE is refused** with
  `runtime.ErrJournalSchema` rather than read with the wrong shape.
- Inspecting a run is now `sqlite3 .bonnie/journal.db "SELECT ... FROM records
  WHERE run_id = ..."` instead of `jq` over a JSONL file.
- The binary grows about **3.8 MB** stripped (measured: 77.4 → 81.1 MB,
  linux/amd64), and a **cold-cache** `go build ./...` grows about 12%
  (98 → 110 s). The driver is transpiled C, so it adds roughly 1.6 million
  generated lines to the dependency graph. Warm builds are unaffected.

### Fixed

- **A run's event stream no longer leaks goroutines when a client
  disconnects.** `Runner.StreamEvents` forwarded on an unbuffered channel, so
  a client that went away between two events left the forwarder parked on its
  send and the bus subscriber's pump parked behind it. A goroutine blocked in
  a send cannot see the unsubscribe. Every reconnect that raced an event cost
  a long-lived server two goroutines and their queued events, for the life of
  the process. Stopping a stream now releases every send it owns.
- **`--sandbox-image` reaches every backend that runs an image.**
  `--sandbox auto` built its candidates without the image, so an operator who
  named one silently got the default; `--sandbox local` accepted an image it
  cannot run and is now refused. The startup banner names the image in force.
- **Reserved runs are no longer addressable.** BONNIE keeps its address map in
  a run under `runtime.ReservedRunPrefix`. A caller who knew the prefix could
  start a turn on it through any chat transport, and `bonnie sandbox prune`
  listed it to operators. Both now refuse and filter.
- **`channel/http` caps a request body at 1 MiB**, with a 413 that names the
  limit — the webhook adapters always did. A write refused because another
  process owns the run (`ErrRunOwnedElsewhere`) now answers 409, not 500.
- **A chat-channel option can be reused.** `WithSlack`, `WithDiscord`, and
  `WithTelegram` filled their captured `Config` from the environment, and the
  fill only writes an empty field — so the first use left the credentials
  inside the option's closure and every later use skipped the environment. An
  `Option` held in a variable and passed to two agents, or an `Agent.Run`
  called twice, served the credentials read at the first call rather than the
  ones set now. Each option now copies its config per call. Guard test:
  `TestChatChannelOptionsMount`.
- **The workspace really is seeded.** `sandbox.Seeded` was written and tested
  but never called, so the configured workspace was accepted and ignored —
  what invariant 13 exists to forbid. A sandboxed run now receives its seed
  files at `/workspace`.
- `bonnie dev` watched the workspace, so the agent restarted itself for doing
  its job: a model writing a file — the ordinary case now that the workspace
  is the agent's root — tripped a rebuild that SIGTERMed the child still
  serving the turn. The workspace is the loop's output, not its input, and is
  no longer watched. Edits to instructions, tools, and `go.mod` still
  hot-reload; verified live in both directions. Guard tests:
  `TestWorkspaceIsNotWatched`, `TestWorkspaceDirIsTheRuntimeWorkspace`.
- Assistant lines longer than 100 columns were silently truncated by the old
  `MaxWidth` style: every cell past the limit was lost, on every message.
  Assistant prose now wraps at the terminal width and keeps everything —
  verified live against a real model, including a wrapped 300-character
  paragraph and the hot-reload reconnect path.
- The TUI's cursor landed below the footer once the transcript grew taller
  than the terminal: the view reported a frame-relative row, while inline mode
  moves the terminal cursor to that exact screen position, so the terminal
  clamped the move to its bottom row. The view now subtracts the rows the
  screen has scrolled past. Pinned by a test and verified in tmux at three
  window heights.

### Removed

- `runtime.FileJournal` and `runtime.OpenFileJournal`, the per-run `.lock`
  files, and `runtime.WithFsyncInterval`.
- `agent.Manifest`, `agent.Load`, `agent.LoadFile`, `agent.ParseManifestData`,
  `agent.APIVersion`, and every manifest sentinel error.
- `serve --agent`, `serve --config`, `init --format`, `init --title`,
  `build --config`.
- The generated `discoveredTools()`, `embeddedInstructions()`,
  `embeddedManifest()`, `embeddedSkills()`, and `embeddedWorkspace()` symbols,
  replaced by `bonnie.Register`.
- `EventBus.Backlog`, which had no caller in the repository.
  `Runner.StreamEvents` is the supported way to read a run's events, and it
  has been since journal-backed catch-up landed.
- **The zero-Go path.** A host with no Go toolchain can no longer serve a tree
  from data. Authoring an agent now needs Go from the first step, as it did
  from the fifth before. The binary `bonnie build` produces still needs
  nothing on the host, which is the end of the arc that matters.

### Migration

For each key in your `agent.yaml`, write the option in `main.go`:

| Manifest | `main.go` |
|---|---|
| `model:` | `bonnie.WithModel(...)` |
| `instructions:` | `bonnie.WithInstructions(...)` — or rename the file to `instructions.md` |
| `workspace:` | `bonnie.WithWorkspace(...)` — or rename the directory to `workspace/` |
| `sandbox.kind`, `sandbox.image` | `bonnie.WithSandbox(sandbox.Docker(...))` |
| `sandbox.network` | `bonnie.WithNetwork(sandbox.NetworkPolicy{...})` |
| `channels.http.addr` | `bonnie.WithAddr(...)` |
| `channels.slack` / `discord` / `telegram` | `bonnie.WithSlack(...)` / `WithDiscord(...)` / `WithTelegram(...)` |
| `title:` | the directory name — `bonnie build` reads it from `go.mod` |
| `apiVersion:` | nothing; the Go type system replaced it |

Then delete `agent.yaml` and run `bonnie build`. A tree that has no `main.go`
(the old zero-Go scaffold) gets one from `bonnie init .`, which never
overwrites what is already there.

Your journal needs no action: point the new binary at the same `.bonnie` and
the `runs/*.jsonl` files are imported on first open.

### Known limits

Stated as plainly as the claims, because a framework that hides its limits
gets deployed into situations it cannot handle.

- **Early and experimental.** Pre-1.0: the API can change without notice, and
  no release is suitable for workloads whose loss would hurt.
- **Sandboxing is opt-in.** Without it, tool calls run as the host process.
- **Docker is namespaces, not a guest kernel.** Use microsandbox when the
  threat model includes hostile code.
- **Sandbox egress is open** unless a policy is set.
- **microsandbox is verified on Linux with KVM only**, not on macOS with Apple
  Silicon. Every network policy mode is enforced, but the policy is fixed at
  create time; reattaching under a different one fails with
  `ErrPolicyMismatch`.
- **No auth verification on the HTTP channel.** It carries a `Principal`; it
  does not check one. Authenticate in front of it. The chat channels each
  verify their platform's signature, which verifies the platform, not the
  person.
- **Run ownership is per host, and the journal no longer refuses a second
  writer.** SQLite serialises write transactions and rejects a reused sequence
  number, so two processes writing one run cannot corrupt it. That is journal
  integrity, not turn coordination: two servers that both execute the same run
  still interleave the conversation. SQLite's locking also needs working POSIX
  locks, so a journal on a network filesystem is still unsafe.
- **Events are journal-anchored.** The stream replays the journal past the
  in-memory backlog, so a reconnect — even after a restart — has no gap.
  Kit's mid-turn deltas stay live-only, marked as ephemeral.
- **Reclaiming sandboxes is manual.** `bonnie sandbox prune` deletes the
  sandboxes of terminal runs; `serve` does not sweep them on its own yet.
- **Authoring needs Go.** A scaffolded module resolves `bonnie` and `kit` from
  the public proxy; the binary `bonnie build` produces needs nothing on the
  host.

## [0.3.0] — 2026-09-13

The terminal increment: `bonnie dev` and `bonnie chat` open a scrollback TUI
that streams one durable conversation — tool calls render as a spinner that
becomes a check mark with the result on the next line. Two event-stream
defects that swallowed tool calls are fixed.

### Added

- Built-in terminal TUI (T-021): `bonnie dev` opens the TUI against its
  serving child, `bonnie chat` connects the same TUI to any running HTTP
  channel. One durable conversation per address, streamed from the
  journal-cursor; a `dev` hot reload reconnects without losing the
  conversation, and `ctrl+w` cancels the running turn.
- `GET /addresses/{address}` on the HTTP channel: a read-only lookup that
  returns the run bound to an address and its journal cursor, and creates
  nothing on a miss. The TUI uses it to open the stream before the first
  message of a session.
- A tool call renders as one compact entry: a spinner while the tool works, a
  check mark when it completes, and an indented arrow with a one-line,
  Unicode-safe truncated result.

### Fixed

- Live events that share one journal anchor were dropped past the first one.
  A tool-call start, parsed call, execution, and
  result can all land on the same anchor, so the TUI lost tool calls the
  event bus held.
- A TUI that reopened an existing address learned its run ID only after the
  first turn, so tool and reasoning events of that turn never reached it.
  The startup lookup fixes the stream; guard tests cover both.

## [0.2.0] — 2026-09-13

The L2 increment: an agent is a tree, not a hand-wired library. `bonnie init`
scaffolds one; `bonnie serve --agent` serves it with no compile; `bonnie dev`
hot-reloads it; `bonnie build` graduates it into one static binary. The chat
channels move durable runs into Slack, Discord, and Telegram, and every
scaffold is now a Go module that builds against the public modules.

### Added

- Chat channels: Slack, Discord, and Telegram adapters (`channel/slack`,
  `channel/discord`, `channel/telegram`), zero new dependencies. Each
  mounts one verified webhook — Slack's v0 HMAC with a replay window,
  Discord's Ed25519, Telegram's shared secret — acknowledges inside the
  platform's deadline, runs the turn in a goroutine the handler does not
  outlive, and delivers the reply to the thread. A run that parks for human
  input posts its question into the chat, and the next message there
  resumes it. Each adapter joins the `channeltest` conformance suite.
- `channel/chat`, the shared plumbing the adapters are built on: the
  journalled address map (moved from `channel/http`), per-run turn locks,
  the `SessionRef` implementation, the dispatch rule (a reply to a parked
  run resumes it — a chat surface cannot say "this is a resume"), and the
  goroutine delivery model.
- The manifest's `channels:` keys (`channels.slack`, `channels.discord`,
  `channels.telegram`) enable the chat adapters for `bonnie serve --agent`.
  Configuration lives in the manifest; credentials live in the environment
  (`SLACK_BOT_TOKEN`, `SLACK_SIGNING_SECRET`, `DISCORD_BOT_TOKEN`,
  `DISCORD_PUBLIC_KEY`, `TELEGRAM_BOT_TOKEN`, `TELEGRAM_WEBHOOK_SECRET`),
  and a missing one is a startup error that names the variable. Secrets in
  the manifest are refused by construction: the keys do not exist.
- New rule: a chat channel verifies its caller or refuses to serve. The
  per-platform setup, the dispatch and steering rules, and what is
  deliberately not implemented are in the `channel` godoc.

### Changed

- L2 discovery, first increment (`T-017`): the agent tree is discovered
  from a manifest. `bonnie init` scaffolds a tree — `agent.yaml`,
  `instructions.md`, and the `skills/` and `workspace/` seed directories —
  as a Go module with a `main.go` that defines the default agent;
  `--tools` adds a sample tool. `bonnie serve --agent DIR` serves a
  discovered tree with no build and no toolchain: instructions from disk,
  model, sandbox, and channel bindings from the manifest. Flags override
  the manifest, and the startup banner names the source that won. Files under
  the manifest's `workspace:` are mirrored into every run's sandbox on every
  backend, and a file the model already wrote is never overwritten.
- Always a Go module (`Option A`, this release): `bonnie init` no longer
  offers a zero-Go fork. Every scaffold builds out of the box — the authored
  `main.go` reads the manifest for the model, address, and instructions and
  wires the default agent, so `go run .`, `bonnie dev`, and `bonnie build`
  converge on it. `--tools` only adds a sample tool directory; the modules
  are public, so `go mod tidy` resolves them from the proxy.
- The manifest loader (`agent/`) is strict on one code path for `agent.yaml`,
  `agent.toml`, and `agent.json`: an unknown key, an unknown `apiVersion`,
  or two manifests in one root is an error naming what is wrong. `mcp` and
  `skills` are reserved and refused until their loading stories exist.
  `serve --agent` refuses a tree that carries Go tools and names
  `bonnie build` (the codegen increment, T-018) — a partial run is never
  the answer.

### Changed

- The `bonnie` CLI is built on cobra, and its help and errors render with
  [fang](https://github.com/charmbracelet/fang). Commands, flags, and exit
  codes are unchanged; help gains styling, shell completions, and a man
  page (`bonnie man`). `--version` and `bonnie version` print the same
  version. A bare `bonnie` now prints help instead of exiting 2.

### Removed

- The depguard bans on the Charm stack (bubbletea, bubbles, huh, lipgloss,
  fang) and the "headless" invariant behind them. They were a design
  starting position, not a boundary. BONNIE ships no TUI today and none is
  planned, but importing the stack is no longer a lint failure. The
  public-Kit-SDK boundary (`kit/internal`, `charm.land/fantasy`) is
  unchanged and still enforced by `depguard` and the `boundary` CI job.

## [0.1.0] — 2026-09-12

The first release. Tagged at the state of `master` on 2026-09-12; everything
the working tree held is in the tag.

### Added

- Durable run executor (`runtime` package) built on the public Kit SDK only
- Journal-backed `kit.SessionManager` with lossless typed-message replay
- `Session.AppendStep` implements `kit.StepAppender` (Kit `v0.106.0`): a
  tool-calling step reaches the journal as one call, and
  `FileJournal.AppendStep` commits it as one buffered write and one fsync —
  the torn-write window went from "any crash between two fsyncs" to "a torn
  single Write". A cancelled context cannot drop a completed step
- `runtime.StepJournal`: an optional interface on BONNIE's own `Journal`
  seam, mirroring Kit's pattern so a host journal is not forced to implement
  the batch method. `FileJournal` and `MemoryJournal` implement it; anything
  else keeps the per-record fallback, covered by the torn-write repair
- Torn-write repair on `Restore` that drops incomplete trailing tool-calling
  steps
- `FileJournal` with JSONL format (one file per run, fsync policy configurable)
- `Runner.Cancel` to interrupt in-flight turns and `RunCancelled` state
- `Runner.Steer` for external turn control
- Events are journal-anchored and survive a reconnect past the backlog: every
  event carries the journal position it belongs to, the stream replays the
  records when the in-memory backlog has moved past the cursor, and the
  stream survives a process restart. Kit's mid-turn deltas stay live-only,
  marked as ephemeral
- `runtime.RunnerOption` and `runtime.WithEventBuffer` tune the reconnect
  backlog; a smaller buffer costs memory, not correctness
- Cross-process run ownership: the file journal takes an exclusive `flock`
  per run on first write and refuses a second writer with
  `runtime.ErrRunOwnedElsewhere` instead of letting records interleave and
  sequence numbers collide. Reads stay unlocked, so `runs list` and
  `runs show` work from any process. The lock is per host and says nothing on
  a network filesystem
- The `channeltest` package: the conformance suite a channel adapter joins
  instead of writing its own tests. The HTTP adapter is the first member. An
  unknown `TurnPolicy` is refused with `channel.ErrUnknownTurnPolicy`
  (HTTP: 400) rather than silently queueing
- microsandbox: every network policy mode is enforced. `SetNetworkPolicy`
  maps `deny-all` to `msb create --no-net` and an allow-list to
  `--net-rule allow@<host>`, verified with real egress
- `ErrPolicyMismatch`: `Open` returns it when an existing microsandbox
  carries a different network policy than the host configured, because `msb`
  fixes policy at create time and a silent reattach would run under the old
  rules
- The sandbox lifecycle is journalled: a sandbox that opens for a run writes
  a `RecordSandbox` naming the backend and the sandbox. `bonnie runs show`
  prints it in the timeline. A resumed run whose workspace was pruned gets a
  note in its conversation — never an empty workspace in silence.
  `bonnie sandbox prune [--dry-run]` deletes the sandboxes of terminal runs
- Provider capabilities behind optional interfaces, mirroring Kit's pattern:
  `sandbox.ExistenceChecker` and `sandbox.RunDeleter`. All three built-in
  backends implement both
- The live suites default to `opencode/kimi-k2.5` (`BONNIE_TEST_MODEL`
  still overrides)
- Nix flake: `packages.bonnie`, `packages.microsandbox`, `apps.msb`,
  `overlays.default`, and a `devShells.default` with Go 1.27, `golangci-lint`,
  `goreleaser`, and the microsandbox CLI. The `bonnie` Nix package wraps the
  binary so `msb` is on its PATH
- HTTP channel with six routes:
  - `POST /runs` — start a new run
  - `GET /runs/{id}` — fetch run state
  - `POST /runs/{id}` — send a message to a run
  - `POST /runs/{id}/respond` — answer a suspension
  - `POST /runs/{id}/cancel` — cancel a run
  - `GET /runs/{id}/stream` — NDJSON event stream with cursor support
- `bonnie` CLI with:
  - `serve` — mount the HTTP channel
  - `runs list` — show runs filtered by state
  - `runs show` — inspect run timeline, including the sandbox records
  - `sandbox prune` — reclaim the sandboxes of finished runs
- `AskTool` and `ApprovalTool` for human-in-the-loop workflows
- Live-model integration suites (behind the `integration` build tag), for the
  runtime and the sandbox
- Conformance suites a new implementation joins instead of writing its own
  tests: the journal suite (`memory` + `file`), the sandbox suite (18 cases
  per backend), and the channel suite
- `sandbox` package: isolated tool execution with `Local`, `Docker`, and
  `Microsandbox` backends, all CLI-driven and adding no dependency
- `sandbox.Agent` wires a sandboxed tool set into a `runtime.AgentFactory`;
  the sandbox opens lazily, so a parked run holds no compute
- `bonnie serve --sandbox` selects a backend from the CLI

### Known limits

Stated as plainly as the claims, because a framework that hides its limits
gets deployed into situations it cannot handle.

- Sandboxing is opt-in. Without it, tool calls run as the host process.
- Docker isolates with namespaces, not a guest kernel. Use microsandbox when
  the threat model includes hostile code.
- Sandbox egress is open unless a policy is set.
- microsandbox is verified on Linux with KVM only, not on macOS with Apple
  Silicon, and its network policy is fixed at create time.
- The HTTP channel carries a `Principal` but does not verify it.
- Run ownership is enforced per host with a `flock` per run; a shared network
  filesystem or a second writer still needs one owner in front.
- Events are journal-anchored: a reconnect past the in-memory backlog is
  served from the journal, and Kit's mid-turn deltas stay live-only.
- Reclaiming the sandboxes of finished runs is a command, not a background
  sweep.

---

[0.9.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.9.0
[0.8.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.8.0
[0.7.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.7.0
[0.6.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.6.0
[0.5.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.5.0
[0.4.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.4.0
[0.3.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.3.0
[0.2.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.2.0
[0.1.0]: https://github.com/mark3labs/bonnie/releases/tag/v0.1.0
