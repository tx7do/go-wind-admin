package data

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/tx7do/go-utils/crypto"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/notificationrule"
	"go-wind-admin/app/admin/service/internal/data/ent/predicate"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
)

// NotificationRuleRepo 通知路由规则仓储：事件类型 → 渠道 + 是否异步。
//
// 这张表是 SendDirect 每次派发都要读一次的运行时真相（不再是 Go 常量），
// 所以 GetByEventType 刻意不带缓存：路由改了立刻生效，比省一次索引查询重要
// （单表单行、走 event_type 唯一索引，量级见 docs/notification_domain_design.md §4 P2-C）。
type NotificationRuleRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper

	mapper             *mapper.CopierMapper[notificationV1.NotificationRule, ent.NotificationRule]
	channelConverter   *mapper.EnumTypeConverter[notificationV1.Channel, notificationrule.Channel]
	eventTypeConverter *mapper.EnumTypeConverter[notificationV1.EventType, notificationrule.EventType]

	repository *entCrud.Repository[
		ent.NotificationRuleQuery, ent.NotificationRuleSelect,
		ent.NotificationRuleCreate, ent.NotificationRuleCreateBulk,
		ent.NotificationRuleUpdate, ent.NotificationRuleUpdateOne,
		ent.NotificationRuleDelete,
		predicate.NotificationRule,
		notificationV1.NotificationRule, ent.NotificationRule,
	]
}

func NewNotificationRuleRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *NotificationRuleRepo {
	return newNotificationRuleRepo(ctx.NewLoggerHelper("notification-rule/repo/admin-service"), entClient)
}

// NewNotificationRuleRepoForTest 供服务层 sqlite 测试构造真实仓储（同 delivery repo 的做法）。
func NewNotificationRuleRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *NotificationRuleRepo {
	return newNotificationRuleRepo(bLogger.NewHelper(bLogger.NopLogger()), entClient)
}

func newNotificationRuleRepo(log *bLogger.Helper, entClient *entCrud.EntClient[*ent.Client]) *NotificationRuleRepo {
	repo := &NotificationRuleRepo{
		log:       log,
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[notificationV1.NotificationRule, ent.NotificationRule](),
		channelConverter: mapper.NewEnumTypeConverter[notificationV1.Channel, notificationrule.Channel](
			notificationV1.Channel_name, notificationV1.Channel_value,
		),
		eventTypeConverter: mapper.NewEnumTypeConverter[notificationV1.EventType, notificationrule.EventType](
			notificationV1.EventType_name, notificationV1.EventType_value,
		),
	}

	repo.init()

	return repo
}

func (r *NotificationRuleRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.NotificationRuleQuery, ent.NotificationRuleSelect,
		ent.NotificationRuleCreate, ent.NotificationRuleCreateBulk,
		ent.NotificationRuleUpdate, ent.NotificationRuleUpdateOne,
		ent.NotificationRuleDelete,
		predicate.NotificationRule,
		notificationV1.NotificationRule, ent.NotificationRule,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.channelConverter.NewConverterPair())
	r.mapper.AppendConverters(r.eventTypeConverter.NewConverterPair())
}

func (r *NotificationRuleRepo) List(ctx context.Context, req *paginationV1.PagingRequest, tenantID int64) (*notificationV1.ListNotificationRuleResponse, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// tenantID>0 = 租户管理员只看自己租户的订阅规则；
	// 0 = 平台管理员看平台路由规则与全部租户订阅规则（与渠道列表同一口径）。
	builder := r.entClient.Client().NotificationRule.Query()
	if tenantID > 0 {
		builder = builder.Where(notificationrule.TenantIDEQ(tenantID))
	}

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &notificationV1.ListNotificationRuleResponse{Total: 0, Items: nil}, nil
	}

	for _, it := range ret.Items {
		maskRuleSecret(it)
	}
	return &notificationV1.ListNotificationRuleResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *NotificationRuleRepo) Get(ctx context.Context, id int64) (*notificationV1.NotificationRule, error) {
	if id == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	entity, err := r.entClient.Client().NotificationRule.Get(ctx, id)
	if err != nil {
		r.log.Errorf(ctx, "get notification rule [%d] failed: %s", id, err.Error())
		return nil, adminV1.ErrorNotFound("notification rule not found")
	}

	dto := r.mapper.ToDTO(entity)
	maskRuleSecret(dto)
	return dto, nil
}

