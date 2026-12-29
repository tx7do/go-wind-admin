package data

import (
	"context"
	"fmt"
	"testing"

	crudViewer "github.com/tx7do/go-crud/viewer"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	entUser "go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/app/admin/service/internal/data/ent/userorgunit"
	"go-wind-admin/app/admin/service/internal/data/ent/userposition"
	"go-wind-admin/app/admin/service/internal/data/ent/userrole"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newUserRepoSqlite 用 enttest helper 构造一个可直接做 CRUD 的 userRepo。
// 白盒构造逐字段复刻 NewUserRepo 的 mapper/converter 初始化，仅将 log 换为
// NopLogger、entClient 换为 SQLite 内存库测试 client。
// Get/List 途经的 ListUserRelationIDs 会触达三个关系子仓
// （userRoleRepo/userOrgUnitRepo/userPositionRepo），在同一 entclient 上
// 内联白盒构造（逐字段复刻各自 New* 构造器）；默认关联模式为 OneToOne，
// membershipRepo 在该模式下不被触及、保持 nil。
func newUserRepoSqlite(t *testing.T) *userRepo {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	userRoleRepo := &UserRoleRepo{
		log:             bLogger.NewHelper(bLogger.NopLogger()),
		entClient:       entClient,
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.UserRole_Status, userrole.Status](permissionV1.UserRole_Status_name, permissionV1.UserRole_Status_value),
	}
	userOrgUnitRepo := &UserOrgUnitRepo{
		log:             bLogger.NewHelper(bLogger.NopLogger()),
		entClient:       entClient,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.UserOrgUnit_Status, userorgunit.Status](identityV1.UserOrgUnit_Status_name, identityV1.UserOrgUnit_Status_value),
	}
	userPositionRepo := &UserPositionRepo{
		log:             bLogger.NewHelper(bLogger.NopLogger()),
		entClient:       entClient,
		statusConverter: mapper.NewEnumTypeConverter[identityV1.UserPosition_Status, userposition.Status](identityV1.UserPosition_Status_name, identityV1.UserPosition_Status_value),
	}
	repo := &userRepo{
		entClient:        entClient,
		log:              bLogger.NewHelper(bLogger.NopLogger()),
		mapper:           mapper.NewCopierMapper[identityV1.User, ent.User](),
		genderConverter:  mapper.NewEnumTypeConverter[identityV1.User_Gender, entUser.Gender](identityV1.User_Gender_name, identityV1.User_Gender_value),
		statusConverter:  mapper.NewEnumTypeConverter[identityV1.User_Status, entUser.Status](identityV1.User_Status_name, identityV1.User_Status_value),
		userRoleRepo:     userRoleRepo,
		userOrgUnitRepo:  userOrgUnitRepo,
		userPositionRepo: userPositionRepo,
	}
	repo.init()
	return repo
}

// TestUserRepoSqlite_Get 验证 userRepo.Get 按主键查询的命中与未命中，
// 以及 status/gender 枚举的落库与读视图回填：实体侧两者均为带列默认值的
// 可空指针枚举、DTO 侧为可选指针字段，mapper 的枚举转换对无法赋入而丢弃，
// 读路径经 queryEnumsAndBackfill 统一回填后如实呈现写入值。
func TestUserRepoSqlite_Get(t *testing.T) {
	repo := newUserRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("sqlite_get_user"),
			Nickname: trans.Ptr("读视图用户"),
			Status:   identityV1.User_LOCKED.Enum(),
			Gender:   identityV1.User_MALE.Enum(),
		},
	})
	require.NoError(t, err, "通过 repo.Create 写入 SQLite 应成功")

	rows, err := repo.entClient.Client().User.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "SQLite 中应有 1 条 user 记录")
	require.Equal(t, entUser.StatusLocked, *rows[0].Status, "proto User_LOCKED 应映射为 ent StatusLocked")
	require.Equal(t, entUser.GenderMale, *rows[0].Gender, "proto User_MALE 应映射为 ent GenderMale")
	createdID := int64(rows[0].ID)

	// 命中：按主键
	gotByID, err := repo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{Id: createdID},
	})
	require.NoError(t, err, "按主键查询已存在记录应命中")
	require.Equal(t, "sqlite_get_user", gotByID.GetUsername(), "命中记录的 username 应与写入一致")
	// 读视图：status/gender 均应经回填如实呈现写入值。
	require.Equal(t, identityV1.User_LOCKED, gotByID.GetStatus(), "读视图应回填 status")
	require.Equal(t, identityV1.User_MALE, gotByID.GetGender(), "读视图应回填 gender")

	// ListUsersByIds：实体已在手的路径同样经 backfillEnumsFrom 回填
	byIds, err := repo.ListUsersByIds(ctx, []int64{createdID})
	require.NoError(t, err, "按主键列表查询应命中")
	require.Len(t, byIds, 1, "按主键列表应命中 1 条")
	require.Equal(t, identityV1.User_LOCKED, byIds[0].GetStatus(), "ListUsersByIds 读视图应回填 status")
	require.Equal(t, identityV1.User_MALE, byIds[0].GetGender(), "ListUsersByIds 读视图应回填 gender")

	// 未命中：不存在的主键
	_, err = repo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{Id: 99999},
	})
	require.Error(t, err, "查询不存在的主键应返回错误")
}

