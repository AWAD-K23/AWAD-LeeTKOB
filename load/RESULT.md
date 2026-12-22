# PA5 load results

## Public run 4 — 22 Dec 2026, on the submitted tag `pa5` = `93d78af` (headline result)

| | |
|---|---|
| When | 22 Dec, about 05:16–05:24 UTC (12:16–12:24 ICT) |
| URL | https://leetkob-awad-k23.japaneast.cloudapp.azure.com |
| Commit | **`93d78af` = tag `pa5`** (served by `GET /api/version`; tag CI run 50965770510 green) |
| Lab | `402b1ad2-e1c5-4af2-8e5a-a9313c74a106`, created by the script as `pa5-load-ta` |
| Workers / model / sandbox | 2 / `gemini-3.5-flash-lite`, on, lab cap US$2 / not relaxed |

Same script, image and command as run 3 ([full JSON](evidence/public-run4-80.json)).

| Measurement | Run 4 | Run 3, for comparison |
|---|---:|---:|
| Accepted (HTTP 201), first attempt | 80 of 80 | 80 of 80 |
| Reached a final judge result | **80 of 80** | 80 of 80 |
| Failed / HTTP 5xx / created twice | 0 / 0 / 0 | 0 / 0 / 0 |
| Spread of the 80 sends | 14 ms | 14 ms |
| Submit → judge result, p50 / p95 | 235.4 s / **445.8 s** | 202.1 s / 381.7 s |
| Queue drained (seen by the script) | **7 min 46 s** | 6 min 41 s |
| Submissions that reached the model | 80 | 80 |
| Model calls / errors / timeouts | 160 / 0 / 0 | 160 / 0 / 0 |
| Model cost | **US$0.0761** | US$0.0678 |
| SLO alert | FIRING, stored 05:17:43.234 UTC | FIRING, stored 16:42:07.263 UTC |

**Dashboard during the run:** [queue depth 68, SLO FIRING](evidence/public-run4-dashboard-1.jpg) and
[one minute later](evidence/public-run4-dashboard-2.jpg). "Observed" is the PC's clock, which is fast.

**What saturated first** is still the 5 s model pacing per worker: `model.stage` is 7.2 s of a typical
10.1 s job, and only about 1 s of each call is the provider.

**Why it was 16% slower than run 3:** 18 of the 80 judgements took over 4 s (none did in run 3),
because starting a sandbox container sometimes took 3–6 s instead of 1 s. The typical job was as fast
as before. CPU was no higher (about 22%) and the VM had burst credits left, so neither was the limit.
Disk latency was about 3 ms in several of those minutes against 0.5 ms in run 3, with no more disk
traffic, so the likely cause is slower cloud storage. We have not proven it: some slow judgements fall
in minutes with normal latency ([numbers](evidence/public-run4-stages.txt)). Expect the graders' run
to land between about 6 min 40 s and 8 min; the limit is 15.

## Public run 3 — 21 Dec 2026, on `8bc0a9e`

> `8bc0a9e` was the tag `pa5` when this ran. On 22 Dec the tag moved to `93d78af`, which adds only
> PR #36: `backend/internal/api/review.go` (evidence of a TA "pass" decision) and its test. Submitting,
> judging, the queue and the model path are unchanged; run 4 repeats the test on `93d78af`.

| | |
|---|---|
| When (server clock, UTC) | 80 receipts 16:41:02.310–16:41:03.000; last judge result 16:47:42.624 |
| When (Vietnam time) | 23:41:02 to 23:47:43 ICT |
| URL | https://leetkob-awad-k23.japaneast.cloudapp.azure.com |
| Commit | **`8bc0a9e`**, tag `pa5` at the time (served by `GET /api/version`; tag CI run 50846767625 green) |
| Lab | `2c176eea-42ce-4c1f-afec-e8a078dec4ff`, created by the script as `pa5-load-ta` |
| Workers | 2 (`leetkob-worker@1`, `@2`) |
| Model | `gemini-3.5-flash-lite`, on; lab cap US$2 |
| Sandbox | unchanged (not relaxed for the test) |

Command: as in [`PA5.md` §4](../PA5.md), image built from `load/` at `8bc0a9e`, no mounts.

### Script output ([full JSON](evidence/public-run3-80.json)), checked against the server ledger ([read-only SQL and output](evidence/public-run3-ledger.txt))

