package models

const LessonItemDatacontent = "lesson_item"

type ListLessonItem struct {
	Id        string  `db:"id"`
	LessonId  string  `db:"lesson_id"`
	Content   string  `db:"content"`
	Order     uint32  `db:"order"`
	Media     string  `db:"media"`
	Thumbnail string  `db:"thumbnail"`
	IsDone    bool    `db:"is_done"`
	CreatedAt string  `db:"created_at"`
	UpdatedAt *string `db:"updated_at"`
}

func (ListLessonItem) ColumnQuery() string {
	return `
		u.id,
		u.lesson_id,
		u.content,
		u.order,
		u.media,
		u.thumbnail,
		u.is_done,
		u.created_at,
		u.updated_at
	`
}

func (ListLessonItem) TableQuery() string {
	return `
		FROM lesson_items u
	`
}

type DetailLessonItem struct {
	Id        string `db:"id"`
	LessonId  string `db:"lesson_id"`
	Content   string `db:"content"`
	Order     uint32 `db:"order"`
	Media     string `db:"media"`
	Thumbnail string `db:"thumbnail"`
	IsDone    bool   `db:"is_done"`
}

func (DetailLessonItem) ColumnQuery() string {
	return `
		u.id,
		u.lesson_id,
		u.content,
		u.order,
		u.media,
		u.thumbnail,
		u.is_done
	`
}

func (DetailLessonItem) TableQuery() string {
	return `
		FROM lesson_items u
	`
}

func (DetailLessonItem) FilterQuery() string {
	return `
		WHERE u.id = $1
	`
}

type CreateLessonItem struct {
	LessonId  string `db:"lesson_id"`
	Content   string `db:"content"`
	Order     uint32 `db:"order"`
	Media     string `db:"media"`
	Thumbnail string `db:"thumbnail"`
	IsDone    bool   `db:"is_done"`
}

func (CreateLessonItem) InsertQuery() string {
	return `
		INSERT INTO
		lesson_items (
			lesson_id,
			content,
			media,
			thumbnail,
			is_done,
			"order"
		) VALUES (
		 	:lesson_id,
			:content,
			:media,
			:thumbnail,
			:is_done,
			:order
		)
	`
}

type UpdateLessonItem struct {
	Id        string `db:"id"`
	LessonId  string `db:"lesson_id"`
	Content   string `db:"content"`
	Order     uint32 `db:"order"`
	Media     string `db:"media"`
	Thumbnail string `db:"thumbnail"`
	IsDone    bool   `db:"is_done"`
}

func (UpdateLessonItem) InsertQuery() string {
	return `
		UPDATE lesson_items SET
			lesson_id = :lesson_id,
			content = :content,
			media = :media,
			thumbnail = :thumbnail,
			is_done = :is_done,
			"order" = :order
		WHERE id = :id
	`
}

type DeleteLessonItem struct {
	Id string `db:"id"`
}

func (DeleteLessonItem) InsertQuery() string {
	return `
		DELETE FROM lesson_items WHERE id = :id
	`
}

type CopyLessonItem struct {
	Id        string `db:"id"`
	Level     uint32 `db:"level"`
	LevelFrom uint32 `db:"level_from"`
}

func (CopyLessonItem) InsertQuery() string {
	return `
		INSERT INTO lesson_items (lesson_id, content, order, media, is_done)
		SELECT lesson_id, content, order, media, is_done
		FROM lesson_items
		JOIN lessons ON lessons.id = lesson_items.lesson_id
		WHERE lessons.level = :level_from;
	`
}

type BulkCreateLessonItem struct {
	LessonId  string `db:"lesson_id"`
	Content   string `db:"content"`
	Order     uint32 `db:"order"`
	Media     string `db:"media"`
	Thumbnail string `db:"thumbnail"`
	IsDone    bool   `db:"is_done"`
}

func (BulkCreateLessonItem) InsertQuery() string {
	return `
		INSERT INTO
		lesson_items (
			lesson_id,
			content,
			media,
			thumbnail,
			is_done,
			"order"
		) VALUES (
		 	:lesson_id,
			:content,
			:media,
			:thumbnail,
			:is_done,
			:order
		)
	`
}

type UpsertAssignGroup struct {
	LessonItemId  string `db:"lesson_item_id"`
	LessonGroupId string `db:"lesson_group_id"`
}

func (UpsertAssignGroup) InsertQuery() string {
	return `
		INSERT INTO lesson_item_groups (lesson_item_id, lesson_group_id)
		VALUES (:lesson_item_id, :lesson_group_id)
		ON CONFLICT (lesson_item_id)
		DO UPDATE SET lesson_group_id = EXCLUDED.lesson_group_id;
	`
}

type ListLessonItemGroup struct {
	LessonGroupId string `db:"lesson_group_id"`
	LessonItemId  string `db:"lesson_item_id"`
	Content       string `db:"content"`
	Order         uint32 `db:"order"`
	Media         string `db:"media"`
	Thumbnail     string `db:"thumbnail"`
	IsDone        bool   `db:"is_done"`
}

func (ListLessonItemGroup) ColumnQuery() string {
	return `
		u.lesson_group_id,
		li.id AS lesson_item_id,
		li.content,
		li.order,
		li.media,
		li.thumbnail,
		li.is_done
	`
}

func (ListLessonItemGroup) TableQuery() string {
	return `			
		FROM lesson_item_groups u
		JOIN lesson_items li ON li.id = u.lesson_item_id
	`
}
