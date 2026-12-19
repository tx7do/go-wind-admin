package converter

import (
	"strings"
	"unicode"

	"github.com/jinzhu/inflection"
	"github.com/tx7do/go-utils/trans"

	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
)

type MenuPermissionConverter struct {
}

func NewMenuPermissionConverter() *MenuPermissionConverter {
	return &MenuPermissionConverter{}
}

// ConvertCode 将菜单的完整路径和类型转换为权限代码。
//
// 路径的每个段都保留为权限主体（首段即模块命名空间），参数段（`:` 前缀）
// 过滤，用 `:` 连接，末尾按菜单类型追加动作后缀。单数化规则：多段路径的
// 首段是模块命名空间——专有名词，豁免单数化（`fots` 不得被咬成 `fot`，
// 否则与模块自有权限码声明的 `fots:*` 族错位）；单段路径首段即资源、照旧
// 单数化（`/users` → `user:view`）。
//
// 此处修复旧实现的三个缺陷：
//   - issue #24：单段路径（如 `/users`）没有可丢的首段，丢弃后资源段随之
//     丢失，只能得到没有主体的 `:view`；
//   - issue #25：一律丢首段使模块命名空间不可见，不同模块的同名资源相互
//     撞码（`/erp/products` 与 `/crm/products` 同为 `product:view`）。
//     保留命名空间后得到 `sys:user:view` / `erp:product:view`，不再跨模块
//     相撞，也与模块自有权限码的 `module:rest` 形状一致。
//   - 命名空间曾被单数化：单数化铺满全部段、只对字面量 `sys` 守卫，任何
//     首段带尾 s 的模块命名空间都会被剥成另一名字（fots→fot），派生码
//     与模块 seed 声明的码族永久错位。
func (c *MenuPermissionConverter) ConvertCode(path, title string, typ permissionV1.Menu_Type) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}

	// 移除掉路径前后的斜杠
	path = strings.Trim(path, "/")
	if path == "" {
		return ""
	}

	// 先过滤（参数段丢弃、空白段归一），再决定单数化——首段豁免要看过滤后
	// 的段数（/users/:id 过滤后单段，首段即资源）
	var kept []string
	for _, p := range strings.Split(path, "/") {
		p = strings.TrimSpace(p)
		if p == "" || strings.HasPrefix(p, ":") {
			continue
		}
		kept = append(kept, p)
	}

	newPaths := make([]string, len(kept))
	for i, p := range kept {
		if i == 0 && len(kept) >= 2 {
			newPaths[i] = p
			continue
		}
		newPaths[i] = singularizeSegment(p)
	}

	// 将路径段用 ':' 连接，作为权限主体
	permBase := strings.Join(newPaths, ":")

	// 根据菜单类型，决定是否添加动作后缀
	action := c.typeToAction(title, typ)
	if action == "" {
		return permBase
	}
	if permBase == "" {
		// 全参数路径（如 /:b）：主体为空，返回裸动作（与 Rust 侧一致）
		return action
	}

	return permBase + ":" + action
}

// singularizeSegment 段单数化，但把 `sys` 钉成已经单数的命名空间：
// inflection 会把尾部的 s 当成复数剥掉变成 `sy`，模块前缀就会写成
// `sy:user:view`，而种子/文档/角色模板一致写成 `sys:user:view`（issue #25）。
func singularizeSegment(segment string) string {
	if segment == "sys" {
		return segment
	}
	return inflection.Singular(segment)
}

