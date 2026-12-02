# Self-assessment - PA4

Team: 23120131 - Pham Bao Huy; 23120135 - Tran Anh Khoa; 23120143 - To Thanh Long.

**Draft claim: 57 / 100.** This is a conservative estimate, not a measured held-out score. Final submission, deployment, tag CI and marking credentials remain outstanding.

| Criterion | Maximum | Claim | Evidence and limitations |
| --- | ---: | ---: | --- |
| Eval gates CI | 20 | 17 | [PA4 report](PA4.md#ci-evaluation-and-forks) documents required fresh real-model evaluation, unchanged scoring, the blocked PR, own cases, repeated runs and cost. The latest main run failed, so stability and final tag CI are not established. |
| Held-out run | 20 | 8 | Estimate only: [main CI](PA4.md#pr-versus-main-repeat-november-28) had one wrongful official finding; the [new local run](PA4.md#december-2-real-model-evaluation) had none and 97.3% recall, but failed own cases. Results vary; held-out behavior, marking key and proxy remain unverified. |
| Guardrails | 20 | 14 | [G1-G5 evidence](docs/PA4/MEMBER2-HANDOFF.md) and [fresh mutation audit](docs/PA4/evidence/guardrail-mutations-crlf.json) cover all five on the current checker fix. Original PA3 guard implementation history is mixed, and deployed injection checks are missing. |
| Human gate | 15 | 13 | [Publication contract](docs/contract/publication.md), [API tests](backend/internal/api/publication_test.go), [browser test](frontend/e2e/publication.spec.ts) and [fairness analysis](PA4.md#where-we-stop-it). Local UI tests use mocks; deployed PA4 verification is missing. |
| Red team | 20 | 0 | No lecturer-assigned target or report was provided. No attacks or results are claimed. |
| AI log | 5 | 5 | [AI-LOG](AI-LOG.md) identifies Codex and Claude Code, their tasks and concrete changes/rejections: rejecting weaker evidence matching, refusing to weaken the memory test, and retaining failed model runs. Historical entries differ in detail. |
| **Total** | **100** | **57** | |

## What we did not manage

- Red-team assignment and evidence were unavailable; no attacks were performed.
- The last main live evaluation failed despite an earlier passing PR with the same source; future model results are uncertain.
- The new combined real-model run passed official data but failed own-case recall (7/9); its extra-case working-tree bytes differ from the earlier CI in line endings.
- PA4 deployment, live injection checks, dedicated marking credentials, proxy rehearsal and final tag CI are not verified. An ignored `marking.env` is prepared using the existing shared key as a fallback, not a dedicated key; revocation may affect other services.
- The fresh full Docker suite failed intermittently on the memory attack: one timeout in three isolated repeats, after a failure in the full run. See [local verification](PA4.md#fresh-local-verification).
- The held-out result is unknown. The estimated score must be reconsidered if the final run or submission setup changes.
