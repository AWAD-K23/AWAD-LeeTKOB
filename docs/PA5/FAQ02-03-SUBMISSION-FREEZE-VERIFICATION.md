# FAQ-02/03 Submission Admission and Population Verification

**Date:** 2026-12-20  
**Branch:** `pa5/faq12-deadline-20261220`  
**FAQ-02/03 base:** `018faf48975239d24d025b1259a837ea50684f88`
**Barrier follow-up starts at:** `d06a5182443f2b600b226d347a3e0bc4f24e6776`

## Outcome

Strict server-receipt admission, latest eligible population selection and an
in-process Publish readiness barrier are implemented and locally verified with
PostgreSQL. The follow-up closes the previously observed live-process ordering:
Publish waits for an on-time submission handler to commit/roll back, then the
existing judging/review completeness guard prevents incomplete publication.
The guarantee is scoped to one live API process per lab; it is not a
cross-replica or crash-durable fence.

## Verified behavior

- The outer API ingress wrapper captures one trusted `Server.Now` instant before
  session middleware, and the handler stores it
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
- Publish waits while a pre-cutoff submission handler is held in flight. After
  admission commits, the first Publish cannot complete while its job is
  incomplete. After job completion and required TA review, a subsequent Publish
  includes that submission in `published_results`.
- A second regression blocks session loading after the outer API ingress has
  captured a pre-cutoff receipt. Publish remains fenced while that request is
  still inside session middleware.
- Matching replay and mismatch paths drain their barrier registration. Malformed
  JSON and forced job-insert failure both release the registration; the latter
  rolls back the submission transaction and permits an empty Publish.
- Repeating Publish for the same current revision leaves `published_at` and the
  published snapshot unchanged.

## Previous RED and resolution

The prior `f8a72c0` RED exposed this exact ordering: a request at
`deadline−1µs` was paused before admission while Publish committed an empty
snapshot first. That observation motivated `0801c98`, a new failing regression
that verifies Publish does not return while the on-time handler is in flight.

The fix in `6f086d4` adds a condition-channel barrier around submit handler
lifecycle and waits before Publish's existing row lock. The receipt remains the
trusted clock sample, not lock acquisition. The completed regression includes
required TA review and verifies the later snapshot contains the on-time attempt.
Final review also found session loading precedes the submit handler; `17a95f3`
is a PostgreSQL RED for that gap. `f71fe5e` moves registration and timestamp
capture to the outer HTTP wrapper before session middleware.

## Test-first commits

- `86d586f` — barrier design and implementation plan.
- `6089f0d` — strict cutoff/no-deadline PostgreSQL RED (before admission code).
- `8ea9034` — replay-after-cutoff and key-mismatch characterization.
- `c000921` — trusted receipt admission and contract behavior.
- `6ac9f66` — latest eligible population PostgreSQL RED (before selector fix).
- `b8d3b3d` — shared selector, review/Publish/student-result regression coverage.
- `f8a72c0` — pre-cutoff receipt versus Publish race RED and exact conflict.
- `0801c98` — Publish readiness PostgreSQL RED before the barrier fix.
- `6f086d4` — per-lab process-local barrier and in-flight Publish regression GREEN.
- `ede4ae6` — barrier concurrency, replay and failure-cleanup coverage.
- `a8cc3fe` — repeated Publish stability PostgreSQL RED.
- `6f07535` — repeated Publish now returns without updating existing results.
- `17a95f3` — session-middleware ordering PostgreSQL RED.
- `f71fe5e` — ingress-level receipt/barrier fence before session loading.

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

Executed after the readiness-barrier and idempotent-Publish changes:

- `go -C backend test ./... -count=1` — passed (private PostgreSQL configured).
- `go -C backend test ./internal/api -run '^TestPublishWaitsForOnTimeAdmissionAndIncludesSubmission$' -count=3` — passed all three runs.
- `go -C backend test ./internal/api -run '^TestPublishWaitsForRequestBeforeSessionMiddleware$' -count=3` — passed all three runs.
- `go -C backend test -race ./internal/api -count=1` — passed.
- `go -C backend vet ./...` — passed.
- `node scripts/check-go-format.mjs` — passed.
- `git diff --check` — passed after removing report formatting whitespace.

## Remaining handoff

Production must route all submission and Publish requests for a lab to the same
live API process. Horizontal replicas, rolling requests across multiple API
processes, and process loss while a request is in flight need a durable/shared
admission protocol and are not covered here. Appeals remain a separate
handoff. No push, merge, tag, deployment, paid call, or rehearsal-stack change
was made.
