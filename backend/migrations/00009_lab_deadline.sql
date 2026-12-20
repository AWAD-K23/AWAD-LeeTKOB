-- +goose Up
-- Unknown legacy deadlines remain unknown; never invent an elapsed deadline.
ALTER TABLE labs ADD COLUMN deadline timestamptz;

-- +goose Down
ALTER TABLE labs DROP COLUMN deadline;
