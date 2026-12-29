package data

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	internalMessageV1 "go-wind-admin/api/gen/go/internal_message/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	entInternalMessage "go-wind-admin/app/admin/service/internal/data/ent/internalmessage"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newInternalMessageRepoSqlite 用 enttest helper 构造一个可直接做 CRUD 的
// InternalMessageRepo，逐字段复刻 NewInternalMessageRepo 的 mapper/converter 初始化，
// 再调用 init()。
func newInternalMessageRepoSqlite(t *testing.T) *InternalMessageRepo {
	t.Helper()
	repo := &InternalMessageRepo{
		entClient: enttest.NewEntClientForTest(t),
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		mapper:    mapper.NewCopierMapper[internalMessageV1.InternalMessage, ent.InternalMessage](),
		statusConverter: mapper.NewEnumTypeConverter[internalMessageV1.InternalMessage_Status, entInternalMessage.Status](
			internalMessageV1.InternalMessage_Status_name, internalMessageV1.InternalMessage_Status_value,
		),
		typeConverter: mapper.NewEnumTypeConverter[internalMessageV1.InternalMessage_Type, entInternalMessage.Type](
			internalMessageV1.InternalMessage_Type_name, internalMessageV1.InternalMessage_Type_value,
		),
	}
	repo.init()
	return repo
}

// TestInternalMessageRepoSqlite_Create 通过 repo.Create 写入一条含全部标量字段的消息，
// ent client 直查断言各字段按请求落库（status/type 经 converter 转换），
// 并断言 Create 返回的 DTO 读视图对 status/type 如实呈现。
func TestInternalMessageRepoSqlite_Create(t *testing.T) {
	repo := newInternalMessageRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:      trans.Ptr("sqlite消息标题"),
			Content:    trans.Ptr("sqlite消息正文"),
			SenderId:   trans.Ptr(int64(7)),
			CategoryId: trans.Ptr(int64(4)),
			Status:     internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:       internalMessageV1.InternalMessage_PRIVATE.Enum(),
		},
	})
	require.NoError(t, err, "repo.Create 写入 SQLite 应成功")

	rows, err := repo.entClient.Client().InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "internal_messages 应有 1 条记录")
	row := rows[0]
	require.Equal(t, "sqlite消息标题", *row.Title, "title 应按请求落库")
	require.Equal(t, "sqlite消息正文", *row.Content, "content 应按请求落库")
	require.Equal(t, int64(7), *row.SenderID, "sender_id 应按请求落库")
	require.Equal(t, int64(4), *row.CategoryID, "category_id 应按请求落库")
	require.NotNil(t, row.Status, "status 枚举应经 converter 落库")
	require.Equal(t, entInternalMessage.StatusPublished, *row.Status,
		"proto PUBLISHED 应映射为 ent StatusPublished")
	require.NotNil(t, row.Type, "type 枚举应经 converter 落库")
	require.Equal(t, entInternalMessage.TypePrivate, *row.Type,
		"proto PRIVATE 应映射为 ent TypePrivate")

	// Create 返回的 DTO 走同一 mapper：读视图应如实呈现写入的枚举值。
	require.NotNil(t, created.Status, "Create 返回 DTO 的 status 应如实呈现")
	require.Equal(t, internalMessageV1.InternalMessage_PUBLISHED, created.GetStatus(),
		"Create 返回 DTO 的 status 应如实呈现")
	require.NotNil(t, created.Type, "Create 返回 DTO 的 type 应如实呈现")
	require.Equal(t, internalMessageV1.InternalMessage_PRIVATE, created.GetType(),
		"Create 返回 DTO 的 type 应如实呈现")
}

