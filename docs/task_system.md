# 任务调度系统（Task System）参考文档

> **定位**：本仓 asynq 任务调度体系的唯一权威说明——配置与启动链、任务数据模型、调度
> 生命周期、系统级常驻任务（含跨链路的到期扫描 / 审计归档 / 备份 / 站内信广播 / 通知异步派发 /
> 通知台账清扫 / 工作流待办催办升级）、脚本任务桥、管理页、多租户语义与运维排障。给任务系统加新类型、排"任务没跑"的问题、或接入新调度需求前先读它。
> 脚本任务桥的脚本侧语义（处理器注册/代际清理）见 [script_system.md](./script_system.md)；
> 到期扫描与备份的业务语义分别见 [plan_billing.md](./plan_billing.md)、下文第 5.3 节。

## 1. 组件地图

```
配置      cfg.Server.Asynq（bootstrap 配置，Redis 连接）——未配置则 NewAsynqServer 返回 nil，
          整个任务子系统（含系统级任务）不启动
启动链    NewAsynqServer（internal/server/asynq_server.go）
          ├─ 固定类型订阅注册（handler 路由表）：backup / tenant_expiry_scan /
          │  audit_log_archive / broadcast_message / notification_dispatch /
          │  notification_delivery_sweep / notification_archived_cleanup /
          │  agent_run / ai_query_run + script_task（桥，见第 6 节）
          ├─ RegisterTaskScheduler：把调度器句柄注入 TaskService（后续所有调度动作经它）
          ├─ RegisterTaskEnqueuer：站内信服务（广播 fan-out）与通知域服务（异步派发）
          │  各自获得一次性任务入队能力；未注入时两处都退回同步路径
          └─ StartAllTask（SystemContext 上下文）：装载 sys_tasks + 重注册系统级 cron
数据      sys_tasks（任务表，带租户列）+ task_options（asynq 选项映射）
执行      asynq 调度器（Redis 队列，周期任务 cron entry + 一次性任务队列）
管理页    三端「系统管理 → 任务管理」（system/task）：任务 CRUD + 行内启停
```

## 2. 配置与启动链

- `configs/server.yaml` 的 `server.asynq.uri`（Redis 连接串）；缺失/未配置 →
  `NewAsynqServer` 直接 `return nil, nil`，任务子系统整体不可用，`hasScheduler()` 全链路
  nil 防护（ListTaskTypeName 返回空表、ControlTask 拒绝、StartAllTask 空转）。
- 订阅注册（启动期一次性，asynq 的 mux 拒绝 Start 之后注册 handler——这是脚本桥采用
  固定分发类型的根因，见第 6 节）：

| 固定类型常量 | handler | 形态 |
|---|---|---|
| `backup` | `TaskService.AsyncBackup` | 一次性（见 5.3） |
| `tenant_expiry_scan` | `TaskService.AsyncTenantExpiryScan` | 系统级 cron，每小时（见 5.1） |
| `audit_log_archive` | `TaskService.AsyncAuditLogArchive` | 系统级 cron，每日 03:30（见 5.2） |
| `broadcast_message` | `InternalMessageService.AsyncBroadcastMessage` | 一次性、幂等（见 5.4） |
| `notification_dispatch` | `NotificationService.AsyncNotificationDispatch` | 一次性、幂等（见 5.5） |
| `notification_delivery_sweep` | `NotificationService.AsyncDeliverySweep` | 系统级 cron，每 5 分钟（见 5.6） |
| `notification_archived_cleanup` | `NotificationService.AsyncArchivedCleanup` | 系统级 cron，每小时（见 5.8） |
| `agent_run` | `AiAgentService.AsyncAgentRun` | 任务管理建 PERIODIC 行定时执行 Agent 图（2026-11-09，见 [ai_agent_orchestration.md](./ai_agent_orchestration.md) §M3） |
| `ai_query_run` | `AiQueryService.AsyncAiQueryRun` | 任务管理建 PERIODIC 行定时问数 + 站内信推送（2026-11-09 补注册，见 [ai_module.md](./ai_module.md)） |
| `audit_log_write` | `AuditLogWriteHandler.HandleAuditLogWrite` | 一次性，rest 审计回调按需入队（2026-11-09 审计异步化，见 [audit-log-producer-design.md](./audit-log-producer-design.md) §1「写入形态」） |
| `monitor_alert_scan` | `MonitorAlertService.AsyncMonitorAlertScan` | 系统级 cron，每 5 分钟（评估启用的告警规则；handler 在监控告警域） |
| `ai_audit_digest` | `AiDigestService.AsyncAiAuditDigest` | 系统级 cron，每日 08:00（见 [ai_module.md](./ai_module.md)「审计日报」） |
| `plan_quota_watermark_scan` | `PlanQuotaWatermarkService.AsyncPlanQuotaWatermarkScan` | 系统级 cron，每日 09:00（见 5.7、[plan_billing.md](./plan_billing.md) §7.3） |
| `script_task` | `ScriptRuntime.RunScriptTaskHandler`（经桥） | sys_tasks 型 PERIODIC，载荷带处理器名（见 6） |

