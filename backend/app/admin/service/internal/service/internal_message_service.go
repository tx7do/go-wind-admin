package service

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/hibiken/asynq"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/aggregator"
	"github.com/tx7do/go-utils/id"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/kratos-transport/transport/sse"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-admin/app/admin/service/internal/data"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-admin/api/gen/go/internal_message/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"

	"go-wind-admin/pkg/mailtext"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/sseevent"
	"go-wind-admin/pkg/task"
)

// TaskEnqueuer 投递一次性 asynq 任务的接口。
// 由 TaskService 实现（其 TaskScheduler 在 asynq 配置时非 nil），
// 未配置 asynq 时 InternalMessageService.taskEnqueuer 为 nil，广播回退到 goroutine。
type TaskEnqueuer interface {
	NewTask(typeName string, msg any, opts ...asynq.Option) error
}

const (
	// defaultBroadcastTimeout 全员广播 fan-out 的总超时。
	// 脱离请求的 HTTP ctx 后由该超时兜底，避免广播 goroutine 因个别慢操作无限期挂起。
	defaultBroadcastTimeout = 5 * time.Minute

	// broadcastUserPageSize 全员广播时按页拉取用户的页大小。
	// 不用 NoPaging 全量拉取，避免用户量大时把全表用户一次性读进内存。
	broadcastUserPageSize uint32 = 1000
)

type InternalMessagePublisher interface {
	Publish(ctx context.Context, streamId sse.StreamID, event *sse.Event)
	// TryPublish 非阻塞推送：流不存在或缓冲已满时立即返回 false，不阻塞调用方。
	// 用于消息广播，避免某个慢客户端的 SSE 流缓冲塞满时卡住整个广播 fan-out。
	TryPublish(ctx context.Context, streamId sse.StreamID, event *sse.Event) bool
}

// noopInternalMessagePublisher 是 InternalMessagePublisher 的空操作实现。
// 当 SSE 服务未配置时（NewSseServer 返回 nil，不会调用 RegisterInternalMessagePublisher），
// 用它作为默认值，避免 sendNotification 解引用 nil 接口导致 panic。
// 此时站内信仍会落库，只是不通过 SSE 实时推送。
type noopInternalMessagePublisher struct{}

func (noopInternalMessagePublisher) Publish(_ context.Context, _ sse.StreamID, _ *sse.Event) {}

func (noopInternalMessagePublisher) TryPublish(_ context.Context, _ sse.StreamID, _ *sse.Event) bool {
	return false
}

type InternalMessageService struct {
	adminV1.InternalMessageServiceHTTPServer

	log *bLogger.Helper

	internalMessageRepo          *data.InternalMessageRepo
	internalMessageCategoryRepo  *data.InternalMessageCategoryRepo
	internalMessageRecipientRepo *data.InternalMessageRecipientRepo
	userRepo                     data.UserRepo
	// notificationPreferenceRepo 收件人的通知偏好（静音时段/分类退订）。
	// 可为 nil（旧测试装配/未接线）：nil 时偏好全部跳过，行为与 P3 之前一致。
	notificationPreferenceRepo *data.NotificationPreferenceRepo

	internalMessagePublisher InternalMessagePublisher
	taskEnqueuer             TaskEnqueuer
	notifier                 Notifier
	authenticator            *data.Authenticator
	clientType               authenticationV1.ClientType
}

// unwiredNotifier 是 Notifier 的未装配占位实现。
//
// 与 noopInternalMessagePublisher 相反，这里不能静默返回成功：站内信一旦改走缝，
// 缝没接上就等于消息凭空消失且无痕迹。返回 error 让既有的 per-recipient 日志与
// failCount 把它暴露出来——装配漏注册时表现为发送日志里一行明确原因。
type unwiredNotifier struct{}

func (unwiredNotifier) SendDirect(_ context.Context, _ *notificationV1.SendDirectNotificationRequest) (*notificationV1.SendNotificationResponse, error) {
	return nil, errors.New("notifier is not wired: internal message cannot be delivered through the notification domain")
}

func (unwiredNotifier) DispatchToSubscribers(_ context.Context, _ notificationV1.EventType, _, _ string, _ int64) {
	// 与 SendDirect 不同，这里刻意静默 no-op：扇出是默认投递之外的增量，装配缺失
	// 只该少发补充名单，不能让事件生产方的主投递路径因此报错。
}

func (unwiredNotifier) DispatchToSubscribersLocalized(_ context.Context, _ notificationV1.EventType, _ int64, _ func(mailtext.Locale) (string, string)) {
	// 同上：静默 no-op，理由见 DispatchToSubscribers。
}