// TestUserRepoSqlite_List 验证 userRepo.List 的分页列表读视图：
// 各行携带不同显式枚举值，读视图按行内实际存储值各自如实回填。
func TestUserRepoSqlite_List(t *testing.T) {
	repo := newUserRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 两条带可区分标记、各自携带不同显式枚举值的记录
	_, err := repo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("MARKERALPHA 用户"),
			Status:   identityV1.User_LOCKED.Enum(),
			Gender:   identityV1.User_MALE.Enum(),
		},
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("MARKERBETA 用户"),
			Status:   identityV1.User_EXPIRED.Enum(),
			Gender:   identityV1.User_FEMALE.Enum(),
		},
	})
	require.NoError(t, err)

	// 无过滤：应返回全部 2 条
	all, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), all.Total, "无过滤时应统计全部 2 条")
	require.Len(t, all.Items, 2, "无过滤时应返回 2 条")
	for _, item := range all.Items {
		// 列表读视图：枚举按行内实际存储值回填，随标记行各自如实呈现。
		switch item.GetUsername() {
		case "MARKERALPHA 用户":
			require.Equal(t, identityV1.User_LOCKED, item.GetStatus(), "MARKERALPHA 行读视图应回填 status=LOCKED")
			require.Equal(t, identityV1.User_MALE, item.GetGender(), "MARKERALPHA 行读视图应回填 gender=MALE")
		case "MARKERBETA 用户":
			require.Equal(t, identityV1.User_EXPIRED, item.GetStatus(), "MARKERBETA 行读视图应回填 status=EXPIRED")
			require.Equal(t, identityV1.User_FEMALE, item.GetGender(), "MARKERBETA 行读视图应回填 gender=FEMALE")
		default:
			t.Fatalf("意外的 username: %q", item.GetUsername())
		}
	}
}

// ---------------------------------------------------------------------------
// 以下为补测：CRUD 全链路、守卫分支、关系过滤、登录 identifier 解析等缺口。
// 统一使用 NewUserRepoForTest（repo_testkit15.go，含 membershipRepo 及三个关系子仓）。
// ---------------------------------------------------------------------------

// tenantCtx 构造租户上下文（uid/tid 均非零），用于钉住"按 username 查询/删除仅限
// 具名租户上下文"的闸门分支。
func userRepoTenantCtx(ctx context.Context, uid, tid int64) context.Context {
	return crudViewer.WithContext(ctx, crudViewer.NewUserContext(uid, tid, 0, "", nil))
}

// TestUserRepoSqlite_Count 验证 Count 的全表计数与过滤计数。
func TestUserRepoSqlite_Count(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("COUNT_ALPHA 甲")},
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("COUNT_BETA 乙")},
	})
	require.NoError(t, err)

	total, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 2, total, "无过滤应统计全部 2 条")

	filtered, err := repo.Count(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: `{"username__contains":"ALPHA"}`,
		},
	})
	require.NoError(t, err)
	require.Equal(t, 1, filtered, "contains 过滤应只统计命中行")
}

