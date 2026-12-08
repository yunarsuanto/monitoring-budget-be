package lesson_repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/yunarsuanto/tulisanku/constants"
	"github.com/yunarsuanto/tulisanku/models"
	"github.com/yunarsuanto/tulisanku/objects"
)

type LessonRepositoryInterface interface {
	ListLesson(ctx context.Context, tx *sqlx.Tx, pagination *objects.Pagination, categoryLessonId string) ([]models.ListLesson, *constants.ErrorResponse)
	DetailLesson(ctx context.Context, tx *sqlx.Tx, id string) (models.DetailLesson, *constants.ErrorResponse)
	CreateLesson(ctx context.Context, tx *sqlx.Tx, data models.CreateLesson) (string, *constants.ErrorResponse)
	UpdateLesson(ctx context.Context, tx *sqlx.Tx, data models.UpdateLesson) *constants.ErrorResponse
	DeleteLesson(ctx context.Context, tx *sqlx.Tx, data models.DeleteLesson) *constants.ErrorResponse

	UpsertGroup(ctx context.Context, tx *sqlx.Tx, data models.UpsertGroup) *constants.ErrorResponse

	ListLessonGroup(ctx context.Context, tx *sqlx.Tx, pagination *objects.Pagination, lessonId string) ([]models.ListLessonGroup, *constants.ErrorResponse)
	ListLessonByCategoryIds(ctx context.Context, tx *sqlx.Tx, categoryLessonIds []string) ([]models.ListLesson, *constants.ErrorResponse)
}

func NewLessonRepository() LessonRepositoryInterface {
	return &repository{}
}
