# 套餐与计费管控（Plan / Billing）参考文档

> **定位**：本仓套餐体系（套餐目录 / 模块白名单 / 配额）与租户订阅到期处置的唯一权威说明——
> 数据模型、管理面、到期执行全链路、配额与用量计量、租户数据清理、运维清单。
> 套餐与租户闸门（HTTP 层）的联动细节见 [tenant_isolation.md](./tenant_isolation.md) 第 4 节；
> 任务调度系统（本体系到期扫描任务的宿主）见下文第 5 节的执行注册点。

## 1. 机制总览

```
配置面    sys_plans（套餐目录：version / expiry_policy / data_retention_days / 描述）
          sys_plan_modules（套餐 → 功能模块白名单）
          sys_plan_quotas（套餐 → 配额：USER_LIMIT / STORAGE / API_CALL / AI_TOKENS / WORKFLOW_INSTANCE）
                      │ 管理页维护（三端「租户管理 → 套餐管理 / 配额管理」）
                      ▼
绑定面    sys_tenants.plan 边（plan_id 外键）+ expired_at（到期时间）
                      │
                      ▼ 执行面（两条互斥链路）
          ┌─ 模块白名单 → 租户闸门第 3 段（(路由模板,method) → Api 表模块 → 套餐白名单，fail-closed）
          ├─ READONLY 到期 → 闸门第 2 段即时只读降级（GET/HEAD/OPTIONS 之外全拒）
          └─ BLOCK_LOGIN / FREEZE 到期 → AsyncTenantExpiryScan（每小时）→ 租户状态置
             EXPIRED / FREEZE + 吊销该租户全部用户双端令牌 → 登录与闸门的"非 ON 即拒"接管
```

| 面 | 内容 | 实现位置 |
|---|---|---|
| 配置 CRUD | 套餐 / 白名单 / 配额的增删改查 | `internal/service/plan_service.go`、`plan_module_service.go`、`plan_quota_service.go` + 对应 repo |
| 绑定 | 租户创建（含管理员用户）/ 编辑的套餐绑定与到期时间 | `internal/service/tenant_service.go`（`CreateTenantWithAdminUser` 等） |
| 白名单执行 | 见 tenant_isolation §4.2 第 3 段 | `internal/data/tenant_access_checker.go` |
| READONLY 执行 | 见 tenant_isolation §4.2 第 2 段 | 同上（中间件即时，不依赖扫描） |
| BLOCK_LOGIN/FREEZE 执行 | 状态映射 + 令牌吊销 | `internal/data/tenant_usage_repo.go` `EnforceExpiryPolicies` + `internal/service/task_service.go` `AsyncTenantExpiryScan` |
| 用量计量 | 用户数 / 存储字节 / API 调用次数聚合 | `tenant_usage_repo.go` `GetUsage`——**只有 ent 一套是真的**；gorm 镜像是未实现脚手架（见 §4 末） |
| 配额硬执行 | 见 §7.2：USER_LIMIT / STORAGE 在资源创建入口、API_CALL 在租户闸门第 4 段（`internal/data/quota_gate.go`）；AI_TOKENS 在 AI 对话路径（[ai_module.md](./ai_module.md)）；WORKFLOW_INSTANCE 在审批发起入口（[workflow_module_design.md](./workflow_module_design.md) §6） | `quota_enforcer.go`、`internal/data/quota_gate.go`、`ai_chat_service.go` `checkTokenQuota`、`workflow_service.go` `SubmitApply` |
| 水位扫描与通知 | 见 §7.3：只读扫描（与 §7.1 计量同源）+ 站内信告警租户管理员；调度链见 [task_system.md](./task_system.md) §5.7 | `internal/data/quota_watermark_scan.go`、`plan_quota_watermark_service.go` |
| 租户数据清理 | **52 张**带租户表事务硬删（ent 53 个租户谓词包全量覆盖，唯一级联例外见 §8） | `tenant_usage_repo.go` `CleanupTenantData` |

## 2. 数据模型

### 2.1 `sys_plans`（套餐目录）

| 字段 | 类型 | 说明 |
|---|---|---|
| `name` | string，**唯一索引**（可空多 NULL） | 套餐名称；同名会让订阅与配额映射歧义，故唯一 |
| `version` | enum：FREE / STANDARD / ENTERPRISE（默认 FREE） | 套餐版本标识，展示用 |
| `expiry_policy` | enum：READONLY / BLOCK_LOGIN / FREEZE（默认 READONLY） | 到期处置策略，执行语义见第 5 节 |
| `data_retention_days` | uint32 | 数据保留周期（天）——**仅存储，当前无任何执行接线** |
| `description` | string | 描述 |

