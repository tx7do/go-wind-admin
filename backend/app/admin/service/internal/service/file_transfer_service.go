package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go-wind-admin/app/admin/service/internal/data"
	"io"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"github.com/tx7do/go-utils/id"
	"github.com/tx7do/go-utils/ossutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	storageV1 "go-wind-admin/api/gen/go/storage/service/v1"

	"github.com/tx7do/go-utils/crypto"
	"net/url"

	gonetutil "github.com/tx7do/go-utils/netutil"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/oss"
)

type FileTransferService struct {
	adminV1.FileTransferServiceHTTPServer

	log *bLogger.Helper

	mc                *oss.MinIOClient
	fileServiceClient *data.FileRepo
	usageRepo         *data.TenantUsageRepo

	// quotaNotifier 配额硬限被拒的即时通知缝；Register 模式注入，nil = 静默跳过。
	quotaNotifier QuotaRejectionNotifier
}

func NewFileTransferService(
	ctx *bootstrap.Context,
	mc *oss.MinIOClient,
	fileServiceClient *data.FileRepo,
	usageRepo *data.TenantUsageRepo,
) *FileTransferService {
	return &FileTransferService{
		log:               ctx.NewLoggerHelper("file-transfer/service/app-service"),
		mc:                mc,
		fileServiceClient: fileServiceClient,
		usageRepo:         usageRepo,
	}
}

// joinObjectPath 拼接 OSS object 的存储路径：目录与文件名之间补 "/"，
// 目录为空或文件名本身已含前导 "/" 时避免重复斜杠。供下载/删除等按元数据重建 key 时使用。
func joinObjectPath(directory, fileName string) string {
	directory = strings.Trim(directory, "/")
	fileName = strings.TrimLeft(fileName, "/")
	if directory == "" {
		return fileName
	}
	return directory + "/" + fileName
}

func parseKey(key string) (folder, filename, ext string) {
	if key == "" {
		return "", "", ""
	}

	// 统一去除前导斜杠，但保留中间路径
	key = strings.TrimPrefix(key, "/")

	// 如果以 '/' 结尾，则视为目录
	if strings.HasSuffix(key, "/") {
		f := strings.TrimSuffix(key, "/")
		return f, "", ""
	}

	// 目录部分
	dir := path.Dir(key)
	if dir == "." {
		dir = ""
	}

	base := path.Base(key)

	// 处理点文件（如 .env）：当且仅当只有一个前导点且没有其他点，视为无扩展名
	if strings.HasPrefix(base, ".") && strings.Count(base, ".") == 1 {
		return dir, base, ""
	}

	// 查找最后一个点作为扩展名分隔（点在开头不算）
	idx := strings.LastIndex(base, ".")
	if idx <= 0 {
		// 无扩展名或点在首位（已处理首位点情况）
		return dir, base, ""
	}

	name := base[:idx]
	ext = strings.ToLower(base[idx+1:])

	return dir, name, ext
}

// recordFile 记录文件元数据到数据库
func (s *FileTransferService) recordFile(
	ctx context.Context,
	tenantID, userID int64,
	fileData []byte,
	sourceFileName string,
	info minio.UploadInfo,
	downloadUrl string,
) error {

	sum := sha256.Sum256(fileData)          // sha256.Sum256 返回 [32]byte
	sha256Hex := hex.EncodeToString(sum[:]) // 转为十六进制字符串

	dir, fileName, ext := parseKey(info.Key)
	//s.log.Debugf(context.Background(), "Parsed file - Dir: %s, FileName: %s, Ext: %s", dir, fileName, ext)

	saveFileName := fileName
	if ext != "" {
		saveFileName = fileName + "." + ext
	}

	if err := s.fileServiceClient.Create(ctx, &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			Provider:      trans.Ptr(storageV1.OSSProvider_MINIO),
			BucketName:    trans.Ptr(info.Bucket),
			SaveFileName:  trans.Ptr(saveFileName),
			ContentHash:   trans.Ptr(sha256Hex),
			FileDirectory: trans.Ptr(dir),
			FileName:      trans.Ptr(sourceFileName),
			Extension:     trans.Ptr(ext),
			FileGuid:      trans.Ptr(id.NewGUIDv7(false)),
			Size:          trans.Ptr(uint64(info.Size)),
			LinkUrl:       trans.Ptr(downloadUrl),
			CreatedBy:     trans.Ptr(userID),
			TenantId:      trans.Ptr(tenantID),
		},
	}); err != nil {
		s.log.Errorf(context.Background(), "Failed to create file record: %v", err)
		return err
	}
	return nil
}

