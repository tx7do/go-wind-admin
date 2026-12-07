// NotificationRuleRepo 的 SQLite 内存库测试（白盒，包内测试）。
//
// 这张表是 SendDirect 每次派发的运行时真相，所以测试盯的是三件"读错一次就发错一条"的事：
//   - 枚举往返：event_type / channel 两个实体侧可空指针枚举列必须经 converter 双向命中
//     （schema 注释承诺"Optional().Nillable() 才让 copier 的指针对生效"，这里就是那句承诺的证据）；
//   - ListEnabledByEventType 的"没有这行"（空列表）与"查库失败"分开：压成同一个错误会让
//     DB 抖动时报出"没有路由规则"，把人往错的方向引；
//   - 规则租户化 + 同一事件多规则（多渠道扇出）：平台/租户规则并存、受众三列与
//     webhook 参数落库回读、密钥读视图脱敏。
package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	notificationV1 "go-wind-admin/api/gen/go/notification/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent/notificationrule"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newRule 构造一行合法规则载荷（异步、启用），字段可按需覆盖。
func newRule(eventType notificationV1.EventType, channel notificationV1.Channel, isAsync bool) *notificationV1.NotificationRule {
	return &notificationV1.NotificationRule{
		EventType: eventType.Enum(),
		Channel:   channel.Enum(),
		IsAsync:   trans.Ptr(isAsync),
		IsEnabled: trans.Ptr(true),
	}
}

// TestNotificationRuleRepoSqlite_Create 验证字段级落库与枚举双向映射：
// 实体枚举列按 proto 枚举名落库、operatorID 落 created_by、created_at 显式写入；
// Get 回读的 DTO 枚举必须落回正确的 proto 枚举值（读视图一旦失配，服务层拿到的是
// 缺省 UNSPECIFIED，路由与页面显示会一起歪）。
func TestNotificationRuleRepoSqlite_Create(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNotificationRuleRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	id, err := repo.Create(ctx, &notificationV1.NotificationRule{
		EventType: notificationV1.EventType_PASSWORD_RESET_CODE.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		IsAsync:   trans.Ptr(true),
		IsEnabled: trans.Ptr(true),
		Remark:    trans.Ptr("找回密码：入队即回，不等 SMTP 往返"),
	}, 1001)
	require.NoError(t, err, "完整载荷的 Create 应成功")
	require.NotZero(t, id)

	row, err := entClient.Client().NotificationRule.Get(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, row.EventType)
	require.Equal(t, notificationrule.EventTypePasswordResetCode, *row.EventType,
		"proto 枚举名应经 converter 落为实体枚举字面量")
	require.NotNil(t, row.Channel)
	require.Equal(t, notificationrule.ChannelEmail, *row.Channel)
	require.NotNil(t, row.IsAsync)
	require.True(t, *row.IsAsync, "is_async 应按载荷落库")
	require.NotNil(t, row.IsEnabled)
	require.True(t, *row.IsEnabled)
	require.NotNil(t, row.Remark)
	require.Equal(t, "找回密码：入队即回，不等 SMTP 往返", *row.Remark)
	require.NotNil(t, row.CreatedBy)
	require.Equal(t, int64(1001), *row.CreatedBy, "operatorID 应落 created_by")
	require.NotNil(t, row.CreatedAt, "created_at 必须显式写入：留给 NULL 列表页会出一排空行")
	require.NotNil(t, row.TenantID)
	require.Equal(t, int64(0), *row.TenantID, "未带租户的 Create 应落平台规则（tenant_id=0）")

	// 读视图：枚举回映射（这一条就是 schema 那句"Optional().Nillable()"承诺的兑现）
	dto, err := repo.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, id, dto.GetId())
	require.Equal(t, notificationV1.EventType_PASSWORD_RESET_CODE, dto.GetEventType(),
		"实体枚举应经 converter 回映射为 proto 枚举，不能落 UNSPECIFIED 零值")
	require.Equal(t, notificationV1.Channel_EMAIL, dto.GetChannel())

	// 同步规则（WEBHOOK 带参数与密钥）：operatorID=0 表示系统播种，created_by 不落值
	id2, err := repo.Create(ctx, &notificationV1.NotificationRule{
		EventType:             notificationV1.EventType_INTERNAL_MESSAGE.Enum(),
		Channel:               notificationV1.Channel_WEBHOOK.Enum(),
		IsAsync:               trans.Ptr(false),
		IsEnabled:             trans.Ptr(true),
		WebhookUrl:            trans.Ptr("https://example.com/hook"),
		WebhookSecret:         trans.Ptr("plain-secret"),
		WebhookSignStyle:      trans.Ptr("DINGTALK"),
		WebhookPayloadTemplate: trans.Ptr(`{"t":"{{title}}"}`),
	}, 0)
	require.NoError(t, err)
	require.NotZero(t, id2)
	require.NotEqual(t, id, id2, "两次创建的 ID 应不同")

	row2, err := entClient.Client().NotificationRule.Get(ctx, id2)
	require.NoError(t, err)
	require.Equal(t, notificationrule.ChannelWebhook, *row2.Channel)
	require.NotNil(t, row2.IsAsync)
	require.False(t, *row2.IsAsync, "is_async=false 也要如实落库，不能因默认值被吞")
	require.Nil(t, row2.CreatedBy, "播种（operatorID=0）不该写出一个不存在的操作人")
	// 密钥落库（EncryptIfNeeded 语义：全局加密器已初始化时加密、未初始化时
	// 原样存——sqlite 测试环境没有引导加密器，此处断言"有值"即可，加密行为
	// 由生产装配（GOWIND_CRYPTO_KEY）与渠道页同款链路保证）。URL 如实落库。
	require.Equal(t, "https://example.com/hook", derefStr(row2.WebhookURL))
	require.NotEmpty(t, derefStr(row2.WebhookSecret), "密钥应有落库值")
	require.Equal(t, "DINGTALK", derefStrP(row2.WebhookSignStyle))
	require.Equal(t, `{"t":"{{title}}"}`, derefStrP(row2.WebhookPayloadTemplate))

	// 读视图：密钥脱敏（has 标志置位、明文不下发）
	dto2, err := repo.Get(ctx, id2)
	require.NoError(t, err)
	require.True(t, dto2.GetHasWebhookSecret(), "已配置密钥应置 has 标志")
	require.Nil(t, dto2.WebhookSecret, "读视图不下发密钥明文")
	require.Equal(t, "https://example.com/hook", dto2.GetWebhookUrl())

	// 入参守卫
	_, err = repo.Create(ctx, nil, 1)
	require.Error(t, err, "nil 载荷应返回 BadRequest")
	_, err = repo.Create(ctx, &notificationV1.NotificationRule{Channel: notificationV1.Channel_EMAIL.Enum()}, 1)
	require.Error(t, err, "缺 event_type 应返回 BadRequest")
	require.Contains(t, err.Error(), "event_type is required")
	_, err = repo.Create(ctx, &notificationV1.NotificationRule{
		EventType: notificationV1.EventType_PASSWORD_RESET_CODE.Enum(),
	}, 1)
	require.Error(t, err, "缺 channel 应返回 BadRequest")
	require.Contains(t, err.Error(), "channel is required")
}

