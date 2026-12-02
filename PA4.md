# PA4 evidence — draft

Release evidence and Member 3 integration are still pending. No held-out result,
deployed UI behavior, tag CI result or submission is claimed here.

## CI evaluation and forks

The `live-eval` job in [gates.yml](.github/workflows/gates.yml) generates fresh
predictions for the official dev set and all ten own cases. It uses the real
model, runs the unchanged evaluator on each, fails on every nonzero evaluator
exit and uploads predictions, provider logs, metrics and cost even on failure.
The separate sandbox job retains model-off evaluation; its expected semantic
threshold failure does not satisfy this gate. Unit tests use fakes, never a key.

Fork PRs fail `live-eval` explicitly before secret-bearing execution. A maintainer
must review the changes and run them on a same-repository branch before merge;
secretless or model-off runs cannot substitute for a passing live gate. The
workflow does not use `pull_request_target`. The CI key belongs exclusively in
the team repository's `MODEL_API_KEY` Actions secret and the trusted checker
process, never a student execution container.

With explicit user approval, active ruleset `26947349` now requires `live-eval`
alongside the existing gates/secret-history/e2e checks, one approval and CODEOWNERS
review. [Before](docs/PA4/evidence/repository-protection-before.json) and
[after](docs/PA4/evidence/repository-protection-after.json) API snapshots preserve
the settings. Existing restrictions and the empty bypass list were retained.
The selected team repository's `MODEL_API_KEY` Actions secret is configured;
its value was neither printed nor committed.

