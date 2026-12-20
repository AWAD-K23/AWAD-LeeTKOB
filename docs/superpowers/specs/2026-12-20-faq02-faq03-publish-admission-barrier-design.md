# FAQ-02/03 Publish admission barrier design

**Status:** Authorized local design for the current single-process API topology.

## Intent and contract

Resolve the submission/Publish race without changing FAQ receipt semantics.
FAQ-02 selects each student's latest pre-deadline attempt regardless of verdict
and says the pre-deadline review queue is provisional until cutoff. FAQ-03 uses
trusted server receipt time, not judge completion. FAQ-12 permits lab-wide
Publish only after deadline and required TA review; repeat Publish is safe.

An on-time HTTP request that has entered the submission handler must not be
omitted by a Publish that completes while the request is still being admitted.
The stored eligibility timestamp remains the trusted server clock value captured
by the outer API ingress wrapper before session middleware. Neither a database
lock nor admission-barrier registration is the timestamp or the cutoff predicate.

## Selected design

Use a zero-value, per-`api.Server`, per-lab in-memory admission barrier. The
outer wrapper registers each matching submission request and samples the trusted
clock before `Sessions.LoadAndSave` performs session I/O. It unregisters on
every return path, after session middleware and any database transaction
rollback/commit handling. Publish waits on a condition channel until registered
requests drain, then runs the existing lab-row lock, deadline, review and
judging completeness checks. This is an event-driven wait, not a sleep. A
request that commits just before the barrier drains is visible to Publish; its
queued job or required TA review keeps Publish from committing until that work
finishes. Later Publish then snapshots the eligible row.

Matching idempotent replays and rejected/failed requests are registered too,
and always unregister. This keeps lifecycle cleanup simple and avoids a replay
or error path leaking the barrier. New genuinely late requests remain rejected
by the captured trusted receipt predicate and do not mutate rows.

## Approaches considered

1. **Per-process per-lab condition barrier (selected):** directly accounts for
   handlers as they enter the current API process, requires no fixed delay or
   migration, and composes with existing database completeness gates. It
   assumes every submission and Publish for a lab reaches the same live API
   process. The current `cmd/server` starts one API process; horizontal replicas
   or process loss would require a shared durable barrier.
2. **Persistent database admission reservations:** useful across replicas and
   restart, but a reservation still has to be durably registered before Publish
   can know it exists. Without a front-door shared ordering primitive, the gap
   between HTTP receipt and first database registration recreates the same
   race. A safe distributed version requires a separate topology/ingress
   protocol and is outside this local request.
3. **Fixed grace period or sleeping after cutoff:** rejected because it cannot
   prove the queue drained and changes latency without a correctness guarantee.

## Scope and constraints

- Keep strict `received_at < deadline`; equality remains late.
- Keep idempotency replay/mismatch before late rejection and keep no-deadline
  compatibility.
- Keep Publish's deadline/review guards and stable published-result snapshot.
- Do not add a grace interval, redefine receipt as lock acquisition, or weaken
  tests/FAQ behavior.
- No deployment or topology change. Appeals remain separate.

## Verification

Use isolated PostgreSQL to first show the existing race regression fails. Then
prove Publish cannot commit an incomplete snapshot while an on-time handler is
in flight; after submission commit, Publish is blocked by judging/review state;
after those are complete, a subsequent Publish snapshots the on-time row.
Also prove matching retry, mismatch, malformed/failed request cleanup and late
rejection do not leak the barrier. Run all backend tests, Go vet, formatting and
diff checks. Report the single-process process/topology assumption prominently.
