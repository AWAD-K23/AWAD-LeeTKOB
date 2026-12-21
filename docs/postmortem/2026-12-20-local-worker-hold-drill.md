# Deliberately injected local worker-hold drill (not a production outage)

## Summary

During the Dec 20 isolated C2 rehearsal, the only rehearsal worker was held for
35 seconds after a real student submission entered the durable queue. The local
oldest-job warning fired, the worker was resumed, and the real sandbox returned
Accepted without a student-page reload. This is a controlled availability drill;
it does not demonstrate a deployed production SLO or provider integration.

## Impact

One throwaway student submission, `72c103d4-8313-44f4-ad4c-fd8f33e989ed`,
waited approximately 56.8 seconds from browser queue observation to browser final
observation. The planned worker hold was 35 seconds; the rest includes sandbox
work and observation delay. No mark was published during the hold. Subsequent
TA review and the deliberately accepted rehearsal appeal retained the original
snapshot and change history. No real marking accounts or production data were used.

## Timeline (UTC, Dec 20)

| Time | Event and evidence |
|---|---|
| 11:20:19.006 | Rehearsal began; candidate `a32286d`; [attempt JSON](../PA5/evidence/real-flow/result.json) |
| 11:20:30 worker clock | Worker wrapper announced a controlled 35s hold; [retained worker log](../PA5/evidence/real-flow/worker.txt), shown in +07:00 |
| 11:20:31.070 | Browser observed queued submission; attempt JSON |
| 11:20:58.933 | External local observer **FIRING**, oldest unfinished job 30.344s; [alert history](../PA5/evidence/observability/alerts.jsonl) |
| 11:21:03 worker clock | Real worker startup after hold; retained worker log |
| 11:21:11.783 | Sandbox container creation observed with network none, non-root, read-only root, limits, no host binds/key; [sandbox audit](../PA5/evidence/observability/sandbox.jsonl) |
| 11:21:27.825 | Student page observed Accepted with zero main-frame navigations; attempt JSON |
| 11:21:28.935 | Warning **RESOLVED**, oldest unfinished age zero; alert history |
| 11:22:17.491 | Full review/Publish/appeal rehearsal completed; attempt JSON and [DB reconciliation](../PA5/evidence/real-flow/database.json) |

The timestamps above are observations, not invented precise internal stage
durations. Clock source is the local browser/WSL host; no cross-host clock
accuracy or distributed tracing claim is made.

## Detection

The external observer samples the queue about every five seconds plus Docker
sampling overhead. Its rule is oldest unfinished rehearsal job >30s; it fired
while the worker hold was active. Its sample timestamp precedes the database
query/CLI overhead, so it must not be treated as an exact stage timestamp.

The target in `PA5.md` is 95% finalized within 60s: this one 56.8s observation does
not establish a breach or the percentile SLO. The deployed application does not
yet have that SLO's alert. The local warning detects a stalled queue only while
this independent observer is running.

## Root cause

An intentional absence of a live consumer left the durable job pending. The
HTTP API could still accept work because intake and judging are separate; no
consumer was available until the drill script invoked the real worker. Pending
age grew even though HTTP intake was healthy. No sandbox limit or review gate
was disabled.

This exercises a real operational weakness of a manually started worker:
healthy HTTP alone does not demonstrate a draining queue. It does not justify
changing student verdicts to mask infrastructure failure.

## Fix and verification

Operational recovery was to release the 35s hold and execute the existing worker
with `MODEL_OFF=1`, key unset, and the current sandbox image. The queue drained,
the warning resolved and the student saw Accepted without reload.

The tested evidence/observation utilities are committed in `0453b49`; no product
guard was changed for the drill. [Queue samples](../PA5/evidence/observability/queue.jsonl)
and retained attempt output verify the observed failure/recovery. The separate
earlier failed attempts are retained rather than relabeled as semantic successes;
the incident timeline here uses the successful, correctly quoted hard-rule run.

## Owned follow-ups

| Action | Owner | Status |
|---|---|---|
| Add independent oldest-job detection and retain firing/resolved history | Rehearsal implementer | DONE — `0453b49`, alert history linked above |
| Record actual container security settings instead of assuming flags from source | Rehearsal implementer | DONE — `0453b49`, sandbox audit linked above |
| Supervise/restart the production worker; verify recovery with a fresh job | Team deployment owner | OPEN — requires authorized deployment |
| Add deployed percentile SLO alert, read-only dashboard and cross-queue trace context | Team observability owner | OPEN — local queue warning is not a substitute |
| Preflight class selection and recognized hard-rule syntax before a costly rehearsal | Rehearsal implementer | Corrected harness; original failed attempts retained |