func NewInternalMessageService(
	ctx *bootstrap.Context,
	internalMessageRepo *data.InternalMessageRepo,
	internalMessageCategoryRepo *data.InternalMessageCategoryRepo,
	internalMessageRecipientRepo *data.InternalMessageRecipientRepo,
	userRepo data.UserRepo,
	notificationPreferenceRepo *data.NotificationPreferenceRepo,
	authenticator *data.Authenticator,
	clientType authenticationV1.ClientType,
) *InternalMessageService {
	return &InternalMessageService{
		log:                          ctx.NewLoggerHelper("internal-message/service/admin-service"),
		internalMessageRepo:          internalMessageRepo,
		internalMessageCategoryRepo:  internalMessageCategoryRepo,
		internalMessageRecipientRepo: internalMessageRecipientRepo,
		userRepo:                     userRepo,
		notificationPreferenceRepo:   notificationPreferenceRepo,
		authenticator:                authenticator,
		clientType:                   clientType,
		// 默认空操作发布者：SSE 未配置时不 panic；配置后由 RegisterInternalMessagePublisher 覆盖
		internalMessagePublisher: noopInternalMessagePublisher{},
		// taskEnqueuer 默认 nil：asynq 未配置时广播回退到 goroutine；
		// 配置后由 RegisterTaskEnqueuer 覆盖
		taskEnqueuer: nil,
		// notifier 默认"未装配"实现（一律报错）：装配后由 RegisterNotifier 换成 NotificationService
		notifier: unwiredNotifier{},
	}
}

func (s *InternalMessageService) RegisterInternalMessagePublisher(internalMessagePublisher InternalMessagePublisher) {
	s.internalMessagePublisher = internalMessagePublisher
}

// RegisterNotifier 注入通知域的投递出口。
// 与 RegisterInternalMessagePublisher 同模式：构造期给占位实现，装配期换成真身，
// 因为 NotificationService 与 InternalMessageService 互为依赖（前者经 Registry 调后者的
// 渠道实现，后者经 Notifier 走前者的缝），谁都不能作为后者的构造参数。
func (s *InternalMessageService) RegisterNotifier(notifier Notifier) {
	s.notifier = notifier
}

// RegisterTaskEnqueuer 注入 asynq 任务入队能力。
// 在 NewAsynqServer 中由 asynq_server.go 调用（与 RegisterInternalMessagePublisher 同模式）。
func (s *InternalMessageService) RegisterTaskEnqueuer(enqueuer TaskEnqueuer) {
	s.taskEnqueuer = enqueuer
}