边：`tenants`（**正向边**，外键列 `plan_id` 由 `StorageKey(edge.Column("plan_id"))` 指定，
`ent/schema/plan.go:87-88`；反向的那一头是 `tenant.go:128` 的 `edge.From("plan")`）、
`quotas`（**级联删除**：删套餐连带删其配额行）、
`modules`（**级联删除**：删套餐连带删其白名单行）。`quotas`/`modules` 边无 `Required()`
（套餐先建、白名单与配额后补，必填会在 Create 时报 missing required edge）。

### 2.2 `sys_plan_modules`（模块白名单）

| 字段 | 说明 |
|---|---|
| `module` | enum，legacy 内置枚举列（DASHBOARD / OPM / SYSTEM / DICT / TENANT / PERMISSION / LOG / INTERNAL_MESSAGE / FILE / TASK / AI / PRINT / WORKFLOW…）；仅内置模块双写 |
| `module_code` | string，**生效模块编码**：内置枚举名或自定义业务模块 code（如 `ERP` / `MALL` / `TEMPLATE`）。读面与闸门优先取此列，为空回退 `module` 列；写面显式 `module_code` 优先，自定义 code 只落此列（issue #29） |
| `plan_id` | 外键 → sys_plans（级联删除） |

闸门消费方式：取该套餐全部白名单行的**生效 code**（`EffectiveModuleCode(module_code, module)`），
与路由行的生效 code 做集合包含判定（tenant_access_checker 第 3 段，见 tenant_isolation §4.2）。
旧行只有枚举列（`module = Dict`）或新旧混配（路由旧枚举列 + 白名单 `module_code = 'DICT'`）按同名放行；
新建 PlanModule 时模块标识两者皆空 / `MODULE_UNSPECIFIED` 被拒绝（`module is required`）。

### 2.2.1 `sys_business_modules`（业务模块注册表）

| 字段 | 说明 |
|---|---|
| `code` | 模块编码（唯一索引 `uix_sys_business_modules_code`）：内置枚举名或自定义业务模块 code |
| `name` | 展示名（前端缺省回退显示 `code`） |
| `status` | `ON` / `OFF`；`OFF` 仅从套餐白名单下拉隐藏，不改变闸门判定 |
| `sort_order` | 下拉排序（按 `sort_order`、`id` 升序） |

启动时 `PlanModuleService` 初始化按 code fill-missing 写入 13 个内置模块（`constants.DefaultBusinessModules`：
DASHBOARD/OPM/SYSTEM/DICT/TENANT/PERMISSION/LOG/INTERNAL_MESSAGE/FILE/TASK/AI/PRINT/WORKFLOW）；
业务模块 seed 在同表追加自定义 code 行。发现接口：

```http
GET /admin/v1/business-modules   # PlanModuleService.ListBusinessModules
```

三套前端的套餐模块白名单下拉由该接口驱动（停用项过滤、缺展示名回退 code、接口未返回时回退内置 13 项），
不再维护硬编码的 `planModuleList` / `MODULE_LABEL_KEYS` 选项表。

### 2.3 `sys_plan_quotas`（配额）

| 字段 | 说明 |
|---|---|
| `quota_type` | enum：USER_LIMIT / STORAGE / API_CALL / AI_TOKENS / WORKFLOW_INSTANCE |
| `quota_value` | uint64 |
| `plan_id` | 外键（级联删除） |

**硬执行现状**：五类配额全部接了执行点——USER_LIMIT（用户创建入口）、
STORAGE（上传入口）、API_CALL（租户闸门）见第 7.2 节；AI_TOKENS（月度口径）
在 AI 对话路径（[ai_module.md](./ai_module.md)「配额与租户门禁」）；
WORKFLOW_INSTANCE（每租户当月审批实例数）在 `SubmitApply` 入口
（[workflow_module_design.md](./workflow_module_design.md) §6）。

### 2.4 `sys_tenants` 侧的订阅字段

