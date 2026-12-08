package lesson_handler

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/yunarsuanto/tulisanku-be/constants"
	"github.com/yunarsuanto/tulisanku-be/infra/initiator/service"
	"github.com/yunarsuanto/tulisanku-be/objects"
	"github.com/yunarsuanto/tulisanku-be/utils"
)

type handler struct {
	*service.ServiceCtx
}

func (a handler) ListLessonGroupPublic(w http.ResponseWriter, r *http.Request) {
	var result listLessonGroupResponse
	permission := constants.PermissionLessonList

	ctx := r.Context()
	var in listLessonGroupRequest
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs := utils.DecodeUrlQueryParams(&in, r.URL.Query())
	if errs != nil {
		result = listLessonGroupResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	pagination := objects.NewPagination()
	pagination.MapFromRequest(in.PaginationRequest)
	data, errs := a.LessonService.ListLessonGroup(ctx, pagination, in.LessonId)
	if errs != nil {
		result = listLessonGroupResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	resultData := make([]*listLessonGroupResponseData, len(data))
	for i, v := range data {
		items := []lessonItemGroupResponse{}
		for _, v1 := range v.LessonItems {
			items = append(items, lessonItemGroupResponse{
				LessonGroupId: v1.LessonGroupId,
				LessonItemId:  v1.LessonItemId,
				Content:       v1.Content,
				Order:         v1.Order,
				Media:         v1.Media,
				IsDone:        v1.IsDone,
			})
		}
		resultData[i] = &listLessonGroupResponseData{
			Id:          v.Id,
			Group:       v.Group,
			Description: v.Description,
			LessonId:    v.LessonId,
			LessonTitle: v.LessonTitle,
			LessonItems: items,
		}
	}

	result = listLessonGroupResponse{
		Meta:       utils.SetSuccessMeta("List Lesson Group", permission),
		Pagination: pagination.MapToResponse(),
		Data:       resultData,
	}

	utils.JSONResponse(w, result.Meta.Status, &result)
}

func (a handler) ListLesson(w http.ResponseWriter, r *http.Request) {
	var result listLessonResponse
	permission := constants.PermissionLessonList

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = listLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	var in listLessonRequest
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs = utils.DecodeUrlQueryParams(&in, r.URL.Query())
	if errs != nil {
		result = listLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	pagination := objects.NewPagination()
	pagination.MapFromRequest(in.PaginationRequest)
	data, errs := a.LessonService.ListLesson(ctx, pagination, in.CategoryLessonId)
	if errs != nil {
		result = listLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	resultData := make([]*listLessonResponseData, len(data))
	for i, v := range data {
		resultData[i] = &listLessonResponseData{
			Id:                  v.Id,
			CategoryLessonId:    v.CategoryLessonId,
			Title:               v.Title,
			Description:         v.Description,
			Media:               v.Media,
			CategoryLessonTitle: v.CategoryLessonTitle,
			LessonType:          v.LessonType,
			Level:               v.Level,
		}
	}

	result = listLessonResponse{
		Meta:       utils.SetSuccessMeta("List Lesson", permission),
		Pagination: pagination.MapToResponse(),
		Data:       resultData,
	}

	utils.JSONResponse(w, result.Meta.Status, &result)
}

func (a handler) DetailLesson(w http.ResponseWriter, r *http.Request) {
	var result detailLessonResponse
	permission := constants.PermissionLessonDetail

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = detailLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	var in detailLessonRequest
	vars := mux.Vars(r)
	in.Id = vars["id"]
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs = utils.DecodeUrlQueryParams(&in, r.URL.Query())
	if errs != nil {
		result = detailLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	req := objects.DetailLessonRequest(in)
	data, errs := a.LessonService.DetailLesson(ctx, req)
	if errs != nil {
		result = detailLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	items := []lessonItemResponse{}
	for _, v1 := range data.Items {
		items = append(items, lessonItemResponse{
			Id:        v1.Id,
			LessonId:  v1.LessonId,
			Content:   v1.Content,
			Order:     v1.Order,
			Media:     v1.Media,
			Thumbnail: v1.Thumbnail,
			IsDone:    v1.IsDone,
		})
	}

	resultData := detailLessonResponseData{
		Id:               data.Id,
		Title:            data.Title,
		Description:      data.Description,
		CategoryLessonId: data.CategoryLessonId,
		LessonType:       data.LessonType,
		Media:            data.Media,
		Level:            data.Level,
		Items:            items,
	}
	result = detailLessonResponse{
		Meta: utils.SetSuccessMeta("Detail Lesson", permission),
		Data: resultData,
	}

	utils.JSONResponse(w, result.Meta.Status, &result)
}

func (a handler) CompletedLesson(w http.ResponseWriter, r *http.Request) {
	var result completedResponse
	permission := constants.PermissionLessonDetail

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = completedResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	var in detailLessonRequest
	vars := mux.Vars(r)
	in.Id = vars["id"]

	errs = utils.DecodeUrlQueryParams(&in, r.URL.Query())
	if errs != nil {
		result = completedResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	req := objects.DetailLessonRequest(in)
	errs = a.LessonService.CompletedLesson(ctx, req)
	if errs != nil {
		result = completedResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	result = completedResponse{
		Meta: utils.SetSuccessMeta("Completed Lesson", permission),
	}

	utils.JSONResponse(w, result.Meta.Status, &result)
}

func (a handler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	var result createLessonResponse
	permission := constants.PermissionLessonCreate

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = createLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}
	var in createLessonRequest
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs = utils.DecodeJson(&in, r.Body)
	if errs != nil {
		result = createLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	req := objects.CreateLessonRequest(in)
	errs = a.LessonService.CreateLesson(ctx, req)
	if errs != nil {
		result = createLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	result = createLessonResponse{
		Meta: utils.SetSuccessMeta("Create Lesson", permission),
	}
	utils.JSONResponse(w, result.Meta.Status, &result)
}
func (a handler) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	var result updateLessonResponse
	permission := constants.PermissionLessonUpdate

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = updateLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}
	var in updateLessonRequest
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs = utils.DecodeJson(&in, r.Body)
	if errs != nil {
		result = updateLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	req := objects.UpdateLessonRequest(in)
	errs = a.LessonService.UpdateLesson(ctx, req)
	if errs != nil {
		result = updateLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	result = updateLessonResponse{
		Meta: utils.SetSuccessMeta("Update Lesson", permission),
	}
	utils.JSONResponse(w, result.Meta.Status, &result)
}
func (a handler) DeleteLesson(w http.ResponseWriter, r *http.Request) {
	var result deleteLessonResponse
	permission := constants.PermissionLessonDelete

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = deleteLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}
	var in deleteLessonRequest
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs = utils.DecodeJson(&in, r.Body)
	if errs != nil {
		result = deleteLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	req := objects.DeleteLessonRequest(in)
	errs = a.LessonService.DeleteLesson(ctx, req)
	if errs != nil {
		result = deleteLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	result = deleteLessonResponse{
		Meta: utils.SetSuccessMeta("Delete Lesson", permission),
	}
	utils.JSONResponse(w, result.Meta.Status, &result)
}

func (a handler) CopyLessonItem(w http.ResponseWriter, r *http.Request) {
	var result copyLessonResponse
	permission := constants.PermissionLessonUpdate

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = copyLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}
	var in copyLessonRequest
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs = utils.DecodeJson(&in, r.Body)
	if errs != nil {
		result = copyLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	req := objects.CopyLessonRequest(in)
	errs = a.LessonService.CopyLessonItem(ctx, req)
	if errs != nil {
		result = copyLessonResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	result = copyLessonResponse{
		Meta: utils.SetSuccessMeta("Copy Lesson", permission),
	}
	utils.JSONResponse(w, result.Meta.Status, &result)
}
func (a handler) UpsertGroup(w http.ResponseWriter, r *http.Request) {
	var result upsertGroupResponse
	permission := constants.PermissionLessonUpdate

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = upsertGroupResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}
	var in upsertGroupRequest
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs = utils.DecodeJson(&in, r.Body)
	if errs != nil {
		result = upsertGroupResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	req := objects.UpsertGroupRequest(in)
	errs = a.LessonService.UpsertGroup(ctx, req)
	if errs != nil {
		result = upsertGroupResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	result = upsertGroupResponse{
		Meta: utils.SetSuccessMeta("Upsert Group", permission),
	}
	utils.JSONResponse(w, result.Meta.Status, &result)
}
func (a handler) ListLessonGroup(w http.ResponseWriter, r *http.Request) {
	var result listLessonGroupResponse
	permission := constants.PermissionLessonList

	ctx := r.Context()
	errs := a.checkPermission(ctx, permission)
	if errs != nil {
		result = listLessonGroupResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	var in listLessonGroupRequest
	// defer func() {
	// 	a.ActivityLogService.Create(ctx, objects.CreateActivityLog{
	// 		Request:      r,
	// 		Body:         utils.MaskBody(&in),
	// 		ResponseMeta: result.Meta,
	// 	})
	// }()

	errs = utils.DecodeUrlQueryParams(&in, r.URL.Query())
	if errs != nil {
		result = listLessonGroupResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	pagination := objects.NewPagination()
	pagination.MapFromRequest(in.PaginationRequest)
	data, errs := a.LessonService.ListLessonGroup(ctx, pagination, in.LessonId)
	if errs != nil {
		result = listLessonGroupResponse{Meta: utils.SetErrorMeta(errs, permission)}
		utils.JSONResponse(w, errs.HttpCode, &result)
		return
	}

	resultData := make([]*listLessonGroupResponseData, len(data))
	for i, v := range data {
		items := []lessonItemGroupResponse{}
		for _, v1 := range v.LessonItems {
			items = append(items, lessonItemGroupResponse{
				LessonGroupId: v1.LessonGroupId,
				LessonItemId:  v1.LessonItemId,
				Content:       v1.Content,
				Order:         v1.Order,
				Media:         v1.Media,
				IsDone:        v1.IsDone,
			})
		}
		resultData[i] = &listLessonGroupResponseData{
			Id:          v.Id,
			Group:       v.Group,
			Description: v.Description,
			LessonId:    v.LessonId,
			LessonTitle: v.LessonTitle,
			LessonItems: items,
		}
	}

	result = listLessonGroupResponse{
		Meta:       utils.SetSuccessMeta("List Lesson Group", permission),
		Pagination: pagination.MapToResponse(),
		Data:       resultData,
	}

	utils.JSONResponse(w, result.Meta.Status, &result)
}
