import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, type PublicationProgress } from "@/lib/api";
import { Feedback } from "@/components/layout";

export function PublicationPanel({ labId }: { labId: string }) {
  const cache = useQueryClient();
  const [deadline, setDeadline] = useState("");
  const [configured, setConfigured] = useState(false);
  const progress = useQuery({
    queryKey: ["publication", labId],
    queryFn: () => api<PublicationProgress>(`/labs/${labId}/publication`),
    refetchInterval: 5000,
  });
  const configure = useMutation({
    mutationFn: () =>
      api(`/labs/${labId}/deadline`, {
        deadline: new Date(deadline).toISOString(),
      }),
    onSuccess: async () => {
      setConfigured(true);
      await cache.invalidateQueries({ queryKey: ["publication", labId] });
    },
  });
  const publish = useMutation({
    mutationFn: () =>
      api(`/labs/${labId}/publish`, {
        reviewRevision: progress.data?.reviewRevision,
      }),
    onSuccess: async () => {
      await cache.invalidateQueries({ queryKey: ["publication", labId] });
      await cache.invalidateQueries({ queryKey: ["review-queue", labId] });
    },
  });

  if (progress.isPending) {
    return (
      <section
        className="panel form-section"
        aria-label="Deadline & publication"
      >
        <h2>Deadline &amp; publication</h2>
        <p className="muted">Loading deadline and review readiness…</p>
      </section>
    );
  }

  const state = progress.data;
  return (
    <section className="panel form-section" aria-label="Deadline & publication">
      <h2>Deadline &amp; publication</h2>
      <Feedback error={progress.error || configure.error || publish.error} />
      {state && (
        <>
          {state.deadline ? (
            <p>
              Deadline:{" "}
              <strong>{new Date(state.deadline).toLocaleString()}</strong>
              {state.deadlineReached ? " · elapsed" : " · not reached"}
            </p>
          ) : (
            <p>No deadline is configured.</p>
          )}
          {!state.deadline && state.previouslyPublished && (
            <p className="help-text">
              This lab was previously published and cannot use one-time deadline
              recovery. Contact an administrator for the approved next step.
            </p>
          )}
          {state.canSetDeadline && (
            <div className="form-section">
              <p>
                Set a deadline once for this never-published legacy lab. This
                cannot be changed afterward.
              </p>
              <label>
                Set deadline
                <input
                  type="datetime-local"
                  required
                  aria-label="Set deadline"
                  value={deadline}
                  onChange={(event) => setDeadline(event.target.value)}
                />
              </label>
              <p className="help-text">
                Interpreted in your browser’s local timezone; saved as UTC.
              </p>
              <button
                className="btn"
                disabled={!deadline || configure.isPending}
                onClick={() => configure.mutate()}
              >
                Set one-time deadline
              </button>
              {configured && <p role="status">Deadline configured</p>}
            </div>
          )}
          <p>
            {state.pending} review{state.pending === 1 ? "" : "s"} pending ·{" "}
            {state.incompleteSubmissions} submission
            {state.incompleteSubmissions === 1 ? "" : "s"} incomplete
          </p>
          {state.published ? (
            <p role="status">Marks published for this review revision.</p>
          ) : (
            <>
              <p role="status">Marks are not published.</p>
              <button
                className="btn btn-primary"
                disabled={!state.canPublish || publish.isPending}
                onClick={() => publish.mutate()}
              >
                Publish marks
              </button>
            </>
          )}
        </>
      )}
    </section>
  );
}
