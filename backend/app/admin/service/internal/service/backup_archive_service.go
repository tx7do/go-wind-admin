package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	taskV1 "go-wind-admin/api/gen/go/task/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/opsconf"
	"go-wind-admin/pkg/oss"
)

// backupCoreTables 与 BackupRepo.ExportCoreTables 保持一致的核心逻辑备份表清单。
var backupCoreTables = []string{
	"tenants",
	"users",
	"roles",
	"permissions",
	"memberships",
	"org_units",
	"positions",
	"menus",
}

// backupVerifyMaxRawBytes 校验解压上限（256 MiB），防恶意/异常 gzip 炸弹耗尽内存。
const backupVerifyMaxRawBytes = 256 * 1024 * 1024

// backupNamePattern 允许的自定义备份名称前缀（防路径注入/特殊字符）。
var backupNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,48}$`)

// backupArchiveObject 备份对象完整元数据。
type backupArchiveObject struct {
	Key          string
	Size         int64
	ContentType  string
	LastModified time.Time
	ETag         string
}

// backupArchiveStore 抽象对象存储操作，便于单测使用内存假件（不依赖真实 MinIO）。
type backupArchiveStore interface {
	listObjects(ctx context.Context, bucket string) ([]backupArchiveObject, error)
	getObject(ctx context.Context, bucket, key string) (io.ReadCloser, backupArchiveObject, error)
	removeObject(ctx context.Context, bucket, key string) error
}

type minioBackupArchiveStore struct {
	client *minio.Client
}

func newMinioBackupArchiveStore(mc *oss.MinIOClient) backupArchiveStore {
	if mc == nil || mc.GetClient() == nil {
		return nil
	}
	return &minioBackupArchiveStore{client: mc.GetClient()}
}

func (s *minioBackupArchiveStore) listObjects(ctx context.Context, bucket string) ([]backupArchiveObject, error) {
	opts := minio.ListObjectsOptions{Recursive: true, Prefix: backupObjectPrefix}
	var out []backupArchiveObject
	for obj := range s.client.ListObjects(ctx, bucket, opts) {
		if obj.Err != nil {
			return nil, obj.Err
		}
		if obj.Key == "" || strings.HasSuffix(obj.Key, "/") {
			continue
		}
		contentType := obj.ContentType
		if contentType == "" && strings.HasSuffix(strings.ToLower(obj.Key), ".json.gz") {
			contentType = "application/gzip"
		}
		out = append(out, backupArchiveObject{
			Key:          obj.Key,
			Size:         obj.Size,
			ContentType:  contentType,
			LastModified: obj.LastModified,
			ETag:         strings.Trim(obj.ETag, `"`),
		})
	}
	return out, nil
}

func (s *minioBackupArchiveStore) getObject(ctx context.Context, bucket, key string) (io.ReadCloser, backupArchiveObject, error) {
	obj, err := s.client.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, backupArchiveObject{}, err
	}
	stat, err := obj.Stat()
	if err != nil {
		_ = obj.Close()
		return nil, backupArchiveObject{}, err
	}
	contentType := stat.ContentType
	if contentType == "" {
		contentType = "application/gzip"
	}
	return obj, backupArchiveObject{
		Key:          stat.Key,
		Size:         stat.Size,
		ContentType:  contentType,
		LastModified: stat.LastModified,
		ETag:         strings.Trim(stat.ETag, `"`),
	}, nil
}

func (s *minioBackupArchiveStore) removeObject(ctx context.Context, bucket, key string) error {
	return s.client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{})
}

// BackupArchiveService 平台逻辑备份档案管理服务（仅平台超级管理员）。
//
// 安全基线（等保二级对齐）：
//  1. 强制平台超管鉴权（纵深防御：中间件/黑名单 + handler 内显式 requirePlatformAdmin）；
//  2. 固定操作 backups 桶，严格校验对象 key（防路径穿越/任意桶读删）；
//  3. 校验接口只返回 SHA-256 与各表行数，绝不向前端暴露原始业务数据，且限解压上限防 gzip 炸弹；
//  4. 手动触发带进程内 TryLock 互斥，防并发双击打爆数据库；
//  5. 删除接口强制保护最新一份有效备份，防误操作清空全部灾备档案；
//  6. 下载走独立手动 HTTP 路由，显式鉴权 + 流式输出 + nosniff/no-store/attachment + 审计留痕。
type BackupArchiveService struct {
	adminV1.BackupArchiveServiceHTTPServer

	backupRepo   *data.BackupRepo
	mc           *oss.MinIOClient
	store        backupArchiveStore
	tokenChecker auth.AccessTokenChecker
	log          *bLogger.Helper

	triggerMu sync.Mutex
}

