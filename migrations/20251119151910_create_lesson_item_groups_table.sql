-- +goose Up
-- +goose StatementBegin

CREATE TABLE "lesson_groups"
(
  "id" uuid NOT NULL PRIMARY KEY DEFAULT uuid_generate_v4(),
  "lesson_id" uuid NULL REFERENCES "lessons" ("id") ON DELETE RESTRICT ON UPDATE CASCADE,
  "group" integer NOT NULL DEFAULT 1,
  "description" character varying(100) NOT NULL,
  "created_by" uuid NULL REFERENCES "users" ("id") ON DELETE RESTRICT ON UPDATE CASCADE,
  "updated_by" uuid NULL REFERENCES "users" ("id") ON DELETE RESTRICT ON UPDATE CASCADE,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp NULL,
  UNIQUE ("lesson_id", "group")
);
CREATE TRIGGER "updated_at_lesson_groups" BEFORE UPDATE ON "lesson_groups" FOR EACH ROW EXECUTE PROCEDURE trigger_set_timestamp();

CREATE TABLE "deleted_lesson_groups" AS TABLE "lesson_groups" WITH NO DATA;
CREATE TRIGGER "soft_delete_lesson_groups" BEFORE DELETE ON "lesson_groups" FOR EACH ROW EXECUTE PROCEDURE trigger_soft_delete();

CREATE TABLE "lesson_item_groups"
(
  "id" uuid NOT NULL PRIMARY KEY DEFAULT uuid_generate_v4(),
  "lesson_item_id" uuid NULL REFERENCES "lesson_items" ("id") ON DELETE RESTRICT ON UPDATE CASCADE,
  "lesson_group_id" uuid NULL REFERENCES "lesson_groups" ("id") ON DELETE RESTRICT ON UPDATE CASCADE,
  "created_by" uuid NULL REFERENCES "users" ("id") ON DELETE RESTRICT ON UPDATE CASCADE,
  "updated_by" uuid NULL REFERENCES "users" ("id") ON DELETE RESTRICT ON UPDATE CASCADE,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp NULL,
  UNIQUE ("lesson_item_id")
);
CREATE TRIGGER "updated_at_lesson_item_groups" BEFORE UPDATE ON "lesson_item_groups" FOR EACH ROW EXECUTE PROCEDURE trigger_set_timestamp();

CREATE TABLE "deleted_lesson_item_groups" AS TABLE "lesson_item_groups" WITH NO DATA;
CREATE TRIGGER "soft_delete_lesson_item_groups" BEFORE DELETE ON "lesson_item_groups" FOR EACH ROW EXECUTE PROCEDURE trigger_soft_delete();

ALTER TABLE lesson_items DROP COLUMN IF EXISTS "group";

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

---------------------------------------------

DROP TABLE "deleted_lesson_item_groups";
DROP TABLE "lesson_item_groups";

ALTER TABLE lesson_items ADD COLUMN "group" smallint NOT NULL DEFAULT 1;

DROP TABLE "deleted_lesson_groups";
DROP TABLE "lesson_groups";

-- +goose StatementEnd
