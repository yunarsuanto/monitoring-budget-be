package lesson_service

import (
	"context"
	"fmt"
	"time"

	"github.com/yunarsuanto/tulisanku/constants"
	"github.com/yunarsuanto/tulisanku/infra/initiator/infra"
	"github.com/yunarsuanto/tulisanku/infra/initiator/repository"
	"github.com/yunarsuanto/tulisanku/models"
	"github.com/yunarsuanto/tulisanku/objects"
	"github.com/yunarsuanto/tulisanku/utils"
)

type service struct {
	*repository.RepoCtx
	*infra.InfraCtx
}

func (a service) ListLesson(ctx context.Context, pagination *objects.Pagination, categoryLessonId string) ([]objects.ListLessonResponse, *constants.ErrorResponse) {
	var result []objects.ListLessonResponse

	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return result, utils.ErrorInternalServer(err.Error())
	}

	resultData, errs := a.LessonRepo.ListLesson(ctx, tx, pagination, categoryLessonId)
	if errs != nil {
		_ = tx.Rollback()
		return result, errs
	}

	for _, v := range resultData {
		result = append(result, objects.ListLessonResponse(v))
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return result, utils.ErrorInternalServer(err.Error())
	}

	return result, nil
}

func (a service) DetailLesson(ctx context.Context, req objects.DetailLessonRequest) (objects.DetailLessonResponse, *constants.ErrorResponse) {
	var result objects.DetailLessonResponse

	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return result, utils.ErrorInternalServer(err.Error())
	}

	claims, ok := ctx.Value(constants.ClaimsContextKey).(*objects.JWTClaims)
	if !ok || claims == nil {
		return result, utils.ErrorInternalServer(constants.ErrDataNotFound)
	}

	userId := claims.Id

	resultData, errs := a.LessonRepo.DetailLesson(ctx, tx, req.Id)
	if errs != nil {
		_ = tx.Rollback()
		return result, errs
	}

	resultDataItem, errs := a.LessonItemRepo.ListLessonItem(ctx, tx, objects.NewPagination().AllData(), resultData.Id)
	if errs != nil {
		_ = tx.Rollback()
		return result, errs
	}

	items := []objects.ListLessonItemResponse{}
	for _, v1 := range resultDataItem {
		items = append(items, objects.ListLessonItemResponse(v1))
	}
	result = objects.DetailLessonResponse{
		Id:               resultData.Id,
		Title:            resultData.Title,
		Description:      resultData.Description,
		CategoryLessonId: resultData.CategoryLessonId,
		LessonType:       resultData.LessonType,
		Media:            resultData.Media,
		Level:            resultData.Level,
		Items:            items,
	}

	userProgress, _ := a.UserProgressRepo.GetUserProgress(ctx, tx, models.GetUserProgress{
		UserId:   userId,
		LessonId: req.Id,
	})

	if userProgress.Id == "" {
		errs = a.UserProgressRepo.StartUserProgress(ctx, tx, models.GetUserProgress{
			UserId:       userId,
			LessonId:     req.Id,
			Score:        10,
			AttemptCount: 1,
			IsCompleted:  false,
			CompletedAt:  time.Now(),
		})
		if errs != nil {
			_ = tx.Rollback()
			return result, errs
		}
	} else {
		errs = a.UserProgressRepo.StartUserProgress(ctx, tx, models.GetUserProgress{
			UserId:       userId,
			LessonId:     req.Id,
			Score:        userProgress.Score,
			AttemptCount: userProgress.AttemptCount + 1,
			IsCompleted:  userProgress.IsCompleted,
			CompletedAt:  userProgress.CompletedAt,
		})
		if errs != nil {
			_ = tx.Rollback()
			return result, errs
		}
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return result, utils.ErrorInternalServer(err.Error())
	}

	return result, nil
}

func (a service) CompletedLesson(ctx context.Context, req objects.DetailLessonRequest) *constants.ErrorResponse {
	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return utils.ErrorInternalServer(err.Error())
	}

	claims, ok := ctx.Value(constants.ClaimsContextKey).(*objects.JWTClaims)
	if !ok || claims == nil {
		return utils.ErrorInternalServer(constants.ErrDataNotFound)
	}

	userId := claims.Id

	userProgress, _ := a.UserProgressRepo.GetUserProgress(ctx, tx, models.GetUserProgress{
		UserId:   userId,
		LessonId: req.Id,
	})

	score := userProgress.Score
	completedAt := userProgress.CompletedAt
	if userProgress.AttemptCount <= 1 {
		score = userProgress.Score + 10
		completedAt = time.Now()
	}
	errs := a.UserProgressRepo.StartUserProgress(ctx, tx, models.GetUserProgress{
		UserId:       userId,
		LessonId:     req.Id,
		Score:        score,
		AttemptCount: userProgress.AttemptCount,
		IsCompleted:  true,
		CompletedAt:  completedAt,
	})
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return utils.ErrorInternalServer(err.Error())
	}

	return nil
}

