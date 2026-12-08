package lesson_handler

import (
	"github.com/yunarsuanto/tulisanku-be/constants"
	common_input_handler "github.com/yunarsuanto/tulisanku-be/handler"
	"github.com/yunarsuanto/tulisanku-be/objects"
	"github.com/yunarsuanto/tulisanku-be/utils"
	"golang.org/x/net/context"
)

type listLessonRequest struct {
	common_input_handler.PaginationRequest
	CategoryLessonId string `schema:"category_lesson_id" validate:"omitempty,uuid"`
}

type listLessonResponse struct {
	Meta       common_input_handler.Meta        `json:"meta"`
	Pagination *common_input_handler.Pagination `json:"pagination"`
	Data       []*listLessonResponseData        `json:"data"`
}

type listLessonResponseData struct {
	Id                  string `json:"id"`
	Title               string `json:"title"`
	Description         string `json:"description"`
	CategoryLessonId    string `json:"category_lesson_id"`
	LessonType          string `json:"lesson_type"`
	Media               string `json:"media"`
	CategoryLessonTitle string `json:"category_lesson_title"`
	Level               uint32 `json:"level"`
}

type detailLessonRequest struct {
	Id string `json:"id"`
}

type detailLessonResponse struct {
	Meta common_input_handler.Meta `json:"meta"`
	Data detailLessonResponseData  `json:"data"`
}

type detailLessonResponseData struct {
	Id               string               `json:"id"`
	Title            string               `json:"title"`
	Description      string               `json:"description"`
	CategoryLessonId string               `json:"category_lesson_id"`
	LessonType       string               `json:"lesson_type"`
	Media            string               `json:"media"`
	Level            uint32               `json:"level"`
	Items            []lessonItemResponse `json:"items"`
}

type lessonItemResponse struct {
	Id        string `json:"id"`
	LessonId  string `json:"lesson_id"`
	Content   string `json:"content"`
	Order     uint32 `json:"order"`
	Media     string `json:"media"`
	Thumbnail string `json:"thumbnail"`
	IsDone    bool   `json:"is_done"`
}

type completedResponse struct {
	Meta common_input_handler.Meta `json:"meta"`
	Data *completedResponseData    `json:"data"`
}

type completedResponseData struct {
}

type createLessonRequest struct {
	Title            string `json:"title" schema:"title" validate:"required"`
	Description      string `json:"description" schema:"description" validate:"required"`
	CategoryLessonId string `json:"category_lesson_id" schema:"category_lesson_id" validate:"required"`
	LessonType       string `json:"lesson_type" schema:"lesson_type" validate:"required"`
	Media            string `json:"media" schema:"media" validate:"required"`
	Level            uint32 `json:"level" schema:"level" validate:"required"`
}

type createLessonResponse struct {
	Meta common_input_handler.Meta `json:"meta"`
	Data *createLessonResponseData `json:"data"`
}

type createLessonResponseData struct {
}

type updateLessonRequest struct {
	Id               string `json:"id" schema:"id" validate:"required,uuid"`
	Title            string `json:"title" schema:"title" validate:"required"`
	Description      string `json:"description" schema:"description" validate:"required"`
	CategoryLessonId string `json:"category_lesson_id" schema:"category_lesson_id" validate:"required"`
	LessonType       string `json:"lesson_type" schema:"lesson_type" validate:"required"`
	Media            string `json:"media" schema:"media" validate:"required"`
	Level            uint32 `json:"level" schema:"level" validate:"required"`
}

type updateLessonResponse struct {
	Meta common_input_handler.Meta `json:"meta"`
	Data *updateLessonResponseData `json:"data"`
}

type updateLessonResponseData struct {
}

type upsertGroupRequest struct {
	LessonId    string `json:"lesson_id" schema:"lesson_id" validate:"required"`
	Group       uint32 `json:"group" schema:"group" validate:"required"`
	Description string `json:"description" schema:"description" validate:"required"`
}

type upsertGroupResponse struct {
	Meta common_input_handler.Meta `json:"meta"`
	Data *upsertGroupResponseData  `json:"data"`
}

type upsertGroupResponseData struct {
}

type deleteLessonRequest struct {
	Id string `json:"id" schema:"id" validate:"required,uuid"`
}

type deleteLessonResponse struct {
	Meta common_input_handler.Meta `json:"meta"`
	Data *deleteLessonResponseData `json:"data"`
}

type deleteLessonResponseData struct {
}

type copyLessonRequest struct {
	LessonId  string `json:"lesson_id" schema:"lesson_id" validate:"required,uuid"`
	Level     uint32 `json:"level" schema:"level" validate:"required"`
	LevelFrom uint32 `json:"level_from" schema:"level_from" validate:"required"`
}

type copyLessonResponse struct {
	Meta common_input_handler.Meta `json:"meta"`
	Data *copyLessonResponseData   `json:"data"`
}

type copyLessonResponseData struct {
}

type listLessonGroupRequest struct {
	common_input_handler.PaginationRequest
	LessonId string `schema:"lesson_id" validate:"required,uuid"`
}

type listLessonGroupResponse struct {
	Meta       common_input_handler.Meta        `json:"meta"`
	Pagination *common_input_handler.Pagination `json:"pagination"`
	Data       []*listLessonGroupResponseData   `json:"data"`
}

type listLessonGroupResponseData struct {
	Id          string                    `json:"id"`
	Group       uint32                    `json:"group"`
	Description string                    `json:"description"`
	LessonId    string                    `json:"lesson_id"`
	LessonTitle string                    `json:"lesson_title"`
	LessonItems []lessonItemGroupResponse `json:"lesson_items"`
}

type lessonItemGroupResponse struct {
	LessonGroupId string `json:"lesson_group_id"`
	LessonItemId  string `json:"lesson_item_id"`
	Content       string `json:"content"`
	Order         uint32 `json:"order"`
	Media         string `json:"media"`
	IsDone        bool   `json:"is_done"`
}

// type ListLessonGroupResponse struct {
// 	Id          string
// 	Group       uint32
// 	Description string
// 	LessonId    string
// 	LessonTitle string
// 	LessonItem  []LessonItemGroupResponse
// }

// type LessonItemGroupResponse struct {
// 	LessonGroupId string
// 	LessonItemId  string
// 	Content       string
// 	Order         uint32
// 	Media         string
// 	IsDone        bool
// }

func (a handler) checkPermission(ctx context.Context, permission string) *constants.ErrorResponse {
	claims, ok := ctx.Value(constants.ClaimsContextKey).(*objects.JWTClaims)
	if !ok || claims == nil {
		return constants.ErrTokenInvalid
	}

	if !claims.IsSuperAdmin {
		if !utils.InArrayExist(permission, claims.Permissions) {
			return constants.ErrIneligibleAccess
		}
	}

	return nil
}
