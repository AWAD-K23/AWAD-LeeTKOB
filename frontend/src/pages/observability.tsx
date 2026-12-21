import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Activity, RefreshCw, Search } from "lucide-react";
import { api } from "@/lib/api";
import { EmptyState, Feedback, Loading, PageHeader } from "@/components/layout";

type ObservabilityLab = {
  id: string;
  title: string;
};

type ObservabilityAlert = {
  id: number;
  observed_at: string;
  state: string;
  eligible: number;
  breached: number;
  rule: string;
};

type ObservabilitySpan = {
  id: number;
  submission_id: string | null;
  span_id: string;
  parent_id: string;
  service: string;
  stage: string;
  outcome: string;
  started_at: string;
  duration_ms: number;
  status_code: number | null;
  model: string | null;
  provider_id: string | null;
  input_tokens: number | null;
  output_tokens: number | null;
  cost_micro_usd: number;
  usage_known: boolean;
};

type ObservabilityPayload = {
  labId: string;
  queueDepth: number;
  oldestJobSeconds: number;
  requestRate: {
    windowSeconds: number;
    requestsPerSecond: number;
    errors: number;
    errors5xx: number;
    scope: string;
  };
  judgeDuration: {
    count: number;
    p50Ms: number | null;
    p95Ms: number | null;
  };
  modelCalls: {
    count: number;
    errors: number;
    timeouts: number;
    latencyP95Ms: number | null;
    inputTokens: number;
    outputTokens: number;
    costMicroUsd: number;
    unknownUsage: number;
  };
  unsureShare: number;
  budget: {
    capMicroUsd: number | null;
    modelEnabled: boolean | null;
    reservedOrChargedMicroUsd: number;
    unknownUsageReservations: number;
  };
  slo: {
    target: string;
    window: string;
    eligible: number;
    breached: number;
    state: string;
  };
  alerts: ObservabilityAlert[];
  spans: ObservabilitySpan[];
};

function formatUsd(microUsd: number | null | undefined) {
  if (microUsd == null) return "—";
  return `$${(microUsd / 1_000_000).toFixed(4)}`;
}

function formatMs(ms: number | null | undefined) {
  if (ms == null) return "—";
  return `${ms.toFixed(1)} ms`;
}

