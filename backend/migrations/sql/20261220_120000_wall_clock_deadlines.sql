-- +goose Up
-- +goose StatementBegin
ALTER TABLE subtasks ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ NULL;
ALTER TABLE flows ADD COLUMN IF NOT EXISTS wall_clock_deadline TIMESTAMPTZ NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE flows DROP COLUMN IF EXISTS wall_clock_deadline;
ALTER TABLE subtasks DROP COLUMN IF EXISTS started_at;
-- +goose StatementEnd
