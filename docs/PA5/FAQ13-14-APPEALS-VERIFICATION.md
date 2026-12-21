# PA5 FAQ-13/14 Appeals Verification

**Date:** 2026-12-20  
**Scope:** Local-only student appeals, assigned-TA decisions, and separate manual
correction. No push, merge, tag, deployment, submission, or paid calls.

## Contract exercised

- One appeal per current published constraint deduction, within seven days of
  publication, with a sentence explaining why it was not violated.
- Assigned TA accepts or rejects with a reason; rejection is terminal.
- Acceptance removes the appealed deduction from the current mark.
- Original `published_results` deduction and mark remain unchanged; event history
  carries actor, timestamp, reason and before/after marks.
- TA manual correction is a separate event and does not reopen an appeal.

## PostgreSQL and HTTP tests

`backend/internal/api/appeals_test.go` uses an isolated schema per test against a
private PostgreSQL 18 cluster on `127.0.0.1:55434`. It covers concurrent duplicate
appeal creation, one transition under concurrent accept/reject, ownership and TA
assignment, inclusive seven-day boundary, future/late/unpublished refusals,
required sentence/reasons, accepted mark changes, rejected terminal state,
immutable baseline, and separate manual history.

Observed RED before routes/schema: the published result lacked current/original
mark fields and appeal/manual-mark requests returned 404. The test-only commit is
`2c158ee` (`test(api): specify per-deduction appeal flow`).

## Isolated browser/API rehearsal

A separate database, `pa5_appeals_rehearsal`, and temporary accounts were used;
no Compose or project database was touched. A student submission with two
reviewed deductions was seeded locally and published in that test database. The
new C2 evidence run used Playwright with separate authenticated student and TA
browser contexts.

- Before publication, the student's appeal request returned **409**.
- A different student trying to appeal the submission returned **404**.
- The student submitted one appeal for each deduction using the actual student
  form controls.
- With the student result page open in its own authenticated context, the
  assigned TA clicked **Accept and remove deduction** for “Use iterative merge
  sort” and **Reject appeal** for “Keep auxiliary storage linear”, each with a
  reason.
- Without reloading the student page, polling showed current mark **7 / 10**
  (original **5 / 10**) and both TA reasons/statuses.
- Reopening the rejected appeal returned **409**.
- Student result endpoint returned **200**, with original deduction **5**,
  current mark **7**, original mark **5**, both final statuses/reasons and one
  appeal history entry (**5 → 7**), including TA actor and timestamp.
- Both student and TA pages had no uncaught browser errors.

Screenshots and machine-readable Playwright assertions are checked in under
[`evidence/`](evidence/):

- [`FAQ13-14-student-live-result.png`](evidence/FAQ13-14-student-live-result.png)
- [`FAQ13-14-ta-decisions.png`](evidence/FAQ13-14-ta-decisions.png)
- [`FAQ13-14-playwright-results.json`](evidence/FAQ13-14-playwright-results.json)

This is a seeded fixture rehearsal: judge result, TA reviews and the publication
snapshot were inserted into the isolated local database. It is **not** a
judge-to-Publish workflow rehearsal. No paid semantic/model call was made; this
is **not** paid semantic verification.

## Checks

Final full-suite, vet, frontend and format outputs are recorded in the adjacent
AI log entry. Local commits are:

- `2c158ee` — PostgreSQL RED test contract.
- `e4bb0464f3ab6f0740141f21ab98d21acd6312b2` — backend API and migration.
- `fb5716a6095457c2263bbb651b850f8081080d6e` — student/TA UI and documentation.

The private API, frontend and PostgreSQL processes were stopped after rehearsal.
The isolated temporary database files were retained under the approved temp
directory; they were not deleted. No external Git operation was performed.
