# PA4 review and publication contract

Member 1 backend contract, November 27, 2026. Member 3 UI acceptance remains separate.

## PA5 deadline transition (local slice, December 20, 2026)

Following [FAQ-12](https://github.com/tkob-team/LeeTKOB-FAQ/blob/main/FAQ.md#faq-12),
Publish additionally requires an explicitly configured, elapsed lab deadline.
Migration 00009 adds nullable `labs.deadline timestamptz` without a default or
legacy backfill. Unknown is not elapsed.

`POST /classes/{classId}/labs` accepts optional `deadline`, for example
`"2030-06-01T19:00:00+07:00"`. Omission remains compatible and stores NULL.
An explicit value must be a nonzero RFC3339 string with `Z` or a numeric offset,
year 0001–9999; explicit null, empty/non-string values, invalid dates and malformed
offsets return 400 `invalid-request` without persisting the lab.
Fractional seconds are stored at PostgreSQL/pgx microsecond precision; callers
should send at most six fractional digits. Past deadlines are not rejected.
The existing assigned-TA, Origin and atomic lab/tests/constraints rules remain.
The creation response shape is unchanged.

After authentication/authorization, Origin and body validation, Publish holds
the lab row lock and checks, in order:

1. Requested review revision matches; otherwise 409 `stale-review-population`.
2. Deadline exists; otherwise 409 `deadline-required`.
3. Server time is **at or after** the stored deadline; otherwise
   409 `deadline-not-reached`.
4. All judging and required reviews are complete; otherwise 409 `pending-reviews`.

The clock is read after acquiring the lock, never from the client. Rejected
Publish attempts write no publication/results. Deadline errors use the existing
problem-detail envelope and `https://leetkob.example/problems/` type prefix.
Successful result/publication response shapes are unchanged. GET publication
progress remains review progress, not a promise that the deadline gate is clear.

Legacy recovery is a one-time `POST /labs/{labId}/deadline` operation. Only the
assigned TA may set an explicit valid RFC3339 timestamp when the deadline is NULL
and the lab has never had a publication (active or inactive). It uses the same
lab-row lock as Publish. The deadline and a durable audit row recording TA,
database timestamp, previous NULL and new value commit atomically. Repeats and
historically published labs return 409; no edit route exists. Origin is required.

`GET /labs/{labId}/publication` additionally returns nullable `deadline`,
`deadlineReached`, `canSetDeadline`, `canPublish` and `previouslyPublished`.
Readiness is calculated server-side; `canPublish` requires an elapsed deadline,
no pending reviews or incomplete submissions, and no active publication. Publish
remains authoritative and repeats every guard under its lab-row lock. New-lab
UI requires a `datetime-local` value, interprets it in the browser timezone and
sends an explicit UTC instant. The TA review UI provides one-time legacy
recovery and displays server-authoritative publication readiness.

FAQ-02/03 submission admission uses one trusted server receipt instant. A new
request is admitted only before a configured deadline (strict `<`); a request
received at equality is late. Successful idempotency replay/mismatch checks
precede late rejection, and labs without deadlines remain open. Review, progress,
Publish snapshots and student result visibility use the latest eligible
pre-deadline submission per student, ordered by `(created_at DESC, id DESC)`;
verdict does not affect which eligible attempt counts. Appeals remain separate.

**Submission/Publish readiness barrier:** the outer API ingress wrapper registers
each matching submission request in an in-process, per-lab barrier and captures
its trusted receipt timestamp before session middleware runs. It releases the
registration only after middleware and the submission transaction finish, whether
they commit or roll back.
Publish waits for all currently registered handlers to drain, then acquires the
existing lab-row lock and repeats the revision, deadline, judging and TA-review
guards. The timestamp sample remains the cutoff receipt instant; neither
registration nor database lock acquisition defines receipt time. If an on-time
submission commits while Publish waits, its queued/incomplete job or required
TA review blocks that Publish. A later Publish after judging and review are
complete snapshots the eligible row. Replays and failed requests also release
their registrations; no fixed grace interval is used.

This barrier assumes all submission and Publish requests for a lab are routed
to the same live `api.Server` process. The current `cmd/server` starts one API
process. Horizontal API replicas or process loss during a request are not
covered by this in-memory barrier and require a shared durable ingress protocol;
do not claim this implementation provides a cross-replica or crash-durable
admission fence. A genuinely post-cutoff new request remains rejected without
rows or revision changes.

## Existing review and result semantics

The counted submission is the latest eligible `(created_at, id)` for each student
in a lab: with no deadline all attempts are eligible; with a deadline, only
strictly pre-deadline receipts are eligible. Pending, failed and non-Accepted
attempts can be counted. Earlier and post-deadline attempts remain read-only.
Accepted counted attempts contribute one finding per current lab constraint. Every violation
and unsure requires a TA decision. Of all pass findings in that lab population,
the server uniformly samples `ceil(passCount / 10)` without replacement.

The lab has a monotonically increasing `reviewRevision`. Database triggers serialize
population changes on its lab row: submissions, judge results, constraint findings,
job creation/status transitions, and constraint edits invalidate the whole lab's
sample, decisions and publication. Lab statement changes also invalidate them.
This conservative policy requires fresh reviews even when an unrelated student's
attempt changes. Historical decisions and publications remain recorded. Existing
PA3 decisions have revision zero and must be reviewed again after migration.
Rejudging must transition the job status. Constraint edits require fresh TA
decisions against the changed requirements (the API has no constraint edit route).

`GET /labs/{labId}/review-queue` retains its array response. Each row adds
`reviewRevision`, `reviewRequired`, `sampledPass`, and `reviewReason` (`violation`,
`unsure`, `sampled-pass`, or empty). The sample is persisted, including empty
populations, and is never redrawn on reload within the same revision.

`GET /labs/{labId}/publication` returns `reviewRevision`, `required`, `reviewed`,
`pending`, `incompleteSubmissions`, and `published`. Both reads require the assigned
TA. Incomplete means a counted attempt lacks a completed job/judge result or an
Accepted attempt lacks a finding for every current constraint.

`POST /labs/{labId}/submissions/{submissionId}/constraints/{constraintId}/review`
keeps the PA3 body: `{"decision":"pass"}` or
`{"decision":"violation","evidence":[{"line":1,"text":"exact source line"}]}`.
Only current Accepted attempts can be reviewed. The server captures the current
revision, configured deduction and named reviewer, and appends history. A changed
decision invalidates an existing publication; Publish must be repeated.

`POST /labs/{labId}/publish` takes `{"reviewRevision":123}` (from the queue or
publication status). It requires the assigned TA and configured Origin. A stale
revision returns 409 `stale-review-population`; after the deadline checks above,
pending required reviews or incomplete
judging returns 409 `pending-reviews`. No client-supplied mark is accepted. A single
transaction locks the lab, checks completeness and reviews, then snapshots every
counted result. Deductions are the sum of current configured constraint deductions
for valid TA violation decisions, including optional reviewed passes; unreviewed
unsampled passes contribute zero. Repeating Publish for the same revision is safe.

`GET /submissions/{submissionId}/published-result` requires the owning student or
assigned TA. Before publication, for an earlier attempt, or after invalidation it
returns 404. Otherwise it returns `submissionId`, `reviewRevision`, `deduction`,
`publishedAt`, and `publishedBy`. Existing status/history responses keep their PA3
shape and expose no deductions. Model findings never write published results.

### PA5 FAQ-13/14 appeals and subsequent mark changes

`published_results` is the immutable baseline snapshot. The initial score is
`max(0, 10 - deduction)`. An owning student may submit one appeal for each
positive, TA-selected constraint violation in the active publication, through
`publishedAt + 7 days` inclusive, with at least one explanatory sentence.
Judge verdicts and manual marks are not appealable. The server derives the owner,
published revision, constraint and deduction; none are trusted from the request.

`POST /submissions/{submissionId}/constraints/{constraintId}/appeals` accepts
`{"explanation":"..."}`. Duplicate, late, unpublished, future-dated or
non-current deductions are rejected; another student receives 404. An appeal
transitions from `pending` exactly once to `accepted` or `rejected`.

Assigned TAs use `GET /labs/{labId}/appeals` and
`POST /labs/{labId}/appeals/{appealId}/decision` with
`{"decision":"accepted|rejected","reason":"..."}`. Both outcomes require a
non-empty reason. Acceptance appends a mark adjustment and removes that selected
deduction from the current score; rejection leaves the mark unchanged and cannot
be reopened. The appeal decision and accepted adjustment commit atomically.

`GET /submissions/{submissionId}/published-result` retains the original
`deduction`, `publishedAt` and `publishedBy` fields, and adds `originalDeduction`,
`originalMark`, current `mark`, per-deduction appeal status/reasons and
`markHistory`. History records actor, time, reason and previous/current marks.
Students poll the published result so a TA decision becomes visible without a
manual reload.

#### Appeal errors

Written down on December 22, 2026 from the behaviour of the tagged deployment; no code changed.
Every refusal uses the problem-detail envelope with the type prefix
`https://leetkob.example/problems/`, and writes no appeal, decision or mark. Checks run in the
order listed; the first one that fails is returned.

`POST /submissions/{submissionId}/constraints/{constraintId}/appeals`

| Case | Status | Type |
|---|---:|---|
| Not signed in | 401 | `unauthenticated` |
| Signed in, but not as a student | 403 | `forbidden` |
| `Origin` is not the application's | 403 | `invalid-origin` |
| An ID in the path is not a UUID | 404 | `not-found` |
| Body is not valid, or `explanation` has no letter or digit, no `.`, `!` or `?`, or is over 5,000 bytes | 400 | `invalid-request` |
| The submission belongs to **another student**, or does not exist | 404 | `not-found` |
| The student's own submission, but the lab is **not published yet** (or its publication is no longer current), or that constraint has no published deduction | 409 | `appeal-not-available` |
| More than seven days after publication | 409 | `appeal-window-closed` |
| The deduction **was already appealed**, whatever the outcome | 409 | `appeal-already-filed` |

Another student's submission and a missing one get the same answer on purpose: a 403 would confirm
that the submission exists.

`POST /labs/{labId}/appeals/{appealId}/decision`, after the assigned-TA (401, 403, 404) and `Origin` (403) checks

| Case | Status | Type |
|---|---:|---|
| Decision is not `accepted` or `rejected`, or the reason is empty or over 5,000 bytes | 400 | `invalid-request` |
| The appeal is not in this lab's active publication | 404 | `not-found` |
| The appeal **was already decided** (FAQ-14: no reopening) | 409 | `appeal-already-decided` |

TA manual corrections remain separate from appeals:
`POST /submissions/{submissionId}/manual-mark` accepts
`{"mark":0..10,"reason":"..."}` from an assigned TA. It appends a `manual`
adjustment; it does not reopen or change the outcome of an appeal. Subsequent
accepted appeals compose from the latest mark, while the publication snapshot
and earlier history remain intact.

All population writers acquire the same lab row through triggers, including direct
SQL and worker writes. Publish and review use that lock before reading the
population. A concurrent writer either commits first and is included, or follows
Publish and immediately invalidates it. Student result visibility uses one SQL
snapshot joining the publication revision to the current lab revision.
