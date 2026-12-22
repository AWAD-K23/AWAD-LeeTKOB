# Judging queue saturated on the public deployment during an 80-student load run (real event, not injected)

Times are UTC; Vietnam time (ICT) is UTC+7. "Evidence DB" means
[`evidence/2026-12-21-queue-saturation-db.txt`](evidence/2026-12-21-queue-saturation-db.txt)
(read-only SQL on the VM and `journalctl` lines). Times come from the server, GitHub, systemd and
PostgreSQL clocks; the 22 Nov row is a commit time from a team PC.

## 1. Summary

On 21 Dec 2026, 80 load-test students submitted to one lab on the public `pa5` deployment
within 652 ms. The single judging worker took 11 min 39 s to drain the queue, 73 of 80
submissions waited longer than the 60 s SLO, and the SLO alert fired at 10:20:22. The cause was
one worker per VM combined with a 5 s per-worker pause between model requests; two workers
(PR #32) cut the drain to 6 min 40 s in a second run the same hour.

## 2. Impact

- **Who:** the 80 load-test accounts `pa5-load-001…080` in "PA5 load-test class", lab
  `e8522a8f-76dd-4386-8b0c-40496e3ce054`. No real student; no other lab had a submission in the window (evidence DB).
- **How long:** 10:17:04.868 (first receipt) to 10:28:43.784 (last result), 11 min 39 s.
- **How badly:** 73 of 80 got their judge result after more than 60 s; the slowest waited 698.3 s
  (evidence DB). Every submission was accepted on the first try (0 5xx, 0 retries, 0 duplicates)
  and every one reached a final result; none was lost.
- **Marks:** no mark was ever wrong. Nothing in the lab was published (evidence DB:
  `published_results_in_load_labs = 0`), and every judge result was `Accepted`, matching the
  program, which passes both tests ([`load/evidence/public-run-80.json`](../../load/evidence/public-run-80.json)).
- **Side effect on our own numbers:** the load script reported only 19 submissions reaching the
  model; the server ledger says 80. Until fixed, our report would have understated model use.

## 3. Timeline

| Time (UTC) | Event | Evidence |
|---|---|---|
| 22 Nov 15:33:43 (commit time) | Model-request limiter added: each worker process waits 5 s between request starts, sized for the 15 RPM quota then | commit `fdfb8c6`, `backend/internal/semantic/rate.go` |
| 24 Nov 17:58:55 | `ce82a9d` (the commit tagged `pa3`) pushed; CI starts. The deployment built from it runs one worker unit, `leetkob-worker.service` | `deploy/leetkob-worker.service` at `ce82a9d`; CI run 45454484688 |
| 20 Dec 11:25:15 – 11:32:42 | Local 80-student rehearsal passes with **the model off** and a second worker started by hand | [`load/RESULT.md`](../../load/RESULT.md), "Earlier local rehearsal" |
| 21 Dec 09:45:47 | VM redeployed to `pa5` (`abefb73`); one worker started | evidence DB, `journalctl` |
| 09:49:37 | Worker restarted after the per-lab model budget was set from 0 to US$2 | evidence DB, `journalctl` |
| 10:17:04.868 – 10:17:05.520 | 80 receipts in 652 ms, all HTTP 201 | [`public-run-80.json`](../../load/evidence/public-run-80.json), [ledger](../../load/evidence/public-run-80-ledger.txt) |
| 10:20:22.537 | **SLO alert FIRING**, 73 of 80 eligible submissions breached | evidence DB, `telemetry_alerts` id 1; [screenshot](../../load/evidence/public-run-dashboard-2.jpg) |
| 10:21:16 | Dashboard (its "Observed 10:23:01Z" is the PC clock, 1 min 45 s fast; see `load/RESULT.md` clock note): queue depth 51, oldest job 250 s, 50 model calls, 0 errors | [screenshot](../../load/evidence/public-run-dashboard-1.jpg) |
| 10:28:43.784 | Last result; queue drained after 11 min 38.9 s | evidence DB; ledger |
| 10:42:59 | PR #32 opened: two workers, correct model count, realistic test program | GitHub PR #32 |
| 10:43:04 – 10:50:49 | PR CI green: gates, e2e, secret-history, sandbox, live-eval | CI run 50782947352 |
| 10:51:44 | PR #32 merged as `14bef71`, approved by Long | GitHub PR #32; CI run 50784385902 |
| 10:54:18 – 10:54:20 | Single unit stopped; `leetkob-worker@1` and `@2` started | evidence DB, `journalctl` |
| 10:56:17.647 | Check run (run 2) starts: 80 receipts | [`public-run2-80.json`](../../load/evidence/public-run2-80.json) |
| 10:57:21.150 | SLO alert FIRING again, 68 of 80 breached | evidence DB, `telemetry_alerts` id 2; [screenshot](../../load/evidence/public-run2-dashboard-2.jpg) |
| 11:02:57.564 | Run 2 drained in 6 min 39.9 s. **Resolved** for the 15-minute bar | evidence DB; [run 2 ledger](../../load/evidence/public-run2-ledger.txt) |

Analysis after the event, not timeline entries: the read-only ledger query that found 80
submissions reached the model (not the script's 19) ran before PR #32, which carries that fix
([ledger](../../load/evidence/public-run-80-ledger.txt)); the per-stage spans of run 2 that
located the 5 s wait ([run 2 ledger](../../load/evidence/public-run2-ledger.txt)); and the AI
Studio quota check, 4,000 RPM ([screenshot](../../load/evidence/gemini-rate-limits.png)).

## 4. Detection

The SLO alert from criterion 3 caught it: it fired at 10:20:22, 3 min 18 s after the first
receipt. The first submissions could not breach before 10:18:05 (60 s after receipt), so the
alert came about 2 min 17 s after the SLO was first broken. We were watching the dashboard
because this was a planned load run.

**The gap (closed by `0982655`, see Follow-up):** the alert was evaluated only while someone had the dashboard open (or runs
`scripts/pa5-c3-monitor.mjs`). The 10:20:22 time is when the dashboard was first opened for this
lab, not when the breach began. On an unwatched evening it would fire only when a TA next opened
the page, and nobody would be notified. A second, smaller detection problem was in our own
measurement: the load script read model use from the newest 1,000 spans, so it under-counted.

## 5. Root cause

1. **Why did 73 submissions wait more than 60 s?** One worker judged one submission at a time:
   80 results in 698.9 s is 8.7 s each, so the 80th waited about 80 × 8.7 s.
2. **Why 8.7 s per submission?** Sandbox judge 1.7 s, hard-rule scan 0.8 s, model stage 6.2 s.
   Of the model stage, the provider calls took about 1.4 s; the rest was waiting
   ([`load/RESULT.md`](../../load/RESULT.md), per-stage table).
3. **Why wait inside the model stage?** `rate.go` makes each worker process wait 5 s between
   request starts. A submission with a found violation makes two calls (find, then confirm), so
   it always waits ~5 s between them.
4. **Why is the wait 5 s?** It was sized on 22 Nov for a 15 requests/minute quota. The project's
   quota is now 4,000 RPM, and the constant was never revisited.
5. **Why didn't the rehearsal catch it?** The 20 Dec 80-student rehearsal ran with the model off,
   so the limiter never ran; and its second worker was started by hand, while the deployment
   script still installed exactly one worker unit. The rehearsal passed under conditions the
   public deployment did not have.

The 19-vs-80 model count had its own mechanism: the observability endpoint returns only the
newest 1,000 spans, and 80 students polling every 2 s pushed the older `provider.call` spans out
of that window before the script read it.

## 6. Fix

- **PR #32** (merged as `14bef71`, CI runs 50782947352 and 50784385902 green):
  - `935f79b`: the worker becomes a systemd template; `vm-bootstrap.sh` runs `WORKERS=2` and
    retires the single unit.
  - `870bf17` (test, failed first: `submissions=0`) then `9a96a79` (fix): the endpoint reports
    `modelCalls.submissions = count(DISTINCT submission_id)`.
  - `ffd2c5f`: the load script reads that server count and uses a realistic multi-line program.
- **How we checked:** run 2 on `14bef71`, same 80 accounts, model on. 80/80 judged, 0 5xx,
  0 duplicates, drained in **6 min 40 s** (was 11 min 39 s), p95 381 s (was 660 s). The script's
  model count matched the ledger (80). VM CPU averaged 27% and memory stayed under 1.6 GiB of
  3.9 GiB, so there is room
  ([`public-run2-vm-samples.txt`](../../load/evidence/public-run2-vm-samples.txt)).
- **Not fixed:** the SLO still breaches under an 80-at-once burst (68 of 80 late in run 2). We
  accept that for PA#5: the brief's bar is 80 judged within 15 minutes, and we hold it with
  more than 8 minutes to spare.

## 7. Follow-up

| Action | Owner | Status |
|---|---|---|
| Run two workers on the VM | Phạm Bảo Huy | **Done**: `935f79b`, PR #32; checked by run 2 |
| Report submissions reaching the model from the server, not from a span window (a metric change, with a test) | Phạm Bảo Huy | **Done**: `870bf17` → `9a96a79`; checked by run 2's matching count |
| Check the provider quota before adding workers | Phạm Bảo Huy | **Done**: 4,000 RPM, [screenshot](../../load/evidence/gemini-rate-limits.png) |
| Set the limiter interval from configuration (quota ÷ workers) instead of a hard-coded 5 s | Phạm Bảo Huy | Open, after PA#5 (not changed during the marking window) |
| Evaluate the SLO alert on a timer, so it fires when the SLO breaks and not when someone opens the dashboard; log each change | Phạm Bảo Huy | **Done**: test `91bab95` (fails without the fix), fix `0982655`; live since the 21 Dec redeploy, and it logged the alert of [load run 3](../../load/evidence/public-run3-ledger.txt). Notification (email/chat) still open |
| Rehearse load with the model on, matching the deployment's worker count | Phạm Bảo Huy | Open; the next load test is the graders' run |

A separate defect, not part of this incident, was found later the same night while recording the
walkthrough: confirming a **pass** crashed the TA review page, because the missing evidence was stored
as JSON `null`. No mark was affected. Test `86018c8`, fix `1f3d6d5` (PR #36), live in `pa5` = `93d78af`.