| Measurement | Result |
|---|---:|
| Distinct students / submissions sent | 80 / 80 |
| Spread of the 80 sends (client) / of the 80 receipts (server) | 14 ms / 690 ms |
| Accepted (HTTP 201), first attempt | 80 (no 429, no retry) |
| Failed / HTTP 5xx / created twice | 0 / 0 / 0 (80 submissions, 80 jobs, all `completed`) |
| Reached a final judge result | 80 / 80 |
| Submit → judge result, p50 / p95 (client, includes polling) | 202.1 s / 381.7 s |
| Queue drained (first receipt → last result, server) | **6 min 40.3 s** |
| Submissions that reached the model | 80 (script, read from the server; ledger agrees) |
| Model calls / errors / timeouts | 160 / 0 / 0 (2 per submission) |
| Model cost, measured from usage | **US$0.0678** (122,080 input + 12,445 output tokens) |
| Model constraint / hard rule | 80 `violation` / 80 `violation`; 0 `unsure` |
| VM during the run ([samples every 5 s](evidence/public-run3-vm-samples.txt)) | CPU average 27%, peak 72%; memory peak 1,587 of 3,893 MiB |
| SLO (95% within 60 s) | **FIRING** at 16:42:07.263 UTC (68 of 80), 5 s after the first submissions passed 60 s |

**Alert and log line match:** the stored transition (`telemetry_alerts` id 3, 16:42:07.263) and
the API's `slo.alert` log line (`"level":"warn"`, 16:42:07.279) are both in the
[ledger file](evidence/public-run3-ledger.txt). The dashboard was open during the run, so this
transition may have come from a page refresh rather than the 30 s timer; either path stores and
logs it the same way.

**Dashboard during the run:** [metrics, queue depth 58, SLO FIRING](evidence/public-run3-dashboard-1.jpg)
and [alert history and spans](evidence/public-run3-dashboard-2.jpg). The browser's "Observed"
time is this PC's clock, 1 min 45 s fast.

**What saturated first** is unchanged from run 2 (same code path): the 5 s model pacing per
worker; CPU and memory had room. Run 3 repeats run 2 within a second of drain time, on the
same submit, judge and model code the graders run, so we expect their run to land close to it.

## Public run 1 — 21 Dec 2026, one worker, model on

| | |
|---|---|
| When (server clock, UTC) | 80 receipts 10:17:04.868–10:17:05.520; last judge result 10:28:43.784 |
| When (Vietnam time) | 17:17:05 to 17:28:44 ICT |
| URL | https://leetkob-awad-k23.japaneast.cloudapp.azure.com |
| Commit | `abefb73` (tag `pa5`, served by `GET /api/version`) |
| Lab | `e8522a8f-76dd-4386-8b0c-40496e3ce054`, created by the script as `pa5-load-ta` |
| Workers | 1 (`leetkob-worker.service`, as deployed) |
| Model | `gemini-3.5-flash-lite`, on; lab cap US$2 (`MODEL_LAB_BUDGET_MICRO_USD=2000000`) |
| Sandbox | unchanged from `pa5` (not relaxed for the test) |

Command (no mounts, network only; credentials from the private environment, never committed):

```sh
docker build -t leetkob-load:pa5 load
docker run --rm -e BASE_URL -e TA_EMAIL -e TA_PASSWORD -e STUDENTS_JSON \
  -e CANDIDATE_SHA -e MODEL_MODE leetkob-load:pa5 > public-run-80.json
```

