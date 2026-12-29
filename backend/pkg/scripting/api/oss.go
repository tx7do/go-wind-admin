package api

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/tx7do/go-utils/ossutil"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	lua "github.com/yuin/gopher-lua"

	"go-wind-admin/pkg/oss"
)

// RegisterOSS registers the OSS (Object Storage Service) API for Lua as a requireable module
func RegisterOSS(L *lua.LState, ossClient *oss.MinIOClient, logger *bLogger.Helper) {
	// Register in package.preload so it can be required
	L.PreloadModule("kratos_oss", LoaderOSS(ossClient, logger, ""))
}

// scriptAllowedBuckets 脚本 oss 模块允许操作的桶白名单（MIME 映射的业务桶集合）。
// P2 修复：脚本此前可对任意桶 list/upload/delete/ensure（平台全局 MinIO 凭据）——
// 可枚举 backups 桶的灾备导出文件名、覆盖/删除他租户对象、随意建桶。平台系统桶
//（backups 等）与任意新建桶一律拒绝。
var scriptAllowedBuckets = map[string]bool{
	ossutil.BucketImages: true,
	ossutil.BucketVideos: true,
	ossutil.BucketAudios: true,
	ossutil.BucketDocs:   true,
	ossutil.BucketFiles:  true,
}

// checkScriptBucket 脚本侧桶名白名单校验。
func checkScriptBucket(bucketName string) error {
	if !scriptAllowedBuckets[bucketName] {
		return fmt.Errorf("bucket %q is not allowed for scripts", bucketName)
	}
	return nil
}

