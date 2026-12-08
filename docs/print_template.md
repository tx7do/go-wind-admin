# 打印模板（单据打印设计器）设计文档

> **状态：M0–M4 全部收官（2026-12-08），含输出链 v2 的渲染前脚本钩子。** 本文档是打印模板模块的唯一权威说明：
> 定位边界、选型决策记录、总体架构、数据模型、三端接入、输出链与分期计划。
> 动打印模板相关代码前先读本文；各阶段落地记录以文内标记为准（§8 分期表与 §8 下方落地记录）。

## 1. 定位与边界

打印设计器回答的问题只有一个：**把一条（或一组）业务数据，按用户自定义的模板排到纸上**。
定位是「单据 / 标签打印模板」，不是 BI 报表工具。

与相邻能力的分工：

| 需求形态 | 用什么 |
|---|---|
| 把列表数据拿走加工 | Excel 导入导出（已有，服务端导出 + 客户端导出） |
| 数据统计、交叉分析、大屏 | **不做**（BI 报表是独立品类：积木报表 / UReport） |
| 单据、标签、面单、工牌排版打印 | **本模块** |
| 打印前的数据加工 / 条件逻辑 | 模板内轻量表达式（内核自带）；图灵完备加工走脚本系统钩子（§7） |
| 「描述一句话生成模板」 | AI 生成（§7，接 AI 模块） |

**明确不做**：BI 报表设计器、套打毫米级精调承诺（标签/面单类以连续纸 + 微调偏移配置覆盖）、
租户自写服务端渲染插件、工作流表单打印（无工作流）。

竞品事实：JeecgBoot 的积木报表（含打印设计）是其核心卖点；简道云/宜搭等平台打印模板是标配；
若依没有。本模块是「底座给轨道业务造车」的轨道能力——采用者用 CRUD 生成器造出订单/库存/工单后，
单据出不了纸面，业务模块就没有闭环。

## 2. 选型决策（决策记录）

前提约束：本仓 **MIT**；产品定调「做完善」（深度绑定内核、长期演进）——因此许可证从
"风险项"升级为"一票否决项"，稳定性优先于省代码（维护者裁决：不介意多实现代码，只要稳）。

| 候选 | 协议 | 结论 |
|---|---|---|
| hiprint（vue-plugin-hiprint） | 内核 hiprint 2.5.4 公认 **LGPL**，npm 包装声明 MIT 属衍生争议区 | ❌ 淘汰。生态最大但许可证脏，与"做完善 + MIT"冲突 |
| **worm-vue3-print** | **MIT**（依赖均已审计，全 MIT/Apache/ISC 系） | ✅ **基座**。见下 |
| openprint | **GPL-3.0** | ❌ 代码零复用。仅采点子（AI 生成模板、云打印队列），且仅 7 commits 无架构参考价值 |
| 全自研 | MIT | ❌ 不选。拖拽画布是打磨型工程（吸附/标尺/撤销重做/组合），月级成本；接管 fork 后稳定性取决于"谁维护"而非"谁写的"，fork 即把风险转入自己手里 |