// NewBackupArchiveService 创建备份档案管理服务。
func NewBackupArchiveService(
	ctx *bootstrap.Context,
	backupRepo *data.BackupRepo,
	mc *oss.MinIOClient,
	tokenChecker auth.AccessTokenChecker,
) *BackupArchiveService {
	return &BackupArchiveService{
		backupRepo:   backupRepo,
		mc:           mc,
		store:        newMinioBackupArchiveStore(mc),
		tokenChecker: tokenChecker,
		log:          ctx.NewLoggerHelper("backup-archive/service/admin-service"),
	}
}

// validateBackupObjectKey 校验备份对象键（防路径穿越、跨项目域越权、非备份扩展名、异常控制字符）。
func validateBackupObjectKey(key string) error {
	if key == "" || len(key) > 512 {
		return errors.New("invalid backup archive key")
	}
	if !strings.HasPrefix(key, backupObjectPrefix) {
		return errors.New("backup archive key must stay within admin project prefix")
	}
	if strings.HasPrefix(key, "/") || strings.Contains(key, "\\") || strings.ContainsRune(key, 0) {
		return errors.New("invalid backup archive key")
	}
	for _, seg := range strings.Split(key, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return errors.New("invalid backup archive key")
		}
	}
	if !strings.HasSuffix(strings.ToLower(key), ".json.gz") {
		return errors.New("only .json.gz backup archives are allowed")
	}
	return nil
}

// sortBackupObjectsDesc 按最后修改时间倒序排列（同时间按 key 倒序保证确定性）。
func sortBackupObjectsDesc(objs []backupArchiveObject) {
	sort.Slice(objs, func(i, j int) bool {
		if !objs[i].LastModified.Equal(objs[j].LastModified) {
			return objs[i].LastModified.After(objs[j].LastModified)
		}
		return objs[i].Key > objs[j].Key
	})
}

func (s *BackupArchiveService) isStorageConfigured() bool {
	return s.store != nil
}

func (s *BackupArchiveService) isBackupTriggerConfigured() bool {
	return s.backupRepo != nil && s.backupRepo.IsConfigured() && s.mc != nil
}

// ListBackupArchives 列出 backups 桶中的全部 .json.gz 备份档案与汇总统计。
func (s *BackupArchiveService) ListBackupArchives(ctx context.Context, req *taskV1.ListBackupArchivesRequest) (*taskV1.ListBackupArchivesResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "backup-archive/list"); err != nil {
		return nil, err
	}

	retentionRaw, retentionSet := opsconf.BackupRetentionDays()
	retentionDays := parseBackupRetentionDays(retentionRaw, retentionSet, time.Now())

	summary := &taskV1.BackupArchiveSummary{
		RetentionDays:     int32(retentionDays),
		RetentionEnabled:  retentionDays > 0,
		Bucket:            backupBucket + "/" + backupObjectPrefix,
		CoveredTables:     append([]string(nil), backupCoreTables...),
		StorageConfigured: s.isStorageConfigured(),
	}

	if !s.isStorageConfigured() {
		return &taskV1.ListBackupArchivesResponse{Summary: summary}, nil
	}

	allObjs, err := s.store.listObjects(ctx, backupBucket)
	if err != nil {
		s.log.Errorf(ctx, "backup archive list failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("list backup archives failed")
	}

	// 只展示合法的 .json.gz 备份档案
	archives := make([]backupArchiveObject, 0, len(allObjs))
	for _, obj := range allObjs {
		if err := validateBackupObjectKey(obj.Key); err != nil {
			continue
		}
		archives = append(archives, obj)
	}
	sortBackupObjectsDesc(archives)

	var totalSize int64
	latestKey := ""
	if len(archives) > 0 {
		latestKey = archives[0].Key
		summary.LatestBackupAt = timestamppb.New(archives[0].LastModified)
	}
	for _, obj := range archives {
		totalSize += obj.Size
	}
	summary.TotalCount = int32(len(archives))
	summary.TotalSize = totalSize

	keyword := ""
	if req != nil && req.Keyword != nil {
		keyword = strings.ToLower(strings.TrimSpace(*req.Keyword))
	}

	items := make([]*taskV1.BackupArchiveItem, 0, len(archives))
	for _, obj := range archives {
		if keyword != "" && !strings.Contains(strings.ToLower(obj.Key), keyword) {
			continue
		}
		items = append(items, &taskV1.BackupArchiveItem{
			Key:          obj.Key,
			FileName:     path.Base(obj.Key),
			Size:         obj.Size,
			ContentType:  obj.ContentType,
			LastModified: timestamppb.New(obj.LastModified),
			Etag:         obj.ETag,
			IsLatest:     obj.Key == latestKey,
		})
	}

	return &taskV1.ListBackupArchivesResponse{
		Items:   items,
		Summary: summary,
	}, nil
}

