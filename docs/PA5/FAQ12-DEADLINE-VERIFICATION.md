# FAQ-12 deadline slice — local verification

## Outcome and scope

Implemented locally on branch `pa5/faq12-deadline-20261220` in the native worktree
`C:\Users\ADMIN\.local\share\opencode\worktree\d267be\pa5-faq12-deadline-20261220`.
Base: `0ac368eff00e2fb3d974d1b22446e249277891f6`, a development start, not a
final release decision. No push, merge, tag, deploy, Docker change or paid model
call. Dirty main and the provisional rehearsal checkout were rechecked unchanged.

Approved policy/design and plan:
[design](../superpowers/specs/2026-12-20-faq12-deadline-design.md),
[plan](../superpowers/plans/2026-12-20-faq12-deadline.md).
[Endpoint transition](../contract/publication.md) states the compatibility contract.

## Test-first commit sequence

| Focus | RED test commit | Fix commit | Observed failure before fix |
| --- | --- | --- | --- |
| Optional creation, timestamp persistence, legacy NULL migration | `8d36c4d` | `3ccf75f` | Valid explicit deadlines returned 400; column/migration absent. |
| Missing deadline refusal | `5202d18` | `e0d8e8b` | Publish returned 200 instead of required 409. |
| Deterministic pre-deadline guard | `4087f99` | `05cce1b` | Before-deadline Publish returned 200; at/after and pending-review controls ran. Test commit added the clock seam but no enforcement. |
| Strict RFC3339 validation | `627e0c9` | `74560aa` | Five malformed/out-of-range timestamps returned 201 instead of 400. |

The original publication race/ownership tests were retained. Their fixture now
has an explicit elapsed deadline; no assertion was removed/weakened. The older
submission test's hand-listed migrations now include 00009.

## Exact outcomes

| Case | Result |
| --- | --- |
| New lab, deadline omitted | 201; SQL NULL, no fabricated value |
| Explicit offset timestamp | 201; correct UTC instant stored |
| Explicit fractional UTC timestamp | 201; microseconds retained |
| Explicit null/empty/non-string/invalid calendar/zero/year-zero timestamp | 400 `invalid-request`; no lab persisted |
| Single-digit hour/comma fraction/invalid offset hour or minute | 400 `invalid-request`; no lab persisted |
| Legacy row upgraded through 00009 | Deadline remains NULL |
| Publish with no deadline | 409 `deadline-required`; no publication/results |
| Publish one microsecond before fixed deadline | 409 `deadline-not-reached`; no publication/results |
| Publish exactly at fixed deadline | 200; active publication persisted |
| Publish one microsecond after fixed deadline | 200; active publication persisted |
| Undecided required review at/after deadline | 409 `pending-reviews`; no publication/results |
| Existing publication/race/role/incomplete-judging assertions | PASS |

Fixed boundary: `2030-06-01T12:00:00.123456Z`; no sleeping or wall-clock
advancement used for these boundary assertions. Production defaults to the real
server clock, read after the lab lock. The current guards do not accept client
clock input.

## Executed checks

Environment: Windows, Go 1.27.3, a private PostgreSQL 18 cluster bound only to
127.0.0.1:55447 in an agent-created temporary directory. Fresh test schemas are
created/dropped by existing fixtures. No connection strings/credentials were
copied to evidence or Git. Neither provisional DB nor Codex workspace was used.

- Baseline `go -C backend test ./... -count=1` with private PostgreSQL: exit 0.
- Final `go -C backend test ./... -count=1 -json`: exit 0; **8 packages pass,
  164 passing test/subtest events, 0 failures, 3 skipped tests**. Four packages
  have no tests. PostgreSQL API/worker integration tests did run.
- `go -C backend test ./internal/api -run 'Test(CreateLabDeadline|DeadlineMigration|Publish)' -count=3 -v`:
  PASS across three runs of all five new top-level tests.
- `go -C backend vet ./...`: exit 0, no output.
- `node scripts/check-go-format.mjs`: exit 0, no output.
- `git diff --check`: exit 0.

Skipped: `internal/sandbox/TestAttacks`, `internal/hardrules/TestSyntaxTraps`,
`internal/hardrules/TestStatementAndTypeBans` (SANDBOX_TESTS unset). Frontend
install/check/browser E2E, Docker attacks, public runtime walkthrough and appeals
were not run or claimed. Model calls remained off; semantic tests use fakes.

Evidence: [final summary](evidence/faq12/final-summary.json),
[full Go test stream](evidence/faq12/final-tests.jsonl),
[three-run transcript](evidence/faq12/repeat-tests.txt);
the same folder retains RED/GREEN transcripts for each focused guard.
Two whitespace-only blank lines in `creation-green-suite.txt` were normalized
for Git whitespace checks; failure messages, values and outcomes are unchanged.

## Review, rulings and companion slices

