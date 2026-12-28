# 后端项目部署

> **执行目录约定**：本文所有相对路径命令（`./scripts/...`、`make ...`、`docker compose ...`、`gow ...`）
> 一律在 **`backend/` 目录**下执行——仓库根目录没有 Makefile，脚本也不在根目录。

- 所有的Docker配置文件都在`backend`目录下。
- 所有的部署脚本都在`backend/scripts`目录下。

> 详细的脚本使用说明请参考：[scripts/README.md](../backend/scripts/README.md)

Shell脚本需要赋予执行权限（`scripts/` 下含多级子目录，`**` 在多数 shell 里不会递归，用 `find`）：

```bash
cd backend
find ./scripts -name '*.sh' -exec chmod +x {} +
```

## 初始化操作系统环境

在我们拿到服务器后，首先要做的就是初始化操作系统环境。我们需要安装一些必要的工具和软件包。

> 推荐使用项目提供的一键安装脚本，详见 [环境准备脚本](../backend/scripts/env/)

### Linux / macOS

**生产环境：**

```bash
./scripts/env/install_unix_prod.sh
```

**开发环境：**

```bash
./scripts/env/install_unix_dev.sh
```

### Windows（PowerShell 管理员）

```powershell
.\scripts\env\install_windows_dev.ps1
```

> 脚本用 `$MyInvocation` 解析自身所在目录来加载 `scripts/env/lib/*.ps1`（见 `install_windows_dev.ps1:13`），
> 因此**在哪个目录调用都一样**——从 `backend/` 用上面的相对路径，或从仓库根目录用
> `powershell -ExecutionPolicy Bypass -File backend\scripts\env\install_windows_dev.ps1`
> （[windows-startup-guide.md](./windows-startup-guide.md) 的方式）都成立。

## Docker 两种部署模式

部署项目有两种方法：

1. **完整模式**：三方中间件和微服务都运行在Docker之下；
2. **依赖模式（推荐开发）**：三方中间件运行在Docker下，微服务在本地IDE运行调试。

### 1. 完整模式（三方中间件 + 微服务都在 Docker 下）

**Linux / macOS：**

```bash
./scripts/docker/full_deploy.sh
```

**Windows (PowerShell)：**

```powershell
.\scripts\docker\full_deploy.ps1
```

### 2. 依赖模式（仅启动三方中间件，微服务本地运行）

**Linux / macOS：**

```bash
./scripts/docker/libs_only.sh
```

**Windows (PowerShell)：**

```powershell
.\scripts\docker\libs_only.ps1
```

然后本地运行后端服务：

```bash
gow run admin
```

### 3. PM2 进程管理（生产环境物理机部署）

```bash
./scripts/deploy/pm2_service.sh
```

## SSE 反向代理网关（可选）

SSE 推送链路在生产拓扑中由一个独立的 nginx 反向代理网关承载，把 `/events` 透传至后端 admin-service 的 SSE transport（默认 `7789`）。该网关不随 docker-compose 启动，需单独构建与运行。

构建镜像并运行容器：

```bash
bash scripts/deploy/sse/build-local-docker-image.sh

# 先查出网络的真名（见下），再用它启动
docker network ls --filter name=app-tier
docker run -d -p 8013:8080 --network <上面查到的网络名> --name sse-gateway-local sse-gateway-local
```

说明：

- 网关必须与 admin-service 共处同一 Docker 网络才能访问后端。
- **`--network app-tier` 不能照抄**：`backend/docker-compose.yaml:1-3` 只声明了
  `networks: app-tier: {driver: bridge}`，没写 `name:`，所以 Compose 建出的真实网络名带项目名前缀
  （默认项目名取 compose 文件所在目录名，即形如 `<目录名>_app-tier`；用了 `-p` / `COMPOSE_PROJECT_NAME`
  则是另一个前缀）。**具体名字无法凭文档断定，用 `docker network ls --filter name=app-tier` 现场查**。
  想钉死成 `app-tier`，在 compose 的该网络下加一行 `name: app-tier` 后 `docker compose up -d` 重建。
  同样的照抄问题也存在于 `scripts/deploy/sse/build-local-docker-image.sh` 结尾打印的示例命令里
  （脚本只是 echo 一个 sample，不代为执行），以本节为准。
