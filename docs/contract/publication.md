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

**Release blocker:** this backend transition is not a standalone release. No
deadline-update route exists in this base. The immediate companion slice must
provide an assigned-TA-only configuration API and UI for existing labs, expose
deadline/readiness to the UI, and require/input a deadline in new-lab creation.
Do not strand legacy labs or bypass the gate with direct SQL as the product
workflow. Deadline editing/audit rules need to be explicit before that API ships.
Late-submission admission and counted-submission freeze remain separate work;
this slice alone does not enforce FAQ-02/03. Appeals remain separate.

## Existing review and result semantics

The counted submission is the latest `(created_at, id)` for each student in a lab,
including pending and failed attempts. Earlier attempts remain read-only. Accepted
counted attempts contribute one finding per current lab constraint. Every violation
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

All population writers acquire the same lab row through triggers, including direct
SQL and worker writes. Publish and review use that lock before reading the
population. A concurrent writer either commits first and is included, or follows
Publish and immediately invalidates it. Student result visibility uses one SQL
snapshot joining the publication revision to the current lab revision.
