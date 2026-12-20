# FAQ-02/03 submission admission and counted-population design

**Status:** Approved slice scope; one admission-versus-Publish ordering case is
intentionally gated on a deterministic test and may require product-owner policy.

## Intent

Implement official FAQ-02/03 for this isolated PA#5 branch: accept an enrolled
student's new submission only if the trusted server receives it strictly before
the lab deadline; accept every eligible pre-cutoff retry by idempotency key even
after cutoff; count the latest eligible pre-cutoff submission per student,
regardless of judge verdict; and use the same population for TA review, Publish
and published marks. Labs without a deadline keep current open-submission
compatibility.

## Binding decisions

- FAQ-02 says “before the deadline”; FAQ-03 says no submissions after deadline.
  Therefore the admission predicate is `received_at < deadline`. Equality is
  late. This differs deliberately from FAQ-12 Publish, where equality permits
  Publish after the deadline has elapsed.
- `received_at` is one timestamp from the trusted API/server clock, captured
  once for the request and persisted as submission `created_at`. The browser and
  worker never supply or modify it. Judging may complete after cutoff without
  making the accepted submission ineligible.
- Idempotency lookup/replay and key-mismatch rejection precede admission
  rejection. A matching successful retry returns the original 201 body after
  cutoff; a mismatch remains 422. A genuinely new key after cutoff inserts no
  submission, job or idempotency record.
- An eligible submission is newest by `(created_at DESC, id DESC)` among rows
  where `deadline IS NULL OR created_at < deadline`. The UUID tie-break is
  deterministic and follows the existing contract ordering.
- Reuse one SQL eligibility/population expression in every selection path:
  review sampling/progress, TA queue and review authorization, Publish
  completeness and result snapshot, and published-result membership. Older
  pre-cutoff submissions stay read-only; an older Accepted attempt cannot
  replace a newer eligible Wrong Answer.
- Preserve no-deadline compatibility and the existing deadline/review Publish
  guards. Any rejected post-publication new submission must leave published
  results, submission rows, jobs and idempotency records unchanged.

## Approaches considered

1. **Shared eligible-population SQL predicate (selected):** filter by the lab
   deadline and choose one latest eligible submission in every relevant query.
   This uses the existing immutable submission timestamp, tie-break, review
   revision, and publication snapshot; it adds no counted-population schema.
2. **Persist a frozen per-student snapshot at cutoff:** explicit and inspectable,
   but requires a new lifecycle and migration despite late admission being
   rejected and the current review revision already invalidating changed
   populations. Not selected for this slice.

## Admission versus Publish ordering gate

Capturing receipt time before a later lab-row lock creates a potential conflict:
if a request is received pre-cutoff but has not durably recorded its admission,
Publish may acquire the row lock first after cutoff. Publishing without that
request violates FAQ-02; accepting it after Publish changes published results;
rejecting it because Publish won violates strict receipt-time admission.

Before claiming the freeze correct, add a deterministic PostgreSQL test that:
1. captures a pre-cutoff receipt timestamp;
2. leaves the admission transaction in flight before its lab lock/write;
3. lets Publish win the lab lock first; and
4. checks admission outcome and publication/result consistency.

Do not paper over a failing outcome by stamping after lock acquisition or by
allowing post-publication mutation. If the FAQ does not select a coherent
outcome for this exact case, preserve the RED evidence, report the conflict, and
continue independent cutoff, replay, tie-order, latest-verdict, and
review/Publish/marks consistency tests. No separate intent queue, API-process
mutex, delay, or background-worker change is authorized without a justified
design decision.

## Non-goals

No per-student extension, late grace period, lab reopening, manual count override,
appeals, new UI redesign, worker timestamp mutation, dependency upgrade, or
changes to the already verified deadline configuration/Publish gates.

## Verification and release boundary

Use deterministic server time and private PostgreSQL schemas/cluster. Commit
focused failing tests before implementation. Cover cutoff-minus-one unit,
equality and after; no-deadline acceptance; matching replay and mismatch after
cutoff; atomic no-row/no-job late refusal; receipt/Publish concurrency; a newer
Wrong Answer excluding older Accepted; timestamp ties; TA queue/review,
publication snapshot and student result agreement; and existing review/Publish
regressions. Small actionable late-error UI copy is optional and only added if
needed by the contract. Stop at a clean local checkpoint; no remote operations.
