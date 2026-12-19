-- +goose Up
-- +goose StatementBegin
ALTER TABLE containers ADD COLUMN IF NOT EXISTS host_ports INTEGER[] NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE containers DROP COLUMN IF EXISTS host_ports;
-- +goose StatementEnd
