# PA5 load results — local, model off

Candidate product SHA: `a32286d38d579cd25ba97a83f06380f0116fe74f`.

## Verified before live load

`node --test load/run.test.mjs` passed on Dec 20: three distinct mock accounts,
three stable distinct keys, three submissions/final observations, zero duplicate
response IDs and zero 5xx. **This is a harness protocol test, not C4 load evidence.**

## Live result — PASS for the local model-off throughput slice

**Dec 20, 2026, 18:25:15 to 18:32:42 Vietnam time** (11:25:15–11:32:42 UTC).
Authentication began 11:24:23Z and finished before the timed submission burst.
URL `http://localhost:18089`; exact product SHA above. Existing isolated Ubuntu
WSL Compose project `pa5c2-1797738300-249317`, PostgreSQL 17, **one API and two
real host workers**. The load driver itself ran in its built Docker container
with network access, private environment credentials and **no mounts**.

| Measurement | Observed value |
|---|---:|
| Distinct students / submission requests | 80 / 80 |
| First-to-last client dispatch | 117 ms |
| First-to-last DB receipt | 442.107 ms |
| Accepted intake responses | 80 × HTTP 201 |
| Final judge results within 15 min | 80 / 80, all Accepted |
| HTTP 5xx (login, submit and polling) | 0 |
| Duplicate client result IDs | 0 |
| DB submissions / jobs / judge results | 80 / 80 / 80 |
| Duplicate jobs / retried jobs | 0 / 0 |
| Real hard-rule violations stored | 80 |
| Request p50 / p95 | 1,463 / 2,003 ms |
| Submit-to-observed-final p50 / p95 | 250,753 / 429,744 ms |
| Last final observed / queue drained | 446,782 ms (7m26.782s) after burst start |
| Provider calls / charged ledger cost | 0 / 0 microUSD (`MODEL_OFF=1`) |

Client timing includes the polling interval and is not pure worker service time.
`model_calls=0` is confirmed by the server ledger, not inferred from Accepted.
No provider was contacted; a zero ledger charge is not a production cost estimate.

### Smoke first and first bottleneck

Before the burst, one worker processed a separate three-student lab:
3/3 Accepted, 3/3 real hard-rule violations, zero 5xx/duplicates, observed drain
40.512s. Its final p50/p95 were 32.431/40.508s. Read-only database reconciliation
confirmed 3 submissions/jobs/results, no retries and no model calls.

The first visible bottleneck was **serial sandbox judging capacity**, not intake:
the one-worker smoke drained only three jobs in 40.5s. Extrapolating that
throughput to 80 suggested a risk of exceeding 900s; that is a projection, **not
a measured failed 80-student baseline**. A second host worker was started before
the burst, using the existing SKIP LOCKED/lease protocol. No product-code
optimisation or relaxed sandbox policy was needed.

During the burst the queue reached 80 unfinished jobs; the retained screenshot
shows 74 pending and 2 processing while intake had already completed. This is
evidence of worker-service capacity pressure. We did **not** isolate host CPU,
memory or provider saturation: unrelated services share this machine, so no
specific hardware saturation claim is made. No model rate-limit bottleneck was
tested.

### Raw artifacts

- [Smoke client output](evidence/smoke.json), [smoke DB counts](evidence/smoke-database.json).
- [Full 80-student output](evidence/burst.json), [burst DB counts](evidence/burst-database.json).
- [During-run dashboard screenshot](evidence/dashboard.png) and [HTML snapshot](evidence/dashboard.html).
- [Queue/oldest-age samples](../docs/PA5/evidence/observability/queue.jsonl),
  [warning state history](../docs/PA5/evidence/observability/alerts.jsonl).
- [Actual sandbox create settings](../docs/PA5/evidence/observability/sandbox.jsonl);
  non-root, network none, 256MiB, 32 PIDs, read-only root, cap-drop ALL,
  no-new-privileges, tmpfs only, no host binds, no model key.

The dashboard includes five completed earlier rehearsal jobs in its cumulative
counter; the isolated burst's exact 80 are reconciled separately in its DB
artifact. Do not equate that cumulative counter with the burst-only count.

`MODEL_OFF=1` makes hard-rule/local throughput evidence **partial** for the
public/provider-backed rubric scenario. It does not demonstrate provider latency,
rate limiting, semantic accuracy, or production budget exhaustion.

## Reproduce

See [`PA5.md`](../PA5.md#load-command). Run a small live smoke first with a
separate lab and `COUNT=3`; do not count smoke submissions in the burst result.
Use one API process because its current Publish receipt barrier is process-local.

## Dashboard/telemetry caveat

The candidate has no complete rubric dashboard; external local queue samples
cannot be presented as end-to-end distributed traces or verified model signals.
See [inventory](../docs/PA5/OBSERVABILITY-INVENTORY.md).
The proposed 95%-within-60s SLO was **not met** by this burst (p95 429.744s).
Passing C4's 15-minute bound does not imply that SLO passed.

## Commands and release boundary

Harness protocol: `node --test load/run.test.mjs`.
Build: `docker build -t leetkob-load:pa5-local load`.
The local driver used `docker run --rm --network host` with the environment keys
listed in `PA5.md`; host networking only let the load generator reach the local
loopback service. A public rerun can use the default container network and
`BASE_URL` set to the verified public origin. Student sandboxes always used
`--network none`.

Operational concurrency changed from one worker for smoke to two before burst;
their PIDs were recorded and only those workers were stopped afterward. API/web
source remained the archived `a32286d`; the reused stack/database remains up.
No paid/provider-backed/public-deployment 80-student result or green tag CI is
claimed.