export function ObservabilityPage() {
  const [selectedLabId, setSelectedLabId] = useState("");
  const [filter, setFilter] = useState("");

  const labsQuery = useQuery({
    queryKey: ["observability-labs"],
    queryFn: () => api<ObservabilityLab[]>("/observability/labs"),
  });

  const activeLabId = selectedLabId || labsQuery.data?.[0]?.id || "";

  const dataQuery = useQuery({
    queryKey: ["observability-data", activeLabId],
    queryFn: () =>
      api<ObservabilityPayload>(`/observability/labs/${activeLabId}`),
    enabled: Boolean(activeLabId),
    refetchInterval: 5000,
  });

  const normalizedFilter = filter.trim().toLowerCase();
  const spans = (dataQuery.data?.spans ?? []).filter((span) => {
    if (!normalizedFilter) return true;
    return (span.submission_id ?? "").toLowerCase().includes(normalizedFilter);
  });

  return (
    <div className="page-container">
      <PageHeader
        eyebrow="OPERATIONS"
        title="Observability"
        description="Scoped queue metrics, SLO alerts, and payload-free traces."
        action={
          dataQuery.data && (
            <span
              className={`verdict ${
                dataQuery.data.slo.state === "FIRING" ? "failed" : "accepted"
              }`}
            >
              <Activity size={14} />
              SLO: {dataQuery.data.slo.state}
            </span>
          )
        }
      />

      <Feedback
        error={labsQuery.error || dataQuery.error}
        retry={() => {
          void labsQuery.refetch();
          if (activeLabId) void dataQuery.refetch();
        }}
      />

      <div className="section-toolbar">
        <select
          aria-label="Select lab"
          value={activeLabId}
          onChange={(event) => setSelectedLabId(event.target.value)}
          disabled={!labsQuery.data?.length}
        >
          {!labsQuery.data?.length && (
            <option value="">No labs available</option>
          )}
          {labsQuery.data?.map((lab) => (
            <option key={lab.id} value={lab.id}>
              {lab.title} ({lab.id.slice(0, 8)})
            </option>
          ))}
        </select>

        <label className="search-field">
          <Search size={17} />
          <input
            aria-label="Filter by submission ID"
            placeholder="Filter by submission ID…"
            value={filter}
            onChange={(event) => setFilter(event.target.value)}
          />
        </label>

        <button
          type="button"
          className="btn"
          onClick={() => void dataQuery.refetch()}
          disabled={!activeLabId || dataQuery.isFetching}
        >
          <RefreshCw size={15} />
          Refresh
        </button>
      </div>

      {labsQuery.isPending ? (
        <Loading />
      ) : !activeLabId ? (
        <EmptyState title="No labs found">
          Create a class and lab first to inspect telemetry.
        </EmptyState>
      ) : dataQuery.isPending ? (
        <Loading />
      ) : (
        dataQuery.data && (
          <div className="form-layout">
            <div className="class-grid">
              <div className="panel form-section">
                <div className="section-label">Queue</div>
                <h2>{dataQuery.data.queueDepth} queued / processing</h2>
                <p className="muted">
                  Oldest job: {dataQuery.data.oldestJobSeconds.toFixed(1)} s
                </p>
              </div>

              <div className="panel form-section">
                <div className="section-label">API (5 min)</div>
                <h2>
                  {dataQuery.data.requestRate.requestsPerSecond.toFixed(2)}{" "}
                  req/s
                </h2>
                <p className="muted">
                  4xx/5xx: {dataQuery.data.requestRate.errors} · 5xx:{" "}
                  {dataQuery.data.requestRate.errors5xx}
                </p>
              </div>

              <div className="panel form-section">
                <div className="section-label">Judge Duration</div>
                <h2>{dataQuery.data.judgeDuration.count} judged</h2>
                <p className="muted">
                  p50: {formatMs(dataQuery.data.judgeDuration.p50Ms)} · p95:{" "}
                  {formatMs(dataQuery.data.judgeDuration.p95Ms)}
                </p>
              </div>

              <div className="panel form-section">
                <div className="section-label">AI Model Calls</div>
                <h2>{dataQuery.data.modelCalls.count} calls</h2>
                <p className="muted">
                  Errors: {dataQuery.data.modelCalls.errors} · Timeouts:{" "}
                  {dataQuery.data.modelCalls.timeouts} · p95:{" "}
                  {formatMs(dataQuery.data.modelCalls.latencyP95Ms)}
                </p>
              </div>

              <div className="panel form-section">
                <div className="section-label">Budget & Unsure</div>
                <h2>
                  {formatUsd(dataQuery.data.budget.reservedOrChargedMicroUsd)} /{" "}
                  {formatUsd(dataQuery.data.budget.capMicroUsd)}
                </h2>
                <p className="muted">
                  Unsure share: {(dataQuery.data.unsureShare * 100).toFixed(1)}%
                </p>
              </div>

              <div className="panel form-section">
                <div className="section-label">
                  SLO ({dataQuery.data.slo.target})
                </div>
                <h2>
                  {dataQuery.data.slo.breached} / {dataQuery.data.slo.eligible}{" "}
                  breached
                </h2>
                <p className="muted">{dataQuery.data.slo.window}</p>
              </div>
            </div>

            <section className="panel table-wrap">
              <div className="panel-title">
                <Activity size={16} />
                SLO Alert History
              </div>
              {dataQuery.data.alerts.length === 0 ? (
                <EmptyState title="No SLO alerts recorded">
                  Alert transitions appear here when a lab breaches or resolves
                  the 60s target.
                </EmptyState>
              ) : (
                <table>
                  <thead>
                    <tr>
                      <th>Observed (UTC)</th>
                      <th>State</th>
                      <th>Breached / Eligible</th>
                      <th>Rule</th>
                    </tr>
                  </thead>
                  <tbody>
                    {dataQuery.data.alerts.map((alert) => (
                      <tr key={alert.id}>
                        <td className="mono muted">{alert.observed_at}</td>
                        <td>
                          <span className="small-tag">{alert.state}</span>
                        </td>
                        <td>
                          {alert.breached} / {alert.eligible}
                        </td>
                        <td className="muted">{alert.rule}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </section>

            <section className="panel table-wrap">
              <div className="panel-title">
                <Activity size={16} />
                Correlated Spans ({spans.length})
              </div>
              {spans.length === 0 ? (
                <EmptyState title="No telemetry spans found">
                  {normalizedFilter
                    ? "No spans in this lab match that submission ID. Make sure the right lab is selected above, or that the submission was judged after telemetry was enabled."
                    : "Submit and judge a solution in this lab to see correlated spans."}
                </EmptyState>
              ) : (
                <table>
                  <thead>
                    <tr>
                      <th>Submission</th>
                      <th>Service / Stage</th>
                      <th>Outcome</th>
                      <th>Start (UTC)</th>
                      <th>Duration</th>
                      <th>Span / Parent</th>
                      <th>Model / Usage</th>
                    </tr>
                  </thead>
                  <tbody>
                    {spans.map((span) => (
                      <tr key={span.id}>
                        <td className="mono muted">
                          {span.submission_id || "—"}
                        </td>
                        <td>
                          {span.service} / {span.stage}
                        </td>
                        <td>
                          <span className="small-tag">{span.outcome}</span>
                        </td>
                        <td className="mono muted">{span.started_at}</td>
                        <td>{span.duration_ms.toFixed(2)} ms</td>
                        <td className="mono muted">
                          {span.span_id.slice(0, 8)} /{" "}
                          {span.parent_id ? span.parent_id.slice(0, 8) : "—"}
                        </td>
                        <td className="mono muted">
                          {span.model
                            ? `${span.model} (in:${span.input_tokens ?? 0} out:${span.output_tokens ?? 0} ${formatUsd(span.cost_micro_usd)})`
                            : "—"}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </section>
          </div>
        )
      )}
    </div>
  );
}
