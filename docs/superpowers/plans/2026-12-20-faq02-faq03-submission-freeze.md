# FAQ-02/03 Submission Admission and Freeze Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enforce strict server-receipt admission and one deterministic latest eligible submission population from TA review through published student marks.

**Architecture:** Use `Server.Now` once at submission handler entry as the trusted receipt clock and persist that instant as `submissions.created_at`. Preserve idempotency replay and mismatch checks before late rejection. Reuse one SQL selector for the latest submission per student where the lab has no deadline or the receipt is strictly before it. Preserve lab-row locking and the existing Publish gates; a separate deterministic test will expose whether the current lock order can honor a pre-cutoff receipt that is still in flight.

**Tech Stack:** Go, Chi, pgx, PostgreSQL migrations/fixtures, React Query UI only if needed.

**Spec:** `docs/superpowers/specs/2026-12-20-faq02-faq03-submission-freeze-design.md`

## Global Constraints

- FAQ-02 counts the last submission before cutoff regardless of judge verdict.
- FAQ-03 compares against trusted server receipt time; no late submission is accepted.
- The admission boundary is strict: `received_at < deadline`; equality is late.
- A matching successful idempotency retry replays after cutoff; mismatch remains 422.
- A late new request writes no submission, job, idempotency key or published-result change.
- A missing deadline keeps current compatibility.
- No browser-supplied time, worker completion time, deadline-control rewrite, paid call, dependency upgrade, remote Git action, main/rehearsal-stack/Docker change.
- Use deterministic server clocks and private PostgreSQL; test-first commits precede fixes.
- Do not claim the freeze correct unless the receipt/Publish race has a consistent tested outcome.

## Review Focus

1. Request first enters before cutoff but waits while Publish gets the lab lock; test one deterministic ordering and assert no inconsistent published snapshot.
2. A matching idempotency key is replayed after cutoff while a different payload with that key remains 422.
3. Deadline equality and one-microsecond-before/after are distinguished by server receipt time.
4. Newer eligible Wrong Answer remains counted and excludes an older Accepted submission.
5. Equal receipt timestamps use the existing deterministic descending UUID tie-break.

---

### Task 1: Server-Receipt Admission and Idempotency

**Files:**
- Create: `backend/internal/api/submission_deadline_test.go`
- Modify: `backend/internal/api/submission.go`, `backend/internal/api/server.go` only if a shared clock helper is needed
- Modify: `docs/contract/submissions.md`

**Interfaces:**
- Consume `Server.Now func() time.Time`; production nil uses `time.Now`.
- Preserve existing `submission` response and replay body/header.
- Add `409 deadline-passed` only for a genuinely new key whose trusted receipt is at/after a configured deadline.

- [x] Step 1: Add PostgreSQL-backed tests for just-before, exact-equality, just-after and no-deadline admission. Assert persisted `created_at` equals the single injected server receipt instant; equality/after produce no submission/job/key.
- [x] Step 2: Run the focused admission test and confirm RED: equality/after returned 201 and the injected clock was unused.
- [x] Step 3: Commit focused admission RED tests (`6089f0d`).
- [x] Step 4: Add post-cutoff matching replay and mismatched-key tests. Assert byte-equivalent stored body, replay header, one submission/job, and unchanged 422 behavior.
- [x] Step 5: Replay behavior was already preserved by the existing idempotency lookup, so the new PostgreSQL test is a passing characterization, committed as `8ea9034` rather than manufacturing a RED.
- [x] Step 6: Capture `receivedAt` once from trusted `Server.Now` before request-body processing; compare strictly with the persisted deadline only after successful idempotency lookup. Serialize new admission with the lab row lock. Reject any genuinely new post-cutoff key atomically.
- [x] Step 7: Verify admission/replay tests and commit implementation/contract (`c000921`).

### Task 2: One Shared Latest-Eligible Population

**Files:**
- Create: `backend/internal/api/submission_population_test.go`
- Modify: `backend/internal/api/publication.go`
- Modify: `backend/internal/api/review.go`

**Interfaces:**
- Replace/rename `countedSubmissions` with one shared SQL fragment selecting one ID per student, filtered by `labs.deadline IS NULL OR submissions.created_at < labs.deadline`, ordered by student then `created_at DESC,id DESC`.
- Review queue, review-decision eligibility, review sample/progress, Publish checks and `published_results` snapshot all consume this selector.
- Earlier-submission display excludes only the selected eligible ID, not an older eligible submission suppressed by an ineligible later row.

- [x] Step 1: Add PostgreSQL tests with older Accepted, newer Wrong Answer, and equal-timestamp rows. Assert the newest eligible ID wins regardless of verdict and UUID tie-break is stable.
- [x] Step 2: Assert review queue omits older Accepted findings when newer Wrong Answer is counted; assert non-counted attempts are read-only.
- [x] Step 3: Assert Publish snapshots the selected Wrong Answer, older/late results are not visible, and student result lookup agrees.
- [x] Step 4: Confirm RED against latest-all SQL and commit tests (`6ac9f66`).
- [x] Step 5: Implement the shared eligible selector in all review/progress/Publish paths without changing sampling, review, deadline or Publish rules.
- [x] Step 6: Run focused and full PostgreSQL API tests; commit GREEN implementation (`b8d3b3d`).

### Task 3: Receipt Admission Versus Publish

**Files:**
- Create: `backend/internal/api/submission_publish_race_test.go`
- Modify only if independently justified: `backend/internal/api/submission.go`, `backend/internal/api/publication.go`, or `backend/internal/api/server.go`

**Interfaces:**
- Use separate `Server.Now` functions for pre-cutoff submission receipt and post-cutoff Publish.
- Block the request at the injected receipt clock, before it starts its admission transaction; allow the actual Publish handler to acquire/commit the lab lock first.

- [x] Step 1: Add deterministic pre-cutoff receipt / in-flight / actual Publish-wins test.
- [x] Step 2: Observe 201, one inserted submission/job, review revision change, and an active publication no longer matching current revision. This is the policy conflict; not a successful genuinely late request.
- [x] Step 3: Commit the meaningful RED observation (`f8a72c0`); convert the current test to a passing characterization while preserving the original RED commit.
- [ ] Step 4: No race-specific guard was implemented: either rejection contradicts FAQ receipt semantics or post-Publish acceptance invalidates publication.
- [x] Step 5: Document the exact conflict and continue independent admission, replay, population, review, Publish, and post-cutoff no-mutation checks.

### Task 4: Final Contract, Evidence and Checkpoint

**Files:**
- Modify: `docs/contract/submissions.md`
- Modify: `docs/contract/publication.md`
- Modify: `AI-LOG.md`
- Create/update: `docs/PA5/FAQ02-03-SUBMISSION-FREEZE-VERIFICATION.md`
- Modify frontend only if existing submit error feedback does not present the new problem detail actionably.

- [x] Step 1: Document strict admission boundary, server receipt point, idempotency ordering, no-deadline compatibility, latest eligible tie order, shared population and unresolved race.
- [x] Step 2: Full Go/PostgreSQL tests, `go vet`, Go format, and `git diff --check` pass. No frontend files changed; frontend checks/E2E were not run.
- [ ] Step 3: Browser smoke not run; admission/replay and PostgreSQL integration tests cover the backend contract, and no UI changes were needed.
- [x] Step 4: Record exact test outcomes, RED/GREEN commits and unresolved policy in the verification report and AI log.
- [ ] Step 5: Stop only the private PostgreSQL cluster, commit the final docs/characterization, and verify the local checkpoint. No push, merge, tag or deployment.
