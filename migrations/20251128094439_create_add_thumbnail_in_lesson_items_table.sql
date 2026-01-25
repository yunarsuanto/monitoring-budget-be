-- +goose Up
-- +goose StatementBegin
ALTER TABLE lesson_items
ADD COLUMN thumbnail VARCHAR(255) NOT NULL DEFAULT '';

ALTER TABLE deleted_lesson_items
ADD COLUMN thumbnail VARCHAR(255) NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE lesson_items
DROP COLUMN IF EXISTS thumbnail;

ALTER TABLE deleted_lesson_items
DROP COLUMN IF EXISTS thumbnail;
-- +goose StatementEnd
