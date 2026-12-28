package server

import (
	nethttp "net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/netutil"

	confpb "go-wind-admin/api/gen/go/conf/v1"
)

// TestApplyTrustedProxiesFromBootstrap 端到端：引导配置的网段列表应用到
// netutil 后，来自可信代理的请求按 XFF 取真实客户端 IP；未配置时 fail-closed
// 直接取对端地址。
func TestApplyTrustedProxiesFromBootstrap(t *testing.T) {
	TrustedProxiesProto = &confpb.TrustedProxiesConfig{
		TrustedProxies: &confpb.TrustedProxiesConfig_TrustedProxies{
			Cidrs: []string{"10.9.0.0/24"},
		},
	}
	defer func() {
		TrustedProxiesProto = &confpb.TrustedProxiesConfig{}
		netutil.SetTrustedProxies(nil)
	}()

	ApplyTrustedProxiesFromBootstrap()

	req, _ := nethttp.NewRequest(nethttp.MethodGet, "/admin/v1/users", nil)
	req.RemoteAddr = "10.9.0.5:52341"
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	require.Equal(t, "1.2.3.4", netutil.ClientIPFromRequest(req),
		"可信代理内的对端应按 XFF 取真实客户端 IP")

	// fail-closed：清空网段列表后同样的请求只认对端地址（剥端口后的 host）
	ApplyTrustedProxiesFromBootstrapWith(nil)
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	require.Equal(t, "10.9.0.5", netutil.ClientIPFromRequest(req),
		"未配置可信网段时应 fail-closed 直接取对端地址")
}

// ApplyTrustedProxiesFromBootstrapWith 测试辅助：以显式网段列表应用。
func ApplyTrustedProxiesFromBootstrapWith(cidrs []string) {
	netutil.SetTrustedProxies(cidrs)
}