// GetForDispatch 投递内部视图：与 Get 同源但不脱敏。
//
// 投递路径（扇出组装 / 异步回放补参数）不经过 API 序列化，脱敏在这里只会把
// webhook 密钥抹掉、让签名请求变成裸奔。返回的 webhook_secret 仍是落库态
// （EncryptIfNeeded 加密后的密文），调用方按 DecryptIfNeeded 解出明文。
func (r *NotificationRuleRepo) GetForDispatch(ctx context.Context, id int64) (*notificationV1.NotificationRule, error) {
	if id == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	entity, err := r.entClient.Client().NotificationRule.Get(ctx, id)
	if err != nil {
		r.log.Errorf(ctx, "get notification rule [%d] for dispatch failed: %s", id, err.Error())
		return nil, adminV1.ErrorNotFound("notification rule not found")
	}

	return r.mapper.ToDTO(entity), nil
}


// ruleSignStyleNillable 出站风格：DTO 空串（未选）落库留 NULL，默认 CUSTOM 由
// ent 列 Default 兜底；非空走同名校验（非法值由 ent 枚举校验报错，同渠道列口径）。
func (r *NotificationRuleRepo) ruleSignStyleNillable(v string) *notificationrule.WebhookSignStyle {
	if v == "" {
		return nil
	}
	converted := notificationrule.WebhookSignStyle(v)
	return &converted
}

// maskRuleSecret 读视图脱敏：webhook_secret 明文不下发，只置 has 标志
// （与渠道页 hasPassword/hasWebhookSecret 同一口径；写请求明文进、服务端加密落库）。
func maskRuleSecret(dto *notificationV1.NotificationRule) {
	if dto == nil {
		return
	}
	if dto.WebhookSecret != nil && *dto.WebhookSecret != "" {
		dto.HasWebhookSecret = trans.Ptr(true)
	}
	dto.WebhookSecret = nil
}

