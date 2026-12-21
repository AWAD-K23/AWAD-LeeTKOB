# PA#5 candidate handoff — local verification, not a submitted release

Original C2/load product SHA: `a32286d38d579cd25ba97a83f06380f0116fe74f`.
C3 instrumentation candidate: `8064bf173bcd4550d4b33c23dfb8fc635e80e8d2`.
The preserved C3 handoff remains on `pa5/faq12-deadline-20261220`. The separate
local release candidate is `pa5/integrated-rc-20261220`, based on verified remote
main and integrating the verified PR #29 head plus C3 handoff. This candidate is
not pushed, tagged, deployed, or submitted.

**Release is not authorized or complete.** No `pa5` tag, tagged CI, public
candidate deployment, current marking accounts, or qualifying video is claimed.
Current Classroom extension, as supplied by the course participant: submission
**Dec 23, 2026, 22:00 Vietnam time**, marking availability through **Dec 30, 2026,
22:00 Vietnam time**. These supersede conflicting dates in the older local PDF;
the PDF is not evidence against the current Classroom extension.

## Evidence

- [Prior seeded browser appeal evidence](docs/PA5/FAQ13-14-APPEALS-VERIFICATION.md):
  actual Accept/Reject clicks and student polling; not judge-to-Publish.
- [Fresh real sandbox → Publish → appeal](docs/PA5/REAL-FLOW-VERIFICATION.md):
  no seeded outcome rows, no-reload judge/mark updates, hard rule/model off.
- [Deadline/publication guards](docs/PA5/FAQ12-DEADLINE-VERIFICATION.md).
- [Single-process ingress guarantee](docs/PA5/FAQ02-03-SUBMISSION-FREEZE-VERIFICATION.md).
- [80-student local load result](load/RESULT.md): 80/80 Accepted in 446.8s,
  zero duplicates/5xx, real sandbox, model off. Not public/provider-backed proof.
- Real worker flow and load evidence: see the criterion ledger in
  [local release checklist](docs/PA5/RELEASE-CHECKLIST.md). Do not substitute
  seeded results for those runs.
- [Deliberate local worker-hold drill](docs/postmortem/2026-12-20-local-worker-hold-drill.md),
  with real local warning firing/resolution.

## Product decisions

Official FAQ source verified read-only on Dec 20:
`tkob-team/LeeTKOB-FAQ`, blob `4522687ccdab0bd5d7f6e3c0060410d7bc05bd44`.
FAQ-02/03: latest strictly pre-deadline receipt counts.
FAQ-08: constraint findings/deductions hidden before Publish.
FAQ-09/10: required TA reviews and evidence.
FAQ-11: `max(0,10-sum(deductions))`.
FAQ-12: elapsed deadline, completed reviews, idempotent Publish, immutable
original baseline plus audited later changes.
FAQ-13/14: one appeal per deduction within seven days; reason for either decision;
rejection cannot reopen, separate TA correction remains possible.

## Deployment and rollback (prepared, NOT executed)

Use the existing documented [deployment procedure](docs/PA3/PUBLIC-DEPLOYMENT.md)
with the reviewed candidate SHA, migrations and frontend build. Environment
values belong in ignored per-environment files; secrets never enter images,
Git, screenshots or student-code containers. Pin the sandbox image separately.
Do not run multiple API replicas with the current in-process Publish admission
barrier.

Before release, back up PostgreSQL and record the checked-out Git ref and image
identifiers. `deploy/vm-bootstrap.sh` checks out a repository tag or branch and
rebuilds API/web from source; it does not restore prior image digests or accept
an arbitrary commit SHA. For rollback, select a previously verified tag or
branch and confirm schema compatibility before rerunning bootstrap. If schema
compatibility is uncertain, stop writes and use an owner-approved database
restore plan; database restore is destructive and was not rehearsed here. Check
`/api/me`, all marking roles and a fresh sandboxed submission after startup. Do
not run migration downs against live marks.

