package user_progress_repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/yunarsuanto/tulisanku/constants"
	"github.com/yunarsuanto/tulisanku/models"
	"github.com/yunarsuanto/tulisanku/utils"
)

type repository struct{}

func (repository) GetUserProgress(ctx context.Context, tx *sqlx.Tx, data models.GetUserProgress) (models.GetUserProgress, *constants.ErrorResponse) {
	var result models.GetUserProgress

	params := []any{
		data.UserId,
		data.LessonId,
	}
	err := tx.GetContext(
		ctx,
		&result,
		fmt.Sprintf("SELECT %s %s WHERE (u.user_id = $1 AND u.lesson_id = $2)", result.ColumnQuery(), result.TableQuery()),
		params...,
	)
	if err != nil {
		return result, utils.ErrDatabase(err, models.UserProgressDataName)
	}

	return result, nil
}

func (repository) StartUserProgress(ctx context.Context, tx *sqlx.Tx, data models.GetUserProgress) *constants.ErrorResponse {
	_, err := tx.NamedExecContext(
		ctx,
		data.InsertQuery(),
		data,
	)
	if err != nil {
		return utils.ErrDatabase(err, models.UserProgressDataName)
	}

	return nil
}