func (s *InternalMessageService) HandleAuthorize(r *http.Request, token string) error {
	//s.log.Debugf(context.Background(), "authorizing token: %s", token)
	//s.log.Debugf(context.Background(), "authorizing token HEADER: %s", req.Header.Get("Authorization"))

	resp, err := s.authenticator.Authenticate(context.Background(), &authenticationV1.ValidateTokenRequest{
		ClientType:    s.clientType,
		Token:         token,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	if err != nil {
		s.log.Errorf(context.Background(), "token authentication failed: %s", err)
		return err
	}

	if resp.GetIsBlocked() {
		s.log.Warnf(context.Background(), "token is blocked: %s", token)
		return authenticationV1.ErrorForbidden("token is blocked")
	}
	if !resp.GetIsValid() {
		s.log.Warnf(context.Background(), "token is invalid: %s", token)
		return authenticationV1.ErrorUnauthorized("invalid token")
	}

	// 越权校验：streamID 已从 access token 改为 userId，必须保证订阅者只能订阅自己的流，
	// 否则用户 A 可通过 ?stream=<userB_id> 收到 B 的站内信通知。
	// （此前 streamID 即 token 字符串、不可伪造，无需此校验。）
	tokenUserId := resp.GetPayload().GetUserId()
	streamParam := r.URL.Query().Get("stream")
	if streamParam == "" {
		return authenticationV1.ErrorForbidden("stream user mismatch")
	}
	streamUserId, err := strconv.ParseInt(streamParam, 10, 64)
	if err != nil {
		return authenticationV1.ErrorForbidden("stream user mismatch")
	}
	if streamUserId != tokenUserId {
		s.log.Warnf(context.Background(), "stream user mismatch: token uid=%d, stream uid=%d", tokenUserId, streamUserId)
		return authenticationV1.ErrorForbidden("stream user mismatch")
	}

	s.log.Debugf(context.Background(), "token authenticated successfully, userId: [%d]", tokenUserId)

	return nil
}

func (s *InternalMessageService) HandleSubscribe(streamID sse.StreamID, _ *sse.Subscriber) {
	s.log.Infof(context.Background(), "subscriber [%s] connected", streamID)
}

func (s *InternalMessageService) extractRelationIDs(
	messages []*internalMessageV1.InternalMessage,
	categorySet aggregator.ResourceMap[int64, *internalMessageV1.InternalMessageCategory],
) {
	for _, p := range messages {
		if p.GetCategoryId() > 0 {
			categorySet[p.GetCategoryId()] = nil
		}
	}
}

func (s *InternalMessageService) fetchRelationInfo(
	ctx context.Context,
	categorySet aggregator.ResourceMap[int64, *internalMessageV1.InternalMessageCategory],
) error {
	if len(categorySet) > 0 {
		categoryIds := make([]int64, 0, len(categorySet))
		for i := range categorySet {
			categoryIds = append(categoryIds, i)
		}

		categories, err := s.internalMessageCategoryRepo.ListCategoriesByIds(ctx, categoryIds)
		if err != nil {
			s.log.Errorf(context.Background(), "query internal message category err: %v", err)
			return err
		}

		for _, g := range categories {
			categorySet[g.GetId()] = g
		}
	}

	return nil
}

func (s *InternalMessageService) bindRelations(
	messages []*internalMessageV1.InternalMessage,
	categorySet aggregator.ResourceMap[int64, *internalMessageV1.InternalMessageCategory],
) {
	aggregator.Populate(
		messages,
		categorySet,
		func(ou *internalMessageV1.InternalMessage) int64 { return ou.GetCategoryId() },
		func(ou *internalMessageV1.InternalMessage, c *internalMessageV1.InternalMessageCategory) {
			ou.CategoryName = c.Name
		},
	)
}

func (s *InternalMessageService) enrichRelations(ctx context.Context, messages []*internalMessageV1.InternalMessage) error {
	var categorySet = make(aggregator.ResourceMap[int64, *internalMessageV1.InternalMessageCategory])
	s.extractRelationIDs(messages, categorySet)
	if err := s.fetchRelationInfo(ctx, categorySet); err != nil {
		return err
	}
	s.bindRelations(messages, categorySet)
	return nil
}

// requireMessageParty 单条消息的对象级授权：管理员、发送者放行；allowRecipient 时收件人也放行
// （收件箱详情页要读消息本体）。
func (s *InternalMessageService) requireMessageParty(ctx context.Context, messageID int64, allowRecipient bool) error {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return err
	}
	if operator.GetIsPlatformAdmin() || operator.GetIsTenantAdmin() {
		return nil
	}

	userID := operator.GetUserId()
	if allowRecipient {
		rows, err := s.internalMessageRecipientRepo.IdsByMessageAndRecipients(ctx, messageID, []int64{userID})
		if err != nil {
			return err
		}
		if len(rows) > 0 {
			return nil
		}
	}

	message, err := s.internalMessageRepo.Get(ctx, &internalMessageV1.GetInternalMessageRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: messageID},
	})
	if err != nil {
		return err
	}
	if message.GetCreatedBy() == userID {
		return nil
	}

	return adminV1.ErrorForbidden("message [%d] is not accessible to this user", messageID)
}

func (s *InternalMessageService) ListMessage(ctx context.Context, req *paginationV1.PagingRequest) (*internalMessageV1.ListInternalMessageResponse, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "internal message management"); err != nil {
		return nil, err
	}

	resp, err := s.internalMessageRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	_ = s.enrichRelations(ctx, resp.Items)

	return resp, nil
}

func (s *InternalMessageService) GetMessage(ctx context.Context, req *internalMessageV1.GetInternalMessageRequest) (*internalMessageV1.InternalMessage, error) {
	if err := s.requireMessageParty(ctx, req.GetId(), true); err != nil {
		return nil, err
	}

	resp, err := s.internalMessageRepo.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	fakeItems := []*internalMessageV1.InternalMessage{resp}
	_ = s.enrichRelations(ctx, fakeItems)

	return resp, nil
}