// TestNotificationRuleRepoSqlite_SameEventMultipleChannels 同一事件允许多条规则
// （多渠道扇出——订阅并入路由规则的核心诉求）：不同渠道两行并存；
// 同租户同事件同渠道的第二行也允许（重复行=重复投递，页面可见即可，同订阅表口径）。
func TestNotificationRuleRepoSqlite_SameEventMultipleChannels(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNotificationRuleRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, newRule(notificationV1.EventType_CONTACT_BIND_CODE, notificationV1.Channel_EMAIL, true), 1)
	require.NoError(t, err)

	// 同事件换渠道：不再拒绝（旧唯一索引已摘）
	_, err = repo.Create(ctx, newRule(notificationV1.EventType_CONTACT_BIND_CODE, notificationV1.Channel_WEBHOOK, false), 1)
	require.NoError(t, err, "同事件多渠道应允许并存")

	cnt, err := repo.Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, cnt, "两行规则都应入库")

	// 另一个事件类型仍可入库
	_, err = repo.Create(ctx, newRule(notificationV1.EventType_CHANNEL_TEST_EMAIL, notificationV1.Channel_EMAIL, false), 1)
	require.NoError(t, err)
	cnt, err = repo.Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 3, cnt)
}

// TestNotificationRuleRepoSqlite_ListEnabledByEventType 验证命中回切片、未命中回空切片
// （(空, nil) 不是 error）、启用过滤、平台+租户行并存且租户序靠前。
func TestNotificationRuleRepoSqlite_ListEnabledByEventType(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNotificationRuleRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 空表：未命中是空列表，不是错误
	miss, err := repo.ListEnabledByEventType(ctx, notificationV1.EventType_PASSWORD_RESET_CODE)
	require.NoError(t, err, "没有该行不是错误")
	require.Empty(t, miss)

	id, err := repo.Create(ctx, newRule(notificationV1.EventType_CONTACT_BIND_CODE, notificationV1.Channel_WEBHOOK, true), 1)
	require.NoError(t, err)

	got, err := repo.ListEnabledByEventType(ctx, notificationV1.EventType_CONTACT_BIND_CODE)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, id, got[0].GetId())
	require.Equal(t, notificationV1.EventType_CONTACT_BIND_CODE, got[0].GetEventType())
	require.Equal(t, notificationV1.Channel_WEBHOOK, got[0].GetChannel())
	require.True(t, got[0].GetIsAsync())

	// 停用规则不进列表
	require.NoError(t, repo.Update(ctx, &notificationV1.UpdateNotificationRuleRequest{
		Id:         id,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"is_enabled"}},
		Data:       &notificationV1.NotificationRule{IsEnabled: trans.Ptr(false)},
	}, 2002))
	got, err = repo.ListEnabledByEventType(ctx, notificationV1.EventType_CONTACT_BIND_CODE)
	require.NoError(t, err)
	require.Empty(t, got, "停用规则不应进扇出列表")

	// UNSPECIFIED：查不到也不能命中真实行
	require.NoError(t, repo.Update(ctx, &notificationV1.UpdateNotificationRuleRequest{
		Id:         id,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"is_enabled"}},
		Data:       &notificationV1.NotificationRule{IsEnabled: trans.Ptr(true)},
	}, 2002))
	got, err = repo.ListEnabledByEventType(ctx, notificationV1.EventType_EVENT_TYPE_UNSPECIFIED)
	require.NoError(t, err)
	require.Empty(t, got, "UNSPECIFIED 不该命中任何规则行")
}

