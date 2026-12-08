package lesson_item_repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/yunarsuanto/tulisanku/constants"
	"github.com/yunarsuanto/tulisanku/models"
	"github.com/yunarsuanto/tulisanku/objects"
)

type LessonItemRepositoryInterface interface {
	ListLessonItem(ctx context.Context, tx *sqlx.Tx, pagination *objects.Pagination, lessonId string) ([]models.ListLessonItem, *constants.ErrorResponse)
	ListLessonItemByLessonIds(ctx context.Context, tx *sqlx.Tx, lessonIds []string) ([]models.ListLessonItem, *constants.ErrorResponse)
	DetailLessonItem(ctx context.Context, tx *sqlx.Tx, id string) (models.DetailLessonItem, *constants.ErrorResponse)
	CreateLessonItem(ctx context.Context, tx *sqlx.Tx, data models.CreateLessonItem) *constants.ErrorResponse
	UpdateLessonItem(ctx context.Context, tx *sqlx.Tx, data models.UpdateLessonItem) *constants.ErrorResponse
	DeleteLessonItem(ctx context.Context, tx *sqlx.Tx, data models.DeleteLessonItem) *constants.ErrorResponse

	BulkCreateLessonItem(ctx context.Context, tx *sqlx.Tx, data []models.BulkCreateLessonItem) *constants.ErrorResponse
	UpsertAssignGroup(ctx context.Context, tx *sqlx.Tx, data models.UpsertAssignGroup) *constants.ErrorResponse

	ListLessonItemGroupByLessonItemGroupId(ctx context.Context, tx *sqlx.Tx, pagination *objects.Pagination, lessonItemGroupIds []string) ([]models.ListLessonItemGroup, *constants.ErrorResponse)
}

func NewLessonItemRepository() LessonItemRepositoryInterface {
	return &repository{}
}