func (s *InternalMessageService) CreateMessage(ctx context.Context, req *internalMessageV1.CreateInternalMessageRequest) (*emptypb.Empty, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "internal message management"); err != nil {
		return nil, err
	}

	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	if _, err = s.internalMessageRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *InternalMessageService) UpdateMessage(ctx context.Context, req *internalMessageV1.UpdateInternalMessageRequest) (*emptypb.Empty, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "internal message management"); err != nil {
		return nil, err
	}

	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(req.GetId())

	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	if err = s.internalMessageRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *InternalMessageService) DeleteMessage(ctx context.Context, req *internalMessageV1.DeleteInternalMessageRequest) (*emptypb.Empty, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "internal message management"); err != nil {
		return nil, err
	}

	// 消息本体与收件记录同事务级联删除，避免留下孤儿收件行（收件箱出现无标题幽灵记录）。
	if err := s.internalMessageRecipientRepo.DeleteMessageWithRecipients(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// RevokeMessage 撤销某条消息
func (s *InternalMessageService) RevokeMessage(ctx context.Context, req *internalMessageV1.RevokeMessageRequest) (*emptypb.Empty, error) {
	if err := s.requireMessageParty(ctx, req.GetMessageId(), false); err != nil {
		return nil, err
	}

	// 消息本体删除与收件人撤销收在同一个事务里执行，避免半成功留下幽灵收件记录。
	if err := s.internalMessageRecipientRepo.RevokeMessageWithMessage(ctx, req); err != nil {
		s.log.Errorf(ctx, "revoke internal message failed: [%d][%d] %s", req.GetMessageId(), req.GetUserId(), err)
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// SendMessage 发送消息（HTTP 入口，仅限管理员）
func (s *InternalMessageService) SendMessage(ctx context.Context, req *internalMessageV1.SendMessageRequest) (*internalMessageV1.SendMessageResponse, error) {
	if err := requireTenantOrPlatformAdmin(ctx, s.log, "internal message management"); err != nil {
		return nil, err
	}

	return s.sendMessage(ctx, req)
}

// sendMessage 落库并投递。服务端内部的通知（审批流、超时提醒）直接走这里：
// 它们的操作人是触发审批的普通用户或系统，不受管理员限制。
func (s *InternalMessageService) sendMessage(ctx context.Context, req *internalMessageV1.SendMessageRequest) (*internalMessageV1.SendMessageResponse, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()

	var msg *internalMessageV1.InternalMessage
	if msg, err = s.internalMessageRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:      req.Title,
			Content:    trans.Ptr(req.GetContent()),
			Status:     trans.Ptr(internalMessageV1.InternalMessage_PUBLISHED),
			Type:       trans.Ptr(req.GetType()),
			CategoryId: req.CategoryId,
			CreatedBy:  trans.Ptr(operator.GetUserId()),
			CreatedAt:  timeutil.TimeToTimestamppb(&now),
		},
	}); err != nil {
		s.log.Errorf(ctx, "create internal message failed: %s", err)
		return nil, err
	}

	if req.GetTargetAll() {
		// 全员广播：消息本体已落库，fan-out 投递改为 asynq 任务。
		// 进程重启后未完成的投递由 asynq 自动重试（而非旧 goroutine 路径的静默丢失），
		// 重试幂等性由 (message_id, recipient_user_id) 唯一约束 + CreateBulk 的
		// ON CONFLICT DO NOTHING 保证。asynq 未配置时回退到后台 goroutine。
		msgId := msg.GetId()
		senderId := msg.GetCreatedBy()
		title := msg.GetTitle()
		content := msg.GetContent()
		categoryId := msg.GetCategoryId()
		vc, _ := viewer.FromContext(ctx)

		if s.taskEnqueuer != nil {
			if err := s.taskEnqueuer.NewTask(task.BroadcastMessageTaskType, &task.BroadcastMessageTaskData{
				MessageId: msgId,
				TenantId:  operator.GetTenantId(),
			}); err != nil {
				s.log.Errorf(ctx, "enqueue broadcast task for message [%d] failed, falling back to goroutine: %s", msgId, err)
				s.fanoutBroadcastGoroutine(msgId, senderId, categoryId, title, content, vc)
			}
		} else {
			s.fanoutBroadcastGoroutine(msgId, senderId, categoryId, title, content, vc)
		}
	} else {
		// 定向发送：人数少，仍同步执行，但改走通知域的缝——
		// 路由表定渠道（INTERNAL_MESSAGE → INTERNAL），缝落台账 + 调 INTERNAL 渠道落收件行。
		// 部分失败照旧只记日志、不影响 HTTP 结论（收件箱与台账各自留有痕迹）。
		if req.RecipientUserId != nil {
			if err := s.deliverViaNotifier(ctx, msg.GetId(), req.GetRecipientUserId(), operator.GetUserId(), msg.GetTitle(), msg.GetContent()); err != nil {
				s.log.Errorf(ctx, "send message [%d] to user [%d] failed: %s", msg.GetId(), req.GetRecipientUserId(), err)
			}
		} else {
			var failCount int
			for _, uid := range req.TargetUserIds {
				if err := s.deliverViaNotifier(ctx, msg.GetId(), uid, operator.GetUserId(), msg.GetTitle(), msg.GetContent()); err != nil {
					failCount++
				}
			}
			if failCount > 0 {
				s.log.Warnf(ctx, "send message [%d]: %d/%d target users failed", msg.GetId(), failCount, len(req.TargetUserIds))
			}
		}
	}

	return &internalMessageV1.SendMessageResponse{
		MessageId: msg.GetId(),
	}, nil
}

