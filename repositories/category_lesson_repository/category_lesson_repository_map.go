package category_lesson_repository

import (
	"fmt"
	"strings"
)

func mapQueryFilterListCategoryLesson(search string, params *[]any, categoryLessonType string) (string, error) {
	var filters []string
	if search != "" {
		*params = append(*params, "%"+search+"%")
		filters = append(
			filters,
			fmt.Sprintf("u.title ILIKE $%d", len(*params)),
		)
	}

	if categoryLessonType != "" {
		*params = append(*params, categoryLessonType)
		filters = append(filters, fmt.Sprintf("u.category_lesson_type = $%d", len(*params)))
	}

	if len(filters) == 0 {
		return "", nil
	}

	return "WHERE " + strings.Join(filters, " AND "), nil
}
