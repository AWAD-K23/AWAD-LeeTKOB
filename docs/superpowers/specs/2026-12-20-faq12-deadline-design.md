# FAQ-12 deadline transition — approved local design

Khoa's coordinator explicitly selected this design on December 20, 2026.
This is a development choice, not a release-base, merge or deployment approval.

## Approach and scope

Add a nullable `timestamptz` to labs without a default/backfill. Accept omitted
deadline on creation for current clients. An explicitly supplied deadline must
be a nonzero RFC3339 timestamp with an offset; reject null, malformed and
non-string values. Store the instant, not a timezone-less wall time.

Publish uses the server clock, evaluated after acquiring the existing lab lock.
Missing deadline returns 409 `deadline-required`; a future deadline returns 409
`deadline-not-reached`. At the deadline and after it, the existing stale-revision,
pending-review and incomplete-judging checks still apply. Tests inject time;
production defaults to `time.Now`. No client-supplied clock.

Alternatives rejected: requiring deadline immediately breaks existing creation
callers; inventing a deadline for legacy labs fabricates policy/data; permitting
Publish without a deadline contradicts the approved fail-closed rule.

Late admission, counted-submission freeze, UI and appeals are separate slices.
No deadline-update route exists in the pinned router. **Do not release this slice
alone:** immediate companion work must let assigned TAs configure existing labs
through an authenticated API/UI and require deadline input in the new-lab UI.
No permanently stranded legacy labs are acceptable.

## Evidence and safety

Start solely from `0ac368eff00e2fb3d974d1b22446e249277891f6` in an independent
branch/worktree. Commit each focused failing guard test before its fix.
Use a private native PostgreSQL test cluster with per-test schemas, never the
live provisional stack or Codex workspaces. Keep model calls off. No remote writes.

Source: [FAQ-12](https://github.com/tkob-team/LeeTKOB-FAQ/blob/main/FAQ.md#faq-12),
blob `4522687ccdab0bd5d7f6e3c0060410d7bc05bd44`, read December 20.
Current Classroom PA#5 post and all announcements refreshed around 05:20 UTC:
unchanged from originals read in this session except generated thumbnail URLs;
17 announcements, 13 coursework, no next-page token. Local updated rubric read;
original rubric and brief were read earlier in this conversation. PA#5 due
December 23 at 22:00; marking December 24–30. This slice supports criterion 2,
not a complete C2 result or score.
