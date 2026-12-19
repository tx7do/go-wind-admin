// 本文件补 menu.go 的 ConvertCode 早退/过滤臂与 buttonAction 关键词全臂。
package converter

import (
	"testing"

	"github.com/stretchr/testify/require"

	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
)

// TestMenuConvertCodeEdges ConvertCode 的空路径早退、参数段过滤
// （先过滤后单数化——首段豁免要看过滤后的段数）与全参数路径裸动作。
func TestMenuConvertCodeEdges(t *testing.T) {
	c := NewMenuPermissionConverter()
	require.Equal(t, "", c.ConvertCode("", "t", permissionV1.Menu_BUTTON))
	require.Equal(t, "", c.ConvertCode("   ", "t", permissionV1.Menu_BUTTON))
	require.Equal(t, "", c.ConvertCode("/", "t", permissionV1.Menu_BUTTON))
	// 单段路径没有可丢的首段，资源段必须幸存（issue #24）
	require.Equal(t, "user:view", c.ConvertCode("/users", "用户", permissionV1.Menu_MENU))
	require.Equal(t, "user:view", c.ConvertCode("users", "用户", permissionV1.Menu_MENU))
	require.Equal(t, "system:dir", c.ConvertCode("/system", "系统", permissionV1.Menu_CATALOG))
	// 单段参数路径：参数段被过滤、主体为空，返回裸动作（与 Rust 侧一致，
	// 旧形态是冒号前缀的 ":act"）
	require.Equal(t, "act", c.ConvertCode("/:b", "无关词", permissionV1.Menu_BUTTON))
	// 多段路径首段（模块命名空间）保留，冒号前缀段全部被过滤
	require.Equal(t, "a:act", c.ConvertCode("a/:b/:c", "无关词", permissionV1.Menu_BUTTON))
	require.Equal(t, "sys:user:view", c.ConvertCode("/sys/users/:id", "用户", permissionV1.Menu_MENU))
}

// TestButtonActionArms buttonAction 关键词全臂与默认臂。
func TestButtonActionArms(t *testing.T) {
	c := NewMenuPermissionConverter()
	for title, want := range map[string]string{
		"   ": "act",
		"新增":  "create",
		"添加":  "create",
		"保存":  "edit",
		"更新":  "edit",
		"删除":  "delete",
		"移除":  "delete",
		"导入":  "import",
		"导出":  "export",
		"下载":  "export",
		"无关词": "act",
	} {
		require.Equal(t, want, c.buttonAction(title), "buttonAction(%q)", title)
	}
}
