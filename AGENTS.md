# AGENTS.md — go-wind-admin Monorepo 开发指南（AI Agent 入口）

本文件是 monorepo 总入口：定位布局、指路各端规范、声明全仓铁律。**深入开发前必读对应端的 AGENTS.md**。

## 仓库布局

> **三端是"给不同技术栈团队的三个并列选项"，不是"同时要 React 和 Vue 的团队"的需求。**
> 一个采用者 / 一次部署只取一套；本仓同时把三端都维护到可用，是**上游维护者的负担**，不是采用者的。
> 对外表述统一按"三选一"口径（见 [docs/adopt-one-frontend.md](./docs/adopt-one-frontend.md)）——
> 不要因为仓库里同时存在三个目录，就在文档 / 报错 / 提示里把"三端"当成使用者的义务。

```
backend/                    Go + Kratos + Ent（DI 手写装配 wiring_*.go，已弃用 Wire；HTTP :7788，SSE 网关 :7789）
frontend/admin/
├── react/                  React 19 + antd 6 + ProComponents + TanStack Query + zustand（机制层 = @go-wind/admin-react）
├── vue-element/            Vue 3 + Element Plus + vxe-table + TanStack vue-query + Pinia（机制层 = @go-wind/admin-core + @go-wind/admin-element）
└── vue-vben/               Vben Admin 5.x 分层形态（src/ 应用 + framework/effects/layouts+plugins 业务热区；基座 = @go-wind/admin-vben 源码形态包）+ Ant Design Vue
docs/                       文档体系（总入口 docs/README.md：教程层 docs/tutorial/ + 参考层专题文档）
```

> **三端机制层已抽包（2026-11-15 起）**：基座机制不再随本仓 merge 同步。全部发 npm（go-wind-ui 仓，changesets 自动发版）：react 机制层/ListTable/导出 = `@go-wind/admin-react`；vue 两端共享 transport/storage/utils/crypto = `@go-wind/admin-core`；element 绑定层（auth 编排/Pinia stores/路由工厂/偏好/i18n）= `@go-wind/admin-element`；vben 基座（preferences/stores/i18n/ui-kit，源码形态包）= `@go-wind/admin-vben`。**改基座 = 改 go-wind-ui 仓对应包 + changeset 发版，本端 `pnpm update <包>` 升级**。业务倒逼的框架修改仍直接改本仓（各端保留的热区见各端 AGENTS.md：element 的 layouts/登录壳、vben 的 framework/effects/layouts+plugins）。

## 三端门禁（必须保持全绿）

> 这是**本仓维护者**的门禁：上游有义务让三端各自都能编译通过，好让任一团队的采用者拿到手都是可用的一端。采用者只跑自己那一端的门禁，贡献者只落一端（`CONTRIBUTING.md`）。

| 端 | 命令（在各自目录下） | dev 端口 |
|---|---|---|
| react | `npm run typecheck` | 15888 |
| vue-element | `npx vue-tsc --noEmit`（或 `npm run type-check`） | 15777 |
| vue-vben | `pnpm run typecheck` | 15666 |

2026-09-07 起三端 typecheck 全部 0 错误。**门禁出现任何新报错，一律当作自己引入的 bug 修复**，不存在"可忽略的既有错误"。改完代码先跑门禁再声称完成。

## 全仓铁律

1. **不吞错**：任何 catch 至少二选一——`console.error/warn` 带出**原始错误对象**，或重新抛出。用户可见的通知/Message ≠ 日志（只有翻译文案）。合法裸 catch 仅限纯本地 best-effort 兜底且注释写明原因。历史教训：认证链路静默吞错曾让 bug 排查耗时数日。
2. **vue-vben 工具链版本已钉死**（catalog 精确版本 + packageManager 匹配本机 pnpm）：禁止改回 `^` 范围、禁止顺手升级 vue/typescript/vue-tsc/pnpm。原因与升级流程见 `frontend/admin/vue-vben/AGENTS.md`「工具链与已知坑」。
3. **搜索条件一律 contains 而非 EQ**、ID 类字段不进模糊搜索；CRUD 请求体必须包 `{ data: {...} }`，但**仅限 CRUD**——`body: "*"` 的自定义 RPC（如 `internal-message/send`）收的是扁平请求体，多包一层 `data` 会被 protojson 当未知字段丢掉，接口照样 200、字段全为空。细节见 `docs/crud_module_guide/`。

## 开发策略：react 先行，其余移植

新功能/新模块以 **react 端为行为基准先实现**，验证通过后再移植到 vue-element / vue-vben。移植是"有参照的翻译"，远比三端并行首创便宜；vue-vben 框架变体语料薄，直接首创容易产出框架级错误（详见其 AGENTS.md）。

