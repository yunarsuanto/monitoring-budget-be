-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_enum e
    JOIN pg_type t ON t.oid = e.enumtypid
    WHERE t.typname = 'category_lessons_type'
      AND e.enumlabel = 'art'
  ) THEN
    ALTER TYPE category_lessons_type ADD VALUE 'art';
  END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- +goose StatementEnd