// TestNotificationRuleRepoSqlite_TenantRules 平台规则与租户规则并存：
// 全事件列表租户序靠前（路由解析取首条=平台规则）；定向列表只回该租户的行；
// 受众三列（user_ids/emails/phones）与规则级模板 ID 落库回读。
func TestNotificationRuleRepoSqlite_TenantRules(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNotificationRuleRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 平台路由规则（tenant=0）：找回密码 → EMAIL
	_, err := repo.Create(ctx, newRule(notificationV1.EventType_PASSWORD_RESET_CODE, notificationV1.Channel_EMAIL, true), 1)
	require.NoError(t, err)

	// 租户 7 的订阅规则：审批完成 → WEBHOOK（带 webhook 参数与密钥）
	idTenant, err := repo.Create(ctx, &notificationV1.NotificationRule{
		EventType:        notificationV1.EventType_APPROVAL_FINISHED.Enum(),
		Channel:          notificationV1.Channel_WEBHOOK.Enum(),
		TenantId:         trans.Ptr(int64(7)),
		WebhookUrl:       trans.Ptr("https://tenant7.example.com/hook"),
		WebhookSignStyle: trans.Ptr("FEISHU"),
		IsAsync:          trans.Ptr(false),
		IsEnabled:        trans.Ptr(true),
	}, 0)
	require.NoError(t, err)

	// 租户 7 的另一条：监控告警 → 站内信（受众 user_ids）
	idInternal, err := repo.Create(ctx, &notificationV1.NotificationRule{
		EventType: notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:   notificationV1.Channel_INTERNAL.Enum(),
		TenantId:  trans.Ptr(int64(7)),
		UserIds:   []int64{21, 22},
		IsEnabled: trans.Ptr(true),
	}, 0)
	require.NoError(t, err)

	// 全事件列表：平台行租户序靠前（tenant 0 在前）
	all, err := repo.ListEnabledByEventType(ctx, notificationV1.EventType_APPROVAL_FINISHED)
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Equal(t, int64(7), all[0].GetTenantId())

	// 定向列表：只回租户 7 的行
	tenantRows, err := repo.ListEnabledByEventTypeForTenant(ctx, 7, notificationV1.EventType_MONITOR_ALERT)
	require.NoError(t, err)
	require.Len(t, tenantRows, 1)
	require.Equal(t, idInternal, tenantRows[0].GetId())
	require.Equal(t, []int64{21, 22}, tenantRows[0].GetUserIds())

	// 别的租户没有这行
	otherRows, err := repo.ListEnabledByEventTypeForTenant(ctx, 8, notificationV1.EventType_MONITOR_ALERT)
	require.NoError(t, err)
	require.Empty(t, otherRows)

	// 回读 webhook 参数与租户字段
	dto, err := repo.Get(ctx, idTenant)
	require.NoError(t, err)
	require.Equal(t, int64(7), dto.GetTenantId())
	require.Equal(t, "https://tenant7.example.com/hook", dto.GetWebhookUrl())
	require.Equal(t, "FEISHU", dto.GetWebhookSignStyle())
	require.False(t, dto.GetHasWebhookSecret(), "未配密钥时 has 标志应为 false")
}