订阅有两种形态：`RegisterSubscriber[T]` 的 handler 签名不带 ctx，`RegisterSubscriberWithCtx[T]`
带（`func(ctx, taskType, *T) error`）。**只有需要任务超时真正生效的那一类要用 WithCtx**：
`asynq.Timeout` 是挂在任务 ctx 上的 deadline，handler 拿不到 ctx 就等于把超时只用在"杀任务"上、
掐不断正在进行的 I/O（见 5.5 里的 SMTP 拨号）。两者的 handler 返回值都原样交给 asynq，
所以 `asynq.SkipRetry` / 归档语义在两种形态下都可用（用 `errors.Is` 判定）。

## 3. 任务数据模型（`sys_tasks`）

| 字段 | 说明 |
|---|---|
| `type` | enum：PERIODIC / DELAY / WAIT_RESULT（默认 PERIODIC）——决定 startTask 走 NewPeriodicTask / NewTask / NewWaitResultTask 三条装载路径 |
| `type_name` | 任务执行类型名——**既是 asynq 的 handler 路由键又是调度项去重键**（全局命名空间，见第 8 节） |
| `cron_spec` | cron 表达式（仅 PERIODIC 有意义） |
| `task_payload` | JSON 字符串载荷，装载时 `json.Unmarshal` 到 handler 注册的载荷结构（nil 兜底为空对象，asynq 拒绝 nil message） |
| `task_options` | JSON，映射 asynq 选项：`max_retry`→MaxRetry、`timeout`/`deadline`/`process_in`/`process_at`→对应 asynq 同名项、`unique_ttl`→Unique、`retention`→Retention、`group`/`task_id`→Group/TaskID |
| `enable` | 启停位：false 的任务只落库不进调度器；Create/Update 后按当前值决定是否装载 |
| `tenant_id` / 审计列 | mixin 装配（任务表带租户维度，管理页查询按租户隔离） |

## 4. 调度生命周期（TaskService）

- **Create（H8 守卫）**：`type_name` 必须已在调度器注册（`TaskTypeExists`），否则 400
  `task type [xxx] is not registered`（`task_service.go:131-132`，Update 走同一条判定 `:181-182`）
  ——防止无 handler 的幽灵任务（每个 cron tick 报错）。
  落库后按 `enable` 决定是否装载；装载失败**不掩盖**（DB 已建但任务不会跑，显式报错）。
- **Update**：改 `cron_spec`/`payload`/`options` 时先 `stopTask` 再 `startTask`（旧 entry
  注销、新 entry 重建）；`type`/`type_name` 变更需走删除重建。
- **ControlTask**：按 `type_name` 定位任务，行内 Start / Stop / Restart；未知控制类型显式拒绝。
- **全局控制**：`StopAllTask` = `RemoveAllPeriodicTask`（**清掉包括系统级在内的全部周期项**）；
  `StartAllTask`/`RestartAllTask`（先 Remove 再 Start）= 重新装载 sys_tasks + **末尾重注册
  系统级 cron**——顺序保证重启路径下系统任务必然恢复（见 5 节）。
- **startTask**：PERIODIC → `NewPeriodicTask(cron, typeName, payload, opts...)`；
  DELAY → `NewTask`（一次性入队）；WAIT_RESULT → `NewWaitResultTask`。