- 配置文件 `scripts/deploy/sse/nginx.conf` 已针对 SSE 关闭 gzip 与一切代理缓冲（`proxy_buffering off` / `proxy_cache off` / `proxy_request_buffering off`），并使用 HTTP/1.1 与长连接保活；这些是 SSE 实时性的必要配置，勿随意回退。
- TLS 终止由外层负载均衡负责，与前端静态站点部署一致，网关自身仅监听 HTTP。
- 独立部署时如后端地址变更，需修改 `nginx.conf` 中的 `upstream`。

## 生产环境密钥配置

后端 JWT 签名密钥支持通过环境变量注入，优先级高于 `configs/auth.yaml`：

| 环境变量 | 用途 |
|---------|------|
| `GWA_AUTH_JWT_PRIVATE_KEY` | 非对称算法（RS256 / ES256 / Ed25519 等）的 PEM 私钥 |
| `GWA_AUTH_JWT_PUBLIC_KEY` | 非对称算法的 PEM 公钥 |
| `GWA_AUTH_JWT_KEY` | 对称算法（HS256 等）的共享密钥 |

`configs/auth.yaml` 内置的是开发示例密钥，生产环境必须通过上述环境变量替换为自有密钥，否则启动时会告警。生成命令：

```bash
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out jwt_private_key.pem
openssl pkey -in jwt_private_key.pem -pubout -out jwt_public_key.pem
```

其余部署期环境变量集中收录于下节「环境变量总表」。

## 环境变量总表（部署期）

全仓环境变量只承载**部署期密钥与部署拓扑对接信息**；业务运维调优参数一律在配置文件
（`configs/*.yaml`，见上文各节）。均为进程**启动时读取一次**，修改后重启生效。

| 变量 | 用途 | 未设置时 | 何时必须 |
|---|---|---|---|
| `GOWIND_CRYPTO_KEY` | 全局 AES-GCM 加密器密钥（AI api_key、通知渠道凭据、MFA secret 等敏感字段落库加密） | 加密功能禁用（敏感字段明文落库，no-op） | 启用敏感字段加密后必须 |
| `GOWIND_PASSWORD_RSA_PRIVATE_KEY` | 口令信封 RSA 私钥（前端加密口令的传输解密，PEM） | 回落内置开发私钥（启动显著告警） | 生产必须 |
| `GWA_AUTH_JWT_PRIVATE_KEY` / `GWA_AUTH_JWT_PUBLIC_KEY` | 非对称算法（RS256 / ES256 / Ed25519）JWT 签名密钥（PEM，见上节） | 回落 `configs/auth.yaml` 开发示例密钥（启动告警） | 生产必须 |
| `GWA_AUTH_JWT_KEY` | 对称算法（HS256 等）JWT 共享密钥（与上二行按所用算法三选一） | 同上 | 对称算法路径必须 |
| `SSO_OIDC_ISSUER` | OIDC Issuer（不带路径，discovery 自动拼 `/.well-known/...`） | SSO 登录整体禁用（登录页按钮隐藏） | 启用 SSO 才需要 |
| `SSO_OIDC_CLIENT_ID` / `SSO_OIDC_CLIENT_SECRET` | OIDC 客户端凭据 | 同上 | 启用 SSO 才需要 |
| `SSO_OIDC_REDIRECT_URL` | IdP 回调地址（指向前端 `/auth/sso/callback`） | 同上 | 启用 SSO 才需要 |
| `SSO_OIDC_SCOPES` | OIDC scope 列表 | 默认 `openid email profile` | 可选 |
| `SSO_AUTO_CREATE` | 取 `true`/`1` 时按邮箱自动预置 SSO 用户 | 不自动建号 | 可选 |
| `SSO_TENANT_CODE` | SSO 用户归属租户 code | 空 = 平台租户（0） | 可选 |
| `NOTIFICATION_WEBHOOK_ALLOW_PRIVATE` | 仅认精确值 `1`：允许 webhook 推送到内网地址（关闭 SSRF 防线） | 默认拒绝内网目标 | 确有内网接收端才开 |
| `TZ` | 进程本地时区（Go 运行时隐式读取） | 按宿主机时区 | 见「时区要求」节 |

