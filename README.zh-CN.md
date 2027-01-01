<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Admin｜风行" />

# GoWind Admin｜风行

**开箱即用的企业级管理脚手架：Go 后端 + 三选一前端（Vue3 Vben / Vue3 Element Plus / React19 Antd）**

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vuedotjs)](https://vuejs.org/)
[![React](https://img.shields.io/badge/React-19.x-61DAFB?logo=react)](https://react.dev/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker)](https://www.docker.com/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-admin?style=flat-square)](https://github.com/tx7do/go-wind-admin/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)
[![codecov](https://codecov.io/gh/tx7do/go-wind-admin/graph/badge.svg?branch=main)](https://codecov.io/gh/tx7do/go-wind-admin)

[English](./README.md) | **中文** | [日本語](./README.ja-JP.md)

🏠 官网：<https://www.gowind.cloud/admin/intro.html>

</div>

---

## 30 秒看懂核心架构

![核心架构：一份 Protobuf 契约经 buf 同时生成 go-kratos 后端服务桩与前端三选一的 TypeScript 客户端；请求经 JWT 认证、租户闸门与鉴权引擎；数据层由 Ent Privacy 做编译级多租户隔离](./docs/images/architecture.zh-CN.svg)

> **一句话**：一份 Protobuf 契约同时生成后端服务桩与三端 TS 客户端，租户隔离下沉到 Ent 数据层——改接口不手写胶水代码，写业务不手写租户过滤。想深入：[后端项目结构](./docs/backend_project_struct.md) · [多租户隔离](./docs/tenant_isolation.md) · [三选一裁剪指南](./docs/adopt-one-frontend.md)

---

## 30 秒实操：编排一个 AI Agent

![AI Agent 画布实操录制：依次添加 开始、知识检索、LLM、结束 节点，拖拽对齐成一列，自上而下连线，最后在 LLM 节点的用户提示词里引用知识库上下文与开始问题变量](./docs/images/agent-orchestration.gif)

> **画面即真实操作**：拖入「开始 / 知识检索 / LLM / 结束」节点并连线，提示词引用上游变量（`{{knowledge_1.context}}`）——可视化编排一个 RAG 问答 Agent，右侧表单即时生效。上手：[AI 模块](./docs/ai_module.md) · [教程第 10 章](./docs/tutorial/10-ai-module.md)

---

## 项目亮点

- **前端三选一，不是三合一**：`Vue3 Vben`（Ant Design Vue）、`Vue3 Element Plus`、`React19 Antd` 是同一套后端的**三个并列实现**，为的是让用不同技术栈的团队都能拿到自己顺手的那一套——**每个团队只取一套，一次部署只跑一套**。三端各自独立包根、独立部署脚本、互不依赖，选定后另外两个目录可以直接删（改动点见 [docs/adopt-one-frontend.md](./docs/adopt-one-frontend.md)）
- **企业级 RBAC**：支持多租户、多角色、多部门、菜单/按钮/数据级权限控制（策略引擎可切换：Casbin / OPA）
- **安全与等保合规**：按等保 2.0 技术要求内置 180 天审计日志留存归档、口令策略三件套、TOTP MFA、口令应用层加密、动态 RBAC 与多租户隔离、定时备份轮换，详见[安全与等保合规](#安全与等保合规)
- **微服务 + 单体自由切换**：基于 go-kratos 微服务框架，但支持单体架构模式开发与部署，灵活适配团队规模
- **全栈代码生成**：Protobuf → Go API / TypeScript 客户端，Ent Schema → ORM，一键 CRUD 脚手架——后端微服务与三端管理页均可由 CLI 生成；配套桌面端可视化代码生成器（[go-wind-toolkit](https://github.com/tx7do/go-wind-toolkit/tree/main/gowind-uiapp)，见[配套工具](#配套工具)）
- **生产就绪**：JWT 鉴权、SSE 消息推送、异步任务调度、Swagger 文档、Docker 一键部署
- **AI 能力开箱即用**：OpenAI 兼容多模型接入（云端/本地 Ollama）、SSE 流式对话、知识库 RAG（pgvector 向量检索 + 文件上传）、token 用量配额、AI Agent 可视化编排（九种节点图 DSL + 工具市场）、智能问数、脚本 `ai` 模块与定时 AI 任务，详见 [docs/ai_module.md](./docs/ai_module.md)
- **工作流审批开箱即用**：集成 [go-wind-flow](https://github.com/tx7do/go-wind-flow) 引擎（MIT、作者同源）：审批中心（待办/已办/我发起的）、可视化流程设计器（BPMN 画布 / 审批树双视图）、委托代理、租户级月度审批配额；示例业务"请假 demo"按租户自举、开箱即用，详见 [docs/workflow_module_design.md](./docs/workflow_module_design.md)
- **14 国语言 + RTL 支持**：三端前端与后端默认种子数据同步内置 14 语（`zh-CN`、`en-US`、`zh-TW`、`ja-JP`、`ko-KR`、`es-ES`、`fr-FR`、`ar-SA`、`de-DE`、`pt-BR`、`ru-RU`、`vi-VN`、`th-TH`、`id-ID`），并由 CI 镜像校验（`scripts/check-locales.mjs`）把关；内置 RTL 布局底座（`<html dir>` 联动、壳层逻辑 CSS 属性、代码/编辑器/URL 等区域自动锁 LTR），切换阿拉伯语（`ar-SA`）自动启用 RTL，且 `@go-wind/admin-*` 支持外部注入 `LocaleOption` 灵活扩展更多语言

### 为什么是三套前端

**因为不同团队的技术栈不一样——而不是为了服务“同时需要 React 和 Vue 的某一个团队”。** 一套后端、一份接口契约、三种前端实现，各拿顺手的那套；三套都维护到可用是**上游**的成本，你只维护选中的一套，另外两个目录删掉即可（改动点见 [docs/adopt-one-frontend.md](./docs/adopt-one-frontend.md)）。

---

## 从这里开始

- **想系统上手**：读 [文档索引](./docs/README.md)——文档分**教程层**（[渐进教程](./docs/tutorial/README.md) 11 章：从空环境走到独立开发业务模块、AI 能力接入、安全部署上线）与**参考层**（每个子系统的唯一权威说明）两层，索引里按你的角色（全栈采用者 / 后端 / 前端 / 运维与安全）标好了推荐阅读路径。
- **想先看到它跑起来**：往下依次是[演示地址](#演示地址)与[快速开始](#快速开始)。

---

## 代码仓库

本项目在以下三个平台同步发布，内容一致，任选其一克隆 / Star 即可：

| 平台 | 地址 |
|------|------|
| GitHub | <https://github.com/tx7do/go-wind-admin> |
| Gitee | <https://gitee.com/tx7do/go-wind-admin> |
| AtomGit | <https://atomgit.com/tx7do/go-wind-admin> |

---

## 演示地址

三个地址是同一套后端能力的三个并列演示——**逐个点开对比，你只会要其中一套**：

| 前端版本 | 演示地址 |
|---------|--------|
| Vue3 Vben | <https://vben.admin.gowind.cloud> |
| Vue3 Element Plus | <https://ele.admin.gowind.cloud> |
| React | <https://react.admin.gowind.cloud> |

- 后端 Swagger：<https://api.demo.admin.gowind.cloud/docs/>
- 默认账号密码：`admin` / `Abcd@1234`

---

## 快速开始

### 环境要求

| 工具 | 版本 |
|------|------|
| Go | 1.26+（以 `backend/go.mod` 为准） |
| Node.js | `^20.19.0 \|\| >=22.12.0`——三端 `engines` 的交集由 vue-element 决定（vue-vben 只要求 `>=20.11.0`）。**21.x 不满足**，20.18 及以下也不满足。⚠️ react 端**未声明** `engines`，用 react 时同样以上面这个交集为准，别按“它没要求”就装 21.x |
| pnpm | `>= 9.12.0`（下限来自 vue-vben 的 `engines.pnpm`）。vue-vben 另用 `packageManager` 钉死 `pnpm@11.18.0`：启用 corepack（`corepack enable`）即自动切换，未启用则手动 `npm i -g pnpm@11.18.0` 或至少对齐 major |
| Docker | 20.0+ |

### 环境脚本选型

- Linux / macOS 开发环境：`backend/scripts/env/install_unix_dev.sh`
- Linux / macOS 生产环境：`backend/scripts/env/install_unix_prod.sh`
- Windows 开发环境：`backend/scripts/env/install_windows_dev.ps1`

### Docker 两种部署模式

- **full_deploy 完整模式**：同步启动中间件+后端应用，适用于一键演示、生产部署
- **libs_only 依赖模式（推荐开发）**：仅启动中间件，应用本地 IDE 运行调试

### 后端启动

> 后端命令统一走 `gow` CLI（安装：`go install github.com/tx7do/go-wind-toolkit/gowind/cmd/gow@latest`，详见[配套工具](#配套工具)）。

**Linux / macOS：**

```shell
# 以下命令均在 backend/ 目录下执行（scripts/ 只在 backend/ 下）
cd backend

# 赋予脚本执行权限
# scripts 下有三层子目录，glob 会漏掉 env/lib 与 deploy/sse，用 find 一次到位
find ./scripts -name '*.sh' -exec chmod +x {} +

# 开发环境（推荐）
./scripts/env/install_unix_dev.sh
./scripts/docker/libs_only.sh
gow run admin

# 生产环境
./scripts/env/install_unix_prod.sh
./scripts/docker/full_deploy.sh

# PM2 进程托管（生产进阶）
./scripts/deploy/pm2_service.sh
```

**Windows（PowerShell 管理员）：**

```powershell
# 以下命令均在 backend/ 目录下执行（scripts/ 只在 backend/ 下）
cd backend

# 放行脚本策略（首次仅需执行一次）
Set-ExecutionPolicy RemoteSigned -Scope CurrentUser

# 初始化环境
.\scripts\env\install_windows_dev.ps1

# 本地开发
.\scripts\docker\libs_only.ps1
gow run admin

# 一键完整部署
.\scripts\docker\full_deploy.ps1
```

### 前端启动

前端统一存放于 `frontend/admin` 目录。**下表与下面的启动命令都是"三选一"**：任选你团队顺手的一套执行即可（三套的依赖安装命令都是 `pnpm install`）：

| 前端版本 | 目录 | 启动命令 | 端口 |
|---------|------|---------|------|
| React | `frontend/admin/react` | `pnpm dev` | 15888 |
| Vue Element | `frontend/admin/vue-element` | `pnpm dev` | 15777 |
| Vue Vben | `frontend/admin/vue-vben` | `pnpm dev` | 15666 |

```shell
# 三选一：先 cd 进你选的那一端，再装依赖、再启动。
# 仓库根目录和 frontend/admin/ 下都没有 package.json，
# 在这两处跑 pnpm install 只会得到 ENOENT 报错。
cd frontend/admin/react
pnpm install
pnpm dev                    # 端口 15888

# 换成另外两端：
cd frontend/admin/vue-element && pnpm install && pnpm dev            # 端口 15777
cd frontend/admin/vue-vben   && pnpm install && pnpm dev             # 端口 15666
```

> vue-vben 已由 Vben 5 官方的多包 monorepo（`apps/` + `packages/`）合并为**单包结构**：应用源码在 `src/`，框架壳在 `framework/`，`pnpm dev` 直接启动唯一应用。依赖仍必须装在它的**根目录**——`pnpm-workspace.yaml` 仍保留 catalog 版本锁定。

---

## 技术栈

<table>
<tr><th>层级</th><th>技术</th></tr>
<tr><td><strong>后端框架</strong></td><td><code>Golang</code> · <code>go-kratos v2</code> · <code>Protobuf / Buf</code></td></tr>
<tr><td><strong>ORM</strong></td><td><code>Ent</code> / <code>GORM</code>（二选一，构建标签切换，默认 Ent） · <code>MySQL</code> · <code>PostgreSQL</code></td></tr>
<tr><td><strong>中间件</strong></td><td><code>Redis</code>（compose 拉 <code>bitnami/redis:latest</code>，未固定版本；代码只用到 Set/Expire/Publish 一类的长期命令，未使用 Redis 8 专属命令） · <code>SeaweedFS</code>（S3 兼容对象存储，MinIO 社区版停维护后的替代，容器服务名沿用 minio）</td></tr>
<tr><td><strong>认证授权</strong></td><td><code>JWT</code>（认证） · <code>Casbin</code> / <code>OPA</code>（鉴权引擎，二选一，默认 noop 全放行）</td></tr>
<tr><td><strong>实时通信</strong></td><td><code>SSE</code>（服务端推送） · <code>Asynq</code>（异步任务）</td></tr>
<tr><td><strong>脚本引擎</strong></td><td><code>go-scripts</code> · <code>Lua</code>（gopher-lua） · <code>JavaScript</code>（goja） · 多语言 Hook 插件系统</td></tr>
<tr><td><strong>前端</strong></td><td><strong>三选一</strong>——下面三行是并列选项，各取其一，不需要同时采用</td></tr>
<tr><td><strong>Vue Vben 版</strong></td><td><code>Vue 3</code> · <code>TypeScript</code> · <code>Vite</code> · <code>Ant Design Vue</code> · <code>Vben Admin</code> · <code>Tailwind CSS</code></td></tr>
<tr><td><strong>Vue Element 版</strong></td><td><code>Vue 3</code> · <code>TypeScript</code> · <code>Vite</code> · <code>Element Plus</code>（轻量纯净版） · <code>Tailwind CSS</code></td></tr>
<tr><td><strong>React 版</strong></td><td><code>React 19</code> · <code>TypeScript</code> · <code>Vite</code> · <code>Zustand</code> · <code>Ant Design V6</code>（无 UMI） · <code>Tailwind CSS</code></td></tr>
<tr><td><strong>部署运维</strong></td><td><code>Docker</code> · <code>Docker Compose</code> · <code>PM2</code> · <code>Swagger UI</code></td></tr>
</table>

---

## 安全与等保合规

本项目的安全能力参照《网络安全等级保护 2.0》（二级/三级）技术要求设计，面向企业高隐私私有化部署场景开箱即用：

| 等保技术要求 | 落地实现 |
|------------|---------|
| **安全审计** | 六类审计日志全覆盖：登录 / 操作 / API / 数据访问 / 权限变更 / 策略评估，记录客户端 IP（登录 / 操作 / API 三类另解析归属地）与前端下发的 `X-Request-ID` 请求号。asynq 每日定时归档：库内留存 180 天（`AUDIT_RETENTION_DAYS` 可调），超期数据导出 JSONL 归档文件留痕，库瘦身与日志留存两不误 |
| **身份鉴别** | 口令复杂度（≥8 位、小写/大写/数字/符号四类取三）、历史口令复用检查（默认近 3 条）、口令有效期（默认 90 天），阈值经「参数管理」平台参数调整（内置参数启动时播种，环境变量配置已废弃）；TOTP 多因素认证（MFA）；图形验证码；Redis 登录失败限流（IP + 用户名双维度）；可配置登录限制策略 |
| **访问控制** | 动态 RBAC 权限引擎（策略引擎可切换：Casbin / OPA），角色—权限—接口映射存于数据库，权限变更即时热更新生效；菜单/按钮级权限控制，角色级行数据权限范围（V1 试点：岗位表）与字段级权限（V1 试点：用户表，黑名单字段自响应裁剪）；每次鉴权判定落策略评估日志可追溯 |
| **多租户隔离** | ent Privacy 策略编译级数据隔离：读查询自动注入租户过滤，Create 防伪造租户、Update / Delete 注入租户谓词（跨租户变更命中 0 行）；租户请求按 `(path, method)` 经 Api 表 fail-closed 校验（缺权限点即拒绝）；套餐模块白名单与到期只读策略 |
| **数据保密性** | 登录口令经 rsa-v1 混合信封传输（每次登录随机生成 AES-256-GCM 会话密钥加密口令，再用 RSA-2048 OAEP 包裹会话密钥；私钥仅服务端持有，可由 `GOWIND_PASSWORD_RSA_PRIVATE_KEY` 覆盖），bcrypt（cost 12）哈希存储；AI 提供商 api_key、通知渠道密码 / 密钥、MFA TOTP secret 等敏感字段经 AES-256-GCM 加密落库（`enc:` 前缀，密钥来自 `GOWIND_CRYPTO_KEY`，未设置时明文落库并告警）；通知投递载荷中的一次性验证码在 Redis 队列内为明文，已用入队预检 / 重试上限 / 最小载荷收敛（见 `backend/pkg/task/notification_dispatch.go`）；JWT RS256 非对称签名；refresh token 走 HttpOnly Cookie；传输层 TLS 由部署层启用（后端 `server.rest.tls` 配置或 nginx / 负载均衡终止） |
| **数据备份恢复** | [`scripts/backup/pg_backup.sh`](./backend/scripts/backup/pg_backup.sh) 定时全量备份（pg_dump，默认保留 30 份自动轮换），支持 Docker 容器 / 本地直连双模式，附恢复操作文档 |
| **前端安全** | 三端各自附带 `scripts/deploy/nginx.conf`，生产侧下发 X-Frame-Options / HSTS / Content-Security-Policy 响应头；react 与 vue-element 另在构建期向 `index.html` 注入 CSP `<meta>`（内联脚本按 sha256 白名单放行），换掉 web server 也仍有一层防护 |

> **说明**：等保测评除技术要求外，还包含管理制度、物理环境、人员组织等非软件范畴的内容。本项目覆盖的是技术措施部分，可为私有化部署的等保测评准备提供直接支撑，但不能替代完整的等保测评流程。

> **会话超时边界**：当前为令牌绝对有效期（access 1.5 小时 / refresh 12 小时）加手动锁屏；「登录连接超时自动退出」（无操作 N 分钟）未内置，需在前端补充空闲检测，或由网关 / 零信任接入层治理。

---

## 功能列表

> 各列表页（业务数据与审计日志）均支持按当前筛选条件分页聚合导出，格式可选 CSV / XLSX（上限 1 万行）。

### 组织与权限

| 功能 | 说明 |
|------|-----|
| 用户管理 | 管理和查询用户，支持高级查询和按部门联动用户，用户可禁用/启用、设置/取消主管、重置密码、配置多角色、多部门和上级主管、一键登录指定用户等功能 |
| 租户管理 | 管理租户，新增租户后自动初始化租户部门、默认角色和管理员。支持配置套餐、禁用/启用、一键登录租户管理员功能 |
| 套餐与配额管理 | 管理租户订阅套餐及其资源配额（如模块白名单、用量上限），支持套餐与配额项的增删改查 |
| 角色管理 | 管理角色和角色分组，支持按角色联动用户，设置菜单授权、数据权限范围（五档 / 自定义组织单元集）与字段级权限（黑名单字段集），批量添加和移除员工 |
| 权限管理 | 管理权限分组、菜单、权限点，支持树形列表展示 |
| 组织管理 | 管理组织，支持树形列表展示 |
| 职位管理 | 用户职务管理，职务可作为用户的一个标签；支持 Excel 导入（客户端模板下载、逐行走既有创建接口、行级错误回报）。**"所属组织"列只有 vue-element 的导入器解析**（按组织名称精确匹配回填组织单元，未命中记该行错误）；react 与 vue-vben 的导入字段清单里排除了 `orgUnitId`，代码注释标为"外键需名称解析，属后续演进" |
| 菜单管理 | 配置系统菜单，操作权限，按钮权限标识等，包括目录、菜单、按钮；支持菜单同步（三端齐备，事务化清空重建或增量合并两种模式，合并模式按全路径匹配原位更新并保留既有菜单 ID 与角色授权） |

### 系统功能

| 功能 | 说明 |
|------|-----|
| 接口管理 | 管理接口，支持接口同步功能，主要用于新增权限点时选择接口，支持树形列表展示、操作日志请求参数和响应结果配置 |
| 字典管理 | 管理数据字典大类及其小类，支持按字典大类联动字典小类、服务端多列排序、数据导入和导出 |
| 任务调度 | 管理和查看任务及其任务运行日志，支持任务新增、修改、删除、启动、暂停、立即执行 |
| 文件管理 | 管理文件上传，支持文件查询、上传到 OSS 或本地、下载、复制文件地址、删除文件、图片支持查看大图功能 |
| 登录策略 | 管理登录限制策略，配置目标用户的限制类型、限制方式、限制值与限制原因 |
| 账号登录 | 支持用户名 / 邮箱 / 手机号多标识登录，可叠加图形验证码、登录策略与 TOTP 多因素认证 |
| 多因素认证（MFA） | 基于 TOTP 的多因素认证，含登录挑战、个人中心绑定管理，以及管理员救援重置用户 MFA 的解锁路径 |
| 找回密码 | 绑定邮箱验证码找回密码：验证码 10 分钟单次有效、重置成功即吊销全部会话，静默处理防用户枚举 |
| 通知渠道 | 管理通知渠道（厂商级连接参数）：内置 `EMAIL`（SMTP，密码加密存储、列表脱敏）/ `WEBHOOK` / `SMS`（阿里云/腾讯云）三类 + `EXT_*` 扩展渠道（钉钉/飞书/企业微信等 39 渠道，settings JSONB + schema 驱动动态表单，见 [docs/notify_channels_expansion.md](./docs/notify_channels_expansion.md)）；支持启用 / 停用与测试发送 |
| 通知规则 | 管理通知路由规则，**规则即订阅**：事件 + 渠道 + 渠道参数（webhook URL/签名风格、短信模板 ID）+ 订阅者一体配置（2026-12 起独立订阅页移除，存量订阅行启动迁移自动转规则行）；支持启用 / 停用与按规则行的测试投递；内置默认规则随启动播种（仅空表补种），删行即生效 |
| 通知投递台账 | 查看每条通知对每个渠道的投递结果（状态 / 渠道 / 尝试次数 / 失败原因 / 请求号），支持按接收人与状态筛选 |
| 服务监控 | 只读展示服务运行时指标（CPU 核数、内存、goroutine 数、运行时长等），自动刷新 |
| 在线用户 | 查看当前在线会话（用户、租户、客户端类型、登录 IP、User-Agent、设备 ID、登录时间），支持关键词过滤、分页（登录时间倒序）与单会话强制下线，30 秒自动刷新 |
| 脚本系统 | 脚本级插件系统（Lua / JavaScript，数据库为事实源，管理页增改即时生效）：实体生命周期钩子（before 可否决 / after 异步）、定时任务（asynq 调度）、HTTP 出站（域名白名单 fail-closed）、试运行与执行日志；详见 [docs/script_system.md](./docs/script_system.md) |
| 参数管理 | 平台全局系统参数的键值管理（区别于业务字典），内置参数启动时播种、禁删可改；服务侧经缓存 accessor 读取，多实例部署下参数变更经 Redis 发布订阅广播失效各实例缓存 |
| 机器凭证（AK/SK） | 租户级 AccessKey / SecretKey 管理：创建时 Secret 一次性展示，支持启停、删除与密钥轮换重置（轮换后旧 Secret 立即失效）；AK / Secret 可经令牌交换端点换取租户作用域机器 JWT（machine 角色、仅签发 access 令牌），交换端点按 IP + AK 接入尝试限流 |
| 语言管理 | 管理系统支持的多语言，配置语言名称、语言代码、本地名称、启用与默认状态 |
| 打印模板 | 单据打印设计器：可视化拖拽设计打印模板（文本/表格/条码/二维码，毫米精确布局，多页跨页表头），模板按资源绑定，任意列表行可一键打印或批量打印（勾选行合并为单文档）；支持浏览器打印与服务端 PDF（后端 Chromium 渲染，部署需启用打印浏览器层，见 [docs/print_template.md](./docs/print_template.md)） |
| BI 仪表盘 | BI 设计器（@go-wind/bi-*，拖拽画布、跨图联动、下钻、主题预设），仪表盘/大屏持久化入库（`bi_dashboards`，乐观锁防并发覆盖、内置禁删可复制派生）；三端同构：仪表盘渲染、设计器编辑（管理抽屉或独立页 `?id=`）、管理页列表；演示数据 static 内嵌，真实业务由宿主注入数据集 resolver；详见 [docs/bi_dashboard.md](./docs/bi_dashboard.md) |
| AI 模块 | 模型提供商管理（OpenAI 兼容多模型，密钥加密存储）、SSE 流式对话、知识库 RAG（pgvector 向量检索、文件上传与重索引任务）、AI Agent 编排（九种节点图 DSL、frontier 波次执行、版本化留底/恢复、定时触发、工具市场）、智能问数（双白名单 + 租户谓词）；详见 [docs/ai_module.md](./docs/ai_module.md) |
| 工作流与审批 | 审批中心（待办/已办/我发起的 + 通过/驳回/转办/加签）、可视化流程设计器（BPMN 画布 / 审批树双视图）、委托代理、租户级月度审批实例配额；引擎集成 go-wind-flow（MIT），示例业务"请假 demo"租户自举开箱即用；详见 [docs/workflow_module_design.md](./docs/workflow_module_design.md) |

### 消息与日志

| 功能 | 说明 |
|------|-----|
| 消息分类 | 管理消息分类，用于消息管理里的分类选择。分类是**平铺的一层**（`sys_internal_message_categories` 无 parent_id 列，删除也只删本行、不做树形级联） |
| 消息管理 | 管理消息，支持按发送范围（全员 / 指定用户）发送与消息撤销，全员广播走异步任务队列投递（断点恢复、幂等），可查看用户是否已读和已读时间 |
| 站内信 | 站内消息管理，支持消息详细查看、删除、标为已读、全部已读功能 |
| 登录日志 | 登录日志列表查询，记录用户登录成功和失败日志，支持 IP 归属地记录 |
| 操作日志 | 操作日志列表查询，记录用户操作正常和异常日志，支持 IP 归属地记录与资源对象定位，查看操作日志详情 |
| API 日志 | API 日志列表查询，记录 API 请求的操作者、请求路径、方法与成功状态，支持 IP 归属地记录 |
| 数据日志 | 数据访问日志列表查询，记录数据访问行为，SQL 词法脱敏，自动提取涉及表名与数据分类 |
| 权限日志 | 权限变更日志列表查询，记录权限变更的操作者、目标对象与原因，留存请求快照 |
| 策略评估日志 | 策略评估日志列表查询，记录每次鉴权判定的结果与评估上下文，支持 trace_id 关联排障 |
| Redis 缓存监控 | Redis 缓存监控，只读展示 Redis INFO、DBSIZE 与慢日志数据，不执行写操作 |

### 个人中心

| 功能 | 说明 |
|------|-----|
| 个人中心 | 个人信息展示和修改，查看最后登录信息，密码修改、邮箱绑定 / 换绑（验证码校验）等功能 |
| 我的活跃会话 | 查看本人当前在线的会话列表（登录 IP、设备、登录时间等），当前会话仅展示不可下线，其余会话可单独下线 |

---

## 项目结构

```
go-wind-admin/
├── backend/                        # 后端项目
│   ├── api/                        # Protobuf API 定义与生成代码
│   │   ├── protos/                 # .proto 源文件（按领域分层）
│   │   └── gen/go/                 # buf 生成的 Go 代码
│   ├── app/admin/service/          # Admin 服务应用
│   │   ├── cmd/server/             # 入口 (main.go, wiring_ent.go 依赖装配)
│   │   ├── configs/                # 配置文件 (YAML)
│   │   └── internal/               # 业务核心（data/service/server）
│   ├── pkg/                        # 公共包
│   │   ├── scripting/              # 多语言脚本引擎（Lua + JavaScript）
│   │   ├── oss/                    # 对象存储（S3 兼容：SeaweedFS）
│   │   ├── eventbus/               # 事件总线
│   │   └── ...                     # 其他工具包
│   ├── scripts/                    # 部署与备份脚本（env/docker/deploy/backup）
│   └── sql/                        # 演示数据 SQL（系统默认数据不在这里，由 Go 侧服务启动时自动播种，别在 sql/ 找种子脚本）
├── frontend/admin/                 # 前端项目（三选一，只需维护你选中的那一套）
│   ├── react/                      # React 19 + Ant Design V6
│   ├── vue-element/                # Vue 3 + Element Plus
│   └── vue-vben/                   # Vue 3 + Ant Design Vue + Vben Admin
└── docs/                           # 项目文档
```

---

## 截图展示

<table>
    <tr>
        <td><img src="./docs/images/admin_login_page.png" alt="后台用户登录界面"/></td>
        <td><img src="./docs/images/admin_dashboard.png" alt="后台分析界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_user_list.png" alt="后台用户列表界面"/></td>
        <td><img src="./docs/images/admin_user_create.png" alt="后台创建用户界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_tenant_list.png" alt="后台租户列表界面"/></td>
        <td><img src="./docs/images/admin_tenant_create.png" alt="后台创建租户界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_org_unit_list.png" alt="组织单位列表界面"/></td>
        <td><img src="./docs/images/admin_org_unit_create.png" alt="创建组织单位界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_position_list.png" alt="后台职位列表界面"/></td>
        <td><img src="./docs/images/admin_position_create.png" alt="后台创建职位界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_role_list.png" alt="后台角色列表界面"/></td>
        <td><img src="./docs/images/admin_role_create.png" alt="后台创建角色界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_permission_list.png" alt="后台权限列表界面"/></td>
        <td><img src="./docs/images/admin_permission_create.png" alt="后台创建权限界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_menu_list.png" alt="后台目录列表界面"/></td>
        <td><img src="./docs/images/admin_menu_create.png" alt="后台创建目录界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_task_list.png" alt="后台调度任务列表界面"/></td>
        <td><img src="./docs/images/admin_task_create.png" alt="后台创建调度任务界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_dict_list.png" alt="后台数据字典列表界面"/></td>
        <td><img src="./docs/images/admin_dict_entry_create.png" alt="后台创建数据字典条目界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_internal_message_list.png" alt="后台站内信消息列表界面"/></td>
        <td><img src="./docs/images/admin_internal_message_publish.png" alt="后台发布站内信消息界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_login_policy_list.png" alt="登录策略列表界面"/></td>
        <td><img src="./docs/images/admin_login_policy_create.png" alt="登录策略创建界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_login_audit_log_list.png" alt="后台登录日志界面"/></td>
        <td><img src="./docs/images/admin_api_audit_log_list.png" alt="后台操作日志界面"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_api_list.png" alt="API列表界面"/></td>
        <td><img src="./docs/images/api_swagger_ui.png" alt="后端内置Swagger UI界面"/></td>
    </tr>
</table>

## 配套工具

- **[go-wind-toolkit / gowind-uiapp](https://github.com/tx7do/go-wind-toolkit/tree/main/gowind-uiapp)** —— 跨平台桌面端代码生成器（Go + Wails）：一键导入 SQL 或直连数据库表（MySQL / PostgreSQL / SQLite / SQL Server / Oracle），自动生成服务端与前端代码，支持 gRPC / RESTful 等多种模板与简单表单生成；另提供非交互、JSON 输出的 CLI（`gowind-cli`），便于脚本与 AI Agent 调用。
- **[gow —— GoWind CLI](https://github.com/tx7do/go-wind-toolkit/tree/main/gowind)** —— 本项目的推荐命令行入口：`gow run admin` 运行服务，`gow ent` / `gow api` 代码生成，`gow generate` 从数据库 DSN / SQL / ent schema 生成 CRUD 微服务，`gow frontend gen` 从 OpenAPI 生成三端 CRUD 管理页（react / vue-element / vue-vben），`gow extract` 微服务模块拆分演进。在 `backend/` 下执行，自动发现 `app/*/service`，日常开发优先于 Makefile 使用。

## 社区与贡献

欢迎参与 GoWind Admin 的建设。以下文档说明如何贡献代码、报告问题与反馈安全漏洞：

- [贡献指南](./CONTRIBUTING.md) —— 开发环境、代码生成约定、提交规范与 PR 流程
- [AGENTS.md](./AGENTS.md) —— AI Agent（Claude Code / Cursor 等）开发入口：铁律、三端门禁与 CRUD 生成管线；管线手册见 [docs/ai_collaboration.md](./docs/ai_collaboration.md)
- [行为准则](./.github/CODE_OF_CONDUCT.md) —— 社区互动预期
- [安全策略](./SECURITY.md) —— 漏洞上报流程与覆盖范围
- [更新日志](./CHANGELOG.md) —— 版本变更记录
- Issue 模板：[Bug 报告](./.github/ISSUE_TEMPLATE/bug_report.md) · [功能请求](./.github/ISSUE_TEMPLATE/feature_request.md)
- [PR 模板](./.github/PULL_REQUEST_TEMPLATE.md)

## 商业支持 / 定制服务

本项目以 MIT 协议开源、免费使用，这一点不会变。文档、演示站与 Issue 都向所有人开放。

在此之上，若你在评估将它落地到企业项目，比起自己啃文档，还有一条更快的路——直接联系维护者。可承接的方向：

- **私有化部署**：从中间件、后端到前端的整套装机、调优与升级方案
- **等保 2.0 合规适配**：内置的审计日志、MFA、口令策略等技术措施按等保 2.0 技术要求设计，可提供落地咨询（不能替代等保测评本身）
- **业务模块定制开发**：基于脚手架按需定制业务模块（后端 + 三端任选其一）
- **AI 能力内网落地**：知识库 RAG（pgvector + 本地模型）等 AI 能力的私有化部署

Bug 反馈、功能建议与使用问题请走 [Issue](../../issues)——公开讨论，答案能让更多人受益；私有化部署、定制开发等商务需求再看下方「联系我们」。

## 联系我们

- 微信个人号：`yang_lin_bo`（备注：`go-wind-admin`）
- 掘金专栏：[go-wind-admin](https://juejin.cn/column/7541283508041826367)

## 致谢

[![JetBrains](https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.svg)](https://jb.gg/OpenSource)

感谢 JetBrains 提供免费的 GoLand & WebStorm 开源授权。

## Star History

<a href="https://www.star-history.com/?repos=tx7do%2Fgo-wind-admin&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=tx7do/go-wind-admin&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=tx7do/go-wind-admin&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=tx7do/go-wind-admin&type=date&legend=top-left" />
 </picture>
</a>

---

<div align="center">

**其疾如风。**——《孙子兵法 · 军争篇》

</div>
