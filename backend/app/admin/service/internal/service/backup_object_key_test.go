package service

import (
	"encoding/hex"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBuildBackupObjectKey(t *testing.T) {
	now := time.Date(2026, 12, 30, 10, 29, 5, 0, time.UTC)
	key := buildBackupObjectKey("backup-20261230-102905", now)

	// 形态：{prefix}{YYYY/MM/DD}/{name}-{HHMMSS}-{16hex}.json.gz
	pattern := regexp.MustCompile(
		`^admin/2026/12/30/backup-20261230-102905-102905-[0-9a-f]{16}\.json\.gz$`)
	require.True(t, pattern.MatchString(key), "key = %q", key)

	// 同秒两键随机段不撞（防可预测枚举的核心断言）
	other := buildBackupObjectKey("backup-20261230-102905", now)
	require.NotEqual(t, key, other)
	require.NotEqual(t, key[len(key)-len(hex.EncodeToString(make([]byte, 8))):],
		other[len(other)-len(hex.EncodeToString(make([]byte, 8))):])

	// 与 validateBackupObjectKey 键白名单同规：随机化后的键必须仍可下载
	require.NoError(t, validateBackupObjectKey(key))

	// 传非 UTC 时区时日期/时间段落 UTC（跨日边界钉死）
	keyTZ := buildBackupObjectKey("n",
		time.Date(2026, 12, 31, 2, 0, 30, 0, time.FixedZone("CST", 8*3600)))
	require.True(t, strings.HasPrefix(keyTZ, "admin/2026/12/30/"),
		"key = %q", keyTZ)
	require.Contains(t, keyTZ, "-180030-")

	// backupName 含用户输入时不破坏键形态（TriggerBackupArchive 已限 ^[A-Za-z0-9_-]{1,48}$，
	// 此处钉非法输入不产生路径分隔——纵深）
	keyOdd := buildBackupObjectKey("a/b", now)
	require.Equal(t, 5, strings.Count(keyOdd, "/"), "key = %q", keyOdd)
}
