# 设计语言规范（Design Language）

> **定位**：react / vue-element / vue-vben 三端共享的视觉语言权威值表。
> **唯一权威**：任何颜色、圆角、尺寸、动效的调整，先改本文档，再同步三端代码；禁止只改代码不改文档。
> **参照实现**：vben 端的主题体系（preferences → CSS 变量 → 组件库 token 派生）是视觉基准与架构参照；react / vue-element 按第 3 章映射表落地。
> **三选一口径**：三端是「三选一」（见 [adopt-one-frontend.md](./adopt-one-frontend.md)）——采用者只在自己选定的那一端设值、跑那一端的门禁；「改本文档 + 同步三端」是**上游维护者**的义务，不是使用者的负担。
> **抽包说明（2026-11-15 起）**：三端机制层已发 npm（`go-wind-ui` 仓）：`@go-wind/admin-react`、`@go-wind/admin-core`、`@go-wind/admin-element`、`@go-wind/admin-vben`。改基座默认 token 需改 `go-wind-ui` 仓并发版，本仓热区仅保留业务/组件层样式覆写（见第 3 章）。

## 目录

- [1. 基本决策与理由](#1-基本决策与理由)
- [2. Token 权威值表](#2-token-权威值表)
  - [2.1 品牌色与语义色](#21-品牌色与语义色三端统一)
  - [2.2 中性色 · 浅色模式](#22-中性色--浅色模式)
  - [2.3 中性色 · 暗色模式](#23-中性色--暗色模式权威--react-六轮定稿)
  - [2.4 圆角](#24-圆角)
  - [2.5 字体](#25-字体)
  - [2.6 布局尺寸](#26-布局尺寸)
  - [2.7 动效](#27-动效)
- [3. 三端落地映射](#3-三端落地映射)
  - [3.1 vue-vben](#31-vue-vben--参照实现视觉基准)
  - [3.2 react（antd 6）](#32-reactantd-6--映射机制与落点)
  - [3.3 vue-element（Element Plus + vxe-table）](#33-vue-elementelement-plus--vxe-table--映射机制与落点)
- [4. 组件级视觉惯例（跨端一致）](#4-组件级视觉惯例跨端一致)
- [5. 治理规则](#5-治理规则)
- [6. 跨端视觉变更工序](#6-跨端视觉变更工序)
- [7. 待决与已知差异](#7-待决与已知差异)
- [8. 变更日志](#8-变更日志)

---

## 1. 基本决策与理由

| 决策 | 取值来源 | 理由 |
|---|---|---|
| 主题模型 | vben | HSL token 三元组 + CSS 变量下发 + 组件库 token 派生，三端 preferences schema 已同构 |
| 主色 / 语义色 | vben 默认值 | `hsl(212 100% 45%)` 深蓝更「企业级」，三端 config 同源 |
| 圆角体系 | vben | `--radius: 0.5rem`（控件 8px），卡片/浮层 12px，认证大面板 24px |
| 暗色中性色 | react 六轮定稿（2026-08-24） | 近黑蓝 `#0B0F19` 系，三端均已落地（vben 原「浅炭暗色」降为沿革，见 §2.3 末） |
| 布局尺寸 | vben（三端已同步） | 侧栏 224 / 折叠 48 / 顶栏 50 / 页签 38 |

**谁向谁对齐**：vben 提供视觉语言与主题系统；react / vue-element 提供工程实现。不移植 vben 的代码，只移植它的「语言」。

---

## 2. Token 权威值表

约定：HSL 写法为 `hsl(H S% L%)`。vben / vue-element 的 CSS 变量存 `H S% L%` 三元组（不带 `hsl()` 包裹，使用时 `hsl(var(--primary))`）；react 端 antd token 直接填色值字符串。≈HEX 仅供快速核对，以 HSL 为准。

### 2.1 品牌色与语义色（三端统一）

| Token | HSL（权威） | ≈HEX | 用途 |
|---|---|---|---|
| `--primary` | `hsl(212 100% 45%)` | `#006BE6` | 主色；react 端 `colorInfo` 同值 |
| `--success` | `hsl(144 57% 58%)` | `#57D188` | 成功 |
| `--warning` | `hsl(42 84% 61%)` | `#EFBD48` | 警告 |
| `--destructive` | `hsl(348 100% 61%)` | `#FF3860` | 危险/错误（antd `colorError`、EP `danger`/`error`） |
| `--primary-foreground` | `hsl(0 0% 98%)` | `#FAFAFA` | 主色上的文字 |

#### 语义色实底上的前景

- **`--primary`**：用 `--primary-foreground`（白字 4.95:1）。
- **`--success` / `--warning` 实底**：基准色配近白仅 1.87:1 / 1.74:1，**必须使用暗色 L0 `#0B0F19`（`--gowind-solid-ink`，亮/暗两态同值，在 `#57D188` 上 9.98:1）**。ele 的 soft 变体（`#57D188` on `#1B2720`，8.02:1）已合规。
- **`--destructive` 实底按钮与徽标数字（2026-10-15 定稿）**：亮/暗两态一律恢复各 UI 库原生白字（3.51:1 的数值取舍让位观感，暗墨坐在红色实底上过于刺眼）。`--gowind-solid-ink` 仅保留给开关轨道等非按钮小字（以及 ele 认证页浅底验证码占位文案）。

#### 语义色文字档（OKLCH 混色，2026-12-08 修订）

Tag 文字态、link/text/plain 按钮、页签激活态、查询区折叠按钮、链接**禁止直接使用基准色，也禁止在 sRGB 中混黑墨 `#0B0F19`**（会把饱和度揉塌，warning 发泥褐、success 发枯绿）。统一使用 **OKLCH 空间同色相高纯度深锚点混色**（换主题预设时自动跟随）：

变量名三端统一：`--gowind-{primary,success,warning,danger}-text` + `--gowind-solid-ink`。

| 档位 | 浅色（OKLCH 高纯度文字档） | 暗色（OKLCH 向 `#FFFFFF` 提亮） |
|---|---|---|
| `primary` | `color-mix(in oklch, <primary> 92%, #002b66)` → `≈ #0062D6`（白 5.65 / 画布 5.36 / 淡底 4.91） | `color-mix(in oklch, <primary> 76%, #ffffff)` → `≈ #529BFF`（L1 6.34） |
| `success` | `color-mix(in oklch, <success> 30%, #046c4e)` → `≈ #057A55`（白 5.36 / 淡底 5.18） | `color-mix(in oklch, <success> 92%, #ffffff)` → `≈ #64D891`（L1 9.9+） |
| `warning` | `color-mix(in oklch, <warning> 20%, #a84900)` → `≈ #B45309`（白 5.02 / 淡底 4.83） | `color-mix(in oklch, <warning> 92%, #ffffff)` → `≈ #F2C357`（L1 10.6+） |
| `destructive` | `color-mix(in oklch, <destructive> 45%, #b80d34)` → `≈ #CE1B41`（白 5.44 / 淡底 4.93） | `color-mix(in oklch, <destructive> 88%, #ffffff)` → `≈ #FF5476`（L1 5.7+） |

> **踩坑结论（改样式前必读）**
> 1. **浅色的「深墨前景」规则不能整条搬进暗色**：antd/EP 在暗色下会派生自己的语义色（暗色 error `#DC3355`、选中菜单实底 `#035EC7`），深墨反而比白字对比度低。此类规则必须限定 `html[data-theme='light']` / `html:not(.dark)`。
> 2. **三端覆盖层需带 `!important`**：react 的 antd v6 cssinjs 后注入且权重高（Tag 达 `0-4-0`）；vue-element 的 unplugin-element-plus 追加在全局 SCSS 之后；vue-vben 的 antdv v4 虽为 `hashPriority:'low'`，但 dev/prod 注入顺序不同。按权重推不如先实测生效值。
> 3. **暗色实心主按钮保持派生档 `#035EC7`（2026-10-17 结案）**：不钉回品牌 `#006BE6`。实底吃派生深档（白字 6.12:1）、文字另走反解提亮档。若日后需要品牌色原样出现，正确做法是抬暗色 `colorPrimary` 输入明度（45%→50%）。

**色阶派生规则**：由基准色程序化生成 `-50` ～ `-900` 阶梯（vben / vue-element 用 `generatorColorVariables`；react 由 antd `defaultAlgorithm`/`darkAlgorithm` 自动派生）。hover 取亮一阶、active 取暗一阶，禁止手工挑色。

---

### 2.2 中性色 · 浅色模式

| Token | 值 | ≈HEX | 说明 |
|---|---|---|---|
| `canvas`（页面画布） | `hsl(216 45.5% 97.8%)` | **`#F7F9FC`** | 清透微蓝瓷白大底（2026-12-08 由 `#F1F3F6` 提亮） |
| `surface`（卡片/容器） | `#FFFFFF` | — | 卡片、表格容器、顶栏、侧栏 |
| 边框（轻描边） | `hsl(217 32% 92.4%)` | **`#E5EAF2`** | 清透冷灰蓝轻描边（2026-12-08 由 `#E4E4E7` 升级） |
| 文字-主 | `#1F2937` | — | 标题、重点（gray-800） |
| 文字-常规 | `#374151` | — | 正文（gray-700） |
| 文字-次要 | `#676E7C`（`hsl(220 9.25% 44.51%)`） | — | 辅助说明、描述表标签（在白底/表头/画布上均 ≥ 4.5） |
| 文字-占位 | `#9CA3AF` | — | 仅浅色表单控件 placeholder（gray-400），暗色见 §2.3（`#6E7681`） |

#### 关键约束

- **灰阶纪律**：辅助说明、版权、状态副文案一律取 `--gowind-secondary-text`，禁止在组件里写 Tailwind 灰阶（如 `slate-400`、`zinc-500`）。坐在浅底盒子里的提示文字（如验证码占位）取 `--gowind-solid-ink`。
- **占位符豁免边界**：`#9CA3AF` 仅在表单控件空态占位节点豁免 4.5 判定；`.avatar-placeholder`、vxe「暂无数据」等属内容文字，不豁免。react 浅色侧刻意不覆写 `colorTextPlaceholder`（保留 antd 更浅的 `rgba(0,0,0,.25)` 以保证与已输入值的分离度）。
- **暗色认证页例外（2026-10-18）**：登录/MFA 表单字段若无 `Form.Item label`，占位符承担字段名功能，暗色作用域下上抬至次要档 `#8B949E`（L1 上 5.77:1）并补 `aria-label`；浅色不在此例外内。ele / vben 暗色认证页同类问题待移植。
- **vue-element 的 EP 图标坑**：EP 出厂 CSS 无 `@layer`，`.el-icon { color: var(--color) }` 会压过 Tailwind v4 的 `@layer utilities`，`text-*` 工具类在 EP 组件根上不生效，改色须走 `--color` 钩子。
- **浅色投影**：
  - 卡片静止：`0 1px 2px rgba(0,0,0,.05)`
  - 卡片悬浮：`0 4px 12px rgba(0,0,0,.08)`——**仅作用于可交互卡片（`.ant-card-hoverable` 或显式可点击卡）**；图表卡、横幅、只读面板、搜索/列表宿主卡在 hover 时保持静止档（2026-12-08 修订）。
  - 同一层级并列容器（如搜索卡与列表卡）必须同档投影，载体落在宿主卡片层而非内部 `.ant-table`。
- **导航外壳分割线（2026-12-08 补订）**：侧栏右线、顶栏底线、页签栏底线、侧栏控制栏顶线一律取 `border-secondary` 轻描边档（浅 `#E5EAF2` / 暗 `rgba(255,255,255,.08)`），不得用控件级 `border`。

> **暗色卡片投影的端间差异（有意保留）**：react 暗色靠 L1 面 + 8% 白描边分离，投影为 `none`；vue-element 沿用 `.el-card` 既有的黑 α 轻投影（`0 1px 2px rgba(0,0,0,.36)`）+ 8% 白描边（自建变量 `--gowind-card-shadow` / `--gowind-card-border`），与浮层仍使用的 `--el-box-shadow-light`（12px 全向晕）脱钩。

---

### 2.3 中性色 · 暗色模式（权威 = react 六轮定稿）

分层模型（明度必须随层级递增，「越向前越亮」）：

| 层级 | Token 语义 | 值 | 用途 |
|---|---|---|---|
| L0 大底 | `bgLayout` | `#0B0F19` | 页面画布、Layout 大背景（最暗） |
| L1 表面 | `bgSurface` | `#111827` | 卡片、抽屉、表格容器、侧栏、顶栏 |
| 输入控件（微浮起） | `bgInput` | `#161F30` | 输入框/下拉框/日期/数字框（含弹窗内）；配冷蓝灰实色边 `#263349`、hover `#3B4C66`（2026-12-26 晚定稿） |
| 浮层 | `bgElevated` | `#161F30` | 下拉、弹窗、Popover（2026-12-29 由偏炭灰 `#1C2128` 调为冷海蓝微浮起，与顶栏 `#111827` 保持同色系） |
| 浮层域内件（弹窗内） | `bgElevated` | `#161F30` | 弹窗内默认按钮/内嵌表格与弹窗面同层，仅靠边框区分 |
| 表头 | — | `#1F2937` | 表格表头独立次级色（react 通过 `colorBgContainer`/`colorFillAlter` 派生，非直接 token） |

配套规则（定稿结论，勿改）：

- **边框**：通用 `rgba(148,163,184,.28)`；分隔线 `rgba(255,255,255,.08)`（5% 时卡片与大底糊成一片）；输入控件边 `#263349` / hover `#3B4C66`。
- **输入控件微浮起（2026-12-26 晚定稿，三端同步）**：底 `#161F30`、边 `#263349`、hover `#3B4C66`、focus 主色边 + `0 0 0 3px rgba(0,107,230,.12)` 柔光；校验错误必须保留语义红边，不得被常态边色 `!important` 压掉。取代早先「`#0B0F19` 凹槽」（发黑挖洞）和「`#111827` + 10% 白边」（发雾发灰）。
- **文字**：主 `#F8FAFC`；次 `#8B949E`（L1 上 5.77 / 浮层 `#1C2128` 上 5.26）；三级 `#6E7681`（L1 上 3.86，仅 12px 以上非关键注记）；placeholder `#6E7681`（2026-10-16 由 `#9CA3AF` 下调，保证与已输入值的分离度）；表单标签 `#DCE3ED`。
- **填充/hover**：浮层列表项 hover `rgba(255,255,255,.08)`；fill 四阶 `rgba(255,255,255,.14 / .09 / .05 / .03)`。
- **投影必须用黑**：`0 6px 16px rgba(0,0,0,.45), 0 3px 6px rgba(0,0,0,.3)`（暗底白投影不可见）。
- **遮罩**：Drawer `rgba(0,0,0,.6)`，通用 `rgba(0,0,0,.45)`。
- **主色 α 衍生**（随 §2.1 主色联动）：行 hover `rgba(0,107,230,.08)`（表格行实际用不透明合成色，见 §4）、选中 `rgba(0,107,230,.15)`、focus 柔光 `0 0 0 3px rgba(0,107,230,.12)`。

> **沿革（未采纳）**：vben 原「浅炭暗色」（大底 `#14161A` / 表面 `#1C1E23` / 文字 `#F2F2F2`）已放弃，三端统一落在近黑蓝 `#0B0F19` 系。

---

### 2.4 圆角

| 层级 | 值 | 说明 |
|---|---|---|
| 控件（按钮/输入/选择） | **8px** | vben 基准 `--radius: 0.5rem` |
| 卡片/抽屉/弹窗 | **12px** | antd `borderRadiusLG`；Tailwind `rounded-xl`。ele 的 `ProSearch`/`ProPage`/`TableSkeleton` 已对齐 12px |
| 登录/注册等认证面板 | **24px** | vben 基准 `rounded-3xl` |
| 胶囊 | `999px` | Tag、开关类 |

> 内层表格面四角为**直角 0px**（2026-10-21 用户裁决：以 ele vxe 实际渲染为基准），外层宿主卡片保持 12px。

---

### 2.5 字体

字体栈按端实测记录（未强行统一）：

| 端 | 落点 | 实测值 |
|---|---|---|
| react | `frontend/admin/react/src/styles/global.css:18-20` | `-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', 'Noto Sans', sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Segoe UI Symbol', 'Noto Color Emoji'`（2026-12-08 补齐系统 CJK 字体栈） |
| vue-element | `frontend/admin/vue-element/src/styles/index.scss:43-44` | `'Noto Sans SC', 'Noto Sans JP', 'Noto Sans KR', sans-serif`（自托管 CJK 优先） |
| vue-vben | `@go-wind/admin-vben`（原 `framework/base/design/design-tokens/default.css`） | `-apple-system, blinkmacsystemfont, 'Segoe UI', roboto, 'Helvetica Neue', arial, 'Noto Sans', sans-serif, 'Apple Color Emoji', 'Segoe UI Emoji', 'Segoe UI Symbol', 'Noto Color Emoji'` |

- **字号**：控件 14px / 表格 13px / 卡片标题 16px / 页面标题 18px；rem 基准 16px。
- **字重**：正文 400、标题与强调 600（vue-element 浅色 `--el-font-weight-primary: 400`，暗色 `_dark-mode.scss:18` 刻意提粗为 500 防深底发虚）。
- 表格数字列建议 `font-variant-numeric: tabular-nums`。

---

### 2.6 布局尺寸

| 项 | 值 | 三端落点（现值 = 规范值） |
|---|---|---|
| 侧栏宽度 | **224px** | react `SiderMenu/index.tsx:115` 兜底；ele 偏好包默认 + `LeftLayout.vue`；vben 偏好包默认 |
| 侧栏折叠 | **48px** | react `SiderMenu/index.tsx:115`；ele `LeftLayout.vue:57` / `MixLayout.vue:123`；vben 基座包 `collapseWidth: 48` |
| 顶栏高度 | **50px** | react `MainLayout/index.tsx:332`；ele `src/styles/_variables.scss:16`；vben 基座包默认 50 |
| 侧栏 Logo 区高度 | **50px** | react `SiderMenu/index.tsx:185`（与顶栏等高对齐并补底线）；ele 已同步 50px |
| 顶栏图标按钮 | **32×32px / 圆角 8px** | react `HeaderContent.tsx`（与搜索胶囊、租户切换器基线齐平）；ele 已对齐 |
| 侧栏折叠控制栏 / 悬浮态 | **48px 单钮不裁切 + 悬浮右侧投影** | react `SiderMenu/ControlPanel.tsx` 与 `SiderMenu/index.tsx`；ele `SidebarControlPanel` |
| 页签栏高度 | **38px** | 三端偏好包默认 38（chrome 形态） |
| 内容边距 | **16px** | 各端页面容器施加；ele `_layouts.scss:9-10` `.app-container` |
| 表格 → 分页器 | **16px** | react `pro-components-dark.css` `.ant-pro-table .ant-pagination { margin: 16px 0 0 }`；ele `ProPagination/index.vue`（暗色副本 `_dark-mode.scss:816` 须同步，且 `ProTable` JS 只减 `offsetHeight`）；vben `framework/effects/plugins/vxe-table/style.css` `.vxe-grid--pager-wrapper { padding-top: 16px }` |
| 搜索卡内缩 | **20px 四边（单一来源）** | react `pro-components-dark.css` 将 `.ant-pro-query-filter.ant-pro-query-filter`（须双类提权）padding 归零；ele `ProSearch/index.vue` 与 `ProPage/index.vue` 均 `20px`；vben 无独立搜索卡（`#form` 与表格同卡，仅对齐内容竖线） |
| 搜索卡 → 列表卡间距 | **16px** | react `pro-components-dark.css` `margin-bottom: 16px`；ele `ProPage/index.vue:590` `gap: 16px`；vben 卡内表单块 `pb-4`（16px） |

> **关键结论**
> - `sidebar.collapsedShowTitle` 在 react/ele **不实现**，48px 折叠宽度不改（2026-10-17 结案）。
> - 分页器下方不单独写 16px 间距，统一由宿主卡片自身内缩承担（react/ele 20px、vben 紧凑卡 8px）。
> - react 开启 `cssVar` 后，antd 默认 `:where(.hash).ant-table-wrapper .ant-table-pagination` 失效，分页间距必须手动写。
> - ele `src/styles/_variables.scss:14-15` 的 `$sidebar-width: 210px` / `$sidebar-width-collapsed: 54px` 仅服务图标对齐，**不是**侧栏实际宽度。

---

### 2.7 动效

| 项 | 规范 |
|---|---|
| 页面切换过渡 | `fade-slide`，进入 200–300ms / 离开 ≤200ms，`ease-in-out` |
| 路由进度条 | 顶部细进度条（react 使用 nprogress） |
| 内容区 loading | 骨架屏优先于 spinner（出场阈值 **250ms**） |
| 侧栏折叠/浮层进出 | 150–250ms |
| 无障碍 | 全局动效开关（`preferences.transition.enable`）必须生效；尊重 `prefers-reduced-motion` |

- **react 路由入场**：`MainLayout/index.tsx` 用带 key 的 `.page-transition` 包裹 `<Outlet/>`，按 `preferences.transition.name` 挂 `.transition-{fade,fade-down,fade-slide,fade-up}`（`styles/global.css`：进入 240ms `ease-in-out`、位移 8px、`animation-fill-mode: backwards`——避免 `both` 永久保留 `transform` 破坏页内 `position: fixed`）。
- **react 侧栏折叠单时钟（2026-10-16 定稿）**：容器 `width`、Logo 区 `padding`、站名 `opacity`、菜单项 `padding`、标签 `opacity`/`margin`、图标 `font-size`/`margin`、箭头 `transform` 统一 **240ms `cubic-bezier(.4,0,.2,1)`**；关闭 `.ant-menu` UL 自身 `width` 过渡；hover 反馈保留 antd 200ms。`transition.enable=false` 时由 SiderMenu 自挂 `.sider-motion-off` 关闭动画。

---

## 3. 三端落地映射

### 3.1 vue-vben —— 参照实现（视觉基准）

机制：基座包 `@go-wind/admin-vben` 的 `preferences` → `update-css-variables.ts` 写 `--primary` 等 HSL 三元组 + `html.dark`/`data-theme` → `useAntdDesignTokens()` 派生组件库 token。

- **本仓应用层覆写**：
  - `frontend/admin/vue-vben/src/preferences.ts`：业务 override（`app.name` / `app.accessMode` / `app.defaultAvatar`）。
  - `frontend/admin/vue-vben/src/app.vue`：2026-12-08 去灰提亮全局覆写（浅色 `--background-deep` / `--border`、OKLCH `--gowind-*-text`、预设色 Tag、Chrome 页签微光、表头 `#F4F7FB` / `#1F2937`）、2026-12-26 暗色输入框 `#161F30` / `#263349` / `#3B4C66`、弹窗域同层规则。
  - `frontend/admin/vue-vben/framework/effects/plugins/vxe-table/`：表格样式（`style.css`）、骨架屏与三态加载（`table-skeleton.vue`、`use-vxe-grid.vue`）。
- **已抽包至 `@go-wind/admin-vben`**：原 `framework/base/design/design-tokens/{default,dark}.css`、`framework/core/preferences/`、`framework/styles/antd/index.css`、`framework/ui-kit/` 已不在本仓，改默认基座 token 须改 `go-wind-ui` 仓并发版。

### 3.2 react（antd 6）—— 映射机制与落点

机制：基座包 `@go-wind/admin-react` 的 preferences store → `useThemeConfig` 组装 `ConfigProvider` token（`defaultAlgorithm`/`darkAlgorithm` + light/dark tokens）；本仓 CSS 一律引用 antd `--ant-*` 变量，禁止裸色值。

| 本规范 | 落点（本仓热区 / 基座包） | 现值（= 规范值） |
|---|---|---|
| 主色 / 语义色 / 圆角 / 亮暗 token | `@go-wind/admin-react`（原 `src/core/preferences/config/{default,lightTheme,darkTheme}.ts` 已抽包） | `hsl(212 100% 45%)`、`radius: 8`、`borderRadiusLG: 12`、亮 `#F7F9FC`/`#E5EAF2`、暗 `#0B0F19`/`#111827`/`#1C2128` |
| 顶栏 50 | `src/layouts/MainLayout/index.tsx:332` | `height: 50` |
| 折叠 48 / 展开 224 / Logo 50 | `src/layouts/MainLayout/components/SiderMenu/index.tsx:115,185` | `48` / `224` / `50` |
| 语义色文字档 + 主/常规/次要文字 | `src/styles/semantic-text.css` | OKLCH `color-mix(...)`，带 `!important`；深墨仅限 `html[data-theme='light']` |
| 表格/搜索卡/弹窗/暗色微浮起输入框 | `src/styles/pro-components-dark.css` | 输入框 `#161F30` / `#263349` / `#3B4C66`；分页上间距 16px；表格直角四边闭合 |
| 全局卡片投影 / 字体 / 路由入场 | `src/styles/global.css` | 静止 `0 1px 2px`、悬浮仅 `.ant-card-hoverable`；CJK 字体栈；240ms `backwards` 入场 |
| 页签激活态文字 | `src/layouts/MainLayout/components/TabsBar/tabsbar.css` | 浅色走 `--gowind-primary-text` + 微主色底；暗色 18% 主色混 `#161F30` |

> **说明**：react 不直接覆写表头色（`colorHeaderBg` 非合法 antd Token），表头观感通过容器/CSS 规则实现。

### 3.3 vue-element（Element Plus + vxe-table）—— 映射机制与落点

机制：基座包 `@go-wind/admin-element` 的 preferences → `update-css-variables.ts` 运行时注入 `--el-color-primary(-light-N/-dark-2)` + `--radius`；本仓 SCSS 覆盖层负责强制生效。

> [!WARNING]
> **EP 预编译 CSS 坑**：本端引入预编译 `element-plus/dist/index.css`，`_element-plus.scss` 顶部的 `@forward ... with (...)` Sass map **不参与任何编译、到不了运行时**。只有显式写进 `:root` / `html:not(.dark)` / `html.dark` 的自定义属性才生效（且覆盖 EP 原生变量须带 `!important`）。

| 本规范 | 落点文件 | 现值 / 状态 |
|---|---|---|
| 主色 / 语义色 / 圆角默认值 | `@go-wind/admin-element`（原 `src/core/preferences/` 已抽包）+ `_element-plus.scss:13` | `hsl(212 100% 45%)` / `#006BE6` / `radius: 0.5`（8px） |
| 暗色分层 + 微浮起输入框 | `src/styles/_dark-mode.scss:33-56,74` | 大底 `#0B0F19`、表面 `#111827`、输入 `#161F30` / `#263349` / `#3B4C66`、表头 `#1F2937`、浮层 `#161F30` |
| 浅色 canvas + 表格线 | `src/styles/vendors/_element-plus.scss:568,576`（`html:not(.dark)`） | `#F7F9FC` / `--el-table-border-color: #E5EAF2`（均带 `!important`） |
| 语义色文字档 + 卡片静止档 | `src/styles/vendors/_element-plus.scss:515-590` | OKLCH `--gowind-*-text`、`--gowind-card-shadow`、`--gowind-card-border: #E5EAF2` |
| 字重 | `src/styles/index.scss:46` | 浅色 `--el-font-weight-primary: 400`；暗色 `_dark-mode.scss:18` 为 `500` |
| 顶栏 / 折叠 / 边距 | `_variables.scss:16` / `LeftLayout.vue:57` / `MixLayout.vue:123` / `_layouts.scss:9-10` | 50 / 48 / 16 |
| 搜索卡内缩 / 卡间距 / 表格→分页 | `ProSearch/index.vue`（20）/ `ProPage/index.vue:590,602`（`gap: 16px`、`padding: 20px`）/ `ProPagination/index.vue`（暗色副本 `_dark-mode.scss:816`） | 与 §2.6 完全一致 |
| 卡片圆角 12px | `ProSearch/index.vue`、`ProPage/index.vue`、`TableSkeleton.vue` | 12px（抽屉/弹窗内输入控件保持 8px，见 `_dark-mode.scss:358,392`） |
| vxe 暗色 | `src/styles/vendors/_vxe-table.scss:180+` | 表头 `#1F2937`、表体 `#111827`、斑马纹 `rgba(255,255,255,.03)` |
| vxe 浅色 | `src/styles/vendors/_vxe-table.scss:122-128` | 表头 `#F8FAFC` / 字 `#64748B` / 斑马纹 `#FFFFFF` / 边 `#F1F5F9`（2026-12-29 确认为本端现行标准） |

---

## 4. 组件级视觉惯例（跨端一致）

- **页面容器**：canvas 大底 → 搜索卡（surface）→ 工具栏 → 表格卡（surface + 静止投影）。骨架卡 `TableSkeleton` 必须与真卡保持同圆角、同内缩。
- **表格**：
  - 表头独立色：浅色 react/vben `#F4F7FB`、vue-element `_vxe-table.scss` 现行 `#F8FAFC`（文字 `#64748B`，以代码为准）；暗色 `#1F2937`。
  - 行 hover：不透明主色微光合成（浅 `color-mix(in srgb, primary 6%, #ffffff)`、暗 `color-mix(in srgb, primary 11%, #111827)`），防 sticky 固定列透字。
  - 斑马纹：浅色 react/vben `#FAFCFF`、vue-element 现行 `#FFFFFF`（无生硬斑马纹）；暗色 `rgba(255,255,255,.03)`；占位行不吃条纹。
  - 浅色边框：react/vben `#E5EAF2`；vue-element vxe 现行 `#F1F5F9`。
  - 表格面四角直角 `0px`，外层宿主卡片保持 `12px`。
- **表格工具栏右侧图标钮**：无边框裸图标，主文本色（`colorText` / `--el-text-color-primary`），每枚带 Tooltip。EP 图标留白大，ele 端取 `18px` 补偿等效墨迹。
- **列表操作列（2026-10-21 定稿，三端已组件化）**：
  - 行内一律「图标 + 文本」的 link 弱化形态（禁止纯图标或纯文本）。
  - ≤3 全部行内；>3 行内留前 3，其余进「更多」下拉（触发器仅图标 + Tooltip/title）。
  - 下拉内确认类操作改弹窗确认（`modal.confirm`），行内保留 `Popconfirm`。
  - 统一由共享组件驱动：react `TableActions`、vben `TableActions.vue`、ele `ToolCell`（`cellRendererRegistry.ts`）。
  - vben 行内标签使用 `common.edit`/`common.delete`、`ui.button.detail`/`download`/`more`（禁用带 `{moduleName}` 的抽屉标题键）。
- **列表加载态（2026-09-29 定稿，三端已落地）**：
  - 首屏无数据 = 表格形状骨架屏；已有数据刷新/翻页 = Spin；失败 = 错误态 + 重试（刷新失败保留旧数据）。
  - 出场阈值统一 **250ms**。
  - 列表页 `request` / `query` **禁止自行 catch 吞错**，错误抛给表格宿主组件统一 `console.error` + 内联显示原因。
  - `preferences.transition.loading` 控制首屏骨架开关。
  - 骨架行数：react 复用 `columns` + 两向 `scroll` 限高裁切；ele 固定 8 行；vben 按容器实测高度折算（`min(pageSize, 8)` 为上限）。
- **表单/抽屉**：暗色输入控件统一取**微浮起冷灰蓝底 `#161F30` + 冷蓝灰实色边 `#263349`（hover `#3B4C66`）**（2026-12-26 晚修订，取代旧凹槽 `#0B0F19`）；focus 主色边框 + 3px 12% 柔光；抽屉遮罩 `rgba(0,0,0,.6)`，宽度基准 480px。
- **弹窗域同层与内嵌表格（2026-11-08 定稿）**：
  - 弹窗面取浮层 `#1C2128`，域内默认按钮（hover `#262C36`）与内嵌表格随弹窗面同层，仅靠边框区分；输入控件统一取 `#161F30`。
  - 弹窗内嵌表格用 `ListTable`（关闭 search/options/toolBar/pagination，不套列表卡壳）。
- **面包屑窄屏硬闸（2026-11-17 三端统一）**：视口 `< 1024px` 时顶栏整体隐藏面包屑；`≥ 1024px` 保留容量判据（放不下则整组隐藏）。
- **分栏管理页窄容器堆叠（2026-11-17 三端统一）**：判据为**右栏分配宽 `< 720px`**（不取视口断点），三端组件内统一镜像常量 `RIGHT_PANE_MIN_WIDTH = 720`（react `SplitPane`、vben `SplitPane.vue`、ele `ProSplitter`）。
- **按钮质感（2026-09-29 定稿）**：主按钮用 UI 库原生扁平实色 + 原生底投影，禁止顶部高光渐变、品牌色发光投影及暗色 `filter: brightness()` hover。
- **禁用态去实底（2026-09-29 定稿）**：语义色实底按钮 `disabled` 时必须换中性档（浅 `rgba(11,15,25,.05)` 底 / `.25` 字；暗 `rgba(248,250,252,.05)` 底 / `.25` 字）。`is-loading` ≠ `is-disabled`。
- **实底主色标位置不标次级动作**：实底主色留给导航选中、分页选中与页面级主行动；列表面板里的「新建 X」等次级动作一律中性描边。
- **认证页（登录/注册）**：桌面端左右 `56:44`（右侧 `min-width: 480px`，`<1024px` 隐藏品牌区）；右侧大底取画布色（浅 `#F7F9FC` / 暗 `#0B0F19`）托起 24px 实底表面卡（禁同色套同色）；左侧品牌区浅色用清透冰蓝渐变（`#F0F6FF → 主色 12% → #E6F0FD`），禁叠加黑色底部暗角遮罩。
- **页签栏**：chrome 形态、38px、**贴底对齐（`align-items: flex-end`）**。选中页签浅色 = 主色 12% 清透底 + `--gowind-primary-text`（hover 6%）；暗色 = 主色 18% 混 `#161F30` + 微主色描边 + `#F8FAFC` 文字。禁用发光阴影、底部指示线、字重加粗。
- **默认头像**：三端统一 `default-avatar.png`（橘猫插画）；用户列表/详情保留「姓名首字 + 底色」。
- **侧边栏菜单交互态**：hover 中性灰遮罩（8px 圆角）；选中主色实底 + 白字 + 8px 圆角药丸（禁左侧竖条/淡色底/加粗）；展开子菜单**不铺底色**（react 已将 `darkSubMenuItemBg`/`subMenuItemBg` 设为 `transparent`，`darkPopupBg` 设为 `#1C2128`）。
- **图表与仪表盘卡片（2026-12-08 补订）**：数据色板首色与状态语义色读组件库 token；KPI/AI 洞察/图表卡保持同一卡片静止表面档；首屏骨架屏两态均保留流光动效。
- **空态**：文字性空态，不引入插画资源。
- **错误/兜底页（401/403/404/500/offline/coming-soon）**：SVG 插画填色一律走 `--fb-*` 变量（含暖色件 `--fb-coral/flame/flame-core/star`，两态同值）；`<text>` 节点取 `--fb-ink` 或 `--gowind-*-text`，不得取物件色。
- **全局搜索面板（2026-10-02 定稿）**：居中模态 600px，结果区限高 ~450px，底部键位提示条；键盘/悬停选中用主色实底 + 白字；有关键词时本地菜单命中在前、语义搜索独立小节在后；菜单标题在建索引时翻译，匹配口径为 `contains`。

---

## 5. 治理规则

1. **本文档先行**：视觉值变更 = 改本文档 + 三端同步 + 暗浅两态验证，一个 PR 完成。
2. **禁止硬编码**：组件内不得出现裸色值/裸圆角；一律走 token。
3. **新增语义色**：先入 §2.1 表，再三端同补，含色阶派生。
4. **preferences 是用户可调入口**：本表定义默认值与基线，三端内置主题预设列表保持同名单。
5. **暗色规则沉淀**：结构属性通用，颜色按主题分支；antd v6 覆盖前先实测 DOM（部分 v5 类名/cssVar 名已变）。
6. **验证门禁**：视觉迁移 PR 必须跑三端 typecheck（react `npm run typecheck` / ele `npx vue-tsc --noEmit` / vben `pnpm run typecheck`）。

---

## 6. 跨端视觉变更工序

1. **react 先行**（行为基准端）：验证通过后再向另两端移植。
2. **vue-element 跟进**：注意预编译 CSS 坑与暗色副本（`_dark-mode.scss`）同步。
3. **vue-vben 收尾**：优先落在本仓 `src/app.vue` 或 `framework/effects/` 热区；涉及默认基座 token 时提 PR 到 `go-wind-ui` 仓发版。

---

## 7. 待决与已知差异

| 项 | 涉及端 | 说明 |
|---|---|---|
| 暗色弹窗面层级与圆角口径 | vue-element / vue-vben | ele `el-dialog` 归入 L1 `#111827`、圆角 8（`ElMessageBox` 12）；vben 内 antdv Modal 为 L3 `#1C2128`、VbenModal 为 L1 `#111827` |
| 暗色认证页无 label 占位符提亮 | vue-element / vue-vben | react 已上抬至 `#8B949E` 并补 `aria-label`，另两端待移植 |
| 偏好面板 `collapsedShowTitle` 死开关 | react / vue-element | 48px 下不生效，是否隐藏/置灰待批 |
| 抽屉域内嵌表统一 `ListTable` | react | BI 版本历史 / AI 知识库 / 字典项三处原生 `<Table>` 待另议 |
| 暗色卡片投影是否统一为 `none` | vue-element | 现沿用 `.el-card` 黑 α 轻投影（`0 1px 2px rgba(0,0,0,.36)`） |
| 遗留无引用死文件清理 | react / vue-element | react `UserLayout/components/{Background.tsx,background.less}`、ele `src/assets/images/{401,404}.svg` |
| 暗色 `--el-text-color-placeholder` | vue-element | 已落 `#6E7681`，但 `--dark-text-placeholder` 被时间戳/辅助说明共用，后续调整需拆开 |

---

## 8. 变更日志

| 日期 | 摘要 |
|---|---|
| 2026-12-29 | **暗色下拉浮层去炭灰**：三端浮层底色由偏炭灰 `#1C2128` 对齐冷海蓝微浮起 `#161F30`（`vue-vben` `src/app.vue` 覆写 `--popover`、`vue-element` `_dark-mode.scss` 改 `--el-bg-color-overlay`、`react` `pro-components-dark.css` 覆写下拉菜单/选择器/日期面板）。 |
| 2026-12-29 | 文档格式重构瘦身 + 同步更新：清理抽包前失效文件路径、修正 §4 暗色输入控件旧值（`#0B0F19` → `#161F30`）、修正 §2.6 `ele` `ProPage` `gap` 已为 `16px`、补齐行号与 §7 已知差异表，压缩历史调试流水账；确认 `vue-element` 浅色表格（表头 `#F8FAFC` / 字 `#64748B` / 斑马纹 `#FFFFFF` / 边 `#F1F5F9`）以代码为准并移出待决。 |
| 2026-12-26 | **暗色输入控件微浮起定稿**：三端暗色输入框统一由 L0 凹槽 `#0B0F19` / `#1E293B` 调整为微浮起冷灰蓝 `#161F30` / `#263349`（hover `#3B4C66`）。 |
| 2026-12-08 | **全站配色「去灰提亮」专项 + 布局对齐**：浅色画布 `#F1F3F6`→`#F7F9FC`、轻描边 `#E4E4E7`→`#E5EAF2`、表头 `#F4F7FB`、斑马纹 `#FAFCFF`；语义文字档改 OKLCH 高纯度混色；表格行 hover 改不透明主色微光；导航外壳分割线降档至 `border-secondary`；Logo 区对齐 50px；顶栏图标钮统一 32×32px；卡片 hover 仅限 `.ant-card-hoverable`；登录页品牌区去黑罩；补齐 react CJK 字体栈；仪表盘首屏骨架屏与图表 token 联动。 |
| 2026-11-17 | 面包屑窄屏硬闸三端统一 `1024px`；分栏管理页窄容器堆叠三端统一 `RIGHT_PANE_MIN_WIDTH = 720`。 |
| 2026-11-15 | 三端机制层抽包至 `go-wind-ui` 仓（`@go-wind/admin-{react,core,element,vben}`）。 |
| 2026-11-09 | vue-element `.el-card` 亮色收编进 `--gowind-card-shadow` 静止档。 |
| 2026-11-08 | vue-element 补齐表格线 `--el-table-border-color`；react 弹窗域同层化与内嵌表格用 `ListTable`；三端操作列「更多」改为仅图标 + 双向宽度审计；vben 修暗色弹窗内嵌表同层与表头 `#1F2937`。 |
| 2026-10-21 | 列表操作列规范定稿并三端组件化（`TableActions` / `ToolCell`）；表格面四角裁决为直角 `0px`。 |
| 2026-10-18 | react `tabsbar` 浅色选中底改微主色；折叠子菜单 `darkSubMenuItemBg` / `subMenuItemBg` 设为 `transparent`、`darkPopupBg` 设为 `#1C2128`；暗色认证页占位符上抬 `#8B949E`；ele `.chat-card` 改走 `--gowind-card-*`。 |
| 2026-10-17 | 结案暗色实心主按钮保持 `#035EC7`；结案 `collapsedShowTitle` 不实现；搜索卡打薄（内缩单一来源 20px）；ele 卡片圆角抬至 12px 并落 `--gowind-card-*`；三端「表格→分页 16px」对齐。 |
| 2026-10-16 | react 新增 `lightTheme.ts` 浅色 token、重开点击波纹、接入路由入场动画（240ms `backwards`）；侧栏折叠收为 240ms 单时钟；暗色 placeholder 下调至 `#6E7681`；修复 antd v6 cssVar 改名与浮层投影载体类名；搜索卡与列表卡投影统一到静止档。 |
| 2026-10-15 | 用户裁决：危险实底按钮与徽标数字亮/暗两态均恢复各 UI 库原生白字。 |
| 2026-10-14 | vben 浅色 `--foreground` 补迁 `#1F2937`、暗色 `--muted-foreground` 对齐 `#8B949E`；ele 浅色画布/文字补 `!important`；react 认证页补响应式断点并对齐浅色画布；错误页/品牌插画裸 hex 具名化，删除死文件 `warning.svg`。 |
| 2026-10-13 | 错误页暖色件具名化 `--fb-{coral,flame,flame-core,star}`；插画 `<text>` 改墨色；react 次要灰阶收进 `--gowind-secondary-text`。 |
| 2026-10-02 | 全局搜索面板（Cmd/Ctrl+K）规范定稿。 |
| 2026-09-29 | 新增语义色文字档与 `--gowind-secondary-text`（`#676E7C`）；按钮质感去高光渐变/发光；禁用态去实底；实底主色标位置不标次级动作；列表加载态三态化（250ms 阈值 + 骨架屏 + 错误内联重试）三端落地。 |
| 2026-09-28 | 语义色实底前景（success/warning）改暗墨 `#0B0F19`；修复 ele SCSS success/warning 旧值。 |
| 2026-09-25 | 三端迁移核对完成，原迁移清单转为落点索引。 |
| 2026-09-16 | 统一默认头像 `default-avatar.png`；定稿侧边栏菜单交互态；错误页引入 `--fb-*` 插画变量。 |
| 2026-09-13 | 勘误 §2.1 success / warning ≈HEX（`#57D188` / `#EFBD48`）。 |
| 2026-09-08 | 首版定稿（vben 视觉语言 + react 暗色近黑蓝系）。 |
