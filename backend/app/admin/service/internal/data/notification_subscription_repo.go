package data

import (
	"context"
	"time"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/notificationsubscription"
	"go-wind-admin/app/admin/service/internal/data/ent/predicate"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
)

// NotificationSubscriptionRepo 通知订阅仓储：租户级事件收件人补充名单。
//
// 读侧两条路径、两种上下文，靠的是同一张表 + 库层租户策略（TenantPrivacy）：
// 管理页 CRUD 在 viewer 上下文跑（租户视图注入 tenant_id 谓词；平台视图 tid==0
// 与系统视图全量放行，平台管理员有全景），扇出 ListEnabledByEventType 在
// SystemContext 跑（显式按 event_type 取全租户行）——两条路径都不在 repo 手写
// 租户谓词，同 internal_message_repo 的口径。
type NotificationSubscriptionRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper

	mapper             *mapper.CopierMapper[notificationV1.NotificationSubscription, ent.NotificationSubscription]
	channelConverter   *mapper.EnumTypeConverter[notificationV1.Channel, notificationsubscription.Channel]
	eventTypeConverter *mapper.EnumTypeConverter[notificationV1.EventType, notificationsubscription.EventType]

	repository *entCrud.Repository[
		ent.NotificationSubscriptionQuery, ent.NotificationSubscriptionSelect,
		ent.NotificationSubscriptionCreate, ent.NotificationSubscriptionCreateBulk,
		ent.NotificationSubscriptionUpdate, ent.NotificationSubscriptionUpdateOne,
		ent.NotificationSubscriptionDelete,
		predicate.NotificationSubscription,
		notificationV1.NotificationSubscription, ent.NotificationSubscription,
	]
}

func NewNotificationSubscriptionRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *NotificationSubscriptionRepo {
	return newNotificationSubscriptionRepo(ctx.NewLoggerHelper("notification-subscription/repo/admin-service"), entClient)
}

// NewNotificationSubscriptionRepoForTest 供服务层 sqlite 测试构造真实仓储（同 rule repo 的做法）。
func NewNotificationSubscriptionRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *NotificationSubscriptionRepo {
	return newNotificationSubscriptionRepo(bLogger.NewHelper(bLogger.NopLogger()), entClient)
}

func newNotificationSubscriptionRepo(log *bLogger.Helper, entClient *entCrud.EntClient[*ent.Client]) *NotificationSubscriptionRepo {
	repo := &NotificationSubscriptionRepo{
		log:       log,
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[notificationV1.NotificationSubscription, ent.NotificationSubscription](),
		channelConverter: mapper.NewEnumTypeConverter[notificationV1.Channel, notificationsubscription.Channel](
			notificationV1.Channel_name, notificationV1.Channel_value,
		),
		eventTypeConverter: mapper.NewEnumTypeConverter[notificationV1.EventType, notificationsubscription.EventType](
			notificationV1.EventType_name, notificationV1.EventType_value,
		),
	}

	repo.init()

	return repo
}

func (r *NotificationSubscriptionRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.NotificationSubscriptionQuery, ent.NotificationSubscriptionSelect,
		ent.NotificationSubscriptionCreate, ent.NotificationSubscriptionCreateBulk,
		ent.NotificationSubscriptionUpdate, ent.NotificationSubscriptionUpdateOne,
		ent.NotificationSubscriptionDelete,
		predicate.NotificationSubscription,
		notificationV1.NotificationSubscription, ent.NotificationSubscription,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.channelConverter.NewConverterPair())
	r.mapper.AppendConverters(r.eventTypeConverter.NewConverterPair())
}

func (r *NotificationSubscriptionRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*notificationV1.ListNotificationSubscriptionResponse, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().NotificationSubscription.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &notificationV1.ListNotificationSubscriptionResponse{Total: 0, Items: nil}, nil
	}

	return &notificationV1.ListNotificationSubscriptionResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *NotificationSubscriptionRepo) Get(ctx context.Context, id int64) (*notificationV1.NotificationSubscription, error) {
	if id == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	entity, err := r.entClient.Client().NotificationSubscription.Get(ctx, id)
	if err != nil {
		r.log.Errorf(ctx, "get notification subscription [%d] failed: %s", id, err.Error())
		return nil, adminV1.ErrorNotFound("notification subscription not found")
	}

	return r.mapper.ToDTO(entity), nil
}

