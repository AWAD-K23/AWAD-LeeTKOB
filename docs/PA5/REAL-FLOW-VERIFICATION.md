# Real worker → review → Publish → appeal — local C2 evidence

**Product SHA:** `a32286d38d579cd25ba97a83f06380f0116fe74f`.  
**Verifier:** `scripts/pa5-c2-real.cjs` (separate from the product archive).  
**URL:** `http://localhost:18089` (isolated WSL Compose, not public HTTPS).  
**Mode:** real restricted Docker sandbox; `MODEL_OFF=1`; key unset.

The existing project `pa5c2-1797738300-249317` was reused, with its existing
PostgreSQL volume, network and ports. API/web were rebuilt from the exact Git
archive; migrations advanced to 11. No unrelated project or dirty main was
changed. The trusted worker runs separately on the WSL host; student containers
have no host mounts or Docker socket.

## Successful run, Dec 20 (UTC)

| Time | Action / assertion |
|---|---|
| 11:20:26.949 | Admin/TA UI created fresh class and lab, cutoff 11:22:00Z |
| 11:20:31.070 | Student UI submitted real C++; queued submission `72c103d4-8313-44f4-ad4c-fd8f33e989ed` |
| 11:21:27.825 | Real worker returned Accepted; student result updated with zero reload/navigation |
| 11:22:04.270 | Elapsed cutoff but one required hard-rule review pending: Publish button disabled; server returned 409 `pending-reviews`; student published-result returned 404; early appeal returned 409 |
| 11:22:04.790 | Assigned TA clicked Confirm violation using exact line 5 evidence; published result still hidden before Publish |
| 11:22:08.576 DB | Actual UI Publish persisted original deduction 3, mark 7 |
| 11:22:11.307 | Already-open student result showed mark 7 and deduction through polling |
| 11:22:14.447 DB | Actual TA Accept control decided the student's newly filed appeal with reason |
| 11:22:17.084 | Same open student page showed current mark 10, original mark 7, actor/time/reason history; zero further navigations/reloads |

TA decision is a deliberate rehearsal override; it is **not** a claim that the
program did not call the banned function. The scanner correctly found
`std::sort` at line 5.

## Evidence

- [Machine-readable timestamps/assertions](evidence/real-flow/result.json).
- [Read-only persisted-row reconciliation](evidence/real-flow/database.json).
- [Queued](evidence/real-flow/01-queued.png),
  [live judge result](evidence/real-flow/02-judge-live.png).
- [Pending Publish blocked](evidence/real-flow/03-pending-publish-blocked.png),
  [student before Publish](evidence/real-flow/04-before-publish.png).
- [Published deduction](evidence/real-flow/05-published-live.png),
  [live appeal mark update](evidence/real-flow/06-appeal-live.png),
  [TA final state](evidence/real-flow/07-ta-final.png).
- [Worker invocation](evidence/real-flow/worker.txt),
  [actual sandbox settings](evidence/observability/sandbox.jsonl),
  [image provenance/model ledger](evidence/observability/provenance.txt).

No judge, review or publication rows were seeded. Accounts were provisioned
using the existing administrative command; class, lab, submission, TA review,
Publish and appeal transitions used the actual application paths.

## First failures retained

1. [First attempt](evidence/real-flow/first-attempt.json) stopped before submission:
   async class default selected the TA's other class.
   [Read-only diagnosis](evidence/real-flow/class-incident-database.json) shows 80
   load-account enrollments, zero submissions/publications in that wrong lab.
   The harness now explicitly selects the intended class using the normal control.
2. [Second attempt](evidence/real-flow/second-attempt.json) did run a real
   sandbox judge, but its unquoted `std::sort` rule was outside the documented
   backtick hard-rule format and remained `semantic_pending`. The harness was
   corrected; no stored verdict was overwritten or relabeled.

Both were harness/setup errors, not a reason to weaken authorization, the
scanner, the publication gate or model-off handling. No product-code fix was
bundled.

## Scope limits

This closes the requested **one-fresh-submission local hard-rule flow**.
The prior [seeded separate-context Accept/Reject rehearsal](FAQ13-14-APPEALS-VERIFICATION.md)
remains separate evidence for rejection/terminal status. Neither run proves a
current public tagged release, two-student semantic-provider walkthrough, paid
model accuracy, complete distributed tracing, or rubric-wide C2 PASS.
