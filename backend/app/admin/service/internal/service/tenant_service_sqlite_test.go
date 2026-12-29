// TenantService 的 SQLite 内存库集成测试（白盒，包内测试）。
//
// 覆盖目标：
//   - List / Get 的 enrichment：AdminUserName（经 userRepo.ListUsersByIds 桩回填）
//     与 MemberCount（经 userRepo.CountByTenantIDs 桩回填）；无 admin 的租户不回填用户名。
//   - TenantExists 的 code / name 各自唯一冲突检测（OR 语义）。
//   - Create / Delete 基本路径：Create 走 auth.FromContext 操作人注入（CreatedBy 回填），
//     Delete 后列表清空。
//
// 跳过项：CreateTenantWithAdminUser（涉 userCredentialsRepo 密码哈希与 authorizer
// 重置链路，本批次不测，构造时对应字段置 nil）；GetUsage/CleanupData 未在覆盖范围。
package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/authorizer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-admin/api/gen/go/permission/service/v1"

	"go-wind-admin/pkg/constants"
	"go-wind-admin/pkg/middleware/auth"
)

// tenantServiceUserRepoStub 是 TenantService enrichment 专用的 data.UserRepo 桩：
// 嵌入接口获得默认方法集（未覆写方法一旦被调用即 nil 接口 panic，测试即失败），
// 只覆写 enrichment 路径会用到的 ListUsersByIds / CountByTenantIDs，
// 按 id 机械返回占位用户与固定计数，验证回填链路而非用户数据本身。
type tenantServiceUserRepoStub struct {
	data.UserRepo
}

func (s *tenantServiceUserRepoStub) ListUsersByIds(_ context.Context, ids []int64) ([]*identityV1.User, error) {
	users := make([]*identityV1.User, 0, len(ids))
	for _, id := range ids {
		users = append(users, &identityV1.User{
			Id:       trans.Ptr(id),
			Username: trans.Ptr(fmt.Sprintf("stub-admin-%d", id)),
		})
	}
	return users, nil
}

func (s *tenantServiceUserRepoStub) CountByTenantIDs(_ context.Context, tenantIDs []int64) (map[int64]int, error) {
	counts := make(map[int64]int, len(tenantIDs))
	for _, id := range tenantIDs {
		counts[id] = 3
	}
	return counts, nil
}

// tenantAdminCtx 平台管理员操作者上下文（四读口已收平台闸）。
func tenantPlatAdminCtx(ctx context.Context) context.Context {
	return auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 4242, IsPlatformAdmin: trans.Ptr(true)})
}

// newTenantServiceForTest 白盒复刻 NewTenantService 的字段初始化：
// log 换 NopLogger，repo 用 testkit 构造器，userRepo 用本文件桩；
// userCredentialsRepo / authorizer 仅 CreateTenantWithAdminUser 使用，置 nil。

func newTenantServiceForTest(t *testing.T) *TenantService {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	return &TenantService{
		log:                 bLogger.NewHelper(bLogger.NopLogger()),
		tenantRepo:          data.NewTenantRepoForTest(entClient),
		tenantUsageRepo:     data.NewTenantUsageRepoForTest(entClient, nil),
		userRepo:            &tenantServiceUserRepoStub{},
		userCredentialsRepo: nil,
		roleRepo:            data.NewRoleRepoForTest(entClient),
		authorizer:          nil,
	}
}

