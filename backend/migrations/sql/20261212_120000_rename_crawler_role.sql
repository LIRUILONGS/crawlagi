-- +goose Up
-- +goose StatementBegin
ALTER TYPE MSGCHAIN_TYPE RENAME VALUE 'pentester' TO 'crawler';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TYPE MSGCHAIN_TYPE RENAME VALUE 'crawler' TO 'pentester';
-- +goose StatementEnd