> 这条工序解释的是"为什么 react 端总是最新"，不是"你要维护三端"。对外要说的是：跟上游同步就选 react，选定一端后可把另两端删掉（[docs/adopt-one-frontend.md](./docs/adopt-one-frontend.md)）。

**CRUD 模块**：全流程手册在 `docs/crud_module_guide/`（后端 + 前端端到端流程）。

**代码生成器（新增 CRUD 一律 CLI 生成优先，别手写脚手架）**：`gow` 已内置前后端全套生成，AI 接到「新增 CRUD 模块/资源/管理页」按管线走 CLI：后端 `gow generate`（库 DSN / SQL 文件 / `ent://` / `gorm://` 源 → proto+ORM+service+server+wiring）→ `make openapi` + `make ts` → 前端 `gow frontend gen`（先 `--dry-run` 预览再落盘）。**完整命令序列、三端产物落点实测表与验收清单见 [docs/ai_collaboration.md](./docs/ai_collaboration.md)**；生成产物仍须按本仓铁律与 `docs/crud_module_guide/` 的验收清单补齐核对（`{ data: {...} }` 包裹、contains 搜索、已部署实例的新端点走管理页「接口同步」登记进 Api 表、router/locales 落盘前后 diff 审查等），生成器覆盖不了的部分（自定义 RPC、特殊交互）才手写。桌面 GUI [gowind-uiapp](https://github.com/tx7do/go-wind-toolkit/tree/main/gowind-uiapp) 面向采用者，Agent 直接用 CLI。

> 系统默认数据（admin 用户、角色、菜单、权限、语言等）由服务启动时在 Go 侧自动播种（`pkg/constants/default_data.go` + 各 service 的 count==0 守卫；Api 表仅在空表时于启动期自动同步，**已部署实例新增端点须在管理页「接口同步」手动触发**，否则租户闸门 fail-closed 403；「接口同步」是按自然键 `(path, method)` 的**单事务 MERGE 增量对齐**——已有行的 id 与权限绑定永不漂移，spec 没了的端点删行并级联清其绑定；同步读的是**打进二进制的** `backend/app/admin/service/cmd/server/assets/openapi.yaml`，所以新 proto 必须先 `make openapi` 再重启进程，否则同步"成功"而新端点依旧不在表里。**授权绑定全部存身份键快照**：接口绑定存 `(path, method)`、菜单绑定存全路径 `full_path`（绝对路径子菜单如 /dashboard 下的 /analytics 按 path 原样，不做父链拼接）——端点/菜单的删除重建都不再漂移授权，历史 id 绑定由启动期一次性迁移回填。「权限同步」同为按 `code` 的单事务式 MERGE（业务权限行原位更新保 id：角色授权/策略联动/租户模板副本引用免于漂移；派生集消失的权限删行并级联清角色授权/端点/菜单绑定/策略行；管理端手工停用的权限不被重新启用）。种子不硬编码 id：模板权限的菜单/端点集在播种期动态解析（超管=当前全量；租户管理员=菜单集按 `RouteAuthority` 推导（`TenantManagerMenuIDs`：登记为开放或含 `sys:tenant_manager` 的菜单）+ 全部端点−`TenantManagerDeniedApiPrefixes` 黑名单——**不要手抄菜单 id**），角色按 `DefaultRolePermissionCodes` 的 code 解析权限、分组按 GroupName 解析；**新增平台专属端点须把 path 前缀加进黑名单**。启动播种时序=构造顺序：菜单→接口→权限（内聚播默认组）→角色。菜单同步 REPLACE 重建后同路径照常命中绑定（快照免疫），MERGE 则保 id。新菜单同理：`count==0` 守卫意味着老库要靠各端「菜单同步」(MERGE) 才会多出这一行），**不要**找 SQL 种子脚本，`backend/sql/` 下只剩演示数据。

## 后端任务：gow 优先，make 兜底

后端的运行与代码生成统一走 [gow CLI](https://github.com/tx7do/go-wind-toolkit/tree/main/gowind)（安装：`go install github.com/tx7do/go-wind-toolkit/gowind/cmd/gow@latest`），在 `backend/` 下执行。**接手后不要上来就用 Makefile 的 make 命令**：Windows 无原生 make、嵌套 Makefile 需要跨目录 cd，而 gow 自动发现 `app/*/service`，行为一致：

| 任务 | gow 命令 |
|---|---|
| 运行服务 | `gow run admin` |
| Ent 生成 | `gow ent`（全部服务）/ `gow ent admin` |
| Proto / API Go 代码 | `gow api` |
| 后端 CRUD 全套生成 | `gow generate`（库表 DSN / SQL 文件 / `ent://` / `gorm://` 源 → proto+ORM+service+server+wiring 锚点注入；`--dry-run` 预览、`--check` 漂移守卫、`--proto-only` 仅 proto、`--tests` 测试脚手架） |
| 前端 CRUD 页面生成 | `gow frontend parse`（列出可生成的服务 tag）→ `gow frontend gen`（OpenAPI 3.0 → hooks/composables+列表页+编辑抽屉+路由+i18n；`--framework react\|vue-element\|vue-vben` 必填，`--dry-run`/`--stdout` 适合 Agent 消费） |

项目已弃用 Wire（DI 为手写 `wiring_*.go`），不要运行 `gow wire`，也不要在新代码里引入 wire 依赖。

gow 未覆盖或产物不合本仓约定的任务才退回 Makefile（`backend/` 根目录执行）：三端 TS 生成 `make ts`、OpenAPI `make openapi`（**`gow openapi` 走 protoc-gen-openapi 默认参数，与仓内调优产物不一致——enum 变 integer、多出默认 Status 响应，勿用**，2026-12-16 实测 3600 行 diff）、`make test/lint` 等。

## 本地验证要点

- 后端起在 `:7788`（`gow run admin`；启动方式见 `docs/windows-startup-guide.md` / `docs/backend_deploy.md`）；前端 dev 端口见上表，代理已配置好 API 转发。
- 登录账号：全新环境播种为 `admin / Abcd@1234`（`pkg/constants/default_data.go` 的 `DefaultUserPassword`）；本机 `gwa` 库实测（2026-09-20）即为此值，历史备注的 `admin / admin` 已失效（登录返回 `INVALID_PASSWORD`）。图形验证码的答案可在 Redis 中按 `gowind:captcha:<captchaId>` 直接读取，便于自动化验证。
- vue-element 若见 router-view 塌空/白屏：**别再往 vite 依赖优化/HMR 上归因**（那是早先的误判）。真因是 `<transition mode="out-in">` 叠 vue-router 5 懒加载路由的竞态，已通过去掉 `out-in` 改同帧交叉淡入淡出修掉；回归判定与保留的防御见 `frontend/admin/vue-element/AGENTS.md`「白屏（router-view 塌空）真因与处置」。
- AI 功能本地调试：`.zcode/tmp/mock_llm.py`（OpenAI 兼容 echo + embeddings，端口 18080）可替代真实模型打通全部链路；生产需配置真实 provider（管理页）与 `pgvector` 扩展（见 `docs/ai_module.md`）。
- `go test ./...` 偶发 `fork/exec %TEMP%\go-build...\x.test.exe: Access is denied.`（Windows 上对刚链接好的测试二进制执行被拦，疑似安全策略/杀软实时扫描）：属环境问题、**不是代码失败**。复验办法是绕开 Temp 执行——`go test -c -o <工作区内路径>/x.test.exe ./pkg/x` 后直接跑该 exe；判成"测试挂了"之前先这样确认一次。
- **语言包七语镜像**：三端 + 机制包的语言包以 `zh-CN` 为基准，共 7 语（zh-CN / en-US / zh-TW / ja-JP / ko-KR / es-ES / fr-FR），目录结构 `zh-CN` 镜像。新增/改键要 7 语同落（`node scripts/check-locales.mjs` 校验键集、占位符、无空文案/残留汉字、三端语言集合一致；`--frontend react --lang ja-JP` 可单查），CI `locales-parity` 以零问题把关。语言菜单/偏好面板语言项由机制包 `supportedLocales` 派生（go-wind-ui 仓），宿主的 `localeOptions` 负责母语名；antd / Element Plus / Ant Design Vue / dayjs / vxe 的组件库语言包映射在机制包与宿主 `src/locales` 里按 7 语补齐。
- **错误码文案三端镜像**：后端错误 reason（proto `*ErrorReason` 枚举）的提示文案是三端各一张表，契约生成不覆盖它。新增/改名 reason 后跑 `node scripts/check-error-reasons.mjs --write`（按 proto 注释/兄弟端表补键、清死键），再把它报告的占位符（值等于 reason 名）翻成正式文案——英文没有源，必须人工写；CI `error-reasons-parity` 以 `--check` 把关（键集 = proto 全集、无死键、三端逐条文案一致）。react 的权威表在宿主 `src/locales/<lng>/_core/errors.json`（`errors` 命名空间），不再依赖 go-wind-ui 包内 common 表。
- **路由权限走契约，不在四份副本里各写一遍**：谁能看哪个页面登记在 `backend/pkg/constants/route_authority.go` 的 `RouteAuthority`（URL 路径 → 权限码，空列表 = 登录即可访问）；三端静态路由的 `meta.authority` 与菜单种子 `DefaultMenus` 都是它的镜像。新增/移动页面先在契约里登记，再跑 `node scripts/check-route-authority.mjs --write` 回写四份镜像；CI `route-authority-parity` 以 `--check` 把关（未登记路由、任一份镜像与契约不一致、注释掉的 `// permission:`、非系统权限码都算失败）。各端 URL 写法不同的同一页面登记在 `RoutePathAliases`。

## 文档索引

- **文档总入口（两层索引：教程层 + 参考层）**：`docs/README.md`；渐进教程系列（面向采用者的 10 章学习路径）在 `docs/tutorial/`
- 各端规范：`frontend/admin/{react,vue-element,vue-vben}/AGENTS.md`
- **表单抽屉关闭守卫**：`docs/form_drawer_close_guard.md`（遮罩/ESC/X/取消四路径脏数据确认的三端统一规范）——新做或改表单抽屉关闭行为前必读
- 后端：`docs/backend_project_struct.md`、`docs/backend_deploy.md`、`docs/audit-log-producer-design.md`
- 前端权限模型：`docs/frontend_authority.md`
- 查询/分页规则：`docs/list_query_rule.md`
- **改一个字段速查**：`docs/field_change_guide.md`（给**已有**资源加字段的四档判定 + 命令数 + 文件清单，含"哪些事明确不用做"）——本仓最高频的任务，别套用 04 章的新模块流程；接到"加个字段/页面少一列"这类需求先读它
- **新增 CRUD 模块全流程**：`docs/crud_module_guide/`（新增完整业务模块的端到端手册：README 跨端编排与通用陷阱、backend.md 后端全流程与样例镜像索引、三端各自的页面实现参考；正文为英文原稿）——接到「新增模块/新增资源/新建管理页」这类需求、动工新增整个模块前先读它；只给已有资源加字段读上面的速查，别套新模块流程
- **AI 协同开发**：`docs/ai_collaboration.md`（CRUD 前后端 CLI 生成管线每步实测参数、三端产物落点表、产物验收清单、已知坑速查；上文「代码生成器」的管线细节版）——用 Agent 开发本仓、尤其新增 CRUD 时读它
- **二开隔离契约**：`docs/adopt-one-frontend.md` §7（目录所有权：二开目录上游永不触碰；残留缝 = element/vben composables barrel 追加一行；merge 升级 runbook：lockfile/generated 不手解、modify/delete 统一 keep deleted）——改上游演示页、动残留缝文件或替二开排 merge 冲突前必读；上游新增演示模块一律"一模块一文件"
- 脚本系统：`docs/script_system.md`（Lua/JS 脚本级插件：钩子点/定时任务/HTTP 出站/安全模型；改钩子点或模块先读它）
- 认证与令牌链路：`docs/authentication.md`（登录全流程/令牌与刷新轮换/MFA/限流策略/会话吊销/已知问题；改登录、令牌、刷新、MFA、限流或登录策略前先读它）
- 多租户隔离：`docs/tenant_isolation.md`（上下文链路/HTTP 闸门/数据层读写隔离/套餐联动/覆盖边界与排障；改隔离层、Api 表、套餐门禁或给新表接租户前先读它）
- 套餐与计费管控：`docs/plan_billing.md`（三档到期策略全链路/模块白名单/配额与用量计量/租户数据清理；改套餐、配额、到期处置或排租户 403 前先读它）
- 任务调度系统：`docs/task_system.md`（配置与启动链/任务数据模型/调度生命周期/系统级常驻任务/脚本任务桥/多租户语义与排障；加任务类型、排"任务没跑"或接新调度需求前先读它）
- SSE 推送架构：`docs/sse_architecture.md`（服务端配置与生命周期/流鉴权与 streamID 语义/事件生产/三端消费/部署与排障；改推送链路、加事件类型或排"收不到通知"前先读它）
- 数据权限范围：`docs/data_scope_design.md`（角色级行数据范围：语义/聚合/接入步骤/运维边界；新表接入数据范围或改聚合规则先读它）
- 设计语言规范：`docs/design-language.md`（三端视觉唯一权威值表，改颜色/圆角/布局尺寸先改这里再同步三端）
- AI 模块：`docs/ai_module.md`（模型提供商/流式对话/用量配额/知识库 RAG/脚本 ai 模块/安全洞察/智能问数的架构与部署要求；改 AI 相关代码、接新模型、部署 pgvector 或排租户 AI 403 前先读它）
- 打印模板：`docs/print_template.md`（单据打印设计器：定位边界/fork 接管 MIT 内核选型/三端接入/输出链与 M0–M4 分期；动打印模板相关代码前先读它）
- BI 仪表盘：`docs/bi_dashboard.md`（BI 设计器+大屏渲染：定位边界/数据模型（乐观锁）/三端入口/主题跟随语义/宿主集成注意；动 BI 模块相关代码前先读它）
- 教程第 10 章：`docs/tutorial/10-ai-module.md`（AI 功能的采用者上手路径：配置三步/使用/集成）
