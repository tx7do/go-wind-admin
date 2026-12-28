package server

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/netutil"
	bConfig "github.com/tx7do/kratos-bootstrap/config"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	auditconf "go-wind-admin/api/gen/go/conf/v1"
	"go-wind-admin/pkg/audit"
	"go-wind-admin/pkg/task"
)

// 审计日志异步化（docs/audit-log-producer-design.md「写入是同步形态」的落地）：
// rest 中间件的审计回调先把 DTO 以 protojson 形态入队（asynq），消费侧解回 DTO
// 后落对应审计表。语义三要素：
//  1. at-least-once：asynq MaxRetry(3)，消费侧落库成功但 ack 失败的极小概率重复
//     被接受（审计场景宁可重复不可丢失）；
//  2. 回退：入队失败或 asynq 未配置（enqueuer 为 nil）时回退同步落库——宁可慢不可丢，
//     小负载部署不配 asynq 时行为与改造前完全一致；
//  3. 事件时间：payload 携带 producer 侧 OccurredAt，api/login 两类消费时覆写
//     DTO.CreatedAt（其 repo honor 非空 CreatedAt），其余三类保持落库时间语义。

// auditLogEnqueuer 审计入队所需的最小能力（*service.TaskService 天然实现）。
type auditLogEnqueuer interface {
	NewTask(typeName string, msg any, opts ...asynq.Option) error
}

// enqueueAuditLog 把一条审计 DTO 入队：protojson.Marshal → map 装载 → asynq。
// 入队失败返回错误，由调用方决定回退策略。
func enqueueAuditLog(ctx context.Context, enqueuer auditLogEnqueuer, kind string, dto proto.Message, occurredAt time.Time) error {
	if enqueuer == nil {
		return fmt.Errorf("audit log enqueuer is not configured")
	}
	raw, err := protojson.Marshal(dto)
	if err != nil {
		return fmt.Errorf("protojson marshal %s audit log failed: %w", kind, err)
	}
	data := map[string]any{}
	if err = json.Unmarshal(raw, &data); err != nil {
		return fmt.Errorf("decode %s audit log json failed: %w", kind, err)
	}
	payload := &task.AuditLogWriteTaskData{
		Kind:       kind,
		OccurredAt: occurredAt.Format(time.RFC3339Nano),
		Data:       data,
	}
	if err = enqueuer.NewTask(task.AuditLogWriteTaskType, payload,
		asynq.MaxRetry(3), asynq.Timeout(30*time.Second)); err != nil {
		return fmt.Errorf("enqueue %s audit log failed: %w", kind, err)
	}
	return nil
}

// auditLogSyncFallback 入队失败时的统一告警（回退动作由调用方的同步落库闭包承担）。
func auditLogSyncFallback(ctx context.Context, log fallbackLogger, kind string, err error) {
	if log != nil {
		log.Warnf(ctx, "audit log [%s] enqueue failed, falling back to sync write: %s", kind, err.Error())
	}
}

// writeAuditLog 六类审计统一的落库入口。
//   - 同步模式（enqueuer 为空，默认）：直接落库，零告警噪音——admin 负载低，
//     同步省去 asynq 队列的全部故障面（死信/重投/积压），行落库即时可见；
//   - 异步模式（enqueuer 非空，需配置 server.audit.async_write=true）：先经
//     asynq 入队（at-least-once），入队失败告警并回退同步——宁可慢不可丢。
//
// 两条路径的落库均使用脱离请求 ctx 的审计专用 ctx（见 auditSyncWriteCtx）。
func writeAuditLog(ctx context.Context, enqueuer auditLogEnqueuer, log fallbackLogger, kind string, dto proto.Message, occurredAt time.Time, syncWrite func(context.Context) error) error {
	if enqueuer == nil {
		return syncWrite(auditSyncWriteCtx())
	}
	if err := enqueueAuditLog(ctx, enqueuer, kind, dto, occurredAt); err != nil {
		auditLogSyncFallback(ctx, log, kind, err)
		return syncWrite(auditSyncWriteCtx())
	}
	return nil
}

// AuditConfigProto 注册进 kratos-bootstrap 引导装载的审计配置载体：指针注入，
// LoadBootstrapConfig 的 Scan 原地回填（yaml 键位 server.audit）。经
// RegisterConfig 正规通道=与 conf.Bootstrap 同一装载面（本地配置目录与远程
// 配置源通吃），替代任何手读 yaml / 环境变量的旁路。
var AuditConfigProto = &auditconf.AuditConfig{}

// TrustedProxiesProto 注册进 kratos-bootstrap 引导装载的可信代理网段配置
// 载体（yaml 键位 trusted_proxies，configs/trusted_proxies.yaml）。同一
// RegisterConfig 正规通道；原 GOWIND_TRUSTED_PROXIES 环境变量已废弃。
var TrustedProxiesProto = &auditconf.TrustedProxiesConfig{}

// RegisterAuditBootstrapConfig 把审计配置注册进 kratos-bootstrap config 包。
// 必须在 bootstrap.RunApp 之前调用（RunApp 内部的 LoadBootstrapConfig 会
// Scan 全部已注册配置）；重复调用被 RegisterConfig 去重，幂等安全。
func RegisterAuditBootstrapConfig() {
	bConfig.RegisterConfig(AuditConfigProto)
}

// RegisterTrustedProxiesBootstrapConfig 把可信代理网段配置注册进引导装载，
// 时序与幂等语义同 RegisterAuditBootstrapConfig。
func RegisterTrustedProxiesBootstrapConfig() {
	bConfig.RegisterConfig(TrustedProxiesProto)
}

// applyTrustedProxiesFromBootstrap 把引导装载回填的可信代理网段应用到
// netutil——审计真实 IP 与登录限流的取值依据。在服务器构造期调用
// （此时 LoadBootstrapConfig 已完成，早于任何请求服务）。
func ApplyTrustedProxiesFromBootstrap() {
	netutil.SetTrustedProxies(TrustedProxiesProto.GetTrustedProxies().GetCidrs())
}

// auditSyncWriteCtx 构造与异步消费者（audit_log_write_handler.go）相同的落库
// 不变量：SystemContext + 防递归 SinkKey。刻意脱离请求 ctx——同步回退发生在
// 请求收尾的边缘，客户端此刻断开（context canceled）不应连带丢掉这条审计
// （历史事故：2026-12-24 stderr 两条 "insert api audit log failed: context
// canceled" 即此因，回退落库沿用请求 ctx 所致）。
func auditSyncWriteCtx() context.Context {
	return viewer.WithSystemContext(context.WithValue(context.Background(), audit.SinkKey(), true))
}

// fallbackLogger 生产者回退告警所需的最小日志面（bLogger.Helper 满足）。
type fallbackLogger interface {
	Warnf(ctx context.Context, format string, args ...any)
}
