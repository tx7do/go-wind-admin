package api

import (
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	lua "github.com/yuin/gopher-lua"
)

// LoaderTaskSandbox 试运行版 task 模块：接口一致，注册不生效。
func LoaderTaskSandbox(_ VMManager, _ *bLogger.Helper) lua.LGFunction {
	return loaderIgnoringRegistration("register_handler")
}

// LoaderToolSandbox 试运行版 tool 模块：接口一致，注册不生效。
func LoaderToolSandbox(_ VMManager, _ *bLogger.Helper) lua.LGFunction {
	return loaderIgnoringRegistration("register")
}

// loaderIgnoringRegistration 只校验参数类型，让草稿里的写法错误仍能在试运行时暴露。
func loaderIgnoringRegistration(function string) lua.LGFunction {
	return func(L *lua.LState) int {
		module := L.NewTable()
		module.RawSetString(function, L.NewFunction(func(L *lua.LState) int {
			L.CheckString(1)
			L.CheckString(2)
			L.CheckFunction(3)
			L.OptTable(4, nil)
			return 0
		}))
		L.Push(module)
		return 1
	}
}