// ComposeMenuPaths 递归拼接 menus 中每个菜单的 path 并写回菜单的 Path 字段（*string）。
// - menus: 待处理的菜单切片（会就地修改）
// 行为说明：
//  1. 使用 id->menu 映射快速查找父节点。
//  2. 用递归 + memoization 计算每个节点的完整 path：相对子路径带分隔符
//     追加到父链，绝对子路径重根（种子的子菜单路径多为绝对形态，直接
//     拼接会双拼出冗余段）。
//  3. 若父节点 id 为 0 或父节点不存在，则视为根路径（仅使用自身 path 部分）。
//  4. 若出现自引用或循环，函数会将该节点视为只使用自身 path。
func (c *MenuPermissionConverter) ComposeMenuPaths(menus []*permissionV1.Menu) {
	// 建立 id -> menu 映射
	m := make(map[int64]*permissionV1.Menu, len(menus))
	for _, mi := range menus {
		m[mi.GetId()] = mi
	}

	// 记忆计算结果：id -> fullPath
	memo := make(map[int64]string, len(menus))

	var compute func(id int64, seen map[int64]bool) string
	compute = func(id int64, seen map[int64]bool) string {
		// 已计算
		if v, ok := memo[id]; ok {
			return v
		}
		// 循环检测
		if seen[id] {
			memo[id] = strings.Trim(m[id].GetPath(), "/")
			return memo[id]
		}
		menu, ok := m[id]
		if !ok {
			memo[id] = ""
			return ""
		}

		seen[id] = true
		defer delete(seen, id)

		part := menu.GetPath()
		parentId := menu.GetParentId()
		// 根节点或无父节点
		if parentId == 0 || parentId == id {
			memo[id] = part
			return memo[id]
		}
		parent, ok := m[parentId]
		if !ok {
			memo[id] = part
			return memo[id]
		}

		parentFull := compute(parent.GetId(), seen)
		var fullPath string
		switch {
		case parentFull == "":
			fullPath = part
		case part == "":
			fullPath = parentFull
		default:
			// 规范拼接：相对子路径带分隔符追加；绝对子路径重根。种子的
			// 子菜单路径多为绝对形态（/notification 的子是
			// /notification/channels），直接 parentFull + "/" + part 会
			// 双拼出冗余段（/notification//notification/channels），权限
			// 码随之携带冗余段——相对追加 + 绝对重根是全仓单一教义。
			trimmed := strings.Trim(strings.TrimSpace(part), "/")
			if trimmed == "" {
				fullPath = parentFull
			} else if strings.HasPrefix(strings.TrimSpace(part), "/") {
				fullPath = "/" + trimmed
			} else {
				fullPath = strings.TrimSuffix(parentFull, "/") + "/" + trimmed
			}
		}
		memo[id] = fullPath
		return fullPath
	}

	// 为每个菜单计算并写回 Path 字段
	for _, menu := range menus {
		id := menu.GetId()
		fullPath := compute(id, map[int64]bool{})
		//log.Infof("Menu ID %d full path: %s", id, fullPath)
		// 写回为指针字符串
		menu.Path = trans.Ptr(fullPath)
	}
}

// typeToAction 将 Menu_Type 转换为 action 字符串
func (c *MenuPermissionConverter) typeToAction(title string, typ permissionV1.Menu_Type) string {

	switch typ {
	case permissionV1.Menu_CATALOG:
		return "dir"
	case permissionV1.Menu_MENU:
		return "view"
	case permissionV1.Menu_BUTTON:
		return c.buttonAction(title)
	case permissionV1.Menu_EMBEDDED:
		return "view"
	case permissionV1.Menu_LINK:
		return "jump"
	default:
		return ""
	}
}

// buttonAction 根据按钮标题和类型生成动作标识符
func (c *MenuPermissionConverter) buttonAction(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "act"
	}

	title = strings.ToLower(title)

	addKeys := []string{
		"add",
		"addto",
		"add+",
		"create",
		"new",
		"plus",
		"append",
		"新增",
		"添加",
		"创建",
	}
	editKeys := []string{
		"edit",
		"update",
		"modify",
		"save",
		"patch",
		"保存",
		"修改",
		"更新",
		"编辑",
	}
	deleteKeys := []string{
		"delete",
		"del",
		"remove",
		"destroy",
		"drop",
		"discard",
		"trash",
		"删除",
		"移除",
		"弃用",
		"清除",
	}
	exportKeys := []string{
		"export",
		"download",
		"exportcsv",
		"exportexcel",
		"导出",
		"下载",
		"导出为",
	}
	importKeys := []string{
		"import",
		"importcsv",
		"importexcel",
		"导入",
		"导入为",
	}

	if matchAnyKeyword(title, addKeys) {
		return "create"
	}
	if matchAnyKeyword(title, editKeys) {
		return "edit"
	}
	if matchAnyKeyword(title, deleteKeys) {
		return "delete"
	}
	if matchAnyKeyword(title, importKeys) {
		return "import"
	}
	if matchAnyKeyword(title, exportKeys) {
		return "export"
	}

	return "act"
}

// matchAnyKeyword 先按 token 精确/前缀匹配，再回退到 substring 匹配
func matchAnyKeyword(title string, keys []string) bool {
	tokens := tokenize(title)

	for _, k := range keys {
		k = strings.ToLower(k)
		for _, tk := range tokens {
			if tk == k || strings.HasPrefix(tk, k) {
				return true
			}
		}
	}
	// 回退：整句包含关键词
	for _, k := range keys {
		if strings.Contains(title, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

// tokenize 按非字母数字分隔并返回小写 tokens
func tokenize(s string) []string {
	var buf []rune
	var out []string
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			buf = append(buf, unicode.ToLower(r))
			continue
		}
		if len(buf) > 0 {
			out = append(out, string(buf))
			buf = buf[:0]
		}
	}
	if len(buf) > 0 {
		out = append(out, string(buf))
	}
	return out
}
