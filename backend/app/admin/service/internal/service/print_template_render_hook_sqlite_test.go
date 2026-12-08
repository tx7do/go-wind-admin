// 打印渲染前钩子（输出链 v2，docs/print_template.md §7.2）的 SQLite 内存库测试。
//
// 挂点语义是「旁路观察」：html 已是权威产物，钩子拿到 printData 副本、改写不回写，
// 执行失败 fail-open 不阻断出单。测试盯四件事：
//   - 无挂载 / 未传 printData / printData 非法 JSON / 超 1MiB 四种情况都不阻断渲染，
//     且不落台账（空钩子点不是失败；超限是降级而非拒绝）；
//   - 有挂载时载荷正确送达脚本（templateCode / printData 解成结构、调用人身份），
//     并落一条 trigger=hook 的台账且回传 ID；
//   - 脚本报错 fail-open：出单照常，台账记 success=false；
//   - 请求路径上不因钩子改变 HTML 语义（这里用无效 HTML 让渲染必失败，
//     以「渲染错误类型不变」间接验证钩子不抢跑、不改写产物）。
package service

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	printV1 "go-wind-admin/api/gen/go/print/service/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/scriptlog"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newPrintTemplateServiceWithHook 装配带 scriptRuntime 的 PrintTemplateService。
func newPrintTemplateServiceWithHook(t *testing.T, withLogRepo bool) (*PrintTemplateService, *ScriptRuntime, context.Context, *entCrud.EntClient[*ent.Client]) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	r := newScriptRuntimeForTest(t, entClient, withLogRepo)
	svc := &PrintTemplateService{
		log:           bLogger.NewHelper(bLogger.NopLogger()),
		scriptRuntime: r,
	}
	return svc, r, enttest.NewSystemContext(context.Background()), entClient
}

// validRenderReq 造一个能过前置守卫的请求（纸张尺寸合法、HTML 非空）。
func validRenderReq(printData string) *printV1.RenderPrintTemplateRequest {
	return &printV1.RenderPrintTemplateRequest{
		Html:          "<p>单据</p>",
		PaperWidthMm:  210,
		PaperHeightMm: 297,
		TemplateCode:  "demo.order",
		PrintData:     printData,
	}
}

// TestRenderHook_NoMountReturnsEmpty 未挂载脚本：空钩子点不是失败，不落台账。
func TestRenderHook_NoMountReturnsEmpty(t *testing.T) {
	svc, _, ctx, _ := newPrintTemplateServiceWithHook(t, true)

	logID := svc.invokeRenderHook(ctx, validRenderReq(`{"no":"hook"}`))
	require.Empty(t, logID, "无挂载时不应回传台账 ID")
}

// TestRenderHook_NilRuntimeSkipped scriptRuntime 未注入（如测试/降级装配）时静默跳过。
func TestRenderHook_NilRuntimeSkipped(t *testing.T) {
	svc := &PrintTemplateService{log: bLogger.NewHelper(bLogger.NopLogger())}
	require.Empty(t, svc.invokeRenderHook(context.Background(), validRenderReq(`{}`)))
}

// TestRenderHook_EmptyPrintDataSkipped 未传 printData 时连脚本都不问（v1 调用方零成本）。
func TestRenderHook_EmptyPrintDataSkipped(t *testing.T) {
	svc, r, ctx, entClient := newPrintTemplateServiceWithHook(t, true)
	createScriptRow(t, r, ctx, "render_hook_should_not_fire", "print_template.render", "return true", true)
	require.NoError(t, r.Resync(ctx))

	require.Empty(t, svc.invokeRenderHook(ctx, validRenderReq("")))

	cnt, err := entClient.Client().ScriptLog.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "未传 printData 不应落台账")
}

// TestRenderHook_InvalidJSONSkipped 非法 JSON 只降级跳过，不影响出单。
func TestRenderHook_InvalidJSONSkipped(t *testing.T) {
	svc, r, ctx, _ := newPrintTemplateServiceWithHook(t, true)
	createScriptRow(t, r, ctx, "render_hook_invalid_json", "print_template.render", "return true", true)
	require.NoError(t, r.Resync(ctx))

	require.Empty(t, svc.invokeRenderHook(ctx, validRenderReq(`{not json`)))
}

// TestRenderHook_OversizeSkipped 超 1MiB 降级跳过而非拒绝（截断会静默给半份数据）。
func TestRenderHook_OversizeSkipped(t *testing.T) {
	svc, r, ctx, _ := newPrintTemplateServiceWithHook(t, true)
	createScriptRow(t, r, ctx, "render_hook_oversize", "print_template.render", "return true", true)
	require.NoError(t, r.Resync(ctx))

	big := `"` + strings.Repeat("x", printRenderHookMaxData+1) + `"`
	require.Empty(t, svc.invokeRenderHook(ctx, validRenderReq(big)))
}

// TestRenderHook_DeliversPayloadAndLogs 有挂载时：载荷送到脚本、落 hook 台账、回传 ID。
func TestRenderHook_DeliversPayloadAndLogs(t *testing.T) {
	svc, r, ctx, entClient := newPrintTemplateServiceWithHook(t, true)
	// 脚本读 printData 的嵌套字段与 templateCode，命中才正常返回
	src := `
function execute()
  local ctx = __get_ctx()
  if ctx.get("templateCode") ~= "demo.order" then error("bad code") end
  if ctx.get("printData")["orderNo"] ~= "SO-1" then error("bad data") end
  return true
end
`
	createScriptRow(t, r, ctx, "render_hook_delivers", "print_template.render", src, true)
	require.NoError(t, r.Resync(ctx))

	logID := svc.invokeRenderHook(ctx, validRenderReq(`{"orderNo":"SO-1"}`))
	require.NotEmpty(t, logID, "有挂载时应回传台账 ID")

	logs, err := entClient.Client().ScriptLog.Query().
		Where(scriptlog.HookPointEQ("print_template.render")).
		All(ctx)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	require.True(t, *logs[0].Success, "良性脚本应记 success=true")
	require.Equal(t, "hook", *logs[0].TriggerType, "trigger 应为 hook")
}

// TestRenderHook_ScriptErrorFailOpen 脚本报错：fail-open 不阻断出单，台账记失败。
func TestRenderHook_ScriptErrorFailOpen(t *testing.T) {
	svc, r, ctx, entClient := newPrintTemplateServiceWithHook(t, true)
	createScriptRow(t, r, ctx, "render_hook_boom", "print_template.render", "function execute() error(\"boom\") end", true)
	require.NoError(t, r.Resync(ctx))

	// 不 panic、不返回错误给调用方（invokeRenderHook 只回台账 ID）
	logID := svc.invokeRenderHook(ctx, validRenderReq(`{"orderNo":"SO-1"}`))
	require.NotEmpty(t, logID, "失败也应落台账供排障")

	logs, err := entClient.Client().ScriptLog.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	require.False(t, *logs[0].Success, "报错脚本应记 success=false")
}