**已迁出环境变量**（老部署升级时清理 env 并补对应配置文件，见各节）：

| 旧变量 | 现配置 |
|---|---|
| `GOWIND_TRUSTED_PROXIES` | `configs/trusted_proxies.yaml`（见「客户端真实 IP 与可信代理」节） |
| `AUDIT_ARCHIVE_DIR` / `AUDIT_RETENTION_DAYS` | `configs/ops.yaml` 的 `ops.audit_archive.dir` / `ops.audit_archive.retention_days`（详见 [task_system.md](./task_system.md) 第 5.2 节） |
| `BACKUP_RETENTION_DAYS` | `configs/ops.yaml` 的 `ops.backup.retention_days`（同上文件） |
| `NOTIFICATION_DELIVERY_STALE_MINUTES` / `NOTIFICATION_ARCHIVED_RETENTION_HOURS` | `configs/ops.yaml` 的 `ops.notification.delivery_stale_minutes` / `ops.notification.archived_retention_hours`（详见 [notification_domain_design.md](./notification_domain_design.md)） |

## 客户端真实 IP 与可信代理（configs/trusted_proxies.yaml）

审计日志 / 登录日志记录的客户端 IP、登录限流的 IP 维度，统一由 `netutil.ClientIPFromRequest`
解析。该解析是 **fail-closed** 的（防 XFF 伪造绕过审计与限流）：

- **未配置可信网段**：完全不信任 `X-Forwarded-For` / `X-Real-IP`，一律记录 TCP 直连对端 IP。
  nginx 与后端同机的反代部署会表现为**外网访问日志全记成 `127.0.0.1`**；
  后端直连暴露的部署不受影响，保持不配即可。
- **配置后**：仅当直连对端命中可信代理链时，才从 `X-Forwarded-For` 从右向左逐跳跳过可信代理，
  第一个非可信 IP 即客户端；XFF 为空时采信 `X-Real-IP`。

配置文件 `configs/trusted_proxies.yaml`（顶层 `trusted_proxies` 段）：

```yaml
trusted_proxies:
  # 可信代理网段列表（CIDR 或裸 IP）。反代部署必须配置，否则 XFF 一律不信任。
  # 示例（nginx 与后端同机）：
  cidrs:
    - 127.0.0.1
```

| 部署拓扑 | 建议取值 |
|---|---|
| 后端直连暴露（无反代） | 不配置（默认 fail-closed 即正确） |
| 同机 nginx 反代（本仓默认生产拓扑） | `127.0.0.1` |
| 反代前面还有 CDN / 云 LB | 追加其回源网段，如 `127.0.0.1` 与 CDN 段并列 |

约束：

- 进程**启动时读取一次**，修改后必须重启后端才生效；HTTP（:7788）与 SSE（:7789）是同一进程，一并生效。
- **不要配宽网段**（如 `0.0.0.0/0`、全 RFC1918）：等于重新打开 XFF 伪造门。解析语义里不存在
  "安全的默认内网网段"，内网主机同样是潜在客户端。
- nginx 侧 `X-Real-IP` / `X-Forwarded-For` 透传定式见
  [scripts/deploy/sse/nginx.conf](../backend/scripts/deploy/sse/nginx.conf)（`$proxy_add_x_forwarded_for`），无需改动。
- 验证：配置后从外网登录一次，登录 / 审计日志应记录真实公网 IP，登录限流的 IP 维度同步开始正常计数。

> **沿革（2026-12-28）**：本开关最初为环境变量 `GOWIND_TRUSTED_PROXIES`（逗号分隔网段），
> 已废弃——它不是密钥而是部署拓扑事实，按"密钥走 env、其余走配置"的口径迁入
> `trusted_proxies.yaml`。升级到含本节的版本后，删除旧环境变量并在配置目录补
> `trusted_proxies.yaml` 即可；不迁移的后果=回到"日志全记反代地址"的状态（不会更糟）。

## 时区要求（TZ=Asia/Shanghai）

后端进程的本地时区是**部署契约**，不是可选项。二进制内多处按进程本地时区产出"人类可读"的时间：

