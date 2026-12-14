-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_enum
    WHERE enumtypid = 'MSGCHAIN_TYPE'::regtype AND enumlabel = 'pentester'
  ) AND NOT EXISTS (
    SELECT 1 FROM pg_enum
    WHERE enumtypid = 'MSGCHAIN_TYPE'::regtype AND enumlabel = 'crawler'
  ) THEN
    ALTER TYPE MSGCHAIN_TYPE RENAME VALUE 'pentester' TO 'crawler';
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM pg_enum
    WHERE enumtypid = 'MSGCHAIN_TYPE'::regtype AND enumlabel = 'crawler'
  ) AND NOT EXISTS (
    SELECT 1 FROM pg_enum
    WHERE enumtypid = 'MSGCHAIN_TYPE'::regtype AND enumlabel = 'pentester'
  ) THEN
    ALTER TYPE MSGCHAIN_TYPE RENAME VALUE 'crawler' TO 'pentester';
  END IF;
END
$$;
-- +goose StatementEnd
