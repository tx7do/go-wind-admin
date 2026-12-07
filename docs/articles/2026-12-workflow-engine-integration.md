# 给多租户脚手架接审批引擎：不自研的集成清单与"发起即终结"竞态实录

> 本文是 [go-wind-admin](https://github.com/tx7do/go-wind-admin)（Go + Kratos + Ent 的多租户 admin 脚手架）工作流模块的收官复盘。审批/工作流是下游采用者反复手写的模块（我们扫过 27 个下游仓，10+ 个各写了一份），这次把它做成框架能力：引擎内核不自研，复用同作者的 [go-wind-flow](https://github.com/tx7do/go-wind-flow)（MIT），admin 侧只做集成。讲三件事：集成边界划在哪、业务模块怎么三行代码接进审批流、以及一个只有真跑自审流程才会暴露的竞态。

## 一、引擎不自研，宿主只做五件装配

自研审批引擎的下场在下游仓里见得太多：状态机写一半、会签或签语义靠 if、超时靠 cron 扫表、BPMN 导入导出没有。go-wind-flow 把这些全部做完了（Token 状态机、排他/并行/包含网关、子流程、加签/退回/转办/认领/撤回/终止、超时、会签 StrategyAll/Any、BPMN XML 双向导入导出，6,000+ 行引擎测试），且根模块零第三方依赖。

于是集成边界非常清楚——**宿主只做五件装配**：

```go
engine := flow.New(
    flow.WithStore(&FlowStore{...}),            // 存储 SPI：admin 六表 → flow.Store 适配
    flow.WithIdentity(identityProvider),        // 寻人：LEADER/POSITION/ROLE + 委托叠加
    flow.WithEvaluator(exprlang.New()),         // 表达式：网关条件/动态审批人
    flow.WithImporters(windjson.New()),         // 定义格式解析
    flow.WithListener(listener),                // 副作用：自审代通过/待办通知/业务回调
)
```

存储是 SPI 而非直连，这一点刻意较真过：go-wind-flow 自带 ent/gorm 两套生产级 store 实现，但 admin 的六张表要走本仓的租户 mixin（TenantPrivacy/TenantMutationGuard/CleanupTenantData 级联），直接消费引擎自带的 store 等于同一批表维护两套形状。适配器 1,210 行，每个查询显式带 tenant 谓词——引擎 SPI 本来就逐方法传 tenantID，天然对位。

**ID 桥接**是个容易踩的暗坑：引擎侧 ID 一律 string（实例是字符串化 int64），宿主侧 int64。桥接函数 `FlowIDOf`/`FromFlowIDOrZero` 是纯十进制解析——审批人规则值写 `"u_2"` 这种带前缀的格式会解析成 0，然后被"审批人为空兜底成发起人"的逻辑救回去，表现为**假自审通过**。语义靠引擎约定，格式靠宿主自己，两边都要写测试钉住。

## 二、业务缝合面：三行代码接入审批流

业务模块最关心的不是引擎多强，而是"我的单据怎么接进去"。答案是三个挂点，全部在业务 service 侧完成：

```go
// 1. 构造期：注册审批终结回调
eventRegistry.Register("leave", svc.onInstanceTerminal)

// 2. 发起：建单后服务端自己调 SubmitApply
rowID, _ := s.repo.Create(ctx, tenantID, uid, req, days)      // PENDING 单据
s.workflowService.SubmitApply(ctx, &workflowV1.SubmitApplyRequest{
    Code: "leave-demo", Version: 1,
    FormData:  formJSON,                     // 审批人看到的表单快照
    BusinessType: trans.Ptr("leave"),        // 服务端填充
    BusinessId:   trans.Ptr(rowID),          // proto 根本没给客户端这两个字段的口子
})

// 3. 终结：引擎回调回写单据状态
func (s *LeaveService) onInstanceTerminal(ctx, tenantID, instanceID, businessID int64, status) {
    // 校验单据↔实例关联（防伪造）→ 仅 PENDING 单据处理（幂等）→ 回写
}
```

前端因此只需要看见"申请 → 状态变了"，不需要理解引擎的存在。三端页面挂 `/workflow/leave-demo`，提交/撤回/状态流转各自一个接口。

### "发起即终结"竞态：终态事件先于你回填关联

这是真跑自审流程才暴露的 bug，值得单独说。我们的 demo 定义审批人是"租户管理员角色"，管理员自己申请时命中引擎的**申请人自审自动通过**语义（办理人==申请人 → 引擎代其通过，级联限深 64 防自环定义）。于是时序变成：

```
SubmitApply 内部：
  engine.Start → task.created → 自审代通过 → instance APPROVED → 终结事件 → 回调
  ……（此刻单据的 instance_id 还是 NULL，SetInstanceID 要等 SubmitApply 返回）
SubmitApply 返回
SetInstanceID   ← 太晚了
```

终结回调查单据是按 `instance_id` 反查的——查不到，回写被跳过，单据永远 PENDING，而实例已经 APPROVED。第一版 E2E 里申请卡在 PENDING 就是它。

修法不是"把回调改成异步等一下"，而是承认两条写回路径都合法、各自幂等：

- **终结回调**：按 `(tenant, instance_id)` 反查，查不到单据就跳过（常规人工审批路径的主写回窗口——那时单据早已绑好实例）；
- **发起后对账**：`SubmitApply` 返回、`SetInstanceID` 之后，查一次实例状态，已终结就把终态写回（自审即终结路径的唯一写回窗口）。

两条路径写同一条条件更新（`UPDATE ... WHERE status='PENDING'`），谁先到都安全，重放也不会覆盖已有结论。**教训：监听器语义里"发起即终结"不是边角案例，它是"申请人自审"这条主路径的必然产物，业务缝合面的文档必须把它写成一等公民。**

防伪造也在这层收口：回调按业务 ID 反查到单据后，再核对单据上的 `instance_id` 与回调的 `instanceID` 一致才回写。`businessType/businessId` 全部由服务端写入（proto 没给客户端口子），这层校验是纵深防御而非唯一防线——但它的存在让"伪造 business 字段触发他人单据副作用"这类攻击在审计日志里有一条明确的 ERROR 线索。

## 三、身份解析：宿主的域，引擎的缝

审批人解析（LEADER/POSITION/ROLE）是宿主域：引擎定义了 `IdentityProvider` SPI，宿主用自己的组织表实现。admin 相对参照实现（trade OA）的增量是 **ROLE 规则**——"租户管理员最常用的审批组语义"：

```go
case flow.ApproverRole:
    roleID := data.FromFlowIDOrZero(rule.Value)   // 注意：按角色 ID 解析，不是编码
    members, _ := p.resolver.ResolveRoleUsers(ctx, tid, roleID)
```

这里有个文档层面的陷阱：引擎侧 `flow.ApproverRole` 的注释写的是"Value = 角色编码"，宿主实现却按 ID 解析。两个语义都自洽，但**定义 JSON 里的值必须与宿主实现一致**。我们的自举定义在创建期就把角色编码换算成 ID 焊进 node_config——"编码在定义创建期换算、ID 在运行期解析"，并把这条差异写进了换算函数的注释。跨仓集成时，注释与实现不一致的地方就是未来的事故现场，遇到就当场修正注释或实现，不要留。

委托代办是另一条宿主缝：解析出的审批人先过一遍 `ResolveDelegate`（时间窗内的委托叠加），引擎不关心委托表长什么样。

## 四、多租户与配额：免费功能演示企业级管控

六表全走 admin 的 TenantID mixin，读侧隐私过滤、写侧跨租户防护、租户注销级联清理自动继承。两个特殊语义值得记录：

- **平台全域视图是死数据区**：定义按租户隔离，平台管理员不选租户（tid=0）时创建的定义落 tenant 0，永远无法被发起。后端明确拒绝并回话"请先切换租户"，前端按钮禁用加 Tooltip——静默落库一批死定义才是最差的体验。这里还修过一个通用性 bug：**"是否平台全域视图"的判定不能只看代租户记录**，租户用户自己登录（tenant_code 直登）没有代租户记录但 JWT 自带租户上下文，误判会把租户管理员的"新建定义"按钮禁用掉。正确的判定是"无代租户 **且** 用户自身不属于任何租户"。
- **租户级事件的定向扇出**：审批完结事件（APPROVAL_FINISHED）只发给当事租户自己的订阅名单——审批单进别家的钉钉群是事故不是功能。通知域的扇出缝（补充投递、fail-open）直接复用，审批模块没有为通知发明任何新机制。

配额闸门是这套东西里最"商业"的一块：`SubmitApply` 前置检查每租户每月审批实例数（`WORKFLOW_INSTANCE` 配额类型），超限 403 并走双层冷却的即时通知。它是通用闸门的第四个使用方（用户数/存储/API 调用量之后）——免费功能演示企业级管控，架构上不预堵计费路径。

## 五、三端与设计器：定义是资产，发布是门禁

三端审批中心（待办/已办/我的申请/流程定义四 tab）+ 审批四动作（通过/驳回/转办/加签）+ 详情双视图（待办人视角看任务、发起人视角看实例进展）。React/Element Plus/ Ant Design Vue 三端各自落到自己的标准表格栈，操作列统一 icon+text 定式。

设计器是独立 npm 包（`@go-wind/flow-designer-{core,vue,react}`，bpmn-js + 审批配置属性面板），接入形态与 BI 设计器同口径：定义列表 + 全屏设计器抽屉。两条纪律：

- **定义是资产**：ENABLED 后内容不可变，改动须新建版本（版本号服务端 NextVersion 自增——不写版本的行会让引擎按 `(tenant, code, version)` 精确反查必 miss，实例直接落不了库）；内容编辑与状态切换混在同一个 update_mask 里即拒绝。
- **发布是门禁**：DRAFT→ENABLED 前服务端跑引擎校验（`flow.ValidateDefinition`），错误带节点 ID 原样透出给设计器定位画布。引擎是发布合法性的唯一裁判，宿主不做第二套校验。

设计器抽屉里还有一个低成本的加分项：**画布/审批树双视图**。同一份定义文档，画布面向编辑、审批树面向业务人员确认语义（发起申请 → 审批节点（办理人）→ 结束）。实现只是共享 state 的两个渲染器，切换时画布→树先取文档再卸载、树→画布以 state 重挂——没有为此引入任何新依赖。

## 六、示例业务就是接线说明书

框架能力的最后一公里是"采用者抄哪里"。我们把请假 demo 做成了**自举的**：租户内首次提交请假申请时，后端自动创建该租户的 `leave-demo` 定义（审批人=租户管理员角色，可在设计器随意改造）——任何租户开箱即用，不依赖种子 SQL；`WorkflowEventRegistry` 的第一个业务使用方就是它，接新业务的开发者照抄三个挂点即可。种子文件里保留两条静态示例单据用于走查列表展示。

全部代码 MIT 在主仓（[backend](https://github.com/tx7do/go-wind-admin/tree/main/backend/app/admin/service) 的 workflow 域 + [三端页面](https://github.com/tx7do/go-wind-admin/tree/main/frontend/admin/react/src/pages/app/workflow)），设计文档（含六表模型、13 RPC BFF 面、超时调度器语义）在 [docs/workflow_module_design.md](https://github.com/tx7do/go-wind-admin/blob/main/docs/workflow_module_design.md)。采用者只需自己的业务表 + 三行挂点。

如果这些取舍对你的项目有参考价值，[go-wind-admin](https://github.com/tx7do/go-wind-admin) 三端（React / Element Plus / Vben）任选其一即可起步；复杂场景需要定制审批语义或行业模板的，欢迎[联系](https://github.com/tx7do/go-wind-admin#商业支持)讨论。
