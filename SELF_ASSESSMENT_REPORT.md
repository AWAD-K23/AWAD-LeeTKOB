# Self-assessment — PA#4

Submitted by: 23120131 — Phạm Bảo Huy · 23120135 — Trần Anh Khoa · 23120143 — Tô Thanh Long

**Evidence-backed self-estimate: 55 / 100.** This is a proposed rubric score,
not a lecturer grade. The red-team criterion is intentionally omitted and is
**0/20**. The five other scores below use only evidence available in this
repository and linked Actions runs. The held-out run has not occurred; its
score is a conservative estimate from development results, not an observed
held-out mark. The latest `main` live evaluation **failed**.

| Rubric criterion | Max | Claim | Evidence and limit |
| --- | ---: | ---: | --- |
| 1. Eval gates CI | 20 | **17** | [`live-eval`](.github/workflows/gates.yml) produces fresh real-model predictions for official and ten labelled [own cases](eval/extra/README.md), runs the unchanged evaluator, and fails on nonzero exit. [Ruleset evidence](docs/PA4/evidence/repository-protection-after.json) records the required check and CODEOWNERS review. [PR #27's blocked baseline](docs/PA4/evidence/baseline-pr-blocked.json) and checker corrections are in [PA4.md](PA4.md#ci-evaluation-and-forks). [Official hash comparison](docs/PA4/evidence/official-upstream-comparison.json), [three-run variability](docs/PA4/evidence/baseline-variability.json), and measured costs are recorded there. **Current result failed:** [main run 46101044500](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/46101044500). One historical green PR run does not establish stable passing CI. |
| 2. Held-out run | 20 | **5 estimated** | No held-out result or marker proxy test exists. The latest [development run](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/46101044500) had exactly one official wrongful deduction, 35/37 recall and 4/102 unsure; own cases had 8/9 recall. The rubric's *exactly one wrongful* band is 5–10, so 5 is the cautious proxy estimate. The actual held-out result could differ, including a command failure or a better/worse score. A working private `marking.env` beside the ZIP is unverified. |
| 3. Guardrails | 20 | **16** | [G1–G5 fake-model tests and commit history](PA4.md#guardrails-and-case-history), [mutation audit](docs/PA4/evidence/provider-schema-guard-mutations.json), and [hard-rule tests](backend/internal/hardrules/) support all five guards and hard rules first. The original PA3 guards were grouped rather than each originating in a separate test-first commit. Deployed injection behavior has not been checked, so the full 17–20 band is not established. |
| 4. Human gate | 15 | **12** | Server-side random sampling, fixed-seed test, direct API denials for pending review/student/other-class TA, publication visibility, and configured deductions are covered by [publication tests](backend/internal/api/publication_test.go) and [contract](docs/contract/publication.md). [Where we stop it](PA4.md#where-we-stop-it) explains the measured error/fairness cost and unsampled passes. No deployed Publish or student-flow verification exists, and main lacks the unmerged Member 3 frontend change; 12 avoids claiming deployed acceptance. |
| 5. Red-team report | 20 | **0** | Intentionally omitted. No assigned-target attacks or report are claimed. |
| 6. AI-LOG.md | 5 | **5** | [AI-LOG.md](AI-LOG.md) identifies tools and tasks, documents concrete changes, rejected approaches and failed runs, and distinguishes human decisions from assistant work. The current evidence correction is logged there. |
| **Total** | **100** | **55** | 17 + 5 + 16 + 12 + 0 + 5 = **55**. The omitted red-team criterion makes **80** the maximum possible raw score, not the score claimed. |

## Outstanding evidence before a truthful submission

- The latest `main` `live-eval` was red on [run 46101044500](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/46101044500). A new valid passing run would be needed to describe this candidate's live evaluation as passing. No thresholds, cases, labels or official evaluator have been relaxed.
- Held-out scoring, a working private `marking.env` through the marker proxy, and deployed PA4 injection/Publish/student behavior are unverified.
- Member 3's frontend commit `e52a13a` is not in this submission candidate. Its applicable local checks did not all pass; see the MR description. Its UI and mocked tests cannot be counted as deployed acceptance.
- No `pa4` tag, tag CI, ZIP or Classroom submission is evidenced here. The red-team criterion remains omitted at 0/20.