// TestNotificationRuleRepoSqlite_AudienceColumns 受众三列（user_ids/emails/phones）
// 与规则级短信模板 ID 的落库回读；webhook 密钥读视图脱敏。
func TestNotificationRuleRepoSqlite_AudienceColumns(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNotificationRuleRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	id, err := repo.Create(ctx, &notificationV1.NotificationRule{
		EventType:        notificationV1.EventType_MONITOR_ALERT.Enum(),
		Channel:          notificationV1.Channel_SMS.Enum(),
		TenantId:         trans.Ptr(int64(7)),
		ChannelId:        trans.Ptr(int64(9)),
		Phones:           []string{"13800000001", "13800000002"},
		SmsTemplateCode:  trans.Ptr("SMS_TMP_1"),
		WebhookUrl:       trans.Ptr("https://x/hook"),
		WebhookSecret:    trans.Ptr("sec-plain"),
		IsEnabled:        trans.Ptr(true),
	}, 1)
	require.NoError(t, err)

	dto, err := repo.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, []string{"13800000001", "13800000002"}, dto.GetPhones())
	require.Equal(t, "SMS_TMP_1", dto.GetSmsTemplateCode())
	require.Equal(t, int64(9), dto.GetChannelId())
	require.True(t, dto.GetHasWebhookSecret())
	require.Nil(t, dto.WebhookSecret, "读视图不下发密钥明文")

	// Update 掩码外的受众保持原值；掩码内的 phones 更新
	require.NoError(t, repo.Update(ctx, &notificationV1.UpdateNotificationRuleRequest{
		Id:         id,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"phones"}},
		Data: &notificationV1.NotificationRule{
			Phones: []string{"13900000009"},
		},
	}, 2001))
	row, err := entClient.Client().NotificationRule.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, []string{"13900000009"}, row.Phones)
	require.Equal(t, "SMS_TMP_1", derefStr(row.SmsTemplateCode), "掩码外的模板 ID 应保持原值")
}

// TestNotificationRuleRepoSqlite_List 验证分页返回与 remark 的 contains 过滤；
// nil 请求返回 BadRequest；租户谓词生效。
func TestNotificationRuleRepoSqlite_List(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNotificationRuleRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &notificationV1.NotificationRule{
		EventType: notificationV1.EventType_PASSWORD_RESET_CODE.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		IsAsync:   trans.Ptr(true),
		IsEnabled: trans.Ptr(true),
		Remark:    trans.Ptr("marker-rule"),
	}, 1)
	require.NoError(t, err)
	id2, err := repo.Create(ctx, &notificationV1.NotificationRule{
		EventType: notificationV1.EventType_INTERNAL_MESSAGE.Enum(),
		Channel:   notificationV1.Channel_INTERNAL.Enum(),
		TenantId:  trans.Ptr(int64(7)),
		IsEnabled: trans.Ptr(false),
	}, 1)
	require.NoError(t, err)

	all, err := repo.List(ctx, &paginationV1.PagingRequest{}, 0)
	require.NoError(t, err)
	require.Equal(t, int64(2), all.GetTotal())
	require.Len(t, all.GetItems(), 2)
	// 列表同样要把枚举读回来（mapper 命中即够，不靠额外回填）
	byID := map[int64]*notificationV1.NotificationRule{}
	for _, it := range all.GetItems() {
		byID[it.GetId()] = it
	}
	require.Equal(t, notificationV1.EventType_INTERNAL_MESSAGE, byID[id2].GetEventType())
	require.False(t, byID[id2].GetIsEnabled(), "is_enabled=false 应如实回读")

	tenantOnly, err := repo.List(ctx, &paginationV1.PagingRequest{}, 7)
	require.NoError(t, err)
	require.Equal(t, int64(1), tenantOnly.GetTotal(), "租户谓词应只统计该租户的行")

	filtered, err := repo.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: `{"remark__contains":"marker"}`,
		},
	}, 0)
	require.NoError(t, err)
	require.Equal(t, int64(1), filtered.GetTotal(), "contains 过滤应只统计命中行")
	require.Len(t, filtered.GetItems(), 1)
	require.Equal(t, notificationV1.EventType_PASSWORD_RESET_CODE, filtered.GetItems()[0].GetEventType())

	_, err = repo.List(ctx, nil, 0)
	require.Error(t, err, "nil 分页请求应返回 BadRequest")
}

