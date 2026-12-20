# FAQ-02/03 Submission Admission and Population Verification

**Date:** 2026-12-20  
**Branch:** `pa5/faq12-deadline-20261220`  
**Base:** `018faf48975239d24d025b1259a837ea50684f88`

## Outcome

Strict server-receipt admission and latest eligible population selection are
implemented and locally verified with PostgreSQL. **The population freeze is
not complete:** a deterministic in-flight race exposes a policy conflict
between accepting every pre-cutoff receipt and preventing post-Publish
population invalidation. The branch must not be described as fully frozen until
the product owner chooses policy for this exact ordering.

## Verified behavior

- The API captures one trusted `Server.Now` instant at handler entry, stores it
  as `created_at`, and considers a new submission eligible only when
  `received_at < deadline`. Equality and later are rejected with 409
  `deadline-passed` and no submission/job/idempotency row.
- No-deadline labs remain open.
- A matching successful idempotency request replays the saved 201 after cutoff;
  different payload under that key remains 422.
- Review queue, review decision eligibility, review progress and Publish use one
  latest-eligible selector ordered by `(created_at DESC, id DESC)`. A newer
  eligible Wrong Answer excludes an older Accepted result. Post-cutoff rows are
  excluded. Publish snapshots the selected ID, and only that student's counted
  result is visible.
- Genuinely post-cutoff admission after Publish is rejected without changing
  submissions, jobs or the review revision.

## Unresolved deterministic ordering

`TestPreCutoffReceiptPublishLockPolicyConflict` blocks a request immediately
after it captures `deadline−1µs`, while it is still before its admission
transaction. Publication status and Publish then acquire/commit the lab lock
after the deadline with an empty population. Releasing the pre-cutoff request
produces:

- submission response: **201 Created** with `createdAt=deadline−1µs`;
- one submission and one durable job are inserted;
- `review_revision` advances (the test observes a positive delta);
- the active publication row remains stored, but its revision no longer equals
  the current lab revision, so it is not the current visible publication.

Rejecting this request would contradict strict FAQ receipt-time admission;
accepting it invalidates the publication after Publish. The existing lab-row
lock cannot preserve both properties when the request has not reached the
lock before Publish. No ingress reservation, waiting policy, or alternative
receipt linearization was authorized. The red test that first exposed the
outcome is preserved in commit `f8a72c0`; the current test is a passing
characterization of the conflict.

## Test-first commits

- `6089f0d` — strict cutoff/no-deadline PostgreSQL RED (before admission code).
- `8ea9034` — replay-after-cutoff and key-mismatch characterization.
- `c000921` — trusted receipt admission and contract behavior.
- `6ac9f66` — latest eligible population PostgreSQL RED (before selector fix).
- `b8d3b3d` — shared selector, review/Publish/student-result regression coverage.
- `f8a72c0` — pre-cutoff receipt versus Publish race RED and exact conflict.

Existing publication test data was adjusted to use timestamps before its
configured 2000 deadline. The prior fixture used `now()` after that deadline,
which is no longer an eligible submission under FAQ-02/03; business assertions
were not relaxed.

## Commands and environment

The tests use a private native PostgreSQL 18 cluster under
`%LOCALAPPDATA%\Temp\opencode\faq23-pg`, listening only on `127.0.0.1:55433`.
It is not the rehearsal Compose database. Set `TEST_DATABASE_URL` to
`postgres://postgres@127.0.0.1:55433/postgres?sslmode=disable` for integration
tests. The temporary cluster should be stopped after final checks.

## Remaining handoff

Resolve the in-flight receipt/Publish policy before claiming the counted
population is frozen. Appeals remain a separate handoff. No push, merge, tag,
deployment, paid call, or rehearsal-stack change was made.
