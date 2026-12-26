package service

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-admin/app/admin/service/internal/data"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	storageV1 "go-wind-admin/api/gen/go/storage/service/v1"

	"github.com/tx7do/go-utils/sliceutil"

	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/oss"
)

type FileService struct {
	adminV1.FileServiceHTTPServer

	log *bLogger.Helper

	fileRepo *data.FileRepo
	mc       *oss.MinIOClient
}

func NewFileService(
	ctx *bootstrap.Context,
	fileRepo *data.FileRepo,
	mc *oss.MinIOClient,
) *FileService {
	return &FileService{
		log:      ctx.NewLoggerHelper("file/service/admin-service"),
		fileRepo: fileRepo,
		mc:       mc,
	}
}

func (s *FileService) List(ctx context.Context, req *paginationV1.PagingRequest) (*storageV1.ListFileResponse, error) {
	return s.fileRepo.List(ctx, req)
}

func (s *FileService) Get(ctx context.Context, req *storageV1.GetFileRequest) (*storageV1.File, error) {
	return s.fileRepo.Get(ctx, req)
}

func (s *FileService) Create(ctx context.Context, req *storageV1.CreateFileRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	// 存储定位字段只能由上传流程写入（见 FileTransferService.recordFile），与 Update 同规：
	// 否则登记一条指向任意桶/键的记录，再按 file_id 下载或删除，即可读写任意 OSS 对象。
	req.Data.Id = nil
	req.Data.Provider = nil
	req.Data.BucketName = nil
	req.Data.FileDirectory = nil
	req.Data.SaveFileName = nil
	req.Data.LinkUrl = nil
	req.Data.TenantId = nil

	if err = s.fileRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *FileService) Update(ctx context.Context, req *storageV1.UpdateFileRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(req.GetId())

	// 禁止修改不可变的存储定位字段，防止“先改桶/路径再删除”导致跨桶/跨租户删除任意 OSS 对象。
	req.Data.BucketName = nil
	req.Data.FileDirectory = nil
	req.Data.SaveFileName = nil
	req.Data.Provider = nil
	req.Data.Size = nil
	req.Data.ContentHash = nil
	req.Data.TenantId = nil

	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = sliceutil.FilterBlacklist(req.UpdateMask.Paths, []string{
			"bucket_name", "bucketName",
			"file_directory", "fileDirectory",
			"save_file_name", "saveFileName",
			"provider",
			"size",
			"content_hash", "contentHash",
			"tenant_id", "tenantId",
		})
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	if err = s.fileRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *FileService) Delete(ctx context.Context, req *storageV1.DeleteFileRequest) (*emptypb.Empty, error) {
	f, err := s.fileRepo.Get(ctx, &storageV1.GetFileRequest{
		QueryBy: &storageV1.GetFileRequest_Id{Id: req.GetId()},
	})
	if err != nil {
		return nil, err
	}

	// 先删 OSS 对象再删 DB 记录：若 OSS 删除失败则 DB 行仍在，可重试清理，避免永久孤儿对象。
	// 没有存储定位的记录（经 Create 登记的纯元数据）没有对象可删。
	if f.GetBucketName() != "" {
		if err = s.mc.DeleteFile(ctx,
			f.GetBucketName(),
			joinObjectPath(f.GetFileDirectory(), f.GetSaveFileName()),
		); err != nil {
			s.log.Errorf(ctx, "delete object from oss failed (bucket=%s, dir=%s, name=%s): %v",
				f.GetBucketName(), f.GetFileDirectory(), f.GetSaveFileName(), err)
			return nil, err
		}
	}

	if err = s.fileRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
