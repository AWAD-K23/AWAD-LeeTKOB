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

This is a lab-scoped cumulative SLO, not a rolling fleet-wide error-budget burn
alert. Finishing late alone never resolves it; the timely denominator must
restore the target.

## Regression-first checkpoints

- `8e10b60`: access/payload/dashboard contract failed RED with missing route.
- `d2cb7aa`: provider outcome regression failed RED (success/timeout incorrectly
  categorized); correlation/privacy assertions added. The selector page is
  allowed for a TA's own labs; the cross-class regression targets the data route.

Additional coverage checks SLO equality/transition deduplication, durable
HTTP→worker parent links, no payload fields, and one span completion.
`e56c363` adds the exact 60-second completed boundary and duplicate-poll
characterization test; it does not change the runtime instrumented SHA.

## Evidence procedure

`scripts/pa5-c3-evidence.cjs` requires private role credentials and trusted WSL
worker wrappers. It creates a fresh lab, submits through the UI, keeps the
consumer stopped until the actual SLO alert fires, then runs a real restricted
worker. One late completion remains a breach. Nineteen sequential timely real
results restore 95% for a 20-result scoped drill; this is not a load burst and
not a second C2/Publish rehearsal.

Provider calls remained OFF. Fake-provider regressions are not real-provider
verification. Actual tested SHA and outcomes are recorded in the run artifacts.

### Completed local C3 rehearsal

On Dec 20, 2026, the exact instrumentation source SHA `8064bf173bcd4550d4b33c23dfb8fc635e80e8d2`
ran in the isolated stack. The first clean lab had no pre-seeded outcomes. Its
pending submission caused the actual 60-second alert to FIRE at 1/1; running
the trusted restricted worker produced an Accepted result after the target, and
the alert stayed FIRING. The real sandbox/rules trace records the banned
`printf` hard-rule finding, the unresolved model-backed constraint and
`model.stage=skipped_disabled`.

Nineteen subsequent sequential browser submissions each completed Accepted
within the 60-second per-result bound. The persisted denominator became 20 with
one late result (95% timely), and the alert transitioned to RESOLVED. Read-only
PostgreSQL reconciliation found 20 submissions, 20 results, all Accepted, zero
`model_calls` rows, zero charged microUSD, and two alert rows (FIRING then
RESOLVED). Dashboard shows model disabled, zero calls/tokens/cost and queue
depth zero. This is a successful scoped local/model-off rehearsal, not a
provider-backed or autonomous production monitoring claim.

The full capture is under [`evidence/c3/`](evidence/c3/README.md), including the
first retained TLE attempt, firing/resolved screenshots, durable trace, worker
logs, dashboard JSON and DB ledger reconciliation. Only the exact C3 recovery
worker PID was stopped; the reused API/web/PostgreSQL services were left up.

### Reproduce without credentials in Git

1. Build the exact candidate API/worker and apply migration 00012 to the existing
   isolated project; do not modify the shared/public deployment. Reuse the
   sandbox image audited by the earlier run (sandbox policy is unchanged).
2. Provision throwaway admin, assigned TA and student using `cmd/create-user`.
   Supply `C3_CREDENTIALS` pointing to a private JSON file:
   `{ "admin": "<email>", "ta": "<email>", "student": "<email>",
   "password": "<throwaway-password>" }`.
3. Ensure no other consumer is processing that isolated database. Provide
   `C3_WORKER_ONCE` and `C3_WORKER_START`, WSL paths to trusted shell wrappers.
   Both load only the isolated worker database configuration, set `MODEL_OFF=1`,
   unset `MODEL_API_KEY`, and set the audited `SANDBOX_IMAGE`. The first runs the
   new worker with `--once`; the second launches it under a local supervisor or
   `nohup`, retaining its PID and JSON stderr log for precise cleanup.
4. Run `node scripts/pa5-c3-evidence.cjs` with `C3_BASE_URL`, `C3_SHA` and the
   three private path environment variables above set in that shell.
   Intake uses actual browser controls; authenticated setup/read-only queries
   are not represented as UI clicks.
5. Stop only the recorded recovery-worker PID afterward. API/web/PostgreSQL
   remain the reused isolated stack; do not delete persistent data.

The first-job delay and sequential recovery cohort take several minutes.
Browser polling is the active alert evaluator in this drill; its retained
history is not evidence of an independently deployed monitor.

## Known local implementation limits

- Retention and production monitor supervision must be configured before release.
  The dashboard returns at most the latest 1,000 lab spans / 100 alert events;
  raw JSON logs and PostgreSQL preserve older telemetry until operator retention.
- HTTP counters include a labeled anonymous/global aggregate alongside this
  lab's identified traffic. Monitoring GETs count as traffic; they are not
  silently removed to make a rate look smaller.
- `telemetry_budgets` is the last worker-observed cap/mode, not independent proof
  of a provider account's spending limit. Until a worker observes it, it is NULL.
- Unknown usage retains the existing full model reservation; displayed known
  call costs and reserved/charged ledger totals are distinct.
- The provider adapter's monetary amount is the existing standard-price estimate
  from provider-reported tokens, not an invoice. Tokens/request IDs may be
  observed on a real call; no such call is made by this local package.
- Monotonic durations are local-process measurements. Persisted receipt-to-result
  SLO and queue wait necessarily use database/wall-clock timestamps.
- No new span endpoint exposes a stored prompt or arbitrary SQL, and no public
  access is claimed by a successful localhost screenshot.

## First live failure retained

The first C3 drill's normal two-header C++ program returned a real wall-limit
TLE on submission `79e43d17-4814-4422-9fbd-fb39e43854b6`. The worker trace shows
the sandbox run and result storage; no rules/provider success is claimed for
that path. The alert genuinely fired for that lab. The fixture retry below
completed the requested separate successful local drill; it did not overwrite
or reclassify this failed attempt.

Afterward, WSL reported load 50.35 on 8 CPUs with the rehearsal API/PostgreSQL
essentially idle. This supports host contention as a contributor but is not a
measurement of the exact failed compiler's CPU consumption. No unrelated
process was stopped and no sandbox limit was raised.

The retry changes only the new lab/program fixture: `<cstdio>`, sorting two
integers and genuinely calling a banned `printf`, plus an unresolved semantic
constraint with the model off. It avoids the heavier standard-library headers
without changing the application's compile/execute policy. The original
failure, alert snapshot, trace and host diagnostic remain under
[`evidence/c3/first-attempt/`](evidence/c3/first-attempt/) and
[`first-host-diagnostic.txt`](evidence/c3/first-host-diagnostic.txt).