| 字段 | 说明 |
|---|---|
| `plan` 边（`plan_id` 外键） | **权威订阅关系**——闸门、到期扫描、用量计量全部经边预载（`WithPlan`）读取 |
| `expired_at` | 到期时间；扫描任务与闸门第 2 段的判定源 |
| `status` | enum：ON / OFF / EXPIRED / FREEZE；登录与闸门对非 ON 一律拒绝（见 tenant_isolation §4.2 第 1 段） |
| `subscription_plan`（string） | 遗留展示字段，仅随租户 CRUD 持久化，无执行语义；订阅关系以 `plan` 边为准 |

## 3. 管理面

- **套餐管理**（三端 `tenant/plan` 页）：套餐 CRUD；名称唯一；版本/到期策略/描述编辑。
  删除套餐级联清空其白名单与配额行，且已绑定租户的 plan 边悬空（`WithPlan` 预载为空 →
  闸门按"无套餐"拒绝全部业务模块）——删套餐前先解绑租户。
- **配额管理**（同页/子页）：按套餐维护三类配额值。
- **租户管理**：租户 CRUD、`CreateTenantWithAdminUser`（建租户 + 租户管理员一步完成）、
  套餐绑定与 `expired_at` 维护、到期状态展示。
- 这一组服务的端点应落在 MODULE_TENANT 模块（`ServiceTagToBusinessModule`，`pkg/constants/module_mapping.go:41-43`：
  TenantService / PlanService / PlanQuotaService → TENANT）；新部署实例记得「接口同步」（tenant_isolation §4.3）。

  ⚠ **`PlanModuleService` 目前不在这张映射表里**，而它确实注册了 HTTP 服务
  （`internal/server/rest_server.go` 的 `RegisterPlanModuleServiceHTTPServer`，路由 `/admin/v1/plan-modules*`）。
  按本文 §6 与 tenant_isolation §4.2 第 3 段自己的规则，未登记 ⇒ `business_module` 为 UNSPECIFIED ⇒
  **租户请求被 fail-closed 403**（平台管理员 tid==0 不受影响，所以开发时看不出来）。
  接了白名单页给租户用之前，先补这一行映射并重新「接口同步」。

## 4. 到期执行链路（三档全语义）

### 4.1 READONLY（默认）

`expired_at` 已过且策略 READONLY → **闸门即时**只读降级：仅 GET/HEAD/OPTIONS 放行，
其余 403（tenant_isolation §4.2 第 2 段）。不依赖扫描任务，状态保持 ON，
续期（改 `expired_at`）后即时恢复读写。

### 4.2 BLOCK_LOGIN / FREEZE（状态映射 + 扫描任务）

```
AsyncTenantExpiryScan（系统级周期任务）
  ├─ 注册：NewAsynqServer 启动时（internal/server asynq providers），
  │        cron = "0 * * * *"（每小时整点，pkg/task/tenant_expiry.go 常量），
  │        系统级常驻——不写入 sys_tasks 表、不经任务管理页
  ▼
EnforceExpiryPolicies（tenant_usage_repo，SystemContext 跨租户）
  ├─ 圈定：status==ON 且 expired_at<=now，WithPlan 预载套餐
  ├─ 无套餐 → 跳过（保持 ON；但其业务模块本就被闸门"无套餐即拒"全拒）
  ├─ BLOCK_LOGIN → status := EXPIRED
  ├─ FREEZE      → status := FREEZE
  ├─ READONLY    → 保持 ON（交给闸门即时降级）
  └─ 状态已改 → 吊销该租户全部用户令牌（admin + app 双 ClientType，
               RevokeUserToken 按 uid 删缓存键，即时生效）
  ▼
此后登录（"非 ON 租户统一文案拒绝"）与闸门第 1 段（status!=ON → 403）接管
```

**生效时延**：READONLY 即时；BLOCK_LOGIN/FREEZE 最迟 1 小时（扫描周期）。
**恢复**：扫描改写的是 `status`——续费后须人工把租户 `status` 置回 ON 并延后 `expired_at`
（下一个扫描周期不会自动恢复，ON 是圈定条件）。

### 4.3 审计与日志

扫描与状态改写全程 info/warn 日志（`expiry scan:` 前缀，含租户 ID 与执行计数，
`tenant_usage_repo.go:281-336`）。

