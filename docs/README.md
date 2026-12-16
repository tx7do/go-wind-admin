# 文档索引（docs/）

本目录是 GoWind Admin 的全部项目文档入口。文档分**两层**，各有分工：

| 层 | 位置 | 定位 | 读者 |
|---|---|---|---|
| **教程层** | [`tutorial/`](./tutorial/) | 循序渐进的学习路径：每章一个目标，讲清概念与链路，细节链接到参考层 | 从零接手本项目的开发者（采用者 / 新成员） |
| **参考层** | 本目录下各专题文档 | 每篇一个主题的**唯一权威**说明：完整机制、约定、运维边界 | 动手改对应子系统前必读（维护者 / 贡献者） |

**规则：两层冲突时，以参考层与代码为准，修教程层。** 教程只负责"路径与概念"，不承载细节——细节变更只改参考层，教程层的链接与叙述保持低频维护。

---

## 教程层（按序学习）

| 章 | 主题 | 前置 | 你将得到 |
|---|---|---|---|
| [01 架构全景](./tutorial/01-architecture-overview.md) | monorepo 布局、一次请求的完整路径、横切系统地图 | 无 | 知道代码都在哪、请求怎么流 |
| [02 从零跑起来](./tutorial/02-get-it-running.md) | 本地开发环境搭建、三端任选其一登录进系统 | 01 | 一个可调试的本地环境 |
| [03 代码生成链路](./tutorial/03-codegen-chain.md) | proto→Go、proto→TS、schema→ent 三条生成链与边界 | 02 | 知道哪些代码是生成的、哪些是手写的 |
| [04 第一个业务模块](./tutorial/04-first-crud-module.md) | 端到端新增一个 CRUD 模块（后端+前端） | 03 | 亲手跑通一遍完整开发闭环 |
| [05 权限模型](./tutorial/05-permission-model.md) | 认证与令牌、路由/按钮/字段可见性、authz 引擎 | 04 | 理解"谁能看到什么、调到什么" |
| [06 多租户与行级隔离](./tutorial/06-multi-tenant-isolation.md) | Api 表闸门、数据层租户谓词、数据范围五档 | 05 | 理解"行级谁的数据"与部署闸门 |
| [07 审计与等保](./tutorial/07-audit-compliance.md) | 六类审计日志的采集与留存、口令策略/MFA/限流 | 01 | 知道审计能力怎么用、边界在哪 |
| [08 脚本系统入门](./tutorial/08-script-system.md) | 五类扩展点、安全模型、最小示例 | 02 | 会用脚本扩展平台行为而不发版 |
| [09 部署上线](./tutorial/09-deployment.md) | 部署形态决策、SSE 网关、生产密钥、备份 | 02 |
| [10 AI 模块](./tutorial/10-ai-module.md) | 模型提供商配置、流式对话、知识库 RAG、用量配额、脚本/任务集成 | 02（建议先读 05/06） | 把系统安全地放到生产 |
| [11 通知订阅](./tutorial/11-notification-subscription.md) | 三件套分工（订阅并入路由规则）、四类事件与扇出方向、租户配置三步、测试投递排障 | 02（建议先读 06） | 配好租户级通知订阅并会排障 |

### 按角色的推荐路线

- **全栈采用者**（拿脚手架做自己产品）：01 → 02 → 03 → 04 → 05 → 06 → 09；07/08 按需。
- **只维护一套前端的采用者**：01 → 02 → [只保留一个前端](./adopt-one-frontend.md)（**在动手写业务之前**先裁掉另外两端）→ 03 → 04（只做你那一端）→ 05 → 09。
- **后端开发者**：01 → 02 → 03 → 04 → 06 → 07，再按子系统读参考层。
- **前端开发者**：01 → 02 → 03（重点 TS 生成链）→ 04（前端半）→ 05，再读对应端 `frontend/admin/*/AGENTS.md`。
- **运维 / 安全**：01 → 02 → 07 → 09，参考层 `backend_deploy.md`、`audit-log-producer-design.md`。
- **给本仓提 PR 的贡献者**：全部教程 + 根 `AGENTS.md` 与对应端 `AGENTS.md`（仓库约定以 AGENTS.md 为准）。
- **不开新模块、只改已有资源字段**（日常最高频）：直接读 [改一个字段速查](./field_change_guide.md)，它自带"你要跑几条命令"的判档，不必按序读教程；判到 D 档再回 04 章。

---

## 参考层（按主题查阅）

