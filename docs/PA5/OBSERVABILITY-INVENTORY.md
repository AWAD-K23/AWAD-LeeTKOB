# PA5 observability inventory — Dec 20, candidate a32286d

**Historical baseline, preserved.** The later C3 candidate `8064bf1` adds
application instrumentation and a scoped dashboard; see
[current mapping and verification](C3-IMPLEMENTATION.md). The missing signals
below describe `a32286d`, not a claim that the new instrumentation is absent.

This is an inventory, not a claim that C3 passes.

| Rubric signal | Existing evidence | Status |
|---|---|---|
| Structured HTTP/service logs with submission correlation | Server and worker use plain `log.Print`; worker error messages do not consistently carry submission/job IDs | NOT VERIFIED |
| HTTP → queue → sandbox → rules → model → stored verdict trace | Submission/job IDs and timestamps exist in PostgreSQL, but no tracing context/span export or sandbox-to-submission log mapping | NOT VERIFIED |
| Request rate / HTTP errors | Rehearsal client can count its own requests/statuses, not global deployed traffic | PARTIAL |
| Queue depth and oldest unfinished age | Can query `jobs`; external local observer `scripts/pa5-observe.py` samples these | PARTIAL |
| Judge step time | `jobs.created_at`, `judge_results.judged_at`; difference includes queue delay, not pure judge service time | PARTIAL |
| Model calls/latency/errors/timeouts/spend | `model_calls` ledger and provider audit exist; production API/dashboard not exposed here | PARTIAL; real candidate model run NOT VERIFIED |
| Share unsure | Derivable from stored constraint verdicts; not a live dashboard | PARTIAL |
| SLO and alert | Local oldest-job warning fired 11:18:58Z and resolved 11:19:13Z during deliberate worker hold; [history](evidence/observability/alerts.jsonl) | PARTIAL; production percentile SLO alert NOT VERIFIED |

## Local observation boundaries

`scripts/pa5-observe.py` runs on the trusted WSL host against only the rehearsal
database and lab titles. It records queue samples and external warning state
changes; it does not inject data or alter queue state. No secrets/prompts are
included. A fired local warning must be matched to actual samples before claiming
that drill worked. It is not a deployed notification integration.

The real browser run retains one submission ID from its HTTP response, and
read-only queries can join it to the job and stored hard-rule result. Without
instrumentation there is **no full distributed trace**; a Docker event timestamp
near the job is insufficient to prove correlation.

[Worker-hold drill](../postmortem/2026-12-20-local-worker-hold-drill.md) records
the real firing/recovery. [Sandbox audit](evidence/observability/sandbox.jsonl)
captures actual create-event settings, not only source-code expectations.
The burst's observed p95 429.744s exceeds the proposed 60s SLO; it is not a
green SLO run simply because all results met C4's 15-minute bound.

Model mode for the local C2/load runs is `MODEL_OFF=1`, with the key unset.
Zero provider calls/cost must be reconciled with the new labs' ledger rows,
not inferred from “Accepted”.