// TestTenantServiceSqlite_ListEnrichment 验证 List 的 AdminUserName / MemberCount 回填：
// 带 adminUserId 的租户回填占位用户名，未带的保持空；MemberCount 对两条均回填桩计数。
func TestTenantServiceSqlite_ListEnrichment(t *testing.T) {
	svc := newTenantServiceForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	withAdmin, err := svc.tenantRepo.Create(ctx, &identityV1.Tenant{
		Name:        trans.Ptr("TenantSvc 富集租户甲"),
		Code:        trans.Ptr("TENANTSVC_ENRICH_A"),
		Status:      identityV1.Tenant_ON.Enum(),
		Type:        identityV1.Tenant_TRIAL.Enum(),
		AuditStatus: identityV1.Tenant_APPROVED.Enum(),
		AdminUserId: trans.Ptr(int64(9901)),
	})
	require.NoError(t, err)
	require.NotNil(t, withAdmin)

	withoutAdmin, err := svc.tenantRepo.Create(ctx, &identityV1.Tenant{
		Name:        trans.Ptr("TenantSvc 富集租户乙"),
		Code:        trans.Ptr("TENANTSVC_ENRICH_B"),
		Status:      identityV1.Tenant_ON.Enum(),
		Type:        identityV1.Tenant_TRIAL.Enum(),
		AuditStatus: identityV1.Tenant_APPROVED.Enum(),
	})
	require.NoError(t, err)
	require.NotNil(t, withoutAdmin)

	resp, err := svc.List(tenantPlatAdminCtx(ctx), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), resp.GetTotal(), "两条租户都应出现在列表中")
	require.Len(t, resp.GetItems(), 2)

	for _, item := range resp.GetItems() {
		require.NotNil(t, item.MemberCount, "MemberCount 应回填桩计数")
		require.EqualValues(t, 3, item.GetMemberCount(), "MemberCount 应为桩返回的固定计数")
		switch item.GetCode() {
		case "TENANTSVC_ENRICH_A":
			require.Equal(t, "stub-admin-9901", item.GetAdminUserName(),
				"带 adminUserId 的租户应回填占位管理员用户名")
		case "TENANTSVC_ENRICH_B":
			require.Empty(t, item.GetAdminUserName(),
				"未带 adminUserId 的租户不应回填管理员用户名")
		default:
			t.Fatalf("列表中出现未创建的租户 code=%q", item.GetCode())
		}
	}
}

// TestTenantServiceSqlite_GetEnrichment 验证 Get 单条查询的 enrichment 回填。
func TestTenantServiceSqlite_GetEnrichment(t *testing.T) {
	svc := newTenantServiceForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.tenantRepo.Create(ctx, &identityV1.Tenant{
		Name:        trans.Ptr("TenantSvc 富集租户丙"),
		Code:        trans.Ptr("TENANTSVC_ENRICH_C"),
		Status:      identityV1.Tenant_ON.Enum(),
		Type:        identityV1.Tenant_TRIAL.Enum(),
		AuditStatus: identityV1.Tenant_APPROVED.Enum(),
		AdminUserId: trans.Ptr(int64(9902)),
	})
	require.NoError(t, err)
	require.NotNil(t, created.Id)

	resp, err := svc.Get(tenantPlatAdminCtx(ctx), &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, "TenantSvc 富集租户丙", resp.GetName())
	require.Equal(t, "stub-admin-9902", resp.GetAdminUserName(),
		"Get 应对 adminUserId 命中的租户回填占位管理员用户名")
	require.EqualValues(t, 3, resp.GetMemberCount(), "Get 应回填 MemberCount 桩计数")
}

// TestTenantServiceSqlite_TenantExists 验证 code / name 各自唯一的冲突检测：
// 任一命中即存在；两者皆空时按存在任意行处理；未命中返回不存在。
func TestTenantServiceSqlite_TenantExists(t *testing.T) {
	svc := newTenantServiceForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := svc.tenantRepo.Create(ctx, &identityV1.Tenant{
		Name:        trans.Ptr("TenantSvc 存在性租户甲"),
		Code:        trans.Ptr("TENANTSVC_EXISTS_A"),
		Status:      identityV1.Tenant_ON.Enum(),
		Type:        identityV1.Tenant_TRIAL.Enum(),
		AuditStatus: identityV1.Tenant_APPROVED.Enum(),
	})
	require.NoError(t, err)

	byCode, err := svc.TenantExists(tenantPlatAdminCtx(ctx), &identityV1.TenantExistsRequest{Code: "TENANTSVC_EXISTS_A"})
	require.NoError(t, err)
	require.True(t, byCode.GetExist(), "按已存在 code 查询应返回存在")

	byName, err := svc.TenantExists(tenantPlatAdminCtx(ctx), &identityV1.TenantExistsRequest{Name: "TenantSvc 存在性租户甲"})
	require.NoError(t, err)
	require.True(t, byName.GetExist(), "按已存在 name 查询应返回存在")

	byAbsent, err := svc.TenantExists(tenantPlatAdminCtx(ctx), &identityV1.TenantExistsRequest{Code: "TENANTSVC_EXISTS_NOT_EXIST"})
	require.NoError(t, err)
	require.False(t, byAbsent.GetExist(), "按不存在的 code 查询应返回不存在")
}