// TestUserRepoSqlite_UserExists 验证 UserExists 按 id / username 的命中与未命中，
// 以及两条闸门：平台上下文按 username 查询被拒、无效 QueryBy 类型被拒。
func TestUserRepoSqlite_UserExists(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	const tenantID = int64(42)
	tenantCtx := userRepoTenantCtx(sysCtx, 7, tenantID)

	_, err := repo.Create(tenantCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("exists_user")},
	})
	require.NoError(t, err, "租户上下文建用户应成功（tenant_id 由隐私层强制覆盖）")

	// 按 id：命中
	byID, err := repo.UserExists(sysCtx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Id{Id: 1},
	})
	require.NoError(t, err)
	require.True(t, byID.GetExist(), "首个用户的主键应为 1 且存在")

	// 按 id：未命中（Exist=false 且不报错）
	byID, err = repo.UserExists(sysCtx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Id{Id: 99999},
	})
	require.NoError(t, err)
	require.False(t, byID.GetExist(), "不存在的主键应返回 Exist=false")

	// 按 username：平台上下文（系统 viewer 无租户）被拒
	_, err = repo.UserExists(sysCtx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: "exists_user"},
	})
	require.Error(t, err, "平台上下文按 username 查存在性应返回 BadRequest")

	// 按 username：租户上下文命中
	resp, err := repo.UserExists(tenantCtx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: "exists_user"},
	})
	require.NoError(t, err)
	require.True(t, resp.GetExist(), "租户上下文按 username 应命中本租户用户")

	// 按 username：其他租户上下文不命中（租户隔离）
	resp, err = repo.UserExists(userRepoTenantCtx(sysCtx, 7, tenantID+1), &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: "exists_user"},
	})
	require.NoError(t, err)
	require.False(t, resp.GetExist(), "其他租户上下文按 username 不应命中（租户隔离）")

	// 无效 QueryBy 类型
	_, err = repo.UserExists(sysCtx, &identityV1.UserExistsRequest{})
	require.Error(t, err, "空 QueryBy 应返回 BadRequest")
}

// TestUserRepoSqlite_GetByUsernameTenantScope 验证 Get 按 username 查询的租户闸门
// 与命中语义（username 仅在 (tenant_id, username) 维度唯一）。
func TestUserRepoSqlite_GetByUsernameTenantScope(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	const tenantID = int64(42)
	tenantCtx := userRepoTenantCtx(sysCtx, 7, tenantID)

	_, err := repo.Create(tenantCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("scoped_user")},
	})
	require.NoError(t, err)

	// 平台/系统上下文按 username 查询被拒
	_, err = repo.Get(sysCtx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Username{Username: "scoped_user"},
	})
	require.Error(t, err, "系统上下文按 username 查询应返回 BadRequest")

	// 租户上下文命中
	got, err := repo.Get(tenantCtx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Username{Username: "scoped_user"},
	})
	require.NoError(t, err, "租户上下文按 username 查询应命中")
	require.Equal(t, "scoped_user", got.GetUsername())
	require.Equal(t, tenantID, got.GetTenantId(), "命中行的租户应为查询租户")

	// 租户上下文按 username 未命中
	_, err = repo.Get(tenantCtx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Username{Username: "no_such_user"},
	})
	require.Error(t, err)

	// Get nil 守卫
	_, err = repo.Get(tenantCtx, nil)
	require.Error(t, err, "nil 请求应返回 BadRequest")
}

// TestUserRepoSqlite_CreateGuardsAndUniqueness 验证 Create 的 nil 守卫与
// (tenant_id, username) 唯一约束冲突路径。
func TestUserRepoSqlite_CreateGuardsAndUniqueness(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	// nil 守卫
	_, err := repo.Create(sysCtx, nil)
	require.Error(t, err, "nil 请求应返回 BadRequest")
	_, err = repo.Create(sysCtx, &identityV1.CreateUserRequest{})
	require.Error(t, err, "缺 Data 应返回 BadRequest")
	_, err = repo.CreateWithTx(nil, nil, nil)
	require.Error(t, err, "CreateWithTx nil 数据应返回 BadRequest")

	// 同租户重复 username 撞唯一索引
	tenantCtx := userRepoTenantCtx(sysCtx, 7, 42)
	_, err = repo.Create(tenantCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("dup_user")},
	})
	require.NoError(t, err)
	_, err = repo.Create(tenantCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("dup_user")},
	})
	require.Error(t, err, "同租户重复 username 应撞 (tenant_id, username) 唯一索引")
}

