package category_lesson_repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/yunarsuanto/tulisanku/constants"
	"github.com/yunarsuanto/tulisanku/models"
	"github.com/yunarsuanto/tulisanku/objects"
)

type CategoryLessonRepositoryInterface interface {
	ListCategoryLesson(ctx context.Context, tx *sqlx.Tx, pagination *objects.Pagination, categoryLessonType string) ([]models.ListCategoryLesson, *constants.ErrorResponse)
	DetailCategoryLesson(ctx context.Context, tx *sqlx.Tx, id string) (models.DetailCategoryLesson, *constants.ErrorResponse)
	CreateCategoryLesson(ctx context.Context, tx *sqlx.Tx, data models.CreateCategoryLesson) *constants.ErrorResponse
	UpdateCategoryLesson(ctx context.Context, tx *sqlx.Tx, data models.UpdateCategoryLesson) *constants.ErrorResponse
	DeleteCategoryLesson(ctx context.Context, tx *sqlx.Tx, data models.DeleteCategoryLesson) *constants.ErrorResponse

	CategoryLessonPublic(ctx context.Context, tx *sqlx.Tx) ([]models.ListCategoryLesson, *constants.ErrorResponse)
}

func NewCategoryLessonRepository() CategoryLessonRepositoryInterface {
	return &repository{}
}
