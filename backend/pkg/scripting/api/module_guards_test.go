package api

// ModuleEventBus / RegisterAI 装配守卫测试（nil 依赖 → 空模块语义）。
//
// eventbus/AI 模块的功能面在 eventbus_gaps_test.go 与 Lua 沙箱测试里覆盖；
// 这里钉的是"依赖未注入时模块降级为空表、require 不炸"的装配契约——
// 生产按配置选装，脚本 require 一个未装配模块是常态路径而非异常路径。

import (
	"testing"

	"github.com/stretchr/testify/require"
	lua "github.com/yuin/gopher-lua"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

)

// TestModuleEventBus_NilDepsYieldsEmptyModule eng/manager 任一为 nil 时返回
// 空模块（Name 保留、Funcs 空）——脚本 require 得到空表而非运行时 panic。
func TestModuleEventBus_NilDepsYieldsEmptyModule(t *testing.T) {
	def := ModuleEventBus(nil, nil, bLogger.NewHelper(bLogger.NopLogger()))
	require.Equal(t, "eventbus", def.Name)
	require.Empty(t, def.Funcs, "nil 依赖必须产出空函数表")

	// manager 为 nil 的独立分支（eng 非 nil 需要 stub 实现 8 个方法，
	// guard 在第一行就短路，不值得为它搭桩——eng nil + manager nil 已覆盖守卫）。
	def = ModuleEventBus(nil, nil, nil)
	require.Equal(t, "eventbus", def.Name)
	require.Empty(t, def.Funcs)
}

// TestRegisterAI_NilCompleterRequireEmptyModule completer 为 nil 时
// require("kratos_ai") 得到空表（未配置 AI provider 的部署是常态）。
func TestRegisterAI_NilCompleterRequireEmptyModule(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	RegisterAI(L, nil, bLogger.NewHelper(bLogger.NopLogger()))

	require.NoError(t, L.DoString(`
		local m = require "kratos_ai"
		assert(type(m) == "table", "ai module should be a table")
		assert(m.chat == nil, "nil completer must not expose chat")
	`), "nil completer 时 require 得到空表且不暴露 chat")
}

// TestLoaderAI_NilCompleterPushesEmptyTable LoaderAI 的 nil 分支直接压空表。
func TestLoaderAI_NilCompleterPushesEmptyTable(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	loader := LoaderAI(nil, nil)
	require.NotNil(t, loader)

	n := loader(L)
	require.Equal(t, 1, n, "loader 应恰好返回一个返回值")
	tbl := L.Get(-1)
	require.Equal(t, lua.LTTable, tbl.Type(), "返回值应是空表")
	require.Equal(t, 0, int(L.ToTable(-1).Len()))
}