// TestUserRepoSqlite_Update_PartialAndGuards 验证 Update：
// nil/缺 id 守卫、带 mask 部分更新不丢掩码外字段、关系字段不在 mask 时不动关联。
func TestUserRepoSqlite_Update_PartialAndGuards(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("update_user"),
			Nickname: trans.Ptr("更新前昵称"),
			Email:    trans.Ptr("update_user@x.com"),
			RoleIds:  []int64{201, 202},
		},
	})
	require.NoError(t, err, "建用户（带角色关联）应成功")
	uid := created.GetId()

	// 创建时的角色关联应落库
	roleIDs, err := repo.ListRoleIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{201, 202}, roleIDs, "创建载荷的 role_ids 应落库")

	// 守卫：nil / 缺 Data / 缺 id
	require.Error(t, repo.Update(sysCtx, nil), "nil 请求应返回 BadRequest")
	require.Error(t, repo.Update(sysCtx, &identityV1.UpdateUserRequest{}), "缺 Data 应返回 BadRequest")
	require.Error(t, repo.Update(sysCtx, &identityV1.UpdateUserRequest{Data: &identityV1.User{}}),
		"缺 id 应返回 BadRequest")

	// 带 mask 部分更新：只动 nickname；email 与角色关联保持原值
	err = repo.Update(sysCtx, &identityV1.UpdateUserRequest{
		Id:         uid,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
		Data: &identityV1.User{
			Nickname: trans.Ptr("更新后昵称"),
			Email:    trans.Ptr("should-not-write@x.com"),
			RoleIds:  []int64{999},
		},
	})
	require.NoError(t, err, "部分更新应成功")

	after, err := repo.entClient.Client().User.Query().Where(entUser.IDEQ(uid)).Only(sysCtx)
	require.NoError(t, err)
	require.Equal(t, "更新后昵称", *after.Nickname, "掩码内字段应被更新")
	require.Equal(t, "update_user@x.com", *after.Email, "掩码外字段 email 应保持原值")

	roleIDs, err = repo.ListRoleIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{201, 202}, roleIDs, "role_ids 不在掩码内时不得清空既有角色关联")
}

// TestUserRepoSqlite_Update_RelationMask 验证关系字段在 mask 内时的
// delete-then-insert 整体替换语义（含清空）。
func TestUserRepoSqlite_Update_RelationMask(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:   trans.Ptr("relation_mask_user"),
			RoleIds:    []int64{301},
			OrgUnitIds: []int64{401},
		},
	})
	require.NoError(t, err)
	uid := created.GetId()

	// 替换：mask 含 role_ids/org_unit_ids，落新集
	err = repo.Update(sysCtx, &identityV1.UpdateUserRequest{
		Id:         uid,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"role_ids", "org_unit_ids"}},
		Data: &identityV1.User{
			RoleIds:    []int64{302, 303},
			OrgUnitIds: []int64{402},
		},
	})
	require.NoError(t, err)

	roleIDs, err := repo.ListRoleIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{302, 303}, roleIDs, "mask 内的关系应整体替换为新集")
	orgIDs, err := repo.ListOrgUnitIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{402}, orgIDs, "mask 内的组织关联应整体替换为新集")

	// 显式提交空集（mask 含 role_id、Data 无关系值）：assignUserRelations 对全空
	// 关联集短路返回，既有关联保持——user 仓的清空语义是"提交了非空新集才整体替换"，
	// 空集不清空（与 permission 仓的显式清空语义不同，此处钉住现状）。
	err = repo.Update(sysCtx, &identityV1.UpdateUserRequest{
		Id:         uid,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"role_id"}},
		Data:       &identityV1.User{},
	})
	require.NoError(t, err)
	roleIDs, err = repo.ListRoleIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{302, 303}, roleIDs, "空关系集不清空既有关联（现状语义）")

	// position_ids 单独替换
	err = repo.Update(sysCtx, &identityV1.UpdateUserRequest{
		Id:         uid,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"position_ids"}},
		Data:       &identityV1.User{PositionIds: []int64{501, 502}},
	})
	require.NoError(t, err)
	posIDs, err := repo.ListPositionIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{501, 502}, posIDs, "position_ids 应整体替换")
}

// TestUserRepoSqlite_Update_EmailMobileMasked 验证列表脱敏掩码回写拦截：
// 含 '*' 的 email/mobile 视为掩码串，跳过写入并从 mask 剔除。
func TestUserRepoSqlite_Update_EmailMobileMasked(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("masked_contact_user"),
			Email:    trans.Ptr("real@x.com"),
			Mobile:   trans.Ptr("13800000000"),
		},
	})
	require.NoError(t, err)
	uid := created.GetId()

	err = repo.Update(sysCtx, &identityV1.UpdateUserRequest{
		Id:         uid,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"email", "mobile", "nickname"}},
		Data: &identityV1.User{
			Nickname: trans.Ptr("掩码回写守卫"),
			Email:    trans.Ptr("re***@x.com"),
			Mobile:   trans.Ptr("138*****00"),
		},
	})
	require.NoError(t, err, "含掩码串的更新不应报错（掩码字段被跳过）")

	after, err := repo.entClient.Client().User.Query().Where(entUser.IDEQ(uid)).Only(sysCtx)
	require.NoError(t, err)
	require.Equal(t, "real@x.com", *after.Email, "掩码串 email 不得入库")
	require.Equal(t, "13800000000", *after.Mobile, "掩码串 mobile 不得入库")
	require.Equal(t, "掩码回写守卫", *after.Nickname, "正常字段照常更新")
}

