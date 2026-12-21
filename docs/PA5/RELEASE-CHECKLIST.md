# PA5 release checklist and independent blockers

Current Classroom extension supplied for this work package: submission
Dec 23, 2026 at 22:00 Vietnam time; marking availability through
Dec 30, 2026 at 22:00 Vietnam time. These replace the conflicting dates in
the older PDF; earlier point-in-time notes do not override the extension.

## Read-only remote state, Dec 20

Fresh GitHub GraphQL response (not cached local refs):

- Remote main: `0ac368eff00e2fb3d974d1b22446e249277891f6`.
- PR #29: **OPEN**, head `cc09ea5649d955b5dbf209c4ecd8a9bd7d6c000c`,
  `mergedAt=null`.
- `refs/tags/pa5`: **absent**.
- Dirty local main is at `05ef504`; its existing
  `docs/PA3/MEMBER3-HANDOFF.md` edit was left untouched.

These are point-in-time observations, not release approval. PR #29 remains open
on GitHub; its head is integrated only in the local candidate below.

## Local integrated candidate (not a release)

- Branch: `pa5/integrated-rc-20261220`, based on verified remote main
  `0ac368eff00e2fb3d974d1b22446e249277891f6`.
- Distinct local merge parents: PR #29 head
  `cc09ea5649d955b5dbf209c4ecd8a9bd7d6c000c` and preserved C3 handoff
  `64fee5924d58f2b496784eb0bc35756fef83e7c9`.
- Publish UI reconciliation: retained deadline-aware `PublicationPanel` and
  appeal-aware student result/TA appeal queue; restored PR sampled-review
  indicator and immediate publication-readiness refresh. The merged browser
  regression keeps stale-revision and published-result checks with the C3
  deadline/readiness response shape.
- CI tags are explicit: `pa2`, `pa3`, `pa4`, `pa5`; the paid live-eval job still
  runs on PRs and release tags, not ordinary main pushes.
- Deployment inspection: `compose.pa3.yaml` runs the migration service before
  API startup; `vm-bootstrap.sh` checks out a tag/branch, rebuilds from source,
  and enables `leetkob-stack` plus the host `leetkob-worker` systemd units. No
  rollback rehearsal or backup/restore was run. The script does not roll back
  image digests or accept a raw commit SHA; rollback remains operator-controlled.
- The original 80-student run remains evidence for product SHA
  `a32286d38d579cd25ba97a83f06380f0116fe74f`; it was not rerun.
- A lockfile-only Vite patch update to 6.4.6 removes the critical Vite advisory;
  local `npm audit` reports zero vulnerabilities.
- Local candidate verification: Go format, `go vet`, and the full PostgreSQL-
  backed Go suite passed (`-parallel=1`); focused Publish admission/deadline,
  appeal transition, telemetry access/payload, cross-queue trace, and alert
  transition regressions passed against an isolated PostgreSQL 17 container.
  All migrations 00001–00012 applied successfully. Frontend check and all 15
  Playwright tests passed. The frontend reports two existing Fast Refresh
  lint warnings and the existing >500 kB bundle warning; E2E emitted harmless
  proxy errors for deliberately unmocked API requests. These local checks do
  not replace tagged CI, an exact-SHA deployment, or the public release gates.

## Release gates requiring owner action/authorization

- [ ] Independent review of the local candidate and its exact final SHA; do not
  overwrite or bypass existing branch protection.
- [ ] Final exact release SHA, all required CI checks, then authorized `pa5` tag
  and **green CI for that tag**, not only a branch.
- [ ] Authorized public HTTPS deployment serves that exact SHA and displays it
  via `GET /api/version` and the page footer.
- [ ] Fresh marking admin, assigned TA, two students; verify each role and
  cross-account restrictions. Store credentials only in ZIP-only `ACCESS.md`.
- [ ] Public read-only telemetry access, deployed dashboard/trace/alert and
  actual marking credentials. The local correlated trace and firing/recovery
  drill are retained under `docs/PA5/evidence/c3/`; these do not satisfy the
  public-availability/supervisor gates.