| 文档 | 主题 | 什么时候读 |
|---|---|---|
| [backend_project_struct.md](./backend_project_struct.md) | backend 目录结构与各目录职责 | 改动涉及新目录/新文件位置时 |
| [list_query_rule.md](./list_query_rule.md) | 列表查询协议：分页、排序、过滤操作符、字段掩码 | 写列表/搜索前后端时 |
| [field_change_guide.md](./field_change_guide.md) | **改一个字段速查**：A/B/C/D 四档要跑哪几条命令、碰哪几个文件；哪些事明确不用做（接口同步/菜单/SQL/字段权限）；两个"接口 200 但结果是错的" | 给已有资源加字段、只调自己那一端之前——日常最高频的活，02 与 04 之间的空档 |
| [crud_module_guide/](./crud_module_guide/) | 新增完整 CRUD 业务模块的端到端手册：README 跨端编排与通用陷阱、backend.md 后端全流程与样例镜像索引、三端各自的页面实现参考（正文为英文原稿） | 接到「新增模块/新增资源/新建管理页」需求、动工新增整个模块之前；只给已有资源加字段先看 field_change_guide.md |
| [ai_collaboration.md](./ai_collaboration.md) | AI 协同开发：CRUD 前后端 CLI 生成管线（`gow generate` / `make openapi`+`make ts` / `gow frontend gen`）每步实测参数、三端产物落点表、产物验收清单、已知坑速查 | 用 AI Agent 开发本仓（尤其新增 CRUD）时——AGENTS.md「代码生成器」一节的管线细节版 |
| [frontend_authority.md](./frontend_authority.md) | 前端权限：路由访问模式、按钮权限码/角色、字段级权限 V1 | 改路由/按钮可见性/受控字段时 |
| [adopt-one-frontend.md](./adopt-one-frontend.md) | 只保留一个前端的裁剪：三端独立性实测、`make ts` 回流、CORS、菜单表无"端"维度的后果；机制包消费（§6）、**目录所有权契约与 merge 升级 runbook**（§7：加模块只新增文件、lockfile/generated 不手解、残留缝清单） | 决定只用 react / vue-element / vue-vben 之一、要删掉另外两端之前；二开期间每次跟上游 merge 前回看 §7 |
| [authentication.md](./authentication.md) | 认证与令牌链路：登录全流程、令牌结构与配置、刷新轮换与 Cookie、机器令牌、MFA、限流/策略/验证码、会话吊销 | 改登录/令牌/刷新/MFA/限流/策略前 |
| [tenant_isolation.md](./tenant_isolation.md) | 多租户隔离：上下文链路、HTTP 闸门、数据层读写隔离、套餐联动、覆盖边界、接入与排障 | 改隔离层/Api 表/套餐门禁、新表接租户前 |
| [plan_billing.md](./plan_billing.md) | 套餐与计费管控：三档到期策略全链路、模块白名单、配额与用量计量、租户数据清理 | 改套餐/配额/到期处置、租户 403 排障前 |
| [task_system.md](./task_system.md) | 任务调度系统：配置与启动链、任务数据模型、调度生命周期、系统级常驻任务、脚本任务桥、管理页、多租户语义与排障 | 加任务类型、排"任务没跑"、接新调度需求前 |
| [sys_config.md](./sys_config.md) | 参数管理（sys_config）：平台全局动态参数的键值模型、缓存读取器（GetConfigBool/Int/String 与负缓存）、写路径与多实例 Redis 失效广播、内置参数按键补种、新参数接入步骤 | 接入新的运行时参数、改口令策略阈值链路、排"改了参数没生效"前 |
| [sse_architecture.md](./sse_architecture.md) | SSE 推送架构：服务端配置与生命周期、流鉴权与 streamID 语义、事件生产、三端消费模块、部署拓扑与排障 | 改推送链路、加新事件类型、排"收不到通知"前 |
| [notification_domain_design.md](./notification_domain_design.md) | 通知域：现状盘点、与 go-wind-im 的可抄性对照、运行期实测发现、移植记录与代码生成坑。各阶段（P0–P2 / C / C7 / M / N / P3 / SMS 及遗留欠账）的落地状态以文内状态标记与验收清单（§4、§7）为准，本索引不转载状态史 | 动通知相关代码前先读；推进新阶段（如给告警接短信）、改台账或路由规则语义前回来更新文内状态标记 |
| [data_scope_design.md](./data_scope_design.md) | 角色级数据范围：五档语义、聚合、执行层、新表接入步骤 | 新表接入数据范围或改聚合规则前 |
| [audit-log-producer-design.md](./audit-log-producer-design.md) | 六类审计日志的生产者设计与采集层实施状态 | 改审计采集、加新日志字段时 |
| [script_system.md](./script_system.md) | 脚本级插件系统：五类扩展点、安全模型、运维 | 写脚本/改钩子点/接任务桥前 |
| [backend_file_upload.md](./backend_file_upload.md) | 文件上传链路：对象存储部署（SeaweedFS）、`oss.yaml`、安全校验 | 涉及上传/下载/对象存储部署时 |
| [backend_deploy.md](./backend_deploy.md) | 部署：Docker 两模式、PM2、SSE 网关、生产密钥、hosts | 部署或改部署脚本时 |
| [backup-restore-drill.md](./backup-restore-drill.md) | 备份恢复演练：8 张核心身份/权限表备份/恢复的覆盖边界（空库整体恢复、保留原 ID）、不碰活库的演练流程与灾备恢复步骤 | 做备份/恢复演练、灾难恢复，或动 `BackupRepo` 导出/恢复链路前 |
| [backend_development_environment_preparation.md](./backend_development_environment_preparation.md) | 后端开发工具安装、Go 模块代理配置 | 新机器搭后端环境时 |
| [frontend_development_environment_preparation.md](./frontend_development_environment_preparation.md) | 前端开发工具安装、npm 镜像源 | 新机器搭前端环境时 |
| [windows-startup-guide.md](./windows-startup-guide.md) | Windows 本地从零启动全流程与常见问题 | Windows 开发机首次搭建时（含 FAQ） |
| [design-language.md](./design-language.md) | 三端视觉唯一权威值表（颜色/圆角/布局尺寸） | 改任何视觉相关代码前 |
| [form_drawer_close_guard.md](./form_drawer_close_guard.md) | 表单抽屉关闭守卫：遮罩/ESC/X/取消四路径脏数据确认，三端实现约定 | 改表单抽屉关闭行为、新做表单抽屉前 |
| [notify_channels_expansion.md](./notify_channels_expansion.md) | 通知渠道全量扩展：settings JSONB + schema 驱动动态表单 + 通用 Sender；39 渠道清单与 Target 语义 | 接新扩展渠道、改渠道配置表单/发送链路前 |
| [ai_agent_orchestration.md](./ai_agent_orchestration.md) | AI Agent 编排：图 DSL（九种节点：start/knowledge/llm/http/script/parallel/subflow/condition/end）、frontier 波次执行（并行/循环合法）、工具市场（脚本工具→LLM）、版本化（revision 留底/恢复）、定时触发与对外 API（M3 全收官）；复用 AI 模块与脚本沙箱链路 | 做 Agent 编排相关改动（画布/引擎/运行台账/版本历史/定时触发/工具市场）前 |
| [ai_module.md](./ai_module.md) | AI 模块：流式对话语义、提供商密钥、AI_TOKENS 配额与白名单、知识库 RAG（含文件上传/重索引任务）、脚本 ai 模块、审计日报、安全洞察（告警零文案 i18n 架构）、智能问数（双白名单+租户谓词）与 pgvector 部署要求 | 改 AI 相关代码（对话/提供商/知识库/配额/脚本 ai）前 |
| [print_template.md](./print_template.md) | 打印模板（单据打印设计器）：定位边界、选型决策（fork 接管 MIT 内核 worm-vue3-print）、总体架构、数据模型、三端接入、输出链（浏览器打印/服务端 PDF/静默打印）、M0–M4 分期（全部收官）与渲染前脚本钩子 | 动打印模板相关代码、接列表行打印按钮或改模板数据模型前 |
| [bi_dashboard.md](./bi_dashboard.md) | BI 仪表盘（设计器+大屏渲染）：定位边界、bi_dashboards 数据模型（乐观锁/内置种子/租户隔离）、三端入口（仪表盘/设计器/管理页）、主题跟随语义（auto vs 钉死）、全屏、库依赖与宿主集成注意 | 动 BI 模块（图表/设计器/持久化/主题）相关代码、接 api 数据集 resolver 前 |
| [workflow_module_design.md](./workflow_module_design.md) | 工作流模块（**M0–M4 全部收官**，示例业务=请假 demo）：go-wind-flow 引擎集成边界（装配五件/Listener 三副作用）、六表数据模型（admin mixin 全套）、身份解析（LEADER/POSITION/ROLE+委托）、配额闸门、BFF 13 RPC 面、三端审批中心与设计器接入；集成复盘另见 [articles/2026-12-workflow-engine-integration.md](./articles/2026-12-workflow-engine-integration.md) | 动工作流相关代码（审批/流程定义/待办/委托/业务接线）前 |
| [brand/](./brand/) | 品牌资产（logo / favicon / 锁版 / wordmark） | 换品牌或引用素材时 |

另：仓库级开发约定（铁律、门禁、工具链）在根 [`AGENTS.md`](../AGENTS.md) 与各端 `AGENTS.md`，属于维护层文档，不在本目录。

---

## 维护约定

1. **功能变更时**：改参考层对应文档；检查教程层的链接是否仍成立；叙述性内容尽量不动。
2. **发现教程与代码不符**：以代码与参考层为准修教程，并在 PR 里注明。
3. **新增专题文档**：加入参考层清单表格；如属于某个教程章的深读范围，在对应章补链接。
4. **新增教程章**：更新本索引与 `tutorial/README.md` 的地图，保持前置依赖标注准确。
