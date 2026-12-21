-- +goose Up
-- Fixed columns only: never persist request bodies, code, prompts or errors.
CREATE TABLE telemetry_spans (
    id bigserial PRIMARY KEY,
    submission_id uuid,
    lab_id uuid,
    span_id text NOT NULL,
    parent_id text NOT NULL DEFAULT '',
    service text NOT NULL,
    stage text NOT NULL,
    outcome text NOT NULL,
    started_at timestamptz NOT NULL,
    duration_ms double precision NOT NULL CHECK(duration_ms>=0),
    status_code integer NOT NULL DEFAULT 0,
    model text NOT NULL DEFAULT '',
    provider_id text NOT NULL DEFAULT '',
    input_tokens bigint NOT NULL DEFAULT 0,
    output_tokens bigint NOT NULL DEFAULT 0,
    cost_micro_usd bigint NOT NULL DEFAULT 0,
    usage_known boolean NOT NULL DEFAULT false
);
CREATE INDEX telemetry_submission ON telemetry_spans(submission_id,id);
CREATE INDEX telemetry_lab_time ON telemetry_spans(lab_id,started_at);
CREATE TABLE telemetry_alerts (
    id bigserial PRIMARY KEY,
    lab_id uuid NOT NULL REFERENCES labs(id),
    observed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    state text NOT NULL CHECK(state IN ('FIRING','RESOLVED')),
    eligible bigint NOT NULL,
    breached bigint NOT NULL,
    rule text NOT NULL DEFAULT '95% of submissions final within 60 seconds'
);
CREATE INDEX telemetry_alert_lab ON telemetry_alerts(lab_id,id DESC);
CREATE TABLE telemetry_budgets (
    lab_id uuid PRIMARY KEY REFERENCES labs(id),
    cap_micro_usd bigint NOT NULL,
    model_enabled boolean NOT NULL,
    observed_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
-- +goose Down
DROP TABLE telemetry_budgets,telemetry_alerts,telemetry_spans;