- **ListTaskTypeName**：返回调度器当前已注册的处理器类型名（管理页新建对话框的类型下拉源）。

## 5. 系统级常驻任务

### 5.1 租户到期扫描（`tenant_expiry_scan`）

cron `0 * * * *`（`pkg/task/tenant_expiry.go`）。handler 语义完整见
[plan_billing.md](./plan_billing.md) 第 4 节（状态映射 + 令牌吊销 + READONLY 分工）。
不写 sys_tasks——规避 typeName 去重（第 8 节），注册点固定在 `startAllTask` 末尾。

### 5.2 审计日志归档（`audit_log_archive`）

cron `30 3 * * *`。把超过保留期的六类审计行导出 JSONL 归档文件后从库中删除
（库瘦身 + ≥6 个月留痕的等保平衡）。配置：`configs/ops.yaml` 的 `ops.audit_archive.dir`
（默认 `./data/audit-archive`）、`ops.audit_archive.retention_days`（默认 180）。采集与字段语义见
[audit-log-producer-design.md](./audit-log-producer-design.md)。

### 5.3 备份（`backup`，一次性）

`AsyncBackup`：SystemContext 全量导出核心表 → JSON 序列化 → gzip → 上传对象存储（SeaweedFS）桶
`backups`（对象名 `<日期>/<名称>-<时间>.json.gz`）。**这是应用级逻辑备份**，
与 `scripts/backup/pg_backup.sh`（pg_dump 物理备份，30 份轮换）互补、互不替代。
桶内对象的保留/清理策略当前无自动化（见第 10 节）。

### 5.4 站内信广播（`broadcast_message`，一次性 + 幂等）

`InternalMessageService.SendMessage` 落库消息后入队；handler 按 messageId 分页拉取收件人
批量插投递记录。断点恢复（进程重启后未完成投递自动重试）+ 幂等
（(message_id, recipient_user_id) 唯一约束 + CreateBulk `ON CONFLICT DO NOTHING`）。
载荷只带 messageId（消息本体留在库里，载荷不带大字段）。语义属站内信子系统。

### 5.5 通知异步派发（`notification_dispatch`，一次性 + 台账幂等）

通知域里"调用方不需要投递结论"的那几个事件（找回密码 / 换绑验证码）在 `SendDirect` 落完台账行后
入队，SMTP 往返不再占住 HTTP；渠道测试邮件与站内信**故意保持同步**，判据与白名单见
[notification_domain_design.md](./notification_domain_design.md) §4 P2-3。要点（本任务是"幂等门不在
asynq 侧、在业务侧"的那个例外）：

- **载荷 `{delivery_id, target, title, content}`**：台账既不存正文、`target` 又是脱敏串，handler 无法从
  库里读回可投递的三元组，所以正文进载荷（代价与取舍记在通知域 §6 决策点 7）。这与 5.4 广播"载荷只带
  messageId"相反 —— 广播的本体在库里，验证码不在。
- **幂等门 = 台账状态**：handler 读回该行，`status != SENDING` 直接返回 nil（重投/归档后手工重跑都 no-op）。
  推论：**还有重试额度的失败必须留在 SENDING**，只写 `last_error` + `attempts`，否则第一次瞬态错误落了
  终态就把额度静默作废 —— 加新任务型时容易反过来写（写终态更"顺手"）。
- **选项写死在代码里**，不走 `sys_tasks.task_options`：`asynq.MaxRetry(3)`（⇒ 最多 4 次尝试，第 4 次才落
  终态 FAILED）+ `asynq.Timeout(30s)`（`pkg/mailer` 用 `DialContext`，配 `RegisterSubscriberWithCtx` 才真掐得断
  卡死的握手）。配置类错误（渠道没配/没启用/类型不对）与未注册渠道一律包 `asynq.SkipRetry`：
  重试不会让配置变好，只会把一个 OTP 载荷送进归档队列。
- **不入 `sys_tasks`**，与 5.1/5.2 同为"代码常驻"。但它确实进了 `ListTaskTypeName` 的注册面，
  所以管理页的类型下拉今天能选到它 —— 手工建一条这样的行只会在 handler 第一道守卫处报错
  （载荷缺 delivery_id），不会误发信；5.4 的 `broadcast_message` 同形。