// directUploadFile 直接上传文件
func (s *FileTransferService) directUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	if req.StorageObject == nil {
		return nil, storageV1.ErrorUploadFailed("unknown storageObject")
	}

	if req.GetFile() == nil {
		return nil, storageV1.ErrorUploadFailed("unknown fileData")
	}

	if req.GetMime() == "" {
		return nil, storageV1.ErrorUploadFailed("unknown mime type")
	}

	if req.GetSourceFileName() == "" {
		return nil, storageV1.ErrorUploadFailed("unknown source file name")
	}

	// H3: 文件大小校验，防 DoS / 超大文件滥用
	if int64(len(req.GetFile())) > ossutil.MaxUploadSize {
		return nil, storageV1.ErrorFileTooLarge("file size %d exceeds max upload size %d", len(req.GetFile()), ossutil.MaxUploadSize)
	}

	// 套餐 STORAGE 硬限制：租户用户上传前检查配额（当前占用+本次大小>上限拒绝；
	// fail-open：无套餐/无配额条目/计量失败放行）。平台用户（tenantId==0）不检查。
	if operator, opErr := auth.FromContext(ctx); opErr == nil && operator != nil && operator.GetTenantId() > 0 && s.usageRepo != nil {
		used, usedErr := s.usageRepo.SumStorageInTenant(ctx, operator.GetTenantId())
		if usedErr == nil {
			quotas, qErr := s.usageRepo.GetUsage(ctx, operator.GetTenantId())
			if qErr == nil {
				if qerr := checkStorageQuotaWith(quotas.GetQuotas(), used, int64(len(req.GetFile()))); qerr != nil {
					// 被拒即通知（实现方自带 24h 冷却 + 异步）：上传立刻失败进订阅名单，
					// 不必等每日水位扫描。
					if s.quotaNotifier != nil {
						if limit, lok := quotaLimitFromUsages(quotas.GetQuotas(), identityV1.PlanQuota_STORAGE); lok {
							s.quotaNotifier.NotifyQuotaRejectedAsync(ctx, operator.GetTenantId(), "STORAGE", limit, used)
						}
					}
					return nil, storageV1.ErrorFileTooLarge("plan storage quota: %v", qerr)
				}
			}
		}
	}

	// H3: 通过文件内容嗅探真实 MIME，避免信任客户端可伪造的 mime 字段
	// （防止把 text/html / 可执行文件伪装成 image/* 放进可被下载/渲染的 bucket）
	realMime, _ := ossutil.DetectFileType(req.GetFile())
	if !ossutil.IsAllowedMimeType(realMime) {
		return nil, storageV1.ErrorUnsupportedMediaType("file type %q is not allowed", realMime)
	}
	// 用真实嗅探出的类型覆盖客户端声明，防止 bucket 路由被绕过
	req.Mime = trans.Ptr(realMime)

	// H3: 校验客户端可控的 FileDirectory，拒绝 .. 等路径穿越/命名空间注入
	if !ossutil.IsFileDirectorySafe(req.GetStorageObject().GetFileDirectory()) {
		return nil, storageV1.ErrorBadRequest("invalid file directory")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// P1 修复：上传落点完全由服务端决定——桶按内容嗅探 MIME 映射、对象名服务端
	// 生成 UUID。此前客户端可指定任意 bucketName/objectName 且桶不存在会自动建桶：
	// 可覆写 backups 桶内可预测名（backup-YYYYMMDD-HHMMSS）的灾备对象、跨租户覆盖
	// 他人对象、绕过租户存储配额。
	req.StorageObject.BucketName = trans.Ptr(ossutil.ContentTypeToBucketName(req.GetMime()))
	req.StorageObject.ObjectName = trans.Ptr(
		ossutil.EnsureObjectName(
			req.GetStorageObject().GetFileDirectory(),
			req.GetSourceFileName(),
			req.GetMime(),
			req.GetFile(),
			ossutil.GenerateFileNameTypeUUID,
		),
	)

	info, storagePath, downloadUrl, err := s.mc.UploadFile(
		ctx,
		req.GetStorageObject().GetBucketName(),
		req.GetStorageObject().GetObjectName(),
		req.GetMime(),
		req.GetFile(),
	)
	if err != nil {
		return nil, err
	}

	if err = s.recordFile(
		ctx,
		operator.GetTenantId(), operator.GetUserId(),
		req.GetFile(),
		req.GetSourceFileName(),
		info, downloadUrl); err != nil {
		// H3: 元数据落库失败时记录告警。对象已入 OSS 但无 DB 记录（孤儿对象），
		// 这里不掩盖错误，让上层感知以便后续清理。
		s.log.Errorf(ctx, "upload succeeded but failed to record file metadata (orphan object %q in bucket %q): %v",
			info.Key, info.Bucket, err)
		return nil, err
	}

	// 生成签名公开访问 URL（30 天有效期）：供富文本等场景直接以 <img> 引用。
	// 签名即凭证（HMAC-SHA256），需配置 GOWIND_CRYPTO_KEY；未配置时返回空，
	// 前端编辑器将无法内嵌预览（下载仍走鉴权 API）。
	publicUrl := buildSignedMediaURL(storagePath)
	if publicUrl == "" {
		s.log.Warnf(ctx, "generate public media url failed (GOWIND_CRYPTO_KEY unset?)")
	}

	return &storageV1.UploadFileResponse{
		ObjectName: trans.Ptr(downloadUrl),
		PublicUrl:  trans.Ptr(publicUrl),
	}, err
}