// ListEnabledByEventType 取某事件的全部启用订阅行（跨租户，扇出专用）。
//
// 调用方必须持 SystemContext：本方法故意不限定租户——告警这类平台级事件发生时，
// 所有订阅了它的租户（以及平台自身）都该收到各自配置的投递；租户谓词在这里是
// 需求本身而不是隔离要求。viewer 上下文误用本方法会看到别家租户的行，所以它只
// 供派发链调用、不进任何管理接口。
func (r *NotificationSubscriptionRepo) ListEnabledByEventType(ctx context.Context, eventType notificationV1.EventType) ([]*notificationV1.NotificationSubscription, error) {
	et := r.eventTypeString(eventType)
	if et == "" {
		return nil, nil
	}

	entities, err := r.entClient.Client().NotificationSubscription.Query().
		Where(
			notificationsubscription.EventTypeEQ(et),
			notificationsubscription.IsEnabledEQ(true),
		).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query enabled subscriptions of event [%s] failed: %s", eventType.String(), err.Error())
		return nil, adminV1.ErrorInternalServerError("query notification subscriptions failed")
	}

	result := make([]*notificationV1.NotificationSubscription, 0, len(entities))
	for _, entity := range entities {
		result = append(result, r.mapper.ToDTO(entity))
	}
	return result, nil
}

// ListEnabledByEventTypeForTenant 取某租户自己订阅某事件的启用行（定向扇出专用）。
//
// 租户级事件（PLAN_EXPIRING / QUOTA_EXCEEDED）与平台级事件（MONITOR_ALERT /
// INTERNAL_MESSAGE 广播）的扇出语义不同：前者只发给"当事租户自己"的名单——
// 租户 5 的套餐到期不该转发进租户 6 的钉钉群。调用方持 SystemContext（水位
// 扫描任务），租户谓词在这里是显式参数而不是依赖 viewer 注入。
func (r *NotificationSubscriptionRepo) ListEnabledByEventTypeForTenant(ctx context.Context, tenantID int64, eventType notificationV1.EventType) ([]*notificationV1.NotificationSubscription, error) {
	et := r.eventTypeString(eventType)
	if et == "" || tenantID <= 0 {
		return nil, nil
	}

	entities, err := r.entClient.Client().NotificationSubscription.Query().
		Where(
			notificationsubscription.EventTypeEQ(et),
			notificationsubscription.IsEnabledEQ(true),
			notificationsubscription.TenantIDEQ(tenantID),
		).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query enabled subscriptions of event [%s] for tenant [%d] failed: %s", eventType.String(), tenantID, err.Error())
		return nil, adminV1.ErrorInternalServerError("query notification subscriptions failed")
	}

	result := make([]*notificationV1.NotificationSubscription, 0, len(entities))
	for _, entity := range entities {
		result = append(result, r.mapper.ToDTO(entity))
	}
	return result, nil
}

// eventTypeString 把 proto 枚举换成实体枚举字面量（两者同名，见 ent schema 的 NamedValues）。
// 不在受支持取值内（含 UNSPECIFIED）返回空串，让查询自然落空。
func (r *NotificationSubscriptionRepo) eventTypeString(eventType notificationV1.EventType) notificationsubscription.EventType {
	if name, ok := notificationV1.EventType_name[int32(eventType)]; ok && eventType != notificationV1.EventType_EVENT_TYPE_UNSPECIFIED {
		return notificationsubscription.EventType(name)
	}
	return ""
}