// newMessageRecipient 构造一条收件记录。
// 状态直接写 RECEIVED 并落 received_at：SENT→RECEIVED 的流转本应由客户端确认送达
// （MarkNotificationsStatus），但该接口没有 HTTP 路由也无人调用，若写 SENT，
// 按 status=RECEIVED 过滤的收件箱/未读列表将永远查不到新消息。
//
// tenantId 必须由调用方显式传入，且取的是**收件用户自己的**租户（不是操作人的）：
// 收件箱读取被 go-crud TenantPrivacy 按 viewer 租户过滤，打在别的租户上的收件行
// 对收件人来说是"落了库但永远读不到"，既不报错也不留日志（§2.4-2 的原始成因）。
// 租户上下文下这一列会被 TenantPrivacy 强制覆盖为 viewer 租户，与受众必然同值，
// 所以两条入口都不会因为传参而分叉。
func newMessageRecipient(messageId, recipientUserId, senderUserId, tenantId int64, now *time.Time, title, content string) *internalMessageV1.InternalMessageRecipient {
	return &internalMessageV1.InternalMessageRecipient{
		TenantId:        trans.Ptr(tenantId),
		MessageId:       trans.Ptr(messageId),
		RecipientUserId: trans.Ptr(recipientUserId),
		Status:          trans.Ptr(internalMessageV1.InternalMessageRecipient_RECEIVED),
		ReceivedAt:      timeutil.TimeToTimestamppb(now),
		CreatedBy:       trans.Ptr(senderUserId),
		CreatedAt:       timeutil.TimeToTimestamppb(now),
		Title:           trans.Ptr(title),
		Content:         trans.Ptr(content),
	}
}

// publishNotification 尽力而为地实时推送一条收件记录。
// 站内信以落库为准，推送失败（用户离线、缓冲已满）不影响投递，客户端重连后可从收件箱补取。
//
// data 必须用 protojson 而不是 encoding/json 序列化：后者按结构体 tag 出 snake_case 键
// （message_id / created_at），而三端通知面板读的是与 REST 收件箱同形的 camelCase，
// vue-element 的 handleSseNotification 因此在 `if (!data.messageId) return` 处直接退出——
// 桌面通知与未读计数全不触发且不报错。protojson 另外把 status 输出成枚举名而非 varint。
// （protojson 会在字段间插入随机空白，消费方只能 JSON.parse，不许比对字节。）
func (s *InternalMessageService) publishNotification(ctx context.Context, recipient *internalMessageV1.InternalMessageRecipient) {
	recipientJson, err := protojson.Marshal(recipient)
	if err != nil {
		s.log.Errorf(ctx, "marshal recipient failed, skip sse push: %s", err)
		return
	}

	// streamID 用 userId：同一用户的所有在线设备订阅同一条流，
	// 库的 stream fan-out 会把该事件投递给该流的全部 subscriber，因此只需单次 publish。
	// TryPublish 非阻塞推送：流不存在（用户无在线 SSE 连接）或缓冲已满时立即跳过，
	// 避免慢客户端阻塞发送方。
	streamId := strconv.FormatInt(recipient.GetRecipientUserId(), 10)
	if ok := s.internalMessagePublisher.TryPublish(ctx, sse.StreamID(streamId), &sse.Event{
		ID:    []byte(id.NewGUIDv4(false)),
		Data:  recipientJson,
		Event: []byte(sseevent.Notification),
	}); !ok {
		s.log.Debugf(ctx, "sse try publish skipped (stream not exist or buffer full): user=%d stream=%s", recipient.GetRecipientUserId(), streamId)
	}
}

// deliverViaNotifier 把一个定向收件人交给通知域投递：路由表决定渠道，缝负责台账与
// INTERNAL 渠道的实际落库（见 internal_message_sender.go）。
//
// 站内信自此没有"绕过缝"的第二条单收件人路径——这正是 P1 结束时它还是半吊子的地方：
// 消息发没发过、走的哪个渠道、成没成，此前只在收件箱表里有半个答案。
//
// 不显式传 Channel：让 sys_notification_rules 的 INTERNAL_MESSAGE 一行成为唯一声明处，
// 路由表被绕开时测试会红。
func (s *InternalMessageService) deliverViaNotifier(ctx context.Context, messageId, recipientUserId, operatorUserId int64, title, content string) error {
	// Target 是收件用户 ID 的十进制字符串：缝要求调用方自己给出投递目标，
	// INTERNAL 渠道的"地址"就是这个人（台账里与脱敏邮箱并列时保持可读）。
	target := strconv.FormatInt(recipientUserId, 10)

	resp, err := s.notifier.SendDirect(ctx, &notificationV1.SendDirectNotificationRequest{
		EventType:       notificationV1.EventType_INTERNAL_MESSAGE,
		Target:          target,
		Title:           title,
		Content:         content,
		RecipientUserId: trans.Ptr(recipientUserId),
		OperatorUserId:  trans.Ptr(operatorUserId),
		RelatedId:       trans.Ptr(messageId),
	})
	if err != nil {
		s.log.Errorf(ctx, "deliver message [%d] to user [%d] via notification domain failed (delivery=%d): %s",
			messageId, recipientUserId, resp.GetDeliveryId(), err)
	}

	return err
}

