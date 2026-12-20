# FAQ-12 Deadline Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans inline. Steps use checkbox syntax.

**Goal:** Persist optional lab deadlines and enforce FAQ-12's deadline gate.
**Architecture:** Nullable PostgreSQL timestamp; strict explicit JSON validation;
lab-locked server check with injectable clock, followed by existing review gate.
**Tech Stack:** Go, pgx, PostgreSQL; native Windows test cluster.
**Spec:** `docs/superpowers/specs/2026-12-20-faq12-deadline-design.md`

## Global Constraints

- Base `0ac368eff00e2fb3d974d1b22446e249277891f6`, own branch/worktree only.
- No fabricated legacy deadline, no production DB or model calls.
- Test commit precedes each corresponding fix commit.
- No push, merge, tag, deployment or unrelated Docker changes.
- Legacy configuration API/UI and required new-lab input block release.

## Review Focus

- Explicit null/zero/invalid/offset timestamps: validation and atomicity tests.
- Nullable migration: upgrade a real legacy row without a fabricated value.
- No deadline: return 409 and write no publication/results.
- Future/equal/past instants: fixed clock, no sleeps, boundary test.
- Elapsed deadline with pending reviews: still 409 and no result leakage.

### Task 1: Creation/persistence

Files: new `backend/internal/api/deadline_test.go`,
`backend/migrations/00009_lab_deadline.sql`; modify `backend/internal/api/lab.go`.
Interface: optional JSON `deadline`, SQL nullable `labs.deadline timestamptz`.

- [ ] Add real API tests for explicit valid/invalid deadlines, omission, persistence,
  and legacy migration; run `go -C backend test ./internal/api -run 'Test(CreateLabDeadline|DeadlineMigration)' -count=1 -v`.
- [ ] Observe RED, save output and commit tests only.
- [ ] Add migration and strict input validation/persistence; observe GREEN; commit.

### Task 2: Missing deadline gate

Files: `deadline_test.go`, `publication.go`, existing `publication_test.go`.
Interface: POST Publish returns 409 `deadline-required` when null.

- [ ] Add `TestPublishRequiresDeadline`; run targeted test, observe HTTP 200 vs
  required 409 and commit only test.
- [ ] Add locked deadline read/refusal; adapt old publication fixture to explicit
  elapsed deadline (not loosen assertions); run both tests GREEN and commit fix.

### Task 3: Deterministic time boundary

Files: `deadline_test.go`, `publication.go`, `server.go`.
Interface: `Server.Now func() time.Time`, nil means real server clock.

- [ ] Add `TestPublishDeadlineBoundary`, cases before/at/after, plus elapsed
  deadline + pending-review denial; run RED, commit only tests.
- [ ] Implement future-deadline gate after lock; run boundary and full API suite
  GREEN; commit fix.

### Task 4: Verify and document

- [ ] Run all Go tests with private PostgreSQL, vet, format check; record exact
  executed/skipped tests and self-review findings.
- [ ] Update endpoint contract, AI-LOG and evidence; state release blockers and
  next frontend/appeals slices. Commit local docs only.
