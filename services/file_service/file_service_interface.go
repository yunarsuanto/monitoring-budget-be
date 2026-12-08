package file_service

import (
	"context"

	"github.com/yunarsuanto/tulisanku-be/constants"
	"github.com/yunarsuanto/tulisanku-be/infra/initiator/infra"
	"github.com/yunarsuanto/tulisanku-be/infra/initiator/repository"
	"github.com/yunarsuanto/tulisanku-be/objects"
)

type FileServiceInterface interface {
	UploadMultipart(ctx context.Context, data objects.FileUploadMultipartRequest) (objects.FileUpload, *constants.ErrorResponse)
	UploadMultipartLottie(ctx context.Context, data objects.FileUploadMultipartRequest) (objects.FileUpload, *constants.ErrorResponse)
	UploadBase64(ctx context.Context, data objects.FileUploadBase64Request) (objects.FileUpload, *constants.ErrorResponse)
	GetUrl(ctx context.Context, data objects.FileGetUrlRequest) (objects.FileGetUrl, *constants.ErrorResponse)
}

func NewFileService(repoCtx *repository.RepoCtx, infraCtx *infra.InfraCtx) FileServiceInterface {
	return &service{
		repoCtx,
		infraCtx,
	}
}