// VerifyBackupArchive 在服务端流式解压并校验指定备份档案的完整性（不返回原始行数据）。
func (s *BackupArchiveService) VerifyBackupArchive(ctx context.Context, req *taskV1.VerifyBackupArchiveRequest) (*taskV1.VerifyBackupArchiveResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "backup-archive/verify"); err != nil {
		return nil, err
	}
	if req == nil || validateBackupObjectKey(req.Key) != nil {
		return nil, adminV1.ErrorBadRequest("invalid backup archive key")
	}
	if !s.isStorageConfigured() {
		return nil, adminV1.ErrorServiceUnavailable("backup storage not configured")
	}

	reader, meta, err := s.store.getObject(ctx, backupBucket, req.Key)
	if err != nil {
		s.log.Errorf(ctx, "backup archive verify open %s failed: %s", req.Key, err.Error())
		return nil, adminV1.ErrorNotFound("backup archive not found")
	}
	defer func() { _ = reader.Close() }()

	resp := verifyBackupStream(req.Key, reader, meta.Size)
	s.log.Infof(ctx, "backup archive verified: key=%s valid=%v sha256=%s raw=%d compressed=%d",
		req.Key, resp.Valid, resp.Sha256, resp.RawSize, resp.CompressedSize)
	return resp, nil
}

// verifyBackupStream 对 gzip JSON 备份流做完整性校验（纯函数，便于单测）。
func verifyBackupStream(key string, src io.Reader, fallbackCompressedSize int64) *taskV1.VerifyBackupArchiveResponse {
	resp := &taskV1.VerifyBackupArchiveResponse{
		Key:            key,
		CompressedSize: fallbackCompressedSize,
	}

	hasher := sha256.New()
	counting := &countingReader{r: io.TeeReader(src, hasher)}

	gzr, err := gzip.NewReader(counting)
	if err != nil {
		resp.ErrorMessage = fmt.Sprintf("invalid gzip header: %s", err.Error())
		return resp
	}
	defer func() { _ = gzr.Close() }()

	// 限制解压上限（+1 字节用于精确判定是否超限），防 gzip 炸弹 DoS
	limited := io.LimitReader(gzr, backupVerifyMaxRawBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		resp.ErrorMessage = fmt.Sprintf("gzip decompress failed: %s", err.Error())
		return resp
	}
	if int64(len(raw)) > backupVerifyMaxRawBytes {
		resp.ErrorMessage = "decompressed backup exceeds safety limit"
		return resp
	}

	// Drain remaining compressed bytes if any so SHA-256 covers the full stream
	if _, drainErr := io.Copy(io.Discard, counting); drainErr != nil {
		resp.ErrorMessage = fmt.Sprintf("read archive tail failed: %s", drainErr.Error())
		return resp
	}

	resp.CompressedSize = counting.n
	resp.RawSize = int64(len(raw))
	resp.Sha256 = hex.EncodeToString(hasher.Sum(nil))

	var payload struct {
		Meta struct {
			ExportedAt string   `json:"exportedAt"`
			Name       string   `json:"name"`
			Tables     []string `json:"tables"`
		} `json:"_meta"`
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		resp.ErrorMessage = fmt.Sprintf("invalid backup json: %s", err.Error())
		return resp
	}
	if payload.Data == nil {
		resp.ErrorMessage = "backup json missing 'data' section"
		return resp
	}

	resp.ExportedAt = payload.Meta.ExportedAt
	resp.BackupName = payload.Meta.Name

	for _, table := range backupCoreTables {
		rawTable, ok := payload.Data[table]
		if !ok {
			resp.MissingTables = append(resp.MissingTables, table)
			continue
		}
		trimmed := bytes.TrimSpace(rawTable)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			resp.Tables = append(resp.Tables, &taskV1.BackupArchiveTableStat{Name: table, RowCount: 0})
			continue
		}
		var rows []json.RawMessage
		if err := json.Unmarshal(trimmed, &rows); err != nil {
			resp.ErrorMessage = fmt.Sprintf("table %q is not a valid json array", table)
			return resp
		}
		resp.Tables = append(resp.Tables, &taskV1.BackupArchiveTableStat{
			Name:     table,
			RowCount: int64(len(rows)),
		})
	}

	resp.Valid = len(resp.MissingTables) == 0
	if !resp.Valid && resp.ErrorMessage == "" {
		resp.ErrorMessage = fmt.Sprintf("missing core tables: %s", strings.Join(resp.MissingTables, ", "))
	}
	return resp
}

