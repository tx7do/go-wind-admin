package channel

// settings map 取值辅助与 schema → proto 映射的纯函数测试。
//
// settingsMap 的取值辅助消化"JSON 反序列化把数字变成 float64"的两写法问题
// （手填字符串 vs 配置页提交的 number），每个分支都值得钉住——这些函数是
// 39 个扩展渠道 builder 的公共取值面，静默错型会导致配置"看起来存上了、
// 发送时读出来是零值"。

import (
	"testing"

	"github.com/stretchr/testify/require"
	notificationChannelV1 "go-wind-admin/api/gen/go/notification_channel/service/v1"
)

func TestSettingsMapStr(t *testing.T) {
	m := settingsMap{"s": " hello ", "f": 12.5, "b": true}
	require.Equal(t, "hello", m.str("s"), "字符串值应去首尾空白")
	require.Equal(t, "12.5", m.str("f"), "float64 应格式化为无尾零字符串")
	require.Empty(t, m.str("b"), "非字符串/数字类型回落空串")
	require.Empty(t, m.str("missing"), "缺键回落空串")

	var nilMap settingsMap
	require.Empty(t, nilMap.str("s"), "nil map 不 panic")
}

func TestSettingsMapIntAndInt64(t *testing.T) {
	m := settingsMap{"f": 42.9, "s": " 7 ", "b": true}
	require.Equal(t, 42, m.int("f"), "float64 截断取整")
	require.Equal(t, 7, m.int("s"), "字符串数字应解析")
	require.Zero(t, m.int("b"), "非数字/字符串回落 0")
	require.Zero(t, m.int("missing"))

	require.Equal(t, int64(42), m.int64("f"))
	require.Equal(t, int64(7), m.int64("s"))
	require.Zero(t, m.int64("b"))

	var nilMap settingsMap
	require.Zero(t, nilMap.int("f"))
	require.Zero(t, nilMap.int64("f"))
}

func TestSettingsMapStrSlice(t *testing.T) {
	m := settingsMap{
		"csv":  "a, b,,c",
		"json": []any{"x", "", "y"},
		"num":  1.5,
	}
	// CSV 写法：去空白、跳过空段
	require.Equal(t, []string{"a", "b", "c"}, m.strSlice("csv"))
	// JSON 数组写法：只收非空字符串成员
	require.Equal(t, []string{"x", "y"}, m.strSlice("json"))
	require.Nil(t, m.strSlice("num"), "两写法之外回落 nil")
	require.Nil(t, m.strSlice("missing"))

	var nilMap settingsMap
	require.Nil(t, nilMap.strSlice("csv"))
}

func TestSettingsSchemaToProto(t *testing.T) {
	schema := &SettingsSchema{
		Type: "TEST_TYPE", Group: "IM", Label: "测试渠道",
		TargetLabel: "目标 ID", NeedsTarget: true,
		Fields: []SettingsField{
			{Name: "token", Label: "令牌", Type: "password", Required: true, Sensitive: true, Placeholder: "p", Hint: "h"},
			{Name: "mode", Label: "模式", Type: "select", Options: []string{"a", "b"}},
		},
	}
	proto := schema.toProto()
	require.Equal(t, "TEST_TYPE", proto.GetType())
	require.Equal(t, "IM", proto.GetGroup())
	require.Equal(t, "目标 ID", proto.GetTargetLabel())
	require.True(t, proto.GetNeedsTarget())
	require.Len(t, proto.GetFields(), 2)

	f0 := proto.GetFields()[0]
	require.Equal(t, "password", f0.GetType())
	require.True(t, f0.GetRequired())
	require.True(t, f0.GetSensitive())
	require.Equal(t, []string{"a", "b"}, proto.GetFields()[1].GetOptions())
}

func TestListSettingsSchemasCoversRegistry(t *testing.T) {
	list := ListSettingsSchemas()
	require.Len(t, list, len(settingsSchemas), "ListSettingsSchemas 应返回注册表全量")
	for _, s := range list {
		require.NotEmpty(t, s.GetType())
		require.NotEmpty(t, s.GetLabel())
		require.NotNil(t, SettingsSchemaByType(s.GetType()), "每个注册类型都应可按名查回")
	}
	require.Nil(t, SettingsSchemaByType("NOT_REGISTERED"), "未知类型应返回 nil（老三样走各自的 Sender）")
}

// 全量 schema 的 toProto 逐个走一遍（39 个渠道的字段映射无遗漏）。
func TestAllSchemasToProtoRoundTrip(t *testing.T) {
	for _, s := range settingsSchemas {
		p := s.toProto()
		require.Equal(t, s.Type, p.GetType())
		require.Len(t, p.GetFields(), len(s.Fields))
		for i, f := range s.Fields {
			require.Equal(t, f.Name, p.GetFields()[i].GetName(), "schema %s 字段顺序应保持", s.Type)
		}
	}
}

// needsTarget / targetLabel 未知类型的安全回落。
func TestSettingsAccountTargetFallback(t *testing.T) {
	unknown := &SettingsAccount{TypeName: "NOT_REGISTERED"}
	require.False(t, unknown.needsTarget(), "未知类型按无目标处理")
	require.Equal(t, "target", unknown.targetLabel(), "未知类型回落通用标签")

	known := &SettingsAccount{TypeName: "WECOM_APP"}
	require.True(t, known.needsTarget(), "WECOM_APP 声明了 NeedsTarget")
	require.NotEqual(t, "target", known.targetLabel(), "应带出 schema 声明的 TargetLabel")
}

// 编译期引用守卫：proto 包形状漂移（ChannelField/ChannelSchema 改名/删字段）即刻编译失败。
var _ = notificationChannelV1.ChannelSchema{}