⚠ **这条链路不产生任何审计行**。四张审计表（API / 操作 / 数据访问 / 登录）的写入函数全部装在
HTTP 服务端的 logging 中间件里（`rest_server.go:55-71` → `pkg/middleware/logging/`），
asynq worker 不在覆盖面内；而状态改写是 repo 里直接 `Tenant.UpdateOneID(t.ID).SetStatus(...)`
（`tenant_usage_repo.go:315-317`），连 service 层都不经过。所以"租户为什么被置成 EXPIRED"在
审计页查不到，只能对日志行与 `enforced` 计数。第 8 节的清理是 HTTP 触发的，会留下一条
操作审计行（`Cleanup` 落到 `parseResourceAndAction` 的 default 分支 ⇒ `resource_type=tenant` /
`action=OTHER`，`operation_audit_log.go:56-74`），但那行只说明"有人调过这个端点"，
删了哪些表哪些行不在审计里。

## 5. 任务宿主

到期扫描是 asynq 固定分发订阅（type=`TenantExpiryScanTaskType`）的系统级周期任务，
handler 为 `TaskService.AsyncTenantExpiryScan`。它**不在** sys_tasks 表（任务管理页不可见、
不可停），删除/停用只能改代码。任务调度体系的完整机制（启动链、装载、其他系统级任务、
排障）见 [task_system.md](./task_system.md)；租户自建任务体系（sys_tasks + 任务管理页）
是另一套，`script_task` 型见 [script_system.md](./script_system.md)。

## 6. 模块白名单联动（新模块上线 checklist）

新功能模块上线的完整链（缺一环 = 租户 403）；模块标识自 issue #29 起开放为**字符串 code**，
新增业务模块不需要修改 `identity.service.v1.Module` 枚举或白名单硬编码：

1. **登记模块 code**：内置模块由启动种子自动登记进 `sys_business_modules`；自定义业务模块
   在模块 seed 中按 code fill-missing 插入注册表（code/name/status/sort），或直接写表；
2. **路由归类**：内置服务在 `pkg/constants/module_mapping.go` 登记 OpenAPI tag 映射（双写
   `business_module` 与 `business_module_code`）；自定义业务模块的 seed 把路由按 (path, method)
   upsert 进 `sys_apis`，写 `business_module_code = <code>`（无需写旧枚举列、无需改映射表）。
   租户闸门对未登记路由 / 生效 code 为空或 `MODULE_UNSPECIFIED` fail-closed；
3. **接口同步**：内置 admin 面由部署后在管理页跑「接口同步」（MERGE 增量）或启动空表同步对齐；
   `/admin` 前缀之外的业务路由行由所属模块 seed 管理，admin 同步的删除段不会碰它们；
4. **给需要放行的套餐补 `sys_plan_modules` 白名单行**（套餐管理页）：模块白名单下拉由
   `ListBusinessModules` 注册表驱动，勾选即写 `module_code = <code>`（`module` 仅内置模块双写）；
   第 1–3 步只让模块"可归类"，第 4 步才让"某套餐的租户"真正可达；
5. 平台管理员验收 ≠ 租户验收（平台上下文不走闸门，见 tenant_isolation §4.1）；
6. **菜单侧的归类是另一条链，而且方向相反（fail-open）**：`GetNavigation` 的白名单过滤
   （`internal/service/admin_portal_service.go:212-243`）遇到 `module IS NULL` 的行是
   **保留**（`:233-236`，设计意图是给 catalog 容器放行），而 `menu_repo.go:589` 的
   `moduleForComponent` 在"归类不出来"时**也返回 nil**。两者叠加 = 归类失败的页面菜单
   对所有挂了任意套餐的租户可见。Api 侧同样是"未归类"，但那里是 UNSPECIFIED → 403，
   别把两边的直觉互相套用。
   归类失败的两种成因（2026-09-25 现网 `gwa` 库实测：`sys_menus` 47 行里 16 行 module 为空，
   其中 10 行是 `BasicLayout` 容器属预期，剩下 6 行是真页面）：
   - **目录命名不一致**：`constants.ComponentToModule`（`pkg/constants/default_data.go:286-313`）
     按前缀匹配，写的是 `app/internal_message/`，而 **react 端的目录是连字符**
     （`react/src/pages/app/internal-message/`）→ react 同步进来的 3 行全部落到 nil 桶；
     vue-element / vue-vben 用下划线，同类页面就能正常归类成 `INTERNAL_MESSAGE`。
   - **枚举里没有这个模块**：`identity.service.v1.Module`（`api/protos/identity/service/v1/module.proto:7-21`）
     只有 DASHBOARD/OPM/SYSTEM/DICT/TENANT/PERMISSION/LOG/INTERNAL_MESSAGE/FILE/TASK 十档，
     **没有 NOTIFICATION**（`menu.go:81-96` 的 `NamedValues` 同）→ 通知域 3 个页面菜单
     无处可归，也只能落 nil。补这一档要同时动 proto + `menu.go` 枚举 + `ComponentToModule` +
     `ServiceTagOrBusinessModule`，再 `gow api && gow ent` 重生成——属需要产品确认的契约变更，
     未擅自落地。
   排障口径：`SELECT name, component FROM sys_menus WHERE module IS NULL AND component <> 'BasicLayout' AND deleted_at IS NULL;`
   列出的就是"当前不受模块白名单约束"的页面。
   > issue #29 起菜单与接口均可直接携带字符串 `module_code` / `business_module_code`：
   > 自定义业务模块（含枚举缺档的如 `NOTIFICATION`）直接写字符串列即可归类，不再受
   > `identityV1.Module` 枚举档位限制；`GetNavigation` 白名单过滤按生效 code（`module_code`
   > 优先，回退枚举列）比对。

