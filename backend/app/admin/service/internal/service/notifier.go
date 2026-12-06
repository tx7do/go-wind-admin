package service

import (
	"context"

	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	"go-wind-admin/pkg/mailtext"
)

// Notifier 是业务 service 唯一依赖的通知出口。
//
// 声明在使用方所在的包、由 NotificationService 实现（Go 惯例：接口属于消费者）。
// 业务代码只关心"这是哪个事件、发给谁、正文是什么"，不关心渠道选择与台账。
//
// 契约：投递未成功时同时返回非 nil 的 response（含台账 ID 与 SKIPPED/FAILED 状态）
// 和一个 error；调用方按自己的语境把 error 翻成对外错误码（HTTP 层报 4xx/5xx、
// 后台任务只记日志）。response 用于把台账 ID 带到日志里。
type Notifier interface {
	// SendDirect 直发：调用方已握有投递目标（邮箱地址等），不经用户解析。
	SendDirect(ctx context.Context, req *notificationV1.SendDirectNotificationRequest) (*notificationV1.SendNotificationResponse, error)

	// DispatchToSubscribers 订阅扇出：把一次事件按各租户（及平台自身）的订阅名单
	// 补充投递。无订阅行时是 no-op——扇出永远是默认投递之外的增量，不该也没有
	// 能力替代调用方自己的投递。
	DispatchToSubscribers(ctx context.Context, eventType notificationV1.EventType, title, content string, relatedId int64)

	// DispatchToSubscribersLocalized 本地化变体：正文由 render 按收件人语言逐人生成
	// （INTERNAL 渠道逐用户查偏好语言；EMAIL/WEBHOOK 无收件人身份，按中文渲染一份）。
	// 事件生产方握有按 locale 渲染文案的能力时优先用这个变体（监控告警的双语文案表）。
	DispatchToSubscribersLocalized(ctx context.Context, eventType notificationV1.EventType, relatedId int64, render func(locale mailtext.Locale) (title, content string))
}

// QuotaRejectionNotifier 配额硬限被拒的即时通知缝（QUOTA_EXCEEDED 的第二触发点，
// 与水位扫描的每日提前告警互补）。调用点在请求路径上（用户创建/文件上传被拒的
// return 之前），实现方自己保证冷却与异步——调用方的一秒都不能等。
// 由 NotificationService 实现（nil 时调用方静默跳过，拒绝响应不受影响）。
type QuotaRejectionNotifier interface {
	NotifyQuotaRejectedAsync(ctx context.Context, tenantID int64, quotaType string, limit, current int64)
}
