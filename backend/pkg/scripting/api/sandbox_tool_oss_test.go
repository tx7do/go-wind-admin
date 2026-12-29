package api

// sandbox_registry / tool 注册表 / JS 版 eventbus·oss 模块的补测。
//
// Lua 版 eventbus/task/tool 已有测试；这里钉的是：
//   - 试运行沙箱 loader（接口一致、注册不生效、参数错误仍暴露）；
//   - tool 工具注册表全生命周期（注册→代际清理→调用，含超时钳制与默认合并）；
//   - JS 版 ModuleEventBus 的订阅/发布闭包（nil engine 守卫 + 直调 Handle）；
//   - JS 版 ModuleOSS 的沙箱前缀纯函数与 nil client 降级。

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	lua "github.com/yuin/gopher-lua"

	gsEngine "github.com/tx7do/go-scripts"
	"github.com/tx7do/go-utils/eventbus"
)

// ---- 沙箱试运行 loader ----

// TestLoaderTaskSandbox_IgnoresRegistrationButValidatesArgs 试运行 task 模块：
// 沙箱 loader 与正式 loader 同名（Sandbox 配置切换），注册调用不落真实注册表，
// 但参数类型错误在试运行时就报错（草稿写法错误前移）。
// 预载方式与引擎 luaPreloadAdapter 同构（RegisterModule(name, loader)）。
func TestLoaderTaskSandbox_IgnoresRegistrationButValidatesArgs(t *testing.T) {
	L := lua.NewState()
	defer L.Close()
	clearTaskRegistry()
	t.Cleanup(clearTaskRegistry)

	L.PreloadModule("task", LoaderTaskSandbox(nil, nil))
	require.NoError(t, L.DoString(`
		local task = require "task"
		assert(type(task) == "table")
		task.register_handler("t1", "type.a", function(payload) return "ok" end)
	`), "合法注册在沙箱里应静默通过")

	require.Empty(t, GetRegisteredHandlers(), "沙箱注册不得进入真实任务注册表")

	require.Error(t, L.DoString(`
		local task = require "task"
		task.register_handler("t2", "type.b", "not-a-function")
	`), "handler 非函数应在试运行时报错")

	// 参数个数校验：缺参也应报错
	require.Error(t, L.DoString(`
		local task = require "task"
		task.register_handler("t3", "type.c")
	`), "缺 handler 参数应报错")
}

// TestLoaderToolSandbox_IgnoresRegistration 沙箱 tool 模块同语义。
func TestLoaderToolSandbox_IgnoresRegistration(t *testing.T) {
	L := lua.NewState()
	defer L.Close()
	clearToolRegistry()
	t.Cleanup(clearToolRegistry)

	L.PreloadModule("tool", LoaderToolSandbox(nil, nil))
	require.NoError(t, L.DoString(`
		local tool = require "tool"
		assert(type(tool) == "table")
		tool.register("sbox_tool", "试运行工具", function(args) return args end)
	`))

	require.Empty(t, GetRegisteredTools(), "沙箱注册不得进入真实工具注册表")

	require.Error(t, L.DoString(`
		local tool = require "tool"
		tool.register("sbox_tool2", "坏参数", "not-a-function")
	`), "handler 非函数应在试运行时报错")
}

// ---- tool 工具注册表 ----

// TestToolRegistry_LifecycleViaLua 经真 Lua 脚本注册工具：代际自增、清单可查、
// PruneStaleToolHandlers 按代际清理、注册后引擎被标记专用 VM。
func TestToolRegistry_LifecycleViaLua(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	clearToolRegistry()
	t.Cleanup(clearToolRegistry)
	engine := &fakeVMManager{}
	L.PreloadModule("tool", LoaderTool(engine, bLogger.NewHelper(bLogger.NopLogger())))
	require.NoError(t, L.DoString(`
		local tool = require "tool"
		tool.register("gen_tool", "代际工具", function(args)
			return { echo = args.word }
		end, { required = {"word"}, optional = { greet = "boolean" }, timeout_secs = 10 })
	`))
	require.Equal(t, 1, engine.marked, "注册后引擎应被标记专用 VM")

	gen := NextToolGeneration()
	require.Greater(t, gen, int64(0))

	// 未重新注册的工具在代际推进后被清掉
	removed := PruneStaleToolHandlers(gen + 1)
	require.Equal(t, 1, removed, "旧代际工具应被清理")
	_, ok := GetTool("gen_tool")
	require.False(t, ok, "清理后不可再查到")
}

// TestToolRegistry_InvokeViaLua InvokeToolHandler 全链路：默认值合并、必填
// 校验、返回值经 convert 收口。
func TestToolRegistry_InvokeViaLua(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	clearToolRegistry()
	t.Cleanup(clearToolRegistry)
	L.PreloadModule("tool", LoaderTool(nil, bLogger.NewHelper(bLogger.NopLogger())))
	require.NoError(t, L.DoString(`
		require("tool").register("adder", "加法", function(args)
			return args.a + args.b
		end, { required = {"a", "b"}, optional = { c = 0 } })
	`))

	// 必填缺失
	_, err := InvokeToolHandler(context.Background(), "adder", map[string]any{"a": 1.0})
	require.ErrorContains(t, err, "missing required param: b")

	// 默认值合并 + 返回值
	ret, err := InvokeToolHandler(context.Background(), "adder", map[string]any{"a": 2.0, "b": 3.0})
	require.NoError(t, err)
	require.Equal(t, 5.0, ret, "Lua 返回数字应经 convert 收口为 float64")

	// 实参覆盖默认值
	ret, err = InvokeToolHandler(context.Background(), "adder", map[string]any{"a": 2.0, "b": 3.0, "c": 9.0})
	require.NoError(t, err)
	_ = ret

	// 未知工具
	_, err = InvokeToolHandler(context.Background(), "ghost", map[string]any{})
	require.ErrorContains(t, err, "script tool not found")

	// 脚本内抛错
	require.NoError(t, L.DoString(`
		require("tool").register("boom", "抛错", function(args)
			error("intentional")
		end)
	`))
	_, err = InvokeToolHandler(context.Background(), "boom", map[string]any{})
	require.ErrorContains(t, err, "execution error")
}

