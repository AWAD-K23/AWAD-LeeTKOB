# FAQ-02/03 Publish Admission Barrier Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ensure Publish cannot pass an on-time submission handler that is still in flight, without changing trusted receipt time or the existing review/judging gates.

**Architecture:** Add a zero-value per-Server, per-lab in-memory condition barrier. The outer ingress wrapper registers and captures `Server.Now` before session middleware; it unregisters only after middleware and transaction cleanup on every path. Publish waits for registered requests to drain, then performs the existing locked readiness check; queued judging and required TA reviews continue to block it.

**Tech Stack:** Go, Chi, pgx, PostgreSQL-backed API tests.

**Spec:** `docs/superpowers/specs/2026-12-20-faq02-faq03-publish-admission-barrier-design.md`

## Global Constraints

- Preserve strict `received_at < deadline`; the captured server timestamp remains the receipt time.
- Preserve replay/mismatch checks before late rejection and no-deadline compatibility.
- Do not use a fixed sleep, redefine receipt as lock acquisition, loosen existing guards, or expose unstable published results.
- Barrier scope assumes all submit/Publish traffic reaches the same live API process; document that it does not cover replicas or process loss.
- PostgreSQL integration tests use only a private local cluster. No push, deploy, paid calls, or rehearsal-stack changes.

## Review Focus

1. A blocked on-time submission is visible to the barrier before Publish can finish.
2. Submit registration is released only after transaction rollback/commit cleanup.
3. Once the handler drains, an unjudged submission still blocks Publish.
4. Once judging/review is complete, a subsequent Publish snapshots the counted on-time row.
5. Matching replay, mismatch, malformed request, DB rollback, and late rejection cannot leak the barrier.

---

### Task 1: PostgreSQL regression for readiness

**Files:**
- Modify: `backend/internal/api/submission_publish_race_test.go`

- [x] Replace the previous expected-conflict characterization with deterministic regressions that block receipt capture and session loading before the submit handler; Publish cannot return while either accepted on-time request is in flight.
- [x] Release the request and assert its pre-cutoff row/job commit; the in-flight Publish must not publish that incomplete job.
- [x] Complete the job and required TA review, retry Publish with the current revision, and assert the on-time submission is in `published_results`.
- [x] Run the focused PostgreSQL test against current code and confirm RED because Publish commits before the blocked request is admitted.
- [x] Commit only the failing regression test before production changes (`0801c98`).
- [x] Add the separate session-middleware race regression, observe RED before the ingress fix, and commit it (`17a95f3`).

### Task 2: Barrier and cleanup

**Files:**
- Create: `backend/internal/api/admission_barrier.go`
- Modify: `backend/internal/api/server.go`
- Modify: `backend/internal/api/submission.go`
- Test: `backend/internal/api/submission_publish_race_test.go`, `backend/internal/api/submission_deadline_test.go`

**Interfaces:**
- `admissionBarrier.begin(lab string) func()` increments active requests and returns an idempotent release function.
- `admissionBarrier.wait(ctx context.Context, lab string) error` waits for active requests to drain using a change channel, not polling/sleep.
- `Server` owns a zero-value barrier. The outer wrapper matches the POST path, parses the lab UUID, registers and samples `Server.Now` before session middleware; its deferred release runs after session middleware and transaction rollback/commit cleanup.
- Publish waits before `reviewPopulation`; its existing transaction lock, revision, deadline, judging and TA-review checks remain authoritative.

- [x] Add barrier unit tests for concurrent begin/release, idempotent release, context cancellation and reuse after drain. The integration regression supplied the pre-fix RED; unit tests characterize the new implementation.
- [x] Implement the minimal condition-channel barrier.
- [x] Make submit register before clock capture and ensure rollback/commit defers run before barrier release.
- [x] Make Publish wait before taking the lab lock and preserve existing deadline and progress checks.
- [x] Run focused regression and barrier tests; confirm the in-flight Publish is blocked and then returns stale/pending rather than committing incomplete results.
- [x] Commit the barrier implementation (`6f086d4`) and close the pre-session gap in `f71fe5e`.

### Task 3: Retry and failure cleanup

**Files:**
- Modify: `backend/internal/api/submission_deadline_test.go`
- Modify: `backend/internal/api/submission_publish_race_test.go`

- [x] Add PostgreSQL coverage that matching replay and mismatched-key requests after cutoff return their existing results and release the barrier.
- [x] Add malformed-request and forced job-insert failure cases; assert rollback and that Publish is not left waiting.
- [x] Retain the strict equality/after no-write and no-deadline tests.
- [x] Run focused tests and commit (`ede4ae6`).

### Task 4: Contracts, verification, checkpoint

**Files:**
- Modify: `docs/contract/publication.md`
- Modify: `docs/PA5/FAQ02-03-SUBMISSION-FREEZE-VERIFICATION.md`
- Modify: `AI-LOG.md`
- Modify this plan with completed checkboxes.

- [x] Document readiness behavior and the single-live-API-process assumption; note multi-replica/restart limits.
- [x] Add same-revision Publish stability regression RED (`a8cc3fe`) and keep its publication timestamp/results unchanged on retry (`6f07535`).
- [x] Run full backend PostgreSQL tests, both focused race regressions three times, API race detector, `go vet`, Go formatting, and `git diff --check`.
- [ ] Verify exact final SHA and clean worktree; stop only the private test database. No remote operations.