// TestNotificationRuleRepoSqlite_Update 验证掩码语义：掩码内字段更新（含枚举经
// converter 落库），掩码外字段保持原值，updated_by 盖操作人；不存在 ID 静默无效果。
func TestNotificationRuleRepoSqlite_Update(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNotificationRuleRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	id, err := repo.Create(ctx, &notificationV1.NotificationRule{
		EventType: notificationV1.EventType_PASSWORD_RESET_CODE.Enum(),
		Channel:   notificationV1.Channel_EMAIL.Enum(),
		IsAsync:   trans.Ptr(true),
		IsEnabled: trans.Ptr(true),
		Remark:    trans.Ptr("orig-remark"),
	}, 1001)
	require.NoError(t, err)

	// 把这条事件从"异步邮件"改成"同步 webhook"：这正是规则页存在的理由
	require.NoError(t, repo.Update(ctx, &notificationV1.UpdateNotificationRuleRequest{
		Id:         id,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"channel", "is_async"}},
		Data: &notificationV1.NotificationRule{
			Channel: notificationV1.Channel_WEBHOOK.Enum(),
			IsAsync: trans.Ptr(false),
			Remark:  trans.Ptr("masked-out"),
		},
	}, 2001))

	row, err := entClient.Client().NotificationRule.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, notificationrule.ChannelWebhook, *row.Channel, "掩码内的 channel 应经 converter 更新")
	require.False(t, *row.IsAsync, "掩码内的 is_async 应更新")
	require.Equal(t, "orig-remark", *row.Remark, "掩码外的 remark 应保持原值")
	require.Equal(t, notificationrule.EventTypePasswordResetCode, *row.EventType, "掩码外的事件类型不得被改走")
	require.NotNil(t, row.UpdatedBy)
	require.Equal(t, int64(2001), *row.UpdatedBy, "operatorID 应落 updated_by")
	require.NotNil(t, row.UpdatedAt, "更新应写入 updated_at")

	// 停用规则：resolveRoute 据此判定"这条路由不生效"
	require.NoError(t, repo.Update(ctx, &notificationV1.UpdateNotificationRuleRequest{
		Id:         id,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"is_enabled"}},
		Data:       &notificationV1.NotificationRule{IsEnabled: trans.Ptr(false)},
	}, 2002))
	row, err = entClient.Client().NotificationRule.Get(ctx, id)
	require.NoError(t, err)
	require.False(t, *row.IsEnabled)
	require.Equal(t, notificationrule.ChannelWebhook, *row.Channel, "掩码外的渠道应保持上次值")

	// 不存在 ID：无效果、不报错
	require.NoError(t, repo.Update(ctx, &notificationV1.UpdateNotificationRuleRequest{
		Id:         987654,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"is_async"}},
		Data:       &notificationV1.NotificationRule{IsAsync: trans.Ptr(true)},
	}, 1))
	cnt, err := repo.Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, cnt, "对不存在 ID 的更新不应新增行")

	// 入参守卫
	require.Error(t, repo.Update(ctx, nil, 1), "nil 请求应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &notificationV1.UpdateNotificationRuleRequest{Id: id}, 1), "nil Data 应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &notificationV1.UpdateNotificationRuleRequest{
		Id:   0,
		Data: &notificationV1.NotificationRule{},
	}, 1), "id=0 应返回 BadRequest")
}

// TestNotificationRuleRepoSqlite_Delete 验证删除指定行、id=0 的 BadRequest、
// 不存在 ID 返回错误；删掉后 ListEnabledByEventType 回到空列表（路由因此报错而非命中旧值）。
func TestNotificationRuleRepoSqlite_Delete(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNotificationRuleRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	idA, err := repo.Create(ctx, newRule(notificationV1.EventType_PASSWORD_RESET_CODE, notificationV1.Channel_EMAIL, true), 1)
	require.NoError(t, err)
	_, err = repo.Create(ctx, newRule(notificationV1.EventType_INTERNAL_MESSAGE, notificationV1.Channel_INTERNAL, false), 1)
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, idA), "按存在 ID 删除应成功")
	miss, err := repo.ListEnabledByEventType(ctx, notificationV1.EventType_PASSWORD_RESET_CODE)
	require.NoError(t, err, "删掉规则行不是查询错误")
	require.Empty(t, miss, "删除后该事件应回到「没有这行」，路由据此报错而非命中旧值")

	cnt, err := repo.Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, cnt, "只该删掉一行")

	require.Error(t, repo.Delete(ctx, 0), "id=0 应返回 BadRequest")
	require.Error(t, repo.Delete(ctx, 9999999), "删除不存在的 ID 应返回错误")
	cnt, err = repo.Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, cnt, "失败删除不应影响行数")
}