// Create 建一条订阅。租户归属不在这里写：库层 TenantPrivacy 的 Create 钩子强制
// 覆盖 tenant_id = viewer.tenant（平台管理员落 tenant_id=0 即平台自身行），客户端
// 传什么都不生效。受众列的匹配校验在服务层（白名单 + 渠道↔受众列），repo 只管落库。
func (r *NotificationSubscriptionRepo) Create(ctx context.Context, req *notificationV1.NotificationSubscription, operatorID int64) (int64, error) {
	if req == nil {
		return 0, adminV1.ErrorBadRequest("invalid request")
	}
	if req.GetEventType() == notificationV1.EventType_EVENT_TYPE_UNSPECIFIED {
		return 0, adminV1.ErrorBadRequest("event_type is required")
	}
	if req.GetChannel() == notificationV1.Channel_CHANNEL_UNSPECIFIED {
		return 0, adminV1.ErrorBadRequest("channel is required")
	}

	builder := r.entClient.Client().NotificationSubscription.Create().
		SetNillableEventType(r.eventTypeConverter.ToEntity(req.EventType)).
		SetNillableChannel(r.channelConverter.ToEntity(req.Channel)).
		SetUserIds(copyInt64s(req.GetUserIds())).
		SetEmails(copyStrings(req.GetEmails())).
		SetNillableChannelID(req.ChannelId).
		SetNillableIsEnabled(req.IsEnabled).
		SetNillableRemark(req.Remark).
		SetCreatedAt(time.Now())

	if operatorID != 0 {
		builder.SetCreatedBy(operatorID)
	}

	created, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "insert notification subscription failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("insert notification subscription failed")
	}

	return created.ID, nil
}

// Update 按 id 整表单更新可编辑字段（整表单语义：受众列表无条件覆写，空列表=清空）。
//
// 不走 entCrud 的 updateMask 通路是刻意的：user_ids/emails 是 repeated 字段，掩码式
// 部分更新对列表列只有"覆写/不动"两种安全语义，而本仓唯一调用方（订阅管理页）永远
// 提交完整表单——按表单整体落库比按掩码拼补丁更可预测。channel_id 同理：
// WEBHOOK 行写入引用值，其余渠道显式清空，避免换渠道后残留旧引用。
func (r *NotificationSubscriptionRepo) Update(ctx context.Context, req *notificationV1.UpdateNotificationSubscriptionRequest, operatorID int64) error {
	if req == nil || req.Data == nil {
		return adminV1.ErrorBadRequest("invalid request")
	}
	if req.GetId() == 0 {
		return adminV1.ErrorBadRequest("id is required")
	}

	data := req.Data

	// 事件类型可改（白名单校验在服务层），但必须给出有效值；渠道同理。
	et := r.eventTypeString(data.GetEventType())
	if et == "" {
		return adminV1.ErrorBadRequest("event_type is required")
	}
	ch := r.channelConverter.ToEntity(data.Channel)
	if ch == nil || *ch == "" {
		return adminV1.ErrorBadRequest("channel is required")
	}

	builder := r.entClient.Client().NotificationSubscription.UpdateOneID(req.GetId()).
		SetEventType(et).
		SetChannel(*ch).
		SetUserIds(copyInt64s(data.GetUserIds())).
		SetEmails(copyStrings(data.GetEmails())).
		SetNillableIsEnabled(data.IsEnabled).
		SetNillableRemark(data.Remark).
		SetNillableUpdatedBy(trans.Ptr(operatorID)).
		SetUpdatedAt(time.Now())

	if data.GetChannel() == notificationV1.Channel_WEBHOOK && data.GetChannelId() != 0 {
		builder.SetChannelID(data.GetChannelId())
	} else {
		builder.ClearChannelID()
	}

	if err := builder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return adminV1.ErrorNotFound("notification subscription not found")
		}
		r.log.Errorf(ctx, "update notification subscription [%d] failed: %s", req.GetId(), err.Error())
		return adminV1.ErrorInternalServerError("update notification subscription failed")
	}

	return nil
}

func (r *NotificationSubscriptionRepo) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return adminV1.ErrorBadRequest("id is required")
	}

	if err := r.entClient.Client().NotificationSubscription.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return adminV1.ErrorNotFound("notification subscription not found")
		}
		r.log.Errorf(ctx, "delete notification subscription [%d] failed: %s", id, err.Error())
		return adminV1.ErrorInternalServerError("delete notification subscription failed")
	}

	return nil
}

func copyInt64s(src []int64) []int64 {
	out := make([]int64, 0, len(src))
	out = append(out, src...)
	return out
}

func copyStrings(src []string) []string {
	out := make([]string, 0, len(src))
	out = append(out, src...)
	return out
}