Version endpoint: `GET /api/version` returns `{"commit":"<sha>"}` (unauthenticated,
`Cache-Control: no-store`), and the web shell footer displays the same commit
hash. `deploy/vm-bootstrap.sh` exports `APP_COMMIT="$COMMIT"` into the API and
web builds so the deployed containers report the exact checked-out `pa5` commit.

## Load command

Build `docker build -t leetkob-load:pa5 load`.
Run with no mounts:

```sh
docker run --rm \
  -e BASE_URL -e LAB_ID -e STUDENTS_JSON \
  -e CANDIDATE_SHA -e MODEL_MODE \
  leetkob-load:pa5 > load-output.json
```

`STUDENTS_JSON` is an array of 80 distinct `{email,password}` objects supplied
from the shell's private environment. Provision accounts/class/lab beforehand;
the harness logs in before the burst and submits once per student using a stable
idempotency key. Never commit credential inputs.
See [load results](load/RESULT.md) for measured mode/limits.

## Observability and SLO

Target (not yet a verified production SLO): 95% of submissions receive a final
judge result within 60 seconds, measured from trusted receipt.
The local 80-student run **did not meet this target** (observed p95 429.744s),
even though it met C4's 15-minute completion bound. Do not describe the SLO as green.
The C3 candidate adds a TA-authenticated page at `/api/observability`, scoped by
lab and filterable by submission UUID. Fixed-column spans cross HTTP intake,
queue, worker, sandbox, rules, model-stage skip/call and result storage.
See [implementation and timing/privacy boundaries](docs/PA5/C3-IMPLEMENTATION.md).

The page displays request counters/rate/errors, queue depth/oldest age, pure
judge p50/p95, model calls/latency/errors/timeouts/tokens/cost/unknown usage,
unsure share and observed worker budget cap/model mode. No source, prompt,
credentials, tests or raw provider response is exposed. New private provider
audit rows are metadata-only; historical payload audit is never exported here.

SLO rule: for the selected lab, eligible = completed submissions plus unfinished
submissions older than 60s. Breach = completed later than 60s or overdue
unfinished. FIRE above 5% breaches; RESOLVE at <=5%. Derived transitions persist
in PostgreSQL and repeated polls do not duplicate transitions. The authenticated
dashboard evaluates every five seconds while open. For continuous local
evaluation, a trusted process can run:

```sh
BASE_URL=http://localhost:18089 LAB_ID=<lab> TA_COOKIE=<private-session-cookie> \
  node scripts/pa5-c3-monitor.mjs
```

Do not paste the cookie into logs or commit it. The monitor does not log it.
Production supervision/notification integration and read-only marking access
must still be supplied in ZIP-only `ACCESS.md` after deployment verification.
No live provider measurement is inferred from local/model-off runs.

The local C3 rehearsal is complete: an actual queued submission fired the
alert at 1/1; its late Accepted completion remained FIRING; then 19 sequential
timely real sandbox results brought the denominator to 20/1 and RESOLVED the
alert. The candidate recorded 20 Accepted results, zero model-call rows or
charges, and `model.stage=skipped_disabled`. See the
[rehearsal ledger and retained evidence](docs/PA5/evidence/c3/README.md),
including the separate initial TLE failure. This is **local C3 evidence only**:
no public telemetry, autonomous production alerting or real provider call is
claimed.

## Recording and submission

No qualifying recording yet. After authorized tag, green tag CI and deployment,
make **one continuous ≤10-minute recording** on that verified tagged HTTPS URL:
roles/lab, two students, queued→judge without reload, early refusal, review,
Publish, deduction, appeal decision, cross-student refusal, version display.
Link that actual recording here; never substitute a local seeded run.

ZIP must include the repository **and `.git`**, `PA5.md`, finalized
`SELF_ASSESSMENT_REPORT.md`, evidence and ZIP-only ignored `ACCESS.md`.
Never zip a linked worktree's `.git` pointer as if it were full history.
Use a separate full local clone/export procedure preserving Git objects after
final authorization; exclude secrets, production `.env`, node_modules and caches.
Filename: `23120131-23120135-23120143_<verified-total>.zip`.
No ZIP was submitted or final score invented.