## 7. 配额与用量计量

### 7.1 `GetUsage`（GET `/admin/v1/tenants/{id}/usage`）

`TenantUsageRepo.GetUsage`（SystemContext，跨租户合法聚合通道）：

- 套餐与配额上限：`WithPlan(WithQuotas())` 预载（plan 名 + 三类 quota_value）；
- `UserCount`：`sys_users` 按租户 COUNT；
- `StorageUsedBytes`：`files.size` 按租户 SUM（ent Aggregate，`tenant_usage_repo.go:123-131`）
  ——注意这张表**没有 `sys_` 前缀**（`ent/schema/file.go:21`），是仓里少数的例外，别照 `sys_*` 习惯写；
- `ApiCallCount`：`sys_api_audit_logs` 按租户 COUNT。
  该计数自 2026-10-03 起同时是 API_CALL 配额的执行依据（§7.2）——
  展示与拦截读同一张表、同一个 COUNT，两边永远一致。

**gorm 那套不是"同构实现"，是没接线的脚手架**：`internal/data/gorm/tenant_usage_repo.go` 由
`//go:build gorm_backend` 圈住，`GetUsage` / `CleanupTenantData` / `EnforceExpiryPolicies` 三个方法
各返回 `ErrorInternalServerError("gorm scaffold: … not implemented")`，文件头自述"仅由 wiring_gorm.go
（ORM 切换 Phase 4 占位）装配，服务层尚未接入"。也就是说**一旦真切到 gorm 后端，用量、清理、到期扫描
三件都会直接报错**——包括 BLOCK_LOGIN/FREEZE 依赖的那条到期扫描，它没有 gorm 路径。
用途：租户详情页的用量/配额对照展示（计量）。GetUsage 这条通道本身不做超限拦截——
拦截在各入口（§7.2）；API_CALL 一项的计数表另被租户闸门直读（§7.2）。

### 7.2 硬限制（已落地 2026-10-03）

- **USER_LIMIT**：用户创建入口（UserService.Create）检查配额，当前租户用户数
  >= 上限即 403 `plan quota exceeded: USER_LIMIT ...`（平台用户/无套餐/无条目/
  计量失败 fail-open 放行——拒绝只在配额明确存在且已满时发生）；
- **STORAGE**：文件上传入口（FileTransferService.directUploadFile）检查
  当前占用 + 本次大小 > 上限即拒绝（配额条目经 GetUsage 预载，当前占用经
  SumStorageInTenant 轻量直查）；
- **API_CALL**：已落地（2026-10-03）。入口=租户闸门（`pkg/middleware/auth` 的
  `auth.Server` → data 层 `TenantAccessCheckerImpl.CheckTenantAccess` 第 4 步），
  每请求实时检查：上限取自第 1 步预载的套餐配额边（与 GetUsage 同一预载形态），
  当前计数 = `sys_api_audit_logs` 按租户 COUNT——与 §7.1 `ApiCallCount` 完全
  同源同语义，含被闸门自身拒绝的请求（审计中间件在链最外层，403 同样落行），
  并随审计归档（`ArchiveExpired` 导出后删行）回落。无套餐配额条目 / 计量查询
  失败 fail-open 放行，与 USER_LIMIT / STORAGE 同一套语义。