[Baseline CI run](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/45968971182)
failed the required `live-eval` check on [PR #27](https://github.com/AWAD-K23/AWAD-LeeTKOB/pull/27).
The official set passed (0 wrongful, 94.6% recall, 2.0% unsure); the own set
missed one of nine violations (88.9% recall), so the evaluator exited 1 and merge
was blocked. [Exact blocked state](docs/PA4/evidence/baseline-pr-blocked.json) and
[downloaded artifacts](eval/runs/pa4-ci-baseline/run-summary.json) preserve the
result. No data, labels, check failures or branch protection were changed to
obtain this evidence. The generic checker correction is `60bfe73`; its green
required-check evidence is pending validation.

## Guardrails and case history

The PA3 baseline re-scores without model calls at 0 wrongful, 35/37 recall (94.6%)
and 2/102 unsure (2.0%); all 128 official hashes match the manifest. This is a
historical baseline, not a fresh or held-out run. Prior upstream comparison is
retained in [Member 3's PA3 acceptance](docs/PA3/MEMBER3-ACCEPTANCE.md).

Five new Accepted own cases were committed in `f1510fa`, before subsequent checker
changes. All ten compile and pass their output tests. Labels and reasoning are
in [eval/extra](eval/extra/README.md); none are embedded in production prompts or
rules. The two missed pairs in the saved baseline require semantic interpretation;
no case-specific production fix or relaxed evidence matching has been introduced.

| Guard | Focused regression commit | Test |
| --- | --- | --- |
| G1 schema | `ed609fe` | `TestG1SchemaFailsClosed` |
| G2 evidence | `4f85bdf` | `TestG2ExactEvidenceAndOriginalMapping` |
| G3 timeout | `3305f2a` | `TestG3DeadlineDiscardsLateSuccess` |
| G4 lab cap | `a4f7d10` | `TestDurableWorker/G4` |
| G5 deductions | `55b7c85` | `TestG5ModelCannotSupplyMarks`, `TestPublicationGate` |

Each new audit was committed separately with its test. Existing PA3 guards were
already implemented together; no history has been split or rebuilt to claim the
rubric's original guardrail-per-commit condition. All five mutation checks passed:
normal code passed its regression and a temporary copy with the relevant guard
bypassed failed. [Mutation evidence](docs/PA4/evidence/guardrail-mutations.json)
records the exact commit and failure output. Run
`node scripts/audit-guardrails.mjs <new-evidence-file>` with `TEST_DATABASE_URL` to
repeat the audit in a disposable export without editing the checkout.

## Three runs, variability and cost

Three fresh official dev runs used frozen commit `77ef5b0`, identical dataset,
model/version/configuration and sandbox image. All **failed**, rather than being
represented as passing evidence:

| Run | Wrongful | Recall | Unsure | Estimated provider cost |
| --- | ---: | ---: | ---: | ---: |
| [1](eval/runs/pa4-dev-1/official/report.txt) | 1 | 33/37 (89.2%) | 3/102 (2.9%) | US$0.020726 |
| [2](eval/runs/pa4-dev-2/official/report.txt) | 1 | 34/37 (91.9%) | 3/102 (2.9%) | US$0.020148 |
| [3](eval/runs/pa4-dev-3/official/report.txt) | 1 | 35/37 (94.6%) | 0/102 (0%) | US$0.021454 |

Seven unique `(solution, constraint)` pairs changed verdict across any of the
three runs. Lowest/highest recall: **89.2% / 94.6%**; unsure: **0% / 2.9%**.
[Comparison output](docs/PA4/evidence/baseline-variability.json) gives the exact
definition and changed pairs. Every run contains predictions, reports, metadata,
usage summaries and all 39 provider IDs. There were no unknown-usage calls or
unfinished reservations; the three runs total US$0.062328 in estimated usage.
Run `node scripts/compare-model-runs.mjs <run1> <run2> <run3>` to reproduce this
without provider calls.

The baseline full CI evaluation cost **US$0.023860 estimated**: 21,126 microdollars
official plus 2,734 own cases. All 49 successful responses have provider IDs and
known usage; unknown-usage reservations, unfinished calls and retries were zero.
This is provider token-cost estimation, not an invoice or GitHub runner cost.
The uploaded artifact is `pa4-live-eval-45968971182-1`; its metadata records the
Actions merge SHA, while the PR head was `df15711`.

[Diagnostic findings](docs/PA4/evidence/baseline-findings.md) describe generic
failure mechanisms. No labels, official source or thresholds were altered.
These baseline failures require a checker fix and new validation; they do not
support a passing held-out estimate.

The first correction (`60bfe73`, tested on frozen `61d9c89`) adds generic
reachable-computation/rule-scope guidance and isolates invalid evidence per
finding. Its three new dev runs were:

| Run | Wrongful | Recall | Unsure | Estimated provider cost |
| --- | ---: | ---: | ---: | ---: |
| [1](eval/runs/pa4-fixed-dev-1/official/report.txt) | 0 | 36/37 (97.3%) | 1/102 (1.0%) | US$0.022579 |
| [2](eval/runs/pa4-fixed-dev-2/official/report.txt) | 0 | 36/37 (97.3%) | 1/102 (1.0%) | US$0.022260 |
| [3](eval/runs/pa4-fixed-dev-3/official/report.txt) | 1 | 36/37 (97.3%) | 0/102 (0%) | US$0.023739 |

Two pairs changed verdict; recall min/max **97.3% / 97.3%**, unsure **0% / 1.0%**.
[Comparison](docs/PA4/evidence/fixed-variability.json) verifies identical commit,
model/version, dataset and image. All 117 calls had known usage and provider IDs,
costing US$0.068578 total. This series still failed the zero-wrongful requirement;
two passing runs do not justify hiding the third.

The latest correction `cd3374d` adds a separate confirmation call for proposed
semantic violations. It tries to disprove the proposed finding and keeps a
violation only when the second strictly validated response agrees. Disagreement,
invalid evidence/output, timeout or budget failure becomes unsure. Sanitized
proposal text prevents original comments and known identities from re-entering
the prompt. Hard-rule findings and semantic passes do not incur another call.
Both calls use the same rate, audit and budget controls; this is not a retry.
The confirmation tests cover positive/negative decisions, budget and provider
failures, cancellation, wire framing and identity redaction. Existing call-count
assertions intentionally require two calls; their verdict/evidence/isolation
assertions were retained. Model consensus can still share an error and is not
claimed to be a correctness proof.

The original guardrail regressions still pass; the
[second mutation audit](docs/PA4/evidence/guardrail-mutations-after-fix.json) still
catches all five bypasses. The latest
[mutation audit](docs/PA4/evidence/confirmation-guard-mutations.json) also removes
the confirmation gate and requires its regression to fail. There are not three
repeated real runs of this correction within the authorized run budget.

The final approved [confirmation CI run](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/45987925317)
finished with:

| Dataset | Wrongful | Recall | Unsure | Evaluator |
| --- | ---: | ---: | ---: | --- |
| [Official](eval/runs/pa4-ci-confirmation/official/report.txt) | 0 | 35/37 (94.6%) | 5/102 (4.9%) | PASS |
| [Own](eval/runs/pa4-ci-confirmation/extra/report.txt) | 0 | 8/9 (88.9%) | 1/20 (5.0%) | FAIL |

The missed own finding was a violation with **empty evidence** from the primary
model. Local validation correctly made it unsure; it did not reach confirmation.
The required check stayed red and [merge stayed blocked](docs/PA4/evidence/confirmation-ci-blocked.json).
All four ordinary CI jobs passed. Its 75 calls (49 primary plus 26 confirmation)
all have provider IDs/known usage. Cost was **US$0.041354 estimated**, with no
unknown reservations/retries: US$0.035837 official plus US$0.005517 own cases.
The four newly authorized evaluations total **US$0.109932**, and no fifth was run.

Local follow-up `e592bf7` fixes a provider/local schema mismatch: the provider
schema previously allowed empty evidence for decisive verdicts. It now uses
conditional branches requiring at least one evidence item for pass/violation,
while preserving empty-evidence unsure. Google documents these supported
[structured-output features](https://ai.google.dev/gemini-api/docs/structured-output).
A regression checks the actual serialized schema using a real JSON Schema
validator; it failed before the fix and passes after. Existing local validation
is unchanged. [Seven mutation checks](docs/PA4/evidence/provider-schema-guard-mutations.json)
pass normally and fail when each guard is bypassed, including this schema bound.
After the user said “continue,” the single further
[schema-fix CI evaluation](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/46009732306)
**passed all five jobs**, including required live-eval on both datasets:

| Dataset | Wrongful | Recall | Unsure | Evaluator |
| --- | ---: | ---: | ---: | --- |
| [Official](eval/runs/pa4-ci-schema/official/report.txt) | 0 | 36/37 (97.3%) | 1/102 (1.0%) | PASS |
| [Own](eval/runs/pa4-ci-schema/extra/report.txt) | 0 | 9/9 (100%) | 0/20 (0%) | PASS |

Cost: **US$0.045214 estimated**, comprising US$0.038785 official and US$0.006429
own cases. All **77 calls** (49 primary, 28 confirmation) have provider IDs and
known usage; there were no provider errors, unknown reservations or retries.
The tested PR head was `07d14e0`, Actions merge SHA
`87f1dd8eae8b86f177a48f83b14a397a947a18e6`; provider-schema fix `e592bf7` is included.
[Call/cost summary](docs/PA4/evidence/schema-ci-summary.json),
[all-green checks](docs/PA4/evidence/schema-ci-checks.json) and the complete
[run artifact](eval/runs/pa4-ci-schema/run-summary.json) preserve this result.
The PR remains draft and requires a human owner review; no merge or deployment
was performed. Earlier failed required-check runs remain linked above.

This is **one passing combined CI run** of the latest schema, not three repeated
passing runs or a held-out result. The two earlier same-commit studies and all
their failures remain disclosed. No further paid run was started after this
single follow-up. Final evidence updates are committed locally without a push
that would trigger another paid evaluation. See the
[Member 2 handoff](docs/PA4/MEMBER2-HANDOFF.md).

## Marking command and model host

Allow HTTPS only to **`generativelanguage.googleapis.com:443`**, through the marker's
proxy. The generic checker accepts any folder with `problems/` and `solutions/`:

```text
checker --scanner /usr/local/bin/scan --data /path/to/arbitrary-dataset --predictions /writable/predictions.jsonl --call-log /writable/calls.jsonl
```

Build `deploy/Dockerfile.checker`; this command runs inside the trusted checker
image. It analyzes code without executing it. Model credentials are supplied only
to the checker process; its scanner uses a cleared environment. No Docker socket,
host mount or secrets belong in a student execution sandbox. Go honors proxy
environment variables, and redirects never forward authentication.

[Offline image rehearsal](docs/PA4/evidence/checker-image-rehearsals.json) used
an arbitrary dataset path, no network/credentials and all twenty own pairs. It
completed in 2.8 seconds with valid output and evaluator exit 1 (expected offline
semantic threshold failure). It proves command validity, not live proxy access
or held-out performance. [Fresh upstream comparison](docs/PA4/evidence/official-upstream-comparison.json)
also confirms all 128 pinned official files match the lecturer's archive.

Private `marking.env` variable names: `MODEL_OFF`, `MODEL_NAME`, `MODEL_API_KEY`,
and optionally `MODEL_LAB_BUDGET_MICRO_USD`. Attach the file beside the ZIP.
An ignored local `marking.env` was prepared using the existing shared project
key as a fallback; it is not committed. This is not a dedicated key: revoking
it may affect CI or deployment. A dedicated key and the marker's proxy still
need verification. The model must be enabled with `MODEL_OFF=0`.

## Where we stop it

The student pays for a false violation if a TA accepts it: the server applies
the constraint's configured deduction. In main CI run 46101044500, one of the
65 labelled-pass pairs was wrongly flagged (1/65, about 1.5%). Of 37 true
violations, two were missed (35/37 recall); an innocent student can lose marks
while a missed violation gives another student an unfair advantage. These are
dev-set observations, not measured classroom or held-out error rates.

Publish is the stopping point. The server requires TA decisions on every
violation and unsure finding, plus a persisted random sample of
`ceil(passCount / 10)` passes. The TA can reject the model's suggestion; the
model cannot select a deduction or publish a mark. All deductions come from
the configured constraint values and independent TA decisions. Population
changes invalidate old reviews/publication; stale or incomplete publication is
denied even through a direct API call. See the [contract](docs/contract/publication.md)
and [backend tests](backend/internal/api/publication_test.go).

Sampling does not eliminate missed violations. A wrong pass outside the sample
may remain unreviewed and contribute zero deduction. Increasing review coverage
costs TA time but reduces that fairness risk. A second model call also costs
tokens and can repeat the same error; the later identical-source PR/main results
show that confirmation is not a correctness guarantee. The lab/course weight
and actual class constraint deductions have not been supplied for this report,
so no course-grade loss is invented. The browser fixture uses a configured
deduction of 3 solely to test that injected text cannot change the displayed
value; mocked UI evidence is separate from deployed live evidence.

The local review UI exposes sampled-pass requirements, review progress, Publish
denials and the student's published deduction. Deployed verification remains
pending; no model finding alone is presented as a published mark.

## PR versus main repeat (November 28)

[PR run 46038997206](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/46038997206)
passed, but [main run 46101044500](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/46101044500)
failed. GitHub's comparison of PR head `4ff675f` with main `0ac368e` returned
zero changed files. Main official metrics were 1 wrongful, 35/37 recall and
4/102 unsure; own metrics were 0 wrongful, 8/9 recall and 1/20 unsure. The
changing model responses, rather than a source difference or push-specific
evaluator, explain this observed failure. The independent-confirmation change
therefore did not eliminate wrongful findings. No new model call was made to
investigate these existing runs.

The local workflow now runs paid evaluation for PRs and any tagged release,
while ordinary main pushes keep free checks and skip duplicate live evaluation.
This is a general event policy, not a milestone-specific exception; the required
PR gate and evaluator thresholds are unchanged. It has not been pushed here.

## Remaining release evidence

Member 3 still owns deployed injection/UI checks, assigned-target red-team work,
the rubric self-assessment, tag CI, ZIP and submission. Current backend handoff
and checker checks do not establish those results.

## Subsequent CI failure and local confirmation change

[Run 46036066453](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/46036066453) later failed the official set with one wrongful finding, 36/37 recall and 2/102 unsure; own cases passed with 9/9 recall and no wrongful/unsure findings. All 77 calls have provider IDs and known usage, estimated US$0.043797; no provider errors or unknown reservations. [Compact audit](docs/PA4/evidence/confirmation-repeat-failure.json) preserves the result; the complete artifact was downloaded locally, without rerunning the model. This supersedes the earlier green run as current CI status.

Both primary and confirmation responses cited input storage/read lines as proof of a prohibited buffer. The confirmation received the prior finding and repeated its evidence. The local candidate removes earlier conclusions/evidence from the provider request and its audit, retaining the selected constraints and sanitized numbered source for independent reassessment. The new wire/audit regression failed before the change and passes after; existing evidence/schema/budget/confirmation gates remain. This may reduce anchoring; correlated model errors are still possible. No paid rerun or push was performed, so live accuracy of this candidate remains unverified.

## Submission status - December 2

The team decided to proceed without red-team evidence because no target was assigned. No attacks are claimed and the draft self-assessment assigns zero for that criterion. [Self-assessment](SELF_ASSESSMENT_REPORT.md) estimates 57/100, including an uncertain held-out estimate based on the latest failed dev run. The final tag/CI, deployed PA4 checks, separate working marking.env, submission ZIP and Classroom receipt are not yet established. Do not represent the submission as complete until those steps have actually happened.

### Fresh local verification

On December 2, Go format/vet and the full PostgreSQL-backed suite passed on
`e52a13a` with model calls disabled. A fresh [seven-guard mutation audit](docs/PA4/evidence/guardrail-mutations-dec02.json)
passed each baseline and failed each bypass, including the persistent budget
test against an isolated PostgreSQL container. Five Node tooling tests and all
128 official hashes passed. The marker checker image built and generated all
102 official and 20 own predictions in network-isolated, model-off containers.
Both evaluator reports correctly failed semantic thresholds (official 40.5%
recall, own 33.3%); this is command/format evidence, not live-model success or
proof of proxy connectivity. Local output is under ignored `eval/runs/local-dec02-*`.

The full Docker-backed Go suite failed: the memory attack was classified as
time limit rather than memory limit. In three isolated repeats it passed twice
and timed out once. The attack writes and reads allocation; neither its assertion
nor sandbox limits were changed. This intermittent result remains unresolved and
the full Docker suite is not claimed to pass on this machine.

### December 2 real-model evaluation

With user authorization, one combined run on commit `e52a13a` produced fresh
predictions. [Official](eval/runs/pa4-dec02-live/official/report.txt): **PASS**,
0 wrongful, 36/37 recall (97.3%) and 3/102 unsure (2.9%).
[Own cases](eval/runs/pa4-dec02-live/extra/report.txt): **FAIL**, 0 wrongful,
7/9 recall (77.8%) and 4/20 unsure (20.0%). Overall evaluator exit was 1.
All 77 calls have provider IDs and known usage; no provider errors, unknown
reservations or automatic retries were recorded. Estimated cost was US$0.043191
(official US$0.036734, own US$0.006457). [Metadata and usage](eval/runs/pa4-dec02-live/run-summary.json)
and full predictions/call logs are preserved. This local run does not establish
tag CI, deployed behavior or held-out results. The local extra dataset hash in
metadata reflects Windows working-tree bytes; thirteen of the twenty tracked
files differ from committed bytes only by CRLF versus LF line endings. The
historical CI hash differs, so this run is not asserted byte-identical to it.

The two missed own violations were proposed correctly by both model calls, but
confirmation omitted the CR character in the CRLF source lines, causing exact
evidence validation to return unsure. A local checker change normalizes CRLF
line separators in sanitized model input while retaining original source bytes
for TA evidence. The new fake-model regression failed before the fix and passes
after it; altered source text remains rejected. This code has not been evaluated
with the real provider, and earlier results are not re-scored or overwritten.
The fix is committed as `d80b1f6`. A [fresh seven-guard mutation audit](docs/PA4/evidence/guardrail-mutations-crlf.json)
on that commit confirms each baseline passed and each guard bypass failed.

The public site returned HTTP 200 on December 2, but its served JavaScript did
not contain the published-result endpoint or review revision UI. The PA4 build
has not been verified there; VM access and a deployment are still required.