- **运行期实测（2026-09-20，含"重试额度走完"的 4 次尝试轨迹）**：见通知域 §4 P2-3 的观测表。

### 5.6 通知台账超时清扫（`notification_delivery_sweep`）

cron `*/5 * * * *`（`pkg/task/notification_delivery_sweep.go`）。把 `sys_notification_deliveries` 里
`status = SENDING` 且 `created_at` 已超期 threshold 的行结算为 `FAILED`，`last_error` 写
`swept by notification_delivery_sweep: …`，**`attempts` 原样保留**——"拨过号却没回写结论"这条线索
正是它存在的理由。

补的是 5.5 的收口问题：台账先落 SENDING 再投递，于是"进程死在握手中途"、"结论回写失败
（通知域 P2-5 之后这一条会上抛给 asynq 重投，但同步侧不能因此回错给业务调用方、两支 `SkipRetry`
也不为重投 —— 留在账上的仍是没有结论的那一行）"、"Redis 里有任务但没有消费者"三种情况都会
留下一行永远停在 SENDING 的记录。代码里给这一行写 SENDING 的地方有四处（ent 列默认值
`notification_delivery.go:95`、同步与异步两条建账路径 `notification_service.go:156,:333`，
以及"还有重试额度时故意不写终态"的 `:413`），**没有一处会把它推向终态**。

- **handler 在通知域、调度项在这里注册**：与 5.1/5.2 同因——只有 `startAllTask` 会在
  `RestartAllTask`（先 `RemoveAllPeriodicTask`）之后被再次调用，调度项放别处就会在那条路径上丢失。
- **阈值** `configs/ops.yaml` 的 `ops.notification.delivery_stale_minutes`（分钟，默认 15，下限 10）。默认值照着 5.5 的预算放。
  预算 = 最多 4 次尝试 × asynq **v0.26** 的 `Timeout(30s)`，加上默认退避 `n^4 + 15 + rand(0..29)×(n+1)` 秒。
  **`n` 取的是 `msg.Retried`，而 asynq 只在写 retry 状态时才自增它**，所以第一次失败用的是 `n=0`：
  三次退避落在 15~44 / 16~74 / 31~118 秒（第 4 次失败时 `Retried` 已等于 `MaxRetry(3)`，直接归档、
  不再退避）⇒ **退避合计 62~236 秒**，再叠满 4×30s 的处理时间 ⇒ **预算 182~356 秒，最坏 ≈5.9 分钟**。
  缺省 15 分钟 = 最坏预算的 2.5 倍，多出来的余量是给队列积压的。
  **下限不许更低**：阈值小于预算会把"还在重试"的行定案，而定案的行会被 5.5 的幂等门挡掉，等于清扫亲手取消了
  一次还能救的投递。坏值按缺省、低于下限的值抬到下限，两种都会留一条 WARN。
  （下限首稿是 5 分钟：它当时照着旧版 asynq 的"2s/17s/82s ≈ 221 秒"算，那个公式没有随机项。
  通知域 P2-5 实测 4 次尝试跨 178.9 秒后抬到 10 分钟——按上式重算，5 分钟(300s) 也确实落在 356s 之内，
  结论不变。中间一版把 `n` 当成从 1 起算，得出"96~210 秒 ⇒ 最坏 504s ≈ 8.4 分钟"，两个上界都偏高。
  两次实测值 ~101s / ~179s 都落在"退避合计 62~236s"里（说明那两次尝试本身很快），
  **别拿单次实测当上界**。）
- **代价**：与"迟但会到"互斥。队列积压超过阈值时，清扫先定案、消费者后到达 → 那封通知不会发。
  运维上正确姿势是**放宽阈值**（或修队列），不是关掉清扫。
- **并发安全**：写入是一条带 `status = SENDING` 谓词的批量 UPDATE（先取候选 ID 再更新），
  比较交给 DB，所以同一瞬间被 handler 定案的行不会被扫回 FAILED。