// mediaURLTTL 签名图片 URL 有效期：30 天（P3 收敛，原 1 年——不可吊销的
// 长效匿名访问凭证与租户处置语义冲突）。历史富文本中的存量旧签名 URL 验签
// 规则不变、自然过期；新签发一律 30 天，富文本重存时自动刷新。
const mediaURLTTL = 30 * 24 * time.Hour

func itoa64(v int64) string {
	return strconv.FormatInt(v, 10)
}

func urlQueryEscape(s string) string {
	return url.Values{"p": {s}}.Encode()[2:]
}

// buildSignedMediaURL 把稳定存储路径（/bucket/object）签成免鉴权图片代理 URL
// （30 天 TTL，签名即凭证）。GOWIND_CRYPTO_KEY 未配置时返回空——调用方按
// "无签名可用"处理，不得回退成裸路径（裸路径过不了 ServeImageHandler 的验签）。
// BI 仪表盘缩略图的 List/Get 读侧每次响应都用它现签，30 天过期因此无害。
func buildSignedMediaURL(mediaPath string) string {
	if mediaPath == "" {
		return ""
	}
	expiresAt := time.Now().Add(mediaURLTTL).Unix()
	sig, sigErr := crypto.SignData(mediaPath + "|" + itoa64(expiresAt))
	if sigErr != nil {
		return ""
	}
	return "/admin/v1/file/image?path=" + urlQueryEscape(mediaPath) +
		"&expires=" + itoa64(expiresAt) + "&sig=" + sig
}

// resolveMediaStoragePath 从缩略图字段存的历史形态里提取稳定存储路径：
// - "/bucket/object"（我们落库的形态）原样返回；
// - "/admin/v1/file/image?path=...&expires=...&sig=..."（旧数据误存了签名 URL）
//   抽出 path 参数现签——签名 URL 30 天过期，列表里存的必须转回稳定路径；
// - http(s)/data 等外部形态原样返回（调用方按"非本仓存储"放行）；
// - 空串返回空。
func resolveMediaStoragePath(raw string) string {
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "data:") {
		return raw
	}
	if strings.HasPrefix(raw, "/admin/v1/file/image") {
		if q := strings.IndexByte(raw, '?'); q >= 0 {
			if vals, err := url.ParseQuery(raw[q+1:]); err == nil {
				if p := vals.Get("path"); p != "" {
					return p
				}
			}
		}
		return ""
	}
	return raw
}

