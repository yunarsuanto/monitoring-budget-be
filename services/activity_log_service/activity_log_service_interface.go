package activity_log_service

import (
	"context"

	"github.com/yunarsuanto/tulisanku-be/constants"
	"github.com/yunarsuanto/tulisanku-be/infra/initiator/infra"
	"github.com/yunarsuanto/tulisanku-be/infra/initiator/repository"
	"github.com/yunarsuanto/tulisanku-be/objects"
)

type ActivityLogServiceInterface interface {
	Create(ctx context.Context, data objects.CreateActivityLog) *constants.ErrorResponse
}

func NewActivityLogService(repoCtx *repository.RepoCtx, infraCtx *infra.InfraCtx) ActivityLogServiceInterface {
	return &activityLogService{
		repoCtx,
		infraCtx,
	}
}