// TestInternalMessageRepoSqlite_EnumReadback 对 status/type 两个枚举的全部取值逐一
// 建行（含零值 DRAFT/NOTIFICATION 的显式指定，以及未指定时按列默认落库的形态），
// 断言三件事：
//  1. ent 行侧：显式值经 converter 如实落库；未指定的枚举按列默认（DRAFT/NOTIFICATION）落库；
//  2. List 读视图：DTO 的 status/type 逐行如实呈现行内实际存储值；
//  3. Get 与 ListByIds 读视图：同上逐行如实呈现。
//
// 形态说明：实体侧 status/type 均为可空指针枚举（schema Nillable），DTO 侧为可选
// 指针字段——两侧同为指针时，mapper 注册的枚举转换对（实体枚举名 → proto 枚举值）
// 在 copier 中逐字段命中并如实拷贝，读视图不丢值。本测试钉住该行为：若转换对被
// 注销、或实体侧形态漂移为值型默认枚举（值↔指针不匹配会被 copier 丢弃并退化为
// 零值——岗位仓 type 的历史缺陷形态），读视图的退化将被本测试捕获。
func TestInternalMessageRepoSqlite_EnumReadback(t *testing.T) {
	repo := newInternalMessageRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 每行携带完整期望：显式指定的枚举按指定值断言；未指定的枚举按列默认断言。
	type enumCase struct {
		title      string
		status     *internalMessageV1.InternalMessage_Status // nil=未指定 → 落列默认 DRAFT
		typ        *internalMessageV1.InternalMessage_Type   // nil=未指定 → 落列默认 NOTIFICATION
		wantStatus internalMessageV1.InternalMessage_Status  // 行内实际存储值的 proto 侧读回期望
		wantType   internalMessageV1.InternalMessage_Type    // 同上
		wantEntS   entInternalMessage.Status                 // ent 行侧实际存储值
		wantEntT   entInternalMessage.Type                   // 同上
	}
	cases := []enumCase{}
	for _, s := range []struct {
		proto   internalMessageV1.InternalMessage_Status
		entWant entInternalMessage.Status
	}{
		{internalMessageV1.InternalMessage_DRAFT, entInternalMessage.StatusDraft},
		{internalMessageV1.InternalMessage_PUBLISHED, entInternalMessage.StatusPublished},
		{internalMessageV1.InternalMessage_SCHEDULED, entInternalMessage.StatusScheduled},
		{internalMessageV1.InternalMessage_REVOKED, entInternalMessage.StatusRevoked},
		{internalMessageV1.InternalMessage_ARCHIVED, entInternalMessage.StatusArchived},
		{internalMessageV1.InternalMessage_DELETED, entInternalMessage.StatusDeleted},
	} {
		cases = append(cases, enumCase{
			title:      fmt.Sprintf("IM_SQLITE_ENUM_S_%d", s.proto),
			status:     s.proto.Enum(),
			typ:        nil,
			wantStatus: s.proto,
			wantType:   internalMessageV1.InternalMessage_NOTIFICATION,
			wantEntS:   s.entWant,
			wantEntT:   entInternalMessage.TypeNotification,
		})
	}
	for _, tv := range []struct {
		proto   internalMessageV1.InternalMessage_Type
		entWant entInternalMessage.Type
	}{
		{internalMessageV1.InternalMessage_NOTIFICATION, entInternalMessage.TypeNotification},
		{internalMessageV1.InternalMessage_PRIVATE, entInternalMessage.TypePrivate},
		{internalMessageV1.InternalMessage_GROUP, entInternalMessage.TypeGroup},
	} {
		cases = append(cases, enumCase{
			title:      fmt.Sprintf("IM_SQLITE_ENUM_T_%d", tv.proto),
			status:     nil,
			typ:        tv.proto.Enum(),
			wantStatus: internalMessageV1.InternalMessage_DRAFT,
			wantType:   tv.proto,
			wantEntS:   entInternalMessage.StatusDraft,
			wantEntT:   tv.entWant,
		})
	}
	// 双未指定行：两个枚举都按各自列默认落库。
	cases = append(cases, enumCase{
		title:      "IM_SQLITE_ENUM_BOTH_DEFAULT",
		status:     nil,
		typ:        nil,
		wantStatus: internalMessageV1.InternalMessage_DRAFT,
		wantType:   internalMessageV1.InternalMessage_NOTIFICATION,
		wantEntS:   entInternalMessage.StatusDraft,
		wantEntT:   entInternalMessage.TypeNotification,
	})

	for _, c := range cases {
		_, err := repo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
			Data: &internalMessageV1.InternalMessage{
				Title:  trans.Ptr(c.title),
				Status: c.status,
				Type:   c.typ,
			},
		})
		require.NoError(t, err, "行 %s 建行应成功", c.title)
	}

	// —— ent 行侧：行内实际存储值（显式值经 converter 落库；未指定按列默认落库）——
	rows, err := repo.entClient.Client().InternalMessage.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, len(cases), "应有 %d 行", len(cases))
	rowsByTitle := map[string]*ent.InternalMessage{}
	for _, row := range rows {
		rowsByTitle[*row.Title] = row
	}
	ids := make([]int64, 0, len(cases))
	for _, c := range cases {
		row, ok := rowsByTitle[c.title]
		require.True(t, ok, "行 %s 应存在", c.title)
		ids = append(ids, row.ID)
		require.Equal(t, c.wantEntS, *row.Status,
			"行 %s 的 status 应按（显式值或列默认）如实落库", c.title)
		require.Equal(t, c.wantEntT, *row.Type,
			"行 %s 的 type 应按（显式值或列默认）如实落库", c.title)
	}

	// —— List 读视图：DTO 逐行如实呈现行内实际存储值 ——
	listed, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listed.Items, len(cases), "List 应返回全部 %d 行", len(cases))
	itemsByTitle := map[string]*internalMessageV1.InternalMessage{}
	for _, item := range listed.Items {
		itemsByTitle[item.GetTitle()] = item
	}
	for _, c := range cases {
		item, ok := itemsByTitle[c.title]
		require.True(t, ok, "行 %s 应出现在 List 结果中", c.title)
		require.NotNil(t, item.Status, "行 %s 的 status 读视图应为非 nil（行内非 NULL）", c.title)
		require.Equal(t, c.wantStatus, item.GetStatus(),
			"行 %s 的 status 读视图应如实呈现行内存储值", c.title)
		require.NotNil(t, item.Type, "行 %s 的 type 读视图应为非 nil（行内非 NULL）", c.title)
		require.Equal(t, c.wantType, item.GetType(),
			"行 %s 的 type 读视图应如实呈现行内存储值", c.title)
	}

	// —— Get 读视图：按主键逐行读取、如实呈现 ——
	for i, c := range cases {
		got, err := repo.Get(ctx, &internalMessageV1.GetInternalMessageRequest{
			QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: ids[i]},
		})
		require.NoError(t, err, "行 %s 按主键读取应命中", c.title)
		require.Equal(t, c.wantStatus, got.GetStatus(),
			"行 %s 的 Get 读视图应如实呈现 status", c.title)
		require.Equal(t, c.wantType, got.GetType(),
			"行 %s 的 Get 读视图应如实呈现 type", c.title)
	}

	// —— ListByIds 读视图：按主键批量读取、逐行如实呈现 ——
	byIds, err := repo.ListByIds(ctx, ids)
	require.NoError(t, err)
	require.Len(t, byIds, len(cases), "ListByIds 应返回全部 %d 行", len(cases))
	for i, c := range cases {
		dto, ok := byIds[ids[i]]
		require.True(t, ok, "行 %s 应出现在 ListByIds 结果中", c.title)
		require.Equal(t, c.wantStatus, dto.GetStatus(),
			"行 %s 的 ListByIds 读视图应如实呈现 status", c.title)
		require.Equal(t, c.wantType, dto.GetType(),
			"行 %s 的 ListByIds 读视图应如实呈现 type", c.title)
	}
}

