package objects

type DetailLessonRequest struct {
	Id string
}

type CreateLessonRequest struct {
	Title            string
	Description      string
	CategoryLessonId string
	LessonType       string
	Media            string
	Level            uint32
}

type UpdateLessonRequest struct {
	Id               string
	Title            string
	Description      string
	CategoryLessonId string
	LessonType       string
	Media            string
	Level            uint32
}

type DeleteLessonRequest struct {
	Id string
}

type UpsertGroupRequest struct {
	LessonId    string
	Group       uint32
	Description string
}

type ListLessonResponse struct {
	Id                  string
	Title               string
	Description         string
	CategoryLessonId    string
	LessonType          string
	Media               string
	CategoryLessonTitle string
	Level               uint32
	CreatedAt           string
	UpdatedAt           *string
}

type DetailLessonResponse struct {
	Id               string
	Title            string
	Description      string
	CategoryLessonId string
	LessonType       string
	Media            string
	Level            uint32
	Items            []ListLessonItemResponse
}

type CopyLessonRequest struct {
	LessonId  string
	Level     uint32
	LevelFrom uint32
}

type ListLessonGroupResponse struct {
	Id          string
	Group       uint32
	Description string
	LessonId    string
	LessonTitle string
	LessonItems []LessonItemGroupResponse
}

type LessonItemGroupResponse struct {
	LessonGroupId string
	LessonItemId  string
	Content       string
	Order         uint32
	Media         string
	Thumbnail     string
	IsDone        bool
}