// ListEnabledByEventType 按事件类型取全部启用规则（平台+租户，租户序靠前）。
//
// 规则租户化后同一事件可有多行（平台路由规则 tenant=0 + 各租户订阅规则）：
//   - 路由解析（SendDirect）取首条——tenant_id 升序使平台规则排最前，内置事件
//     （验证码等只有平台一行）行为与旧版一致；
//   - 订阅扇出逐行投递（每行=事件+渠道参数+订阅者的一体化配置）。
//
// 为什么不返回 NotFound 错误：调用方要区分"没有这条路由"（配置事实，回给业务侧的
// 是一句人话）与"查库失败"（基础设施故障，必须原样上抛）。把两者都压成 error 会让
// SendDirect 在 DB 抖动时报出"没有路由规则"，把人往错的方向引。
func (r *NotificationRuleRepo) ListEnabledByEventType(ctx context.Context, eventType notificationV1.EventType) ([]*notificationV1.NotificationRule, error) {
	entities, err := r.entClient.Client().NotificationRule.Query().
		Where(
			notificationrule.EventTypeEQ(r.eventTypeString(eventType)),
			notificationrule.IsEnabledEQ(true),
		).
		Order(ent.Asc(notificationrule.FieldTenantID, notificationrule.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query notification rules of event type [%s] failed: %s", eventType.String(), err.Error())
		return nil, adminV1.ErrorInternalServerError("query notification rules failed")
	}

	rules := make([]*notificationV1.NotificationRule, 0, len(entities))
	for _, entity := range entities {
		rules = append(rules, r.mapper.ToDTO(entity))
	}
	return rules, nil
}

// ListEnabledByEventTypeForTenant 租户定向：只取该租户自己的启用订阅规则
// （租户级事件的定向扇出，转发进别家租户的名单没有意义）。
func (r *NotificationRuleRepo) ListEnabledByEventTypeForTenant(ctx context.Context, tenantID int64, eventType notificationV1.EventType) ([]*notificationV1.NotificationRule, error) {
	if tenantID <= 0 {
		return nil, nil
	}
	entities, err := r.entClient.Client().NotificationRule.Query().
		Where(
			notificationrule.TenantIDEQ(tenantID),
			notificationrule.EventTypeEQ(r.eventTypeString(eventType)),
			notificationrule.IsEnabledEQ(true),
		).
		Order(ent.Asc(notificationrule.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "query tenant [%d] notification rules of event type [%s] failed: %s", tenantID, eventType.String(), err.Error())
		return nil, adminV1.ErrorInternalServerError("query notification rules failed")
	}

	rules := make([]*notificationV1.NotificationRule, 0, len(entities))
	for _, entity := range entities {
		rules = append(rules, r.mapper.ToDTO(entity))
	}
	return rules, nil
}

// eventTypeString 把 proto 枚举换成实体枚举字面量（两者同名，见 ent schema 的 NamedValues）。
// 不在受支持取值内（含 UNSPECIFIED）返回空串，让唯一索引那一侧的查询自然落空。
func (r *NotificationRuleRepo) eventTypeString(eventType notificationV1.EventType) notificationrule.EventType {
	if name, ok := notificationV1.EventType_name[int32(eventType)]; ok && eventType != notificationV1.EventType_EVENT_TYPE_UNSPECIFIED {
		return notificationrule.EventType(name)
	}
	return ""
}

// Count 规则总行数：播种守卫用（只在空表播，理由见 service 侧 init 的注释）。
func (r *NotificationRuleRepo) Count(ctx context.Context) (int, error) {
	count, err := r.entClient.Client().NotificationRule.Query().Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count notification rules failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("count notification rules failed")
	}
	return count, nil
}

// Create 建一条规则；operatorID 为 0 表示系统播种（没有操作人）。
//
// 与渠道/台账两张表一样，created_at 显式写入：mixin 的列没有 DB 默认值，
// 留给 NULL 会让"按创建时间排序"的列表页出现一排空行。
func (r *NotificationRuleRepo) Create(ctx context.Context, req *notificationV1.NotificationRule, operatorID int64) (int64, error) {
	if req == nil {
		return 0, adminV1.ErrorBadRequest("invalid request")
	}
	if req.GetEventType() == notificationV1.EventType_EVENT_TYPE_UNSPECIFIED {
		return 0, adminV1.ErrorBadRequest("event_type is required")
	}
	if req.GetChannel() == notificationV1.Channel_CHANNEL_UNSPECIFIED {
		return 0, adminV1.ErrorBadRequest("channel is required")
	}

	// webhook 签名密钥：明文进请求，EncryptIfNeeded 加密落库（同渠道行 smtp_password 口径）。
	secret := req.GetWebhookSecret()
	if secret != "" {
		encrypted, encErr := crypto.EncryptIfNeeded(secret)
		if encErr != nil {
			r.log.Errorf(ctx, "encrypt webhook secret failed: %s", encErr.Error())
			return 0, adminV1.ErrorInternalServerError("encrypt webhook secret failed")
		}
		secret = encrypted
	}

	builder := r.entClient.Client().NotificationRule.Create().
		SetNillableEventType(r.eventTypeConverter.ToEntity(req.EventType)).
		SetNillableChannel(r.channelConverter.ToEntity(req.Channel)).
		SetNillableTenantID(req.TenantId).
		SetNillableChannelID(req.ChannelId).
		SetNillableIsAsync(req.IsAsync).
		SetNillableIsEnabled(req.IsEnabled).
		SetNillableRemark(req.Remark).
		SetNillableWebhookURL(req.WebhookUrl).
		SetNillableWebhookSecret(trans.Ptr(secret)).
		SetNillableWebhookSignStyle(r.ruleSignStyleNillable(req.GetWebhookSignStyle())).
		SetNillableWebhookPayloadTemplate(req.WebhookPayloadTemplate).
		SetNillableSmsTemplateCode(req.SmsTemplateCode).
		SetUserIds(req.UserIds).
		SetEmails(req.Emails).
		SetPhones(req.Phones).
		SetCreatedAt(time.Now())

	if operatorID != 0 {
		builder.SetCreatedBy(operatorID)
	}

	created, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "insert notification rule failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("insert notification rule failed")
	}

	return created.ID, nil
}