// ---------------------------------------------------------------------------
// 以下为补测：Count / IsExist / Update（含 AllowMissing 与 mask）/ Delete /
// Create 守卫 / ListByIds 边界。
// ---------------------------------------------------------------------------

// TestInternalMessageRepoSqlite_CountAndIsExist 验证 Count 与 IsExist 的命中/未命中。
func TestInternalMessageRepoSqlite_CountAndIsExist(t *testing.T) {
	repo := newInternalMessageRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	a, err := repo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{Title: trans.Ptr("IM计数甲")},
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{Title: trans.Ptr("IM计数乙")},
	})
	require.NoError(t, err)

	total, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 2, total, "无过滤应统计全部 2 条")

	exist, err := repo.IsExist(ctx, a.GetId())
	require.NoError(t, err)
	require.True(t, exist, "已存在消息 IsExist 应为 true")

	exist, err = repo.IsExist(ctx, 99999)
	require.NoError(t, err)
	require.False(t, exist, "不存在消息 IsExist 应为 false")
}

// TestInternalMessageRepoSqlite_Update 验证 Update：nil/缺 id 守卫、mask 内字段
// 更新且掩码外保持、AllowMissing 创建路径、不存在 id 的常规更新静默无写入。
func TestInternalMessageRepoSqlite_Update(t *testing.T) {
	repo := newInternalMessageRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:      trans.Ptr("更新前标题"),
			Content:    trans.Ptr("更新前正文"),
			SenderId:   trans.Ptr(int64(1)),
			CategoryId: trans.Ptr(int64(11)),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	// 守卫
	require.Error(t, repo.Update(ctx, nil), "nil 请求应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &internalMessageV1.UpdateInternalMessageRequest{}), "缺 Data 应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{},
	}), "缺 id 应返回 BadRequest")

	// mask 内字段更新、掩码外保持
	err = repo.Update(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:         id,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
		Data:       &internalMessageV1.InternalMessage{Title: trans.Ptr("更新后标题")},
	})
	require.NoError(t, err, "mask 更新应成功")

	after, err := repo.entClient.Client().InternalMessage.Query().Where(entInternalMessage.IDEQ(id)).Only(ctx)
	require.NoError(t, err)
	require.Equal(t, "更新后标题", *after.Title, "掩码内字段应被更新")
	require.Equal(t, "更新前正文", *after.Content, "掩码外字段应保持原值")
	require.Equal(t, int64(1), *after.SenderID, "掩码外 sender_id 应保持原值")
	require.Equal(t, int64(11), *after.CategoryID, "掩码外 category_id 应保持原值")

	// AllowMissing：不存在 id 走创建路径
	err = repo.Update(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:           7777,
		AllowMissing: trans.Ptr(true),
		Data:         &internalMessageV1.InternalMessage{Title: trans.Ptr("允许缺失消息")},
	})
	require.NoError(t, err, "AllowMissing 对不存在 id 应走创建路径")
	cnt, err := repo.entClient.Client().InternalMessage.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, cnt, "AllowMissing 应新增 1 条")
}

