# Self-assessment — PA#5 Final build, running and observed

Submitted by: 23120131 — Phạm Bảo Huy · 23120135 — Trần Anh Khoa · 23120143 — Tô Thanh Long
Total I claim: 96 / 100

The PA#3 report is kept at [`docs/PA3/SELF_ASSESSMENT_REPORT.md`](docs/PA3/SELF_ASSESSMENT_REPORT.md).

| Criterion | Max | I claim | Evidence |
|---|---:|---:|---|
| 1 Public deployment of `pa5` | 10 | 10 | https://leetkob-awad-k23.japaneast.cloudapp.azure.com over HTTPS; `GET /api/version` and the page footer show `93d78af`, the commit of `pa5`; accounts for admin, TA and two students in `ACCESS.md`, created by [`deploy/vm-pa5-accounts.py`](deploy/vm-pa5-accounts.py) (all five sign-in checks PASS); deploy command, configuration locations and rollback in [`PA5.md` §1](PA5.md). |
| 2 Publishing, appeals, real-time results | 20 | 19 | All six steps pass on the public site with the model on: [`scripts/pa5-public-walkthrough.mjs`](scripts/pa5-public-walkthrough.mjs), [report](docs/PA5/evidence/public-walkthrough-2026-12-21.json) (early appeal 409 `appeal-not-available`, reject with reason and author shown to the student, reopen 409 `appeal-already-filed`, cross-student 404); the rejection's response mark fixed test-first (`e805c7d` → `bc43701`); FAQ entries in [`PA5.md` §2](PA5.md); every refusal is named in [the contract](docs/contract/publication.md#appeal-errors); no-reload status and accept flow: [real flow](docs/PA5/REAL-FLOW-VERIFICATION.md), [appeals](docs/PA5/FAQ13-14-APPEALS-VERIFICATION.md). All six steps [recorded in the browser](https://youtu.be/GlWcBDCxLwk) on `93d78af`. −1: the pages have no message for an early or repeated appeal; those refusals show only in the API reply. |
| 3 Logs, metrics and traces | 20 | 19 | Dashboard `/api/observability`: request rate/errors, queue depth and oldest job, judge p50/p95, model calls/latency/errors/timeouts/tokens/cost, unsure share, spend vs cap; per-submission trace from `http.request` through queue, sandbox, rules and each `provider.call` (model, tokens, cost) ([`PA5.md` §3](PA5.md), [`docs/PA5/C3-IMPLEMENTATION.md`](docs/PA5/C3-IMPLEMENTATION.md)); every structured log line of a submission by id, read-only for the TA (test `91bab95`, `0982655`); SLO alert evaluated every 30 s and logged, **fired on the public site** at 10:20:22 and 10:57:21 UTC on 21 Dec ([evidence](docs/postmortem/evidence/2026-12-21-queue-saturation-db.txt), [screenshot](load/evidence/public-run-dashboard-2.jpg)), and again in load run 3 at 16:42:07.263 with the API's `slo.alert` log line at 16:42:07.279 ([ledger and log line](load/evidence/public-run3-ledger.txt), [screenshot](load/evidence/public-run3-dashboard-2.jpg)). −1: the alert is stored and logged but sends no email or chat notification. |
| 4 Load test, 80 at once | 20 | 19 | [`load/RESULT.md`](load/RESULT.md): four public runs with the model on, 80/80 judged each time, 0 5xx, 0 duplicates; run 4 on the tag `pa5` (`93d78af`) drained in 7 min 46 s, p95 446 s, US$0.0761, with dashboard screenshots during the run; what saturated first (5 s model pacing per worker, measured per stage), dashboard screenshots during both runs, commit made because of it `935f79b` (PR #32); [`load/Dockerfile`](load/Dockerfile), command in [`PA5.md` §4](PA5.md). −1: the graders' run may differ from ours. |
| 5 Incident post-mortem | 20 | 20 | [`docs/postmortem/2026-12-21-public-queue-saturation.md`](docs/postmortem/2026-12-21-public-queue-saturation.md): real event on the public site, all seven sections, timeline tied to DB rows, `journalctl`, PR #32 and CI runs 50782947352 / 50784385902; fix checked by run 2; follow-ups done that change detection: the model-count metric (`870bf17` → `9a96a79`) and the 30 s alert timer (`91bab95` → `0982655`). Every timeline row has an exact time from the server, GitHub, systemd or PostgreSQL clock. |
| 6 AI-LOG.md | 10 | 9 | [`AI-LOG.md`](AI-LOG.md) 21 Dec entries for deployment, dashboard and alert, load script, post-mortem and docs, with the assistant's mistakes and the check that caught each; production model `gemini-3.5-flash-lite`; measured cost of one 80-submission lab US$0.0761 in load run 4, from the server's metrics. −1: most Changed lines are "None". |
| **Total** | **100** | **96** | |

## What we did not manage

- **We found a crash late.** On 21 Dec, recording the walkthrough, confirming a pass crashed the TA review
  page. Our API rehearsal had passed because it never opened the page. Fixed test-first in PR #36
  (`86018c8` → `1f3d6d5`), then `pa5` was moved and redeployed on 22 Dec.
- **The SLO alert has no notifier.** Since `0982655` it is evaluated every 30 s, stored and
  logged as a `slo.alert` line, but nobody gets an email or chat message.
- **The SLO is not met under an 80-at-once burst** (p95 446 s in run 4). We meet the 15-minute
  bar with 7 minutes to spare, not the 60 s target.
- **The model pacing is still a hard-coded 5 s per worker**, sized for a quota we no longer have.
  We chose not to change the model path two days before marking.
- **The load-script tests do not run in CI** (`load/run.test.mjs`).
- **Two CI jobs are flaky.** `live-eval` failed on a docs-only commit (8/9 recall on the 9-case
  `eval/extra` set, one `unsure`) and passed on one rerun of the same code
  ([run 50842997564](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/50842997564)); it
  failed 9 of its last 40 runs. The tag's `sandbox` job got Time Limit Exceeded instead of
  Memory Limit Exceeded on the memory attack, passed on `main` for the same commit, and passed
  on one rerun ([run 50846767625](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/50846767625)).
  We reran each once and did not change thresholds or tests.
- `docs/PA3/PUBLIC-DEPLOYMENT.md` still uses the old Azure names (`PA5.md` has the right ones).

## What we would do differently

- Rehearse the load test **with the model on and the deployment's own worker count** before
  calling it passed. Our 20 Dec rehearsal ran with the model off and a worker started by hand,
  so it hid the pacing problem until the public run.
- Check every limit that sizes a constant (provider quota, worker count, budget) at deploy time.
  The per-lab budget was `0` and the pacing was sized for 15 RPM; both came from an older setup.
- Run the alert on a timer with a notification from the start, instead of tying it to an open page.
- Rehearse the graders' walkthrough as a script early, against the deployment: it found a wrong API
  response and a clock trap in an hour.
