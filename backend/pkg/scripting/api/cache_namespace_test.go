package api

import (
	"context"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	lua "github.com/yuin/gopher-lua"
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

// TestScriptCacheTenantIsolation 验证租户命名空间与平台命名空间、以及不同租户之间完全隔离。
func TestScriptCacheTenantIsolation(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	logger := bLogger.NewHelper(bLogger.NopLogger())

	// 1. 命名空间前缀互斥：平台 key "tenant-1:secret" 与租户 1 的 "secret" 不碰撞，
	//    租户 1 与租户 12 也互不为前缀。
	pk, err := scriptCacheKeyForScope("", "tenant-1:secret")
	require.NoError(t, err)
	t1k, err := scriptCacheKeyForScope("tenant-1", "secret")
	require.NoError(t, err)
	t12k, err := scriptCacheKeyForScope("tenant-12", "secret")
	require.NoError(t, err)
	require.Equal(t, "script:tenant-1:secret", pk)
	require.Equal(t, "script_tenant:tenant-1:secret", t1k)
	require.Equal(t, "script_tenant:tenant-12:secret", t12k)
	require.NotEqual(t, pk, t1k)
	require.NotEqual(t, t1k, t12k)

	// 2. JS ModuleCache 跨租户与平台隔离
	plat := ModuleCache(rdb, logger, "").Funcs
	t1 := ModuleCache(rdb, logger, "tenant-1").Funcs
	t2 := ModuleCache(rdb, logger, "tenant-2").Funcs
	t12 := ModuleCache(rdb, logger, "tenant-12").Funcs

	setFn := func(m map[string]any) func(string, any, ...int) (bool, error) {
		return m["set"].(func(string, any, ...int) (bool, error))
	}
	getFn := func(m map[string]any) func(string) (any, error) {
		return m["get"].(func(string) (any, error))
	}
	delFn := func(m map[string]any) func(string) (bool, error) {
		return m["delete"].(func(string) (bool, error))
	}
	keysFn := func(m map[string]any) func(string) ([]string, error) {
		return m["keys"].(func(string) ([]string, error))
	}

	_, err = setFn(plat)("secret", "platform-val")
	require.NoError(t, err)
	_, err = setFn(plat)("tenant-1:secret", "platform-val-prefixed")
	require.NoError(t, err)
	_, err = setFn(t1)("secret", "t1-val")
	require.NoError(t, err)
	_, err = setFn(t2)("secret", "t2-val")
	require.NoError(t, err)
	_, err = setFn(t12)("secret", "t12-val")
	require.NoError(t, err)

	got, err := getFn(t1)("secret")
	require.NoError(t, err)
	require.Equal(t, "t1-val", got)

	got, err = getFn(t2)("secret")
	require.NoError(t, err)
	require.Equal(t, "t2-val", got)

	got, err = getFn(plat)("secret")
	require.NoError(t, err)
	require.Equal(t, "platform-val", got)

	got, err = getFn(plat)("tenant-1:secret")
	require.NoError(t, err)
	require.Equal(t, "platform-val-prefixed", got)

	// 租户 1 删除 secret 不影响平台与租户 2 / 租户 12
	_, err = delFn(t1)("secret")
	require.NoError(t, err)
	got, err = getFn(t1)("secret")
	require.NoError(t, err)
	require.Nil(t, got)
	got, err = getFn(t2)("secret")
	require.NoError(t, err)
	require.Equal(t, "t2-val", got)
	got, err = getFn(plat)("secret")
	require.NoError(t, err)
	require.Equal(t, "platform-val", got)

	// 租户 1 的 keys("*") 只返回 tenant-1 命名空间，看不到平台和租户 2 / 12
	_, err = setFn(t1)("own", "v")
	require.NoError(t, err)
	t1Keys, err := keysFn(t1)("*")
	require.NoError(t, err)
	require.Equal(t, []string{"script_tenant:tenant-1:own"}, t1Keys)

	platKeys, err := keysFn(plat)("*")
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"script:secret", "script:tenant-1:secret"}, platKeys)

	// 3. Lua LoaderCache 跨租户与平台隔离
	newLua := func(scope string) *lua.LState {
		L := lua.NewState()
		t.Cleanup(L.Close)
		L.PreloadModule("kratos_cache", LoaderCache(rdb, logger, scope))
		return L
	}

	L1 := newLua("tenant-1")
	require.NoError(t, L1.DoString(`
		local cache = require("kratos_cache")
		assert(cache.set("lua_key", "lua-t1") == true)
		assert(cache.get("lua_key") == "lua-t1")
		assert(cache.get("secret") == nil)
	`))

	L2 := newLua("tenant-2")
	require.NoError(t, L2.DoString(`
		local cache = require("kratos_cache")
		assert(cache.get("lua_key") == nil)
		local keys = cache.keys("*")
		for _, k in ipairs(keys) do
			assert(string.sub(k, 1, 23) == "script_tenant:tenant-2:", "unexpected key: " .. k)
		end
	`))
}
