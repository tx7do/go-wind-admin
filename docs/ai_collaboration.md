# AI 协同开发指南（AI Agent 工作流参考）

> **定位**：本仓与 AI Agent（Claude Code / ZCode / Cursor 等）协同开发的参考层手册，是根
> [`AGENTS.md`](../AGENTS.md)「代码生成器」一节的**管线细节版**：完整的命令序列、每步实测参数、
> 产物验收清单与已知坑。仓级政策（铁律、门禁、工序）以 AGENTS.md 为准，本手册不重复裁决、只给操作细节。
> 手写式新模块的完整教程在 [crud_module_guide/](./crud_module_guide/)——**生成的产物不豁免其验收清单**。

## 为什么本仓对 AI 协同友好

- **分层入口**：根 `AGENTS.md`（全仓政策）→ 各端 `AGENTS.md`（框架细节）→ 本手册（管线）→ `crud_module_guide/`（验收参照），AI 按需取用，不用读完整个 docs/。
- **门禁基线全绿**：三端 typecheck 0 错误是硬约束（AGENTS.md「三端门禁」），AI 引入的任何新报错都无从藏身。
- **工具链非交互**：`gow` CLI 全程命令行可驱动、`--dry-run`/`--stdout` 可预览，适合 Agent 编排（见下文）。
- **可验证**：登录账号固定播种（`admin / Abcd@1234`）、图形验证码可从 Redis 按 `gowind:captcha:<captchaId>` 直接读答案、OpenAPI spec 打进二进制——自动化验证不需要人工介入（细节见 AGENTS.md「本地验证要点」）。

## CRUD 生成管线总览（前后端都走 CLI）

```
后端:    gow generate（库 DSN / SQL 文件 / ent:// / gorm:// → proto+ORM+service+server+wiring 锚点注入）
   ↓
文档与类型:  make openapi（唯一正途）+ make ts（三端 TypeScript）
   ↓
前端:    gow frontend parse（列可生成服务）→ gow frontend gen（openapi → 列表页+编辑抽屉+hooks/composables+路由+i18n）
   ↓
验收:    按 AGENTS.md 铁律 + crud_module_guide 验收清单补齐 → 三端门禁 typecheck
```

所有后端命令在 `backend/` 下执行；`gow` 未安装先 `go install github.com/tx7do/go-wind-toolkit/gowind/cmd/gow@latest`。

### 第 1 步：后端 `gow generate`

```bash
cd backend

# 预览（不落盘）——先看 resolved tables 再决定
gow generate --dry-run --orm ent \
  --dsn "ent://app/admin/service/internal/data/ent/schema" \
  --service admin --tables sys_leave_requests

# 从数据库 DSN 生成（默认 mysql，postgres 加 --driver postgres）
gow generate --dry-run --driver postgres \
  --dsn "postgres://user:pass@127.0.0.1:5432/gwa?sslmode=disable" \
  --service admin --tables <物理表名>

# 确认计划后去掉 --dry-run 落盘
```

关键 flag：`--tables`（只生成列出的表，缺省=全部）、`--exclude-tables`、`--service`（模块名，本仓是 `admin`）、
`--module-version`（默认 v1）、`--proto-only`（只出 proto）、`--tests`（CRUD 测试脚手架）、`--check`（生成到临时目录与目标 diff 的漂移守卫）。

**实测要点（2026-12-16，gow v1.3.0）**：

- **`ent://` 源离线可用**——不需要起数据库，直接解析 ent schema 目录。这是 AI 最常用的姿势（很多机器上库没起）。
- **`--tables` 用物理表名**：本仓 mixin 给表统一加 `sys_` 前缀（`LeaveRequest` → `sys_leave_requests`）。`ent://` 与 DSN 源同此规则；先用 `--dry-run` 看全量 resolved 列表再挑表名，别猜。
- **`ent://` 静态解析的 WARN 是噪音**：`mixin() ... not resolved statically`（mixin 字段数不计入）、`unknown field type "Text"`（映射成 varchar(255)）——只影响预览里的字段计数，不阻塞生成，无需处理。
- **wiring 是锚点注入**：`gow generate` 会把手写 `wiring_*.go` 按 anchor 注入（本仓已弃用 Wire，**不要** `gow wire`）。首次对本仓实跑前先挑一张演示表（如 `sys_leave_requests`）核对注入结果。
- 全新领域记得给 `buf.gen.yaml` 加 `go_package` override（见 [crud_module_guide/backend.md](./crud_module_guide/backend.md)），否则 `gow api` 不知道往哪个包发。