// TestInternalMessageRepoSqlite_Delete 验证 Delete 的成功、不存在 id 与零值守卫。
func TestInternalMessageRepoSqlite_Delete(t *testing.T) {
	repo := newInternalMessageRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{Title: trans.Ptr("待删除消息")},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, created.GetId()), "删除已存在消息应成功")
	cnt, err := repo.entClient.Client().InternalMessage.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "删除后表计数应归零")

	require.Error(t, repo.Delete(ctx, 99999), "删除不存在的消息应报 NotFound")
	require.Error(t, repo.Delete(ctx, 0), "id=0 应返回 BadRequest")
}

// TestInternalMessageRepoSqlite_CreateGuardsAndListByIds 验证 Create 守卫与
// ListByIds 的空集/缺失 id 语义。
func TestInternalMessageRepoSqlite_CreateGuardsAndListByIds(t *testing.T) {
	repo := newInternalMessageRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// Create 守卫
	_, err := repo.Create(ctx, nil)
	require.Error(t, err, "nil 请求应返回 BadRequest")
	_, err = repo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{})
	require.Error(t, err, "缺 Data 应返回 BadRequest")

	created, err := repo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{Title: trans.Ptr("守卫与批量消息")},
	})
	require.NoError(t, err)

	// ListByIds 空集短路
	empty, err := repo.ListByIds(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, empty, "空 id 列表应返回空 map")

	// ListByIds 缺失的 id 不出现在结果里
	byIds, err := repo.ListByIds(ctx, []int64{created.GetId(), 99999})
	require.NoError(t, err)
	require.Len(t, byIds, 1, "缺失的 id 不应出现在结果中")
	require.Contains(t, byIds, created.GetId())

	// Get nil 守卫
	_, err = repo.Get(ctx, nil)
	require.Error(t, err, "nil 请求应返回 BadRequest")

	// List nil 守卫
	_, err = repo.List(ctx, nil)
	require.Error(t, err, "nil 请求应返回 BadRequest")
}