func (a service) CreateLesson(ctx context.Context, req objects.CreateLessonRequest) *constants.ErrorResponse {
	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return utils.ErrorInternalServer(err.Error())
	}

	createData := models.CreateLesson{
		Title:            req.Title,
		Description:      req.Description,
		CategoryLessonId: req.CategoryLessonId,
		LessonType:       req.LessonType,
		Media:            req.Media,
		Level:            req.Level,
	}

	_, errs := a.LessonRepo.CreateLesson(ctx, tx, createData)
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return utils.ErrorInternalServer(err.Error())
	}

	return nil
}
func (a service) UpdateLesson(ctx context.Context, req objects.UpdateLessonRequest) *constants.ErrorResponse {
	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return utils.ErrorInternalServer(err.Error())
	}

	updateData := models.UpdateLesson{
		Id:               req.Id,
		Title:            req.Title,
		Description:      req.Description,
		CategoryLessonId: req.CategoryLessonId,
		LessonType:       req.LessonType,
		Media:            req.Media,
		Level:            req.Level,
	}

	errs := a.LessonRepo.UpdateLesson(ctx, tx, updateData)
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return utils.ErrorInternalServer(err.Error())
	}

	return nil
}
func (a service) DeleteLesson(ctx context.Context, req objects.DeleteLessonRequest) *constants.ErrorResponse {
	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return utils.ErrorInternalServer(err.Error())
	}

	deleteData := models.DeleteLesson{
		Id: req.Id,
	}

	errs := a.LessonRepo.DeleteLesson(ctx, tx, deleteData)
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return utils.ErrorInternalServer(err.Error())
	}

	return nil
}

func (a service) CopyLessonItem(ctx context.Context, req objects.CopyLessonRequest) *constants.ErrorResponse {
	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return utils.ErrorInternalServer(err.Error())
	}

	var lessonId string
	var dataItem []models.ListLessonItem

	detail, errs := a.LessonRepo.DetailLesson(ctx, tx, req.LessonId)
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	lessonId, errs = a.LessonRepo.CreateLesson(ctx, tx, models.CreateLesson{
		Title:            detail.Title + fmt.Sprintf(" Level %d", req.Level),
		Description:      detail.Description,
		CategoryLessonId: detail.CategoryLessonId,
		LessonType:       detail.LessonType,
		Media:            detail.Media,
		Level:            req.Level,
	})
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	dataItem, errs = a.LessonItemRepo.ListLessonItem(ctx, tx, &objects.Pagination{
		Page:  1,
		Limit: 1000,
	}, req.LessonId)
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	if len(dataItem) == 0 {
		_ = tx.Rollback()
		return errs
	}

	dataInsert := []models.BulkCreateLessonItem{}

	for _, v := range dataItem {
		dataInsert = append(dataInsert, models.BulkCreateLessonItem{
			LessonId:  lessonId,
			Content:   v.Content,
			Order:     v.Order,
			Media:     v.Media,
			Thumbnail: v.Thumbnail,
			IsDone:    v.IsDone,
		})
	}

	errs = a.LessonItemRepo.BulkCreateLessonItem(ctx, tx, dataInsert)
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return utils.ErrorInternalServer(err.Error())
	}

	return nil
}
func (a service) UpsertGroup(ctx context.Context, req objects.UpsertGroupRequest) *constants.ErrorResponse {
	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return utils.ErrorInternalServer(err.Error())
	}

	updateData := models.UpsertGroup{
		LessonId:    req.LessonId,
		Group:       req.Group,
		Description: req.Description,
	}

	errs := a.LessonRepo.UpsertGroup(ctx, tx, updateData)
	if errs != nil {
		_ = tx.Rollback()
		return errs
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return utils.ErrorInternalServer(err.Error())
	}

	return nil
}

func (a service) ListLessonGroup(ctx context.Context, pagination *objects.Pagination, lessonId string) ([]objects.ListLessonGroupResponse, *constants.ErrorResponse) {
	var result []objects.ListLessonGroupResponse

	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return result, utils.ErrorInternalServer(err.Error())
	}

	resultData, errs := a.LessonRepo.ListLessonGroup(ctx, tx, pagination, lessonId)
	if errs != nil {
		_ = tx.Rollback()
		return result, errs
	}

	var lessonItemGroupIds []string

	if len(resultData) > 0 {
		for _, v := range resultData {
			lessonItemGroupIds = append(lessonItemGroupIds, v.Id)
		}
		resultDataItemGroup, errs := a.LessonItemRepo.ListLessonItemGroupByLessonItemGroupId(ctx, tx, pagination, lessonItemGroupIds)
		if errs != nil {
			_ = tx.Rollback()
			return result, errs
		}

		for _, v := range resultData {
			items := []objects.LessonItemGroupResponse{}
			for _, v1 := range resultDataItemGroup {
				if v1.LessonGroupId == v.Id {
					items = append(items, objects.LessonItemGroupResponse{
						LessonGroupId: v1.LessonGroupId,
						LessonItemId:  v1.LessonItemId,
						Content:       v1.Content,
						Order:         v1.Order,
						Media:         v1.Media,
						Thumbnail:     v1.Thumbnail,
						IsDone:        v1.IsDone,
					})
				}
			}

			result = append(result, objects.ListLessonGroupResponse{
				Id:          v.Id,
				Group:       v.Group,
				Description: v.Description,
				LessonId:    v.LessonId,
				LessonTitle: v.LessonTitle,
				LessonItems: items,
			})
		}
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return result, utils.ErrorInternalServer(err.Error())
	}

	return result, nil
}

func (a service) ListLessonByCategoryIds(ctx context.Context, categoryLessonIds []string) ([]objects.ListLessonResponse, *constants.ErrorResponse) {
	var result []objects.ListLessonResponse

	tx, err := a.Db.Begin(ctx)
	if err != nil {
		return result, utils.ErrorInternalServer(err.Error())
	}

	resultData, errs := a.LessonRepo.ListLessonByCategoryIds(ctx, tx, categoryLessonIds)
	if errs != nil {
		_ = tx.Rollback()
		return result, errs
	}

	for _, v := range resultData {
		result = append(result, objects.ListLessonResponse(v))
	}

	err = tx.Commit()
	if err != nil {
		_ = tx.Rollback()
		return result, utils.ErrorInternalServer(err.Error())
	}

	return result, nil
}