- 仪表盘趋势按本地时区分桶（`startOfToday()`）；
- 导出 Excel/CSV 的时间列、智能问数结果表时间单元格、BI 版本快照的 `createdAt` 裸串，均 `In(time.Local)` 格式化；
- asynq 定时任务的 cron 表达式（如审计归档 `30 3 * * *`、配额水位 `0 9 * * *`）按进程本地时区解释。

前端三端展示层统一按 Asia/Shanghai 挂钟渲染（机制层 formatter 固定），与 `TZ=Asia/Shanghai` 的进程口径一致。**部署时必须**：

```yaml
# docker-compose.yaml（已内置）
admin-service:
  environment:
    - TZ=Asia/Shanghai
```

裸机 / systemd / PM2 部署同理：设置系统时区或导出 `TZ=Asia/Shanghai`。若进程跑在 UTC，上述本地挂钟输出会比界面整体早 8 小时（存储与 protojson 的绝对时刻不受影响，只有"挂钟格式化"这一层漂移）。

> PostgreSQL 会话时区（`SHOW timezone`）与列表时间范围筛选的解释相关：结构化过滤器把前端发来的裸串（`created_at__gte=YYYY-MM-DD HH:mm:ss`）原样进 SQL 谓词，按**数据库会话时区**解释。当前部署约定数据库默认 UTC、前端发本地挂钟裸串——两者不一致时筛选窗口会整体偏移，属已知口径（运维配置项，暂不调整）。

## 备份与恢复

平台有两套互补的备份机制，**互不替代**：

| 机制 | 形态 | 说明 |
|---|---|---|
| [`scripts/backup/pg_backup.sh`](../backend/scripts/backup/pg_backup.sh) | pg_dump 物理备份（Docker 容器 / 本地直连双模式），定时全量、默认保留 30 份自动轮换，附恢复操作文档 | 部署侧脚本，cron/计划任务挂载 |
| asynq `backup` 任务 | 应用级逻辑备份：核心表导出 JSON → gzip → 上传对象存储（SeaweedFS）`backups` 桶（日期分层对象） | 调度与机制见 [task_system.md](./task_system.md) 第 5.3 节；当前无自动恢复/演练工具链，桶内对象无生命周期清理（该文档第 10 节） |

**恢复演练**：没有验证过的备份等于没有。任一机制接入后，用一次真实恢复演练闭环
（pg_dump 走其附带恢复文档；JSON 备份目前需手工下载反序列化）。

## 本地开发配置 hosts

如果使用完整模式部署后需要从宿主机访问服务，需修改`hosts`文件（需要管理员权限）：

- Linux：`/etc/hosts`
- MacOS：`/private/etc/hosts`
- Windows：`C:\Windows\System32\drivers\etc\hosts`

增加以下内容——只对应 `docker-compose.yaml` 里**实际存在**的服务（postgres / redis / minio）：

```ini
127.0.0.1 postgres
127.0.0.1 redis
127.0.0.1 minio
```

> **沿革**：此处早期还列过 `consul` 与 `jaeger`，本仓现状没有这两种部署——`docker-compose.yaml` 里
> jaeger 整段（86 行起）是注释掉的，配置与代码里 `grep -i consul` 零命中，注册中心也未接入。
> 若二次开发自行引入 Consul，再按当时的形态补 hosts 与 `registry` 配置（历史坑：`consul` 作主机名会 502，
> 地址要写 `localhost:8500`）。
>
> **推荐做法**：本地开发使用依赖模式（libs_only），配置文件中直接使用`localhost`即可，无需修改 hosts
> （见 [windows-startup-guide.md](./windows-startup-guide.md) 第三步：改的就是 `localhost`）。
>
> **与一键脚本的差异**：`scripts/env/install_windows_dev.ps1` 以管理员运行时写的是**带 `.local` 后缀**的
> 域名（其 50-51 行 `$services = @('postgres','mysql','redis','minio')` + `-DomainSuffix ".local"`，
> 由 `scripts/env/lib/host-utils.ps1:111,119-120` 拼成 `postgres.local` 等），与上面的裸主机名清单不一致；
> 其中 `mysql` 一项当前 compose 也未启用。两种写法各自自洽即可，**不要混用**：走脚本就在配置里写
> `postgres.local`，走本文清单就写 `postgres`，用 `localhost` 则两条都不需要。