// sendNotification 单个收件人：落库 + 实时推送。这是 INTERNAL 渠道的投递内核，
// 由 InternalMessageSender 经缝调用（全员广播的批量形态见 executeBroadcast）。
func (s *InternalMessageService) sendNotification(ctx context.Context, messageId, recipientUserId, senderUserId int64, now *time.Time, title, content string) error {
	recipient := newMessageRecipient(messageId, recipientUserId, senderUserId, s.recipientTenantID(ctx, recipientUserId), now, title, content)

	var err error
	var entity *internalMessageV1.InternalMessageRecipient
	if entity, err = s.internalMessageRecipientRepo.Create(ctx, recipient); err != nil {
		s.log.Errorf(ctx, "send message failed, send to user failed, %s", err)
		return err
	}
	recipient.Id = entity.Id

	// 静音时段只抑制实时推送（DND）：收件行已落库，用户打开收件箱仍能看到。
	// 偏好查询失败按"无偏好"放行推送——fail-open 只影响即时性，不影响可靠性。
	if s.userInQuietWindow(ctx, recipientUserId, *now) {
		s.log.Debugf(ctx, "directed notification to user [%d] suppressed by quiet hours (message %d)", recipientUserId, messageId)
	} else {
		s.publishNotification(ctx, recipient)
	}

	return nil
}

// userInQuietWindow 判定用户当前是否处于其静音时段内。
// 偏好仓储未接线/查询失败/用户未配置 → false（不过抑制）。
func (s *InternalMessageService) userInQuietWindow(ctx context.Context, userID int64, now time.Time) bool {
	if s.notificationPreferenceRepo == nil {
		return false
	}
	pref, err := s.notificationPreferenceRepo.GetByUserID(ctx, userID)
	if err != nil {
		s.log.Errorf(ctx, "query notification preference for user [%d] failed, push suppression skipped: %s", userID, err)
		return false
	}
	return inQuietWindow(pref, now)
}

// recipientTenantID 查收件用户自己的租户，用于给收件行打标（定向路径；广播路径的受众
// 已经带着这个字段，见 executeBroadcast）。
//
// 查不到就回退 ctx viewer 的租户并留下 error：跨租户定向（租户 A 的收件人在 B，读取被
// 隐私层挡掉）与"DTO 没带 tenant_id"都属异常，此时按操作人租户落库至少保持改动前的行为，
// 而不是静默写 0 —— 0 是"平台"，会把行藏进任何租户读者都看不见的地方。
func (s *InternalMessageService) recipientTenantID(ctx context.Context, recipientUserId int64) int64 {
	user, err := s.userRepo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{Id: recipientUserId},
	})
	if err != nil {
		s.log.Errorf(ctx, "get recipient [%d] for tenant labeling failed, fall back to viewer tenant: %s", recipientUserId, err)
		return viewerTenantID(ctx)
	}

	return user.GetTenantId()
}

// viewerTenantID 取 ctx viewer 的租户，viewer 缺失时返回 0（调用方负责把这次兜底记成 error，
// 因为"缺 viewer"只有结合具体投递才知道后果）。
func viewerTenantID(ctx context.Context) int64 {
	if vc, ok := viewer.FromContext(ctx); ok {
		return int64(vc.TenantID())
	}
	return 0
}

