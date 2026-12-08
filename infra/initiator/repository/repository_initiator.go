package repository

import (
	"github.com/yunarsuanto/tulisanku-be/repositories/activity_log_repository"
	"github.com/yunarsuanto/tulisanku-be/repositories/permission_repository"
	"github.com/yunarsuanto/tulisanku-be/repositories/role_permission_repository"
	"github.com/yunarsuanto/tulisanku-be/repositories/role_repository"
	"github.com/yunarsuanto/tulisanku-be/repositories/user_repository"
	"github.com/yunarsuanto/tulisanku-be/repositories/user_role_repository"
)

type RepoCtx struct {
	UserRepo           user_repository.UserRepositoryInterface
	UserRoleRepo       user_role_repository.UsersRolesRepositoryInterface
	RolePermissionRepo role_permission_repository.RolesPermissionsRepositoryInterface
	ActivityLogRepo    activity_log_repository.ActivityLogRepositoryInterface
	RoleRepo           role_repository.RoleRepositoryInterface
	PermissionRepo     permission_repository.PermissionRepositoryInterface
}

func InitRepoCtx() *RepoCtx {
	return &RepoCtx{
		UserRepo:           user_repository.NewUserRepository(),
		UserRoleRepo:       user_role_repository.NewUsersRolesRepository(),
		RolePermissionRepo: role_permission_repository.NewRolesPermissionsRepository(),
		ActivityLogRepo:    activity_log_repository.NewActivityLogRepository(),
		RoleRepo:           role_repository.NewRoleRepository(),
		PermissionRepo:     permission_repository.NewPermissionRepository(),
	}
}