- **被拒即时通知（2026-12-06 起）**：USER_LIMIT / STORAGE 两入口在拒绝 return
  之前调 `NotifyQuotaRejectedAsync`（Redis SETNX 每"租户×配额类型"24h 冷却 +
  goroutine 异步扇出，请求路径零等待），把 `QUOTA_EXCEEDED` 定向补投给该租户的
  通知订阅名单——"第一个用户建不进去/上传被拒"的当下就知道，不必等下一轮水位
  扫描。API_CALL 维度不做即时通知：闸门在 data 层（注入会环）且逐请求拒绝的
  噪音由水位扫描每日一报兜住；
  quota_enforcer.go）、`checkApiCallQuota`（data 层 quota_gate.go——闸门实现
  所在包，接口形状与 service 层不同、语义同一套）可单测；service 层新增受控
  类型 = quotaLimitFromUsages 复用 + 入口接线。

### 7.3 水位通知（`plan_quota_watermark_scan`，2026-10-03）

与 §7.2 的超限拒绝互补的**提前告警**：系统级常驻任务（每日 09:00，调度链见
[task_system.md](./task_system.md) §5.7）扫描全部 ON 租户四类配额的用量水位，
把达到阈值的租户情况经站内信通知租户管理员，让租户在到达上限、被 §7.2 拒绝之前
有机会扩容。

- 用量源与 §7.1 完全同源：用户数 / 存储字节 / API 调用行数复用
  `CountUsersInTenant` / `SumStorageInTenant` / `CountApiCallsInTenant`
  （API 调用一项自此从 GetUsage 内联抽取为独立访问器，两处共用），AI_TOKENS
  为月度口径（`SumTokensByTenantSince`，本月 1 日起）；
- 阈值 80% 是运维口径常量（`data.QuotaWatermarkThreshold`，无配置面）；
  limit==0 且已有用量视为 100% 命中（配 0 上限且已用量 = 事实超限）；
- 只读扫描：不拒绝请求、不写业务行；单维度计量查询失败记日志后跳过该维度，
  扫描不因计量抖动中断，也不因缺数据误报其余维度；
- 投递：命中按租户归组（一租户一条消息、多维度命中合并为同一张清单），按租户
  管理员（`sys_tenants.admin_user_id`）的偏好语言（zh-CN/en-US，未设置或未识别
  回落中文）渲染并投递站内信——投递内核与审计日报同一条（消息行 + 收件行、
  静音时段只抑制实时推送、单人失败不阻断其余、全部失败才报错重试）；
  未设管理员的命中租户只留运维日志、不投递；
- 告警频率上限 = 扫描频率（每日至多一条/租户），无"已通知"状态；
- **订阅扇出（2026-12-06 起）**：命中租户同时经 `DispatchToSubscribersForTenant`
  把同一份双语清单**定向**补投给该租户自己配置的通知订阅名单（`QUOTA_EXCEEDED`
  事件，站内信/邮件/Webhook 三渠道，扇出在管理员检查之前——没设管理员的租户
  也可能配了名单）。同一趟扫描顺带做**套餐到期提醒**（`PLAN_EXPIRING`）：
  status==ON 且 `expired_at` 在窗口内（已到期未处置，或距到期不足 7 天；超过
  30 天的历史到期不催）的租户按管理员偏好语言渲染后定向扇出，频率上限同为
  每日一份、无"已通知"状态。订阅的接入面（名单管理页/白名单）见
  [notification_domain_design.md](./notification_domain_design.md)「订阅」一节；
- 测试：判定与百分数纯函数单测、SQLite 接线级扫描单测（四租户布局：命中 /
  未达阈值 / OFF 状态过滤 / 无配额套餐跳过）、文案表双语单测。

## 8. 租户数据清理（`CleanupTenantData`）

POST `/admin/v1/tenants/{id}/cleanup`：

- 单事务内**硬删**该租户在 52 张带 `tenant_id` 业务表的数据（实现内按表逐张 `Delete`，
  `tenant_usage_repo.go` `deleteFns`）；
