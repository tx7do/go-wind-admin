# 更新日志

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 规范，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

> 历史条目基于 Git 提交记录回溯整理，仅记录对使用者有影响的功能性变更，
> 日常重构、代码风格、CI 调整等不在逐一列举。

## [Unreleased]

（暂无）

## [1.13.0] - 2026-12-29

### 新增

- **业务模块开放为字符串 code**（issue [tx7do/rushwind-admin#29](https://github.com/tx7do/rushwind-admin/issues/29)）：
  新增自定义业务模块（如 ERP / MALL）不再需要修改平台模块枚举或套餐白名单硬编码。
  `Menu` / `Api` / `PlanModule` 新增 `module_code` / `business_module_code` 字符串字段与旧枚举列并存
  （生效规则：显式 code 优先、空值回退枚举列；内置模块写面双写两列，自定义 code 只落字符串列）；
  新增业务模块注册表 `sys_business_modules` 与发现接口 `GET /admin/v1/business-modules`
  （`ListBusinessModules`，按 sort_order/id 返回 code/name/status/sort），启动种子登记 13 个内置模块；
  三端套餐白名单下拉改由注册表驱动（停用项过滤、缺展示名回退显示 code、RPC 失败回退内置列表）；
  租户模块闸门与导航过滤按生效 code 集合判定，旧仅枚举行零回填兼容（新旧混配同名放行）。
  升级自动补列并建表，无需手工迁移。

### 修复

- **导航自动补全祖先目录**（[tx7do/rushwind-admin#30](https://github.com/tx7do/rushwind-admin/issues/30)）：
  角色仅授权叶子页面时，导航自动补全其父级目录链，孤儿菜单不再不可达。
- **错误提示回显业务详情**（[tx7do/rushwind-admin#31](https://github.com/tx7do/rushwind-admin/issues/31)）：
  三端错误提取器对 4xx 拼接服务端 message 详情（凭据/验证码/令牌族豁免，5xx 不外泄）。
- **单测战役揪出五处生产缺陷**（`911d496f5`）：语言项缺 `native_name` 的创建/更新 500；
  `WORKFLOW_INSTANCE` 配额映射缺失导致审批实例配额从未真正限流；审批超时巡检的
  催办/升级站内信 100% 失败且 `reminded_at` 落列后永不重试；AI 异步查询空载荷 panic worker；
  请假单缺日期守卫永不命中、申请单以 1970 年日期落库并发起审批。
- **脚本引擎上报跟进两连修**（`8c1d793ec`）：Resync 任务/工具代际分账（正式工具不再被代际
  号误剪）；脚本 oss 模块补租户前缀隔离。

### 变更

- **审计落库默认同步直写**，asynq 异步降级为 `GOWIND_AUDIT_ASYNC` 可选项；落库开关从环境
  变量迁到 `server.yaml`（`server.audit.async_write`）。
- **运维配置集中化**：业务调优参数收拢 `configs/ops.yaml`；可信代理网段开关迁
  `configs/trusted_proxies.yaml`（默认含本地回环）。
- **request id 全链路贯通**：链首兜底注入（缺头生成、空白头视同缺头）+ 三端裸 fetch 导出补头。
- **IP 地理位置双库降级**：geolite 查不到落 ip2region 兜底。
- API 日志页与用户详情 API 日志页 HTTP 方法列改彩色 Tag。

### 文档

- 回填 GHSA-qw8r-2qvh-r8x4 安全 advisory（已发布，CVE 申请中）。
- 套餐计费与租户隔离文档补充业务模块注册表、生效 code 判定与新模块上线 checklist。

### 测试

- 后端单测覆盖率 54.4% → 67.9%：三轮大补 + 水位扫描全链路、订阅扇出三入口、审批完结、
  配额硬限冷却、三批 repo 补测（permission_group/task/position/membership/user_role/
  plan_quota/dict_entry/channel_migrate）。

## [1.12.0] - 2026-12-28

### 安全

外部安全研究者一次上报六项（均已在本仓 `main` 复验：编译/vet 通过，上报者附带的红灯
测试在修复前全红、修复后全绿），六项修复均已合入：

- **文件记录可指向任意存储对象**（最高危项）：`FileService.Create` 原样接收客户端提交的
  `bucket_name/file_directory/save_file_name/provider/link_url/id/tenant_id`。攻击者登记一条
  指向任意桶/键（如平台备份桶）的记录后，按 `file_id` 下载绕过「直取桶/键仅限平台管理员」
  校验读走任意对象，`Delete` 还会按记录删掉该对象；BI 缩略图对任意存储路径现签免鉴权 URL
  同样被滥用。修复：`Create` 一律丢弃存储定位字段（与 `Update` 同规，租户归属仍由 ent 规则
  按操作者回填）；无桶记录删除时跳过 OSS 对象；缩略图只对 `images` 桶签发。**存量库里
  已伪造的记录不会自愈**，升级后建议排查 `files` 表中 `bucket_name` 不属于五类上传桶
  （images/videos/audios/docs/files）的行；更彻底的防御是让应用凭据摸不到备份桶
  （独立凭据 / bucket policy + 版本化与 Object Lock）。
- **脚本 oss 模块（JS）缺桶白名单**：Lua 版每个函数都过 `checkScriptBucket`，JS 版五个函数
  全部缺失——能编辑 AI 智能体的普通用户经脚本节点可列/覆盖/删除全部租户与备份桶的对象。
  JS 版补齐同一份白名单（`TestModuleOSS_UploadUrlNoWhitelist_PinnedCurrentBehavior` 的
  现状钉住断言翻转为拒绝）。
- **脚本 / Redis 监控 / 站内信缺角色校验**：鉴权引擎默认 `noop`，管理动作须自带闸门，这三处
  恰好漏了——普通账号可写全局脚本（钩子挂在全员用户/租户变更上）、读 Redis 运行信息与慢日志、
  读写发其他人的站内信。修复：脚本写入/试运行与 Redis 监控收归平台管理员；站内信管理收归
  租户/平台管理员，单条消息仅发送者/收件人/管理员可读；工作流等内部通知走不受限的内部入口，
  普通用户的通知与收件箱不受影响。
- **智能问数 SQL 白名单可绕过**：表名校验只认 `FROM/JOIN` 后的裸表名，逗号连接的第二张表、
  双引号标识符、schema 前缀等写法漏网；租户过滤依赖模型写的谓词，`CASE` 内恒真条件即可失效。
  修复：词法级核对全部表位置与函数调用（fail-closed，CTE 表名/FROM 内 VALUES 等非常规写法
  一并拒绝）；租户路径把每张表重写为只含本租户行的子查询，隔离不再依赖谓词写法。
- **脚本试运行可顶替正式工具**：试运行与 AI 智能体 script 节点的一次性引擎仍会写进程级
  tool/task 注册表，同名注册即顶替正式脚本工具，全体用户的 AI 调用执行试运行里的函数。
  修复：试运行引擎改用不落注册表的 task/tool 模块（参数类型校验保留，草稿写法错误仍可暴露）。
- **打印模板清洗未覆盖 CSS/SVG 资源地址**：清洗只查固定元素属性清单，`style` 属性、
  `<style>` 元素、SVG `href`/绘制属性、表格行 `background` 里的内网地址可让渲染端发起请求。
  修复：CSS（先还原注释与 `\75rl` 转义）与 SVG 地址走与元素属性相同的校验，并补齐
  `tr/th/thead/tbody/tfoot` 与 SVG `image/use/feimage` 的属性登记。

**致谢上报者 Ief（GitHub: [@iefken](https://github.com/iefken)）——AI 辅助发现（Claude），
人工隔离容器复现与确认后负责任地私下披露，附完整复现、修复 patch 与测试**。
文件记录越权一项已发布
[GHSA-qw8r-2qvh-r8x4](https://github.com/tx7do/go-wind-admin/security/advisories/GHSA-qw8r-2qvh-r8x4)
并申请 CVE。

### 新增

- **用户详情页 tab 化（三端）**：用户详情拆分为分栏 tab 页，并新增登录日志 tab、账号状态
  开关与共享 `UserAvatar` 组件。
- **暗色 cold-navy 主题统一（三端）**：暗色 UI/UX、搜索栏、抽屉与错误日志展示统一收敛。

### 修复

- react 端 antd 6 弃用告警：`Timeline` 的 `items.children` 迁移为 `items.content`。
- workflow BFF proto 补齐全部 rpc 注释，「接口同步」的描述列不再为空。

## [1.11.0] - 2026-12-10

### 新增

- **打印输出链 v2：渲染前脚本钩子 `print_template.render`**：服务端 PDF 渲染在
  `sanitizePrintHTML` 之后、送 Chromium 之前同步触发脚本钩子，请求体新增可选
  `printData`（行数据 JSON）与 `templateCode`，三端打印随 HTML 一并上送。定位收敛为
  **旁路观察**——HTML 仍是权威产物，脚本拿到 `printData` 结构副本、改写不回写，不在
  sanitize 之后新开 HTML 注入面。失败一律 fail-open（脚本报错只记 WARN + 失败台账，
  PDF 照常产出）；`printData` 非法 JSON / 超 1 MiB 只跳过钩子不拒单。响应回 `scriptLogId`
  供排障跳转。**边界**：钩子只作用于服务端 PDF，浏览器打印不经过后端、不触发。
  语义与示例见 [docs/script_system.md](./docs/script_system.md) §1.1。

### 安全

- **租户清理漏删 8 张表**：租户注销的数据清理手工清单已三次静默漂移，工作流/通知/
  请假落地后又漏 8 张（LeaveRequest/NotificationChannel/NotificationRule/
  WorkflowDefinition/Delegation/Instance/Log/Task），注销后残留租户数据。现补齐全集
  （52 张直接删 + AiAgentRevision 父行级联），守卫测试改为扫描 ent 生成包**动态推导**
  全集——新表漏补立即红灯，不再依赖手工维护。

### 修复

- **vue-element 平台管理员无处切换租户**：默认布局 LeftLayout 导航栏缺 `TenantSwitcher`
  挂载点（只挂在 Top/Mix 布局），平台管理员用默认布局时全站只能靠租户编号直登。补进
  导航栏右区；下拉同时修了租户列表恒空的 bug（裸对象传给 `fetchListTenants` 缺
  `toRawParams`，查询抛错）与位次错置（对齐 react/vben 为右区第一位）。
- **请假 demo 三端不可用（vben/react）**：vben `registerGlobComp` 是手挑清单，DatePicker
  未注册导致申请抽屉整块不渲染；三端补平台全域视图门控（tid=0 时列表直接回空、申请
  入口禁用并给出切租户指引，不再硬发 403 打满控制台）。
- **请假列表回归 entCrud 标准 List 协议**：此前手搓迷你协议只认两档搜索，现走通用 query
  协议（枚举直出、文本 contains、orderBy 透传）；申请人搜索三端补齐且真生效（DTO 瞬态
  字段先解析候选用户 ID 挂 `created_by IN`）。
- **react 页签栏整体右挤 + 刷新 loading 缩到左上角**：主题改版的 `display: flex` 覆盖了
  antd 页签纵向布局；`ThemeLoading` 用 Tailwind 工具类书写而 v4 默认不扫 node_modules，
  类未生成退化成普通块。
- **react 请假 demo 操作列表头漏定义 `action` 键**（`t('action')` 原样漏出）。

### 变更

- **全站配色去灰提亮**：清透瓷白画布 + OKLCH 鲜活语义色 + 主色微光交互，设计语言规范
  与三端布局/样式一并修订对齐（详见 [docs/design-language.md](./docs/design-language.md)）。

## [1.10.0] - 2026-12-07

### 安全

- **脚本 HTTP 出站 SSRF 防线升级**（go-scripts `hostmodule` v0.0.3）：此前
  `DenyLoopback` 仅比对 5 个字符串字面量——白名单域名解析到私网/云元数据 IP
  照样放行，且 URL 校验与实际拨号各解析一次（DNS 重绑定 TOCTOU）。现三层设防：
  URL 层 IP 字面量过显式 CIDR 拦网表（环回/RFC1918/CGNAT/链路本地含云元数据
  端点/组播保留段 + IPv6 ULA，白名单放行也拒）；拨号前逐条 DNS 记录过同一张表，
  一条命中整名拒绝；直连检验过的 IP（校验与连接同一地址，重绑定窗口关闭）。
  **护栏开启时出站不接代理环境变量**（走代理时拨号拦网会把内网代理误拒、
  也审查不到代理后的目标，同 go-utils/notify guarded client 先例）。
  Lua/JS 两侧共用。测试逃生门 `DenyLoopback=false` 语义不变。详见
  [docs/script_system.md](./docs/script_system.md) 安全护栏一节。

### 新增

- **BI 仪表盘缩略图（三端）**：独立设计器页「更新缩略图」按钮 + 管理页设计器抽屉保存时
  自动刷新缩略图；画布组合成 PNG 上传（纯 DOM 捕获，零第三方依赖），**thumbnail 列存
  稳定存储路径、后端 List/Get 读侧每次现签公开 URL**——30 天签名过期与缩略图无关，
  永不过期。管理页列表新增缩略图列（点击灯箱预览）。需配置 `GOWIND_CRYPTO_KEY`
  （未配置时签名功能禁用，与富文本媒体 URL 同一口径）。
- **BI api 型数据集宿主取数（resolver 注入）**：三端接入 api 型数据集——设计器 `apiParams`
  按 `{"path":"...","method":"GET|POST","query":{...},"body":{...},"itemsKey":"..."}` 约定声明
  取数，宿主通用 resolver 经 apiClient 同一条 transport 管线取行（token 注入/代租户
  `X-Tenant-Id`/验证码 Header 全保留）；渲染页、独立设计器、管理页设计器抽屉全部生效。
  任意 `dataset.id` 兜底通用取数，按 id 注册可覆盖专属取数；错误走库层 fail-visible 不静默。
  约定详见 [docs/bi_dashboard.md](./docs/bi_dashboard.md)「api 型数据集取数约定」。

- **工作流模块全量落地（M1–M3，go-wind-flow 引擎集成）**：引擎内核复用同作者
  [go-wind-flow](https://github.com/tx7do/go-wind-flow)（MIT），本仓只做集成——六张业务表
  （admin mixin 全套+租户注销级联）+ `flow.Store`/IdentityProvider/Listener 三适配器 +
  BFF 13 RPC + 超时调度器 + **WORKFLOW_INSTANCE 每租户月度配额闸门**（未来分级计费现成闸门）
  + APPROVAL_FINISHED 租户级订阅通知。**三端审批中心**（待办/已办/我的申请/流程定义四 tab，
  审批四动作：通过/驳回/转办/加签；详情双视图=待办人/发起人）与**流程定义管理 + 可视化设计器**
  （`@go-wind/flow-designer-{core,vue,react}`，DRAFT 发布门禁+服务端引擎校验、画布/审批树
  双视图）。身份解析 LEADER/POSITION/ROLE（角色成员）+ 委托代办叠加；申请人自审自动通过、
  待办站内信直发、业务单据终结回调三条引擎副作用齐备。**部署注意**：新端点须重启后端并
  在管理页「接口同步」登记，租户套餐需含 WORKFLOW 模块白名单。设计详见
  [docs/workflow_module_design.md](./docs/workflow_module_design.md)。
- **工作流示例业务：请假 demo（M4 收官）**：`sys_leave_requests` +
  `/admin/v1/leave-requests` 五端点（列表/详情/申请/撤回/删除），演示业务模块
  与审批引擎的完整接线——服务端 `SubmitApply`（businessType/businessId 服务端
  填充）、审批终结回调回写单据状态（防伪造校验 + 仅 PENDING 幂等）、**发起后
  对账**（自审自动通过这类"发起即终结"路径的终结回调先于单据绑定实例，对账
  是唯一写回窗口）。`leave-demo` 流程定义按租户**自举**（首次申请自动创建
  ENABLED，审批人=租户管理员角色成员，可在设计器改造）；每租户每月实例数配额
  闸门（WORKFLOW_INSTANCE）天然生效。三端页面挂 `/workflow/leave-demo`
  （前端路由 meta 出菜单，无需菜单同步）；`LeaveRequestService` 归 WORKFLOW
  套餐白名单模块。**部署注意**：新端点须重启后端并在管理页「接口同步」登记，
  否则租户闸门 fail-closed 403。接线说明见
  [docs/workflow_module_design.md](./docs/workflow_module_design.md) §5。

### 修复

- **三端菜单 meta 保存静默失效（ele/vben）**：`useUpdateMenu` 把嵌套 meta 当单键塞
  updateMask——后端 menu_repo 只认 `meta.*` 点路径，裸键让图标/标题/排序保存不生效。
  修为 meta 子键展平点路径（react 端 11-17 已修，本笔补齐 ele/vben）。
- **租户用户直登被误判平台全域视图（三端）**：工作流「新建定义」「提交申请」的
  platformScope 门控只看代租户记录——租户用户 tenant_code 直登无代租户记录，
  按钮被误禁。修为"无代租户 且 用户自身非租户用户"。
- **tenants:with-admin 建出的租户管理员无法登录**：传输密文原样落库（登录侧先解密
  再比哈希，两边对不上）。补传输解密+明文兜底（同建用户口径）；此前创建的租户
  管理员需重置密码。

### 变更

- **通知订阅并入路由规则（破坏性）**：独立「通知订阅」页/表/端点移除，**订阅 = 给一条路由规则
  配订阅者**。每条规则 = 事件 + 渠道 + 渠道参数 + 订阅者（`user_ids`/`emails`/`phones`），
  **同一事件允许多条规则**（多渠道通知不需要新机制）；规则表新增 `tenant_id`
  （0=平台内置路由与"替租户配的通知"，>0=租户订阅规则）。参数归属重排：webhook 四项
  （URL/密钥/签名风格/载荷模板）与短信模板 ID 从渠道行移到**规则行**，渠道行只保留账号级凭证
  （SMTP 全套、短信服务商密钥与签名、扩展渠道 settings）；渠道页对应字段已移除（列保留为
  Deprecated 兼容列）。INTERNAL 规则扇出到非「站内信」事件（审批完成/告警/配额）时自动建消息
  本体，收件箱能看到标题正文；异步规则回放按规则 ID 现读参数（webhook 密钥不进 Redis 载荷）。
  **升级注意**：重启即执行幂等迁移——摘除 `event_type` 全局唯一索引、存量启用订阅行原样转成
  规则行（WEBHOOK 订阅连同引用渠道的 webhook 参数）、渠道参数回填进引用它的规则行、删除
  「通知订阅」菜单行（`notification_subscriptions` 表保留不删）。已部署实例仍需在管理页
  「接口同步」（订阅端点随 spec 删除）与各端「菜单同步」，并给租户管理员重新勾选菜单。
  **`/admin/v1/notification-subscriptions*` 端点已删除**，自定义集成请改用
  `/admin/v1/notification-rules`（测试投递：`POST /admin/v1/notification-rules/{id}/test-dispatch`）。
  详设见 [docs/notification_domain_design.md](./docs/notification_domain_design.md)「订阅并入路由规则」，
  采用者上手路径见 [教程 11 章](./docs/tutorial/11-notification-subscription.md)。

## [1.9.0] - 2026-12-06

### 安全

- **撤销消息对象级授权**：`RevokeMessage`（`POST /admin/v1/internal-message/revoke`）此前没有
  对象级授权——同租户内任何握有 revoke 权限的人都能撤销别人发的消息（`user_id == 0` 的全局
  撤销连消息本体与全部收件行一起删）。收口为**仅消息创建者本人**：租户上下文查行比
  `created_by`，不匹配即 Forbidden；平台/系统上下文豁免（平台侧消息管理与系统广播）；行不存在
  （含跨租户探测被租户谓词挡住）按 NotFound 报，fail-closed。全局撤销与单用户撤销同规。
  三端 UI 均无调用方，收紧零破坏。设计记录见
  [docs/notification_domain_design.md](./docs/notification_domain_design.md) §7。
- **权限/角色/用户三处越权修复**；平台种子账号对租户侧改为可读不可写。

### 新增

- **通知订阅体系**：租户级事件订阅（补充收件人名单）——MONITOR_ALERT 平台级全租户扇出
  （按收件人偏好语言逐人渲染）、INTERNAL_MESSAGE 广播转发、PLAN_EXPIRING/QUOTA_EXCEEDED
  租户级定向扇出（挂既有水位每日扫描）；**配额硬限即时通知**（USER_LIMIT/STORAGE/API_CALL
  被拒即发，进程内缓存 + Redis SETNX 双层冷却）。**渠道租户化**：webhook/IM 渠道租户自配
  （渠道表加 `tenant_id`，0=平台；租户可建类型限 WEBHOOK+EXT_*，EMAIL/SMS 平台专属）；
  一个事件多渠道经多订阅行天然支持。
  **部署注意：新端点须重启后端后在管理页「接口同步」登记，否则租户闸门 fail-closed 403。**
- **三端找回密码页**：vue-element 与 vue-vben 补齐 `/auth/forgot-password` 两步验证码流
  （发码 → 验证码+新密码）与登录页入口，URL 三端统一。
- **三端错误页族对齐**：vue-element 补 401/500/coming-soon 页；vue-vben 补 500/offline/
  coming-soon 页（401 在 vben 由 forbidden(403) 语义承担，同上游惯例）。
- **BI 仪表盘切换器**：`/bi/dashboard` 工具条选择器（仪表盘/大屏分组 + 本地草稿）、无 id
  自动加载首个启用大屏、管理页「预览」行操作（三端）；`?id=N` 直进时选择器候选补拉。
- **部署构建更新提醒**：react 与 vue-element 宿主补「定时检查更新」widget（vben 原生自带）。
- **vben 分栏页组织树可折叠**（SplitPane 透传 collapse 句柄）。

### 修复

- **租户代操作上下文丢失**：租户列表截断时选择丢失、切换后菜单与缓存未重建、登出未清理、
  错误页无退出入口——三端一并修。
- **BI 本地草稿四隐患**：加载失败不再覆盖服务端仪表盘、防抖尾窗 flush、vue 端目标响应式、
  草稿键按「租户+用户」隔离（旧裸键作废不迁移）。
- **组织架构/用户管理分栏页重对齐**：左栏镜像右栏卡体系、列宽 minWidth 配平、分隔线统一、
  租户默认语义统一「默认全部·选了才过滤」。
- **antd 6 弃用告警清零 + i18n 缺口 + AccessKey 日期 400**（三端一批）；AI provider 页标签与
  搜索下拉落地三端；ele MFA 挑战回归独立登录壳；三端布局壳/标签/颜色对齐设计语言。

## [1.8.0] - 2026-11-22

### 安全

- **未认证请求体 DoS 修复**（私下上报）：`/admin/v1/file/upload`（POST/PUT）此前在
  认证/鉴权中间件执行前就把请求体整包读入内存（multipart 经 `strings.Builder`
  再转 `[]byte`，两份完整副本），未登录请求即可用超大文件打爆进程内存。修复分三层：
  1. 上传路由改在 HTTP Filter 层用 `MaxBytesReader` 封顶——multipart 上限
     50MiB + 1MiB 余量，JSON/base64 形态按 4/3 膨胀放宽到约 70MiB；声明的
     `Content-Length` 超限直接 413，不读 body；
  2. 请求体解析移入 `ctx.Middleware` 的回调内部，认证/鉴权先于读 body 执行
     （kratos 的中间件由 handler 内部调用，此前的大小限制中间件因此从未生效）；
  3. 文件内容改为单次拷贝并按实际大小校验，超限映射为 413。
  另新增全站请求体护栏：声明长度超过约 70MiB 直接 413；超过 1MiB（或 chunked
  长度未知）的请求须先通过访问令牌校验，未认证请求最多 1MiB。该护栏同时覆盖
  kratos 生成 handler「先 `ctx.Bind`（内部 `io.ReadAll`）后跑中间件」导致的同类
  问题（登录等 JSON 端点同样可被超大 body 打爆内存）。
  已发布 [GHSA-vq5w-97vx-4gj3](https://github.com/tx7do/go-wind-admin/security/advisories/GHSA-vq5w-97vx-4gj3)
  并申请 CVE。**致谢上报者 Chua Wei Feng（负责任地私下披露并提供完整复现）。**

### 新增

- **平台管理员代租户操作**（issues #13/#14）：平台管理员经 `X-Tenant-Id` Header 以指定租户
  身份执行管理操作（后端认证中间件校验平台身份后注入目标租户上下文）；三端顶栏新增
  TenantSwitcher 租户切换器，选择后请求自动携带该 Header。角色管理页的 code 列/表单项
  对非平台管理员隐藏。
- **角色默认首页路由**（issue #12）：角色可配置默认首页——登录后落地页跟随优先级最高且
  配置了该项的角色；三端角色抽屉新增该配置项（proto `role`/`user` 扩展
  `default_home_route` 字段）。

### 修复

- **时区漂移**：机制层时间格式化器把字符串直接喂 `dayjs.tz()`，其字符串分支把墙钟数字当
  目标时区本地时间重读、丢弃 ISO 偏移——UTC 时间戳在 ele/vben 列表与详情抽屉早显 8 小时
  （xe-utils 的 DateCell 同坑）。改为先 `dayjs()` 解析（尊重偏移）再转 Asia/Shanghai 展示
  墙钟；后端导出改用本地墙钟（三处 `Format` → `In(time.Local)`）。修复经 npm 包
  `@go-wind/admin-core@0.1.1` / `@go-wind/admin-element@0.1.2` / `@go-wind/admin-vben@0.1.6`
  发布，宿主侧临时 pnpm patch 已撤。
- **问题上报修复批次**：用户创建失败不再留半成品行（落库收进事务、失败回滚）；租户事务
  学会回滚；套餐模块白名单为空给出专属错误文案（此前是含糊的通用报错）。
- **typecheck 门禁**：#13/#14 特性曾随解析错误入库，已修复——三端 typecheck 门禁全绿。

## [1.7.0] - 2026-11-18

### 变更

- **ID 全链定版 int64（破坏性）**：全部资源 ID 从 uint32 经 uint64 收敛到有符号 int64——
  proto/ent/手写代码与上游 pin 同步切换，三端 TS 生成代码重生成 + 前端 ID 字符串化；
  [docs/field_change_guide.md](./docs/field_change_guide.md) 与 crud 指南/教程/专题文档同步 64 位口径。
  **升级注意：ent 自动迁移把 ID 列加宽为 bigint（uint32 存量值无损）；三端生成代码已随仓提交，
  采用者无需自行 `make ts`；二开模块的自有 ID 字段请按新口径对齐。**
- **三端机制层抽包发 npm（破坏性）**：基座机制不再随本仓 merge 同步——react 机制层
  （shell 机制/ListTable/通用 hooks/导出引擎）= `@go-wind/admin-react`（本版随宿主升到 0.3.1）；
  vue 两端共享 transport/storage/utils/crypto = `@go-wind/admin-core`；element 绑定层
  （auth 编排/Pinia stores/路由工厂/偏好/i18n）= `@go-wind/admin-element`；vben 基座
  （preferences/stores/i18n/ui-kit，源码形态包，宿主随本版升到 0.1.5，中途修复 json-bigint
  拖累 JsonViewer）= `@go-wind/admin-vben`。全部经 go-wind-ui 仓 changesets 发版，本端
  `pnpm update <包>` 升级。**升级注意：三端 import 拓扑变化，二开者按
  [docs/adopt-one-frontend.md](./docs/adopt-one-frontend.md) §7 的目录所有权契约与 merge
  runbook 处理升级冲突（lockfile/generated 不手解）。**
- **三端 locale 按模块拆分（破坏性）**：共享登记缝消灭——locale 按模块拆文件、
  react 删除 hooks barrel；core 文案收归宿主全量自持（包内死数据清空，深合并逐键覆盖）。
  二开升级冲突面收窄为"一模块一文件"。

### 新增

- **租户回收站**（issue #3）：删租户不再物理删除——delete 停车（软删 + 带旁路的软删拦截器，
  唯一索引×软删的约束映射一并处理），`/tenants/trash` 列表 / `/tenants/{id}/restore` 恢复 /
  `/tenants/{id}/purge` 彻底清除三个 RPC；三端同一管理页 active/trash 两态切换。
  **部署注意：三个新端点须重启后端（二进制内 openapi.yaml 已重建）后在管理页「接口同步」
  登记 Api 表，否则租户闸门 fail-closed 403。**
- **渐进式验证码**（issue #1 建议项）：登录不再常显验证码——同一 ip+用户名的失败计数达到
  阈值（`captchaRequiredThreshold`，现值 1）后才强制；验证码 id/value 经 `X-Captcha-Id` /
  `X-Captcha-Value` Header 传递，后端以 `CAPTCHA_REQUIRED` / `CAPTCHA_INVALID` reason 驱动
  三端登录页点亮验证码字段；Redis/验证码服务不可用时 fail-open。
- **菜单 IconPicker（react 先行，ele/vben 待移植）**：菜单抽屉新增可搜索图标选择器，
  列表直接穿图标展示（依赖下方 menu meta 双 bug 修复打通）。
- **标签标题全局更新器（react）**：登录页/错误页此前裸应用名——按路由 meta 全局更新 document.title。
- **存储键命名空间隔离**：三端 localStorage 键隔离（element/vben 去 undefined 前缀 + 泛化迁移，
  react 包键隔离随 `@go-wind/admin-react` 0.3.1 生效）——同机多项目部署不再互相污染。
- **响应式两道门禁**：<1024 视口顶栏面包屑整体隐藏（vben 本有 `hidden lg:block`，react/ele
  以同一谓词补齐，容量判据保留作第二道防线）；<720 视口分栏（左树右表/拆分面板）三端统一堆叠为纵向。
- **API 管理页方法列色标（vben）**：GET 绿 / POST 蓝 / PUT 橙 / DELETE 红（shared
  http-method 色表，antd 预设色对齐 react 基准）。

### 修复

- **后端 menu meta 双 bug**：UpdateMenu 的 field-mask 遇点路径（`meta.icon` 等）被拍平拒绝、
  NULL meta 列合并时被吞——菜单 meta 此前"保存 200 不落库"，IconPicker 链路正是被它挡住。
- **九项 UX 问题波**（issues #1/#2/#4/#5/#9 前端面）：三端登录文案统一、flow-form 查询区、
  组织树面板重构、左树组织页、权限抽屉选项缓存。
- **vue-element**：菜单页裸 `$t(meta?.title)` 遇空 title 行抛 SyntaxError 打崩 VxeTableBody
  （对齐 vben 守卫）；MenuDrawer 误传的 `prefix` 属性穿透根 div 撞 DOM 只读属性开抽屉必炸；
  密码眼睛统一 `PasswordToggle`（EP 2.14 空值不渲染图标 quirk，13 处清齐）。
- **vue-vben**：out-in+KeepAlive 路由视图 `:key=fullPath` 致查询变化跳过登录表单挂载（webview
  硬化系列，含 dev 双 i18n 实例、转场显式时长）；devtools null vnode 与存储前缀；树+表页混合列宽
  窄视口压扁出黑带（org-unit/position 弹性列补 minWidth）；工作台快捷入口实底 accent 灰块改
  前景色水洗；API 管理页 EP 风格死导出替换。
- **react**：org-unit 表格 scroll-y 钩子的 containerRef 未挂载致卡片下方留死区；antd6 TreeSelect
  弃用警告以 pnpm patch 迁移 pro-field 注入的旧 props（上游迁移后撤 patch）。
- **契约面**：`/tenants/trash` 逃出 gorilla 路由遮蔽（注册顺序修正）+ stub 补真实错误面；
  vue 两端 i18n 修复批次。

## [1.6.0] - 2026-11-09

### 新增

- **AI Agent 编排 M2/M3 全收官（九种节点 + 版本化 + 定时触发 + 对外 API）**
  （[docs/ai_agent_orchestration.md](./docs/ai_agent_orchestration.md)）：
  - **script 节点**：图内嵌脚本（Lua/JS，`execute()` + `__get_ctx/__set_ctx` 契约，
    一次性隔离沙箱执行，32KB 上限，script_log 审计）；
  - **版本化**：`sys_ai_agent_revisions` 快照表，每次更新且 graph 变化留 SAVE 底、
    恢复先 RESTORE 留底再写回（可逆），三端「版本历史」抽屉；
  - **parallel 并行节点 + frontier 波次执行引擎**：每波全部节点并发执行（goroutine
    栅栏后串行合并，无 map 并发写），parallel fan-out/波栅栏汇聚；环语义化——
    Tarjan 分量校验（环必经 condition 否则 400）+ 50 步预算，画布补回边软警示与
    condition branch 顺序赋值 bug 修复；
  - **subflow 子图节点**：跨应用复用（递归执行 + 深度预算 3 层 + inputMapping 模板
    映射），子图用量/trace 并入本跑；
  - **工具市场**：脚本 `tool.register` 注册 LLM 工具，chat/agent 工具循环自动枚举
    （required/optional → OpenAI schema），执行走引擎 execMu 串行 + script_log 审计；
  - **定时触发**：任务管理建 PERIODIC 行 `agent_run` 定时执行应用图（机器身份，
    结果可站内信回传）；
  - **对外 API**：AK/SK 换机器 JWT 调 Run（AiAgentService 补登记 Module_AI 模块）。
  三端画布/配置面板/i18n 全部对齐；画布/试运行打开时改用 Get 拉全量（不依赖列表行）。
  **部署注意：重启 + 「接口同步」（revisions/restore 新端点）。**
- **审计日志异步化**（[docs/audit-log-producer-design.md](./docs/audit-log-producer-design.md) §1）：
  六类审计落库改经 asynq 队列（`audit_log_write` 任务，at-least-once + 3 次重试），
  入队失败/asynq 未配置回退同步写（宁可慢不可丢）；api/login 两类保留事件时间
  （OccurredAt 覆写 CreatedAt）；Hash/Signature 留在 producer 侧不经队列。
- **通知归档集清理系统任务**：每小时清超保留期的 `notification_dispatch` 归档载荷
  （含明文验证码，不能永久躺在 Redis）；保留期 env `NOTIFICATION_ARCHIVED_RETENTION_HOURS`
  （缺省 24h、下限 1h）。
- **任务系统跨租户同名 PERIODIC 并存（根治）**：entryID 按行账本 +
  `RemovePeriodicTaskByID` 精准注销，同名任务各租户并存注册互不干扰；
  Update 覆盖与 RestartAllTask 累积两类孤儿调度项泄漏同步消除。
- **打印模板对租户开放 + 模板数配额**（[docs/print_template.md](./docs/print_template.md) §7）：
  `Module` 新增 `PRINT=12`、`QuotaType` 新增 `TEMPLATE_COUNT=5`；
  删租户管理员端点黑名单的 print-templates 行、菜单改双码授权；
  `PrintTemplateService.Create` 入口按租户模板数配额拒绝（fail-open）。
  **部署注意：重启 → 「接口同步」→ 「菜单/权限同步」→ 套餐白名单补 PRINT 行与配额行。**
- **任务管理注册面扩展**：`agent_run`（定时执行 Agent 图）、`ai_query_run`（定时问数，
  补注册此前缺失的订阅——原为死代码）两个类型入注册面。
- **React 启动加载页**：React 挂载前空白窗口期占位 + bootstrap 失败兜底。
- **偏好抽屉「复制偏好设置」**：react/ele 落地（复制与出厂默认的增量，对齐 vben）。
- **ErrorFallback 可配置错误上报端点**：`VITE_ERROR_REPORT_ENDPOINT` 配置后生产环境
  错误自动 POST 上报（留空仅控制台）。

### 修复

- **「权限同步」MERGE 化（按 code 原位更新保 id）+ 权限删除级联补全——角色授权链漂移根治**：
  权限同步此前对业务权限行删除重建（换 id），挂在权限 id 上的角色授权（sys_role_permissions）、
  策略联动行（sys_permission_policies）、租户管理员模板副本引用全部被打成孤儿——租户管理员
  的业务权限授权在每次「权限同步」后静默清零。现按稳定键 `code` 增量对齐：已存在原位更新
  （保 id、不触碰管理端手工停用的 status）、缺失才插入、派生集消失的删行并**级联清理角色授权/
  端点/菜单绑定/策略行**；管理页单删权限同样补齐级联（此前角色绑定残留悬空）。种子引用全面
  去硬编码 id：模板权限的菜单/端点集播种期动态解析（平台管理员=当前全量；租户管理员=全部
  端点−平台专属 path 前缀黑名单，**新增平台专属端点须登记黑名单**），角色按权限 code 解析、
  分组按 GroupName 解析；启动播种时序显式化（菜单→接口→权限→角色）。proto 与三端前端零改动。
- **菜单授权绑定改以全路径快照为准 + 种子引用全面语义化，授权体系对"删了再加"完全免疫**：
  菜单绑定此前存 `menu_id` 外键，菜单同步 REPLACE（清空重建、全部换 id）曾让角色-菜单授权
  整批漂没；现绑定存菜单全路径快照（与菜单同步 MERGE 的身份键同形），REPLACE 重建后同路径
  新行照常命中、导航零漂移；菜单行被删除时按全路径级联清绑定；历史 menu_id 绑定由启动期一次性
  迁移回填（含按父链拼接全路径与绝对路径子菜单的原样语义）。种子引用同步去除全部硬编码 id：
  模板权限的菜单/端点集改为播种期动态解析（平台管理员=当前全量菜单+全部端点；租户管理员端点
  =全部端点−平台专属 path 前缀黑名单 `TenantManagerDeniedApiPrefixes`，**新增平台专属端点须
  登记黑名单**），角色按权限 code（`DefaultRolePermissionCodes`）解析，分组按 GroupName 解析
  （默认权限组播种内聚进权限播种，消除"组晚于权限播种靠自增补位"的时序约定）；绑定表清理的
  保留集从硬编码"种子权限 1/2/3"改为按权限 code 前缀解析。proto 与三端前端零改动。
- **API 授权绑定改以端点身份为准，根治「接口同步」授权漂移**：权限点的接口绑定此前存
  `api_id` 外键，而「接口同步」以 Truncate + 顺序重编号全量重建 Api 表且行序随机——每跑
  一次同步全体 API id 洗牌，绑定随之漂移到无关端点（部分角色被静默授权从未勾选的接口、
  原有接口反而失权），单删 API 亦不清绑定留下孤儿引用。现绑定落库时一次性解析为
  `(path, method)` 端点快照（与 authorizer 策略、租户闸门的裁决键同形），接口同步改为按
  自然键 `(path, method)` 单事务 MERGE 增量对齐（id 与绑定永不漂移；spec 移除的端点删行
  并同事务级联清绑定；同步窗口不再全表清空，租户闸门 fail-closed 的全租户 403 窗口缩到
  毫秒级）。API 的 `path`/`method` 为身份字段不再接受修改（要变更=删旧建新）；绑定提交了
  已不存在的接口引用将整体拒绝并附缺失明细，不再静默丢弃。历史 `api_id` 绑定由启动期一次性
  迁移回填（旧列旧索引随之摘除）；**历史绑定可能已被历次重编号漂污，升级后请在权限管理页
  核对一遍（重新勾选保存即以当前端点为准自愈）**。模板权限种子的接口引用同步收敛为
  「播种当下真实存在的端点」（平台管理员=全部端点，不再依赖硬编码 id 段）。proto 与三端
  前端零改动。

- **「权限同步」MERGE 化（按 code 原位更新保 id）+ 权限删除级联补全——角色授权链漂移根治**：
  权限同步此前对业务权限行删除重建（换 id），挂在权限 id 上的角色授权（sys_role_permissions）、
  策略联动行（sys_permission_policies）、租户管理员模板副本引用全部被打成孤儿——租户管理员
  的业务权限授权在每次「权限同步」后静默清零。现按稳定键 `code` 增量对齐：已存在原位更新
  （保 id、不触碰管理端手工停用的 status）、缺失才插入、派生集消失的删行并**级联清理角色授权/
  端点/菜单绑定/策略行**；管理页单删权限同样补齐级联（此前角色绑定残留悬空）。种子引用全面
  去硬编码 id：模板权限的菜单/端点集播种期动态解析（平台管理员=当前全量；租户管理员=全部
  端点−平台专属 path 前缀黑名单，**新增平台专属端点须登记黑名单**），角色按权限 code 解析、
  分组按 GroupName 解析；启动播种时序显式化（菜单→接口→权限→角色）。proto 与三端前端零改动。
- **菜单授权绑定改以全路径快照为准 + 种子引用全面语义化，授权体系对"删了再加"完全免疫**：
  菜单绑定此前存 `menu_id` 外键，菜单同步 REPLACE（清空重建、全部换 id）曾让角色-菜单授权
  整批漂没；现绑定存菜单全路径快照（与菜单同步 MERGE 的身份键同形），REPLACE 重建后同路径
  新行照常命中、导航零漂移；菜单行被删除时按全路径级联清绑定；历史 menu_id 绑定由启动期一次性
  迁移回填（含按父链拼接全路径与绝对路径子菜单的原样语义）。种子引用同步去除全部硬编码 id：
  模板权限的菜单/端点集改为播种期动态解析（平台管理员=当前全量菜单+全部端点；租户管理员端点
  =全部端点−平台专属 path 前缀黑名单 `TenantManagerDeniedApiPrefixes`，**新增平台专属端点须
  登记黑名单**），角色按权限 code（`DefaultRolePermissionCodes`）解析，分组按 GroupName 解析
  （默认权限组播种内聚进权限播种，消除"组晚于权限播种靠自增补位"的时序约定）；绑定表清理的
  保留集从硬编码"种子权限 1/2/3"改为按权限 code 前缀解析。proto 与三端前端零改动。
- **API 授权绑定改以端点身份为准，根治「接口同步」授权漂移**：权限点的接口绑定此前存
  `api_id` 外键，而「接口同步」以 Truncate + 顺序重编号全量重建 Api 表且行序随机——每跑
  一次同步全体 API id 洗牌，绑定随之漂移到无关端点（部分角色被静默授权从未勾选的接口、
  原有接口反而失权），单删 API 亦不清绑定留下孤儿引用。现绑定落库时一次性解析为
  `(path, method)` 端点快照（与 authorizer 策略、租户闸门的裁决键同形），接口同步改为按
  自然键 `(path, method)` 单事务 MERGE 增量对齐（id 与绑定永不漂移；spec 移除的端点删行
  并同事务级联清绑定；同步窗口不再全表清空，租户闸门 fail-closed 的全租户 403 窗口缩到
  毫秒级）。API 的 `path`/`method` 为身份字段不再接受修改（要变更=删旧建新）；绑定提交了
  已不存在的接口引用将整体拒绝并附缺失明细，不再静默丢弃。历史 `api_id` 绑定由启动期一次性
  迁移回填（旧列旧索引随之摘除）；**历史绑定可能已被历次重编号漂污，升级后请在权限管理页
  核对一遍（重新勾选保存即以当前端点为准自愈）**。模板权限种子的接口引用同步收敛为
  「播种当下真实存在的端点」（平台管理员=全部端点，不再依赖硬编码 id 段）。proto 与三端
  前端零改动。

### 安全性

- **封堵三处 P0 越权破口（平台/租户权限体系）**：① `PUT /admin/v1/me` 此前接受全字段写入，
  任意登录用户可给自己绑定任意角色（含平台管理员）刷新令牌后越过全部平台闸门——现已按
  资料字段白名单重建请求，并配套仓储层角色归属校验（跨租户/平台角色绑定一律拒绝）；
  ② 任务管理（创建/更新/删除/控制/启停全部）此前任何租户用户可调，可借 `backup` 任务导出
  全平台核心表、借站内信广播读任意租户信件、停摆平台全部周期调度——现已统一收归平台管理员；
  ③ 脚本沙箱的缓存模块此前可读写任意 Redis 键（含全体用户访问/刷新令牌明文、MFA 密钥、
  一次性验证码，甚至伪造会话）——现已强制命名空间隔离 + 扫描限量 + 写入限长。
- **敏感接口补服务内管理闸门**：修改他人密码、在线会话列表/强制下线、AK/SK 签发轮换吊销、
  角色与用户新增修改删除、脚本日志清理等管理员动作，此前仅依赖路由层鉴权（出厂 authz 引擎
  为 noop 全放行），任意租户普通用户持合法令牌即可越权调用——现已全部补齐租户/平台管理员
  旗标校验；在线会话列表同步增加租户过滤，强制下线增加会话归属校验。**升级注意：此前用
  普通用户身份调过这些接口的自动化脚本，升级后将收到 403，需改用管理员凭据。**
- **找回密码/换绑验证码加固**：验证码改为密码学随机生成；校验原子化并带失败锁定
  （连错 5 次即作废强制重发）；发码增加 60 秒频控（找回密码侧静默保持防枚举口径）。
  此前六位数字码可在 10 分钟有效期内在线爆破接管任意已知邮箱账号。
- **凭据与会话生命周期**：用户冻结/禁用/删除后即时吊销其全部存量会话（此前冻结后未过期
  令牌仍可用最长 1.5 小时）；刷新令牌吊销/改密/强踢时同步清除宽限集合（堵住吊销后 60 秒
  窗口内旧令牌换新会话的旁路）；SSO 登录校验 IdP 的 email_verified 声明（防 IdP 侧未验证
  邮箱接管本地账号）。
- **对象存储与导出加固**：上传落点改由服务端强制决定（桶按内容嗅探、对象名服务端生成），
  此前可指定任意桶覆写备份对象；直取桶/键与代取远程 URL 两种下载方式收归平台管理员，
  业务下载一律走按租户过滤的文件元数据；审计导出 CSV 对公式前缀字符做中和（防 Excel
  打开执行）。
- **审计日志脱敏**：API 审计请求体改为 64KB 快照 + 敏感键（password/secret/token/apiKey 等）
  递归遮蔽——此前明文 AI key、SMTP 密码、用户密码与最长 10MB 的上传体全量落审计表。
- **AI 能力护栏**：智能问数接入 AI_TOKENS 月度配额与用量记账（此前绕过计费）；对话历史中的
  SQL 过同款护栏消毒；租户路径拒绝结构 OR 与 SQL 注释两种绕过形态；知识库文档入库接入
  配额、限制单片数并改为逐批向量化；docx 上传解压前预检条目大小（防 zip 炸弹）。
- **服务端 PDF 渲染（打印模板）HTML 清洗**：送 headless Chrome 前剥离脚本/iframe/事件属性，
  拒收指向私网/回环/云元数据地址的资源 URL（此前可借 iframe 把内网页面渲染进 PDF 回读，
  即可读 SSRF）；渲染并发限流。关闭（默认）时前端仍可走浏览器打印，不受影响。
- **pprof/Swagger 默认关闭首次真实生效**：`server.rest.enable_pprof/enable_swagger` 配置项
  此前形同虚设（上游 kratos-bootstrap rpc 的 mux 未命中路由会兜底到 DefaultServeMux，
  而 net/http/pprof 在包 init 时无条件向其注册）。上游已修复（rpc v0.1.4），本仓配置
  `false` 现在真实关闭 `/debug/pprof/*` 全部端点（未关闭时为未认证内存转储与 CPU DoS 面）。
  本仓两开关出厂默认均为 false。
- **三端前端加固**：vue-element/vue-vben 登录守卫补 redirect 同源校验（堵开放重定向）；
  三端锁屏密码改存 sessionStorage（不再明文落持久盘）；打印预览 HTML 经 DOMPurify 消毒
  （堵模板 html 元素注入接管管理员会话）；vue-vben axios 1.7.9 → 1.16.1（CVE 修复）；
  go-wind 栈（go-wind-bootstrap v0.0.2）HTTP 传输新增默认关闭的 pprof 诊断端点开关。
- **依赖升级**：kratos-bootstrap rpc v0.1.3 → v0.1.4（enable_pprof 修复）。

### 变更

- **角色编辑改权限保存不生效修复**：角色更新链路的权限/组织单元/字段权限关联此前只认
  显式 field-mask 声明——前端编辑抽屉整表单提交（无 mask）时关联载荷被静默丢弃，
  保存 200 但权限不落库。现全量更新语义下载荷非 nil 即处理（显式空数组=清空、
  未设置=保持原值）；角色删除遇行不存在改 404。
- **AI 智能问数租户谓词结构化强制**：租户路径新增逐查询块校验——每个查询块的
  `tenant_id = <本租户>` 合取条件数必须覆盖该块白名单表引用数，多表 JOIN 漏滤
  主表、子查询/派生表内表不过滤、CASE 内藏谓词等穿透形态全部拒绝；对话历史中
  被判不合规的 SQL 不再回传模型（防指令模仿）。
- **口令传输加密重构**：登录/改密/建用户/重置的口令改为混合信封传输
  （随机 AES-256-GCM 会话密钥 + RSA-2048 OAEP 包裹，公钥静态内置前端无分发
  替换面；私钥服务端 env `GOWIND_PASSWORD_RSA_PRIVATE_KEY` 配置，内置开发对
  仅限本地）。旧 AES 形态过渡兼容（前端切换完成前双格式并存）。
  **生产部署**：设置 `GOWIND_PASSWORD_RSA_PRIVATE_KEY` 并将前端
  `VITE_PASSWORD_RSA_PUB` 替换为同对公钥（构建期注入）。
- **可观测与运维加固**：五类审计与登录限流的客户端 IP 支持可信代理链解析
  （env `GOWIND_TRUSTED_PROXIES`，未配置时 X-Forwarded-For 一律不信任，
  直连部署防伪造）；bcrypt 口令哈希 cost 10 → 12（存量哈希兼容）；全站安全
  响应头（nosniff/X-Frame-Options DENY/Referrer-Policy/HSTS）；图形验证码
  校验失败即销毁（堵在线试猜窗口）；AI 出站调用补超时与检索 topK 钳制；
  签名媒体 URL 有效期 1 年 → 30 天（存量旧签名自然过期）。
- **三端前端加固**：vue-vben 构建期注入 CSP meta（对齐 react/vue-element）；
  vue-vben 生产构建剥离 console；MFA 登录挑战补同码重放防线与用户状态复核；
  登录令牌相关源码日志清理。
- **依赖升级**：kratos-bootstrap rpc v0.1.4（enable_pprof 开关修复，详见上文
  安全性节）；下游家族（cms/quant/im/iot/shortplay/shop/oa/erp/kanban/ledger/
  uba/admin-template）同步该依赖升级与角色修复。

### 变更

- **对象存储 MinIO → SeaweedFS**：MinIO 社区版已于 2026-04 停止维护并归档仓库，compose 依赖切换为
  SeaweedFS（`chrislusf/seaweedfs:4.51`，S3 兼容网关单进程）。容器服务名/主机名沿用 `minio`、
  S3 API 端口仍为 9000——`oss.yaml` 与 hosts 映射零改动；代码侧仍走 minio-go SDK 的标准 S3 语义，
  Go 代码零改动。配套调整：凭证从镜像环境变量改为 compose 挂载的
  `backend/scripts/docker/seaweedfs/s3.json`（identities，须与 `oss.yaml` 凭证一致）；Web UI 从
  9001 迁至 9333；bucket 由应用侧 `EnsureBucketExists` 自动创建（`MINIO_DEFAULT_BUCKETS` 移除）。
  全链路经 `pkg/oss` live test（19 用例，含真实 PutObject 流式签名、Range 直读、建桶后回读）与
  预签名 PUT/GET 真实网络回放验证通过。存量 MinIO 数据用任意 S3 客户端按桶镜像迁移（如
  `mc mirror`），详见 [docs/backend_file_upload.md](./docs/backend_file_upload.md)。
- **套餐欠账三件套**（[docs/plan_billing.md](./docs/plan_billing.md) §10）：
  ① 菜单层的套餐模块白名单接上递归——`filterMenusByPlanWhitelist` 此前只遍历顶层节点，
  而 `sys_menus` 根节点全不带 `module`、带 `module` 的全是叶子 ⇒ 白名单实际过滤面为 0；
  现递归过滤整棵树（不在白名单的叶子连子树剔除、未归类放行、容器子项全被剔时一并丢弃）。
  ② `ComponentToModule` 前缀匹配前归一化连字符→下划线——react 端页面目录
  `app/internal-message/` 跑「菜单同步」不再让 `module` 漂成 NULL（决策点 10 方案 A 变体）。
  **升级注意：白名单真正生效后，租户侧边栏可见集按套餐白名单收缩——此前依赖
  "白名单从未过滤"的部署，升级后未归入套餐的模块叶子会从侧边栏消失；存量 NULL 行跑一次
  「菜单同步」即可按新归类归位。**
  ③ `CleanupTenantData` 删表清单对齐 ent 中全部 43 张带 `tenant_id` 的表——此前少删
  4 张（AK/SK、角色字段权限、角色-组织单元、用户 MFA 因子），AI/BI/打印模块落地后又
  静默涨到 14 张；新增源扫描守卫测试钉住清单完整性。

### 新增

- **AI Agent 编排 HTTP 节点（M2，三端齐平）**（[docs/ai_agent_orchestration.md](./docs/ai_agent_orchestration.md) §2.1）：
  图 DSL 新增 `http` 节点——URL/方法/请求头/请求体全部支持模板（引用上游节点输出），
  出站请求的 `status/body/contentType` 写入节点上下文供下游 LLM/条件节点引用；
  SSRF 防线与 RenderPdf 同源（scheme 白名单 + 私网/回环/云元数据拒绝 + 解析后逐 IP 复核），
  方法白名单、响应体 64KB 读上限、入上下文 8KB 截断、超时 1-60s 钳制。
  三端画布同步（节点面板/配置表单/卡片摘要），i18n 中英。**部署注意：与既有端点同服务，无需接口同步。**
- **BI 仪表盘版本历史**（[docs/bi_dashboard.md](./docs/bi_dashboard.md)）：新增
  `sys_bi_dashboard_revisions` 快照表——每次成功保存把保存前的 payload/name/version 留一行
  （随主表级联删除、入租户清理清单）；`ListRevisions`/`RestoreRevision` RPC，恢复前先留底
  当前版本（可逆）。三端管理页行内「版本历史」弹窗（列表 + 恢复，react 先行、ele/vben 同批移植）。
- **打印模板 AI 一句话生成（M4-1，react 先行）**（[docs/print_template.md](./docs/print_template.md) §7）：
  `POST /admin/v1/print-templates:generate`——描述单据要素（如"出库单，含明细表/合计/签字区"）
  → 默认 AI provider 产出 TemplateData → 服务端护栏校验（payload/元素类型/嵌套深度上限、
  顶层键与元素键白名单、`{field}` 占位符格式校验、几何与边距钳制，html 元素类型 fail-closed
  拒绝）→ 返回未入库，前端预览确认后走既有创建链保存。走 AI_TOKENS 月度配额与用量记账
  （与智能问数同款链路）。三端同批接入：打印模板管理页新增「AI 生成」入口（react/ele/vben），
  产物载入设计器确认后保存。**部署注意：新端点须 `make openapi` 重建二进制内 openapi.yaml
  并重启后在管理页「接口同步」登记 Api 表，否则租户闸门 fail-closed 403。**
- **文档勘误**：Agent 编排 ele/vben 画布（c6504f7a）与通知渠道 M2 三端移植（fd708496）
  此前已完成，`ai_agent_orchestration.md`/`notify_channels_expansion.md` 的"未排期"状态
  标记已同步。
- **SSE 事件契约收口**：`TestPublishedEventsReachAllFrontends` 源扫描守护——Go 注册表的每个
  事件字面值必须出现在三端事件名常量表里，新增事件漏改某一端 CI 即红（此前"漏加一端静默
  失效"的已知问题收口）；`sse_architecture.md` §8 同步（事件实为四个，Agent 试运行推送
  `ai_agent_run` 早已三端落地）。
- **打印 M4-2 脚本渲染前钩子挂点分析**：printData（行数据）完全在浏览器侧绑定，
  服务端脚本钩子够不着——唯一可硬做的"脚本改写成品 HTML"既开 HTML 注入面直送 Chromium
  又无真实调用方，判为当前架构下不成立，成立条件（输出链 v2：行数据上送服务端
  bindData）已记入 [docs/print_template.md](./docs/print_template.md) §7，需求驱动再立项。

## [1.5.0] - 2026-10-29

### 新增

- **BI 仪表盘（设计器 + 大屏渲染）**：图表可视化编排（@go-wind/bi-* 设计器：柱状/折线/
  饼图/仪表盘/雷达等图型、拖拽网格、跨图联动、下钻、九套主题预设），仪表盘/大屏持久化
  入库（`bi_dashboards` 表：payload 为设计器 schema JSON 服务端不解析、版本乐观锁防并发
  覆盖、内置模板禁删可复制派生、租户隔离）。三端同构入口：「BI 分析」→ 仪表盘渲染
  （`?id=N` 渲染库中行）、设计器（`?id=N` 加载库中仪表盘自动保存回写；无 id 本地草稿）、
  仪表盘管理（列表 + 全屏设计器抽屉 + 复制/删除）。演示数据 static 内嵌；真实业务由宿主
  经数据集 resolver 注入。页级全屏（仪表盘/设计器均可）。内置「基础仪表盘模板」启动播种。
  详见 [docs/bi_dashboard.md](./docs/bi_dashboard.md)。
- **打印模板（单据打印设计器）**：可视化拖拽设计打印模板（文本 / 表格 / 条码 / 二维码，毫米精确
  布局，多页跨页表头），内核 fork 自 worm-vue3-print（MIT，go-wind-print 仓自维护）。模板按资源
  绑定（resourceKey），任意列表行可一键打印——模板匹配精确绑定优先、通用模板（未绑定）兜底；
  支持勾选行批量打印（合并为单文档，份间自动分页）。输出链：浏览器打印 / 服务端 PDF
  （`POST /admin/v1/print-templates:render-pdf`，后端 Chromium 渲染，Docker 构建参数
  `WITH_PRINT_BROWSER=1` 启用浏览器层）/ 静默打印（对接 worm 客户端）。三端管理页齐备
  （暗色适配、复制内置模板派生），内置种子含通用 A4/A5 模板与用户工牌演示。设计/部署详见
  [docs/print_template.md](./docs/print_template.md)；采用者给自己的模块接打印见
  [docs/crud_module_guide](./docs/crud_module_guide/README.md) 行打印节。

### 变更

- 亮色模式首次拥有自己的设计 token（react）：此前浅色整端只有暗色一套 token，亮色全走
  antd `defaultAlgorithm` 的派生值——画布、容器、边框、大圆角没有一处是按规范落的，
  "亮色发平、卡片没有浮起感"的真因就在这里。现补 `lightTheme.ts` 与卡片静止/悬浮两档投影。
- 搜索卡与列表卡并到同一层级档（三端）：**投影只表达层级，不表达"这是块卡片"**。react 原先
  搜索卡吃 `shadow-md`、列表一条投影都没有，读起来像搜索卡压在列表上面；vue-element 四张卡
  吃 Element Plus 的 12px 全向晕，α 比本端自己的悬浮档还重、且没有 Y 偏移。现三端静止卡同取
  §2.2 的 `0 1px 2px rgba(0,0,0,.05)`（vue-element 暗色沿用本端 `.el-card` 定过的黑 α 轻投影）。
- 卡片内缩归一为单一来源，内容落到同一条竖线（三端）：搜索字段、工具条、表头文字此前分别落
  45px / 21px / 13px——盒子对齐了、内容没对齐。现统一 20px 内缩，react 单行搜索卡高度
  117→85px。vue-element 的第三条间距来源藏在 JS 里（表格高度计算在 CSS padding 之外又预留
  20px，实测叠成 36px 空档），一并交回 CSS 管。
- 搜索卡→列表卡、表格→分页的间距统一到 16px；分页器下方留白由卡片内缩提供，不再上下各写一份。
  （其后按用户实测反馈把 vue-element 的搜索卡→列表卡收到 12px，这一档三端暂不同值，见 §2.6 该行注。）
- vue-element 卡片圆角 8→12（§2.4 大容器档，三端里它是唯一离群者），骨架卡同步镜像，
  避免"骨架→真卡"切换时跳形；圆角阶梯保持外 > 内（卡片 12 > 输入 8 > 按钮 6 > 表格面 6）。
- 侧栏折叠动效收成一条 240ms 时钟（react）：原先四项参与属性各自时长不同，图标位移 100ms 就
  走完、面板还在动 300ms，读起来"生硬"。路由切换入场过渡与点击波纹同时接回。

### 修复

- 一批"写了但从未生效"的暗色适配规则：react 偏好抽屉等 5 个 `.less` 仍用 antd v5 的 cssVar
  名（v6 下整块空转）、页签栏一段死"暗色适配"块、聊天卡上的白 α 投影（§2.3 要求暗色投影走黑 α）。
- 暗色占位符收回三级档 `#6E7681`（react）：照抄浅色值会让提示语跳到与已输入内容同一优先级上。
- 语义色文字档三端接上同一组值：link / text / plain 按钮与 tag 的前景走 `--gowind-*-text`，
  不再吃基准色（白字在 `#FF3860` 上只有 3.51:1）。
- vue-element 的一条机制错判：`_element-plus.scss` 顶部 `@forward ... with (...)` 的设计 token
  map **到不了运行时**（EP 样式按预编译 CSS 引入），文档原记的"浅色边框 `#E4E4E7` 由该 map 落地"
  从未生效——卡片描边现由本端自建 `--gowind-card-border` 承担。
- 暗色侧栏展开的子菜单面板不再比侧栏更暗（react）：一块 `rgba(0,0,0,.22)` 的"凹陷底"与
  §4 的"父级展开链路只做文字/图标提亮，不铺底色"直接冲突，实测与侧栏只差 1.049:1——起不到
  分组作用、又让三端里只有 react 的菜单看着多出一层。收平走 token 而非删 CSS：antd 出厂的
  `darkSubMenuItemBg` 是 `#000c17`，只删那条 `!important` 反而会露出更黑的藏青井。
- 聊天页两张卡不再挂浮层晕（vue-element）：`.chat-card` 与四张 Pro 卡并列为页面容器，却仍吃
  `--el-box-shadow-light`——亮色 `0 0 12px 12% 黑`、暗色实测 `0 0 12px 72% 黑`，正是本端为
  `.el-card` 定档时点名"会在窄间距卡片间叠出黑缝"的那一档。现改走 `--gowind-card-shadow` /
  `--gowind-card-border`，与 Pro 卡同档（亮 `0 1px 2px 5%` + `#E4E4E7`、暗 `0 1px 2px 36%` + 8% 白），
  明暗两态实测与 react 同值。设计文档原把"聊天页"记在浮层一档，一并纠正。
- 浅色页签选中态不再铺中性灰底（react）：§4「温和配方」给浅色定的是**主色 15% 淡底**（vue-element 早已照做），
  代码却写成 `rgba(128,128,128,.12)`——压白栏合成 `#F0F0F0`，与页面画布 `#F1F3F6` 只差 1.008:1，读起来像白栏
  被抠了个洞而非"这页被选中"；且与 hover 的 `.08` 同色相、只差 α，选中与悬停糊成一片。现改吃 `color-mix`
  淡蓝底（实测 `#D9E9FB`、对栏 1.24），描边退回透明、card 的字重一并收平；暗色那档本就是规范要求的中性灰，逐值未动。
- 暗色认证页占位符不再兼任标签却按注记上色（react）：登录页四个字段与 MFA 的验证码框都没有 `Form.Item label`，
  提示语是字段的唯一可读名称，却吃着全站 placeholder 的"退后"档——三级灰 `#6E7681` 在 L1 面板上只有 3.86:1。
  现只在认证表单作用域、且只在暗色提到次要档 `#8B949E`（实测 5.77:1），全站 token 与暗色那条 `!important`
  规则不动；浅色按用户判断保持原值（§2.2 本就记着 react 浅色 token 故意不含 `colorTextPlaceholder`）。
  四个字段加 MFA 输入框同时补上 `aria-label`，让字段名不再只靠颜色传达。
- 暗色折叠后弹出的子菜单浮层不再露出厂藏青（react）：那一层是浮层，按 §2.3 该吃 `#1C2128`，实测却是
  antd 出厂 `darkPopupBg` = `#001529`——比本项目的暗色蓝黑系更暗、更偏蓝，和抽屉/下拉摆在一起能一眼分出
  "两套黑"（不是可读性问题：`#F8FAFC` 在其上 17.61:1）。现给 `darkTheme.ts` 的 `Menu` 段补
  `darkPopupBg: '#1C2128'`；`darkItemBg` 保持出厂未动，它只喂根 UL，而那层早已被 `SiderMenu` 的
  inline `background: 'transparent'` 盖住。弹层的圆角 12 与黑 α 投影本就合规，逐值未改。

## [1.4.0] - 2026-10-15

### 新增

- AI Agent 编排（全栈，三端齐备）：Agent 应用 CRUD + 图执行引擎（五种节点：开始/
  知识检索/LLM/条件分支/结束；模板引用上游输出、条件表达式走 expr 语法）+ 可视化画布
  编辑器（react @xyflow/react 先行，vue-element / vue-vben 移植 vue-flow 版）+ 试运行
  SSE 流式执行（ai_agent_run 事件逐节点实时推送，运行轨迹先呈现、同步 trace 后覆盖）+
  运行台账（落库 + 行内抽屉浏览）。模型/知识库/配额复用 AI 模块既有链路；已部署实例：
  make openapi + 重启 + 「接口同步」（新端点 `/admin/v1/ai/agents*`）与「菜单同步」后可见。
- 通知渠道全量扩展（go-utils/notify 39 渠道接入，react 先行）：企业微信应用/钉钉工作通知/
  飞书应用/公众号模板消息/Telegram/Slack/Discord/Teams/Google Chat/Webex/Line/Matrix/
  Mattermost/RocketChat/Zulip、Bark/ntfy/Gotify/Server酱/WxPusher/Pushover/PushBullet/
  PushDeer、极光/个推、华为云/云片/Twilio/Vonage/WhatsApp 短信、Mailgun/SendGrid/Postmark、
  IFTTT/Join/Home Assistant、Datadog/Opsgenie/PagerDuty。新渠道配置整包存 settings 列
  （敏感字段加密落库、回显脱敏、留空不修改），配置表单按后端 schema 动态渲染（新增渠道
  只需一份字段声明）。台账/路由规则页新增「扩展渠道（EXT）」选项——告警与通知可路由到
  任一扩展渠道；阿里云/腾讯云短信拆为两个一级选项并入「短信 / 消息」分组。已部署实例：
  make openapi + 重启 + 「接口同步」后新端点生效。
- 短信通知渠道（阿里云 / 腾讯云，全栈三端）：通知渠道页可选「短信」类型，配置服务商访问密钥
  （加密存储、不回显）、短信签名与验证码模板；「测试发送」按渠道类型分派（邮件走测试邮件、
  短信发一条真验证码）。短信正文由服务商侧审核模板渲染，系统只填验证码——没有自由文本通道，
  因此路由规则页不提供 SMS 选项（无验证码的投递会明确失败）。已部署实例升级：重启前先
  `make openapi`（新端点 `POST /notification-channels/{id}/send-test` 需在管理页
  「接口同步」重建 Api 表后才可达）；台账 `event_type` 枚举加 `CHANNEL_TEST_SMS` /
  `PHONE_BIND_CODE` 两值（迁移自动加列）。
- 忘记密码支持手机号：输入绑定的手机号即走短信验证码（需已配置启用的短信渠道），邮箱路径不变；
  绑定联系方式接口同步启用手机号分支（验证码经短信下发，通过后写入手机号登录凭证）。
- 通知投递台账新增服务商侧消息 ID 列（Receipt.ProviderID），跨系统对账有据可查。

### 变更

- 通知发送层下沉 go-utils/notify 子模块（本仓 channel 包收薄为适配层）；SMTP 渠道
  新增发件人显示名 smtpFromName。
- 三端新建/编辑表单统一由弹窗改抽屉（AI Agent、路由规则、通知模板、监控告警、渠道、
  改密、MFA 绑定、知识库文档管理等十余处），长表单不再挤在弹窗里。
- vue-vben 端去微服务单包化：26 个 workspace 框架包并入 framework/，workspace 归零、
  全工程唯一 node_modules——采用者克隆即用，不再依赖 workspace 拓扑。

### 修复

- 设计语言对齐扫尾（三端）：登录/品牌面板与插画硬编码色接回 token、图表与画布元素
  显式取 token 不吃 CSS 层叠、固定列 hover 漏字、空表格占位行禁 hover 高亮、
  vben vxe 暗色表头/行 hover 配色对齐设计语言、抽屉暗色底色统一 L1 表面 #111827。
- vue-vben 画布/抽屉系列修复：分组下拉注册名、Drawer/Empty 未注册整块不渲染、
  抽屉表单 Switch 被 w-full 撑满整行、AI 页新建按钮 icon+文本竖排、画布抽屉盖不住
  布局侧栏 + fitView 竞态、dev API 改走 vite 代理同源转发（直连被 CORS 拦）、
  pnpm dev 起不来的 rimraf 死引用。

## [1.3.0] - 2026-10-08

### 新增

- 概览组新增「工作台」页（概览 → 分析页 + 工作台，二级菜单定型）：三端同构聚合页，
  含欢迎横幅、常用页面快捷入口、我的站内信摘要（未读数）、我的活跃会话；数据全部
  复用既有接口，无新增后端资源。种子菜单新增 Workspace 行（归类 DASHBOARD 模块，
  平台/租户管理员默认可见）；已部署实例按既有口径升级：任一端「菜单同步」（MERGE）
  补菜单行后，在「权限管理」里把它勾给相应角色即可见。

### 修复

- 动态后端路由（`app.accessMode: backend`）react / vue-element 两端修复并全量实测：
  react 修 vue-router 风格菜单树导致的创建卡死（嵌套绝对路径归位为目录组内相对路径、
  目录组缺省重定向、补 `/` 根落地路由）、后端组件路径归一（剥 `/app` 段与扩展名、
  下划线→横线）与菜单/面包屑/标签页标题 i18n（种子键位补进 routes 文案表）；
  vue-element 修 `BasicLayout` 误映射到空壳布局（后端模式整页空白）、组件路径
  `/app` 前缀对齐与横线/下划线混存兜底、种子键标题翻译。实测通过后两端默认值
  均保持 `frontend`（前端路由），三端口径不变。

## [1.2.0] - 2026-10-04

### 新增

- 企业 OIDC SSO 登录（全栈，三端齐备）：授权码流 + Redis state 单次有效，环境变量
  opt-in 接入；真实 Keycloak 实测修两处（SsoLogin 补隐私层绕过、user_repo nil mask
  守卫）；Keycloak 演练环境（deploy/sso）与 CI 冒烟 e2e 防回归。
- 通知域 P3 收官（两片）：用户通知偏好（静音时段 + 分类退订）与通知模板管理/渲染
  全栈落地，事务性邮件按约定 code 可被模板覆写（无模板回落 mailtext）；偏好 tab 与
  模板管理页三端齐备。
- 监控告警联动：指标阈值规则 + 周期评估 + 经通知域分发；告警/恢复通知文案按收件人
  偏好语言渲染；告警规则页三端齐备。
- 审计日志服务端导出：XLSX / CSV 全量流式下载（突破客户端一万行上限），覆盖五类
  审计日志、AI 用量流水与通知投递台账，三端入口统一。
- 套餐配额硬执行与水位告警：USER / STORAGE / API_CALL 等四类配额接入租户闸门与
  业务入口，配额水位提前告警经通知域推送；租户自助配额用量面板（个人中心）三端齐备。
- 用户偏好语言：locale 字段 + 事务性邮件、告警通知、AI 审计日报均按收件人偏好语言渲染。
- 租户白标：登录页按租户编号渲染 Logo / 名称（免鉴权公开查询），三端齐备。
- 系统级常驻任务可视化：asynq Inspector 只读视图（方案 C'，零新表），三端任务监控页齐备。
- 备份恢复工具链：RestoreCoreTables 空库恢复、备份桶超期对象生命周期清理、恢复演练文档。
- AI 工具调用：Function Call 协议层（多轮工具调用循环接进流式对话）+ `ai_chat_tool`
  SSE 帧工具调用可见化，三端对话 UI 齐备；语义搜索按调用者菜单权限裁剪，堵住越权检索缺口。
- 字段级权限铺开第二资源：Role（permissions 权限集）。
- 登录策略 REGION 维度真实现，MAC 维度移出三端下拉（对齐文档 7.3）。
- react 补齐 /dashboard/analytics 分析页；全局搜索面板三端统一（vben 形态为基准）。

### 变更

- 通用代码三批下沉 tx7do 家族库（架构理顺，业务行为不变）：netutil / doctext / mailer /
  fieldperm / eventbus / sqlutil 与 crypto / password / converter / ossutil / auditutil /
  authorizer / sliceutil 下沉 go-utils；脚本宿主的钩子注册表、语言无关模块框架 + HTTP
  出站护栏（`SCRIPT_HTTP_ALLOWED_DOMAINS`）、Lua 宿主桥下沉 go-scripts（本仓保留编排器
  与业务桥接）；查看者标准上下文（UserContext / SystemContext）下沉 go-crud/viewer
  v0.0.8（本仓 pkg/entgo/viewer 缩为数据范围映射适配层）。
- 三端 dev 端口迁移 5xxx → 15xxx（react 15888 / vue-element 15777 / vue-vben 15666），
  避开姐妹仓默认段。
- 移除 oauth.proto 第三方绑定半成品与 LoginResponse.RefreshToken 残留字段（零消费方
  死代码清理）。
- 三端共享前端代码收敛为镜像并接 CI 防漂移：pagination 查询序列化、认证拦截器、
  updateMask 构建泛化（六处手写掩码退役）+ 白名单钉校验器与封闭扫描。

### 修复

- 租户侧边栏整箱清空（TenantRepo 读侧补 WithPlan 边回填）。
- 全局搜索三连修：react 补本地菜单匹配 / 结果点击导航 / Ctrl+K / 键盘导航；ele 菜单
  索引存裸 i18n key 导致中文永远搜不到，改存翻译文案并修键盘选中语义。
- vue-element 七处抽屉编辑不回填 / 编辑变新增，及通知模板表单项蒸发的根修。
- 三端登录框 Chrome 自动填充白底覆盖（-webkit-autofill 处理 + autocomplete 语义）。
- AI 问数 few-shot 注入按值 range 拷贝 proto 消息，修结构体复用引发的锁污染。

## [1.1.0] - 2026-09-29

### 新增

- AI 模块（全栈，三端齐备）：模型提供商管理（密钥加密存储 / 连通性测试）、
  SSE 流式对话（多会话 / 历史持久化 / 会话重命名）、用量配额记账与用量统计页
  （含当月汇总 RPC），并登记进业务模块枚举与套餐白名单映射链（租户按套餐开通）。
  详见 `docs/ai_module.md` 与教程第 10 章。
- 知识库 RAG：文档上传（txt / md / docx / pdf 抽取文本）→ 切片向量化（pgvector）
  入库 → 对话按知识库检索注入上下文；三端管理页与聊天知识库选择器齐备；
  向量重索引任务（ai_doc_reindex）、切片批量入库与 embedding 全链计量、
  切片表越万行自动建 HNSW 索引。
- 智能问数：自然语言 → 只读 SQL → 结构化结果与图表。四重护栏
  （仅 SELECT / 表白名单 / 强制租户谓词 / 行数上限）+ 只读事务，面向租户开放
  自助分析（双白名单）；多轮追问、结果自动图表（图表 / 表格切换）、
  订阅定时问数（ai_query_run：cron 执行 NL→SQL 后经站内信推送）；三端问数页齐备。
- AI 内容生成（表单助手）：场景预设提示词 + AiGenerateButton 通用组件，三端覆盖。
- 全局语义搜索：菜单向量化索引（pgvector），顶栏全局搜索接语义检索 API。
- AI 安全与异常洞察：分析页审计明细行为模式挖掘卡片、Dashboard 当日指标
  AI 图文解读、审计日报 AI 摘要任务（ai_audit_digest：定时聚合 + LLM 摘要 +
  站内信投递）；告警后端只回结构化事实，文案归前端 i18n。
- 脚本系统暴露原生 `ai` 模块：脚本可直调 LLM 对话。
- `docs/sys_config.md`：参数管理（sys_config）参考文档——键值模型、缓存读取器
  （负缓存 / 类型回退）、写路径与多实例 Redis 失效广播、内置参数按键补种、新参数接入
  步骤；接入 docs/README.md 参考层索引与教程 07 深读。

### 变更

- 列表加载态三态化（三端统一）：首屏表格形状骨架（复用列定义、与真实表同高）+
  250ms 阈值内不闪加载态 + 失败态与重试；列表页请求不再自行 catch，错误统一由
  表格记录日志并内联展示原始原因。设计语言规范 `docs/design-language.md` §4
  补「列表加载态」条。
- README（三语）：顶部新增「从这里开始」导览——链接文档索引（含按角色推荐阅读路径）与渐进教程，
  「快速开始」上移至技术栈与安全合规之前，压缩新人首屏到可行动路径的距离。
- `docs/README.md`：通知域条目不再于索引内转载分阶段实施状态史，
  各阶段落地状态以 `notification_domain_design.md` 文内状态标记与验收清单为准
  （对齐该文档「实施进度更新时改本文状态标记、不另开文档」的单一事实源约定）。
- 全仓文档审计修订：`backend_file_upload.md` 上传请求体改记 JSON+base64 现状
  （2026-09-17 三端切换，multipart 保留为兼容回退）；`crud_module_guide` 步数 10→11、
  生成的注册函数名更正为 `Register<Entity>ServiceHTTPServer`、代码生成命令统一 gow-first、
  List 过滤补 contains/ID 排除约定并链 `list_query_rule.md`；`adopt-one-frontend.md`
  workflow 表述跟进 docs-parity CI；`backend_project_struct.md` 补全 pkg 20 个子包清单；
  三语 README 环境脚本路径加 `backend/` 前缀，功能列表补在线用户 / 我的活跃会话 /
  通知规则 / 通知投递台账四行（三语同步，parity CI 通过）。
- 移除失效的 `make install-golang` 目标（原指向的 `install_golang.sh` 已在脚本模块化
  重构中并入 `install_unix_dev/prod`，由 `lib/go-utils.sh` 的 `install_golang()` 承担），
  `backend/scripts/README.md` 对应段落改记现状；修正 `config_repo.go` 两处滞后于
  多实例失效广播的注释。

### 修复

- 修复历史消息 role 大小写映射：部分模型厂商对大写 role 返回 422，统一映射小写；
  连带修模型提供商 Update 的 key 分支逻辑反转。
- 修复 Dashboard AI 洞察接口 500：审计行 user_id / username 为 NULL 时 Scan 报错。
- 修复智能问数实测暴露的缺陷：SQL 提取与拒答对抗（真实 DeepSeek 实测）、
  vue-element 端全局 loading 卡死 / 空图表容器 / 图表重挂载、React 端输入区
  常驻吸底；用量流水补 duration_ms，用量摘要与流水列表同口径。
- 修复 vue-element 启动期 i18n 竞态：语言包未就绪即渲染致整页文案裸 key。
- 修复 vue-element 暗色模式与图表：Tailwind v4 `dark:` 变体改挂 `html.dark`
  跟随应用主题开关；暗色 hover 亮度装饰收敛回库原生通道；ECharts 6 兼容
  （containLabel 废弃迁移、已销毁实例守卫、零尺寸初始化防御）。
- 三端样式整改：语义色文字档成层、语义色按钮禁用态去实底（vue-element）。

## [1.0.0] - 2026-09-24

### 新增
- 脚本系统（脚本级插件系统，Lua / JavaScript）：脚本以数据库为唯一事实源、
  管理页增改即时生效；五类扩展点——实体生命周期钩子（before 同步可否决 /
  after 异步旁路，覆盖 user / tenant / role / internal_message / notification_channel）、
  定时任务（asynq 固定分发订阅 + 处理器代际清理）、事件订阅与发布、
  HTTP 出站（域名白名单 fail-closed + 环回硬禁 + 重定向逐跳复检 + 体积/超时上限，
  `SCRIPT_HTTP_ALLOWED_DOMAINS` 配置）、试运行（一次性隔离引擎）；
  执行审计落 `sys_script_logs`（脚本/触发方式/版本/成败/耗时/错误），
  管理页可查可清理；跨实例变更经 Redis pub/sub 自动重同步；
  三端管理页齐备（Monaco 编辑器、钩子点自动补全、试运行对话框、执行日志抽屉）。
  详见 `docs/script_system.md`。
- 设计语言规范：`docs/design-language.md` 作为三端视觉唯一权威值表
  （颜色/圆角/布局尺寸），React 端主题偏好值已同步对齐。
- 在线用户（会话管理）：登录 / 刷新轮换 / MFA 验证通过时在 Redis 记录会话元数据
  （用户、租户、客户端类型、登录 IP、User-Agent、设备 ID、登录时间），
  新增在线会话列表接口（关键词过滤 + 分页，登录时间倒序）与强制下线接口；
  React 端新增「系统管理 → 在线用户」页面（30 秒自动刷新，支持单会话强制下线）。
- 安全加固：修改密码与管理员重置密码成功后，立即吊销目标用户全部客户端类型的
  令牌（含当前会话），强制重新登录；前端改密成功回调同步登出并引导重新登录。
- 新增项目治理文件：`CONTRIBUTING.md`、`SECURITY.md`、`CHANGELOG.md`，
  以及 `.github/` 下的 Issue / PR 模板与行为准则。
- 多因素认证（MFA）：基于 TOTP 的登录挑战、个人中心绑定管理，以及管理员救援重置用户 MFA 的解锁路径。
- 登录支持邮箱 / 手机号作为账号标识，登录策略接入登录主流程。
- SSE 反向代理网关部署包（nginx，透传 `/events` 至后端 SSE transport），独立于 compose 部署。
- React 前端暗色主题色板定稿（暗夜蓝黑底色 + 科技蓝主色）。
- 四类审计日志生产者全链路接通：操作 / 权限 / 数据访问 / 策略评估审计落库，
  含 SQL 词法脱敏、涉及表名与数据分类提取、操作者与目标信息、资源 ID、
  评估上下文快照与 trace_id 关联。
- Vben 审计日志详情抽屉：操作 / 数据 / 权限 / 策略评估日志支持详情查看，
  长文本（SQL、评估上下文、新旧值）以代码块卡片展示。
- 等保合规安全能力：审计日志 180 天留存与每日归档任务（JSONL 导出）、
  数据库定时备份脚本（pg_dump + 30 份轮换，附恢复文档）、
  口令策略三件套（复杂度 / 历史复用 / 有效期，阈值经「参数管理」平台参数调整，
  内置键启动时播种；环境变量口径已废弃，见 `pkg/password/policy.go` 包头注释）。
- 站内信广播投递改走 Asynq 异步任务队列（断点恢复 + 幂等投递）；
  消息管理支持发送范围选择（全员 / 指定用户）与消息撤销。
- 通知渠道管理（渠道类型二选一：`EMAIL` 走 SMTP / `WEBHOOK` HTTP 回调）：渠道增删改查、SMTP 密码加密存储与
  列表脱敏展示（编辑留空不改密码）、启用 / 停用与测试发送；Webhook 侧五种签名风格
  （NONE / DINGTALK / FEISHU / WECOM / CUSTOM）与载荷模板；页面三端齐备（React / vue-element / vue-vben）。
- 通知域事件缝与路由：`sys_notification_rules` 决定"业务事件 → 渠道 / 是否异步"（初始四行随播种），
  每次投递落 `sys_notification_deliveries` 一行台账（SENDING / SENT / FAILED / SKIPPED），
  投递台账页三端齐备。`SMS` 在枚举里预留，注册表无实现 ⇒ 路由到它按 FAILED 记账。
- 服务监控页：只读展示服务运行时指标（CPU 核数、内存、goroutine 数、运行时长等），
  自动刷新；页面三端齐备。
- 忘记密码全流程（SMTP 二期）：向绑定邮箱发送 6 位验证码（10 分钟单次有效，
  用户不存在时静默成功防枚举），凭码重置密码并立即吊销全部会话；
  登录页新增「忘记密码」入口（React 忘记密码页两步流程：邮箱发码 → 验证码 + 新密码重置）。
  邮箱绑定 / 换绑接入真实验证流程（向新邮箱发码，凭码写入 EMAIL 登录凭证）。
- 六类审计日志页「导出全部」：按当前筛选条件分页聚合导出 CSV
  （RFC4180 转义 + BOM，1000 行/页聚合，上限 1 万行），三端齐备。
- 富文本编辑器图片上传：工具栏上传 / 粘贴截图 / 拖拽图片统一走内置文件上传
  （服务端中转 + 元数据落库），不再插入 base64；上传成功返回 HMAC-SHA256
  签名公开访问 URL（1 年有效期），新增免鉴权图片代理端点
  （恒定时间验签 + 过期校验 + MinIO 流式回源）。
- 角色级数据权限范围（V1）：若依式五档数据范围（全部 / 仅本单元 / 本单元及子级 /
  自定义单元集 / 仅本人），多角色登录期聚合并集写入令牌，查询侧按范围注入行级过滤
  （V1 试点：岗位表）；三端角色管理接入范围配置（列表标签列 + 抽屉五档与自定义组织
  树）。含组织单元物化路径修复（根节点 /ID/ 包含自身、改父后重算子树路径，旧格式
  全表根节点共享同一前缀会使子树前缀展开误伤全表）。详见
  `docs/data_scope_design.md`。
- 角色级字段权限（V1，试点：用户表）：角色配置黑名单字段集，登录 / 刷新时聚合并集
  写入令牌 hfs claim；服务端响应包装器读路径按黑名单清值（字段自响应中消失）、写
  路径清值并剔除 field_mask 防越权显式置零；perm-codes 响应同时下发
  hiddenFields，前端据此裁剪列表列 / 搜索项 / 详情与编辑表单。三端角色管理接入
  字段权限勾选区。
- AK / SK 机器凭证：租户级 AccessKey / SecretKey 管理，三端页面支持创建（Secret
  一次性展示）、启停、删除与密钥轮换重置（新 Secret 一次性展示、旧 Secret 立即
  失效）；令牌交换端点凭 AK / Secret 签发租户作用域机器 JWT（machine 角色、纯
  access 无 refresh），交换端点按 IP + AK 复用登录限流器（失败计数 / 锁定 / 成功
  清零）。
- 通用参数管理（sys_config）：动态 KV 平台参数（区别于业务字典的枚举配置）+ 服务侧
  缓存 accessor（per-key 懒加载 / 负缓存 / 写路径同步失效）+ 三端管理页；内置参数
  启动时播种、禁删可改；多实例部署下参数变更经 Redis 发布订阅广播，各实例订阅并
  清空本地缓存。
- Excel 导入导出（三端）：列表页「导出」全量铺面（TableExportButton /
  exportsAction 封装：按当前筛选条件分页聚合拉取、格式下拉 CSV / XLSX、上限
  1 万行），业务列表页与审计日志页均接入；岗位管理新增 Excel 导入（客户端模板
  下载、逐行走既有创建接口、行级错误回报，所属组织列按组织名称精确匹配回填组织
  单元，未命中报行级错误）。
- 菜单同步三端补齐：同步整体事务化（中途失败整体回滚，不再留半空表），新增增量
  合并（MERGE）模式——已存在菜单按全路径匹配原位更新（保留 ID / 角色授权 / 手工
  停用状态），缺失才新增；三端菜单管理页补齐「同步菜单」入口与合并语义确认文案。

### 变更
- 登录页与输入控件视觉对齐设计语言规范（认证卡实底、输入框与表面同层、
  占位符提亮，暗色登录左栏修正）；Vben 暗色主题对齐规范近黑蓝系。
- go-crud 依赖升级：entgo v0.0.55、gorm v0.0.24、pagination v0.0.16、viewer v0.0.7，
  并同步新增租户守卫 Create 防伪造 / DeleteOne 越权单测。
- 刷新令牌（refresh token）由本地存储迁移至 HttpOnly Cookie，并改用自描述 JWT。
- CORS 补齐 `allow_credentials`，以适配 HttpOnly Cookie 刷新令牌的跨域携带。
- 安全加固：内容安全策略（CSP）、输入校验、日志注入防护、枚举零值守卫。
- 后端日志统一迁移至 `kratos-bootstrap` logger，移除 refresh cookie 明文 HTTP 落地。
- 操作 / 权限审计剔除 GET 等读请求与登录 / 刷新等会话维护端点，聚焦真实写操作，
  避免页面浏览产生噪音日志。
- 口令策略阈值（复杂度 / 历史复用 / 有效期）由环境变量迁移至「参数管理」平台
  参数：内置键启动时播种、服务侧经 accessor 读取，环境变量配置废弃。
- vue-element / Vben 登录页视觉对齐 React 端与设计语言规范（表单卡片化、标题与
  描述移出卡片、右上角工具栏同构）。

### 移除
- 移除自主注册流程：注册 RPC / 路由 / 鉴权白名单与注册独占的解密传输处理链，
  三端注册页面与登录页入口、OpenAPI 注册端点契约全删——管理底座账号一律由
  管理员创建。已部署实例升级后需在管理页「接口同步」重建 Api 表（sys_apis
  的 register 行随之消失）。

### 修复
- 修复 MFA 登录成功路径 refresh token 走响应体：与主登录路径不一致（HttpOnly Cookie），
  造成 refresh 暴露在 JS 可读响应体、且 MFA 用户会话的静默续期从未生效（前端仅认 Cookie）。
  改为统一走 HttpOnly Cookie 下发。详见 `docs/authentication.md`。
- 修复 `sys_access_keys`（AK/SK 凭证表）为 33 张带租户表中唯一缺仓内租户写隔离守卫
  `TenantMutationGuardPolicy` 的表：补挂守卫（库层 TenantPrivacy 为主、仓内守卫为冗余
  第二道防线的全量双防线），并新增守卫单测钉住跨租户 Update/Delete 0 行命中。
  详见 `docs/tenant_isolation.md`。
- 修复空库全新部署后 admin 无法登录（GitHub issue #58）：默认密码 `admin`
  不满足等保口令复杂度策略，初始化种入默认凭证时被静默拒绝——用户行已建、
  凭证行缺失且错误被吞，重启后初始化不再触发，admin 永久登录失败。
  默认密码统一改为 `Abcd@1234`（三语 README 与启动文档已同步）；
  启动时自愈：检测到凭证表为空（半初始化特征）自动补种默认凭证；
  全新初始化的凭证改绑实际生成的用户 ID，不再假定其为 1。
- 修复字典类型 / 字典项创建 500（ent O2M required edge 误写），字典功能全链路恢复。
- 修复改密 / 重置密码漏设解密标志，AES 密文被当明文哈希入库导致改完即锁号。
- 修复 Vben 审计日志页表格渲染崩溃（geoLocation 插槽裸读污染 vnode 树）
  与刷新后会话静默恢复时序问题（恢复完成前被重定向到登录页）。
- 修复租户隔离 Update / Delete 缺口：TenantPrivacy 的变更评估对非 Create 操作
  直接放行，知道记录 ID 即可跨租户篡改 / 删除；新增 schema 级
  TenantMutationGuardPolicy，对非 Create 变更注入租户谓词（跨租户变更命中 0 行），
  全部 30 个含租户字段的 schema 生效；DeleteOne 因 ent 生成代码无 WhereP，
  依赖规则外的显式校验（记录为已知限制）。
- 修复 vue-element 页面切换白屏：transition `out-in` 与 vue-router5 懒加载竞态，
  懒 chunk 解析完成时旧页已被移除而新页永不挂载，router-view 整体僵死且零报错
  （连续导航 5~7 次必现）；改为同帧交叉过渡并同步渲染 wrapper，
  连续约 100 次菜单导航零复现。
- 修复凭验证码重置密码必失败（ResetCredential 漏查凭证关联字段致 nil panic）；
  管理员在 UI 重置密码走同一路径同样受影响，一并恢复。
- 修复 React typecheck 门禁空跑：根 tsconfig 无实际检查文件导致 `tsc` 恒定 0 错误；
  门禁真实化后清零 40 项历史类型欠账，含租户用量恒显示 0 的
  数字 / 字符串枚举比较错误与深链初始化 ReferenceError。
- 修复 vue-element ProSearch 超宽表单下字段挤压在左侧、操作按钮孤立折行
  （auto-fill 生成大量窄列，改 auto-fit 均分拉伸铺满）。
- 修复 SMTP mailer NONE 加密模式被默认配置拒绝（现支持明文 + STARTTLS 自动升级）。
- 站内信回执状态上报补注册 HTTP 路由（服务实现早已存在但从未注册路由，
  SENT→RECEIVED 回执补偿通道此前不可达）。
- 修复角色 Update 静默清空关联：go-crud UpdateOne 的 FilterByFieldMask 会清掉
  未进 mask 的关联字段，角色编辑保存会丢失权限 / 组织单元关联；改为先快照关联
  载荷再按 mask 过滤更新。
- 修复权限组物化路径：根节点全表共享 “/” 前缀（违反 /1/10/101/ 包含自身的格式
  约定）、Update 改父不重算路径、同步流 BatchCreate 完全不写路径、
  UpdateParentIDs 批量改父后路径全部失效；统一按 parent 链 BFS 重算子树路径
  （含成环检测与事务内可见性处理），可自愈历史脏数据。
- 修复树删除语义：组织单元删除在子树内仍有岗位时 400 拒绝（先清 / 转移岗位），
  用户与组织单元间的绑定行随子树级联清理（纯绑定关系、用户本身不受影响）且
  删除改事务执行；权限组删除在存在子组或组内权限点时 400 拒绝（此前数据库
  OnDelete SetNull 会把子组静默提升为根、组内权限点静默丢失归属）。
- 修复修改密码静默失效（GitHub issue #68）：三端用户 Update 把密码留在 data
  包裹内且未做顶层 AES 加密，后端仅读顶层密文、解密失败被吞，接口返回 200
  但密码实际未变；三端用户更新 / 管理员重置 / 个人中心改密链路统一拆出顶层
  密文并补加密。
- 修复接口同步从未写入任何行（syncWithOpenAPI 的 Update 请求漏带自身 id，被
  仓库 id==0 守卫在 AllowMissing 分支之前整批弹回）与套餐模块守卫倒置
  （plan_module 的 PlanId 判空条件写反，套餐与模块关联自始无法经 API 建立）。
- 修复 React / vue-element 生产构建 CSP 误拦自有主题预绘内联脚本（部署层响应
  头注入的 script-src 与页面 meta 取交集，拦掉 index.html 内联主题脚本，每页
  CSP 违规且首绘防闪烁失效）：改为构建期对内联脚本逐个计算 sha256 注入 meta
  白名单（内容一变哈希即失效，注入脚本无法借道），部署层响应头删去
  script-src、页面 meta 为唯一权威（GitHub issue #63）。
- 三端批量回归修复（84 页全量扫测）：分栏主表窄视口响应式断裂（三端，含
  Element Plus 2.14 Splitter 需百分比尺寸的兼容处理）；Vben 三页因 antd 组件
  注册缺漏整页破版与通用操作键 i18n 缺失；React 登录验证码表单值被包裹 div
  隔断、平台侧建用户对话框角色数据源错位；React 文件列表大小列因 protojson
  将 64 位整序列化为字符串而崩溃、头像空串 src；React 登录审计详情抽屉标题
  误用缺失 i18n 键显示原始 key；三端查询序列化器统一补操作符后缀守卫
  （__not / __gte 等后缀键禁叠 __contains，防后端语义反转 500）。
- 修复登录成功后最后登录时间 / IP 不记录（密码与 MFA 两条登录路径；用户列表
   与个人中心的「最后登录」字段此前恒为空）。

## [0.x] — 早期开发版本

1.0.0 之前 GoWind Admin 处于 `0.x` 阶段，没有正式发布版本。
下列条目为该阶段对使用者有影响的变更摘要（以 Git 提交记录为准），仅作历史留存。

### 新增
- 基于多租户的 RBAC 体系：用户、租户、角色、权限、菜单、组织、职位管理。
- 套餐与配额管理：租户订阅套餐及其资源配额（模块白名单、用量上限等）的计量与管控。
- 三套前端：React 19 + Ant Design V6、Vue3 + Element Plus、Vue3 + Vben（Ant Design Vue），
  共享同一套由 proto 生成的 TypeScript HTTP 客户端。
- 代码生成管线：proto → Go HTTP/gRPC + OpenAPI + TS 客户端；Ent schema → ORM；
  Wire 依赖注入。
- 文件上传与下载链路（MinIO / 本地存储），含元数据落库与安全校验。
- 异步任务调度（Asynq）、SSE 服务端推送、多语言脚本引擎（Lua / JavaScript）与 Hook 插件系统。
- 登录增加租户编号 `tenant_code` 解析租户。

### 修复
- 修复多租户场景下按非主键字段查询导致的隔离缺陷与 `ent not singular` 登录失败。
- 修复消息全员广播阻塞请求、错误全吞与撤销非原子问题。
- 修复建租户时重复检测失效、租户范围查询未过滤等问题。
- 移除生产路径遗留的 `.Debug()` 与 `syncWithOpenAPI` 的 `Fatal` 调用。
- 修复登录 `loginMethodConverter` 漏注册与生产路径遗留 `.Debug()`。
- 修复文件上传下载、用户关联更新、凭证解密等多处缺陷。
- 禁用预签名上传路径并隐藏登录页注册 / 找回密码入口。
- 编辑器按需懒加载，切断 barrel 对子编辑器的静态 re-export。

### 变更
- 移除 `lucide-vue-next` 依赖。

> 本段为 1.0.0 之前的历史摘要；自 [1.0.0] 起按 Keep a Changelog 规范逐版本记录。
