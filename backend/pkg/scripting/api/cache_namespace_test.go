package api

import (
	"context"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// scriptCachePattern 与 SCAN 扫描的命名空间守卫测试。
//
// 脚本缓存键/pattern 强制 script: 前缀——"*" 全量模式也只会扫到命名空间内，
// 这是脚本沙箱不能越权触碰业务 Redis 键的关键闸。

func TestScriptCachePatternGuards(t *testing.T) {
	_, err := scriptCachePattern("")
	require.Error(t, err, "空 pattern 应拒绝")

	full, err := scriptCachePattern("*")
	require.NoError(t, err)
	require.Equal(t, "script:*", full, "全量模式也应落在 script: 命名空间内")
}

// TestScriptCacheScanKeys_Namespaced SCAN 扫描只返回命名空间内的键，
// 业务键（未带 script: 前缀）不可见。
func TestScriptCacheScanKeys_Namespaced(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	ctx := context.Background()

	require.NoError(t, rdb.Set(ctx, "script:job1", "1", 0).Err())
	require.NoError(t, rdb.Set(ctx, "script:job2", "2", 0).Err())
	require.NoError(t, rdb.Set(ctx, "business:secret", "x", 0).Err(), "业务键必须先落库")

	keys, err := scriptCacheScanKeys(ctx, rdb, "*")
	require.NoError(t, err)
	require.Len(t, keys, 2, "全量扫描只应命中命名空间内两个键")
	for _, k := range keys {
		require.True(t, strings.HasPrefix(k, "script:"), "扫描结果 %q 越权出现在命名空间外", k)
	}

	// 精确 pattern
	keys, err = scriptCacheScanKeys(ctx, rdb, "job1")
	require.NoError(t, err)
	require.Equal(t, []string{"script:job1"}, keys)
}

// TestScriptCacheScanKeys_MaxKeysCap 扫描结果按 scriptCacheMaxKeys 封顶。
func TestScriptCacheScanKeys_MaxKeysCap(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	ctx := context.Background()

	for i := 0; i < scriptCacheMaxKeys+10; i++ {
		require.NoError(t, rdb.Set(ctx, "script:k"+string(rune('a'+i%26))+string(rune('0'+i/26))+string(rune('A'+i/26)), "1", 0).Err())
	}

	keys, err := scriptCacheScanKeys(ctx, rdb, "*")
	require.NoError(t, err)
	require.LessOrEqual(t, len(keys), scriptCacheMaxKeys, "扫描结果不得超过上限")
}
