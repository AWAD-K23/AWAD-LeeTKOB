# PA#5 candidate handoff — local verification, not a submitted release

Candidate product SHA: `a32286d38d579cd25ba97a83f06380f0116fe74f`.
The working branch is `pa5/faq12-deadline-20261220`.

**Release is not authorized or complete.** No `pa5` tag, tagged CI, public
candidate deployment, current marking accounts, or qualifying video is claimed.
The rubric's submission due date is Dec 16; Dec 23 at 22:00 Vietnam time is the
end of the marking window, not a newly verified extension.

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

Before release, back up PostgreSQL and record current image digests/SHA.
Build/roll out API and web together, migrate forward, check `/api/me`,
all marking roles and a fresh sandboxed submission. A failed rollout restores
the recorded prior API/web images only if compatible with the new schema;
otherwise stop writes and use the approved database restore plan. Do not run
destructive migration downs against live marks without review.

Missing release-version endpoint/footer is a known C1 gap; container provenance
is local evidence, not a public SHA display.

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
Existing application code does not expose the required complete dashboard,
distributed trace or deployed firing alert. Local external queue sampling is
explicitly partial; its `oldest unfinished job >30s` warning is not evidence that
the 95th-percentile production alert exists.
Read-only observability access must be supplied in ZIP-only `ACCESS.md` after
deployment verification. No live provider measurement is inferred from model-off
runs.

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
