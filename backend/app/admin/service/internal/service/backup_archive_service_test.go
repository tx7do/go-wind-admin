package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/kratos-bootstrap/logger"

	taskV1 "go-wind-admin/api/gen/go/task/service/v1"
)

type fakeBackupArchiveStore struct {
	objs    map[string]backupArchiveObject
	bodies  map[string][]byte
	removed []string
}

func newFakeBackupArchiveStore() *fakeBackupArchiveStore {
	return &fakeBackupArchiveStore{
		objs:   make(map[string]backupArchiveObject),
		bodies: make(map[string][]byte),
	}
}

func (f *fakeBackupArchiveStore) put(key string, modified time.Time, body []byte) {
	f.objs[key] = backupArchiveObject{
		Key:          key,
		Size:         int64(len(body)),
		ContentType:  "application/gzip",
		LastModified: modified,
		ETag:         "etag-" + key,
	}
	f.bodies[key] = body
}

func (f *fakeBackupArchiveStore) listObjects(_ context.Context, _ string) ([]backupArchiveObject, error) {
	out := make([]backupArchiveObject, 0, len(f.objs))
	for _, obj := range f.objs {
		out = append(out, obj)
	}
	return out, nil
}

func (f *fakeBackupArchiveStore) getObject(_ context.Context, _, key string) (io.ReadCloser, backupArchiveObject, error) {
	obj, ok := f.objs[key]
	if !ok {
		return nil, backupArchiveObject{}, io.EOF
	}
	return io.NopCloser(bytes.NewReader(f.bodies[key])), obj, nil
}

func (f *fakeBackupArchiveStore) removeObject(_ context.Context, _, key string) error {
	delete(f.objs, key)
	delete(f.bodies, key)
	f.removed = append(f.removed, key)
	return nil
}

func makeValidBackupGzip(t *testing.T, includeAll bool) []byte {
	t.Helper()
	data := map[string]any{
		"tenants":     []map[string]any{{"id": 1}},
		"users":       []map[string]any{{"id": 1}, {"id": 2}},
		"roles":       []map[string]any{},
		"permissions": []map[string]any{},
		"memberships": []map[string]any{},
		"org_units":   []map[string]any{},
		"positions":   []map[string]any{},
	}
	if includeAll {
		data["menus"] = []map[string]any{{"id": 10}}
	}
	raw, err := json.Marshal(map[string]any{
		"_meta": map[string]any{
			"exportedAt": "2026-12-30T01:00:00Z",
			"name":       "nightly",
			"tables":     backupCoreTables,
		},
		"data": data,
	})
	require.NoError(t, err)

	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, err = gw.Write(raw)
	require.NoError(t, err)
	require.NoError(t, gw.Close())
	return buf.Bytes()
}

func TestValidateBackupObjectKey(t *testing.T) {
	require.NoError(t, validateBackupObjectKey("admin/2026/12/30/backup-20261230-010000.json.gz"))
	require.NoError(t, validateBackupObjectKey("admin/manual-test.json.gz"))

	for _, bad := range []string{
		"",
		"test-010000.json.gz",       // CMS / 无项目域前缀
		"cms/2026/12/30/a.json.gz",  // 其他项目域
		"/admin/leading/slash.json.gz",
		"admin/2026/../secret.json.gz",
		"admin/2026\\windows.json.gz",
		"admin/2026/12/30/data.sql",
		"admin/2026/12/30/null\x00.json.gz",
		"admin/2026//empty.json.gz",
	} {
		require.Error(t, validateBackupObjectKey(bad), "should reject %q", bad)
	}
}

func TestBackupArchiveService_ListAndProtectLatestDelete(t *testing.T) {
	store := newFakeBackupArchiveStore()
	now := time.Now().UTC()
	store.put("admin/2026/12/29/old.json.gz", now.Add(-24*time.Hour), makeValidBackupGzip(t, true))
	store.put("admin/2026/12/30/new.json.gz", now, makeValidBackupGzip(t, true))
	// Other project's backup (CMS) must NOT appear in admin list or be deletable
	store.put("test-010000.json.gz", now.Add(time.Minute), makeValidBackupGzip(t, true))
	store.put("cms/2026/12/30/cms.json.gz", now.Add(time.Minute), makeValidBackupGzip(t, true))
	// Non-backup junk file should be ignored by List
	store.put("admin/2026/12/30/readme.txt", now, []byte("ignore"))

	svc := &BackupArchiveService{
		store: store,
		log:   logger.NewHelper(logger.NopLogger()),
	}

	// Non-admin ctx & tenant admin ctx must both be denied
	_, err := svc.ListBackupArchives(context.Background(), &taskV1.ListBackupArchivesRequest{})
	require.Error(t, err)
	_, err = svc.ListBackupArchives(tenantAdminCtx(), &taskV1.ListBackupArchivesRequest{})
	require.Error(t, err)

	ctx := platformAdminCtx(1)
	listResp, err := svc.ListBackupArchives(ctx, &taskV1.ListBackupArchivesRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.Items, 2)
	require.Equal(t, int32(2), listResp.Summary.TotalCount)
	require.Equal(t, "admin/2026/12/30/new.json.gz", listResp.Items[0].Key)
	require.True(t, listResp.Items[0].IsLatest)
	require.False(t, listResp.Items[1].IsLatest)

	// Cross-project delete must be rejected
	_, err = svc.DeleteBackupArchive(ctx, &taskV1.DeleteBackupArchiveRequest{Key: "test-010000.json.gz"})
	require.Error(t, err)
	require.Empty(t, store.removed)

	// Deleting the latest backup must fail (409 Conflict)
	_, err = svc.DeleteBackupArchive(ctx, &taskV1.DeleteBackupArchiveRequest{Key: "admin/2026/12/30/new.json.gz"})
	require.Error(t, err)
	require.Empty(t, store.removed)

	// Deleting an older backup succeeds
	_, err = svc.DeleteBackupArchive(ctx, &taskV1.DeleteBackupArchiveRequest{Key: "admin/2026/12/29/old.json.gz"})
	require.NoError(t, err)
	require.Equal(t, []string{"admin/2026/12/29/old.json.gz"}, store.removed)
}

func TestVerifyBackupStream(t *testing.T) {
	validBytes := makeValidBackupGzip(t, true)
	res := verifyBackupStream("2026/12/30/ok.json.gz", bytes.NewReader(validBytes), int64(len(validBytes)))
	require.True(t, res.Valid)
	require.NotEmpty(t, res.Sha256)
	require.Equal(t, "nightly", res.BackupName)
	require.Empty(t, res.MissingTables)
	require.Len(t, res.Tables, len(backupCoreTables))

	missingBytes := makeValidBackupGzip(t, false)
	resMissing := verifyBackupStream("2026/12/30/missing.json.gz", bytes.NewReader(missingBytes), int64(len(missingBytes)))
	require.False(t, resMissing.Valid)
	require.Equal(t, []string{"menus"}, resMissing.MissingTables)

	resCorrupt := verifyBackupStream("2026/12/30/bad.json.gz", bytes.NewReader([]byte("not gzip")), 8)
	require.False(t, resCorrupt.Valid)
	require.Contains(t, resCorrupt.ErrorMessage, "gzip")
}
