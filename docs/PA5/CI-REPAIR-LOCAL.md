# Local PR 31 repair candidate

## Source and attribution

Original tested head: `53a579348a93d83f867647d3d2443eeabd875295`.
Unchanged base: `0ac368eff00e2fb3d974d1b22446e249277891f6`.
Intermediate history-cleaned head: `3b512a5cc4c87cb9c0f131f8f270eef3dd63fa96`
(not the publishable base; see ancestry correction below).

The existing isolated rewrite was reused, not restarted. Its 224 reachable
commits retain corresponding authors, committers, dates and subjects. Only
three provenance checksum lines differ at the cleaned head. Their non-secret
container-image checksums were replaced, not exempted from Gitleaks. A literal
backreference left by that rewrite is corrected in this follow-up commit.
Original product SHAs in evidence remain historical provenance, not claims that
those flows were rerun on this replacement. The original repository and its
refs are unchanged. No published history has been rewritten.

Independent ancestry verification caught unrelated historical normalization
from the tree-filter rewrite. The repair reuses its three checksum-cleaned
blobs, but reconstructs each original tree with only those allowed path edits,
and preserves original raw commit metadata and parent topology. Unaffected
commits, including verified main, retain their original object IDs. The final
local follow-up is reparented onto that corrected history, with the tested
product tree unchanged. This correction is entirely inside the isolated copy.

## Evidence fix and its boundary

CI run 50642625729's existing artifact has nested `call` records. Inspecting
only top-level audit keys had incorrectly suggested that responses were absent.
The nested records establish:

- Extra-set uncaught violation: primary returned violation with exact citations
  at lines 4 and 7; confirmation returned violation at line 4 only. The report
  labels line 7 as required evidence. Replacing primary evidence with confirmation
  evidence discarded valid proof. No new model call is needed to establish this.
- Official wrongful flag: both independent passes returned violation with the
  same three exact citations. This is a semantic judgment false positive, not a
  schema/evidence-validation or disagreement-handling defect.
- Official missed violation: primary returned pass with exact evidence. The
  citation union does not correct semantic false negatives.

Keep the stable, deduplicated union of primary and confirmation citations only
when both passes are validated violations. Invalid confirmation, disagreement,
uncertainty, provider failure and budget/timeout failures still fail closed.
The synthetic regression exercises different and identical citations,
disagreement, uncertainty, fabricated text and out-of-range evidence. It failed
before the production change specifically because primary proof disappeared.
No official source, fixture, label, evaluator, threshold, prompt or sandbox
setting is modified. This fix does not claim that the live gate is now green.

## Full-history scan scope and publication boundary

Use pinned Gitleaks 8.30.1 and the unchanged CI command:

```
gitleaks git --log-opts="--all" --redact --exit-code=1 .
```

The local verification copy imports all advertised GitHub branch heads and tags,
not only main and the candidate. The snapshot contains 28 heads and two tags.
GitHub checkout with fetch-depth zero fetches all branch heads and tags, plus
the triggering PR merge ref. A replacement PR's merge ref has clean ancestry;
it does not cause all other PR merge refs to be fetched.

An additive replacement branch alone cannot fix secret-history while
`refs/heads/pa5/integrated-rc-20261220` remains advertised. Closing PR 31 alone
does not delete that branch. The safest no-force publication proposal is:

1. Separately approve publication of a newly named replacement branch/PR.
2. Verify its exact SHA and content before retiring the old candidate.
3. Explicitly approve closing/superseding PR 31 and deleting only the old branch,
   guarded by expected old SHA `53a579348a93d83f867647d3d2443eeabd875295`.
4. Only then authorize fresh CI. Recheck all advertised refs before spending.

The old PR head may remain addressable by GitHub after branch deletion; the
unchanged checkout refspec does not fetch every historical PR ref. Running CI
on the old PR itself would still scan its old merge/head ancestry and fail.
No ref deletion, PR change, push or CI invocation is authorized by this file.

The first local scope simulation scanned 392 commits with the old head present
and exited 1 with three findings; without that newly imported old ref, it
scanned 334 commits and exited 0. These counts precede the ancestry correction;
the final scan must be repeated on the corrected exact head.

## Local verification limits

The new semantic regression was observed failing for primary-proof loss, then
the semantic suite passed after the union fix. Go formatting, vet and the Go
suite passed: 99 test/subtest passes and 41 skips (database and sandbox/compiler
integration prerequisites were absent). Script tests passed 5/5. Official hash
verification passed for 128 files. Frontend lint/format/types/build passed with
two existing refresh warnings and a bundle-size warning; npm reported zero
vulnerabilities. Docker-backed `verify-extra.mjs` was attempted but could not
connect to the Windows Docker engine. No database/sandbox/e2e or real-model
success is claimed from this local environment.

## Smallest bounded semantic diagnostic (proposal only)

First inspect the already-recorded sanitized code/constraint and both verdicts
privately, and derive independent synthetic compliance/violation examples
without copying official code or IDs into production prompts/rules. Offline
fake-model tests can prove data flow and rejection behavior, not whether a real
model recognizes those semantics.

If model behavior remains ambiguous, request one diagnostic batch containing
two independent synthetic cases: an in-place word transformation with an
input/parsing string that is not a reversal working buffer, and a true
second-buffer reversal. Submit each once through the existing checker, with
at most one primary and one existing confirmation call per case: maximum four
calls, no retries, no adaptive case selection and no whole-dataset evaluation.
Use the unchanged provider/model and sanitization. Audit sanitized primary and
confirmation responses privately, report only outcomes/citation validity.

Reserve at most 4 * 478413 microUSD = 1913652 microUSD ($1.913652);
request a hard batch cap of $1.92, enforced before calls, without increasing any
existing lower budget. Timeout or missing usage/IDs is inconclusive, not success.
This tests the suspected scope distinction; it is not a guarantee of passing
the official set. No such diagnostic or paid evaluation has been run here.
Fresh complete CI requires separate spending/publication approval after semantic
repair, not an automatic retry-until-green.