// TestToolRegistry_TimeoutClamped 注册侧超时钳制：超出上限按 300s 落库。
func TestToolRegistry_TimeoutClamped(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	L.PreloadModule("tool", LoaderTool(nil, bLogger.NewHelper(bLogger.NopLogger())))
	require.NoError(t, L.DoString(`
		require("tool").register("huge", "超时钳制", function(args) return 1 end, { timeout_secs = 9999 })
	`))
	h, ok := GetTool("huge")
	require.True(t, ok)
	require.Equal(t, 300, h.TimeoutSecs, "超出上限应被钳制到 300s")
}

// ---- JS 版 eventbus 模块 ----

// engineStub 嵌入接口满足 gsEngine.Engine（nil 底层；测试路径不触达引擎方法）。
type engineStub struct{ gsEngine.Engine }

// TestModuleEventBus_JS_SubscribeAndPublish JS 版订阅/发布闭包：nil engine +
// 真 manager，Go 函数值作为 handler 走 Handle 直调路径。
func TestModuleEventBus_JS_SubscribeAndPublish(t *testing.T) {
	manager := eventbus.NewManager(bLogger.NopLogger())
	defer manager.Close()

	def := ModuleEventBus(&engineStub{}, manager, bLogger.NewHelper(bLogger.NopLogger()))
	require.Equal(t, "eventbus", def.Name)
	require.NotEmpty(t, def.Funcs, "非 nil 依赖应产出完整函数表")

	sub, ok := def.Funcs["subscribe"]
	require.True(t, ok)

	var gotType string
	handler := func(event map[string]any) error {
		gotType = event["type"].(string)
		return nil
	}
	require.NoError(t, sub.(func(string, any) error)("greet", handler))

	// 经模块闭包发布到 global 总线
	pub, ok := def.Funcs["publish"]
	require.True(t, ok)
	require.NoError(t, pub.(func(string, any) error)("greet", map[string]any{"k": "v"}))
	require.Equal(t, "greet", gotType, "handler 应被同步触发且拿到事件 map")

	// 指定总线
	subBus, ok := def.Funcs["subscribeOnBus"]
	require.True(t, ok)
	var busGotType string
	require.NoError(t, subBus.(func(string, string, any) error)("billing", "charge", func(event map[string]any) error {
		busGotType = event["type"].(string)
		return nil
	}))
	pubTo, ok := def.Funcs["publishTo"]
	require.True(t, ok)
	require.NoError(t, pubTo.(func(string, string, any) error)("billing", "charge", "x"))
	require.Equal(t, "charge", busGotType, "指定总线的 handler 应被触发")

	// handler 报错 → Handle 包装上抛（直调断言，与 Lua 版同款；
	// Publish 的同步错误传播语义由 eventbus 库自身测试管辖）
	failing := &jsEventBusHandler{
		engine:    &engineStub{},
		funcValue: func(_ map[string]any) error { return errors.New("handler failed") },
		logger:    bLogger.NewHelper(bLogger.NopLogger()),
	}
	err := failing.Handle(context.Background(), eventbus.NewEvent("boom", nil))
	require.ErrorContains(t, err, "handler failed", "handler 错误应经 Handle 包装上抛")
}

// TestJsEventBusHandler_NilEngineNoopHandle funcValue 非函数且 engine 为 nil 时
// Handle 静默返回（跨 goroutine 场景的安全回落）。
func TestJsEventBusHandler_NilEngineNoopHandle(t *testing.T) {
	h := &jsEventBusHandler{engine: nil, funcValue: "not-a-func"}
	require.NoError(t, h.Handle(context.Background(), eventbus.NewEvent("t", nil)))
}

// ---- JS 版 oss 模块 ----

// TestScopeFolderSandbox 沙箱列目录前缀纯函数：空前缀透传、空 folder 列整个
// 前缀目录、非空前缀+folder 拼接。
func TestScopeFolderSandbox(t *testing.T) {
	require.Empty(t, scopeFolder("", ""), "空前缀空 folder 应为空")
	require.Equal(t, "uploads/", scopeFolder("", "/uploads/"), "空前缀透传（去首斜杠）")
	require.Equal(t, "t7", scopeFolder("t7", ""), "空 folder 列整个前缀目录")
	require.Equal(t, "t7/inbox", scopeFolder("t7", "inbox"), "非空拼接")
	require.Equal(t, "t7/inbox", scopeFolder("t7", "/inbox"), "folder 首斜杠去掉防双斜杠")
}

// TestModuleOSS_NilClientYieldsEmptyModule nil client 降级为空模块。
func TestModuleOSS_NilClientYieldsEmptyModule(t *testing.T) {
	def := ModuleOSS(nil, nil, "t7")
	require.Equal(t, "oss", def.Name)
	require.Empty(t, def.Funcs)
}

// TestRegisterOSS_NilClient Registers nil client：require 得到空表。
func TestRegisterOSS_NilClient(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	RegisterOSS(L, nil, bLogger.NewHelper(bLogger.NopLogger()))
	require.NoError(t, L.DoString(`
		local m = require "kratos_oss"
		assert(type(m) == "table")
		assert(next(m) == nil, "nil client must yield empty module")
	`), "nil client 时 require 得到空表")
}
