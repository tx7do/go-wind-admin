package converter

import (
	"strings"
	"testing"

	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
)

// permBaseFromPath 将完整路径逐段单数化（`sys` 钉住）后用 `:` 连接，作为
// 期望的权限主体（issue #25：首段模块命名空间保留）。
func permBaseFromPath(p string) string {
	path := strings.TrimSpace(p)
	path = strings.Trim(path, "/")
	if path == "" {
		return ""
	}
	segments := strings.Split(path, "/")
	for i, s := range segments {
		segments[i] = singularizeSegment(s)
	}
	return strings.Join(segments, ":")
}

func TestMenuPermissionConverter_ConvertCode(t *testing.T) {
	c := NewMenuPermissionConverter()

	tests := []struct {
		name     string
		fullPath string
		title    string
		typ      permissionV1.Menu_Type
		want     string
	}{
		{
			name:     "catalog dir",
			fullPath: "/users",
			title:    "",
			typ:      permissionV1.Menu_CATALOG,
			want:     permBaseFromPath("/users") + ":dir",
		},
		{
			name:     "menu view",
			fullPath: "/orders/",
			title:    "",
			typ:      permissionV1.Menu_MENU,
			want:     permBaseFromPath("/orders/") + ":view",
		},
		{
			name:     "embedded view",
			fullPath: "/foo",
			title:    "",
			typ:      permissionV1.Menu_EMBEDDED,
			want:     permBaseFromPath("/foo") + ":view",
		},
		{
			name:     "link jump",
			fullPath: "/admin/settings",
			title:    "",
			typ:      permissionV1.Menu_LINK,
			want:     "admin:setting:jump",
		},
		{
			name:     "button default act",
			fullPath: "admin/button",
			title:    "",
			typ:      permissionV1.Menu_BUTTON,
			want:     "admin:button:act",
		},
		{
			name:     "button create (中文)",
			fullPath: "/users",
			title:    "新增",
			typ:      permissionV1.Menu_BUTTON,
			want:     permBaseFromPath("/users") + ":create",
		},
		{
			name:     "button export (中文)",
			fullPath: "/reports",
			title:    "导出",
			typ:      permissionV1.Menu_BUTTON,
			want:     "report:export",
		},
		{
			name:     "complex keep",
			fullPath: "/admin/inner",
			title:    "",
			typ:      permissionV1.Menu_MENU,
			want:     "admin:inner:view",
		},
		// issue #25：首段是模块命名空间，同名资源跨模块不撞码
		{
			name:     "module namespace keeps erp products",
			fullPath: "/erp/products",
			title:    "商品",
			typ:      permissionV1.Menu_MENU,
			want:     "erp:product:view",
		},
		{
			name:     "module namespace keeps crm products",
			fullPath: "/crm/products",
			title:    "商品",
			typ:      permissionV1.Menu_MENU,
			want:     "crm:product:view",
		},
		// `sys` 钉住不被单数化（否则得 `sy:user:view`）
		{
			name:     "sys namespace stays singular",
			fullPath: "/sys/users",
			title:    "用户",
			typ:      permissionV1.Menu_MENU,
			want:     "sys:user:view",
		},
		// 命名空间是专有名词，多段路径首段豁免单数化：fots 不得被咬成 fot
		// （否则与模块自有权限码声明的 fots:* 族错位）
		{
			name:     "fots namespace keeps trailing s",
			fullPath: "/fots/alarms",
			title:    "告警",
			typ:      permissionV1.Menu_MENU,
			want:     "fots:alarm:view",
		},
		{
			name:     "fots namespace with param segment",
			fullPath: "/fots/alarms/:id",
			title:    "告警",
			typ:      permissionV1.Menu_MENU,
			want:     "fots:alarm:view",
		},
		// 中段 sys 仍靠 sys 守卫（首段豁免不覆盖它）
		{
			name:     "mid-chain sys stays guarded",
			fullPath: "/app/sys/users",
			title:    "用户",
			typ:      permissionV1.Menu_MENU,
			want:     "app:sys:user:view",
		},
		// 独段路径首段即资源，照旧单数化（fots → fot 与 Rust 侧一致）
		{
			name:     "lone segment is a resource and singularizes",
			fullPath: "/fots",
			title:    "告警",
			typ:      permissionV1.Menu_MENU,
			want:     "fot:view",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := c.ConvertCode(tt.fullPath, tt.title, tt.typ)
			if got != tt.want {
				t.Fatalf("ConvertCode(%q, %q, %v) = %q, want %q", tt.fullPath, tt.title, tt.typ, got, tt.want)
			}
		})
	}
}

func TestMenuPermissionConverter_typeToAction(t *testing.T) {
	c := NewMenuPermissionConverter()

	tests := []struct {
		name  string
		typ   permissionV1.Menu_Type
		title string
		want  string
	}{
		{name: "catalog -> dir", typ: permissionV1.Menu_CATALOG, title: "", want: "dir"},
		{name: "menu -> access", typ: permissionV1.Menu_MENU, title: "", want: "view"},
		{name: "embedded -> view", typ: permissionV1.Menu_EMBEDDED, title: "", want: "view"},
		{name: "link -> jump", typ: permissionV1.Menu_LINK, title: "", want: "jump"},
		{name: "unknown type -> empty", typ: permissionV1.Menu_Type(999), title: "", want: ""},

		// Button cases: 不同 title 映射到不同 action
		{name: "button empty -> act", typ: permissionV1.Menu_BUTTON, title: "", want: "act"},
		{name: "button trim space -> act", typ: permissionV1.Menu_BUTTON, title: "   ", want: "act"},
		{name: "button add Chinese -> add", typ: permissionV1.Menu_BUTTON, title: "新增", want: "create"},
		{name: "button add English -> add", typ: permissionV1.Menu_BUTTON, title: "Add User", want: "create"},
		{name: "button edit -> edit", typ: permissionV1.Menu_BUTTON, title: "编辑", want: "edit"},
		{name: "button save -> edit", typ: permissionV1.Menu_BUTTON, title: "Save", want: "edit"},
		{name: "button delete -> delete", typ: permissionV1.Menu_BUTTON, title: "删除", want: "delete"},
		{name: "button import -> import", typ: permissionV1.Menu_BUTTON, title: "导入", want: "import"},
		{name: "button export -> export", typ: permissionV1.Menu_BUTTON, title: "导出", want: "export"},
		{name: "button mixed -> add (prefix match)", typ: permissionV1.Menu_BUTTON, title: "Add-to-list", want: "create"},
		{name: "button substring fallback -> export", typ: permissionV1.Menu_BUTTON, title: "一键导出为Excel", want: "export"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := c.typeToAction(tt.title, tt.typ)
			if got != tt.want {
				t.Fatalf("typeToAction(%q, %v) = %q, want %q", tt.title, tt.typ, got, tt.want)
			}
		})
	}
}

func TestMenuPermissionConverte1(t *testing.T) {
	c := NewMenuPermissionConverter()
	t.Log(c.ConvertCode("/opa/users/:id", "", permissionV1.Menu_MENU))
}