- **运行期实测（2026-09-20）**：见通知域 §4 P2-4 的观测表。P2-5 又跑了一轮更狠的：结论回写被 Postgres
  触发器挡下 ⇒ 同一行 4 次尝试全部写不回、最后由本任务定案（`attempts=4` 保留），期间清扫任务自己也被
  同一个故障咬了一次并靠 asynq 重试自愈 —— 见通知域 §4 P2-5 的观测表。

### 5.7 套餐配额水位扫描（`plan_quota_watermark_scan`）

系统级常驻 cron（每日 09:00，`pkg/task/plan_quota_watermark.go`），不写入 `sys_tasks`；调度项在
`startAllTask` 末尾与其他系统级任务同构注册（`RestartAllTask` 后必然恢复），handler 在
`NewAsynqServer` 注册订阅（本节上方表格）。

语义、阈值与投递形态的全部细节见 [plan_billing.md](./plan_billing.md) §7.3。要点：只读扫描，用量源与
该文档 §7.1 计量完全同源；达到 80% 水位的 ON 租户按其管理员偏好语言投递站内信告警（一个租户一条消息）；
扫描频率即告警频率上限。投递复用审计日报的站内信内核（消息行 + 收件行；单收件人失败不阻断、全部失败才
报错重试）。判定与百分数是纯函数、有单测；扫描另有 SQLite 接线级单测与文案表双语单测。

### 5.8 通知归档集清理（`notification_archived_cleanup`）

系统级常驻 cron（每小时整点，`pkg/task/notification_archived_cleanup.go`），不写入 `sys_tasks`；
调度项在 `startAllTask` 末尾与其他系统级任务同构注册，handler 在 `NewAsynqServer` 注册订阅。

收的尾：重试耗尽的 `notification_dispatch` 任务被 asynq 移进 `asynq:{<queue>}:archived` 后没有任何
代码再碰它，而派发载荷带**明文一次性验证码**——台账侧那条线由 5.6 的清扫结算，两边不同步是有意的
（Redis 载荷有保留期、Postgres 台账是永久结论），本任务把前者的窗口钉死。

语义：懒构造 Inspector（与 TaskMonitorService 同源同口径的 `server.asynq` URI + 队列名推导），
分页列出归档集（排序按 LastFailedAt 降序，超期的都在队尾），**只删 `notification_dispatch` 一个类型**——
队列无命名空间，共库部署下归档集里可能躺着别的生产者的任务，不越界代删；先分页收集再统一删除
（避免边删边翻页的游标漂移），单条删除失败留痕不中断。保留期走 env
`ops.notification.archived_retention_hours`（小时），缺省 24、下限 1，非正值按缺省
（口径同 5.6 的阈值解析）。asynq 未配置（纯同步投递）时 handler 直接 no-op——同步形态不会产生归档任务。
谓词与队列名推导有单测（`notification_archived_cleanup_test.go`）。

### 5.9 工作流待办超时扫描（`workflow_timeout_scan`）

系统级常驻 periodic（每小时整点，`pkg/task/workflow_timeout.go`，`WorkflowTimeoutScanCronSpec`），
不写入 `sys_tasks`；调度项在 `startAllTask` 末尾与其他系统级任务同构注册
（task_service.go，`RestartAllTask` 后必然恢复），handler 为工作流域的
`WorkflowTimeoutScheduler.AsyncTimeoutScan`。

扫描全部 PENDING 待办按创建时间分级：超**催办阈值（默认 24h）**向审批人发催办站内信；
超**升级阈值（默认 72h）**把待办转办给审批人的组织负责人（上级）并通知双方。
`reminded_at` / `escalated_at` 非空即跳过——各只执行一次，防重复催办与升级转办后沿
组织树连环上转。同一时点顺带驱动 go-wind-flow 引擎的两条宿主 cron 链路
（`ResumeDueTimers` 定时器续跑 / `CheckDueTasks` 到期任务广播与 auto_approve/auto_reject；
windjson 定义不产定时器节点，常态为空扫描）。审批语义见
[workflow_module_design.md](./workflow_module_design.md)。

## 6. 脚本任务桥（`script_task`）

