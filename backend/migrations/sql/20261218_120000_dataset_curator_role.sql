-- +goose NO TRANSACTION
-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_enum
    WHERE enumtypid = 'MSGCHAIN_TYPE'::regtype AND enumlabel = 'dataset_curator'
  ) THEN
    ALTER TYPE MSGCHAIN_TYPE ADD VALUE 'dataset_curator';
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Dropping an enum label would require rebuilding MSGCHAIN_TYPE and could orphan recorded chains.
SELECT 1;
-- +goose StatementEnd