// TestUserRepoSqlite_Update_AllowMissing 验证 AllowMissing=true 时对不存在 id
// 走创建路径（UpdatedBy 转 CreatedBy）。
func TestUserRepoSqlite_Update_AllowMissing(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	updatedBy := int64(88)
	err := repo.Update(sysCtx, &identityV1.UpdateUserRequest{
		Id:           7777,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.User{
			Username:  trans.Ptr("allow_missing_user"),
			UpdatedBy: &updatedBy,
		},
	})
	require.NoError(t, err, "AllowMissing 对不存在 id 应走创建路径")

	rows, err := repo.entClient.Client().User.Query().All(sysCtx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "应按创建路径落库 1 条")
	require.Equal(t, "allow_missing_user", *rows[0].Username)
	require.NotNil(t, rows[0].CreatedBy, "AllowMissing 创建路径应把 UpdatedBy 转 CreatedBy")
	require.Equal(t, updatedBy, *rows[0].CreatedBy)
}

// TestUserRepoSqlite_Update_NilMask 全量更新（无 mask）：nil mask 守卫初始化空 mask，
// mutate 回调显式字段照常写入。
func TestUserRepoSqlite_Update_NilMask(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("nil_mask_user"),
			Remark:   trans.Ptr("更新前备注"),
		},
	})
	require.NoError(t, err)
	uid := created.GetId()

	err = repo.Update(sysCtx, &identityV1.UpdateUserRequest{
		Id: uid,
		Data: &identityV1.User{
			Username: trans.Ptr("nil_mask_user"),
			Remark:   trans.Ptr("更新后备注"),
		},
	})
	require.NoError(t, err, "无 mask 全量更新应成功")

	after, err := repo.entClient.Client().User.Query().Where(entUser.IDEQ(uid)).Only(sysCtx)
	require.NoError(t, err)
	require.Equal(t, "更新后备注", *after.Remark, "全量更新应写入载荷字段")
	require.Equal(t, "nil_mask_user", *after.Username, "username 不在更新回调内应保持原值")
}

// TestUserRepoSqlite_Delete 验证 Delete：按 id 删除并级联清关系、按 username 删除的
// 租户闸门与命中、不存在 id 报错。
func TestUserRepoSqlite_Delete(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("delete_user"),
			RoleIds:     []int64{601},
			OrgUnitIds:  []int64{602},
			PositionIds: []int64{603},
		},
	})
	require.NoError(t, err)
	uid := created.GetId()

	require.NoError(t, repo.Delete(sysCtx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Id{Id: uid},
	}), "按 id 删除应成功")

	cnt, err := repo.entClient.Client().User.Query().Count(sysCtx)
	require.NoError(t, err)
	require.Zero(t, cnt, "删除后 users 表计数应归零")
	roleCnt, err := repo.entClient.Client().UserRole.Query().Where(userrole.UserIDEQ(uid)).Count(sysCtx)
	require.NoError(t, err)
	require.Zero(t, roleCnt, "删除用户应级联清角色关联")
	orgCnt, err := repo.entClient.Client().UserOrgUnit.Query().Where(userorgunit.UserIDEQ(uid)).Count(sysCtx)
	require.NoError(t, err)
	require.Zero(t, orgCnt, "删除用户应级联清组织关联")
	posCnt, err := repo.entClient.Client().UserPosition.Query().Where(userposition.UserIDEQ(uid)).Count(sysCtx)
	require.NoError(t, err)
	require.Zero(t, posCnt, "删除用户应级联清岗位关联")

	// 不存在的 id → NotFound
	err = repo.Delete(sysCtx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Id{Id: 99999},
	})
	require.Error(t, err, "删除不存在的用户应报错")

	// 按 username：平台上下文被拒
	tenantCtx := userRepoTenantCtx(sysCtx, 7, 42)
	_, err = repo.Create(tenantCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("delete_by_name")},
	})
	require.NoError(t, err)
	err = repo.Delete(sysCtx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Username{Username: "delete_by_name"},
	})
	require.Error(t, err, "平台上下文按 username 删除应返回 BadRequest")

	// 按 username：租户上下文命中
	err = repo.Delete(tenantCtx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Username{Username: "delete_by_name"},
	})
	require.NoError(t, err, "租户上下文按 username 删除应成功")
	cnt, err = repo.entClient.Client().User.Query().Count(sysCtx)
	require.NoError(t, err)
	require.Zero(t, cnt, "按 username 删除后表内应无残留")
}

