package activity_log_repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/yunarsuanto/tulisanku-be/constants"
	"github.com/yunarsuanto/tulisanku-be/models"
	"github.com/yunarsuanto/tulisanku-be/utils"
)

type activityLogRepository struct{}

func (activityLogRepository) Create(ctx context.Context, tx *sqlx.Tx, data models.CreateActivityLog) *constants.ErrorResponse {
	_, err := tx.NamedExecContext(
		ctx,
		createQuery,
		data,
	)
	if err != nil {
		return utils.ErrDatabase(err, models.ActivityLogDataName)
	}

	return nil
}
