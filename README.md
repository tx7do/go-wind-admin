<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Admin" />

# GoWind Admin

**Out-of-the-box, enterprise-grade admin scaffold: Go backend + one of three frontends (Vue3 Vben / Vue3 Element Plus / React19 Antd)**

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vuedotjs)](https://vuejs.org/)
[![React](https://img.shields.io/badge/React-19.x-61DAFB?logo=react)](https://react.dev/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker)](https://www.docker.com/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-admin?style=flat-square)](https://github.com/tx7do/go-wind-admin/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)
[![codecov](https://codecov.io/gh/tx7do/go-wind-admin/graph/badge.svg?branch=main)](https://codecov.io/gh/tx7do/go-wind-admin)

**English** | [中文](./README.zh-CN.md) | [日本語](./README.ja-JP.md)

🏠 Official website: <https://www.gowind.cloud/admin/intro.html>

</div>

---

## The Core Architecture in 30 Seconds

![Core architecture: one Protobuf contract is compiled by buf into the go-kratos server stubs and a TypeScript client for each of the three pick-one frontends; requests pass JWT auth, the tenant gate and the authorization engine; the data layer isolates tenants at compile time through Ent Privacy](./docs/images/architecture.en-US.svg)

> **In one sentence**: a single Protobuf contract generates both the backend server stubs and the TS clients of all three frontends, and tenant isolation lives down in the Ent data layer — change an API without writing glue code, write business logic without hand-written tenant filters. Go deeper (docs in Chinese): [backend structure](./docs/backend_project_struct.md) · [tenant isolation](./docs/tenant_isolation.md) · [pick-one frontend guide](./docs/adopt-one-frontend.md)

---

## Hands-On in 30 Seconds: Orchestrate an AI Agent

![Screen recording of the AI Agent canvas: adding Start, Knowledge Retrieval, LLM and End nodes one by one, dragging them into a column, wiring them top-down, then entering a user prompt in the LLM node that references the retrieved context and the start question](./docs/images/agent-orchestration.gif)

> **Everything on screen is a real interaction**: drag Start / Knowledge Retrieval / LLM / End nodes onto the canvas, wire them up and reference upstream variables (`{{knowledge_1.context}}`) in the prompt — a RAG Q&A Agent assembled visually, with the right-hand form applying instantly. Get started (docs in Chinese): [AI module](./docs/ai_module.md) · [tutorial ch. 10](./docs/tutorial/10-ai-module.md)

---

## Project Highlights

- **Three frontends, pick one — not three in one**: `Vue3 Vben` (Ant Design Vue), `Vue3 Element Plus` and `React19 Antd` are **three parallel implementations of the same backend**, so that teams on different stacks each get the one they are fluent in — **one team takes one, one deployment runs one**. Each has its own package root, its own deploy scripts, and they share no dependencies; once you choose, the other two directories can be deleted (steps in [docs/adopt-one-frontend.md](./docs/adopt-one-frontend.md), Chinese only)
- **Enterprise-grade RBAC**: Multi-tenant, multi-role, multi-department, menu / button / data-level permission control (switchable policy engine: Casbin / OPA)
- **Security & MLPS Compliance**: Designed against China MLPS 2.0 (Level 2/3) technical requirements — 180-day audit log retention & archiving, password policy trio, TOTP MFA, application-layer password encryption, dynamic RBAC and tenant isolation, scheduled backup rotation. See [Security & Compliance](#security--compliance-mlps-20)
- **Microservice + Monolith**: Built on the go-kratos microservice framework, yet supports monolith-mode development and deployment — flexible for any team size
- **Full-stack Code Generation**: Protobuf → Go API / TypeScript clients, Ent Schema → ORM, one-click CRUD scaffolding — backend microservices and admin pages for all three frontends can be generated from the CLI; companion desktop GUI generator ([go-wind-toolkit](https://github.com/tx7do/go-wind-toolkit/tree/main/gowind-uiapp), see [Companion Tools](#companion-tools))
- **Production-ready**: JWT auth, SSE push, async task scheduling, Swagger docs, one-click Docker deployment
- **AI capabilities out of the box**: OpenAI-compatible multi-model access (cloud / local Ollama), SSE streaming chat, knowledge-base RAG (pgvector retrieval + file upload), token usage quotas, visual AI Agent orchestration (nine-node graph DSL + tool marketplace), natural-language data queries, a script `ai` module and scheduled AI tasks — see [docs/ai_module.md](./docs/ai_module.md)
- **Approval workflow out of the box**: integrates the [go-wind-flow](https://github.com/tx7do/go-wind-flow) engine (MIT, same author): approval center (to-do / done / mine), visual workflow designer (BPMN canvas / approval-tree dual view), delegation, tenant-level monthly approval quotas; the "leave demo" sample business self-bootstraps per tenant — see [docs/workflow_module_design.md](./docs/workflow_module_design.md)
- **14 Languages & RTL Ready**: built-in language packs mirrored across all three frontends and backend seed data (`zh-CN`, `en-US`, `zh-TW`, `ja-JP`, `ko-KR`, `es-ES`, `fr-FR`, `ar-SA`, `de-DE`, `pt-BR`, `ru-RU`, `vi-VN`, `th-TH`, `id-ID`), gated by CI parity checks (`scripts/check-locales.mjs`); RTL layout foundation (`dir="rtl"` sync, logical shell CSS, LTR-only isolation for code/editors/URLs) switches automatically for `ar-SA`, with extensible external `LocaleOption` injection supported in `@go-wind/admin-*`

### Why three frontends

**Because teams work in different stacks — not because one team needs React and Vue at the same time.** One backend, one API contract, three frontend implementations: React teams take `react`, Vue teams take `vue-vben` or `vue-element`, and nobody has to switch stacks just to adopt this scaffold. Keeping all three usable is a cost borne **upstream**; as an adopter you maintain only the one you picked and delete the other two directories (what to adjust: [docs/adopt-one-frontend.md](./docs/adopt-one-frontend.md), Chinese only).

---

## Start Here

- **Want to learn this codebase properly**: start from the [documentation index](./docs/README.md) (in Chinese). The docs split into a **tutorial layer** (an [11-chapter progressive tutorial](./docs/tutorial/README.md) taking you from an empty environment to building business modules and deploying safely) and a **reference layer** (the authoritative description of each subsystem), with recommended reading paths per role (full-stack adopter / backend / frontend / ops & security).
- **Just want to see it run**: the [demo sites](#demo) and the [Quick Start](#quick-start) are right below.

---

## Code Repositories

This project is published in sync on the three platforms below — identical content, clone or star whichever you prefer:

| Platform | URL |
|----------|-----|
| GitHub | <https://github.com/tx7do/go-wind-admin> |
| Gitee | <https://gitee.com/tx7do/go-wind-admin> |
| AtomGit | <https://atomgit.com/tx7do/go-wind-admin> |

---

## Demo

Three URLs, three parallel demos of the same backend capabilities — **open each, compare, you will want only one**:

| Frontend Edition | Demo |
|------------------|------|
| Vue3 Vben | <https://vben.admin.gowind.cloud> |
| Vue3 Element Plus | <https://ele.admin.gowind.cloud> |
| React | <https://react.admin.gowind.cloud> |

- Backend Swagger: <https://api.demo.admin.gowind.cloud/docs/>
- Default account / password: `admin` / `Abcd@1234`

---

## Quick Start

### Environment Requirements

| Tool | Version |
|------|---------|
| Go | 1.26+ (follow `backend/go.mod`) |
| Node.js | `^20.19.0 \|\| >=22.12.0` — the intersection of the three `engines` fields is set by vue-element (vue-vben only asks `>=20.11.0`). **21.x is not covered**, nor is 20.18 and below. ⚠️ react declares **no** `engines`: on react, still follow the intersection above — do not install 21.x just because react asks for nothing |
| pnpm | `>= 9.12.0` (floor from vue-vben's `engines.pnpm`). vue-vben additionally pins `pnpm@11.18.0` via `packageManager`: enable corepack (`corepack enable`) to switch automatically, otherwise `npm i -g pnpm@11.18.0` — or at least match the major version |
| Docker | 20.0+ |

### Environment Scripts

- Linux / macOS Development: `backend/scripts/env/install_unix_dev.sh`
- Linux / macOS Production: `backend/scripts/env/install_unix_prod.sh`
- Windows Development: `backend/scripts/env/install_windows_dev.ps1`

### Docker Deployment Modes

- **full_deploy**: Starts middleware + backend application together, suitable for one-click demos or production deployment.
- **libs_only (Recommended for development)**: Starts middleware only; run the application locally in your IDE for debugging.

### Backend Startup

> Backend commands go through the `gow` CLI (install: `go install github.com/tx7do/go-wind-toolkit/gowind/cmd/gow@latest`, see [Companion Tools](#companion-tools)).

**Linux / macOS:**

```shell
# All commands below run inside backend/ (scripts/ lives there)
cd backend

# Grant script execution permissions
# scripts/ nests three levels; a glob misses env/lib and deploy/sse, so use find
find ./scripts -name '*.sh' -exec chmod +x {} +

# Development (Recommended)
./scripts/env/install_unix_dev.sh
./scripts/docker/libs_only.sh
gow run admin

# Production
./scripts/env/install_unix_prod.sh
./scripts/docker/full_deploy.sh

# PM2 Process Management (Advanced Production)
./scripts/deploy/pm2_service.sh
```

**Windows (PowerShell as Administrator):**

```powershell
# All commands below run inside backend/ (scripts/ lives there)
cd backend

# Allow script execution (only needed once)
Set-ExecutionPolicy RemoteSigned -Scope CurrentUser

# Initialize environment
.\scripts\env\install_windows_dev.ps1

# Local development
.\scripts\docker\libs_only.ps1
gow run admin

# One-click full deployment
.\scripts\docker\full_deploy.ps1
```

### Frontend Startup

All three live under the `frontend/admin` directory — **pick one**, install it the usual way, and ignore the other two:

| Frontend Edition | Directory | Command | Port |
|------------------|-----------|---------|------|
| React | `frontend/admin/react` | `pnpm dev` | 15888 |
| Vue Element | `frontend/admin/vue-element` | `pnpm dev` | 15777 |
| Vue Vben | `frontend/admin/vue-vben` | `pnpm dev` | 15666 |

```shell
# Pick ONE: cd into that frontend first, then install and start.
# There is no package.json at the repo root or under frontend/admin/,
# so running `pnpm install` there only fails with ENOENT.
cd frontend/admin/react
pnpm install
pnpm dev                    # port 15888

# The other two ends:
cd frontend/admin/vue-element && pnpm install && pnpm dev            # port 15777
cd frontend/admin/vue-vben   && pnpm install && pnpm dev             # port 15666
```

> vue-vben has been merged from the upstream Vben 5 multi-package monorepo (`apps/` + `packages/`) into a **single-package** structure: app source lives in `src/`, the framework shell in `framework/`, and `pnpm dev` starts the single app directly. Dependencies still install at **its** root — `pnpm-workspace.yaml` keeps the catalog version pins.

---

## Tech Stack

<table>
<tr><th>Layer</th><th>Technologies</th></tr>
<tr><td><strong>Backend Framework</strong></td><td><code>Golang</code> · <code>go-kratos v2</code> · <code>Protobuf / Buf</code></td></tr>
<tr><td><strong>ORM</strong></td><td><code>Ent</code> / <code>GORM</code> (choose one — switched by build tag, Ent by default) · <code>MySQL</code> · <code>PostgreSQL</code></td></tr>
<tr><td><strong>Middleware</strong></td><td><code>Redis</code> (compose pulls <code>bitnami/redis:latest</code>, no version pin; the codebase uses only long-standing commands such as Set/Expire/Publish — nothing Redis-8-specific) · <code>SeaweedFS</code> (S3-compatible object storage — the replacement after MinIO Community went unmaintained; the container service name stays <code>minio</code>)</td></tr>
<tr><td><strong>Authentication & Authorization</strong></td><td><code>JWT</code> (authentication) · <code>Casbin</code> / <code>OPA</code> (authorization engine — choose one; defaults to allow-all noop)</td></tr>
<tr><td><strong>Realtime</strong></td><td><code>SSE</code> (server push) · <code>Asynq</code> (async tasks)</td></tr>
<tr><td><strong>Scripting Engine</strong></td><td><code>go-scripts</code> · <code>Lua</code> (gopher-lua) · <code>JavaScript</code> (goja) · multi-language hook plugin system</td></tr>
<tr><td><strong>Frontend</strong></td><td><strong>Pick one</strong> — the three rows below are parallel options, not something to adopt together</td></tr>
<tr><td><strong>Vue Vben Edition</strong></td><td><code>Vue 3</code> · <code>TypeScript</code> · <code>Vite</code> · <code>Ant Design Vue</code> · <code>Vben Admin</code> · <code>Tailwind CSS</code></td></tr>
<tr><td><strong>Vue Element Edition</strong></td><td><code>Vue 3</code> · <code>TypeScript</code> · <code>Vite</code> · <code>Element Plus</code> (lightweight pure edition) · <code>Tailwind CSS</code></td></tr>
<tr><td><strong>React Edition</strong></td><td><code>React 19</code> · <code>TypeScript</code> · <code>Vite</code> · <code>Zustand</code> · <code>Ant Design V6</code> (no UMI) · <code>Tailwind CSS</code></td></tr>
<tr><td><strong>Deployment & Ops</strong></td><td><code>Docker</code> · <code>Docker Compose</code> · <code>PM2</code> · <code>Swagger UI</code></td></tr>
</table>

---

## Security & Compliance (MLPS 2.0)

Security capabilities are designed with reference to the technical requirements of China's Cybersecurity Multi-Level Protection Scheme 2.0 (MLPS 2.0, Level 2/3), ready out of the box for privacy-conscious private deployment scenarios:

| Requirement | Implementation |
|------------|----------------|
| **Security Audit** | Full coverage of six audit log types: login / operation / API / data access / permission change / policy evaluation, recording the client IP (login / operation / API additionally resolve geolocation) and the `X-Request-ID` request id sent by the frontend. Daily scheduled archiving via asynq: 180-day in-database retention (`AUDIT_RETENTION_DAYS`, adjustable); expired rows are exported to JSONL archive files for long-term traceability |
| **Identity Authentication** | Password complexity (≥8 chars, at least 3 of 4 character classes), password history reuse check (last 3 by default), password validity period (90 days by default) — thresholds are adjusted via the "Parameter Management" platform parameters (built-in keys seeded at startup; environment-variable configuration is deprecated); TOTP multi-factor authentication (MFA); image captcha; Redis login failure rate limiting (IP + username dual dimensions); configurable login restriction policies |
| **Access Control** | Dynamic RBAC engine (switchable policy engine: Casbin / OPA); role–permission–API mappings stored in the database with instant hot-reload on changes; menu / button level permission control, plus role-scoped row-level data scope (V1 pilot: position table) and field-level permissions (V1 pilot: user table, blacklisted fields pruned from responses); every authorization decision is logged to policy evaluation logs for traceability |
| **Multi-Tenant Isolation** | Compile-time ent Privacy data isolation: read queries get automatic tenant filtering; Create guards against forged tenants, Update / Delete inject tenant predicates (cross-tenant mutations match 0 rows); tenant requests are fail-closed validated against the Api table by `(path, method)`; plan module whitelists and expiry read-only policy |
| **Data Confidentiality** | Login passwords travel in an rsa-v1 hybrid envelope (a random AES-256-GCM session key encrypts the password, then RSA-2048 OAEP wraps that key; the private key stays server-side and can be overridden via `GOWIND_PASSWORD_RSA_PRIVATE_KEY`), bcrypt (cost 12) hashed at rest; sensitive fields — AI provider api_key, notification channel passwords / secrets, MFA TOTP secrets — are AES-256-GCM encrypted at rest (`enc:` prefix, key from `GOWIND_CRYPTO_KEY`; plaintext with a startup warning when unset); one-time verification codes in notification-dispatch payloads stay plaintext in the Redis queue until delivery, contained by enqueue pre-checks, retry caps and a minimal payload (see `backend/pkg/task/notification_dispatch.go`); JWT RS256 asymmetric signing; refresh token in HttpOnly Cookie; transport-layer TLS enabled at deployment (backend `server.rest.tls` config, or nginx / load balancer termination) |
| **Data Backup & Recovery** | [`scripts/backup/pg_backup.sh`](./backend/scripts/backup/pg_backup.sh) scheduled full backups (pg_dump, 30 copies auto-rotation by default), Docker container / local direct-connect dual modes, with recovery documentation |
| **Frontend Security** | Each of the three frontends ships its own `scripts/deploy/nginx.conf`, setting X-Frame-Options / HSTS / Content-Security-Policy response headers in production; react and vue-element additionally inject a CSP `<meta>` into `index.html` at build time (inline scripts allowlisted by sha256), so one layer survives a different web server |

> **Note**: MLPS evaluation covers more than technical requirements — management policies, physical environment, personnel organization, etc. This project covers the technical measures portion, providing direct support for evaluation preparation in private deployments, but it does not replace the full MLPS certification process.

> **Session timeout boundary**: the current behaviour is absolute token lifetime (access 1.5 h / refresh 12 h) plus a manual lock screen; idle auto-logout ("log out after N minutes of inactivity") is not built in — add idle detection in the frontend, or enforce it at the gateway / zero-trust access layer.

---

## Features

> All list pages (business data and audit logs) support "Export" with paginated aggregation under the current filters, in CSV or XLSX format (up to 10,000 rows).

### Organization & Permissions

| Feature | Description |
|---------|-------------|
| User Management | Manage and query users with advanced search and department-linked users; enable/disable users, set/unset manager, reset password, configure multiple roles / departments / managers, one-click login as a specified user. |
| Tenant Management | Manage tenants. Adding a tenant auto-initializes its departments, default roles, and admin. Supports plan configuration, enable/disable, and one-click login as the tenant admin. |
| Plan & Quota Management | Manage tenant subscription plans and resource quotas (module whitelists, usage limits, etc.); CRUD for plans and quota items. |
| Role Management | Manage roles and role groups; user selection by role; menu grants, data-scope configuration (five levels / custom organization-unit sets), and field-level permissions (blacklisted field sets); batch add/remove employees. |
| Permission Management | Manage permission groups, menus, and permission points with tree-view listing. |
| Organization Management | Manage organizations with tree-view listing. |
| Position Management | Manage user positions; positions can serve as user labels. Excel import is supported: client-side template download, row-by-row processing through the existing create API with row-level error reporting. **The "organization" column is resolved only by the vue-element importer** (exact organization-name match; a miss is reported as that row's error) — the react and vue-vben field lists deliberately exclude `orgUnitId`, their comments mark foreign-key name resolution as future work. |
| Menu Management | Configure system menus, operation permissions, and button permission identifiers — directories, menus, and buttons. Menu synchronization (available on all three frontends) supports two modes: transactional truncate-rebuild, or incremental merge, which matches existing entries by full path and updates them in place while preserving existing menu IDs and role grants. |

### System Features

| Feature | Description |
|---------|-------------|
| API Management | Manage APIs with API synchronization (mainly for picking endpoints when adding permission points), tree-view listing, and operation-log request/response configuration. |
| Dictionary Management | Manage dictionary categories and entries; category-linked entries, server-side multi-column sorting, import/export. |
| Task Scheduler | Manage tasks and task run logs; create, update, delete, start, pause, and run immediately. |
| File Management | Manage uploads: search, upload to OSS or local storage, download, copy file address, delete, and image preview (large view). |
| Login Policy | Manage login restriction policies; configure restriction type, method, value, and reason for target users. |
| Account Login | Sign in with username / email / phone number, combinable with image captcha, login policies, and TOTP MFA. |
| Multi-Factor Authentication (MFA) | TOTP-based MFA: login challenge, personal binding management, and admin rescue reset of a user's MFA. |
| Password Recovery | Reset password via a code sent to the bound email: 10-minute single-use code, all sessions revoked on success, silent handling prevents user enumeration. |
| Notification Channels | Manage notification channels (vendor-level connection settings): built-in `EMAIL` (over SMTP; password stored encrypted, masked in lists) / `WEBHOOK` / `SMS` (Alibaba Cloud / Tencent Cloud) plus `EXT_*` extension channels (DingTalk / Feishu / WeCom etc., 39 channels; JSONB settings with schema-driven dynamic forms, see [docs/notify_channels_expansion.md](./docs/notify_channels_expansion.md)); enable/disable and test sending supported. |
| Notification Rules | Manage notification routing rules — **a rule is a subscription**: event + channel + channel-level settings (webhook URL / sign style, SMS template ID) + subscribers configured in one place (the standalone subscription page was removed in Dec 2026; existing subscription rows auto-migrate into rules at startup); enable/disable and per-rule test dispatch supported; built-in default rules are seeded at startup (empty-table re-seed only), deleting a row takes effect immediately. |
| Delivery Ledger | Inspect per-notification, per-channel delivery results (status / channel / attempts / failure reason / request ID), filterable by recipient and status. |
| Server Monitoring | Read-only view of runtime metrics (CPU cores, memory, goroutines, uptime, etc.) with auto refresh. |
| Online Sessions | View currently online sessions (user, tenant, client type, login IP, User-Agent, device ID, login time), with keyword filtering, pagination (login time desc) and per-session forced logout; auto-refresh every 30s. |
| Script System | Script-based plugin system (Lua / JavaScript, database as the source of truth, admin-UI changes take effect immediately): entity lifecycle hooks (before can veto / after is async), scheduled tasks (asynq), HTTP egress (domain allowlist, fail-closed), test runs and execution logs. See [docs/script_system.md](./docs/script_system.md). |
| Parameter Management | Manage platform-wide system parameters as key/value pairs (distinct from business dictionaries); built-in parameters are seeded at startup and cannot be deleted; reads go through a server-side caching accessor, and in multi-instance deployments changes are broadcast over Redis pub/sub to invalidate every instance's cache. |
| Machine Credentials (AK/SK) | Tenant-scoped AccessKey / SecretKey management: the Secret is shown exactly once at creation; enable/disable, delete, and secret rotation are supported (rotation immediately invalidates the previous Secret). An AK / Secret pair can be exchanged at the token-exchange endpoint for a tenant-scoped machine JWT (machine role, access token only); the exchange endpoint applies per-IP + per-AK failure rate limiting. |
| Language Management | Manage supported languages: name, code, native name, enabled and default status. |
| Print Templates | Document print designer: drag-drop visual template design (text / table / barcode / QR code, millimeter-precise layout, multi-page with repeated headers across pages). Templates bind to resources, and any list row can be printed individually or in batch (checked rows merged into one document). Supports browser printing and server-side PDF (backend Chromium rendering; enable the print-browser image layer at deploy time — see [docs/print_template.md](./docs/print_template.md)). |
| BI Dashboard | BI designer (@go-wind/bi-*, drag canvas, cross-chart linkage, drill-down, theme presets) with dashboards/screens persisted to the database (`bi_dashboards`, optimistic locking against concurrent overwrites, built-in rows are undeletable but duplicable). All three frontends share the same shape: dashboard render, designer edit (manage drawer or standalone page `?id=`), manage list. Demo data is static-embedded; real datasets are injected by the host via dataset resolvers. See [docs/bi_dashboard.md](./docs/bi_dashboard.md) |
| AI Module | Model provider management (OpenAI-compatible multi-model, encrypted keys), SSE streaming chat, knowledge-base RAG (pgvector retrieval, file upload & re-index tasks), AI Agent orchestration (nine-node graph DSL, frontier wave execution, revision snapshots/restore, scheduled triggers, tool marketplace), natural-language data queries (dual whitelists + tenant predicates). See [docs/ai_module.md](./docs/ai_module.md) |
| Workflow & Approval | Approval center (to-do / done / mine, approve / reject / transfer / countersign), visual workflow designer (BPMN canvas / approval-tree dual view), delegation, tenant-level monthly approval-instance quota; engine integrated from go-wind-flow (MIT), with a self-bootstrapping "leave demo" sample business. See [docs/workflow_module_design.md](./docs/workflow_module_design.md) |

### Messaging & Logs

| Feature | Description |
|---------|-------------|
| Message Categories | Manage the message categories offered in message management. They are **flat, one level deep** (`sys_internal_message_categories` has no parent_id column, and deletion removes only the row — no tree cascade). |
| Message Management | Send by scope (all users / specified users) with revocation; broadcast fan-out runs on an async task queue (resumable, idempotent); view read status and read time. |
| Internal Mail | Manage internal messages: view details, delete, mark as read, mark all as read. |
| Login Logs | Query login logs for successful and failed logins; supports IP geolocation. |
| Operation Logs | Query operation logs for normal and abnormal operations; supports IP geolocation, resource identification, and detail view. |
| API Logs | Query API audit logs recording operator, path, method, and success status; supports IP geolocation. |
| Data Logs | Query data access audit logs; SQL is lexically masked, with involved table names and data categories extracted automatically. |
| Permission Logs | Query permission change audit logs recording operator, target object, and reason, with request snapshots retained. |
| Policy Evaluation Logs | Query policy evaluation logs recording each authorization decision with its evaluation context; supports trace_id correlation for troubleshooting. |
| Redis Cache Monitor | Read-only Redis monitoring displaying INFO, DBSIZE, and slowlog data; performs no write operations. |

### Personal Center

| Feature | Description |
|---------|-------------|
| Personal Center | View and edit personal info, check last-login info, change password, bind / rebind email (verification code), etc. |
| My Active Sessions | View your own currently active sessions (login IP, device, login time, etc.); the current session is view-only, any other session can be signed out individually. |

---

## Project Structure

```
go-wind-admin/
├── backend/                        # Backend project
│   ├── api/                        # Protobuf API definitions & generated code
│   │   ├── protos/                 # .proto sources (layered by domain)
│   │   └── gen/go/                 # Go code generated by buf
│   ├── app/admin/service/          # Admin service application
│   │   ├── cmd/server/             # Entry point (main.go, wiring_ent.go DI assembly)
│   │   ├── configs/                # Configuration files (YAML)
│   │   └── internal/               # Business core (data/service/server)
│   ├── pkg/                        # Shared packages
│   │   ├── scripting/              # Multi-language scripting engine (Lua + JavaScript)
│   │   ├── oss/                    # Object storage (S3-compatible: SeaweedFS)
│   │   ├── eventbus/               # Event bus
│   │   └── ...                     # Other utility packages
│   ├── scripts/                    # Deployment & backup scripts (env/docker/deploy/backup)
│   └── sql/                        # Demo data SQL (system default data is NOT here — the Go service seeds it at startup, so do not look for seed scripts in sql/)
├── frontend/admin/                 # Frontend projects (pick one — you only maintain that one)
│   ├── react/                      # React 19 + Ant Design V6
│   ├── vue-element/                # Vue 3 + Element Plus
│   └── vue-vben/                   # Vue 3 + Ant Design Vue + Vben Admin
└── docs/                           # Project documentation
```

---

## Screenshots

<table>
    <tr>
        <td><img src="./docs/images/admin_login_page.png" alt="Backend user login page"/></td>
        <td><img src="./docs/images/admin_dashboard.png" alt="Backend dashboard"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_user_list.png" alt="Backend user list page"/></td>
        <td><img src="./docs/images/admin_user_create.png" alt="Backend create user page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_tenant_list.png" alt="Backend tenant list page"/></td>
        <td><img src="./docs/images/admin_tenant_create.png" alt="Backend create tenant page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_org_unit_list.png" alt="Organization unit list page"/></td>
        <td><img src="./docs/images/admin_org_unit_create.png" alt="Create organization unit page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_position_list.png" alt="Backend position list page"/></td>
        <td><img src="./docs/images/admin_position_create.png" alt="Backend create position page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_role_list.png" alt="Backend role list page"/></td>
        <td><img src="./docs/images/admin_role_create.png" alt="Backend create role page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_permission_list.png" alt="Backend permission list page"/></td>
        <td><img src="./docs/images/admin_permission_create.png" alt="Backend create permission page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_menu_list.png" alt="Backend menu list page"/></td>
        <td><img src="./docs/images/admin_menu_create.png" alt="Backend create menu page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_task_list.png" alt="Backend scheduled task list page"/></td>
        <td><img src="./docs/images/admin_task_create.png" alt="Backend create scheduled task page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_dict_list.png" alt="Backend dictionary list page"/></td>
        <td><img src="./docs/images/admin_dict_entry_create.png" alt="Backend create dictionary entry page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_internal_message_list.png" alt="Backend internal message list page"/></td>
        <td><img src="./docs/images/admin_internal_message_publish.png" alt="Backend publish internal message page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_login_policy_list.png" alt="Login policy list page"/></td>
        <td><img src="./docs/images/admin_login_policy_create.png" alt="Login policy create page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_login_audit_log_list.png" alt="Backend login audit log page"/></td>
        <td><img src="./docs/images/admin_api_audit_log_list.png" alt="Backend operation audit log page"/></td>
    </tr>
    <tr>
        <td><img src="./docs/images/admin_api_list.png" alt="API list page"/></td>
        <td><img src="./docs/images/api_swagger_ui.png" alt="Backend built-in Swagger UI page"/></td>
    </tr>
</table>

## Companion Tools

- **[go-wind-toolkit / gowind-uiapp](https://github.com/tx7do/go-wind-toolkit/tree/main/gowind-uiapp)** — Cross-platform desktop code generator (Go + Wails). Import SQL or connect to your database (MySQL / PostgreSQL / SQLite / SQL Server / Oracle) to generate server-side and frontend code from gRPC / RESTful templates, including simple forms. Also ships a non-interactive, JSON-output CLI (`gowind-cli`) for scripts and AI agents.
- **[gow — GoWind CLI](https://github.com/tx7do/go-wind-toolkit/tree/main/gowind)** — The recommended command-line entry for this project: `gow run admin` to run the service, `gow ent` / `gow api` for code generation, `gow generate` to scaffold CRUD microservices from a database DSN / SQL file / ent schemas, `gow frontend gen` to generate CRUD admin pages for all three frontends (react / vue-element / vue-vben) from OpenAPI, and `gow extract` for progressive microservice extraction. Run it under `backend/`; it discovers `app/*/service` automatically. Prefer it over the Makefile for daily development.

## Community & Contribution

Welcome to join the GoWind Admin community. The documents below describe how to contribute code, report issues, and disclose security vulnerabilities:

- [Contributing Guide](./CONTRIBUTING.md) — development environment, codegen conventions, commit conventions and the PR process
- [AGENTS.md](./AGENTS.md) — the entry point for AI agents (Claude Code, Cursor, etc.): repo-wide policies, three-frontend gates and the CRUD codegen pipeline; pipeline reference in [docs/ai_collaboration.md](./docs/ai_collaboration.md)
- [Code of Conduct](./.github/CODE_OF_CONDUCT.md) — community interaction expectations
- [Security Policy](./SECURITY.md) — vulnerability disclosure process and scope
- [Changelog](./CHANGELOG.md) — release notes
- Issue templates: [Bug Report](./.github/ISSUE_TEMPLATE/bug_report.md) · [Feature Request](./.github/ISSUE_TEMPLATE/feature_request.md)
- [PR Template](./.github/PULL_REQUEST_TEMPLATE.md)

## Commercial Support / Custom Development

This project is MIT-licensed and free to use, and that will not change. The docs, live demos and Issue tracker are open to everyone.

That said, if you are evaluating it for an enterprise project and want a faster path than reading docs alone, feel free to contact the maintainer directly. Available engagements:

- **Private deployment**: full-stack installation (middleware, backend, frontends), tuning and upgrade planning
- **MLPS 2.0 (等保 2.0) compliance**: the built-in audit logging, MFA and password policies are designed against MLPS 2.0 technical requirements; implementation consultation is available (it does not replace the formal assessment itself)
- **Custom business modules**: develop modules on top of the scaffold (backend + any one of the three frontends)
- **On-premises AI**: knowledge-base RAG (pgvector + local models) and other AI capabilities deployed inside your own network

For bug reports, feature requests and usage questions, please open an [Issue](../../issues) — public discussions help everyone; for private deployment and custom development, see [Contact](#contact) below.

## Contact

- WeChat: `yang_lin_bo` (note: `go-wind-admin`)
- Juejin column: [go-wind-admin](https://juejin.cn/column/7541283508041826367)

## Acknowledgements

[![JetBrains](https://resources.jetbrains.com/storage/products/company/brand/logos/jb_beam.svg)](https://jb.gg/OpenSource)

Thanks to JetBrains for providing free GoLand & WebStorm open-source licenses.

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

**"Swift as the wind."** — Sun Tzu, *The Art of War* (「其疾如风」)

</div>