type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// TriggerBackupArchive 手动立即触发一次核心表逻辑备份（互斥防并发双击）。
func (s *BackupArchiveService) TriggerBackupArchive(ctx context.Context, req *taskV1.TriggerBackupArchiveRequest) (*taskV1.TriggerBackupArchiveResponse, error) {
	if err := requirePlatformAdmin(ctx, s.log, "backup-archive/trigger"); err != nil {
		return nil, err
	}
	if !s.isBackupTriggerConfigured() {
		return nil, adminV1.ErrorServiceUnavailable("backup dependencies not configured")
	}

	backupName := ""
	if req != nil && req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		backupName = strings.TrimSpace(*req.Name)
		if !backupNamePattern.MatchString(backupName) {
			return nil, adminV1.ErrorBadRequest("backup name must match ^[A-Za-z0-9_-]{1,48}$")
		}
	} else {
		backupName = fmt.Sprintf("manual-%s", time.Now().UTC().Format("20060102-150405"))
	}

	if !s.triggerMu.TryLock() {
		return nil, adminV1.ErrorConflict("another backup task is already running")
	}
	defer s.triggerMu.Unlock()

	now := time.Now().UTC()
	exportedAt := now.Format(time.RFC3339)

	// 导出全平台核心表需要 SystemContext 放行 TenantPrivacy
	tables, err := s.backupRepo.ExportCoreTables(viewer.WithSystemContext(ctx))
	if err != nil {
		s.log.Errorf(ctx, "manual backup export failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("export core tables failed")
	}

	jsonBytes, err := json.MarshalIndent(map[string]any{
		"_meta": map[string]any{
			"exportedAt": exportedAt,
			"name":       backupName,
			"tables":     tableNamesOf(tables),
		},
		"data": tables,
	}, "", "  ")
	if err != nil {
		s.log.Errorf(ctx, "manual backup marshal failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("marshal backup json failed")
	}

	compressed, err := gzipBytes(jsonBytes)
	if err != nil {
		s.log.Errorf(ctx, "manual backup gzip failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("compress backup failed")
	}

	objectName := fmt.Sprintf("%s%s/%s-%s.json.gz",
		backupObjectPrefix,
		now.Format("2006/01/02"),
		backupName,
		now.Format("150405"),
	)

	if _, _, _, err = s.mc.UploadFile(ctx, backupBucket, objectName, "application/gzip", compressed); err != nil {
		s.log.Errorf(ctx, "manual backup upload %s failed: %s", objectName, err.Error())
		return nil, adminV1.ErrorInternalServerError("upload backup to storage failed")
	}

	s.log.Infof(ctx, "manual backup completed: object=%s raw=%d compressed=%d",
		objectName, len(jsonBytes), len(compressed))

	return &taskV1.TriggerBackupArchiveResponse{
		ObjectKey:      objectName,
		BackupName:     backupName,
		RawSize:        int64(len(jsonBytes)),
		CompressedSize: int64(len(compressed)),
		ExportedAt:     exportedAt,
		Tables:         tableNamesOf(tables),
	}, nil
}

// DeleteBackupArchive 删除指定备份档案（等保防误清空：强制保护最新一份备份）。
func (s *BackupArchiveService) DeleteBackupArchive(ctx context.Context, req *taskV1.DeleteBackupArchiveRequest) (*emptypb.Empty, error) {
	if err := requirePlatformAdmin(ctx, s.log, "backup-archive/delete"); err != nil {
		return nil, err
	}
	if req == nil || validateBackupObjectKey(req.Key) != nil {
		return nil, adminV1.ErrorBadRequest("invalid backup archive key")
	}
	if !s.isStorageConfigured() {
		return nil, adminV1.ErrorServiceUnavailable("backup storage not configured")
	}

	allObjs, err := s.store.listObjects(ctx, backupBucket)
	if err != nil {
		s.log.Errorf(ctx, "backup archive delete list failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("list backup archives failed")
	}

	archives := make([]backupArchiveObject, 0, len(allObjs))
	for _, obj := range allObjs {
		if validateBackupObjectKey(obj.Key) == nil {
			archives = append(archives, obj)
		}
	}
	sortBackupObjectsDesc(archives)

	found := false
	for _, obj := range archives {
		if obj.Key == req.Key {
			found = true
			break
		}
	}
	if !found {
		return nil, adminV1.ErrorNotFound("backup archive not found")
	}
	if len(archives) > 0 && archives[0].Key == req.Key {
		return nil, adminV1.ErrorConflict("cannot delete the latest backup archive")
	}

	if err := s.store.removeObject(ctx, backupBucket, req.Key); err != nil {
		s.log.Errorf(ctx, "backup archive delete %s failed: %s", req.Key, err.Error())
		return nil, adminV1.ErrorInternalServerError("delete backup archive failed")
	}

	s.log.Infof(ctx, "backup archive deleted: key=%s", req.Key)
	return &emptypb.Empty{}, nil
}

// ServeDownload 手动注册的流式下载路由（GET /admin/v1/backup-archives:download?key=...）。
// 手动路由无 Operation，故在此显式完成 Bearer JWT 校验 + 平台超管闸 + 键白名单 + 安全响应头 + 审计留痕。
func (s *BackupArchiveService) ServeDownload(w http.ResponseWriter, r *http.Request) error {
	ctx, operator, ok := authorizeExportRequest(w, r, s.tokenChecker)
	if !ok {
		return nil
	}
	if !requireExportPlatformAdmin(w, operator) {
		return nil
	}

	key := r.URL.Query().Get("key")
	if err := validateBackupObjectKey(key); err != nil {
		http.Error(w, "invalid backup archive key", http.StatusBadRequest)
		return nil
	}
	if !s.isStorageConfigured() {
		http.Error(w, "backup storage not configured", http.StatusServiceUnavailable)
		return nil
	}

	reader, meta, err := s.store.getObject(ctx, backupBucket, key)
	if err != nil {
		s.log.Errorf(ctx, "backup archive download open %s failed (operator=%d/%s): %s",
			key, operator.GetUserId(), operator.GetUsername(), err.Error())
		http.Error(w, "backup archive not found", http.StatusNotFound)
		return nil
	}
	defer func() { _ = reader.Close() }()

	fileName := path.Base(key)
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	if meta.Size > 0 {
		w.Header().Set("Content-Length", fmt.Sprintf("%d", meta.Size))
	}

	written, err := io.Copy(w, reader)
	if err != nil {
		s.log.Errorf(ctx, "backup archive download stream %s failed (operator=%d/%s, written=%d): %s",
			key, operator.GetUserId(), operator.GetUsername(), written, err.Error())
		return nil
	}

	s.log.Infof(ctx, "backup archive downloaded: key=%s size=%d operator=%d/%s",
		key, written, operator.GetUserId(), operator.GetUsername())
	return nil
}