// TestTenantServiceSqlite_CreateAndDelete 验证 Create 的操作人注入与 Delete 的清理：
// Create 后列表可见且 CreatedBy 为操作人 ID；Delete 后列表清空。
func TestTenantServiceSqlite_CreateAndDelete(t *testing.T) {
	svc := newTenantServiceForTest(t)
	baseCtx := enttest.NewSystemContext(context.Background())
	// 操作人上下文：Create 走 auth.FromContext 取 operator.UserId 注入 CreatedBy。
	opCtx := auth.NewContext(baseCtx, &authenticationV1.UserTokenPayload{UserId: 4242, IsPlatformAdmin: trans.Ptr(true)})

	_, err := svc.Create(opCtx, &identityV1.CreateTenantRequest{
		Data: &identityV1.Tenant{
			Name:        trans.Ptr("TenantSvc 创建租户甲"),
			Code:        trans.Ptr("TENANTSVC_CREATE_A"),
			Status:      identityV1.Tenant_ON.Enum(),
			Type:        identityV1.Tenant_TRIAL.Enum(),
			AuditStatus: identityV1.Tenant_APPROVED.Enum(),
		},
	})
	require.NoError(t, err, "service.Create 应走完操作人注入与事务创建")

	var createdID int64
	listResp, err := svc.List(tenantPlatAdminCtx(baseCtx), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal(), "创建后列表应恰好包含该租户")
	require.Len(t, listResp.GetItems(), 1)
	item := listResp.GetItems()[0]
	createdID = item.GetId()
	require.EqualValues(t, 4242, item.GetCreatedBy(),
		"CreatedBy 应为操作人注入的 ID")

	_, err = svc.Delete(opCtx, &identityV1.DeleteTenantRequest{
		QueryBy: &identityV1.DeleteTenantRequest_Id{Id: createdID},
	})
	require.NoError(t, err, "service.Delete 应删除该租户")

	after, err := svc.List(tenantPlatAdminCtx(baseCtx), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(0), after.GetTotal(), "删除后列表应为空")
	require.Empty(t, after.GetItems())
}

// ---- 补测（coverage 缺口批次）：Count / Update / GetUsage / CleanupData /
//      回收站（ListDeleted/Restore/Purge）/ CreateTenantWithAdminUser ----

// newTenantServiceFullForTest 在 newTenantServiceForTest 之上补齐
// CreateTenantWithAdminUser 链路的真实依赖：user 仓（真库）、凭证仓（bcrypt +
// miniredis 配置仓）、authorizer（零值实例：ResetPolicies 走"引擎未初始化"降级，
// 与"仅告警不阻断"的服务语义一致，不 panic）。
func newTenantServiceFullForTest(t *testing.T) *TenantService {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	return &TenantService{
		log:                 bLogger.NewHelper(bLogger.NopLogger()),
		tenantRepo:          data.NewTenantRepoForTest(entClient),
		tenantUsageRepo:     data.NewTenantUsageRepoForTest(entClient, nil),
		userRepo:            data.NewUserRepoForTest(entClient),
		userCredentialsRepo: data.NewUserCredentialRepoForTest(entClient, password.NewBCryptCrypto(), data.NewConfigRepoForTest(entClient, rdb)),
		roleRepo:            data.NewRoleRepoForTest(entClient),
		authorizer:          &authorizer.Authorizer{},
	}
}