func (r *NotificationRuleRepo) Update(ctx context.Context, req *notificationV1.UpdateNotificationRuleRequest, operatorID int64) error {
	if req == nil || req.Data == nil {
		return adminV1.ErrorBadRequest("invalid request")
	}
	if req.GetId() == 0 {
		return adminV1.ErrorBadRequest("id is required")
	}

	// 签名密钥：写请求带非空明文才覆盖（留空 = 保留已存值，同渠道页口径）。
	// 提前加密，避免加密失败在 UpdateX 回调中被静默吞掉。
	var encryptedSecret string
	if ws := req.Data.GetWebhookSecret(); ws != "" {
		encrypted, encErr := crypto.EncryptIfNeeded(ws)
		if encErr != nil {
			r.log.Errorf(ctx, "encrypt webhook secret for rule [%d] failed: %v", req.GetId(), encErr)
			return adminV1.ErrorInternalServerError("encrypt webhook secret failed")
		}
		encryptedSecret = encrypted
	}

	mask := req.GetUpdateMask()
	hasPath := func(names ...string) bool {
		if mask == nil || len(mask.GetPaths()) == 0 {
			return true
		}
		for _, p := range mask.GetPaths() {
			for _, n := range names {
				if p == n {
					return true
				}
			}
		}
		return false
	}

	builder := r.entClient.Client().NotificationRule.Update()
	return r.repository.UpdateX(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *notificationV1.NotificationRule) {
			builder.
				SetNillableEventType(r.eventTypeConverter.ToEntity(req.Data.EventType)).
				SetNillableChannel(r.channelConverter.ToEntity(req.Data.Channel)).
				SetNillableChannelID(req.Data.ChannelId).
				SetNillableIsAsync(req.Data.IsAsync).
				SetNillableIsEnabled(req.Data.IsEnabled).
				SetNillableRemark(req.Data.Remark).
				SetNillableWebhookURL(req.Data.WebhookUrl).
				SetNillableWebhookSignStyle(r.ruleSignStyleNillable(req.Data.GetWebhookSignStyle())).
				SetNillableWebhookPayloadTemplate(req.Data.WebhookPayloadTemplate).
				SetNillableSmsTemplateCode(req.Data.SmsTemplateCode).
				SetNillableUpdatedBy(trans.Ptr(operatorID)).
				SetUpdatedAt(time.Now())
			if hasPath("user_ids", "userIds") {
				builder.SetUserIds(req.Data.UserIds)
			}
			if hasPath("emails") {
				builder.SetEmails(req.Data.Emails)
			}
			if hasPath("phones") {
				builder.SetPhones(req.Data.Phones)
			}
			if encryptedSecret != "" {
				builder.SetWebhookSecret(encryptedSecret)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(notificationrule.FieldID, req.GetId()))
		},
	)
}

func (r *NotificationRuleRepo) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return adminV1.ErrorBadRequest("id is required")
	}

	if err := r.entClient.Client().NotificationRule.DeleteOneID(id).Exec(ctx); err != nil {
		r.log.Errorf(ctx, "delete notification rule [%d] failed: %s", id, err.Error())
		return adminV1.ErrorInternalServerError("delete notification rule failed")
	}

	return nil
}
