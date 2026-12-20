# Deadline Recovery API/UI Implementation Plan

> **For agentic workers:** execute inline with test-driven-development.

**Goal:** Recover never-published legacy labs with one audited TA deadline set;
require deadline input for new labs and show server-authoritative Publish state.
**Architecture:** POST `/labs/{labId}/deadline`, assigned TA + Origin, strict
timestamp input reused from creation. Lab row lock serializes configuration and
Publish. Nullable-to-explicit only, with unique per-lab audit record. Add
deadline/readiness fields to existing TA publication read. Reuse existing panels,
buttons, form/layout classes and timezone-explicit datetime-local input.
**Tech stack:** Go/pgx/PostgreSQL, React Query/TypeScript, Playwright.
**Spec:** The coordinator's December 20 request in this session, recorded below.

## Binding design / constraints

Only the assigned TA may set a valid deadline once if none exists and the lab has
never been published (including historical/inactive publications). No general
rewrite, silent legacy date, student extension or post-publication mark change.
Persist actor, database time, previous NULL and explicit new instant atomically.
POST returns existing problem details; concurrent second attempt returns conflict.
GET publication exposes deadline, whether elapsed, configuration availability,
and canPublish using server time plus the existing review gate. UI never bypasses
API authorization. New-lab UI requires local datetime, labels browser timezone,
converts to an explicit UTC instant; recovery warns it is a one-time action.

No push/merge/tag/deploy/model call. Current isolated branch only; no main,
provisional DB or Codex work. New private native PostgreSQL cluster and test data.
Old cluster stopped verified and prior checkpoint `a99e9a3` clean; do not redo
previous checks without changed-code need.

PR29 inspected through Composio at about 05:51 UTC: open at `cc09ea5…`; it changes
review/workspace publication/result UI, but not labs form or backend deadline API.
Use a separate `components/publication.tsx` and minimal insertions into those
overlap files, never copy/merge PR29. Current Classroom announcements unchanged
(17, no next page); FAQ-03/12 previously read, no conflict identified for this
one-time legacy configuration policy. Late admission/counting remain separate.

## Review focus

- Existing/historical publication must block configuration even if inactive.
- Two configurations cannot overwrite or produce two audits.
- Publish cannot observe half-configured state; lock before reading/checking.
- Wrong role/class/origin must create no deadline or audit.
- UI state must refresh from server after conflicts and review decisions.
- Missing input, timezone conversion, reload persistence and no rewrite action.

## Tasks / ledger

- [x] API tests first: valid set/audit, invalid/missing/null/extra fields,
  assigned TA and wrong-role/class/origin checks, repeat refusal. Commit RED.
  Implement `deadline.go`, migration 00010 and POST route; commit GREEN.
- [x] Historical-published guard and real concurrent set/set and set/Publish
  tests. Commit failing published test before its guard; verify lock outcomes.
- [x] Publication readiness API tests with deterministic clock. Commit RED,
  add fields/read server deadline/time under lab lock; commit GREEN.
- [x] Browser tests first for required new-lab deadline, recovery/readiness
  panels and conflict states; commit RED before UI changes. Implement themed
  shared components, UTC conversion, server polling/invalidation.
- [x] Run backend changed-code/full PostgreSQL suite and frontend checks/E2E.
  Run a real signed-in browser workflow against private API/DB, not mocks.
  Capture exact results, commit evidence/AI log and stop only our processes.

Verification notes and exact command results are recorded in
`docs/PA5/FAQ12-DEADLINE-VERIFICATION.md`. The private real-browser PostgreSQL
smoke used an isolated native PostgreSQL 18 cluster and was removed after use.

Self-review only under no-paid-model constraint; independent human review still
needed before integration. Appeals and late-submission enforcement remain next
slices. No full C2 or release-readiness claim.