// tenantSeedTemplateRole 落一行租户管理员模板角色（tenant_id=0、code 钉死平台常量），
// CreateTenantRoleFromTemplate 从它拷贝。
func tenantSeedTemplateRole(t *testing.T, svc *TenantService, ctx context.Context) {
	t.Helper()
	require.NoError(t, svc.roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("租户管理员模板"),
			Code:        trans.Ptr(constants.TemplateRoleCodePrefix + constants.TenantAdminRoleCode),
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_SYSTEM.Enum(),
			IsProtected: trans.Ptr(true),
		},
	}))
}

func tenantNameOrCode(name, code string) *identityV1.Tenant {
	return &identityV1.Tenant{
		Name:        trans.Ptr(name),
		Code:        trans.Ptr(code),
		Status:      identityV1.Tenant_ON.Enum(),
		Type:        identityV1.Tenant_TRIAL.Enum(),
		AuditStatus: identityV1.Tenant_APPROVED.Enum(),
	}
}

// TestTenantServiceSqlite_Count 平台闸 + 计数。
func TestTenantServiceSqlite_Count(t *testing.T) {
	svc := newTenantServiceForTest(t)
	baseCtx := enttest.NewSystemContext(context.Background())

	_, err := svc.Count(baseCtx, nil)
	require.Error(t, err, "未带操作人的裸 ctx 必须被平台闸拒绝")

	_, err = svc.Create(tenantPlatAdminCtx(baseCtx), &identityV1.CreateTenantRequest{Data: tenantNameOrCode("计数租户", "TENANTSVC_COUNT_A")})
	require.NoError(t, err)

	resp, err := svc.Count(tenantPlatAdminCtx(baseCtx), nil)
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetCount())
}

