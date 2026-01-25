package user_progress_repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/yunarsuanto/base-go/constants"
	"github.com/yunarsuanto/base-go/models"
)

type UsersProgressRepositoryInterface interface {
	GetUserProgress(ctx context.Context, tx *sqlx.Tx, data models.GetUserProgress) (models.GetUserProgress, *constants.ErrorResponse)
	StartUserProgress(ctx context.Context, tx *sqlx.Tx, req models.GetUserProgress) *constants.ErrorResponse
}

func NewUsersProgressRepository() UsersProgressRepositoryInterface {
	return &repository{}
}
