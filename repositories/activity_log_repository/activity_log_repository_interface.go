package activity_log_repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/yunarsuanto/tulisanku-be/constants"
	"github.com/yunarsuanto/tulisanku-be/models"
)

type ActivityLogRepositoryInterface interface {
	Create(ctx context.Context, tx *sqlx.Tx, data models.CreateActivityLog) *constants.ErrorResponse
}

func NewActivityLogRepository() ActivityLogRepositoryInterface {
	return &activityLogRepository{}
}
