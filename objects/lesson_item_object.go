package objects

type DetailLessonItemRequest struct {
	Id string
}

type CreateLessonItemRequest struct {
	LessonId  string
	Content   string
	Order     uint32
	Media     string
	Thumbnail string
	IsDone    bool
}

type UpdateLessonItemRequest struct {
	Id        string
	LessonId  string
	Content   string
	Order     uint32
	Media     string
	Thumbnail string
	IsDone    bool
}

type DeleteLessonItemRequest struct {
	Id string
}

type UpsertAssignGroupRequest struct {
	LessonItemId  string
	LessonGroupId string
}

type ListLessonItemResponse struct {
	Id        string
	LessonId  string
	Content   string
	Order     uint32
	Media     string
	Thumbnail string
	IsDone    bool
	CreatedAt string
	UpdatedAt *string
}

type DetailLessonItemResponse struct {
	Id        string
	LessonId  string
	Content   string
	Order     uint32
	Media     string
	Thumbnail string
	IsDone    bool
}