// TestUserRepoSqlite_AssignRelationWrappers 验证六个 Assign 包装方法与
// ListXxxIDsByUserID / ListUserRelationIDs 的读写闭环。
func TestUserRepoSqlite_AssignRelationWrappers(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("assign_wrappers_user")},
	})
	require.NoError(t, err)
	uid := created.GetId()

	// 单数 AssignUserRole / AssignUserOrgUnit / AssignUserPosition
	require.NoError(t, repo.AssignUserRole(sysCtx, &permissionV1.UserRole{
		UserId: trans.Ptr(uid), RoleId: trans.Ptr(int64(701)),
	}), "AssignUserRole 应成功")
	require.NoError(t, repo.AssignUserOrgUnit(sysCtx, &identityV1.UserOrgUnit{
		UserId: trans.Ptr(uid), OrgUnitId: trans.Ptr(int64(702)),
	}), "AssignUserOrgUnit 应成功")
	require.NoError(t, repo.AssignUserPosition(sysCtx, &identityV1.UserPosition{
		UserId: trans.Ptr(uid), PositionId: trans.Ptr(int64(703)),
	}), "AssignUserPosition 应成功")

	roleIDs, err := repo.ListRoleIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{701}, roleIDs)
	orgIDs, err := repo.ListOrgUnitIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{702}, orgIDs)
	posIDs, err := repo.ListPositionIDsByUserID(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{703}, posIDs)

	// 复数 AssignUserRoles / AssignUserOrgUnits / AssignUserPositions（整体替换）
	require.NoError(t, repo.AssignUserRoles(sysCtx, uid, []*permissionV1.UserRole{
		{UserId: trans.Ptr(uid), RoleId: trans.Ptr(int64(801))},
		{UserId: trans.Ptr(uid), RoleId: trans.Ptr(int64(802))},
	}), "AssignUserRoles 应整体替换")
	require.NoError(t, repo.AssignUserOrgUnits(sysCtx, uid, []*identityV1.UserOrgUnit{
		{UserId: trans.Ptr(uid), OrgUnitId: trans.Ptr(int64(803))},
	}), "AssignUserOrgUnits 应整体替换")
	require.NoError(t, repo.AssignUserPositions(sysCtx, uid, []*identityV1.UserPosition{
		{UserId: trans.Ptr(uid), PositionId: trans.Ptr(int64(804))},
	}), "AssignUserPositions 应整体替换")

	// ListUserRelationIDs 聚合三组
	r, p, o, err := repo.ListUserRelationIDs(sysCtx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{801, 802}, r)
	require.ElementsMatch(t, []int64{804}, p)
	require.ElementsMatch(t, []int64{803}, o)

	// userID=0 短路
	r, p, o, err = repo.ListUserRelationIDs(sysCtx, 0)
	require.NoError(t, err)
	require.Empty(t, r)
	require.Empty(t, p)
	require.Empty(t, o)
}