## One-time legacy recovery companion — December 20, 2026

Implemented on the same local-only branch after the original deadline slice.
The companion API is assigned-TA/Origin guarded and serializes on the same lab
row as Publish. Migration 00010 stores one audit record per lab; an update is
permitted only from NULL on a never-published lab. Historical inactive
publications are also refused. The API tests cover success/audit, invalid bodies,
anonymous/student/unassigned-TA/bad-Origin denial, repeat refusal, active and
inactive historic-publication refusal, concurrent set/set and a real set/Publish
race. In the race, either Publish wins first and configuration sees the resulting
historical publication, or configuration wins and Publish sees the configured
deadline; no contradictory/partial state was observed.

The API status response exposes deadline, `deadlineReached`, `canSetDeadline`,
`canPublish` and `previouslyPublished` using server time and the review gate.
The review panel explains when historical publication makes recovery unavailable.
New-lab form requires a local date/time and sends UTC. The TA review page has
one-time recovery, timezone explanation, pending/incomplete counts, and a
server-gated Publish button. PR #29 was inspected as open/unmerged; the companion
uses a separate component and minimal page insertion, and was not merged.

Focused RED/GREEN checkpoints:

| Focus | RED | GREEN / guard |
| --- | --- | --- |
| Assigned-TA one-time config/audit | `ad1f866` | `e335d3c` |
| Historical publication + set/set and set/Publish concurrency | `e59507c` | `c0672b2` |
| Readiness payload and deadline equality | `05b7543` | `c405761` |
| Required create deadline and TA panel | `ce3d5e6` | `4189971`; fixture/format follow-up `848a0a0` |
| Historical-publication readiness explanation | `0500867`, `f8ea33f` | `cb56aab` |

Observed RED outcomes: no route returned 404, historical active/inactive
publication was incorrectly accepted as 200, readiness fields were absent, and
both UI controls were absent. Tests were committed before their guards/UI. The
browser suite then caught an older create-lab fixture missing the now-required
form input; that fixture was updated, not its assertions weakened.

Verification:

- Private PostgreSQL 18 at loopback port 55447; `go -C backend test ./... -count=1`
  passed, including real PostgreSQL API tests. `go vet ./...`, Go format check and
  `git diff --check` passed. Model calls were disabled.
- `npm run e2e --prefix frontend`: 14 passed. Separately, a signed-in Playwright
  browser drove the actual Go API and private PostgreSQL through one-time
  recovery; afterward SQL showed the persisted UTC instant and one audit row.
  The smoke account and temporary test were removed with the private cluster.
- Frontend lint passed with two existing Fast Refresh warnings; typecheck and
  production build passed (existing chunk-size warning). The full format check
  remains red only on unchanged `frontend/src/style.css`; checking its Git HEAD
  version also fails Prettier. Changed files are formatted. `npm ci` reported
  three inherited dependency vulnerabilities (one high, two critical); no
  dependency changes were made.

No late-submission/counted-submission freeze or appeals were implemented. This
is not a full C2/release approval. Independent human review remains required.

Author self-review of production diff, tests, migration and contract; no fresh
model/reviewer was called under the no-paid-model constraint. No unresolved
in-scope critical finding identified by that self-review; independent human
review is still required before integration.

Rulings:

1. Native PostgreSQL replaced the initially proposed Docker test container
   because installed binaries permit stronger project isolation. Cost: production
   Docker/PostgreSQL 17 parity is not established by this Windows/PostgreSQL 18 run.
2. Test commit `4087f99` includes only a production clock injection field plus
   tests; the actual guard was not added until its separate fix. This permits
   a real HTTP 200-vs-409 RED rather than a missing-symbol compilation failure.
3. Explicit null is invalid; omission stays compatible. This is the approved
   optional-but-validated transition interpreted without silently treating null
   as a supplied timestamp. Existing clients sending null must omit it instead.

**Not release-ready without the immediate companion slice:**

1. Assigned-TA deadline configuration API for legacy labs, including explicit
   edit/audit/concurrency policy and ownership/Origin tests. No such route exists
   in this pinned base, so there was no configuration path to reuse.
2. Required deadline input in new-lab UI, timezone conversion and validation;
   existing-lab configuration UI; surface deadline readiness and both 409 errors.
   Coordinate with PR #29's frontend review/workspace changes.
3. Separately implement/test late-admission and counted-submission freeze
   semantics; this Publish gate alone does not satisfy FAQ-02/03.
4. Per-deduction appeals: own post-publish submissions within seven days,
   early/cross-student refusal, TA accept/reject reasons and who/when/why audit,
   published mark correction; no student reopening under FAQ-14.

Existing broader issues (repeat Publish timestamp semantics, post-publication
review invalidation and full student marks/deduction detail) were not silently
changed here; they require their own reviewable slices before full FAQ/C2 claims.
No score, full C2 result, release approval or deployment success is claimed.
