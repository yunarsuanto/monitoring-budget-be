package lesson_service

import (
	"context"

	"github.com/yunarsuanto/tulisanku/constants"
	"github.com/yunarsuanto/tulisanku/infra/initiator/infra"
	"github.com/yunarsuanto/tulisanku/infra/initiator/repository"
	"github.com/yunarsuanto/tulisanku/objects"
)

type LessonServiceInterface interface {
	ListLesson(ctx context.Context, pagination *objects.Pagination, categoryLessonId string) ([]objects.ListLessonResponse, *constants.ErrorResponse)
	DetailLesson(ctx context.Context, req objects.DetailLessonRequest) (objects.DetailLessonResponse, *constants.ErrorResponse)
	CompletedLesson(ctx context.Context, req objects.DetailLessonRequest) *constants.ErrorResponse
	CreateLesson(ctx context.Context, req objects.CreateLessonRequest) *constants.ErrorResponse
	UpdateLesson(ctx context.Context, req objects.UpdateLessonRequest) *constants.ErrorResponse
	DeleteLesson(ctx context.Context, req objects.DeleteLessonRequest) *constants.ErrorResponse
	CopyLessonItem(ctx context.Context, req objects.CopyLessonRequest) *constants.ErrorResponse
	UpsertGroup(ctx context.Context, req objects.UpsertGroupRequest) *constants.ErrorResponse

	ListLessonGroup(ctx context.Context, pagination *objects.Pagination, lessonId string) ([]objects.ListLessonGroupResponse, *constants.ErrorResponse)
	ListLessonByCategoryIds(ctx context.Context, categoryLessonIds []string) ([]objects.ListLessonResponse, *constants.ErrorResponse)
}

func NewLessonService(repoCtx *repository.RepoCtx, infraCtx *infra.InfraCtx) LessonServiceInterface {
	return &service{
		repoCtx,
		infraCtx,
	}
}
