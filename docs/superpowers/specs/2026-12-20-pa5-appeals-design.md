# PA#5 appeal flow design

**Status:** Authorized local implementation design based on the user-verified
product-owner FAQ at
https://github.com/tkob-team/LeeTKOB-FAQ/blob/main/FAQ.md and the local PA#5
rubric. FAQ-11 through FAQ-14 were read from repository blob
`4522687ccdab0bd5d7f6e3c0060410d7bc05bd44`.

## Intent

Let a student challenge one of their own published constraint deductions once,
within seven days of publication, and let an assigned TA accept or reject with
a recorded reason. An accepted appeal removes only that deduction. Students
see the current mark and decision reason promptly while the original published
snapshot and all mark changes remain auditable.

## Requirements and constraints

- Score is `max(0, 10 - total deductions)` (FAQ-11).
- Appeals are for an individual constraint deduction on the student's own
  published result, are filed within seven days after publication, and need at
  least one sentence explaining why the constraint was not violated (FAQ-13).
- Only an assigned TA may decide, and both accepted and rejected decisions
  require a reason. A rejected appeal is terminal (FAQ-14).
- Judge outcomes and TA-entered marks are not appealable. A later manual mark
  correction is a separate assigned-TA operation with its own reason and
  before/after history (FAQ-12/14).
- Keep `published_results` as the original publication snapshot. Append
  appeal decisions and mark-adjustment events rather than rewriting that
  baseline. Preserve actor, time, reason, previous mark and resulting mark.
- Enforce role, ownership, assignment, publication, deduction and time-window
  checks on the server. No new dependencies or external side effects.
- Student published-result view polls for server changes; mutation success
  invalidates/refetches related queries so marks and reasons appear without a
  manual reload.

## Approaches

1. **Overwrite `published_results.deduction`.** Smallest schema change, but
   loses the original snapshot and makes appeal/manual correction history hard
   to distinguish. Rejected.
2. **Store appeal rows and append-only mark adjustment events; derive current
   mark from the baseline plus the latest event.** Chosen: preserves source
   publication data and provides an explicit audit trail without a second
   mutable grade source.
3. **Add mutable current-mark rows and separate history.** Faster reads but
   adds a synchronization invariant between current state, history and appeal
   decisions. Rejected as unnecessary for this flow.

## Proposed interfaces

- `GET /submissions/{submissionId}/published-result`: retain existing fields
  and add original/current mark, itemized deductions with appeal state and
  reasons, and mark history.
- `POST /submissions/{submissionId}/constraints/{constraintId}/appeals`:
  student explanation; creates one pending appeal for the active published
  deduction.
- `GET /labs/{labId}/appeals`: assigned-TA queue with student, deduction,
  explanation and state.
- `POST /labs/{labId}/appeals/{appealId}/decision`: assigned TA chooses
  `accepted` or `rejected` and supplies a non-empty reason.
- `POST /submissions/{submissionId}/manual-mark`: assigned TA supplies a
  mark from 0 through 10 and a non-empty reason. This does not reopen or
  change an appeal.

## Non-goals

No appeal of judge verdicts, manual marks, or pre-publication review findings;
no reopening/resubmission of a decided appeal; no deployment, external
publication, or paid services.
