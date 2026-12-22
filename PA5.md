# PA#5 — Final build, running and observed

Team: 23120131 Phạm Bảo Huy · 23120135 Trần Anh Khoa · 23120143 Tô Thanh Long.
Due Wed 23 Dec 2026, 22:00 ICT; marking window 24–30 Dec 2026, 22:00 ICT.

| | |
|---|---|
| Public URL | https://leetkob-awad-k23.japaneast.cloudapp.azure.com |
| Version endpoint | https://leetkob-awad-k23.japaneast.cloudapp.azure.com/api/version → `{"commit":"<short sha>"}`; the page footer shows the same hash |
| Tagged commit | `pa5` → `93d78af` (tag CI run [50965770510](https://github.com/AWAD-K23/AWAD-LeeTKOB/actions/runs/50965770510) green; deployed 22 Dec). It is the previous tag `8bc0a9e` plus PR #36, a fix to the TA review page |
| Accounts | in `ACCESS.md` (zip only, never committed) |
| Observability | https://leetkob-awad-k23.japaneast.cloudapp.azure.com/api/observability (TA account from `ACCESS.md`) |
| Load test | [`load/RESULT.md`](load/RESULT.md) |
| Post-mortem | [`docs/postmortem/2026-12-21-public-queue-saturation.md`](docs/postmortem/2026-12-21-public-queue-saturation.md) |
| Walkthrough recording | https://youtu.be/GlWcBDCxLwk (unlisted, 3 min 7 s, one continuous take on `93d78af`, 22 Dec, no sound) |

## 1. Deployment

One Azure VM (`leetkob-jp`, `Standard_B2pls_v2`, 2 vCPU ARM64 burstable, 4 GiB, Japan East; resource group
`LeeTKOB-backend`, firewall `leetkob-jp-nsg`). Caddy terminates HTTPS (Let's Encrypt) in front
of the API and web containers; PostgreSQL 17 runs in Compose with a named volume; the judging
workers run as systemd units (`leetkob-worker@1`, `leetkob-worker@2`) and start one sandbox
container per job. The model is Gemini `gemini-3.5-flash-lite`.

### How a release is made (one command on the VM)

```bash
# 0. back up first
sudo docker compose -f /opt/leetkob/compose.pa3.yaml exec -T postgres \
  sh -c 'pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB"' > ~/leetkob-$(date -u +%Y%m%dT%H%MZ).dump
# 1. check out the release, then run the script from that checkout
sudo git -C /opt/leetkob fetch --tags --force origin
sudo git -C /opt/leetkob checkout --detach pa5
sudo DOMAIN=leetkob-awad-k23.japaneast.cloudapp.azure.com REF=pa5 WORKERS=2 \
  bash /opt/leetkob/deploy/vm-bootstrap.sh
# 2. check
curl -s https://leetkob-awad-k23.japaneast.cloudapp.azure.com/api/version
systemctl is-active leetkob-worker@1 leetkob-worker@2
```

`vm-bootstrap.sh` builds the API and web images from the checked-out commit (stamping it into
`APP_COMMIT`), applies pending migrations, and (re)starts `WORKERS` worker units. It is safe to
re-run; it never deletes volumes or overwrites existing settings files. First-time VM creation:
[`deploy/azure-create-vm.sh`](deploy/azure-create-vm.sh) and
[`docs/PA3/PUBLIC-DEPLOYMENT.md`](docs/PA3/PUBLIC-DEPLOYMENT.md) (that document still uses the
names `leetkob-pa3` / `leetkob-vm`; the real ones are above).

### Where each environment's configuration lives

| Environment | Database / web | Model key and worker limits |
|---|---|---|
| Public VM | `/opt/leetkob/.env` (root:leetkob, 640) | `/etc/leetkob/worker.env` (root:leetkob, 640): `MODEL_OFF`, `MODEL_NAME`, `MODEL_LAB_BUDGET_MICRO_USD=2000000`, key |
| Local | `.env` from `.env.example` (git-ignored) | same `.env`; `MODEL_OFF=1` by default |
| CI | workflow env in `.github/workflows/` | repository secret, `live-eval` job only |

The key never enters an image, Git, a log line or a sandbox container.

### Going back to the previous release

```bash
sudo git -C /opt/leetkob checkout --detach pa3     # previous verified tag
sudo DOMAIN=leetkob-awad-k23.japaneast.cloudapp.azure.com REF=pa3 \
  bash /opt/leetkob/deploy/vm-bootstrap.sh
sudo systemctl disable --now 'leetkob-worker@*'     # pa3's script runs the old single unit
systemctl is-active leetkob-worker
```

Migrations 00008–00012 only add columns with defaults, tables and an index, so the older code
runs against the newer schema; **never run migration downs against live marks**. Restoring
the dump from step 0 replaces live data and is the last resort only.

## 2. Publishing, appeals and real-time results — FAQ entries we rely on

Source: the product owners' FAQ, `tkob-team/LeeTKOB-FAQ`, blob
`4522687ccdab0bd5d7f6e3c0060410d7bc05bd44` (read 20 Dec).

| FAQ | What the deployment does |
|---|---|
| FAQ-02/03 | The latest submission received strictly before the deadline counts. |
| FAQ-08 | A student sees the judge result live, but constraint findings and deductions stay hidden until Publish. |
| FAQ-09/10 | The verdicts the TA must review, with their evidence, are in the review queue; Publish is refused (409 `pending-reviews`) while one is undecided. |
| FAQ-11 | Mark = `max(0, 10 − sum(deductions))`. |
| **FAQ-12** | **Publish is refused until the lab deadline has passed** and every required review is done; Publish is idempotent; the original published mark is kept and later changes are audited. In the walkthrough, set the deadline a few minutes ahead, submit, wait for it to pass, then Publish. |
| FAQ-13/14 | One appeal per published deduction, within seven days of publication, with a sentence saying why it was not violated; an appeal before Publish or on another student's submission is refused. Accepting or rejecting needs a reason, kept with who and when. A rejected appeal cannot be reopened; the TA can still correct the mark separately. |

The judge status updates on the student page without a reload, from queued to the final result.
Rehearsed on the public site on 21 Dec with the model on, through the API the pages use:
[`scripts/pa5-public-walkthrough.mjs`](scripts/pa5-public-walkthrough.mjs), all six steps pass
([report](docs/PA5/evidence/public-walkthrough-2026-12-21.json)). Refusals: an appeal before
Publish → 409 `appeal-not-available`; a second appeal after a rejection → 409
`appeal-already-filed`; another student's submission → 404 `not-found`. The contract names every
appeal error: [`docs/contract/publication.md`, "Appeal errors"](docs/contract/publication.md#appeal-errors).
The six steps are also [recorded in the browser](https://youtu.be/GlWcBDCxLwk) on the tagged deployment. A script drove the
three Chrome windows. The pages have no button for a refused appeal, so the script sent those three
requests from the student's page and shows the server's reply in a yellow bar.
Hard rules are constraints of the form ``Do not use `name`.`` / ``Do not call `name`.``; every other
constraint is decided by the model.

## 3. Logs, metrics, traces, SLO and alert

**Dashboard:** `/api/observability` (sign in as the TA in `ACCESS.md`, then pick the lab). It
refreshes every 5 s and is scoped to the TA's own classes (students and other TAs are refused).
It shows: request rate and errors (5 min), queue depth and oldest-job age, judge time p50/p95,
model calls (count, submissions reaching the model, latency, errors, timeouts, tokens, cost),
unsure share, model spend against the per-lab cap, the SLO state, alert history, and the trace spans.

**Trace and logs by one id:** the submission UUID is the trace id. Type it into "Submission
correlation ID" to see its spans: `http.request` → `queue.wait.wall` → `worker.process` →
`judge` / `sandbox.run` → `rules` / `sandbox.analyze` → `model.stage` → `provider.call` (model,
tokens, cost) → stored verdict, each with its duration. The page lists the newest 1,000 spans
of the lab.

**Every log line for one submission:** each span is also written as one JSON log line with
`level`, `time`, `service`, `stage`, `submissionId`. After typing the id, follow "All log lines
for this submission", or open (as the TA, read-only)
`/api/observability/labs/<lab-id>/logs?submission=<submission-id>`: it returns every line of that
submission, oldest first, with no 1,000-span limit (commit `0982655`). The same lines on the VM:

```bash
sudo journalctl -u 'leetkob-worker@*' -o cat | grep <submission-uuid>
sudo docker compose -f /opt/leetkob/compose.pa3.yaml logs api | grep <submission-uuid>
```

No log line or span contains source code, prompts, tests, credentials, names or the model key.

**SLO:** 95% of submissions in a lab get a final judge result within 60 s of receipt.
Eligible = completed submissions plus unfinished ones older than 60 s; breach = completed after
60 s, or unfinished and older than 60 s. **Alert:** FIRING when breaches exceed 5% of eligible,
RESOLVED at ≤ 5%; transitions are stored in PostgreSQL and shown in the dashboard's alert history.
The API evaluates the alert for every active lab **every 30 seconds**, and again on each
dashboard refresh (commit `0982655`); each change is stored and also logged as a `slo.alert`
line (`level` `warn` when FIRING). There is no email or chat notification.

**It fired on the public deployment** during both 80-student runs on 21 Dec: 10:20:22 UTC
(lab `e8522a8f…`, one worker) and 10:57:21 UTC (lab `70582d58…`, two workers). Those two fired
on dashboard refreshes, before the 30-second timer existed. On the tagged deployment it fired
again during load run 3: stored at 16:42:07.263 UTC and logged by the API as
`{"level":"warn",…,"service":"slo","stage":"slo.alert","outcome":"FIRING",…}` at 16:42:07.279
([ledger and log line](load/evidence/public-run3-ledger.txt),
[screenshot](load/evidence/public-run3-dashboard-2.jpg)). Screenshots:
`load/evidence/public-run-dashboard-2.jpg`, `load/evidence/public-run2-dashboard-2.jpg`. With 80
submissions arriving at once, the SLO is not met: run 2's p95 was 381 s (see `load/RESULT.md`).

## 4. Load test

Script and Dockerfile in [`load/`](load/). It needs only the base URL and credentials; with
no `LAB_ID` the TA account creates a fresh lab (tests, one hard-rule and one model constraint).

```bash
docker build -t leetkob-load:pa5 load
docker run --rm \
  -e BASE_URL=https://leetkob-awad-k23.japaneast.cloudapp.azure.com \
  -e TA_EMAIL -e TA_PASSWORD -e STUDENTS_JSON \
  leetkob-load:pa5 > load-output.json
```

`TA_EMAIL`/`TA_PASSWORD` are the load-test TA and `STUDENTS_JSON` is the JSON array of the 80
`{email,password}` load-test accounts, both from `ACCESS.md`; set them in the shell, never in a
file in the repo. Optional: `CLASS_ID`, `LAB_ID` (reuse a lab).

Result on `8bc0a9e`, 21 Dec, two workers, model on (`pa5` = `93d78af` differs from it only by the
review-page fix of PR #36, which the load path does not use): 80/80
accepted and judged, 0 5xx, 0 duplicates, p50/p95 202 s / 382 s, queue drained in 6 min 40 s,
80 submissions reached the model, US$0.0678. First saturated: our own 5 s model-request pacing
per worker. Details, the earlier runs and the commits made because of them:
[`load/RESULT.md`](load/RESULT.md).

## 5. Post-mortem

[`docs/postmortem/2026-12-21-public-queue-saturation.md`](docs/postmortem/2026-12-21-public-queue-saturation.md)
— a real event on the public deployment: during the first 80-student run the single worker
drained the queue in 11 min 39 s and the SLO alert fired; fixed by PR #32 and checked by run 2.
The team's earlier deliberately injected local drill is kept as history:
[`docs/postmortem/2026-12-20-local-worker-hold-drill.md`](docs/postmortem/2026-12-20-local-worker-hold-drill.md).

## 6. AI-LOG

[`AI-LOG.md`](AI-LOG.md): entries dated 20–22 Dec. Production model `gemini-3.5-flash-lite`;
measured cost of one 80-submission lab: US$0.0678 in load run 3 (US$0.00085 per
submission), read from the model-call ledger (`load/evidence/public-run3-ledger.txt`).
