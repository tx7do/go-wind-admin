package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	storageV1 "go-wind-admin/api/gen/go/storage/service/v1"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/oss"
)

// objectStoreStub 本地 S3 桩：只实现按桶/键的读与删，监听 127.0.0.1。
type objectStoreStub struct {
	mu      sync.Mutex
	objects map[string]string
}

func (o *objectStoreStub) has(key string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	_, ok := o.objects[key]
	return ok
}

func (o *objectStoreStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Has("location") {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`)
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	key := strings.TrimPrefix(r.URL.Path, "/")
	if r.Method == http.MethodDelete {
		delete(o.objects, key)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	body, ok := o.objects[key]
	if !ok {
		http.Error(w, "", http.StatusNotFound)
		return
	}
	w.Header().Set("ETag", `"0"`)
	w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, _ = io.WriteString(w, body)
}

func newObjectStoreForTest(t *testing.T, objects map[string]string) (*objectStoreStub, *oss.MinIOClient) {
	t.Helper()
	stub := &objectStoreStub{objects: objects}
	server := httptest.NewServer(stub)
	t.Cleanup(server.Close)
	return stub, oss.NewMinIoClient(&conf.Bootstrap{Oss: &conf.OSS{Minio: &conf.OSS_MinIO{
		Endpoint:  strings.TrimPrefix(server.URL, "http://"),
		AccessKey: "test",
		SecretKey: "test",
	}}}, bLogger.NopLogger())
}

// tenantUserCtx 某租户的普通用户（既非租户管理员也非平台管理员）。
func tenantUserCtx(userID, tenantID int64) context.Context {
	ctx := viewer.WithContext(context.Background(), viewer.NewUserContext(userID, tenantID, 0, "", nil))
	return auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: userID, TenantId: trans.Ptr(tenantID)})
}

// TestFileServiceSqlite_CreateIgnoresStorageLocation 创建接口与更新接口同规：存储定位字段
// 只能由上传流程写入。否则登记一条指向任意桶/键的记录，再按 file_id 下载或删除，
// 就绕过了直取桶/键仅限平台管理员的限制。
func TestFileServiceSqlite_CreateIgnoresStorageLocation(t *testing.T) {
	const object = "backups/nightly/backup-20260101-020000.sql"
	const marker = "BUGHUNT-MARKER-BACKUP"

	svc, _ := newFileServiceForTest(t)
	store, client := newObjectStoreForTest(t, map[string]string{object: marker})
	svc.mc = client
	transfer := &FileTransferService{log: svc.log, mc: client, fileServiceClient: svc.fileRepo}
	ctx := tenantUserCtx(201, 5)

	// 对照：直取桶/键对普通用户是拒绝的。
	_, err := transfer.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{StorageObject: &storageV1.StorageObject{
			BucketName: trans.Ptr("backups"),
			ObjectName: trans.Ptr("nightly/backup-20260101-020000.sql"),
		}},
	})
	require.Error(t, err, "direct bucket/key download must be refused for a tenant user")

	_, err = svc.Create(ctx, &storageV1.CreateFileRequest{Data: &storageV1.File{
		FileName:      trans.Ptr("holiday.png"),
		Provider:      storageV1.OSSProvider_MINIO.Enum(),
		BucketName:    trans.Ptr("backups"),
		FileDirectory: trans.Ptr("nightly"),
		SaveFileName:  trans.Ptr("backup-20260101-020000.sql"),
	}})
	require.NoError(t, err)

	list, err := svc.fileRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, list.GetItems(), 1)
	row := list.GetItems()[0]
	require.Equal(t, "holiday.png", row.GetFileName(), "descriptive fields are kept")

	resp, err := transfer.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: row.GetId()},
	})
	t.Logf("download by file_id: err=%v content=%q", err, resp.GetFile())
	if string(resp.GetFile()) == marker {
		t.Errorf("a tenant user read an object of the backups bucket")
	}

	_, err = svc.Delete(ctx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: row.GetId()}})
	t.Logf("delete: err=%v, object still there=%v", err, store.has(object))
	require.True(t, store.has(object), "a tenant user deleted an object of the backups bucket")
	require.NoError(t, err, "a record without a stored object can be deleted")

	require.Empty(t, row.GetBucketName())
	require.Empty(t, row.GetFileDirectory())
	require.Empty(t, row.GetSaveFileName())
}