**Clock note.** The PC that ran the container was 1 min 45 s fast (checked against the server's
and Google's `Date` headers at 10:21:37 UTC). `startedAt`/`finishedAt` in the script output are
that PC's clock; every time in this file is the server's. Durations are not affected.

### Script output ([full JSON](evidence/public-run-80.json)), checked against the server ledger ([read-only SQL and output](evidence/public-run-80-ledger.txt))

| Measurement | Result |
|---|---:|
| Distinct students / submissions sent | 80 / 80 |
| Spread of the 80 sends (client) / of the 80 receipts (server) | 13 ms / 652 ms |
| Accepted (HTTP 201), first attempt | 80 (no 429, no retry) |
| Failed, and with what status | 0 |
| HTTP 5xx | 0 |
| Created twice | 0 (80 submissions from 80 students in the DB; 80 jobs, all `completed`) |
| Reached a final judge result | 80 / 80, all `Accepted` |
| Submit → judge result, p50 / p95 (client, includes 2 s polling) | 340.3 s / 659.8 s |
| Queue drained (first receipt → last result, server) | 11 min 38.9 s |
| Submissions that reached the model | 80 (server ledger) |
| Model calls / errors / timeouts | 140 / 0 / 0 (20 submissions: 1 call; 60: a second call to confirm a found violation) |
| Model cost, measured from usage | **US$0.0704** for the lab (97,020 input + 16,498 output tokens), about US$0.00088 per submission |
| Pure judge time per submission (sandbox span) p50 / p95 | 1.69 s / 1.75 s |
| Hard rule (`std::sort` banned) | 80 / 80 `violation` |
| Model constraint (descriptive names) | 43 `violation`, 37 `unsure` |
| SLO (95% within 60 s) | **FIRING** at 10:20:22 UTC (73 of 80 late) — alert history in the screenshot |

The script's own `submissionsReachingModel` printed **19**, which is wrong: it counted
`provider.call` spans among the newest 1,000 spans the telemetry endpoint returns, and 80
students polling every 2 s pushed the older spans out. The server ledger says 80. See *Changes*.

### Dashboard during the run

[Dashboard at ~10:21:16 UTC](evidence/public-run-dashboard-1.jpg) (queue depth 51, oldest job
250 s, 50 model calls, 0 errors, SLO FIRING) and
[alert history and correlated spans](evidence/public-run-dashboard-2.jpg). The browser's
"Observed" time in the screenshot is the fast PC clock (+1 min 45 s).

### What saturated first

**The single judge worker.** Intake was never the limit: all 80 were accepted within 652 ms
(request p95 961 ms) and the queue held them durably. The one worker then processed them one
at a time: 80 results in 698.9 s is **8.7 s per submission**, of which the sandbox judge is
1.7 s, the hard-rule scan 0.8 s and the model stage 6.2 s. (This first write-up blamed the
remainder on sandbox start-up; the per-stage spans in run 2 show it is a 5 s pacing wait inside the
model stage — see *What saturated first, measured per stage* below.) The model was not the limit: 0 errors, 0 timeouts, no 429, and
3.5% of the lab cap used. **CPU and memory on the VM were not sampled during this run**, so we
make no claim about them; run 2 samples them.

### Why 37 model verdicts are `unsure`

Every unsure verdict has the reason `Model evidence did not match submitted code.` The
guardrail in `backend/internal/semantic/check.go:252` accepts evidence only if the quoted text
equals the whole submitted line, and the test program is written on a single line, so a partial
quote fails. Per submission (ledger): 20 had one call whose evidence failed, so the verdict
became `unsure` at once; 60 had a valid violation on the first call and a second call to confirm
it (`confirmViolations`, `check.go:160`), of which 43 were confirmed and 17 became `unsure`
because the confirming answer's evidence failed. 20 + 17 = 37. That is the guardrail doing its
job (unsure goes to TA review), not the cost cap. It does mean the 46% unsure share on this
constraint reflects the unrealistic one-line test program rather than real student code.

### Changes because of run 1

- [`935f79b`](https://github.com/AWAD-K23/AWAD-LeeTKOB/commit/935f79b) — two judging workers
  (`leetkob-worker@.service`, `WORKERS=2` in `deploy/vm-bootstrap.sh`), because the single worker
  saturated first.
- [`870bf17`](https://github.com/AWAD-K23/AWAD-LeeTKOB/commit/870bf17) (failing test) and
  [`9a96a79`](https://github.com/AWAD-K23/AWAD-LeeTKOB/commit/9a96a79) — `modelCalls.submissions`
  on the dashboard, because the script reported 19 instead of 80.
- [`ffd2c5f`](https://github.com/AWAD-K23/AWAD-LeeTKOB/commit/ffd2c5f) — the script reads that
  count, and its default program spans several lines.
- All merged in PR #32 (`14bef71`), CI run 50782947352 green (gates, sandbox, e2e, live-eval,
  secret-history).

## Public run 2 — 21 Dec 2026, two workers, model on

| | |
|---|---|
| When (server clock, UTC) | 80 receipts 10:56:17.647–10:56:18.304; last judge result 11:02:57.564 |
| When (Vietnam time) | 17:56:18 to 18:02:58 ICT |
| Commit | `14bef71` (PR #32 merge; served by `GET /api/version`) |
| Lab | `70582d58-755f-4522-ae63-3f685cf8feb4`, created by the script |
| Workers | 2 (`leetkob-worker@1`, `@2`) |
| Same command, model, cap and sandbox as run 1 | `CANDIDATE_SHA=14bef71` |

[Script output](evidence/public-run2-80.json) · [server ledger and per-stage spans, read-only](evidence/public-run2-ledger.txt) ·
[VM samples every 5 s](evidence/public-run2-vm-samples.txt) ·
dashboard during the run: [metrics](evidence/public-run2-dashboard-1.jpg), [alert history and spans](evidence/public-run2-dashboard-2.jpg)

| Measurement | Run 1 (1 worker) | Run 2 (2 workers) |
|---|---:|---:|
| Accepted / final judge result | 80 / 80 | 80 / 80 |
| Failed / 5xx / created twice / retries | 0 / 0 / 0 / 0 | 0 / 0 / 0 / 0 |
| Send spread (client) / receipt spread (server) | 13 ms / 652 ms | 13 ms / 657 ms |
| Submit → result p50 / p95 (client, 2 s polling) | 340.3 s / 659.8 s | **200.7 s / 381.1 s** |
| Queue drained (first receipt → last result, server) | 11 min 38.9 s | **6 min 39.9 s** |
| Submissions reaching the model / model calls | 80 / 140 | 80 / 160 (every submission: find + confirm) |
| Model errors / timeouts / 429 | 0 / 0 / 0 | 0 / 0 / 0 |
| Model cost, measured | US$0.0704 | US$0.0747 (122,080 in + 15,197 out tokens) |
| Model constraint: violation / unsure | 43 / 37 | **80 / 0** |
| SLO alert | FIRING 10:20:22 | FIRING 10:57:21 |
| VM CPU busy avg / max; memory used max | not sampled | 27% / 72%; 1,545 of 3,893 MiB |

Run 2 used the multi-line program, so the drop in unsure verdicts comes from the program, not
from the worker count.

### What saturated first, measured per stage (server spans, averages)

| Stage per job | Run 1 | Run 2 |
|---|---:|---:|
| `worker.process` (whole job) | 8.7 s | 10.0 s |
| `model.stage` | 6.2 s | **7.0 s** |
| of which `provider.call` (sum of calls) | 1.4 s (1.75 × 0.78 s) | 1.4 s (2 × 0.69 s) |
| `judge` (sandbox: compile + tests) | 1.7 s | 2.0 s |
| `rules` (sandbox analysis) | 0.8 s | 0.9 s |

**Our own model pacing, not hardware and not the provider.** `backend/internal/semantic/rate.go`
(`fdfb8c6`, 22 Nov) waits 5 s between request starts in each worker process, written for a
15 requests/minute quota. Each submission makes two calls (find, then confirm the violation), so
every job waits about 5 s between them: ~5.6 s of the 7.0 s model stage is waiting, not calling.
CPU averaged 27% and memory stayed under 40% during run 2; the provider returned no error or 429.

Two workers helped because each process has its own limiter, which also means the combined rate
rose to about 24 requests/minute (160 calls in 6 min 40 s). The limiter's comment warns that
separate processes need coordinated limits; this was missed when the second worker was added.
No call failed, and the quota explains why: AI Studio (21 Dec, project "AWAD-Leetkob Project",
screenshot `evidence/gemini-rate-limits.png`) shows **4,000 RPM, 4M TPM and 150,000 RPD** for
`gemini-3.5-flash-lite`, with a 28-day peak of **26 RPM**, most likely run 2. The 15 RPM in `rate.go`'s comment was
the account's quota when the limiter was written (22 Nov) and is now out of date; two workers use well
under 1% of the current limit.

Decision for the marking window: **keep two workers and the 5 s limiter as they are.** Run 2
finishes 80 submissions in 6 min 40 s, more than 8 minutes inside the 15-minute bar, and changing
the model path two days before the deadline would need another public run to prove it.

Next change, not made before the deadline: derive the limiter interval from configuration
(quota and worker count) instead of the hard-coded 5 s, so the model stage stops waiting
~5.6 s per job; with that, the next bottleneck should be the sandbox (judge + rules, ~2.9 s per job).

## Earlier local rehearsal — 20 Dec, model off (kept as history)

Candidate product SHA: `a32286d38d579cd25ba97a83f06380f0116fe74f`.

### Verified before live load

`node --test load/run.test.mjs` passed on Dec 20: three distinct mock accounts,
three stable distinct keys, three submissions/final observations, zero duplicate
response IDs and zero 5xx. **This is a harness protocol test, not C4 load evidence.**

### Live result — PASS for the local model-off throughput slice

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

### Reproduce

See [`PA5.md`](../PA5.md#load-command). Run a small live smoke first with a
separate lab and `COUNT=3`; do not count smoke submissions in the burst result.
Use one API process because its current Publish receipt barrier is process-local.

### Dashboard/telemetry caveat

The candidate has no complete rubric dashboard; external local queue samples
cannot be presented as end-to-end distributed traces or verified model signals.
See [inventory](../docs/PA5/OBSERVABILITY-INVENTORY.md).
The proposed 95%-within-60s SLO was **not met** by this burst (p95 429.744s).
Passing C4's 15-minute bound does not imply that SLO passed.

### Commands and release boundary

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
