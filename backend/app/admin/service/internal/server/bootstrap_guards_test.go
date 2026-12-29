package server

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

// NewAsynqServer / NewSseServer 的配置缺失守卫：引导配置（或 Server/Sse/Asynq
// 子节）未配置时构造器必须返回 nil 而非 panic， Kratos app.Run 对 nil transport
// 跳过启动（main.go 的 servers 装配有 typed-nil 过滤）。bootstrap.Context 的
// config 字段未导出且无 setter——零值 Context 即"无配置"，恰好覆盖 cfg==nil
// 分支；cfg.Server 为 nil 的分支语义相同（GetConfig 深拷贝 nil 直接短路）。

func TestNewAsynqServerNilConfigReturnsNil(t *testing.T) {
	ctx := bootstrap.NewContext(nil, nil) // 零配置
	srv, err := NewAsynqServer(ctx, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	require.NoError(t, err, "无 asynq 配置不是错误，应静默跳过装配")
	require.Nil(t, srv, "无 asynq 配置应返回 nil server")
}

func TestNewSseServerNilConfigReturnsNil(t *testing.T) {
	ctx := bootstrap.NewContext(nil, nil)
	srv := NewSseServer(ctx, nil, nil, nil)
	require.Nil(t, srv, "无 SSE 配置应返回 nil server")
}