// executeBroadcast 执行全员广播 fan-out：按页拉取用户 + 分批幂等写入收件记录 + 逐条 SSE 推送。
// 由 AsyncBroadcastMessage（asynq handler）和 fanoutBroadcastGoroutine（回退路径）共用。
// 注意 viewer：ent 的 TenantPrivacy 在 viewer 缺失时会返回 error，调用方必须传入带 viewer 的 ctx。
//
// 收件行的 tenant_id 逐行取自**收件用户自己**（受众 DTO 上的 tenant_id），不取 viewer 的：
// 平台管理员的广播在 SystemContext 下跑，viewer 租户恒为 0，用它打标会把全平台的收件行都写进
// 租户 0，而收件箱读取按读者租户过滤 → 租户用户一行都读不到（父消息行本身也是 tenant 0，
// 读侧的回填同因，见 internal_message_recipient_service.go 的 ListUserInbox）。
// 租户管理员的广播不受影响：受众已被隐私层筛成本租户，逐行取值与 viewer 同值。
//
// categoryId 是消息本体的分类：收件人在偏好里退订了它则整行不落库也不推送
// （点对点定向发送不走这里，不受退订约束）。
func (s *InternalMessageService) executeBroadcast(ctx context.Context, messageId, senderUserId, categoryId int64, title, content string) {
	now := time.Now()

	broadcastTenantId := viewerTenantID(ctx)
	if _, ok := viewer.FromContext(ctx); !ok {
		s.log.Errorf(ctx, "broadcast message [%d]: no viewer in context, recipients will be written as tenant 0", messageId)
	}

	var total int
	for page := uint32(1); ; page++ {
		users, err := s.userRepo.List(ctx, &paginationV1.PagingRequest{
			Page:     trans.Ptr(page),
			PageSize: trans.Ptr(broadcastUserPageSize),
		})
		if err != nil {
			s.log.Errorf(ctx, "broadcast message [%d]: list users (page %d) failed: %s", messageId, page, err)
			break
		}
		if len(users.GetItems()) == 0 {
			break
		}

		// 一页受众的偏好一次取齐：退订的整行跳过（不落库不推送），
		// 静音时段的照常落库但跳过实时推送。查询失败按"无人配置"处理——
		// 偏好层永远 fail-open，只影响打扰度，不影响消息到达。
		userIds := make([]int64, 0, len(users.GetItems()))
		for _, user := range users.GetItems() {
			userIds = append(userIds, user.GetId())
		}
		prefs := s.broadcastPreferences(ctx, messageId, userIds)

		recipients := make([]*internalMessageV1.InternalMessageRecipient, 0, len(users.GetItems()))
		quietUserIds := make(map[int64]struct{})
		for _, user := range users.GetItems() {
			userId := user.GetId()
			if pref := prefs[userId]; pref != nil {
				if categoryMuted(pref, categoryId) {
					continue
				}
				if inQuietWindow(pref, now) {
					quietUserIds[userId] = struct{}{}
				}
			}
			userTenantId := user.GetTenantId()
			if userTenantId == 0 && broadcastTenantId != 0 {
				// 平台用户的租户确实是 0，所以"受众没带租户"只在广播方是租户时才可能被察觉——
				// 那种情况下按 0 落库等于把行藏进收件人读不到的地方（go-crud 的 DTO 映射退化即触发）。
				s.log.Errorf(ctx, "broadcast message [%d]: recipient user [%d] carries no tenant, labeled with broadcaster tenant [%d]",
					messageId, userId, broadcastTenantId)
				userTenantId = broadcastTenantId
			}
			recipients = append(recipients, newMessageRecipient(messageId, userId, senderUserId, userTenantId, &now, title, content))
		}

		// CreateBulk 用 ON CONFLICT DO NOTHING 幂等写入：asynq 重试时已落库的行会被忽略而非报错。
		// upsert 模式不返回实体，所以推送前先按页回读主键——SSE 载荷缺 id 会让 vue-element 的
		// 通知面板在第一行守卫处静默丢弃整场广播（详见仓储方法注释）。
		if err := s.internalMessageRecipientRepo.CreateBulk(ctx, recipients); err != nil {
			s.log.Errorf(ctx, "broadcast message [%d]: bulk insert recipients (page %d) partial fail: %s", messageId, page, err)
		}
		total += len(recipients)

		pushUserIds := make([]int64, 0, len(recipients))
		for _, recipient := range recipients {
			pushUserIds = append(pushUserIds, recipient.GetRecipientUserId())
		}
		recipientIds, err := s.internalMessageRecipientRepo.IdsByMessageAndRecipients(ctx, messageId, pushUserIds)
		if err != nil {
			// 回读失败不中断：宁可推一条缺 id 的通知，也不丢掉整个广播。
			s.log.Errorf(ctx, "broadcast message [%d]: read back recipient ids (page %d) failed: %s", messageId, page, err)
		}
		for _, recipient := range recipients {
			recipient.Id = trans.Ptr(recipientIds[recipient.GetRecipientUserId()])
			if _, quiet := quietUserIds[recipient.GetRecipientUserId()]; quiet {
				continue
			}
			s.publishNotification(ctx, recipient)
		}

		if len(users.GetItems()) < int(broadcastUserPageSize) {
			break
		}
	}

	// 平台级广播 → 订阅扇出：平台公告自动转发到订阅了 INTERNAL_MESSAGE 事件的
	// 租户（及平台自身）邮箱/Webhook 名单。租户级广播刻意不触发——租户内部广播
	// 转发进别家租户的名单没有意义，订阅的核心场景是"平台公告进租户群/邮箱"。
	// 此处 ctx 即广播执行上下文：平台广播恒为 SystemContext，DispatchToSubscribers
	// 跨租户取订阅行依赖这一点（租户 viewer 下查会只剩本租户的行）。
	if broadcastTenantId == 0 {
		s.notifier.DispatchToSubscribers(ctx, notificationV1.EventType_INTERNAL_MESSAGE, title, content, messageId)
	}

	s.log.Infof(ctx, "broadcast message [%d] to %d recipients done", messageId, total)
}