// LoaderOSS 返回 oss 模块（kratos_oss）的 loader，供 go-scripts 引擎 RegisterModule 使用。
// ossClient 为 nil 时返回空模块。scopePrefix 非空时对象键一律压进 {scopePrefix}/ 下（租户沙箱视图），
// 与 JS 版 ModuleOSS 对齐。
func LoaderOSS(ossClient *oss.MinIOClient, logger *bLogger.Helper, scopePrefix string) lua.LGFunction {
	return func(L *lua.LState) int {
		if ossClient == nil {
			L.Push(L.NewTable())
			return 1
		}
		// Create oss module
		ossModule := L.NewTable()

		// oss.upload_url(options)
		// Get presigned upload URL
		// options: {
		//   content_type = "image/jpeg",
		//   file_name = "photo.jpg",      -- optional
		//   file_path = "uploads/images",  -- optional
		//   bucket_name = "images",        -- optional
		//   method = "PUT"                 -- optional, "PUT" or "POST"
		// }
		// Returns: {upload_url, download_url, object_name, bucket_name}
		ossModule.RawSetString("upload_url", L.NewFunction(func(L *lua.LState) int {
			options := L.CheckTable(1)

			// Extract options
			contentType := options.RawGetString("content_type").String()
			if contentType == "" {
				L.RaiseError("content_type is required")
				return 0
			}

			var fileName *string
			if fn := options.RawGetString("file_name"); fn != lua.LNil {
				s := fn.String()
				fileName = &s
			}

			var filePath *string
			if fp := options.RawGetString("file_path"); fp != lua.LNil {
				s := fp.String()
				filePath = &s
			}

			var bucketName *string
			if bn := options.RawGetString("bucket_name"); bn != lua.LNil {
				s := bn.String()
				bucketName = &s
			}

			// Determine bucket name if not provided
			var finalBucketName string
			if bucketName != nil {
				finalBucketName = *bucketName
			} else {
				finalBucketName = ossutil.ContentTypeToBucketName(contentType)
			}
			if gerr := checkScriptBucket(finalBucketName); gerr != nil {
				L.RaiseError("%v", gerr)
				return 0
			}

			// Generate object name
			objectName, _ := ossutil.JoinObjectName(contentType, filePath, fileName)
			objectName = scopeObjectName(scopePrefix, objectName)

			// Get presigned URL using the underlying MinIO client
			ctx := context.Background()
			presignedURL, err := ossClient.GetClient().PresignedPutObject(ctx, finalBucketName, objectName, time.Hour)
			if err != nil {
				L.RaiseError("failed to get presigned URL: %v", err)
				return 0
			}

			// Build download URL
			downloadURL := "/" + finalBucketName + "/" + objectName

			// Create result table
			result := L.NewTable()
			result.RawSetString("upload_url", lua.LString(presignedURL.String()))
			result.RawSetString("download_url", lua.LString(downloadURL))
			result.RawSetString("object_name", lua.LString(objectName))
			result.RawSetString("bucket_name", lua.LString(finalBucketName))

			L.Push(result)
			return 1
		}))

		// oss.list_files(options)
		// List files in a bucket
		// options: {
		//   bucket_name = "images",
		//   folder = "uploads/",     -- optional
		//   recursive = true         -- optional, default false
		// }
		// Returns: array of file paths
		ossModule.RawSetString("list_files", L.NewFunction(func(L *lua.LState) int {
			options := L.CheckTable(1)

			bucketName := options.RawGetString("bucket_name").String()
			if bucketName == "" {
				L.RaiseError("bucket_name is required")
				return 0
			}
			if gerr := checkScriptBucket(bucketName); gerr != nil {
				L.RaiseError("%v", gerr)
				return 0
			}

			folder := ""
			if f := options.RawGetString("folder"); f != lua.LNil {
				folder = f.String()
			}

			recursive := false
			if r := options.RawGetString("recursive"); r != lua.LNil {
				recursive = lua.LVAsBool(r)
			}

			ctx := context.Background()
			files := L.NewTable()
			idx := 1

			// Use MinIO's ListObjects with proper options
			objectCh := ossClient.GetClient().ListObjects(ctx, bucketName, minio.ListObjectsOptions{
				Prefix:    scopeFolder(scopePrefix, folder),
				Recursive: recursive,
			})

			for object := range objectCh {
				if object.Err != nil {
					logger.Errorf(context.Background(), "Error listing objects: %v", object.Err)
					continue
				}

				// Create file info table
				fileInfo := L.NewTable()
				fileInfo.RawSetString("key", lua.LString(object.Key))
				fileInfo.RawSetString("size", lua.LNumber(object.Size))
				fileInfo.RawSetString("last_modified", lua.LNumber(object.LastModified.Unix()))
				fileInfo.RawSetString("etag", lua.LString(strings.Trim(object.ETag, "\"")))

				files.RawSetInt(idx, fileInfo)
				idx++
			}

			L.Push(files)
			return 1
		}))

		// oss.delete_file(bucket_name, object_name)
		// Delete a file from OSS
		ossModule.RawSetString("delete_file", L.NewFunction(func(L *lua.LState) int {
			bucketName := L.CheckString(1)
			objectName := L.CheckString(2)
			if gerr := checkScriptBucket(bucketName); gerr != nil {
				L.RaiseError("%v", gerr)
				return 0
			}

			ctx := context.Background()
			err := ossClient.GetClient().RemoveObject(ctx, bucketName, scopeObjectName(scopePrefix, objectName), minio.RemoveObjectOptions{})
			if err != nil {
				L.Push(lua.LBool(false))
				L.Push(lua.LString(err.Error()))
				return 2
			}

			L.Push(lua.LBool(true))
			return 1
		}))

		// oss.upload_file(bucket_name, object_name, content)
		// Upload file content to OSS
		// content should be a string (file bytes)
		ossModule.RawSetString("upload_file", L.NewFunction(func(L *lua.LState) int {
			bucketName := L.CheckString(1)
			objectName := L.CheckString(2)
			content := L.CheckString(3)
			if gerr := checkScriptBucket(bucketName); gerr != nil {
				L.RaiseError("%v", gerr)
				return 0
			}

			ctx := context.Background()
			_, _, downloadURL, err := ossClient.UploadFile(ctx, bucketName, scopeObjectName(scopePrefix, objectName), "", []byte(content))
			if err != nil {
				L.Push(lua.LBool(false))
				L.Push(lua.LString(err.Error()))
				return 2
			}

			L.Push(lua.LBool(true))
			L.Push(lua.LString(downloadURL))
			return 2
		}))

		// oss.ensure_bucket(bucket_name)
		// Ensure a bucket exists, create if it doesn't
		ossModule.RawSetString("ensure_bucket", L.NewFunction(func(L *lua.LState) int {
			bucketName := L.CheckString(1)
			if gerr := checkScriptBucket(bucketName); gerr != nil {
				L.RaiseError("%v", gerr)
				return 0
			}

			ctx := context.Background()
			err := ossClient.EnsureBucketExists(ctx, bucketName)
			if err != nil {
				L.Push(lua.LBool(false))
				L.Push(lua.LString(err.Error()))
				return 2
			}

			L.Push(lua.LBool(true))
			return 1
		}))

		// oss.get_bucket_for_type(content_type)
		// Get the appropriate bucket name for a content type
		ossModule.RawSetString("get_bucket_for_type", L.NewFunction(func(L *lua.LState) int {
			contentType := L.CheckString(1)
			bucketName := ossutil.ContentTypeToBucketName(contentType)
			L.Push(lua.LString(bucketName))
			return 1
		}))

		L.Push(ossModule)
		return 1
	}
}
