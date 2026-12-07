# 工作流模块设计（M0 定版）

> 状态：**M0 设计定版（2026-12-06）**。引擎内核不自研，复用
> [go-wind-flow](https://github.com/tx7do/go-wind-flow) v0.2.1（MIT，作者同源）；
> 本仓只做集成：租户化数据模型、身份解析适配、BFF、三端审批中心与流程设计器接入。
> 分期：M0 定版（本文档）→ M1 后端核心 → M2 三端审批中心 → M3 设计器接入 →
> M4 示例业务 + 收口。**M0–M4 全部收官（M4 落地 2026-12-07，见 §5）**。代码全量
> MIT 照常推 main；release tag + 文章官宣另起一轮（2026-12-06 裁决：不做代码墙，
> 商业化留在外围服务与下游行业模板）。

## 1. 定位边界

- **引擎域归 go-wind-flow**：Token 状态机、图遍历、网关/子流程/超时语义、表达式求值、
  加签/退回/转办/认领/撤回/终止、会签或签（StrategyAll/Any）、BPMN XML 双向导入导出。
  引擎根模块零第三方依赖；存储是 SPI（`flow.Store`），自带 ent/gorm/memory 三实现但
  **admin 不直接消费它们**（见 §3 决策）。
- **admin 域**：六张业务表（admin mixin 全套）、`flow.Store`/`flow.IdentityProvider`/
  `flow.Listener` 三个适配器、BFF proto+service、超时调度器、配额闸门、通知双轨、
  三端审批中心 + 设计器接入、示例业务模块。
- **明确不做**（与引擎 roadmap 对齐）：模板库与 OPA 授权（引擎 M3）、引擎独立部署
  （引擎 M4）、跨服务分布式流程（单库事务语义，`Store` SPI 注释明言单实例串行）。

## 2. 引擎装配（M1 骨架，照 trade `workflow_engine.go` 334 行模板）

装配五件（全部 trade 已验证形态）：

| 装配项 | 实现 | 来源 |
|---|---|---|
| `flow.WithStore` | admin `FlowStore` 适配器（实现 `flow.Store` SPI，基于本仓六表） | 抄 trade `data/flow_store.go` |
| `flow.WithIdentity` | admin IdentityProvider（§4） | 抄 trade + 增 ROLE 规则 |
| `flow.WithEvaluator` | `contrib/exprlang`（expr-lang） | 同 trade |
| `flow.WithImporters` | `format/windjson`（定义格式解析） | 同 trade |
| `flow.WithListener` | admin Listener（§7 三副作用） | 抄 trade |

**ID 桥接**：引擎侧 ID 一律 string（定义复合键 `"tenantID|key|version"`、实例/任务为
字符串化 int64），宿主侧 int64——`FlowIDOf` / `FromFlowIDOrZero` 桥接函数照抄 trade
`data` 层。

**Listener 三副作用**（trade 已含全部边界处理，照抄语义）：
1. **申请人自审自动通过**：`task.created` 且办理人==申请人 → 引擎代其通过，级联限深
   64 防自环定义；
2. **新待办通知**：`task.created` 且任务未结 → 站内信（自动通过/或签取消的不打扰）；
3. **实例终结**：通知申请人 + 业务回调（`WorkflowEventRegistry`，ABORTED 对业务侧
   按 REJECTED 传递 fail-closed）。

## 3. 数据模型（M1 交付）

**决策：照 trade 路线——admin 自建六表 + FlowStore 适配器，不直接消费 flow 自带的
`store/ent`。** 理由：① flow 自带 store 虽有 `tenant_id` 字段与 `(tenant_id, def_key,
version)` 唯一索引，但不走 go-crud mixin——接进来等于双轨维护租户基建（TenantPrivacy/
MutationGuard/软删/清理链路全要手补）；② trade 的六表 mixin 全套（`AutoIncrementId64/
TimeAt/OperatorID64/TenantID[int64]/Remark`）与 admin schema 惯例零差异；③ 管理页需要
展示字段（名称/分类/启停/备注），trade 的 definition repo 已带。

六表（`app/admin/service/internal/data/ent/schema/`）：

| 表 | 引擎映射 | 要点 |
|---|---|---|
| `workflow_definitions` | DefinitionStore | 业务字段（name/category/enabled）+ 引擎 JSON 原文；`(tenant_id, def_key, version)` 唯一 |
| `workflow_instances` | InstanceStore | business_type/business_key 关联业务单据；starter/status |
| `workflow_tokens` | TokenStore | 含定时器令牌（WAITING + due_at） |
| `workflow_tasks` | TaskStore | 待办主表；assignee/candidate_groups/status/due_at |
| `workflow_logs` | HistoryStore | append-only 审计轨迹 |
| `workflow_delegations` | （宿主域，非 SPI） | 委托代办：受托人/时间窗/启停 |

全部入 `CleanupTenantData` 清单（租户清理级联删，与 BI revisions 同口径）。
`workflow_definitions` 增加软删可议（M1 定，默认不软删——定义不可变语义下"停用"即够）。

## 4. 身份解析（IdentityProvider）

照 trade 适配器（`ResolveApprovers` 规则分发 + **申请人剔除**：办理人含申请人则剔除、
剔空保留申请人由 Listener 自动通过），admin 规则集：

| 规则 | 解析 | 来源 |
|---|---|---|
| USER / STARTER | 引擎内置 | — |
| LEADER | 申请人主组织负责人 | trade（org 链路 admin 同构） |
| POSITION | 职位在职持有人 | trade |
| **ROLE** | 角色下全部在职用户 | **admin 增量**（OA 无角色体系；租户管理员最常用的审批组语义） |
| GROUP / EXPR | 候选组/表达式规则 | EXPR 经引擎表达式求值（M2 起评估）；未知规则 fail-closed 拒绝 |

`ResolveDelegate`：`workflow_delegations` 表叠加（时间窗内生效，无委托返回本人）；
`ResolveGroupsForUser`：admin 无组体系返回 `(nil, nil)`（SPI 注释允许）。

## 5. 业务缝合面

`WorkflowEventRegistry`（照 trade 51 行模板）：业务 service 构造时注册
`Register(businessType, onTerminal)`，实例终结同步回调（panic 隔离、失败不影响状态机）；
回调实现须自行校验 business_id 对应单据的 instance_id 防客户端伪造。发起 =
普通进程内调用 `SubmitApply`。M4 示例业务（请假 demo）演示完整接线。

**M4 已落地（2026-12-07）**——`sys_leave_requests` + `LeaveRequestService`
（`/admin/v1/leave-requests`，三端页面挂 `/workflow/leave-demo`，菜单走前端路由
meta，与审批中心同口径）。接线的四个要点，接新业务时照抄：

1. **发起**：业务 service 建单（PENDING）→ 自组 formData 快照 →
   `SubmitApply{code, version, formData, businessType, businessId}`，business
   两项服务端填充，proto 不给客户端口子；失败单据标 REJECTED 留痕（申请意图
   是事实，删行会让"我明明提交过"变成罗生门）。
2. **终结回写走两条腿**：引擎终结回调（`onInstanceTerminal`）+ 发起后对账
   （`reconcileTerminal`）。**为什么需要对账**：自审自动通过这类"发起即终结"
   的路径里，引擎终结事件在 `SubmitApply` 内部就跑完（早于 `SetInstanceID`），
   回调按 instance_id 查不到单据而跳过——发起方在 `SubmitApply` 返回后
   `GetStatus` 对账，是那条路径的唯一写回窗口。两路写同一条件更新
   （仅 PENDING 单据生效），天然幂等。
3. **防伪造**：回调先按 (tenant, instance_id) 反查单据，再比对其主键与
   business_id——不一致只记日志不回写。business 字段全部由服务端写入，这条
   校验是纵深防御不是唯一防线。
4. **自举定义**：`ensureLeaveDefinition` 每租户首次申请时创建 `leave-demo` v1
   （ENABLED，审批人 = `tenant:manager` 角色成员，角色编码在创建期换算成 ID
   焊进 node_config——admin 的 ROLE 规则按角色 ID 解析，与库注释"角色编码"
   不同；角色缺失回落 LEADER）。不经 `CreateWorkflowDefinition` 服务入口
   （它强制 DRAFT），直接走 definitionRepo。租户可在设计器随意改造。
   套餐白名单：`LeaveRequestService` 归 `WORKFLOW` 模块
   （`pkg/constants/module_mapping.go`），租户套餐不含工作流就看不到请假入口。

## 6. 多租户与配额

- **租户隔离**：六表全走 `TenantID[int64]` mixin——读侧 TenantPrivacy 写侧
  TenantMutationGuard 自动覆盖；FlowStore 适配器的每个查询显式带 tenant 谓词
  （引擎 SPI 本身逐方法传 tenantID，天然对位）。
- **配额闸门（M1，2026-12-06 新增条目）**：`SubmitApply` 前置检查**每租户每月审批
  实例数**配额——接入既有 `quota_gate.go` / `plan_quota_repo`（新配额类型命名对齐
  既有 USER_LIMIT/STORAGE/API_CALL 枚举，M1 编码时定），超限走
  `NotifyQuotaRejectedAsync` 同款即时通知 + 双层冷却。**这也是未来任何分级计费的
  现成闸门**（免费功能演示企业级管控，架构上不预堵商业路径）。
- **通知双轨（M1 先做第一轨）**：站内信照 trade（`NotifyManyAsync`，WithoutCancel
  脱离请求生命周期）；第二轨 M1.5 补——审批事件接入通知订阅套件（新事件类型
  APPROVAL，租户级定向扇出 + 按收件人语言本地化，1.9.0 的 INTERNAL 扇出现成）。

## 7. BFF API 面（proto 草案，M1 交付）

`api/protos/admin/service/v1/i_workflow.proto`，照 trade `i_oa_workflow.proto` 形态：

```
CreateWorkflowDefinition / ListWorkflowDefinition / UpdateWorkflowDefinition /
GetWorkflowDefinition        —— 定义管理（管理页）
SubmitApply                  —— 业务发起（business_type + business_key + def_key）
AuditTask                    —— 审批（通过/驳回 + 意见）
WithdrawApply                —— 申请人撤回
GetApplyForm / GetTask       —— 审批详情（表单 + 任务上下文 + 实例轨迹）
GetMyTasks                   —— 待办/已办/我发起的（三分页）
SetWorkflowDelegation / ListWorkflowDelegation / DeleteWorkflowDelegation
```

引擎复杂度（网关/子流程/会签）全部封在定义 JSON 里，BFF 面保持这 13 个 RPC 的扁平
形态——三端页面只对着它开发。**部署注意**：新端点走管理页「接口同步」三步
（与通知订阅同口径），否则租户闸门 fail-closed 403。

## 8. 三端页面规划

- **M2 审批中心**（三端）：待办/已办/我发起的三 tab + 审批抽屉（通过/驳回/意见/
  轨迹）；react 参照 trade `approval-center.tsx`（256 行）先做，ele/vben 移植；
  待办入口挂顶栏铃铛红点（既有 NoticeDropdown 通道）。
- **M3 设计器**：`@go-wind/flow-designer-core/vue/react` v0.2.1（**MIT 已核验**，
  bpmn-js + 审批配置属性面板）——接入形态照 BI 设计器模式：管理页定义列表 +
  全屏设计器抽屉；设计器产出 windjson 直接经 Create/Update 落库。运行时流程图
  查看器（审批详情里的轨迹图）是 M3 待验证缺口——设计器为编辑态，若包内无
  只读渲染组件则 M3 用节点轨迹列表降级（轨迹数据 `workflow_logs` 已有）。
- **待办红点**：复用 SSE 事件（task.created → 推送）——M2 评估，不阻塞。

## 9. 已知边界 / 后续

- 引擎 M3（模板库/OPA）与 M4（独立部署）未启动——admin 跟随引擎版本升级即可；
- 候选组语义（GROUP 规则 + Claim）admin 无组体系，M2 起如需再评估；
- 「转办/加签」的 BFF 面 M2 按审批中心实操反馈补（引擎已支持，只差端点）；
- 设计器依赖为独立 npm 包（@go-wind/flow-designer-*），版本钉死策略与 bi-* 同口径。