- [ ] Budget/key/provider permission and fresh real semantic verdict with provider
  request ID, measured usage and cost. Model-off hard rules do not satisfy this.
- [ ] Rollback rehearsal with database backup and compatible prior images.
- [ ] Continuous ≤10-minute video on the verified tagged URL.
- [ ] Final evidence-based self-assessment, total and ZIP including real `.git`.
- [ ] Review the remaining FAQ-05 default-profile mismatch: current runner uses
  clang++/`-O0`, 2s runtime CPU and 32 PIDs, rather than the FAQ's default
  g++/`-O2`, 1s and 16 PIDs. Minimum isolation was observed; exact default-profile
  parity was not established or changed in this rehearsal.

## Prior feedback comparison

| Item | Candidate observation | Remaining verification |
|---|---|---|
| Retry after uncertain successful submission | Stable idempotency key and persisted submission/job transaction; matching retry replays existing result | Explicit dropped-response-after-commit rehearsal not yet captured in this run |
| Sandbox CPU cutoff before wall timeout | Runner executes `prlimit --cpu=2:2` inside restricted container; real infinite-loop helper returned TLE in 9,968ms including container/compile overhead, below 20,000ms wall fallback | [Measured JSON](evidence/observability/cpu-cutoff.json); no relaxed sandbox flags |
| Monotonic provider duration | Current C3 source starts with unmodified `time.Now()` and measures in-process duration with `time.Since(started)`; UTC is serialized separately | In-process provider duration retains Go's monotonic component; persisted cross-process queue wait/SLO remains explicitly wall-clock/DB time |
| Separate RED test commit before new guard | `2c158ee` precedes API guard/schema `e4bb046`; earlier deadline guard RED/GREEN history documented | Any new production fix must reproduce failure and land a separate failing-test commit |
| One API process Publish barrier | Full local checks cover one live server and database guard | Not crash-durable/horizontally shared ingress; no replica safety claim |
| Class-context lab creation | First real-flow attempt selected the TA's other class when async options populated | Explicit normal UI selection made the harness reliable; the product's async default selection still needs a focused regression before a fix |

## Criterion ledger

This file is a living local ledger. Only executed evidence is promoted; public
release-dependent requirements remain blocked until the gates above are met.

| Criterion | Local status | Scope |
|---|---|---|
| C1 | NOT VERIFIED | No public candidate tag/CI/deployment/video |
| C2 | PARTIAL (requested hard-rule slice PASS) | `b2228c4`, real worker→review→Publish→appeal, no seeded outcomes; semantic/public walkthrough still open |
| C3 | PARTIAL (local correlated rehearsal PASS) | `8064bf1`; actual model-off sandbox trace and FIRING→RESOLVED drill retained; public telemetry/supervision and real-provider observation remain unverified |
| C4 | PARTIAL (local model-off throughput PASS) | 80 distinct students dispatched in 117ms; 80 Accepted in 446.8s, zero duplicates/5xx; [results](../../load/RESULT.md) |
| C5 | PASS for local deliberate-drill report | Seven sections and timestamped evidence; deployed follow-ups remain open |
| C6 | PARTIAL | Actual mistakes/rejections recorded, local model-off ledger measured; fresh production model/cost missing |

## Local checkpoints

- `0453b49`: tested real-flow/load/observer harnesses and credential ignore rule.
- `b2228c4ed589606c82febf7ef74f8fe957da9f7b`: fresh real worker/UI flow evidence.
- `a9435f91528b8f2f2a42e91cf6ac20c5c04702ae`: 80-student outputs, local observer,
  firing-alert history, security audit and post-mortem.
- `8e10b60`, `d2cb7aa`, `8064bf1`, `e56c363`: C3 access/dashboard RED,
  correlation/provider regressions, instrumentation, and exact SLO boundary tests.

The earlier C2/load run remains tied to product SHA `a32286d38d579cd25ba97a83f06380f0116fe74f`.
The C3 instrumentation and SLO tests at `8064bf1`/`e56c363` are included in the
local candidate; they are not tagged or deployed. Public telemetry/supervision
remains a release blocker.