// ServeImageHandler 签名图片代理（免鉴权，签名即凭证）：
// GET /admin/v1/file/image?path={bucket}/{object}&expires={unix}&sig={hmac}
// 签名 = HMAC-SHA256(secret, path|expires)。流式回源 MinIO。
func (s *FileTransferService) ServeImageHandler(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	mediaPath := q.Get("path")
	expiresStr := q.Get("expires")
	sig := q.Get("sig")

	if mediaPath == "" || expiresStr == "" || sig == "" {
		http.Error(w, "missing parameters", http.StatusBadRequest)
		return nil
	}
	expires, err := strconv.ParseInt(expiresStr, 10, 64)
	if err != nil || time.Now().Unix() > expires {
		http.Error(w, "url expired", http.StatusForbidden)
		return nil
	}
	if !crypto.VerifyData(mediaPath+"|"+expiresStr, sig) {
		http.Error(w, "invalid signature", http.StatusForbidden)
		return nil
	}

	// storagePath 可能带前导斜杠（JoinObjectUrl 生成形如 /bucket/object）
	mediaPath = strings.TrimPrefix(mediaPath, "/")
	parts := strings.SplitN(mediaPath, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return nil
	}

	reader, contentType, size, err := s.mc.GetObjectReader(r.Context(), parts[0], parts[1])
	if err != nil {
		http.Error(w, "object not found", http.StatusNotFound)
		return nil
	}
	defer func() { _ = reader.Close() }()

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = io.Copy(w, reader)
	return nil
}

// presignedUploadFile 预签名上传文件
func (s *FileTransferService) presignedUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	// 预签名上传路径已禁用：该路径无法在服务端可靠记录文件元数据
	// （sourceFileName/tenantId/userId/sha256 无法从 MinIO 事件通知获得，
	// 且 x-amz-meta-* 客户端可伪造）。当前业务上传统一走 directUploadFile
	// （服务端中转，已正确落库）。待有预签名直传刚需时，需引入
	// MinIO 事件通知 + 待确认表 + 回调端点 + 定时清理的完整闭环。
	_ = req
	return nil, storageV1.ErrorUploadFailed("presigned upload is not implemented, use direct upload instead")
}

// UploadFile 上传文件
func (s *FileTransferService) UploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	switch req.Source.(type) {
	case *storageV1.UploadFileRequest_File:
		return s.directUploadFile(ctx, req)

	case *storageV1.UploadFileRequest_Presign:
		return s.presignedUploadFile(ctx, req)

	default:
		return nil, storageV1.ErrorUploadFailed("unknown upload source")
	}
}

