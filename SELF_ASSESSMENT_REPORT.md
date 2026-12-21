# Self-assessment — PA#5 Final build, running and observed

Submitted by: 23120131 — Phạm Bảo Huy · 23120135 — Trần Anh Khoa · 23120143 — Tô Thanh Long
Total I claim: 86 / 100

DRAFT (21 Dec): the scores are a proposal for the team to confirm after the retag, the redeploy
and the recording. Rows marked *check* depend on those steps. The total here must equal the
number in the zip name.

The PA#3 report is kept at [`docs/PA3/SELF_ASSESSMENT_REPORT.md`](docs/PA3/SELF_ASSESSMENT_REPORT.md).

| Criterion | Max | I claim | Evidence |
|---|---:|---:|---|
| 1 Public deployment of `pa5` | 10 | 9 | https://leetkob-awad-k23.japaneast.cloudapp.azure.com over HTTPS; `GET /api/version` and the page footer show the commit (*check*: shows the final `pa5` commit after the redeploy); accounts for admin, TA and two students in `ACCESS.md`, created by [`deploy/vm-pa5-accounts.py`](deploy/vm-pa5-accounts.py) (all five sign-in checks PASS); deploy command, configuration locations and rollback in [`PA5.md` §1](PA5.md). −1: we cannot guarantee both marking-window attempts. |
| 2 Publishing, appeals, real-time results | 20 | 18 | Walkthrough recording on the public URL (*check*: link in [`PA5.md`](PA5.md)); FAQ entries cited in [`PA5.md` §2](PA5.md); earlier evidence: [real judge → Publish → appeal flow](docs/PA5/REAL-FLOW-VERIFICATION.md), [appeal accept/reject with reason and author](docs/PA5/FAQ13-14-APPEALS-VERIFICATION.md), [deadline before Publish](docs/PA5/FAQ12-DEADLINE-VERIFICATION.md). −2: the six steps have not yet been done end to end on the public URL with the model on; this row goes up or down with the recording. |
| 3 Logs, metrics and traces | 20 | 16 | Dashboard `/api/observability` with request rate/errors, queue depth and oldest job, judge p50/p95, model calls/latency/errors/timeouts/tokens/cost, unsure share, spend vs cap; per-submission trace from `http.request` through queue, sandbox, rules and each `provider.call` (model, tokens, cost) ([`PA5.md` §3](PA5.md), [`docs/PA5/C3-IMPLEMENTATION.md`](docs/PA5/C3-IMPLEMENTATION.md)); SLO and alert, **fired on the public site** at 10:20:22 and 10:57:21 UTC on 21 Dec ([evidence](docs/postmortem/evidence/2026-12-21-queue-saturation-db.txt), [screenshot](load/evidence/public-run-dashboard-2.jpg)); model-count fix `870bf17` → `9a96a79`. −4: graders cannot read the raw JSON log lines themselves (only through the trace view, which holds the same records); the alert is evaluated only while the dashboard is open and sends no notification. |
| 4 Load test, 80 at once | 20 | 18 | [`load/RESULT.md`](load/RESULT.md): two public runs with the model on, 80/80 judged, 0 5xx, 0 duplicates; run 2 drained in 6 min 40 s, US$0.0747; what saturated first (5 s model pacing per worker, measured per stage), dashboard screenshots during both runs, fix commit `935f79b` (PR #32); [`load/Dockerfile`](load/Dockerfile), command in [`PA5.md` §4](PA5.md). −2: the SLO is still breached under the burst, and the graders' run may differ from ours. |
| 5 Incident post-mortem | 20 | 17 | [`docs/postmortem/2026-12-21-public-queue-saturation.md`](docs/postmortem/2026-12-21-public-queue-saturation.md): real event on the public site, all seven sections, timeline tied to DB rows, `journalctl`, PR #32 and CI runs 50782947352 / 50784385902; fix checked by run 2; done follow-up that changes detection (`9a96a79`, a metric with a test). −3: two timeline rows are time ranges, not exact times; open follow-ups need owners (*check*). |
| 6 AI-LOG.md | 10 | 8 | [`AI-LOG.md`](AI-LOG.md) 21 Dec entries for deployment, dashboard, load script and docs, with five assistant mistakes and the check that caught each; production model `gemini-3.5-flash-lite`; measured cost of one 80-submission lab US$0.0747 from the ledger. −2: most Changed lines are "None", since we kept the assistant's output after checking it. |
| **Total** | **100** | **86** | |

## What we did not manage

- **Log lines are not directly readable by graders.** They are structured JSON on the VM
  (`journalctl`, `docker compose logs`); graders see the same records only through the
  dashboard's trace view, which lists the newest 1,000 spans of a lab.
- **The SLO alert has no notifier.** It is evaluated while the dashboard or the monitor script
  polls, so on an unwatched night it would fire late and tell no one.
- **The SLO is not met under an 80-at-once burst** (p95 381 s in run 2). We meet the 15-minute
  bar with 8 minutes to spare, not the 60 s target.
- **The model pacing is still a hard-coded 5 s per worker**, sized for a quota we no longer have.
  We chose not to change the model path two days before marking.
- **The load-script tests do not run in CI** (`load/run.test.mjs`).
- The dashboard's header still reads "Local telemetry, not proof of public availability", which
  is wrong on the public site, and `docs/PA3/PUBLIC-DEPLOYMENT.md` uses old Azure names.

## What we would do differently

- Rehearse the load test **with the model on and the deployment's own worker count** before
  calling it passed. Our 20 Dec rehearsal ran with the model off and a worker started by hand,
  so it hid the pacing problem until the public run.
- Check every limit that sizes a constant (provider quota, worker count, budget) at deploy time.
  The per-lab budget was `0` and the pacing was sized for 15 RPM; both came from an older setup.
- Run the alert on a timer with a notification from the start, instead of tying it to an open page.
