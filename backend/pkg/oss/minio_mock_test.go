package oss

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	storageV1 "go-wind-admin/api/gen/go/storage/service/v1"
)

type fakeS3Object struct {
	data        []byte
	contentType string
	modTime     time.Time
}

type fakeS3Server struct {
	mu      sync.Mutex
	buckets map[string]bool
	objects map[string]fakeS3Object
	server  *httptest.Server
}

func newFakeS3Server(t *testing.T) (*fakeS3Server, *MinIOClient) {
	t.Helper()
	f := &fakeS3Server{
		buckets: map[string]bool{},
		objects: map[string]fakeS3Object{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)

	u, err := url.Parse(f.server.URL)
	require.NoError(t, err)

	cli := NewMinIoClient(&conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:     u.Host,
				UploadHost:   u.Host,
				DownloadHost: u.Host,
				AccessKey:    "test-ak",
				SecretKey:    "test-sk",
				UseSsl:       false,
			},
		},
	}, bLogger.NopLogger())
	return f, cli
}

func decodeAWSChunked(raw []byte) []byte {
	var out bytes.Buffer
	br := bufio.NewReader(bytes.NewReader(raw))
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		if idx := strings.IndexByte(line, ';'); idx >= 0 {
			line = line[:idx]
		}
		n, err := strconv.ParseInt(line, 16, 64)
		if err != nil || n == 0 {
			break
		}
		chunk := make([]byte, n)
		if _, err := io.ReadFull(br, chunk); err != nil {
			break
		}
		out.Write(chunk)
		_, _ = br.ReadString('\n') // consume trailing CRLF
	}
	return out.Bytes()
}