### 第 2 步：OpenAPI 与三端 TS（这两步没有 CLI 替代）

```bash
cd backend
make openapi   # 产物: app/admin/service/cmd/server/assets/openapi.yaml
make ts        # 三端 TypeScript（react/vue-element/vue-vben 三套 buf 模板）
```

- **`make openapi` 是唯一正途**：它跑的是仓内调优过的 `protoc-gen-openapi` 参数（`enum_type=string`、`default_response=false`、`output_mode=merged` 等）。**`gow openapi` 勿用**——它走插件默认参数（enum 变 integer、每个操作多出默认 Status 响应），与仓内产物实测差 3600 行；spec 不一致会一路污染接口同步与前端生成。
- `gow client typescript` 产出的是通用单包客户端（protoc-gen-typescript-http），**不替代**本仓 `make ts` 的三模板矩阵；仅在做本仓之外的东西时用。
- 新 proto 必须先 `make openapi` 再重启进程，管理页「接口同步」才读得到新端点（spec 打进二进制；详见 AGENTS.md 播种节）。

### 第 3 步：前端 `gow frontend gen`

```bash
cd backend   # --openapi 用相对 backend 的路径，或直接给 http(s) URL

# 列出可生成的服务（tag = proto 服务名，如 DictTypeService，不是 dict 这种短名）
gow frontend parse --openapi ./app/admin/service/cmd/server/assets/openapi.yaml

# 预览产物清单（不落盘）
gow frontend gen --openapi ./app/admin/service/cmd/server/assets/openapi.yaml \
  --framework react --tags DictTypeService --dry-run

# 不写盘、拿 JSON 全文（喂给 Agent 审阅）
#   加 --stdout

# 落盘（--out 指向前端项目 src 目录）
gow frontend gen --openapi ./app/admin/service/cmd/server/assets/openapi.yaml \
  --framework react --tags DictTypeService \
  --out ../frontend/admin/react/src
```

关键 flag：`--framework react|vue-element|vue-vben`（必填）、`--tags`（proto 服务名，可多值）、
`--types composable,page,drawer,router,locale`（只要部分产物时）、`--module-path-map`（文件名→模块路径，如 `{"role":"permission/role"}`）、`--router-modules`（路由分组，缺省 auto）。

**三端产物落点实测表（产物相对前端项目 `src/`，已按本仓约定对齐）**：

| 端 | 页面 | 数据层 | i18n | 路由 |
|---|---|---|---|---|
| react | `pages/app/<entity>/index.tsx` + `components/XxxDrawer.tsx` | `api/hooks/<entity>.ts` | `locales/{zh-CN,en-US,zh-TW,ja-JP,ko-KR,es-ES,fr-FR}/_modules/<entity>.json` | `router/modules/<group>.tsx` |
| vue-element | `pages/app/<entity>/index.vue` + `<entity>-drawer.vue` | `api/composables/<entity>.ts` | `locales/{zh-CN,en-US,zh-TW,ja-JP,ko-KR,es-ES,fr-FR}/pages/<entity>.json` | `router/routes/modules/app/<group>.ts` |
| vue-vben | `views/app/<entity>/index.vue` + `<entity>-drawer.vue` | `api/composables/<entity>.ts` | `locales/langs/<lang>/page/<entity>.json`（7 语；合并式片段，目标存在时按键合并写回） | `router/routes/modules/app/<group>.ts` |

### 第 4 步：验收补齐（生成 ≠ 完工）

生成产物**必须**逐项过一遍（映射 AGENTS.md 铁律与既有约定；判定细则在 [crud_module_guide/](./crud_module_guide/)）：

