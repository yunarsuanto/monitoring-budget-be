-- +goose Up
-- +goose StatementBegin

ALTER TABLE "user_progress"
ADD COLUMN "is_completed" boolean NOT NULL DEFAULT false;

ALTER TABLE "deleted_user_progress"
ADD COLUMN "is_completed" boolean NOT NULL DEFAULT false;

ALTER TABLE "user_progress"
ADD CONSTRAINT "uniq_user_progress_user_lesson"
UNIQUE ("user_id", "lesson_id");

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

ALTER TABLE "user_progress"
DROP CONSTRAINT "uniq_user_progress_user_lesson";

ALTER TABLE "user_progress"
DROP COLUMN "is_completed";

ALTER TABLE "deleted_user_progress"
DROP COLUMN "is_completed";

-- +goose StatementEnd