- **覆盖口径**：ent 共 53 个包带 `TenantIDEQ` 谓词，`CleanupTenantData` 直接落 52 张；
  唯一例外 `AiAgentRevision` 不直接删——随父行 `AiAgentApp`（在列表内）的 OnDelete
  Cascade 级联清掉。`WorkflowToken` 不带租户谓词，随 `WorkflowInstance` Cascade，
  不在口径内。完整性由 `TestTenantCleanupCoversAllTenantTables` **从 ent 生成包动态
  推导全集**守卫（deleteFns 用的是手工清单曾两次静默漂移：套餐时代少删 4 张、
  AI/BI/打印时代涨到 14 张、工作流/通知/请假落地又漏 8 张——2026-12-08 补齐并把
  守卫改为动态推导，新表漏补立即红）。
  （`AccessKey` 在列表内：AK/SK 随清理一并硬删，不存在"清理后密钥仍可换令牌"的旧账。）
- 保留 `sys_tenants` 行，`status` 置 OFF；
- 事务提交后吊销该租户全部用户双端令牌（用户 ID 列表在事务内先收集）。

**不可逆**：清理前确认（无软删、无备份联动——备份靠 pg_backup 外部兜底）。
SystemContext 通道。清理动作走租户模块端点，受租户闸门/权限面管控。

## 9. 运维注意

| 事项 | 要点 |
|---|---|
| 到期排障 | 租户突然全 403/无法登录：查 `status`（EXPIRED/FREEZE 即扫描所置 → 查套餐 expiry_policy 与 expired_at）、查白名单（第 6 节链路）、查接口同步 |
| 续费恢复 | 人工：`expired_at` 延后 + `status` 置回 ON；READONLY 档只须延后 expired_at（状态本就 ON） |
| 删套餐 | 级联清白名单/配额 + 绑定租户悬空即全业务拒——先解绑 |
| 扫描任务监控 | `expiry scan:` 日志行（每小时计数）；任务不可从管理页停 |
| 用量异常 | GetUsage 的三个计量源（用户/文件/审计日志表）即对账入口 |
| 清理操作 | 第 8 节，执行前走备份快照 |

## 10. 边界与已知问题

| 项 | 现状 |
|---|---|
| 配额硬执行 | **四类全部已实现**：USER_LIMIT（用户创建入口）、STORAGE（上传入口）、API_CALL（租户闸门，2026-10-03）见第 7.2 节；AI_TOKENS 在 AI 对话路径（[ai_module.md](./ai_module.md)） |
| ~~清理覆盖~~ | **已补齐（2026-11-07）**：`CleanupTenantData` 此前少删 4 张带 `tenant_id` 的表（AK/SK、角色字段权限、角色-组织单元、用户 MFA 因子），且 AI/BI/打印模块落地后又静默涨到 14 张——现已对齐 ent 中全部 43 张带 `tenant_id` 的表；并由源扫描守卫测试钉住（`tenant_usage_cleanup_test.go` 的 `TestTenantCleanupCoversAllTenantTables`），新增带 `tenant_id` 的表不再可能静默漏进清理 |
| 菜单层的套餐模块白名单 | **已接上递归（2026-11-07）**：`filterMenusByPlanWhitelist` 此前只遍历顶层节点（根节点全不带 `module`、带 `module` 的全是叶子 ⇒ 实际过滤面 0），现递归过滤整棵树——module 不在白名单内的叶子（含其子树）剔除、未归类放行、容器子项全被剔时一并丢弃；配套 `ComponentToModule` 前缀匹配前归一化连字符→下划线（react 端目录 `app/internal-message/` 不再让 `module` 漂成 NULL，见 [notification_domain_design.md](./notification_domain_design.md) §6 决策点 10）。真正生效的拦截仍是 API 闸门（第 6 节链路），这层只影响侧边栏显示 |
| ~~租户读 `plan_id`~~ | **已修（2026-10-02）**：`TenantRepo.Get`/`List` 读路径补 `WithPlan()` 边回填（形状照 `plan_module_repo.go`），DTO 的 `PlanId` 不再恒 nil，白名单不再走"清空整个侧边栏"分支。证据链见 [notification_domain_design.md](./notification_domain_design.md) §4「欠账 2」 |
| `data_retention_days` | 仅存储，无任何消费点（未接线） |
| `subscription_plan` 字符串字段 | 遗留展示位，执行语义以 `plan` 边为准（双表示待收敛） |
| 到期扫描的圈定条件 | 仅扫 status==ON；被人工置 OFF 的过期租户不会再被扫描改状态（行为上无差异——OFF 本就全拒） |
| FREEZE 与 EXPIRED 的差异 | 当前两档效果等价（登录拒+闸门拒+令牌吊销）；如需 FREEZE 保留数据只读、EXPIRED 阻断登录之类的差异化，需在闸门按 status 细分 |