// TestTenantServiceSqlite_Update 更新链路：操作人注入 updated_by 并进掩码、
// nil/缺数据 400、非平台管理员拒绝。
func TestTenantServiceSqlite_Update(t *testing.T) {
	svc := newTenantServiceForTest(t)
	baseCtx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(baseCtx, &authenticationV1.UserTokenPayload{UserId: 4242, IsPlatformAdmin: trans.Ptr(true)})

	// 守卫：nil req / nil data
	_, err := svc.Update(opCtx, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid parameter")
	_, err = svc.Update(opCtx, &identityV1.UpdateTenantRequest{})
	require.Error(t, err)

	created, err := svc.tenantRepo.Create(baseCtx, tenantNameOrCode("待更租户", "TENANTSVC_UPDATE_A"))
	require.NoError(t, err)

	// 非平台管理员拒绝
	tenantUserCtx := auth.NewContext(baseCtx, &authenticationV1.UserTokenPayload{UserId: 77, TenantId: trans.Ptr(created.GetId())})
	_, err = svc.Update(tenantUserCtx, &identityV1.UpdateTenantRequest{
		Id:   created.GetId(),
		Data: &identityV1.Tenant{Name: trans.Ptr("越权改名")},
	})
	require.Error(t, err, "租户操作者不得改租户档案")

	// 平台管理员更新：掩码里 updated_by 由服务补齐
	mask, err := fieldmaskpb.New(&identityV1.Tenant{}, "name")
	require.NoError(t, err)
	_, err = svc.Update(opCtx, &identityV1.UpdateTenantRequest{
		Id:         created.GetId(),
		Data:       &identityV1.Tenant{Name: trans.Ptr("已更名租户")},
		UpdateMask: mask,
	})
	require.NoError(t, err)

	got, err := svc.Get(tenantPlatAdminCtx(baseCtx), &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, "已更名租户", got.GetName())
	require.EqualValues(t, 4242, got.GetUpdatedBy(), "UpdatedBy 应注入操作人")
}

// TestTenantServiceSqlite_GetUsage 用量查询口径：平台管理员查任意租户、
// 租户操作者只查自己（越权 403）、nil/零 id 400。
func TestTenantServiceSqlite_GetUsage(t *testing.T) {
	svc := newTenantServiceForTest(t)
	baseCtx := enttest.NewSystemContext(context.Background())

	_, err := svc.GetUsage(baseCtx, nil)
	require.Error(t, err)
	_, err = svc.GetUsage(baseCtx, &identityV1.GetTenantUsageRequest{})
	require.Error(t, err)

	created, err := svc.tenantRepo.Create(baseCtx, tenantNameOrCode("用量租户", "TENANTSVC_USAGE_A"))
	require.NoError(t, err)

	// 租户操作者查自己 → OK
	selfCtx := auth.NewContext(baseCtx, &authenticationV1.UserTokenPayload{UserId: 88, TenantId: trans.Ptr(created.GetId())})
	usage, err := svc.GetUsage(selfCtx, &identityV1.GetTenantUsageRequest{Id: created.GetId()})
	require.NoError(t, err)
	require.NotNil(t, usage)

	// 租户操作者查别家 → 403
	_, err = svc.GetUsage(selfCtx, &identityV1.GetTenantUsageRequest{Id: created.GetId() + 1})
	require.Error(t, err)
	require.Contains(t, err.Error(), "no permission to view other tenant usage")

	// 平台管理员查任意 → OK
	usage, err = svc.GetUsage(tenantPlatAdminCtx(baseCtx), &identityV1.GetTenantUsageRequest{Id: created.GetId()})
	require.NoError(t, err)
	require.NotNil(t, usage)
}

// TestTenantServiceSqlite_CleanupData 清理租户数据：置 OFF + 业务行清空；
// nil/零 id 400、非平台管理员拒绝。
func TestTenantServiceSqlite_CleanupData(t *testing.T) {
	svc := newTenantServiceForTest(t)
	baseCtx := enttest.NewSystemContext(context.Background())

	_, err := svc.CleanupData(baseCtx, nil)
	require.Error(t, err)
	_, err = svc.CleanupData(baseCtx, &identityV1.CleanupTenantDataRequest{})
	require.Error(t, err)

	created, err := svc.tenantRepo.Create(baseCtx, tenantNameOrCode("待清理租户", "TENANTSVC_CLEAN_A"))
	require.NoError(t, err)

	tenantUserCtx := auth.NewContext(baseCtx, &authenticationV1.UserTokenPayload{UserId: 99, TenantId: trans.Ptr(created.GetId())})
	_, err = svc.CleanupData(tenantUserCtx, &identityV1.CleanupTenantDataRequest{Id: created.GetId()})
	require.Error(t, err, "租户操作者不得触发平台级清理")

	_, err = svc.CleanupData(tenantPlatAdminCtx(baseCtx), &identityV1.CleanupTenantDataRequest{Id: created.GetId()})
	require.NoError(t, err)

	got, err := svc.tenantRepo.Get(baseCtx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, identityV1.Tenant_OFF, got.GetStatus(), "清理后租户应置 OFF")
}

// TestTenantServiceSqlite_RecycleBin 回收站链路：删除=停车（状态 OFF）→
// ListDeleted 可见 → Restore 回营态且从回收站消失 → 再停车 → Purge 彻底消失。
func TestTenantServiceSqlite_RecycleBin(t *testing.T) {
	svc := newTenantServiceForTest(t)
	baseCtx := enttest.NewSystemContext(context.Background())
	opCtx := tenantPlatAdminCtx(baseCtx)

	created, err := svc.tenantRepo.Create(baseCtx, tenantNameOrCode("回收租户", "TENANTSVC_RECYCLE_A"))
	require.NoError(t, err)

	_, err = svc.Delete(opCtx, &identityV1.DeleteTenantRequest{
		QueryBy: &identityV1.DeleteTenantRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)

	deleted, err := svc.ListDeletedTenants(opCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), deleted.GetTotal(), "停车租户应出现在回收站")

	// Restore 守卫 + 恢复
	_, err = svc.RestoreTenant(opCtx, nil)
	require.Error(t, err)
	_, err = svc.RestoreTenant(opCtx, &identityV1.RestoreTenantRequest{})
	require.Error(t, err)
	_, err = svc.RestoreTenant(opCtx, &identityV1.RestoreTenantRequest{Id: created.GetId()})
	require.NoError(t, err)

	afterRestore, err := svc.ListDeletedTenants(opCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Empty(t, afterRestore.GetItems(), "恢复后回收站应为空")
	got, err := svc.tenantRepo.Get(baseCtx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, identityV1.Tenant_ON, got.GetStatus(), "恢复后应回在营态")

	// Purge：先停车再彻底删除
	_, err = svc.Delete(opCtx, &identityV1.DeleteTenantRequest{
		QueryBy: &identityV1.DeleteTenantRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)
	_, err = svc.PurgeTenant(opCtx, nil)
	require.Error(t, err)
	_, err = svc.PurgeTenant(opCtx, &identityV1.PurgeTenantRequest{})
	require.Error(t, err)
	_, err = svc.PurgeTenant(opCtx, &identityV1.PurgeTenantRequest{Id: created.GetId()})
	require.NoError(t, err)

	afterPurge, err := svc.ListDeletedTenants(opCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Empty(t, afterPurge.GetItems(), "彻底删除后回收站应为空")
	counts, err := svc.Count(opCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(0), counts.GetCount(), "彻底删除后主表也应为空")
}

// TestTenantServiceSqlite_CreateTenantWithAdminUser 创建租户与管理员用户全链路：
// 模板角色拷贝 → 租户管理员用户 → 凭证（bcrypt）→ 租户 admin 指回；
// 重复 code/name 400、缺 tenant/user 400、非平台管理员拒绝。
func TestTenantServiceSqlite_CreateTenantWithAdminUser(t *testing.T) {
	svc := newTenantServiceFullForTest(t)
	baseCtx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(baseCtx, &authenticationV1.UserTokenPayload{UserId: 4242, IsPlatformAdmin: trans.Ptr(true)})
	tenantSeedTemplateRole(t, svc, baseCtx)

	// 守卫：非平台管理员 / 缺 tenant / 缺 user
	tenantUserCtx := auth.NewContext(baseCtx, &authenticationV1.UserTokenPayload{UserId: 100, TenantId: trans.Ptr(int64(7))})
	_, err := svc.CreateTenantWithAdminUser(tenantUserCtx, &identityV1.CreateTenantWithAdminUserRequest{})
	require.Error(t, err)
	_, err = svc.CreateTenantWithAdminUser(opCtx, &identityV1.CreateTenantWithAdminUserRequest{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid parameter")
	_, err = svc.CreateTenantWithAdminUser(opCtx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: tenantNameOrCode("缺管理员的租户", "TENANTSVC_CWA_A"),
	})
	require.Error(t, err)

	// 成功链路
	_, err = svc.CreateTenantWithAdminUser(opCtx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: tenantNameOrCode("新租户甲", "TENANTSVC_CWA_B"),
		User: &identityV1.User{
			Username: trans.Ptr("tenant-admin-b"),
			Status:   identityV1.User_NORMAL.Enum(),
		},
		Password: constants.DefaultUserPassword,
	})
	require.NoError(t, err, "创建租户与管理员应全链路成功")

	// 租户落库且 admin 指回新用户
	listResp, err := svc.List(opCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())
	created := listResp.GetItems()[0]
	require.Equal(t, "TENANTSVC_CWA_B", created.GetCode())
	require.NotZero(t, created.GetAdminUserId(), "租户应指回管理员用户")
	require.Equal(t, "tenant-admin-b", created.GetAdminUserName(), "enrichment 应回填管理员用户名")

	// 管理员凭证落库（bcrypt 哈希）且登录校验可用（按租户范围查命中 user_id）
	matchedUserID, cerr := svc.userCredentialsRepo.FindUserCredential(baseCtx,
		created.GetId(), authenticationV1.UserCredential_USERNAME, "tenant-admin-b",
		constants.DefaultUserPassword, false)
	require.NoError(t, cerr, "管理员凭证应可被凭证校验命中")
	require.EqualValues(t, created.GetAdminUserId(), matchedUserID)

	// 重复 code → 400
	_, err = svc.CreateTenantWithAdminUser(opCtx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: tenantNameOrCode("另一个名字", "TENANTSVC_CWA_B"),
		User: &identityV1.User{
			Username: trans.Ptr("tenant-admin-dup"),
			Status:   identityV1.User_NORMAL.Enum(),
		},
		Password: constants.DefaultUserPassword,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "already exists")
}
