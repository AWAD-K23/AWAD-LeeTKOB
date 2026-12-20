# Executed local checks — Dec 20, 2026

Product archive under test:
`a32286d38d579cd25ba97a83f06380f0116fe74f`.
Real-flow evidence checkpoint:
`b2228c4ed589606c82febf7ef74f8fe957da9f7b`.

| Check | Result |
|---|---|
| `node scripts/pa5-c2-real.cjs` with private role credentials and bounded real WSL worker invocation | PASS after two retained harness/setup failures; [result](real-flow/result.json) |
| Container `load/run.mjs`, COUNT=3 | Exit 0, 3/3 Accepted; [smoke](../../../load/evidence/smoke.json) |
| Container `load/run.mjs`, COUNT=80 | Exit 0, 80/80 Accepted under 15 min, no 5xx/duplicates; [burst](../../../load/evidence/burst.json) |
| Read-only burst DB reconciliation | 80 distinct students/submissions/jobs/results, no duplicate/retried jobs, 80 hard-rule violations, 0 model calls/cost |
| Sandbox create-event assertions over 170 captured containers | Non-root, network none, read-only, no binds, no privileged mode/model key in every captured row |
| Real CPU infinite-loop helper | TLE in 9,968ms before 20,000ms wall fallback; [JSON](observability/cpu-cutoff.json) |
| `go -C backend test ./... -count=1` with private PostgreSQL 17 | Exit 0, all packages passed or no test files |
| `go -C backend vet ./...` | Exit 0 |
| `node scripts/check-go-format.mjs` | Exit 0 |
| `npm run check` in `frontend/` | Exit 0; lint, Prettier, TypeScript, Vite build passed |
| `node --test load/run.test.mjs` | Exit 0, one harness protocol test passed |
| `node --check scripts/pa5-c2-real.cjs` / `scripts/pa5-dashboard.cjs` | Exit 0 |
| `git diff --check` | Exit 0 |
| `git check-ignore ACCESS.md` | Correctly ignored |

Frontend warnings: two existing React Fast Refresh export warnings and the
existing >500kB chunk warning. Image install reported one high/two critical
dependency advisories; no unreviewed dependency upgrade was bundled.

Tests used Windows Go 1.27.3 / Node 24.11.0. API/worker builds used the documented
Go 1.26 Linux image; the real load driver used Node 22.13.1 in its own Docker
container, without mounts. Actual sandbox image identity and settings are in
[`observability/`](observability/).

`SANDBOX_TESTS` was not enabled for the final Windows Go suite: it is **not**
evidence of all attack cases rerunning. Real sandbox evidence here comes from
the worker flow, 83 smoke/burst jobs, CPU helper and container audits. Model unit
tests use fake providers. No new real semantic-provider verification occurred.

The two benchmark workers and two external observers were stopped. The original
reused rehearsal API/web/PostgreSQL stack remains up; no unrelated services were
stopped and no persistent database files were deleted.