func (f *fakeS3Server) serve(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/")
	parts := strings.SplitN(trimmed, "/", 2)
	bucket := parts[0]
	key := ""
	if len(parts) == 2 {
		key = parts[1]
	}

	if r.URL.Query().Has("location") {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if key == "" {
		switch r.Method {
		case http.MethodHead:
			if !f.buckets[bucket] {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		case http.MethodPut:
			f.buckets[bucket] = true
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			if r.URL.Query().Get("list-type") == "2" {
				prefix := r.URL.Query().Get("prefix")
				var b strings.Builder
				b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><ListBucketResult><Name>`)
				b.WriteString(bucket)
				b.WriteString(`</Name><IsTruncated>false</IsTruncated>`)
				for k, obj := range f.objects {
					if !strings.HasPrefix(k, bucket+"/") {
						continue
					}
					objKey := strings.TrimPrefix(k, bucket+"/")
					if prefix != "" && !strings.HasPrefix(objKey, prefix) {
						continue
					}
					fmt.Fprintf(&b, `<Contents><Key>%s</Key><Size>%d</Size><ETag>"abc"</ETag><LastModified>%s</LastModified></Contents>`,
						objKey, len(obj.data), obj.modTime.UTC().Format(time.RFC3339))
				}
				b.WriteString(`</ListBucketResult>`)
				w.Header().Set("Content-Type", "application/xml")
				_, _ = io.WriteString(w, b.String())
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return
	}

	fullKey := bucket + "/" + key
	switch r.Method {
	case http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		if strings.HasPrefix(r.Header.Get("X-Amz-Content-Sha256"), "STREAMING-") {
			body = decodeAWSChunked(body)
		}
		ct := r.Header.Get("Content-Type")
		f.buckets[bucket] = true
		f.objects[fullKey] = fakeS3Object{
			data:        body,
			contentType: ct,
			modTime:     time.Now().UTC(),
		}
		w.Header().Set("ETag", `"deadbeef"`)
		w.WriteHeader(http.StatusOK)
	case http.MethodHead, http.MethodGet:
		obj, ok := f.objects[fullKey]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if obj.contentType != "" {
			w.Header().Set("Content-Type", obj.contentType)
		}
		w.Header().Set("ETag", `"deadbeef"`)
		w.Header().Set("Last-Modified", obj.modTime.UTC().Format(http.TimeFormat))
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(obj.data)))
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(obj.data)
		}
	case http.MethodDelete:
		delete(f.objects, fullKey)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func TestMinIOClient_BucketAndCRUD(t *testing.T) {
	ctx := t.Context()
	f, cli := newFakeS3Server(t)
	require.NotNil(t, cli.GetClient())

	exists, err := cli.BucketExists(ctx, "docs")
	require.NoError(t, err)
	require.False(t, exists)

	require.NoError(t, cli.EnsureBucketExists(ctx, "docs"))
	exists, err = cli.BucketExists(ctx, "docs")
	require.NoError(t, err)
	require.True(t, exists)
	require.NoError(t, cli.EnsureBucketExists(ctx, "docs"))

	// Upload empty content fails
	_, _, _, err = cli.UploadFile(ctx, "docs", "empty.txt", "text/plain", nil)
	require.Error(t, err)

	// Upload valid file
	info, storagePath, downloadUrl, err := cli.UploadFile(ctx, "docs", "hello.txt", "text/plain", []byte("hello world"))
	require.NoError(t, err)
	require.Equal(t, "hello.txt", info.Key)
	require.Contains(t, storagePath, "docs/hello.txt")
	require.Contains(t, downloadUrl, "docs/hello.txt")

	// Upload with auto-detected bucket/name/mime
	_, _, _, err = cli.UploadFile(ctx, "", "", "", []byte("auto detected text payload"))
	require.NoError(t, err)

	// List files
	listResp, err := cli.ListFile(ctx, &storageV1.ListOssFileRequest{
		BucketName: trans.Ptr("docs"),
		Folder:     trans.Ptr("hello"),
		Recursive:  trans.Ptr(true),
	})
	require.NoError(t, err)
	require.Contains(t, listResp.Files, "hello.txt")

	// GetObjectReader
	reader, ct, size, err := cli.GetObjectReader(ctx, "docs", "hello.txt")
	require.NoError(t, err)
	defer reader.Close()
	body, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, "hello world", string(body))
	require.Equal(t, "text/plain", ct)
	require.Equal(t, int64(11), size)

	// GetObjectReader missing content-type falls back to DefaultContentType
	f.mu.Lock()
	f.objects["docs/noct.bin"] = fakeS3Object{data: []byte("raw"), modTime: time.Now().UTC()}
	f.mu.Unlock()
	r2, ct2, _, err := cli.GetObjectReader(ctx, "docs", "noct.bin")
	require.NoError(t, err)
	_ = r2.Close()
	require.Equal(t, DefaultContentType, ct2)

	// GetObjectReader missing object errors
	_, _, _, err = cli.GetObjectReader(ctx, "docs", "missing.bin")
	require.Error(t, err)

	// DeleteFile validation and delete
	require.Error(t, cli.DeleteFile(ctx, "", "hello.txt"))
	require.Error(t, cli.DeleteFile(ctx, "docs", ""))
	require.NoError(t, cli.DeleteFile(ctx, "docs", "hello.txt"))
}

func TestMinIOClient_PresignedAndDownload(t *testing.T) {
	ctx := t.Context()
	_, cli := newFakeS3Server(t)

	// Presigned PUT
	putResp, err := cli.GetUploadPresignedUrl(ctx, &storageV1.GetUploadPresignedUrlRequest{
		Method:        storageV1.GetUploadPresignedUrlRequest_Put,
		ContentType:   trans.String("image/png"),
		BucketName:    trans.String("images"),
		FileDirectory: trans.String("2026"),
		FileName:      trans.String("pic.png"),
		ExpireSeconds: trans.Int32(120),
	})
	require.NoError(t, err)
	require.NotEmpty(t, putResp.UploadUrl)
	require.NotEmpty(t, putResp.DownloadUrl)

	// Presigned POST (default bucket)
	postResp, err := cli.GetUploadPresignedUrl(ctx, &storageV1.GetUploadPresignedUrlRequest{
		Method:      storageV1.GetUploadPresignedUrlRequest_Post,
		ContentType: trans.String("image/jpeg"),
		FileName:    trans.String("pic.jpg"),
	})
	require.NoError(t, err)
	require.NotEmpty(t, postResp.UploadUrl)
	require.NotEmpty(t, postResp.FormData)

	// Upload fixture for download tests
	_, _, _, err = cli.UploadFile(ctx, "images", "pic.png", "image/png", []byte("png-bytes"))
	require.NoError(t, err)

	// GetDownloadUrl direct
	dlInfo, err := cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("pic.png"),
			},
		},
		PreferPresignedUrl: trans.Ptr(false),
	})
	require.NoError(t, err)
	require.Equal(t, []byte("png-bytes"), dlInfo.GetFile())
	require.Equal(t, "image/png", dlInfo.GetMime())

	// GetDownloadUrl direct with AcceptMime
	dlInfo2, err := cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("pic.png"),
			},
		},
		AcceptMime: trans.Ptr("application/custom"),
	})
	require.NoError(t, err)
	require.Equal(t, "application/custom", dlInfo2.GetMime())

	// GetDownloadUrl presigned
	dlInfo3, err := cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("pic.png"),
			},
		},
		PreferPresignedUrl:   trans.Ptr(true),
		PresignExpireSeconds: trans.Int32(60),
	})
	require.NoError(t, err)
	require.NotEmpty(t, dlInfo3.GetDownloadUrl())

	// GetDownloadUrl FileId / invalid selector
	_, err = cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{
		Selector: &storageV1.GetDownloadInfoRequest_FileId{FileId: 1},
	})
	require.Error(t, err)
	_, err = cli.GetDownloadUrl(ctx, &storageV1.GetDownloadInfoRequest{})
	require.Error(t, err)

	// DownloadFile direct
	dlFile, err := cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("pic.png"),
			},
		},
		PreferPresignedUrl: trans.Ptr(false),
	})
	require.NoError(t, err)
	require.Equal(t, []byte("png-bytes"), dlFile.GetFile())

	// DownloadFile presigned
	dlFile2, err := cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: trans.Ptr("images"),
				ObjectName: trans.Ptr("pic.png"),
			},
		},
		PreferPresignedUrl:   trans.Ptr(true),
		PresignExpireSeconds: trans.Int32(60),
	})
	require.NoError(t, err)
	require.NotEmpty(t, dlFile2.GetDownloadUrl())

	// DownloadFile FileId / invalid selector
	_, err = cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	require.Error(t, err)
	_, err = cli.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	require.Error(t, err)
}
