# C3 local implementation ledger

Starting handoff: `2aeac8ba92498d8092afa69efe2edd045ea4c4cb`.
Previous C2/load artifacts remain unchanged.

## Mapping and smallest coherent change

| C3 requirement | Before | Implementation |
|---|---|---|
| One submission ID across intake/queue/worker | PostgreSQL joins only; uncorrelated console logs | Submission UUID is durable trace ID; fixed-column `telemetry_spans` plus payload-free JSON logs |
| Sandbox and hard-rule durations | No submission context | Go context propagates parent/span IDs into actual runner; `sandbox.run`, `sandbox.analyze`, `judge`, `rules` |
| Provider stage and call metadata | Private audit contained request/response payload | Explicit `model.stage` skip reason; per-call safe metadata spans and metadata-only new audit rows; no code/prompt/response in telemetry |
| Request rate/errors | Client-only | Five-minute scoped HTTP counters, with anonymous/global count scope labeled; no raw URLs or request values |
| Queue depth/oldest age | External observer | Scoped PostgreSQL metrics in authenticated dashboard |
| Judge time | Receipt-to-result only | Monotonic pure-judge duration distribution; worker pipeline span separately includes rules/model/store |
| Model count/latency/errors/timeouts/tokens/cost | Ledger only, no dashboard | Safe provider span aggregate; unknown usage and reservations remain explicit |
| Unsure share | Stored findings only | Scoped stored-finding share |
| Spend versus cap | Ledger only | Persisted observed worker cap/model-enabled setting plus reserved/charged totals |
| SLO and firing alert | Older external oldest-job warning was NOT same SLO | Durable, scoped 95%-within-60s alert transitions, serialized per lab; dashboard or monitor polling evaluates |

No new tracing stack, collector, agent or paid service. PostgreSQL stores spans;
the rubric explicitly allows pages built by the team. `/api/observability`
provides a TA-authenticated lab selector and trace filter. The JSON route checks
assignment server-side. Student access and cross-class TA access are denied.
The page uses `textContent` for all dynamic data.

## Timing / security boundaries

In-process durations use the unmodified `time.Now()` value and `time.Since`.
UTC conversion is only for timestamp serialization, including the provider
audit. Cross-process queue age/wait is necessarily derived from persisted wall
timestamps and is explicitly labeled `queue.wait.wall`; it is not a monotonic
process duration.

Telemetry schema has no arbitrary payload map, request body, headers, source,
evidence, prompt, private tests, account identity or error detail. New model
audit rows store metadata only; historical private audit rows are not exported
by the dashboard. No sandbox argument/environment/isolation was relaxed.

Telemetry writes are bounded and best-effort: a collector failure produces a
sanitized persistence-error log, not a grade change. Missing telemetry must not
be mistaken for a complete trace. Retention/rotation and production supervision
remain operator work; this local implementation does not claim infinite storage.

## SLO semantics

Scope: all submissions in the selected lab. A completed result is eligible
immediately; unfinished submissions become eligible after 60s. A completed
duration strictly greater than 60s or an eligible unfinished submission is a
breach. FIRE when breached/eligible >5%; RESOLVE at <=5%. No minimum-sample
exemption masks an actual overdue job. Repeated polls do not duplicate state
transitions.

Evaluation requires the authenticated dashboard or included monitor to run;
there is no autonomous production scheduler/notification integration claimed.
The previous 80-student run remains a 15-minute throughput PASS and a proposed
60-second SLO FAIL. It is not rerun by this package.

## Regression-first checkpoints

- `8e10b60`: access/payload/dashboard contract failed RED with missing route.
- `d2cb7aa`: provider outcome regression failed RED (success/timeout incorrectly
  categorized); correlation/privacy assertions added. The selector page is
  allowed for a TA's own labs; the cross-class regression targets the data route.

Additional coverage checks SLO equality/transition deduplication, durable
HTTP→worker parent links, no payload fields, and one span completion.

## Evidence procedure

`scripts/pa5-c3-evidence.cjs` requires private role credentials and trusted WSL
worker wrappers. It creates a fresh lab, submits through the UI, keeps the
consumer stopped until the actual SLO alert fires, then runs a real restricted
worker. One late completion remains a breach. Nineteen sequential timely real
results restore 95% for a 20-result scoped drill; this is not a load burst and
not a second C2/Publish rehearsal.

Provider calls remain OFF. Fake-provider regressions are not real-provider
verification. Actual tested SHA and outcomes are recorded beside the run
artifacts when the rehearsal completes.