asynq mux 的"Start 后不能注册 handler"约束 vs 脚本处理器运行期动态增删——故启动期注册
**一个固定分发类型**，处理器名放载荷 `handler` 字段，由 `ScriptRuntime.RunScriptTaskHandler`
按名分发。sys_tasks 行写法：`type=PERIODIC`、`type_name="script_task"`、`task_payload=
{"handler":"<名>","params":{...}}`。脚本删除/禁用后处理器在 Resync 时按代际清理。
`task.register_handler` 的签名与 `opts` 默认值见 [script_system.md](./script_system.md)
「五类扩展点 → 2. 定时任务」，沙箱与资源限制在「语言与沙箱」一节（不是同一节，别只点前者）。

## 7. 管理页（三端 `system/task`）

任务列表（启停位、类型、cron、载荷只读展示）+ 新建/编辑抽屉（类型下拉 = ListTaskTypeName
实时注册面、cron、payload JSON、选项）+ 行内启停/重启。全部经 `/admin/v1/tasks*` 端点
（MODULE_TASK），受权限面与租户闸门管控（新部署记得「接口同步」，见
[tenant_isolation.md](./tenant_isolation.md) §4.3）。

## 8. 多租户语义与调度器限制

- `sys_tasks` 带租户列：管理页的列表/详情查询按租户隔离（ent 隐私层，见 tenant_isolation 第 5 节）；
  `StartAllTask` 用 **SystemContext** 跨租户装载全部任务（调度装载必须全量）。
- **typeName 路由键与多租户并存（2026-11-09 根治）**：调度器用 typeName 做 handler
  路由键——同名 PERIODIC 各租户各行如今**并存注册**（各自 entry 各自 cron/payload，
  到点各自触发，执行数据来自各自载荷，互不干扰）。历史限制（后注册覆盖 entryIDs 致
  先注册项成孤儿、startAllTask 按 typeName 去重只调度首个）已根治：TaskService 维护
  按**行**的 entryID 账本（ownerKey=`row:<sys_tasks.id>`，系统级任务用 `sys:<typeName>`），
  注销走"账本逐 entryID `RemovePeriodicTaskByID` + typeName 兜底"，stopAllTask 后对
  账本残留逐 ID 补刀——Update 覆盖与 RestartAllTask 累积两类孤儿泄漏已消除。
  handler 侧按各自载荷执行（如 agent_run 载荷带 appId、脚本桥带 handler 名），多租户
  自然隔离；handler 无租户语义的类型（如 script_task 的全局脚本）多行并存仍会各自
  触发同一全局处理器，部署时需自行约定。

## 9. 运维与排障

| 症状 | 核对顺序 |
|---|---|
| 任务没跑 | ① `enable` 位；② typeName 是否在注册面（ListTaskTypeName / 启动日志里 `…定时任务已注册（cron=…）`：多条前后缀并不一致，只有到期扫描那条带"系统级"字样，检索请用 `定时任务已注册` 而不是 `系统级`）；③ H8 拒绝创建的报错（未注册类型）；④ 调度器是否配置（`server.asynq.uri`，未配置整个子系统静默缺失） |
| StopAllTask 后系统任务还在 | 正常——StartAllTask 末尾自动重注册；要彻底停系统任务只能停服务或改代码 |
| 备份对象 | 对象存储 `backups` 桶（SeaweedFS），日期分层对象名；恢复 = 下载 JSON 反序列化（当前无自动恢复流程） |
| 归档目录/保留期 | `configs/ops.yaml` 的 `ops.audit_archive.dir` / `ops.audit_archive.retention_days`（改后下个 03:30 周期生效） |
| 改了 cron 没生效 | Update 走 stop→start 重装载；确认后看管理页行内状态与调度器日志 |
| 通知台账一直 `SENDING` / 验证码邮件迟迟不来 | ① 先确认还在不在阈值内（默认 15 分钟）：超期的行会被 5.6 扫成 `FAILED`，`last_error` 里带 `swept by notification_delivery_sweep` 就说明"没人给它结论"已经是既成事实，重点转向②③；② `server.asynq.uri` 是否配置（没配 ⇒ 通知整体退回同步投递，属预期不是故障）；③ 任务有没有被同机的别的项目抢走（第 10 节"队列无命名空间"）：`asynq:{default}:retry` / `:archived` 里躺着它，而 `asynq:servers:*` 心跳里有多个进程 ⇒ 就是这个；④ 读台账的 `attempts` 与 `last_error`：`attempts=0` 且 `SKIPPED` = 入队前的配置预检就没过，是渠道配置问题，与队列无关；`attempts>0` 而状态被扫定案 = 拨过号但结论没写回来 |