**决策：fork 接管 [worm-vue3-print](https://github.com/worm-longliu/worm-vue3-print)（v1.3.11，MIT）的
`core` + `canvas` + `common` 三个包，以独立仓维护（建议名 `go-wind-print`，npm 包 `@go-wind/print-*`，
具体名 M0 定稿），本仓按精确版本依赖自己的 fork——不挂靠上游 npm。**

决策理由：

1. **稳 = 自己维护，而非挂靠他人版本。** 上游 18 stars、单人维护、bus factor = 1，作为 npm 依赖
   长期挂靠是最大风险源；MIT 允许随时 fork，fork 之后该风险即告消除。上游继续活跃则择期同步
   （fork 保留 upstream remote 与同步窗口），停更则无感。
2. **架构与本仓同构**：`core` 纯 TypeScript 零框架依赖（表达式引擎 + 同构渲染管线
   `bindData → paginate → generateHtml`），三端天然共用；`canvas` 是 Vue 3 设计器画布，
   vue-element / vue-vben 直接使用；`common` 是 Custom Element + Shadow DOM 通用宿主形态，
   是 react 端的预期通道。
3. **文档与工程化成熟**：中文文档全套（快速开始 / API / 表达式引擎 / 渲染管线 / 三端一致性 /
   静默打印）、32 项 UI 验收脚本、架构守卫脚本、诚实标注的已知限制。
4. 上游"私有件"经克隆实测**源码全在公开仓库里**（不发 npm 而已）：Electron 静默打印客户端
   （约 3.6k 行）与 Playwright PDF 微服务（约 1.7k 行）都在 workspace 源码树中，协议与 SDK
   （`core/client`，端口探测自 127.0.0.1:17521）开放——fork 即 100% 自有，无任何黑盒。

## 3. 总体架构

```
┌─ go-wind-print（fork，独立仓，MIT）────────────────────────┐
│  @go-wind/print-core     纯 TS：表达式引擎（safelist）、     │
│                          bindData/paginate/generateHtml、   │
│                          静默打印 SDK（/client 子路径）      │
│  @go-wind/print-canvas   Vue3 设计器画布（拖拽/标尺/图层/     │
│                          撤销重做/多选组合；无 UI 库依赖）    │
│  @go-wind/print-common   Custom Element 形态（react 宿主）   │
└──────────────────────────────────────────────────────────┘
            │ npm 精确版本
┌─ go-wind-admin（本仓）─────────────────────────────────────┐
│  后端模板域：sys_print_templates CRUD + 种子模板 + 权限/租户  │
│  三端接入：模板管理页 + 数据绑定面板 + 列表行「打印」         │
│  输出链：浏览器打印 / 服务端 PDF（chromedp）/ 静默打印对接    │
│  差异化：AI 生成模板（AI 模块）/ 脚本渲染钩子 / 套餐配额      │
└──────────────────────────────────────────────────────────┘
```

数据流（模板 JSON 是唯一事实源，存库）：

```
sys_print_templates.payload (TemplateData JSON, 毫米布局, 含 schemaVersion)
  → bindData(payload, 行数据)     // {field.path} 绑定 + 表达式求值
  → paginate(bound, …)           // 智能分页/跨页表头/小计
  → generateHtml(pages)          // 同构 HTML
  → 浏览器打印 | chromedp → PDF | 静默打印客户端
```

模板内表达式用内核自带的 safelist 求值器（轻量、无 IO、安全），**不接** Lua/JS 脚本引擎
（重量不匹配）；需要图灵完备的数据加工时走脚本系统新增的渲染前钩子（§7）。
模板元素含任意 HTML 时由内核依赖 dompurify 消毒（fork 继承该依赖并纳入审计清单）。

## 4. 数据模型与后端

按 CRUD 模块定式（`docs/crud_module_guide/`）落地，命名细节 M1 定稿，方向如下：

- 实体 `sys_print_templates`（遵守"ent 实体禁叫 Config"类命名纪律）：

| 字段 | 说明 |
|---|---|
| `name` / `code` | 显示名 / 唯一编码（code 租户内唯一，供业务按编码调用） |
| `resource_key` | 绑定资源标识（对应菜单/资源的 generated service 键） |
| `payload` | TemplateData JSON（JSONB），带 `schemaVersion` 字段供演进 |
| `builtin` | 系统内置标记（内置模板禁删改，可复制派生） |
| `tenant_id` | 租户外键，走既有租户隔离 mixin |
| `paper` / `orientation` / `margins` | 常用版式冗余列（列表页直接展示，免解析 JSONB） |

- 命令链：proto → `gow api` → `make ts` → 管理页「接口同步」登记 Api 表 → 「菜单同步」MERGE；
  与 `docs/field_change_guide.md`、`docs/crud_module_guide/` 完全同轨，无特殊命令。
- 权限点照常登记（模板管理页 + 行打印按钮各一组）；租户闸门 fail-closed 语义不变。
- **种子模板**走 `pkg/constants/default_data.go` 的 count==0 播种定式：选不依赖业务域的样例
  （用户工牌、资产标签、通用单据各一），绑演示资源；worm 自带的采购收货单等业务模板作参考不直接搬。
- **无新增数据通道 = 无新增越权面**：模板渲染数据就是前端在既有权限下已可见的行数据；
  服务端 PDF 批量渲染时后端按当前用户上下文调用既有 List/Get 服务，不旁路权限。

## 5. 三端接入

dev 策略例外说明：本模块**内核三端同一份**（设计器交互一致性由同一内核保证，谈不上端间先后）；
管理页 / 绑定面板 / 打印按钮的 UX 仍以 react 为行为基准先行，双 Vue 跟进移植。

| 端 | 设计器画布 | 说明 |
|---|---|---|
| vue-element / vue-vben | `@go-wind/print-canvas` 组件直用 | 成熟路径：`<PrintDesigner :fields :initial-template @save @preview>` + `PrintHtmlPreview`；注意 canvas 的 style.css 全局引入一次 |
| react | `@go-wind/print-common`（Custom Element）✅ M0 已定案可行 | react 19.3.1 实测通过（见 §8.1）；两条接入铁律：`registerAll()` 必须在 mount 之前、对象入参走 ref 赋 property。fork 内继续维护稳定性（上游有 PARITY.md 追踪 canvas/common 视差） |

统一约定：

- **列表行「打印」**走 TableActions 定式（图标 + 文本；打印不入「更多」下拉，属于高频动作），
  按钮挂权限点；行数据直接作为 printData 喂模板。
- **打印预览抽屉**遵守 `docs/form_drawer_close_guard.md`（预览抽屉无表单脏数据，守卫按其"只读
  抽屉"档处理）；抽屉标题遵守三端统一拼句词条。
- **数据绑定面板**：资源选择器 → 读 `make ts` generated service 的字段 schema 生成字段树
  （含字段路径，如 `order.items[].sku`）；面板为各端原生 UI（design-language 管辖），设计器画布
  在 Shadow DOM 内不受三端样式体系管辖（隔离是特性：三端看到同一个设计器）。
- 管理页其余部分（列表/搜索/抽屉壳）完全按三端各自规范与 design-language 落地。
- i18n 三份 locales 按 `menu-i18n` 惯例对齐；菜单图标注意 vben 端 lucide 离线渲染约束。

## 6. 输出链

| 输出 | 阶段 | 实现 |
|---|---|---|
| 浏览器打印 / 另存 PDF | M2 | `PrintHtmlPreview`（ref.print()）浏览器原生；零新增服务端依赖 |
| 服务端 PDF + 批量合并 | M3 | Go 侧 chromedp（headless Chromium）渲染 `generateHtml` 产物；多行 → 多页合并单 PDF；渲染池 + 超时 + panic 兜底；产物走既有文件下发链路并记审计 |
| 静默打印 | M3 文档化 / M4 可选自研 | 先对接 worm 官方客户端二进制（协议开放，SDK 在 core/client）；采用者按部署文档自行装配；后续若自研 Electron 客户端照同一协议实现，对前端零改动 |

三端一致性约束（继承上游结论，写入部署文档）：像素级一致要求**字体与 Chromium 内核同源**——
服务端渲染容器需安装与客户端约定一致的字体集；不做此承诺时降级为"版式一致、像素不承诺"。

### 6.1 服务端 PDF 实现说明（M3 已落地，2026-10-28）

- **渲染器**：外部依赖 `github.com/tx7do/go-utils/printrender`（chromedp 池，自动探测 Chrome→Edge，`CHROME_PATH` 可覆盖；
  `SetRenderer` 留接口可切 worm 生态 print-render 伴生容器）。只做 HTML → PDF（PrintToPDF），
  分页/布局全部由前端内核完成——**预览即所得**，后端不重排。
- **端点**：`POST /admin/v1/print-templates:render-pdf`（PrintTemplateService.RenderPdf）。
  请求 `{html, filename, paperWidthMm, paperHeightMm, landscape, background}`；响应 `{pdf(bytes=base64),
  filename}`。HTML 上限 8 MiB；纸张毫米必须传。**批量** = 前端把多行渲染合并为单个 HTML 一次调用。
- **部署要求**：后端所在机器/镜像需 Chrome 或 Edge（含 CJK 字体集）；无浏览器时接口报
  `render pdf failed`（日志含原因）。打印服务无网络需求（启动 flag 已收窄攻击面）。
- **安全边界**：HTML 来自已鉴权的管理端（权限点走 Api 表闸门），内容经内核 dompurify 消毒；
  headless 实例无网络/存储访问需求。
- **Linux 部署清单**（功能可用，三个运行条件）：
  1. **浏览器二进制**：`chromium` / `google-chrome-stable` / `microsoft-edge` 任一（探测路径已覆盖
     /usr/bin 标准位置 + `CHROME_PATH`）；Alpine 装 `chromium`（musl 自带包，路径同为 /usr/bin/chromium）。
  2. **系统库与沙箱**：最小镜像缺 Chrome 共享库（libnss3/libgbm1/libasound2 等，Debian 系
     `apt-get install -y libnss3 libgbm1 libasound2 libatk-bridge2.0-0 libgtk-3-0`）；容器以 root 运行时
     渲染器自动追加 `--no-sandbox`（`PRINTRENDER_NO_SANDBOX=0` 可关），非 root 运行不加。
  3. **CJK 字体**：无中文字体的 Linux 上 PDF 中文会变豆腐块——镜像装 `fonts-noto-cjk`（Debian 系）；
     要"预览即所得"再对齐客户端字体集（见上文同源约束）。
  镜像骨架：`FROM base → apt 安装上述三类 → COPY backend → ENTRYPOINT`；验证容器内可用：
  `curl -X POST :7788/admin/v1/print-templates:render-pdf ...` 返回 `%PDF-` 头即通。
- **IAB 实测（2026-10-28）**：用户行打印 → 对话框「服务端 PDF」→ 下载事件到达（全栈：前端 HTML →
  chromedp PrintToPDF → base64 → Blob 下载）。
- **静默打印**：采用者在打印客户端机器安装 worm 官方 electron-hiprint 客户端（GitHub Releases
  下载，SHA256 校验），前端经 `@worm-vue3-print/core/client` SDK（WebSocket 127.0.0.1:17521，
  `connect/listPrinters/print/pair`）直连打印；无需后端参与。

## 7. 差异化能力（M4——2026-11-09 评估裁决：M4-1 已闭环，其余需求驱动、已裁决暂缓）

1. **AI 一句话生成模板**（采 openprint 点子、接本仓 AI 模块）—— **✅ 全链闭环（后端 + 三端，2026-11-07）**：
   `POST /admin/v1/print-templates:generate`（`PrintTemplateService.GenerateTemplate`，
   `print_template_generate.go`）：描述单据要素 → 默认 provider 非流式产出 TemplateData →
   **护栏校验**（`sanitizeGeneratedTemplate`：payload 512KB / 顶层键白名单 / 元素类型白名单
   fail-closed——html 类型不在列 / 元素数 200 / 嵌套深度 8 / `{field}` 占位符格式校验 /
   几何与边距钳制）→ 返回**未入库**，前端确认走既有 Create 保存。复用问数链路四件套：
   AI_TOKENS 月度配额 / provider 解析与客户端构造 / 用量落库。react 端入口：管理页
   「AI 生成」按钮 → 弹窗（描述/纸张/方向/资源提示）→ 产物载入设计器（`ai-generate`
   模式，保存走 Create）。ele/vben 已同批移植（2026-11-07：ele `ai-generate-dialog.vue` +
   设计器 `ai` 模式 / vben `ai-generate-drawer.vue` + 设计器 `ai` 模式，工具栏入口与 react
   同构；ele 工具栏自定义按钮走 ProPage `@toolbar` 透传）。护栏单测 `print_template_generate_test.go`。
2. **脚本渲染前钩子**（`print_template.render`）—— **✅ 已落地（2026-12-08，输出链 v2）**。
   v1 的阻塞点（printData 全在前端、后端只收成品 HTML）由输出链 v2 解开：
   `RenderPrintTemplateRequest` 新增可选 `printData`（行数据 JSON）与 `templateCode`，
   三端 `PrintTemplatePrint` 在服务端 PDF 时随 HTML 一并上送；后端在 `sanitizePrintHTML`
   之后、送 Chromium 之前同步调 `ScriptRuntime.InvokeRenderHook`。
   **定位收敛为旁路观察**：HTML 仍是权威产物，脚本拿到 printData 副本、改写不回写，
   因此既不改变渲染结果，也不给 sanitize 之后开 HTML 注入面（原评估担心的那一格因此不存在了）。
   失败 fail-open（只记 WARN + 失败台账，PDF 照常），printData 非法 JSON/超 1 MiB 只跳过钩子不拒单，
   响应回 `scriptLogId` 供排障。语义与示例见 `docs/script_system.md` §1.1。
   **遗留**：钩子目前只作用于服务端 PDF 通道，浏览器打印（纯前端）不经过后端、不触发钩子。
   若日后要求浏览器打印也跑钩子，需改为「数据+模板上送 → 服务端 bindData/generateHtml」的完整 v3
   （即内核 Go 移植或 headless 预处理），需求驱动再立项。
3. **套餐配额 + 租户开放** —— **已落地（2026-11-09）**：`Module` 枚举新增 `PRINT=12`
   （proto + ent 三 schema + 租户闸门双映射），`ServiceTagToBusinessModule` 登记
   `PrintTemplateService → PRINT`（消除既有租户 403）；`QuotaType` 新增 `TEMPLATE_COUNT=5`，
   `PrintTemplateService.Create` 入口照 USER_LIMIT 资源计数形态接线（fail-open：仅租户上下文
   且套餐已配 TEMPLATE_COUNT 时生效；计数失败 fail-closed；builtin 行 tenant_id=0 不计入租户）。
   租户开放：删 `TenantManagerDeniedApiPrefixes` 的 print-templates 黑名单行，菜单 id 87
   Authority 改双码 `["sys:platform_admin","sys:tenant_manager"]`，ele/vben 路由同步。
   **已部署实例升级序**：重启 → 「接口同步」（回填 business_module=PRINT）→ 「菜单/权限同步」
   → 套餐白名单补 PRINT 行 + 配额行补 TEMPLATE_COUNT。
4. 云打印队列 / 多门店远程打印（openprint 点子，仅存目）。**2026-11-09 评估裁决：暂缓**；
   静默打印自研客户端（§6 的 worm 协议替代）同为独立大工程，暂不启动。

## 8. 分期计划与验收

| 阶段 | 内容 | 验收标准 |
|---|---|---|
| **M0 尖刺**（✅ 2026-10-27 完成，结论见 §8.1） | ① fork 建仓 + 构建链/CI/测试跑通；② 双 Vue 端 canvas 最小接入 demo；③ **react 19 + common 实测**（挂载/property/事件/Shadow DOM 隔离/卸载）；④ 浏览器打印实测（中文/条码二维码/分页）；⑤ 接管成本评估 → 定稿 fork 落点与包名 | 三端各一张样例单据从设计到打印闭环（mock 数据）；react 通道定案（common 或自研画布兜底） |
| **M1 模板域全栈**（后端已落地并运行时 e2e 通过；react 管理页已落地并 IAB 实测） | §4 全部：实体 CRUD、种子模板、权限点、接口同步、菜单 | crud guide 造演示模块，后端链路全绿；三端 typecheck 门禁保持 0 错误 |

**M2 前半双 Vue 端记录（2026-10-27 落地，10-28 冒烟修正 8fb1da51）**：ele/vben 均已落地（09a13862/a0a841f2）——print-canvas Vue3 组件直挂
（initial-template/fields props + getTemplateJson()），比 react 的 CE 通道简单；ele=ProPage+ProModal(size 100%)
+copy 走 operate 透传；vben=useVbenVxeGrid+useVbenDrawer(class w-[96%]，5e65cc70 修正：w-full 经 tw-merge
链后面板定位类丢失、面板滞留关闭位，同时废弃 connectedComponent 双实例改组件自持 expose open)+TableActions 行内 copy（新增 LucideCopy
声明）。暗色同方案（.designer-container 亮色定义压过继承→注入 !important 覆盖块；ele/vben 画布是 light DOM，
document 级 style + html.dark MutationObserver）。三端 typecheck 全绿。**运行时冒烟结论**：ele 全链过（UI 登录→列表→设计器→保存落库）；vben 列表/画布挂载过、保存链被
IAB 环境噪声阻断待人工复点；菜单 MERGE 同步过（存量库走前端树 MERGE，种子 Id87 仅新装播种）。
**画布 API 差异重要**：getTemplateJson() 在 Vue 画布返回对象（react CE 返回字符串），payload 落库前须归一化。

**M2 行打印定式（2026-10-28，react 参考实现 652893dc + 双端移植 a205aabb）**：
- 宿主列表接打印的统一入口：react `usePrintTemplateDialog() → { node, print(resourceKey, row) }`；
  ele/vben 为 `PrintTemplatePrint` 组件 `defineExpose({ print })`，行动作里 `print('system/user', row)`。
- 模板匹配：resourceKey 精确相等且启用优先，回退通用模板（resourceKey 为空的行）；多模板 Select 可切实时重渲染；
  空态引导到打印模板页。渲染数据=行对象本身（设计器字段面板由示例数据派生同构，见 fieldsFromSample）。
- 演示模板 `demo.user.badge`（用户工牌，resourceKey=system/user，A4 文本绑定版式）经 API 创建；
  react IAB 实测：用户行打印 → 预览渲染真实行数据（resourceKey 精确匹配优先生效）。
- 打印动作语义：行内高频动作（TableActions 定式，不入「更多」）；动作 label 用 printTemplate 命名空间的 print 键。
- 定式文档入口：docs/crud_module_guide/README.md「Optional — row printing」节（2026-10-28 增）。

**双 Vue 端行打印移植说明（a205aabb）**：组件/按钮/匹配语义与 react 同构，vue-tsc 0 错误；IAB 交互冒烟
受阻于环境（TanStack devtools 遮罩 + HMR 僵尸抽屉 + vben dev server 长跑后抽屉挂载失效——**参考实现
参数管理抽屉同样失效**）。**保存链人工复点通过（2026-11-08，存量 dev 实例 + gwa 库）**：无需重启 dev server，
admin 登录 → /system/print-templates → 新增 → 设计器抽屉完整挂载（表单+画布+素材台/属性台）→ 填名称/编码 →
内容区保存 →「创建成功」提示与列表刷新出新行（共 4 条）均实测可见；删除链同批通过（Popconfirm 确认 →
行消失、记录数还原），测试数据已清理。：管理页照 config 定式（TableActions/导出/列设置）+ 设计器全屏抽屉
（width:100%）+ 复制内置派生 + 示例数据派生字段面板（fieldsFromSample，M2 行打印复用同函数）；IAB 实测
设计器挂载/保存落库/冗余列同步全过。i18n 教训：命名空间=文件名（printTemplate.json 非 print-template.json）、
嵌套点键会被 keySeparator 吃掉须用扁平键、common.button 需补 save/copy。**暗色**：内核亮色值定义在 shadow 内
.designer-container 上（压过宿主继承），宿主向 shadowRoot 注入 !important 变量块实现暗色（取值对齐暗色六轮
定稿，画纸恒白），与钉死的 1.3.11 类名耦合——**fork 内核应加正式 data-theme 块替代（TODO）**。

**M1 运行时 e2e 记录（2026-10-27，临时端口实例 + gwa 库）**：启动自动建表 ✅；种子 builtin.generic.a4/a5 落库 ✅；
captcha+Redis+AES 登录 → List/Create（中文名往返）/Update（FieldMask）/Get/Delete 全链 ✅；内置禁删 400 ✅；
`POST /admin/v1/apis/sync` 后 Api 表 270→276，print-templates 五路由全部入表（租户闸门放行）✅。
curl 纯 API e2e 三坑：中文 body 必须走 `--data-binary @file`（Windows 控制台 GBK 会改写 argv 编码，protojson 报 invalid UTF-8）；
FieldMask 的 protojson JSON 形态是逗号分隔字符串（`"updateMask":"name"`，对象形态报 unexpected token）；
空 body 的 POST 也要 `Content-Type: application/json`（缺头报 unregister Content-Type）。
菜单行随管理页阶段一起加（种子 DefaultMenus + 三端 meta.order），接口同步已就绪、菜单同步待管理页落地后执行。
| **M2 三端接入 + 浏览器打印** | §5 全部：管理页、绑定面板、行打印、预览抽屉 | 三端各自对同一模板完成"设计→绑定→行打印"闭环；视觉过 design-language；暗/亮两模式实测 |
| **M3 输出链补全** | 服务端 PDF + 批量合并；静默打印对接文档化；部署文档补字体同源约束 | 批量 100 行合并 PDF 成功且权限按当前用户收敛；SSE 网关部署形态不受影响 |
| **M4 差异化** | §7 按序另立任务 | 各自验收另附 |

文档随行：本模块启用时补 `docs/crud_module_guide/` 「给你的模块接打印」一章；本文档同步实施状态。

### 8.1 M0 尖刺结论（2026-10-27 实测，全部通过）

- **环境**：本机 node 20.10 起不动 vite 7，构建/测试/dev 统一切 nvm node 20.20（scoop nvm 根
  `~/scoop/persist/nvm/nodejs`）；上游无 engines 声明，fork 应补 `engines.node >=20.19`。
- **构建与测试**：core（tsup）/ canvas（vite 7 + vue-tsc，产物 353KB/gzip 97KB + 65KB css）/
  common 全部构建通过；测试 core 1147、canvas 688、common 323，**仅 1 例失败且是上游测试脚手架
  的 Windows bug**（`executor-bundle.spec.ts` 子进程 `import()` 传裸 `D:\` 路径未转 file:// URL），
  非产品缺陷——列为 fork 后第一个修复项。
- **react 19 定案：common（Custom Element）通道可行**。react 19.3.1 实测：`registerAll()` 后
  Shadow DOM 完整渲染设计器、9 个中文字段注入 store、`save` 事件携带完整 TemplateData JSON
  回流 React state、卸载后元素数归零、重挂重注入正常（StrictMode 双跑无泄漏）。接入铁律：
  ① `registerAll()` 必须在 mount 之前——未升级元素上的 property 赋值会以自有属性遮蔽升级后的
  类访问器（CE 经典坑）；② 对象入参（fields/template/fonts/uploadImage）走 ref 赋 property，
  字符串开关（is-edit/show-help）才写 JSX 属性，事件 addEventListener + cleanup——该口径与
  react 版本无关。注意：上游自带的 react 宿主 demo 是 react 18，react 19 为本仓 M0 首证。
- **vue3 canvas 实测（上游 demo）**：综合样例模板全过——A4 横向、20 条明细自动分 5 页且跨页
  重复多级表头、表格内图片/条形码/二维码逐行渲染、`{MONEY(SUM(amount))}` 合计、页脚页码表达式、
  三款中文字体同页直显；纸张档位覆盖 A4/A3/标签（80×60 等）/连续纸（57/80/110mm）/针式等分纸；
  拼版打印（标签铺大纸）与套打设计背景在列。
- **源码规模**（fork 接管面）：core 22.4k / canvas 24.3k / common 14.7k / render 1.7k /
  client 3.6k 行，合计约 6.7 万行；运行时依赖极薄（core 仅 jsbarcode + qrcode；canvas 加
  dompurify + lucide-vue-next）。
- **遗留到 M1 开工前**（已兑现，仓内证据为三端 package.json 的公共 npm 引用）：fork 已建仓并发布
  `@go-wind/print-core` / `@go-wind/print-canvas` 1.3.12（vue-element/vben 设计器与三端渲染内核）、
  `@go-wind/print-common` 1.3.8-beta.0（react CE 通道），基线已越过上游 v1.3.11；
  Windows 测试脚手架与 CI 属 fork 仓库事项，本仓不跟踪。


## 9. 风险与对冲

| 风险 | 对冲 |
|---|---|
| 上游停更 / 上游带病版本 | **fork 接管即根除**；依赖精确版本钉死（与工具链钉死铁律同轨）；保留 upstream 同步窗口 |
| react 19 + Custom Element 不达标 | M0 即实测；兜底自研 react 画布（引擎复用 core，只重写编辑器外壳，成本可控且已获维护者授权"多实现代码"） |
| 套打精度诉求（发票/税控类毫米级） | 不承诺；标签/面单以连续纸 + 偏移微调覆盖；确有强诉求时再立专项 |
| 三端打印结果不一致 | 字体与 Chromium 同源写进部署文档；不承诺像素级时明确降级口径 |
| 任意 HTML 元素注入 | dompurify 消毒（fork 依赖审计清单跟踪）；AI 生成结果双重校验后才可保存 |
| 维护面 ×3 | 设计器单一内核；各端只维护管理页外壳（与全仓三端策略同构，无额外负担） |

## 10. 交叉引用

- 定位参照：`docs/adopt-one-frontend.md`（三端并列、采用者取其一——fork 包按端独立可装，core 共享）
- 接入定式：`docs/crud_module_guide/`、`docs/field_change_guide.md`、`docs/list_query_rule.md`
- 视觉与交互：`docs/design-language.md`（管理页外壳）、`docs/form_drawer_close_guard.md`（预览抽屉）
- 安全与租户：`docs/tenant_isolation.md`、`docs/frontend_authority.md`、`docs/plan_billing.md`（M4 配额）
- 扩展点：`docs/script_system.md`（M4 渲染钩子）、`docs/ai_module.md`（M4 AI 生成）
- 基座上游：https://github.com/worm-longliu/worm-vue3-print （MIT，fork 母本）