// broadcastPreferences 拉一页受众的偏好，按 user_id 索引。
// 仓储未接线或查询失败时返回空 map（偏好层 fail-open），但失败必须留下日志。
func (s *InternalMessageService) broadcastPreferences(ctx context.Context, messageId int64, userIds []int64) map[int64]*notificationV1.NotificationPreference {
	if s.notificationPreferenceRepo == nil || len(userIds) == 0 {
		return nil
	}
	prefs, err := s.notificationPreferenceRepo.ListByUserIDs(ctx, userIds)
	if err != nil {
		s.log.Errorf(ctx, "broadcast message [%d]: list recipient preferences failed, suppression skipped: %s", messageId, err)
		return nil
	}
	return prefs
}

// categoryMuted 判定偏好是否退订了给定分类；分类为零值（未归类消息）时不退订任何人。
func categoryMuted(pref *notificationV1.NotificationPreference, categoryId int64) bool {
	if pref == nil || categoryId == 0 {
		return false
	}
	for _, id := range pref.GetMutedCategoryIds() {
		if id == categoryId {
			return true
		}
	}
	return false
}

// fanoutBroadcastGoroutine 是 asynq 未配置时的回退路径：
// 在脱离请求的后台 ctx 上异步执行 fan-out（客户端断连不会中断投递）。
// viewer 从请求 ctx 取出后贴到后台 ctx，保持租户可见性。
func (s *InternalMessageService) fanoutBroadcastGoroutine(messageId, senderUserId, categoryId int64, title, content string, vc viewer.Context) {
	go func() {
		broadcastCtx, cancel := context.WithTimeout(context.Background(), defaultBroadcastTimeout)
		defer cancel()
		if vc != nil {
			broadcastCtx = viewer.WithContext(broadcastCtx, vc)
		}
		s.executeBroadcast(broadcastCtx, messageId, senderUserId, categoryId, title, content)
	}()
}

// AsyncBroadcastMessage 是 asynq 广播任务的 handler。
// 从 payload 取 messageId，从 DB 取回消息本体后执行 fan-out。
// asynq 的重试机制保证进程重启后未完成的投递自动恢复；
// 幂等性由 (message_id, recipient_user_id) 唯一约束 + CreateBulk 的 ON CONFLICT DO NOTHING 保证。
// 注意：asynq handler 的 ctx 不携带请求期的 viewer，需按 payload 的发送方租户重建，
// 否则 ent 租户隐私层会拒绝查询。
func (s *InternalMessageService) AsyncBroadcastMessage(taskType string, taskData *task.BroadcastMessageTaskData) error {
	s.log.Infof(context.Background(), "AsyncBroadcastMessage [%s] messageId=%d tenantId=%d", taskType, taskData.MessageId, taskData.TenantId)

	// asynq handler 的 ctx 不携带请求期的 viewer，ent 的 TenantPrivacy 会拒绝无 viewer 的查询。
	// 平台管理员（tid==0）用 SystemContext 保持"全平台受众"；租户管理员必须用本租户的 viewer，
	// 因为平台上下文不给 userRepo.List 注入租户谓词，全员广播会变成跨租户全平台投递。
	// 升级前已入队的旧任务无 tenant_id 字段，按 tid==0 处理，退化为升级前的行为。
	var ctx context.Context
	if taskData.TenantId == 0 {
		ctx = viewer.WithSystemContext(context.Background())
	} else {
		ctx = viewer.WithContext(context.Background(), viewer.NewUserContext(0, int64(taskData.TenantId), 0, "", nil))
	}

	msg, err := s.internalMessageRepo.Get(ctx, &internalMessageV1.GetInternalMessageRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{
			Id: taskData.MessageId,
		},
	})
	if err != nil {
		s.log.Errorf(ctx, "AsyncBroadcastMessage: get message [%d] failed: %s", taskData.MessageId, err)
		return err
	}

	s.executeBroadcast(ctx, taskData.MessageId, msg.GetCreatedBy(), msg.GetCategoryId(), msg.GetTitle(), msg.GetContent())

	return nil
}
