-- +goose Up
CREATE TABLE appeals (
    id uuid PRIMARY KEY,
    lab_id uuid NOT NULL,
    revision bigint NOT NULL,
    submission_id uuid NOT NULL REFERENCES submissions(id),
    constraint_id uuid NOT NULL REFERENCES lab_constraints(id),
    student_id uuid NOT NULL REFERENCES users(id),
    explanation text NOT NULL CHECK (length(btrim(explanation)) > 0),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','rejected')),
    submitted_at timestamptz NOT NULL DEFAULT now(),
    decided_by uuid REFERENCES users(id),
    decision_reason text,
    decided_at timestamptz,
    UNIQUE (lab_id,revision,submission_id,constraint_id),
    UNIQUE (id,lab_id,revision,submission_id),
    FOREIGN KEY (lab_id,revision,submission_id)
        REFERENCES published_results(lab_id,revision,submission_id),
    CHECK (
        (status='pending' AND decided_by IS NULL AND decision_reason IS NULL AND decided_at IS NULL)
        OR
        (status IN ('accepted','rejected') AND decided_by IS NOT NULL
            AND length(btrim(decision_reason)) > 0 AND decided_at IS NOT NULL)
    )
);
CREATE INDEX appeals_lab_queue ON appeals(lab_id,revision,status,submitted_at);

CREATE TABLE mark_adjustments (
    id uuid PRIMARY KEY,
    lab_id uuid NOT NULL,
    revision bigint NOT NULL,
    submission_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('appeal','manual')),
    appeal_id uuid,
    actor_id uuid NOT NULL REFERENCES users(id),
    reason text NOT NULL CHECK (length(btrim(reason)) > 0),
    previous_mark numeric NOT NULL CHECK (previous_mark BETWEEN 0 AND 10),
    new_mark numeric NOT NULL CHECK (new_mark BETWEEN 0 AND 10),
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (lab_id,revision,submission_id)
        REFERENCES published_results(lab_id,revision,submission_id),
    FOREIGN KEY (appeal_id,lab_id,revision,submission_id)
        REFERENCES appeals(id,lab_id,revision,submission_id),
    UNIQUE (appeal_id),
    CHECK ((kind='appeal' AND appeal_id IS NOT NULL) OR (kind='manual' AND appeal_id IS NULL))
);
CREATE INDEX mark_adjustments_result ON mark_adjustments(lab_id,revision,submission_id,created_at,id);

-- Adjustments are an audit log, not mutable current-state rows.
-- +goose StatementBegin
CREATE FUNCTION reject_mark_adjustment_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'mark adjustment history is append-only';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER mark_adjustments_append_only
    BEFORE UPDATE OR DELETE ON mark_adjustments
    FOR EACH ROW EXECUTE FUNCTION reject_mark_adjustment_mutation();

-- +goose Down
DROP TRIGGER mark_adjustments_append_only ON mark_adjustments;
DROP FUNCTION reject_mark_adjustment_mutation();
DROP TABLE mark_adjustments,appeals;
