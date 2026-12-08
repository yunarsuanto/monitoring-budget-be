package user_role_service

import (
	"context"

	"github.com/yunarsuanto/tulisanku-be/constants"
	"github.com/yunarsuanto/tulisanku-be/infra/initiator/infra"
	"github.com/yunarsuanto/tulisanku-be/infra/initiator/repository"
	"github.com/yunarsuanto/tulisanku-be/objects"
)

type UserRoleServiceInterface interface {
	UpdateUserRole(ctx context.Context, req objects.UpsertUserRoleRequest) *constants.ErrorResponse
	DeleteUserRole(ctx context.Context, req objects.DeleteUserRoleRequest) *constants.ErrorResponse
}

func NewUserRoleService(repoCtx *repository.RepoCtx, infraCtx *infra.InfraCtx) UserRoleServiceInterface {
	return &service{
		repoCtx,
		infraCtx,
	}
}
