package logging

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/tx7do/go-utils/geoip"
)

// TestMeaningfulLocation 空串与 "0" 均视为缺失（ip2region 对无记录网段返回
// "0|0|0|0" 形态）；国家/省/市任一非空即视为查到。
func TestMeaningfulLocation(t *testing.T) {
	require.False(t, meaningfulLocation(geoip.Result{}), "全空应视为未查到")
	require.False(t, meaningfulLocation(geoip.Result{Country: "0", Province: "0", City: "0"}), "全 0 应视为未查到")
	require.False(t, meaningfulLocation(geoip.Result{Country: " ", Province: "", City: "0"}), "空白与 0 混合应视为未查到")
	require.True(t, meaningfulLocation(geoip.Result{Country: "中国"}), "仅国家也应视为查到")
	require.True(t, meaningfulLocation(geoip.Result{Province: "广东省"}), "仅省份应视为查到")
	require.True(t, meaningfulLocation(geoip.Result{Country: "局域网", Province: "局域网", City: "局域网"}), "内网标记应视为查到")
}

// TestClientIpToLocation_FallbackChain 双库降级链端到端：内网 IP 走 geolite 的
// 局域网分支；公网 IP 两库至少一库能给出国家；垃圾输入两库都查不到时返回 nil。
func TestClientIpToLocation_FallbackChain(t *testing.T) {
	if ipClient == nil || ipRegionClient == nil {
		t.Skip("geoip 客户端初始化失败，跳过（内嵌资源异常属部署问题）")
	}

	res := clientIpToLocation("192.168.1.100")
	require.NotNil(t, res, "内网 IP 应命中 geolite 的局域网分支")
	require.Equal(t, "局域网", res.Country)

	res = clientIpToLocation("113.92.157.29")
	require.NotNil(t, res, "公网 IP 双库降级后应至少一库命中")
	require.NotEmpty(t, res.Country, "命中的结果应含国家")

	require.Nil(t, clientIpToLocation("not-an-ip"), "非法 IP 两库都应查不到，返回 nil")
}