## 10. 边界与已知问题

| 项 | 现状 |
|---|---|
| ~~typeName 路由/去重键合一~~ | **已根治（2026-11-09）**：entryID 按行账本 + `RemovePeriodicTaskByID` 精准注销，同名 PERIODIC 各租户并存注册/按行注销（第 8 节）；Update 覆盖与 Restart 累积两类孤儿泄漏同步消除 |
| 备份恢复流程 | 导出上传 + 桶生命周期清理已备；**恢复侧已补（2026-10-03）**：`BackupRepo.RestoreCoreTables`（备份 JSON data 段 → 8 张核心表，保留原 ID、单事务、仅允许空库非空即中止；动态 INSERT 表无关实现，逻辑名→sys_ 物理表映射）。**演练流程见 docs/backup-restore-drill.md**。restore 管理页/RPC 未做（演练走测试/一次性程序，避免活库误恢复入口） |~~桶内对象无生命周期清理~~ 已补（2026-10-03）：AsyncBackup 上传成功后顺手清理超过保留期的旧备份——`configs/ops.yaml` 的 `ops.backup.retention_days`（默认 30 天；<=0 显式关闭）；清理为 best-effort，单个删除失败留日志并继续，不影响任务结论；列举/删除失败 Errorf 留痕 |
| WAIT_RESULT 型 | 枚举与装载路径在，无内置消费方示范；语义同 asynq wait-result |
| ~~系统级任务的可见性~~ | **已落地（方案 C'，asynq Inspector 只读视图，零新表）**：`TaskMonitorService`（`task_monitor_service.go`，平台管理员守卫）懒构造 Inspector（`server.asynq` 同一 Redis URI——队列无命名空间的坑自动自洽），`POST /admin/v1/system-tasks:inspect` 返回 `SchedulerEntries()`（各常驻任务 cron + Next/Prev 入队时间，Prev 零值=从未跑过）与各队列 active/retry/archived 状态及失败明细（TaskInfo.LastErr/LastFailedAt/Retried）；三端任务页「系统级任务」弹窗消费（react `SystemTasksModal.tsx` 先行，ele/vben 同构）。不入 sys_tasks、不可停的设计不变；asynq 给不了的持久执行历史仍按原评估：需要时配 asynq Retention（零表）或再立执行流水表 |
| **时间窗谓词要看驱动怎么渲染时间** | `created_at` 这类经 `timestamptz`（Postgres）存的列按"瞬间"比较，任何时区渲染都对；但同一句谓词跑在把时间渲染成**带时区文本**的驱动上（本机 sqlite 回归测试即此形）就成了字典序比较。坑的来源是写入侧：`SendDirect` 的 `created_at` 经过 `timestamppb` 往返（渲染成 UTC），而谓词参数 `time.Now()` 带本地时区（+08）—— 实测会把"一分钟前"的行判成"十五分钟前"。`SweepStaleSending` 因此把比较侧统一 `.UTC()`；**新写按时间窗筛行的任务时同样注意**（审计归档 `CreatedAtLT`、到期扫描 `ExpiredAtLTE` 目前只在 Postgres 上实测过） |
| **asynq 队列没有命名空间** | 键形如 `asynq:{<queue>}:…`，**不带应用前缀** ⇒ "同一个 Redis DB + 同一个队列名"就是同一个队列。两个项目共库时互相抢任务，抢到的一方没有 handler 就 `handler not found` 退避重试直至归档（本机 DB 1 上实测读到过本仓 `tenant_expiry_scan` 躺在 `asynq:{default}:retry` 里，而同一 DB 里同时活着另一项目的 worker）。唯一的隔离手段是 `server.asynq.uri` 换 DB（或改 `queues` 名字），**部署时共库必须显式错开**；库层不提供"按消费者组区分"的能力 |