// downloadFileFromURL 从指定的 URL 下载文件内容。
// H2: 内置 SSRF 防护——scheme 白名单、解析后逐 IP 校验阻断内网、
// 自定义 DialContext 钉死 IP 防 DNS rebinding、CheckRedirect 二次校验、
// 限制响应体大小、超时。
func (s *FileTransferService) downloadFileFromURL(ctx context.Context, downloadUrl string) (*storageV1.DownloadFileResponse, error) {
	if downloadUrl == "" {
		return nil, storageV1.ErrorDownloadFailed("empty download url")
	}

	// 1. 静态校验 URL（scheme/host/userinfo）
	u, err := gonetutil.ValidateURL(downloadUrl)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("invalid download url: %s", err.Error())
	}

	// 2. 解析主机名并校验所有解析到的 IP 不在内网
	ips, err := gonetutil.LookupAndCheckHost(ctx, u.Hostname())
	if err != nil {
		return nil, storageV1.ErrorForbidden("blocked download host: %s", err.Error())
	}
	// 选第一个合法 IP 作为拨号目标（pin IP，防 DNS rebinding）
	pinnedIP := ips[0].String()

	// 3. 构造自定义 http.Client：钉死 IP、限制重定向、超时
	pinnedPort := u.Port()
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	transport := &http.Transport{
		DialContext: func(dialCtx context.Context, network, addr string) (net.Conn, error) {
			// 忽略 addr 中的解析结果，强制使用前面已校验过的 pinnedIP
			var host string
			if pinnedPort != "" {
				host = net.JoinHostPort(pinnedIP, pinnedPort)
			} else {
				// 补默认端口
				if strings.ToLower(u.Scheme) == "https" {
					host = net.JoinHostPort(pinnedIP, "443")
				} else {
					host = net.JoinHostPort(pinnedIP, "80")
				}
			}
			return dialer.DialContext(dialCtx, network, host)
		},
		// 关闭 keepalive，避免长连接复用跨越不同 URL 的拨号上下文
		DisableKeepAlives: true,
	}
	httpClient := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// 每次重定向都重新校验目标 URL 与主机
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			if _, rerr := gonetutil.ValidateURL(req.URL.String()); rerr != nil {
				return fmt.Errorf("redirect to invalid url: %w", rerr)
			}
			if _, rerr := gonetutil.LookupAndCheckHost(req.Context(), req.URL.Hostname()); rerr != nil {
				return fmt.Errorf("redirect to blocked host: %w", rerr)
			}
			return nil
		},
	}

	httpReq, err := http.NewRequestWithContext(ctx, "GET", downloadUrl, nil)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err.Error())
	}

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err.Error())
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return nil, storageV1.ErrorDownloadFailed("%s", "unexpected status: "+resp.Status)
	}

	// 4. 限制响应体大小，防 DoS
	fileData, err := io.ReadAll(io.LimitReader(resp.Body, ossutil.MaxDownloadSize+1))
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("read body failed: %s", err.Error())
	}
	if int64(len(fileData)) > ossutil.MaxDownloadSize {
		return nil, storageV1.ErrorDownloadFailed("remote file exceeds max download size %d", ossutil.MaxDownloadSize)
	}

	return &storageV1.DownloadFileResponse{
		Content: &storageV1.DownloadFileResponse_File{
			File: fileData,
		},
	}, nil
}

// DownloadFile 下载文件
func (s *FileTransferService) DownloadFile(ctx context.Context, req *storageV1.DownloadFileRequest) (*storageV1.DownloadFileResponse, error) {
	switch req.Selector.(type) {
	case *storageV1.DownloadFileRequest_FileId:
		resp, err := s.fileServiceClient.Get(ctx, &storageV1.GetFileRequest{
			QueryBy: &storageV1.GetFileRequest_Id{Id: req.GetFileId()},
		})
		if err != nil {
			return nil, storageV1.ErrorDownloadFailed("file not found")
		}

		req.Selector = &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: resp.BucketName,
				// 此前缺少目录与文件名之间的 "/" 分隔，导致拼出的 object key 形如 "dirabc.jpg" 永远 404。
				// 与 file_service.go Delete 处的拼接逻辑保持一致：dir + "/" + name；目录为空时不加前缀。
				ObjectName: trans.Ptr(joinObjectPath(resp.GetFileDirectory(), resp.GetSaveFileName())),
			},
		}

		return s.mc.DownloadFile(ctx, req)

	case *storageV1.DownloadFileRequest_StorageObject:
		// P1 修复：直取桶+键的选择器此前无任何归属校验，租户用户可读任意桶任意对象
		//（含 backups 桶的全平台灾备导出，对象名时间戳可预测）。业务文件下载一律走
		// file_id（file 表按 viewer 租户过滤）；直取桶/键收归平台管理员。
		if err := requirePlatformAdmin(ctx, s.log, "storage object download"); err != nil {
			return nil, err
		}
		return s.mc.DownloadFile(ctx, req)

	case *storageV1.DownloadFileRequest_DownloadUrl:
		// 服务端代取任意 URL（虽有内网校验但本质仍是代理原语），同样收归平台管理员。
		if err := requirePlatformAdmin(ctx, s.log, "remote url download"); err != nil {
			return nil, err
		}
		return s.downloadFileFromURL(ctx, req.GetDownloadUrl())

	default:
		return nil, storageV1.ErrorDownloadFailed("unknown download selector")
	}
}

// RegisterQuotaRejectionNotifier 装配期注入配额硬限拒绝的即时通知缝。
func (s *FileTransferService) RegisterQuotaRejectionNotifier(n QuotaRejectionNotifier) {
	s.quotaNotifier = n
}
