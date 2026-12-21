-- +goose Up
-- One-time NULL-to-explicit recovery; creation deadlines need no recovery row.
CREATE TABLE lab_deadline_history (
    lab_id uuid PRIMARY KEY REFERENCES labs(id),
    configured_by uuid NOT NULL REFERENCES users(id),
    configured_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    previous_deadline timestamptz CHECK (previous_deadline IS NULL),
    new_deadline timestamptz NOT NULL
);

-- +goose Down
DROP TABLE lab_deadline_history;
