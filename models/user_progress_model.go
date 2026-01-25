package models

import "time"

const UserProgressDataName = "user_progress"

type GetUserProgress struct {
	Id           string    `db:"id"`
	UserId       string    `db:"user_id"`
	LessonId     string    `db:"lesson_id"`
	AttemptCount uint32    `db:"attempt_count"`
	Score        float32   `db:"score"`
	IsCompleted  bool      `db:"is_completed"`
	CompletedAt  time.Time `db:"completed_at"`
	CreatedAt    time.Time `db:"created_at"`
}

func (GetUserProgress) ColumnQuery() string {
	return `
		u.id,
		u.user_id,
		u.lesson_id,
		u.attempt_count,
		u.score,
		u.completed_at,
		u.created_at
	`
}

func (GetUserProgress) TableQuery() string {
	return `FROM user_progress u`
}

func (GetUserProgress) InsertQuery() string {
	return `
		INSERT INTO user_progress (user_id, lesson_id, attempt_count, score, is_completed, completed_at)
		VALUES (:user_id, :lesson_id, :attempt_count, :score, :is_completed, :completed_at)
		ON CONFLICT (user_id, lesson_id)
		DO UPDATE SET
			attempt_count = EXCLUDED.attempt_count,
			score = EXCLUDED.score,
			is_completed = EXCLUDED.is_completed,
			updated_at = CURRENT_TIMESTAMP,
			completed_at = EXCLUDED.completed_at;
	`
}
