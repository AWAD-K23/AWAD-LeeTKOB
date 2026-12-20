import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type Appeal, type PublishedResult } from "@/lib/api";
import { Feedback } from "@/components/layout";

function StudentDeduction({
  result,
  deduction,
}: {
  result: PublishedResult;
  deduction: PublishedResult["deductions"][number];
}) {
  const cache = useQueryClient();
  const [explanation, setExplanation] = useState("");
  const appeal = useMutation({
    mutationFn: () =>
      api(
        `/submissions/${result.submissionId}/constraints/${deduction.constraintId}/appeals`,
        {
          explanation,
        },
      ),
    onSuccess: async () => {
      setExplanation("");
      await cache.invalidateQueries({
        queryKey: ["published-result", result.submissionId],
      });
    },
  });

  return (
    <li className="appeal-deduction">
      <h3>{deduction.constraint}</h3>
      <p>Published deduction: {deduction.amount} points</p>
      {deduction.appealStatus ? (
        <div>
          <p role="status">
            Appeal {deduction.appealStatus}
            {deduction.decidedAt
              ? ` · ${new Date(deduction.decidedAt).toLocaleString()}`
              : ""}
          </p>
          {deduction.explanation && (
            <p>
              <strong>Your explanation:</strong> {deduction.explanation}
            </p>
          )}
          {deduction.decisionReason && (
            <p>
              <strong>TA reason:</strong> {deduction.decisionReason}
            </p>
          )}
        </div>
      ) : deduction.canAppeal ? (
        <form
          className="appeal-form"
          onSubmit={(event) => {
            event.preventDefault();
            appeal.mutate();
          }}
        >
          <label>
            Explain in at least one sentence why you did not violate this
            constraint
            <textarea
              required
              maxLength={5000}
              value={explanation}
              onChange={(event) => setExplanation(event.target.value)}
            />
          </label>
          <Feedback error={appeal.error} />
          <button
            className="btn"
            disabled={appeal.isPending || !explanation.trim()}
          >
            {appeal.isPending ? "Submitting…" : "Appeal this deduction"}
          </button>
        </form>
      ) : (
        <p className="muted">The seven-day appeal window is closed.</p>
      )}
    </li>
  );
}

export function StudentPublishedResult({
  result,
}: {
  result: PublishedResult;
}) {
  return (
    <section
      className="panel form-section"
      aria-labelledby="published-mark-heading"
    >
      <h2 id="published-mark-heading">Published mark</h2>
      <p className="published-mark">
        Current mark: <strong>{result.mark} / 10</strong>
      </p>
      {result.mark !== result.originalMark && (
        <p>Original published mark: {result.originalMark} / 10</p>
      )}
      <p className="muted">
        Published {new Date(result.publishedAt).toLocaleString()}
      </p>
      <ul className="appeal-list">
        {result.deductions.map((deduction) => (
          <StudentDeduction
            key={deduction.constraintId}
            result={result}
            deduction={deduction}
          />
        ))}
      </ul>
      {!result.deductions.length && (
        <p>No constraint deductions were published.</p>
      )}
      {!!result.markHistory.length && (
        <details>
          <summary>Mark history</summary>
          <ol className="mark-history">
            {result.markHistory.map((item, index) => (
              <li key={`${item.type}-${item.createdAt}-${index}`}>
                {item.type === "appeal" ? "Appeal" : "TA manual correction"}:{" "}
                {item.previousMark} → {item.newMark} · {item.reason} ·{" "}
                {new Date(item.createdAt).toLocaleString()}
              </li>
            ))}
          </ol>
        </details>
      )}
    </section>
  );
}