1. **`{ data: {...} }` 包裹**：CRUD 请求体必须包 `data`，但仅限 CRUD——自定义 RPC 收扁平请求体，多包一层会被 protojson 丢弃（接口 200、字段全空）。
2. **搜索 contains 而非 EQ**、ID 类字段不进模糊搜索。
3. **已部署实例的新端点登记**：管理页「接口同步」手动触发（先 `make openapi` 再重启），否则租户闸门 fail-closed 403；平台专属端点记得加 `TenantManagerDeniedApiPrefixes` 黑名单。
4. **router / locale 落盘前后 diff 审查**：生成器直接写文件，与既有路由模块/词条文件的关系（合并还是覆盖）落盘前不确定——先 `git status` 建基线，落盘后 `git diff` 逐文件审，别盲信。
5. **日期字段走 `toProtoTimestamp()`**（react ProForm 提交 `YYYY-MM-DD HH:mm:ss` 会被 protojson CODEC 400）；ID 全程字符串（int64 → TS string）。
6. **三端门禁 typecheck 全绿**再声称完成；react i18n 用 `useI18n()` 注意默认 common 命名空间、`_modules` 下是扁平 key。
7. **新增了错误 reason 就对表**：proto `*ErrorReason` 枚举加/改名后跑 `node scripts/check-error-reasons.mjs --write`，再人工翻它报告的占位符（英文没有源）；只改一端的表 CI `error-reasons-parity` 会红。
8. **新增页面先登记路由权限契约**：在 `backend/pkg/constants/route_authority.go` 的 `RouteAuthority` 里登记路径与权限码（保持按路径排序，`gofmt -w`），再 `node scripts/check-route-authority.mjs --write` 回写三端路由与菜单种子。`gow frontend gen` 按 `authority` 配置生成的路由同样受 `route-authority-parity` 把关——别在四份副本里各手写一遍。

## AI 协同的其他约定（速查，细则见 AGENTS.md）

- **工序**：react 先行为基准 → 验证通过再移植 ele/vben（有参照的翻译）；vue-vben 框架变体语料薄，禁直接首创。
- **任务分诊**：给已有资源加字段读 [field_change_guide.md](./field_change_guide.md) 四档判定，别套新模块流程。
- **验证**：后端 `gow run admin`（:7788）；三端 dev 端口 15888/15777/15666；验证码 Redis 直读；`go test` Windows 假失败（`Access is denied`）用 `go test -c -o` 绕开 Temp 复验。
- **门禁假绿**：管道接 `tail` 会吞 `$?`——判定结果别写在管道尾部。
- **HMR 坏中间态**：对开着的页面文件分步 Edit 会把坏中间态推给浏览器——多笔关联编辑一次整文件成型，判崩溃真伪前先查磁盘终态。

## 已知坑速查表

| 坑 | 处置 |
|---|---|
| `gow openapi` 与 `make openapi` 产物不一致 | 一律 `make openapi`（插件默认参数差异实测 3600 行） |
| `gow generate --tables` 解析 0 张表 | 表名要物理全名（含 `sys_` 前缀）；先 `--dry-run` 看 resolved 列表 |
| `ent://` 满屏 WARN | mixin/Text 类静态解析限制，噪音，不阻塞 |
| `frontend gen --tags` 生成 0 文件 | tag 是 proto 服务名（`DictTypeService`），先 `gow frontend parse` 查 |
| 生成器直接写 router/locales | 落盘前 `git status` 基线、落盘后逐文件 `git diff` 审查 |
| 新领域 `gow api` 不出包 | `buf.gen.yaml` 缺 `go_package` override，见 crud_module_guide/backend.md |
| 新 reason 前端提示"未知错误" | 三端 reason→文案表没跟上 proto：`node scripts/check-error-reasons.mjs --write` 后补英文占位符（OpenAPI 不含错误枚举，`gow frontend gen` 生成不了这张表） |
| 路由 `authority` 三端不一致 / react 路由只有注释掉的 permission | 别在路由文件里手改：契约是 `RouteAuthority`，`node scripts/check-route-authority.mjs --write` 回写；`// permission:` 注释不是限制（路由过滤只读 `meta.authority`） |