// TestUserRepoSqlite_ListRelationFilters 验证 List 的关系过滤：
// role_id / org_unit_ids / position_ids 条件转译为用户 id 集合过滤（OneToOne 模式），
// 且无命中时直接返回空结果。
func TestUserRepoSqlite_ListRelationFilters(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	u1, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("REL_FILTER_A"), RoleIds: []int64{18001}, OrgUnitIds: []int64{19001}},
	})
	require.NoError(t, err)
	u2, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("REL_FILTER_B"), RoleIds: []int64{18002}, OrgUnitIds: []int64{19001}},
	})
	require.NoError(t, err)

	listByRole := func(t *testing.T, field string, value string) *identityV1.ListUserResponse {
		t.Helper()
		resp, err := repo.List(sysCtx, &paginationV1.PagingRequest{
			FilteringType: &paginationV1.PagingRequest_FilterExpr{
				FilterExpr: &paginationV1.FilterExpr{
					Type: paginationV1.ExprType_AND,
					Conditions: []*paginationV1.FilterCondition{{
						Field:      field,
						Op:         paginationV1.Operator_EQ,
						ValueOneof: &paginationV1.FilterCondition_Value{Value: value},
					}},
				},
			},
		})
		require.NoError(t, err)
		return resp
	}

	// role_id=18001 → 只命中 u1
	resp := listByRole(t, "role_id", "18001")
	require.Equal(t, int64(1), resp.GetTotal())
	require.Len(t, resp.GetItems(), 1)
	require.Equal(t, u1.GetId(), resp.GetItems()[0].GetId())
	require.NotEmpty(t, resp.GetItems()[0].GetRoleIds(), "列表读视图应回填角色关联")

	// role_id=18002 → 只命中 u2
	resp = listByRole(t, "role_id", "18002")
	require.Equal(t, int64(1), resp.GetTotal())
	require.Equal(t, u2.GetId(), resp.GetItems()[0].GetId())

	// org_unit_ids 复数过滤：19001 下两个用户都命中
	resp, err = repo.List(sysCtx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{{
					Field:  "org_unit_ids",
					Op:     paginationV1.Operator_IN,
					Values: []string{"19001"},
				}},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), resp.GetTotal(), "org_unit_ids 过滤应命中两个同组织用户")

	// 无命中：关系过滤无匹配用户 → 直接返回空结果
	resp, err = repo.List(sysCtx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{{
					Field:      "role_id",
					Op:         paginationV1.Operator_EQ,
					ValueOneof: &paginationV1.FilterCondition_Value{Value: "99999"},
				}},
			},
		},
	})
	require.NoError(t, err)
	require.Zero(t, resp.GetTotal(), "关系过滤无匹配应返回空结果")
	require.Empty(t, resp.GetItems())

	// List nil 守卫
	_, err = repo.List(sysCtx, nil)
	require.Error(t, err, "nil 请求应返回 BadRequest")
}

// TestUserRepoSqlite_QueryUserIDsByRelationOneToMany 直接覆盖一对多关系模式下的
// 用户 id 聚合查询与交集语义（DefaultUserTenantRelationType 恒为 OneToOne，
// 该分支生产入口不可达，白盒直调钉住逻辑）。
func TestUserRepoSqlite_QueryUserIDsByRelationOneToMany(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	const (
		uidA = int64(21001)
		uidB = int64(21002)
	)

	// uidA：角色 22001 + 组织 23001；uidB：仅角色 22001
	require.NoError(t, repo.membershipRepo.AssignTenantMembershipWith(sysCtx, &identityV1.Membership{
		UserId:     trans.Ptr(uidA),
		RoleIds:    []int64{22001},
		OrgUnitIds: []int64{23001},
		Status:     trans.Ptr(identityV1.Membership_ACTIVE),
	}), "uidA 分配 membership 应成功")
	require.NoError(t, repo.membershipRepo.AssignTenantMembershipWith(sysCtx, &identityV1.Membership{
		UserId:  trans.Ptr(uidB),
		RoleIds: []int64{22001},
		Status:  trans.Ptr(identityV1.Membership_ACTIVE),
	}), "uidB 分配 membership 应成功")

	// 全空入参短路
	ids, err := repo.queryUserIDsByRelationIDs(sysCtx, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, ids, "全空关系入参应返回 nil")

	// 仅角色过滤：两人都命中
	ids, err = repo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(sysCtx, []int64{22001}, nil, nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{uidA, uidB}, ids)

	// 角色 + 组织交集：只命中 uidA
	ids, err = repo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(sysCtx, []int64{22001}, []int64{23001}, nil)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{uidA}, ids, "角色与组织的交集应只含 uidA")

	// 交集为空：无交集应返回空集
	ids, err = repo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(sysCtx, []int64{99999}, []int64{23001}, nil)
	require.NoError(t, err)
	require.Empty(t, ids, "无交集应返回空集")

	// assignMembershipRelations / removeMembershipRelations 直调（OneToMany 模式的
	// 创建/删除联动，生产入口同样被常量钉死，白盒直调覆盖）。
	uidC := int64(21003)
	tx, err := repo.entClient.Client().Tx(sysCtx)
	require.NoError(t, err)
	require.NoError(t, repo.assignMembershipRelations(sysCtx, tx, 42, uidC, []int64{22001}, []int64{23001}, nil),
		"assignMembershipRelations 应落 membership 与关联")
	require.NoError(t, tx.Commit())
	msID, err := repo.membershipRepo.GetMembershipIDByUserID(userRepoTenantCtx(sysCtx, uidC, 42), uidC)
	require.NoError(t, err)
	require.NotZero(t, msID, "联动写入的 membership 应可按 (租户, 用户) 命中")

	tx, err = repo.entClient.Client().Tx(sysCtx)
	require.NoError(t, err)
	// 清理链路经 queryMembershipID，需要具名租户上下文（tenant_id 由 assign 写为 42）
	require.NoError(t, repo.removeMembershipRelations(userRepoTenantCtx(sysCtx, uidC, 42), tx, uidC),
		"removeMembershipRelations 应清空关联")
	require.NoError(t, tx.Commit())
	_, err = repo.membershipRepo.GetMembershipIDByUserID(userRepoTenantCtx(sysCtx, uidC, 42), uidC)
	require.Error(t, err, "清理后 membership 应不存在")
}

