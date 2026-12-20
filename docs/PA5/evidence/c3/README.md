# C3 evidence bundle

Product instrumentation SHA:
`8064bf173bcd4550d4b33c23dfb8fc635e80e8d2`.
`e56c363` adds an extra PostgreSQL SLO boundary/transition test only; the deployed
local runtime source remains `8064bf1`.

## Verification categories

- `regression-tests.txt`: offline/fake-provider PostgreSQL tests with race
  detection. Any `fake-request-id` is deliberately fake, never a real call.
- `run.json`: actual local browser/scoped-drill timestamps and final outcome.
- `trace.json`: durable spans for the first actual real sandbox submission.
- `firing.json` / `dashboard.json`: scoped metrics and persisted SLO alert
  transitions captured from the authenticated application, not seeded rows.
- `worker-first.txt` / `worker-recovery.txt`: payload-free correlated JSON logs
  from the first worker run and all 19 timely recovery results.
- `ledger-provenance.json`: read-only PostgreSQL reconciliation of all 20
  submissions/results, zero model-call rows/charges and the persisted alert
  transition sequence; constraint outcomes are aggregated without private
  evidence text.
- Screenshots: actual page captures matching the JSON snapshots.
- `first-attempt/`: the initial live wall-limit TLE and its actual alert/partial
  trace, retained without relabeling it as a successful rules/provider run.
- `first-host-diagnostic.txt`: contemporaneous high shared-host load; correlation
  with contention is not proof of exact per-process CPU consumption.
- `sandbox-audit.jsonl`: 41 actual Docker create-event inspections of the reused
  sandbox image. All had uid 65534, network `none`, 256 MiB, PID limit 32,
  read-only root, all capabilities dropped, no bind mounts, non-privileged mode
  and no model key. The long-lived audit listener was stopped by its exact
  process ID after capture; all 41 retained records parse and satisfy these
  checks.

This package does not replace or rerun C2/load evidence. The 19 sequential
timely jobs exist solely to demonstrate mathematically valid recovery of
one-breach-in-20 SLO history. No provider call was authorized or made.

Read-only DB reconciliation also confirms each of the 20 results has the
intended hard-rule violation and a model-disabled `semantic_pending:unsure`
finding; only the local hard-rule-selected deduction affects these Accepted
results. No TA review or publication is part of this scoped drill.

No credentials, source, prompts or test data should appear in telemetry
artifacts. The browser harness may report an assertion failure, which must be
retained and distinguished from a product failure before any claim of PASS.

Full commands, scope and remaining rubric gaps are maintained in
[`C3-IMPLEMENTATION.md`](../../C3-IMPLEMENTATION.md).

The candidate's full Go/PostgreSQL suite, vet and Go formatting passed before
the local image build. Focused correlation/privacy/alert/provider-fake tests
also passed under the Go race detector. Frontend lint/Prettier/types/build
passed with the two pre-existing Fast Refresh warnings and bundle-size warning.
`SANDBOX_TESTS` was not enabled for those Windows test invocations; the actual
Docker evidence is the separate live worker drill, not a claim that all attack
cases were rerun.

The runtime API uses the documented Linux Go 1.26 Docker build. The trusted WSL
worker executable is a `GOOS=linux CGO_ENABLED=0` cross-build with Go 1.27.3
from the same source SHA. This compiler distinction is recorded rather than
claiming identical binary provenance.