function ManualMarkCorrection({
  submissionId,
  labId,
}: {
  submissionId: string;
  labId: string;
}) {
  const cache = useQueryClient();
  const [mark, setMark] = useState("");
  const [reason, setReason] = useState("");
  const correction = useMutation({
    mutationFn: () =>
      api(`/submissions/${submissionId}/manual-mark`, {
        mark: Number(mark),
        reason,
      }),
    onSuccess: async () => {
      setMark("");
      setReason("");
      await Promise.all([
        cache.invalidateQueries({ queryKey: ["appeals", labId] }),
        cache.invalidateQueries({
          queryKey: ["published-result", submissionId],
        }),
      ]);
    },
  });

  return (
    <details className="manual-mark-correction">
      <summary>Separate TA manual mark correction</summary>
      <form
        className="appeal-form"
        onSubmit={(event) => {
          event.preventDefault();
          correction.mutate();
        }}
      >
        <label>
          New mark (0–10)
          <input
            type="number"
            min="0"
            max="10"
            step="0.01"
            required
            value={mark}
            onChange={(event) => setMark(event.target.value)}
          />
        </label>
        <label>
          Reason for manual correction
          <textarea
            required
            maxLength={5000}
            value={reason}
            onChange={(event) => setReason(event.target.value)}
          />
        </label>
        <Feedback error={correction.error} />
        <button
          className="btn"
          disabled={correction.isPending || !reason.trim()}
        >
          Save manual correction
        </button>
      </form>
    </details>
  );
}

function AppealDecision({ appeal, labId }: { appeal: Appeal; labId: string }) {
  const cache = useQueryClient();
  const [reason, setReason] = useState("");
  const decide = useMutation({
    mutationFn: (decision: "accepted" | "rejected") =>
      api(`/labs/${labId}/appeals/${appeal.id}/decision`, { decision, reason }),
    onSuccess: async () => {
      setReason("");
      await Promise.all([
        cache.invalidateQueries({ queryKey: ["appeals", labId] }),
        cache.invalidateQueries({
          queryKey: ["published-result", appeal.submissionId],
        }),
      ]);
    },
  });

  return (
    <li className="appeal-review-card panel form-section">
      <h3>{appeal.constraint}</h3>
      <p>
        Student {appeal.studentId} · deduction {appeal.deduction} ·{" "}
        {appeal.submittedAt}
      </p>
      <p>
        <strong>Student explanation:</strong> {appeal.explanation}
      </p>
      {appeal.status === "pending" ? (
        <>
          <label>
            TA decision reason (required for either decision)
            <textarea
              required
              maxLength={5000}
              value={reason}
              onChange={(event) => setReason(event.target.value)}
            />
          </label>
          <Feedback error={decide.error} />
          <div className="form-footer">
            <button
              className="btn btn-primary"
              disabled={decide.isPending || !reason.trim()}
              onClick={() => decide.mutate("accepted")}
            >
              Accept and remove deduction
            </button>
            <button
              className="btn"
              disabled={decide.isPending || !reason.trim()}
              onClick={() => decide.mutate("rejected")}
            >
              Reject appeal
            </button>
          </div>
        </>
      ) : (
        <p role="status">
          {appeal.status} · {appeal.decisionReason} · {appeal.decidedAt}
        </p>
      )}
      <ManualMarkCorrection submissionId={appeal.submissionId} labId={labId} />
    </li>
  );
}

export function AppealQueuePanel({ labId }: { labId: string }) {
  const query = useQuery({
    queryKey: ["appeals", labId],
    queryFn: () => api<Appeal[]>(`/labs/${labId}/appeals`),
    refetchInterval: (state) => (state.state.error ? false : 3000),
  });

  return (
    <section className="panel form-section" aria-labelledby="appeals-heading">
      <h2 id="appeals-heading">Published mark appeals</h2>
      <p className="muted">
        Decide each published deduction separately. Both outcomes require a
        reason. Manual mark correction is a separate action and does not reopen
        an appeal.
      </p>
      <Feedback error={query.error} retry={() => void query.refetch()} />
      {query.isPending && <p className="muted">Loading appeals…</p>}
      {!query.isPending && !query.error && !query.data?.length && (
        <p>No appeals have been filed for this lab.</p>
      )}
      <ul className="appeal-list">
        {query.data?.map((appeal) => (
          <AppealDecision key={appeal.id} appeal={appeal} labId={labId} />
        ))}
      </ul>
    </section>
  );
}