// TestUserRepoSqlite_CountByTenantIDs 验证批量租户用户数统计（不存在的租户隐含 0）。
func TestUserRepoSqlite_CountByTenantIDs(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	for i, tid := range []int64{1, 1, 2} {
		_, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
			Data: &identityV1.User{
				Username: trans.Ptr(fmt.Sprintf("tenant_count_user_%d", i)),
				TenantId: trans.Ptr(tid),
			},
		})
		require.NoError(t, err)
	}

	counts, err := repo.CountByTenantIDs(sysCtx, []int64{1, 2, 3})
	require.NoError(t, err)
	require.Equal(t, 2, counts[1], "租户 1 应有 2 个用户")
	require.Equal(t, 1, counts[2], "租户 2 应有 1 个用户")
	require.Equal(t, 0, counts[3], "不存在的租户隐含 0")

	empty, err := repo.CountByTenantIDs(sysCtx, nil)
	require.NoError(t, err)
	require.Empty(t, empty, "空入参应返回空 map")
}

// TestUserRepoSqlite_FindUsernameByIdentifier 验证登录 identifier 智能解析：
// 含 @ 按 email 查、纯数字按 mobile 查（多行命中拒绝）、其余原样透传。
func TestUserRepoSqlite_FindUsernameByIdentifier(t *testing.T) {
	repo := NewUserRepoForTest(enttest.NewEntClientForTest(t))
	sysCtx := enttest.NewSystemContext(context.Background())

	const tenantID = int64(100)

	// 邮箱命中
	u1, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("by_email"),
			Email:    trans.Ptr("alpha@x.com"),
			TenantId: trans.Ptr(tenantID),
		},
	})
	require.NoError(t, err)

	// 手机号命中
	u2, err := repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("by_mobile"),
			Mobile:   trans.Ptr("13800000001"),
			TenantId: trans.Ptr(tenantID),
		},
	})
	require.NoError(t, err)

	// 手机号歧义：同租户两行同手机号 → 拒绝
	_, err = repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("by_mobile_dup"),
			Mobile:   trans.Ptr("13800000002"),
			TenantId: trans.Ptr(tenantID),
		},
	})
	require.NoError(t, err)
	_, err = repo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("by_mobile_dup2"),
			Mobile:   trans.Ptr("13800000002"),
			TenantId: trans.Ptr(tenantID),
		},
	})
	require.NoError(t, err)

	// email 命中
	username, userID, err := repo.FindUsernameByIdentifier(sysCtx, tenantID, "alpha@x.com")
	require.NoError(t, err)
	require.Equal(t, "by_email", username)
	require.Equal(t, u1.GetId(), userID)

	// email 未命中：原样透传（防枚举，交给统一失败路径）
	username, userID, err = repo.FindUsernameByIdentifier(sysCtx, tenantID, "nobody@x.com")
	require.NoError(t, err)
	require.Equal(t, "nobody@x.com", username)
	require.Zero(t, userID)

	// mobile 单行命中
	username, userID, err = repo.FindUsernameByIdentifier(sysCtx, tenantID, "13800000001")
	require.NoError(t, err)
	require.Equal(t, "by_mobile", username)
	require.Equal(t, u2.GetId(), userID)

	// mobile 多行命中：数据歧义应拒绝
	_, _, err = repo.FindUsernameByIdentifier(sysCtx, tenantID, "13800000002")
	require.Error(t, err, "手机号命中多行应报错拒绝登录")

	// mobile 未命中：原样透传
	username, userID, err = repo.FindUsernameByIdentifier(sysCtx, tenantID, "13900000000")
	require.NoError(t, err)
	require.Equal(t, "13900000000", username)
	require.Zero(t, userID)

	// 普通 username：原样透传、不反查
	username, userID, err = repo.FindUsernameByIdentifier(sysCtx, tenantID, "plain_user")
	require.NoError(t, err)
	require.Equal(t, "plain_user", username)
	require.Zero(t, userID)
}
