package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/tx7do/kratos-transport/transport/asynq"
	"github.com/tx7do/kratos-transport/transport/sse"

	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	//_ "github.com/tx7do/kratos-bootstrap/config/consul"
	//_ "github.com/tx7do/kratos-bootstrap/config/etcd"
	//_ "github.com/tx7do/kratos-bootstrap/config/kubernetes"
	//_ "github.com/tx7do/kratos-bootstrap/config/nacos"
	//_ "github.com/tx7do/kratos-bootstrap/config/polaris"

	//_ "github.com/tx7do/kratos-bootstrap/logger/aliyun"
	//_ "github.com/tx7do/kratos-bootstrap/logger/fluent"
	//_ "github.com/tx7do/kratos-bootstrap/logger/logrus"
	//_ "github.com/tx7do/kratos-bootstrap/logger/tencent"
	//_ "github.com/tx7do/kratos-bootstrap/logger/zap"
	//_ "github.com/tx7do/kratos-bootstrap/logger/zerolog"

	//_ "github.com/tx7do/kratos-bootstrap/registry/consul"
	//_ "github.com/tx7do/kratos-bootstrap/registry/etcd"
	//_ "github.com/tx7do/kratos-bootstrap/registry/eureka"
	//_ "github.com/tx7do/kratos-bootstrap/registry/kubernetes"
	//_ "github.com/tx7do/kratos-bootstrap/registry/nacos"
	//_ "github.com/tx7do/kratos-bootstrap/registry/polaris"
	//_ "github.com/tx7do/kratos-bootstrap/registry/servicecomb"
	//_ "github.com/tx7do/kratos-bootstrap/registry/zookeeper"

	//_ "github.com/tx7do/kratos-bootstrap/tracer"

	appCrypto "github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/netutil"
	"go-wind-admin/app/admin/service/internal/server"
	"go-wind-admin/pkg/opsconf"
	"go-wind-admin/pkg/passwordcrypto"
	"go-wind-admin/pkg/serviceid"
)

var version = "1.0.0"

// go build -ldflags "-X main.version=x.y.z"

func newApp(
	ctx *bootstrap.Context,
	hs *http.Server,
	as *asynq.Server,
	ss *sse.Server,
) *kratos.App {
	// asynq / sse 在配置缺失时返回 nil（typed-nil）。
	// kratos 的 app.Run() 会对每个 server 调 Start()/Stop()，
	// 把 typed-nil 指针当作 transport.Server 解引用会 panic。
	// 因此这里跳过未配置的服务器，使"未配置 asynq/SSE"的部署能正常启动。
	servers := []transport.Server{hs}
	if as != nil {
		servers = append(servers, as)
	}
	if ss != nil {
		servers = append(servers, ss)
	}
	return bootstrap.NewApp(ctx, servers...)
}

func runApp() error {
	// 初始化全局加密器（供仓储层对敏感字段做 AES-GCM 加密：AI api_key、通知渠道
	// 密码/密钥、MFA TOTP secret、渠道 settings 敏感项）。
	// 通过环境变量 GOWIND_CRYPTO_KEY 提供密钥；未设置时加密功能禁用（no-op）。
	// 注意：task payload 目前不经此加密（EncryptPayload 无调用方）——通知投递载荷中的
	// 一次性验证码会在 Redis 队列内明文停留至投递完成，取舍见 pkg/task/notification_dispatch.go。
	initGlobalEncryptorFromEnv()
	// 可信代理链（P2 修复）：审计 IP 与登录限流取真实客户端 IP 的依据。
	// 未配置 GOWIND_TRUSTED_PROXIES 时 XFF 一律不信任（直连部署防伪造）。
	netutil.SetTrustedProxiesFromEnvVar("GOWIND_TRUSTED_PROXIES")
	// P3 加固：口令信封私钥若仍是内置开发对，打显著启动告警——
	// 任何持有本仓源码者可解密口令信封。生产必须 env 覆盖。
	if passwordcrypto.UsingDevPrivateKey() {
		slog.Warn("⚠️ GOWIND_PASSWORD_RSA_PRIVATE_KEY 未配置，口令传输解密仍在使用内置开发私钥，生产环境必须替换")
	}

	ctx := bootstrap.NewContext(
		context.Background(),
		&conf.AppInfo{
			Project: serviceid.ProjectName,
			AppId:   serviceid.AdminService,
			Version: version,
		},
	)
	// 审计配置 + 可信代理网段 + 业务运维调优参数注册进引导装载
	// （LoadBootstrapConfig 的 Scan 会回填 audit.async_write、trusted_proxies.cidrs
	// 与 ops.* 各旋钮），必须在 RunApp 之前。
	server.RegisterAuditBootstrapConfig()
	server.RegisterTrustedProxiesBootstrapConfig()
	opsconf.Register()
	return bootstrap.RunApp(ctx, initApp)
}

// initGlobalEncryptorFromEnv 从环境变量读取加密密钥并初始化全局加密器。
func initGlobalEncryptorFromEnv() {
	key := os.Getenv("GOWIND_CRYPTO_KEY")
	if key == "" {
		bLogger.GetLogger().Warn(context.Background(), "GOWIND_CRYPTO_KEY not set, global encryption disabled (payloads stored in plaintext)")
		return
	}
	if err := appCrypto.InitGlobalEncryptor(key, true); err != nil {
		bLogger.GetLogger().Error(context.Background(), fmt.Sprintf("init global encryptor failed, encryption disabled: %v", err))
	}
}

func main() {
	if err := runApp(); err != nil {
		panic(err)
	}
}
