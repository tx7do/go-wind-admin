package data

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// cascadedFromParent 刻意不进 deleteFns 的子表：行随父行 OnDelete Cascade 删除，
// 值为父行实体（父行本身必须在 deleteFns 里，下方测试会校验）。新增此类表时
// 把表名加进来并注明父行，否则完整性比对会报"缺表"。
var cascadedFromParent = map[string]string{
	"AiAgentRevision": "AiAgentApp", // revisions edge OnDelete Cascade（ai_agent_app.go）
}

// TestTenantCleanupCoversAllTenantTables 源扫描守卫：CleanupTenantData 的
// deleteFns 必须覆盖**全部**带 tenant_id 的 ent 实体，漏一张 = 该表数据跨租户
// 残留。期望全集不手工维护——直接从 ent 生成包动态推导：这套清单曾经两次静默
// 漂移（套餐清理欠账少删 4 张；AI/BI/打印落地时涨到 14 张没跟；工作流/通知/
// 请假落地又漏 8 张），根因都是"ent 生成码变了、手工清单没人同步"。现在新增
// 带 tenant_id 的表只要忘了补 deleteFns，本测试立即红。功能语义（删数据/保租户/
// 置 OFF/不误删他租户）由 TestTenantUsageRepoSqlite_CleanupTenantData 覆盖；
// WorkflowToken 这类不带租户谓词、纯随实例级联的表不在口径内。
func TestTenantCleanupCoversAllTenantTables(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok, "runtime.Caller 应能取到本测试文件路径")
	dataDir := filepath.Dir(thisFile)
	src, err := os.ReadFile(filepath.Join(dataDir, "tenant_usage_repo.go"))
	require.NoError(t, err, "应能读取 tenant_usage_repo.go 源码")

	re := regexp.MustCompile(`tx\.(\w+)\.Delete\(\)`)
	matches := re.FindAllStringSubmatch(string(src), -1)
	require.NotEmpty(t, matches, "应能在源码中匹配到 tx.<X>.Delete() 调用")

	got := make([]string, 0, len(matches))
	for _, m := range matches {
		got = append(got, m[1])
	}
	sort.Strings(got)
	got = uniqueStrings(got)

	derived := deriveTenantEntitiesFromEnt(t, dataDir)
	want := make([]string, 0, len(derived))
	for _, entity := range derived {
		if _, cascaded := cascadedFromParent[entity]; cascaded {
			continue
		}
		want = append(want, entity)
	}
	for entity, parent := range cascadedFromParent {
		require.Contains(t, got, parent,
			"级联子表 %s 的父行 %s 必须在 deleteFns 里直接按租户删", entity, parent)
	}

	require.ElementsMatch(t, want, got,
		"CleanupTenantData 的删表清单与 ent 带 tenant_id 实体全集不一致——"+
			"新表要么进 deleteFns（直接按租户删），要么进 cascadedFromParent（父行级联兜底）")
}

// deriveTenantEntitiesFromEnt 扫描 ent 生成包目录：凡 where.go 带 TenantIDEQ
// 谓词的包即"带租户实体"，实体 Go 名从其 predicate.<Name> 引用提取——目录名
// 全小写无法还原 AiAgentApp/DictEntryI18n 这类驼峰，不能从目录名推。
func deriveTenantEntitiesFromEnt(t *testing.T, dataDir string) []string {
	t.Helper()
	entDir := filepath.Join(dataDir, "ent")
	entries, err := os.ReadDir(entDir)
	require.NoError(t, err, "应能读取 ent 生成包目录")

	reName := regexp.MustCompile(`predicate\.(\w+)`)
	out := make(map[string]struct{})
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		whereSrc, err := os.ReadFile(filepath.Join(entDir, e.Name(), "where.go"))
		if err != nil {
			continue // 非实体包（predicate/migrate/enttest/hook…）无 where.go
		}
		if !strings.Contains(string(whereSrc), "func TenantIDEQ") {
			continue // 不带租户谓词的实体（WorkflowToken 等纯级联表）
		}
		m := reName.FindStringSubmatch(string(whereSrc))
		require.NotNil(t, m, "ent/%s/where.go 带 TenantIDEQ 却无 predicate.<Entity> 引用", e.Name())
		out[m[1]] = struct{}{}
	}
	require.NotEmpty(t, out, "ent 里应能推导出带租户实体全集")
	names := make([]string, 0, len(out))
	for name := range out {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func uniqueStrings(in []string) []string {
	out := in[:0]
	var prev string
	for i, s := range in {
		if i == 0 || s != prev {
			out = append(out, s)
		}
		prev = s
	}
	return out
}
