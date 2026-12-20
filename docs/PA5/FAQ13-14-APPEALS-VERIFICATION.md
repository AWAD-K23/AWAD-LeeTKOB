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
reviewed deductions was seeded locally and published in that test database.

- Before publication, the student's appeal request returned **409**.
- A different student trying to appeal the submission returned **404**.
- The student submitted one appeal for each deduction in the browser UI.
- The assigned TA accepted “Use merge sort” with a reason and rejected “Avoid
  quadratic complexity” with a reason through the local browser/API session.
- Reopening the rejected appeal returned **409**.
- A separate TA manual correction from 7 to 8 returned **200**.
- The student's result endpoint returned **200** with current mark **8**, original
  mark **5**, original deduction **5**, accepted/rejected statuses and reasons,
  plus two history entries: appeal **5 → 7** and manual correction **7 → 8**.
- The student page showed current **8 / 10**, original **5 / 10**, both final
  statuses and both TA reasons after refetch/reload. The live API evidence confirms
  the same current/original marks and actor/reason/time history.
- Browser console had no errors.

The decision buttons were visible and reason validation worked, but Chromium's
click operation failed with `DOM.getNodeForLocation failed`; the decisions were
therefore submitted through same-origin `fetch` in the browser page. This is an
API rehearsal, not evidence that the TA decision buttons were clicked.

## Checks

Final full-suite, vet, frontend and format outputs are recorded in the adjacent
AI log entry. Local commits are:

- `2c158ee` — PostgreSQL RED test contract.
- `e4bb0464f3ab6f0740141f21ab98d21acd6312b2` — backend API and migration.
- `fb5716a6095457c2263bbb651b850f8081080d6e` — student/TA UI and documentation.

The private API, frontend and PostgreSQL processes were stopped after rehearsal.
The isolated temporary database files were retained under the approved temp
directory; they were not deleted. No external Git operation was performed.
