// OrgUnitService 的 SQLite 内存库集成测试（白盒，包内测试）。
//
// 覆盖目标：
//   - List 的树组装（pagination.BuildTree：根节点提升到顶层、子节点挂到 Children）
//     与物化路径（setTreePath：根 "/<id>/"、子 "/<父路径>/<id>/"）。
//   - List / Get 的 enrichment：LeaderName / ContactUserName 经 userRepo.ListUsersByIds
//     桩回填；未设置负责人的单元不回填。
//   - Create 的操作人注入与 Delete 的基本路径。
//
// 已知方言限制（与 org_unit_repo_sqlite_test.go 的既有记录一致）：
// QueryAllChildrenIds 的递归 CTE 仅有 MySQL/PG 分支，SQLite 下子树收集返回 0 行，
// Delete 实际按 [自身ID] 删除——子节点在 SQLite 测试中会成为孤儿行，
// 且孤儿行会被 BuildTree 跳过（不出现在列表里）。
package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"

	"go-wind-admin/pkg/middleware/auth"
)

// orgUnitServiceUserRepoStub 是 OrgUnitService enrichment 专用的 data.UserRepo 桩：
// 嵌入接口获得默认方法集（未覆写方法被调用即 nil 接口 panic），只覆写
// ListUsersByIds，按 id 机械返回占位用户，验证 LeaderName/ContactUserName 回填链路。
type orgUnitServiceUserRepoStub struct {
	data.UserRepo
}

func (s *orgUnitServiceUserRepoStub) ListUsersByIds(_ context.Context, ids []int64) ([]*identityV1.User, error) {
	users := make([]*identityV1.User, 0, len(ids))
	for _, id := range ids {
		users = append(users, &identityV1.User{
			Id:       trans.Ptr(id),
			Username: trans.Ptr(fmt.Sprintf("stub-user-%d", id)),
		})
	}
	return users, nil
}

// newOrgUnitServiceForTest 白盒复刻 NewOrgUnitService 的字段初始化：
// log 换 NopLogger，orgUnitRepo 用 testkit 构造器，userRepo 用本文件桩。
func newOrgUnitServiceForTest(t *testing.T) *OrgUnitService {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	return &OrgUnitService{
		log:         bLogger.NewHelper(bLogger.NopLogger()),
		orgUnitRepo: data.NewOrgUnitRepoForTest(entClient),
		userRepo:    &orgUnitServiceUserRepoStub{},
	}
}

// TestOrgUnitServiceSqlite_ListTreeAssemblyAndEnrichment 验证 List 的树组装、
// 物化路径与 LeaderName 回填。
func TestOrgUnitServiceSqlite_ListTreeAssemblyAndEnrichment(t *testing.T) {
	svc := newOrgUnitServiceForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 根节点：带 LeaderId（enrichment 命中）；子节点：无负责人（不回填）。
	require.NoError(t, svc.orgUnitRepo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:     trans.Ptr("OrgSvc 根单元甲"),
			Code:     trans.Ptr("ORGSVC_ROOT_A"),
			Status:   identityV1.OrgUnit_ON.Enum(),
			Type:     identityV1.OrgUnit_DEPARTMENT.Enum(),
			LeaderId: trans.Ptr(int64(5551)),
		},
	}))
	// 取根节点 ID（repo Create 不返回 DTO，从列表反查）。
	rootList, err := svc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, rootList.GetItems(), 1, "当前仅根节点存在，应作为唯一顶层节点")
	rootID := rootList.GetItems()[0].GetId()

	require.NoError(t, svc.orgUnitRepo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:     trans.Ptr("OrgSvc 子单元甲"),
			Code:     trans.Ptr("ORGSVC_CHILD_A"),
			Status:   identityV1.OrgUnit_ON.Enum(),
			Type:     identityV1.OrgUnit_DEPARTMENT.Enum(),
			ParentId: trans.Ptr(rootID),
		},
	}))

	// 列表：根节点提升到顶层，子节点挂到 Children（树组装）。
	resp, err := svc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), resp.GetTotal(), "计数统计应包含根与子共 2 行")
	require.Len(t, resp.GetItems(), 1, "只有根节点出现在顶层")
	root := resp.GetItems()[0]
	require.Equal(t, "OrgSvc 根单元甲", root.GetName())
	require.Len(t, root.GetChildren(), 1, "子节点应挂到根节点的 Children")
	child := root.GetChildren()[0]
	require.Equal(t, "OrgSvc 子单元甲", child.GetName())

	// 物化路径：根 "/<rootID>/"，子 "/<rootID>/<childID>/"（setTreePath 落库）。
	require.Equal(t, fmt.Sprintf("/%d/", root.GetId()), root.GetPath(),
		"根节点物化路径应为 /<rootID>/")
	require.Equal(t, fmt.Sprintf("/%d/%d/", root.GetId(), child.GetId()), child.GetPath(),
		"子节点物化路径应为 /<父路径>/<childID>/")

	// enrichment：带 LeaderId 的根节点回填占位负责人名，子节点保持空。
	require.Equal(t, "stub-user-5551", root.GetLeaderName(),
		"带 LeaderId 的节点应回填占位负责人名")
	require.Empty(t, child.GetLeaderName(),
		"未设置负责人的节点不应回填负责人名")
}

// TestOrgUnitServiceSqlite_GetEnrichment 验证 Get 单条查询的
// LeaderName / ContactUserName 回填。
func TestOrgUnitServiceSqlite_GetEnrichment(t *testing.T) {
	svc := newOrgUnitServiceForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, svc.orgUnitRepo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:          trans.Ptr("OrgSvc 单条富集单元甲"),
			Code:          trans.Ptr("ORGSVC_GET_A"),
			Status:        identityV1.OrgUnit_ON.Enum(),
			Type:          identityV1.OrgUnit_DEPARTMENT.Enum(),
			LeaderId:      trans.Ptr(int64(5552)),
			ContactUserId: trans.Ptr(int64(5553)),
		},
	}))
	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	unitID := listResp.GetItems()[0].GetId()

	resp, err := svc.Get(ctx, &identityV1.GetOrgUnitRequest{
		QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: unitID},
	})
	require.NoError(t, err)
	require.Equal(t, "OrgSvc 单条富集单元甲", resp.GetName())
	require.Equal(t, "stub-user-5552", resp.GetLeaderName(),
		"Get 应对 LeaderId 命中的单元回填占位负责人名")
	require.Equal(t, "stub-user-5553", resp.GetContactUserName(),
		"Get 应对 ContactUserId 命中的单元回填占位联系人名")
}

// TestOrgUnitServiceSqlite_CreateAndDelete 验证 Create 的操作人注入与
// Delete 的基本路径（SQLite 方言下按 [自身ID] 删除，子节点成为孤儿行且被
// BuildTree 跳过——见文件头已知方言限制）。
func TestOrgUnitServiceSqlite_CreateAndDelete(t *testing.T) {
	svc := newOrgUnitServiceForTest(t)
	baseCtx := enttest.NewSystemContext(context.Background())
	opCtx := auth.NewContext(baseCtx, &authenticationV1.UserTokenPayload{UserId: 4242})

	// Create：操作人注入 CreatedBy。
	_, err := svc.Create(opCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name:   trans.Ptr("OrgSvc 创建根单元乙"),
			Code:   trans.Ptr("ORGSVC_CREATE_ROOT_B"),
			Status: identityV1.OrgUnit_ON.Enum(),
			Type:   identityV1.OrgUnit_DEPARTMENT.Enum(),
		},
	})
	require.NoError(t, err, "service.Create 应走完操作人注入与落库")

	listResp, err := svc.List(baseCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1, "创建后应作为唯一顶层节点出现")
	root := listResp.GetItems()[0]
	rootID := root.GetId()
	require.EqualValues(t, 4242, root.GetCreatedBy(),
		"CreatedBy 应为操作人注入的 ID")

	// Delete：SQLite 下按 [自身ID] 删除（子树收集无方言分支，返回 0 行）。
	_, err = svc.Delete(baseCtx, &identityV1.DeleteOrgUnitRequest{
		QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: rootID},
	})
	require.NoError(t, err, "无子节点的单元删除应成功")

	after, err := svc.List(baseCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Empty(t, after.GetItems(), "删除后列表不应再包含该节点")
	require.Equal(t, int64(0), after.GetTotal(), "删除后表内计数应归零")
}

// ---- 以下为补测缺口：Count、Update（含父归属校验与环检测）、Create/Update/Delete 守卫 ----

// orgUnitGuardOpCtx 带操作人的系统上下文（org_unit 无平台闸，操作人只用于盖章）。
func orgUnitGuardOpCtx() context.Context {
	return auth.NewContext(enttest.NewSystemContext(context.Background()),
		&authenticationV1.UserTokenPayload{UserId: 4243})
}

// TestOrgUnitServiceSqlite_Count 验证 Count 透传 repo 计数。
func TestOrgUnitServiceSqlite_Count(t *testing.T) {
	svc := newOrgUnitServiceForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, svc.orgUnitRepo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("OrgSvc 计数单元"), Code: trans.Ptr("ORGSVC_COUNT"),
			Status: identityV1.OrgUnit_ON.Enum(), Type: identityV1.OrgUnit_DEPARTMENT.Enum(),
		},
	}))

	resp, err := svc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetCount(), "Count 应统计全部 1 条")
}

// TestOrgUnitServiceSqlite_CreateGuards 验证 Create 的入参守卫与父部门归属校验。
func TestOrgUnitServiceSqlite_CreateGuards(t *testing.T) {
	svc := newOrgUnitServiceForTest(t)
	opCtx := orgUnitGuardOpCtx()

	// nil 请求 / 缺 Data
	_, err := svc.Create(opCtx, nil)
	require.Error(t, err, "nil 请求应 BadRequest")
	_, err = svc.Create(opCtx, &identityV1.CreateOrgUnitRequest{})
	require.Error(t, err, "缺 Data 应 BadRequest")

	// 缺操作人上下文
	_, err = svc.Create(enttest.NewSystemContext(context.Background()), &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("无主单元")},
	})
	require.Error(t, err, "缺操作人声明应报错")

	// 父部门不存在（或不可见）：validateOrgUnitParent 拒绝
	_, err = svc.Create(opCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("挂空父单元"), Code: trans.Ptr("ORGSVC_ORPHAN"),
			Status: identityV1.OrgUnit_ON.Enum(), Type: identityV1.OrgUnit_DEPARTMENT.Enum(),
			ParentId: trans.Ptr(int64(987654)),
		},
	})
	require.Error(t, err, "父部门不存在应被拒绝")
	require.Contains(t, err.Error(), "parent org unit not found")
}

// TestOrgUnitServiceSqlite_UpdateWithParentValidation 验证 Update 的操作人盖章、
// 父归属校验与层级环检测。
func TestOrgUnitServiceSqlite_UpdateWithParentValidation(t *testing.T) {
	svc := newOrgUnitServiceForTest(t)
	opCtx := orgUnitGuardOpCtx()

	require.NoError(t, svc.orgUnitRepo.Create(opCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("OrgSvc 更新单元"), Code: trans.Ptr("ORGSVC_UPD"),
			Status: identityV1.OrgUnit_ON.Enum(), Type: identityV1.OrgUnit_DEPARTMENT.Enum(),
		},
	}))
	listResp, err := svc.List(enttest.NewSystemContext(context.Background()), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	unitID := listResp.GetItems()[0].GetId()

	// 合法更新：改名 + 盖章 updated_by。
	_, err = svc.Update(opCtx, &identityV1.UpdateOrgUnitRequest{
		Id:         unitID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
		Data:       &identityV1.OrgUnit{Name: trans.Ptr("OrgSvc 更新单元改名")},
	})
	require.NoError(t, err, "改名更新应成功")
	got, err := svc.Get(enttest.NewSystemContext(context.Background()), &identityV1.GetOrgUnitRequest{
		QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: unitID},
	})
	require.NoError(t, err)
	require.Equal(t, "OrgSvc 更新单元改名", got.GetName())

	// 建一个子单元，再把父单元的父指向子单元 → 成环，必须拒绝。
	require.NoError(t, svc.orgUnitRepo.Create(opCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("OrgSvc 环子单元"), Code: trans.Ptr("ORGSVC_CYC"),
			Status: identityV1.OrgUnit_ON.Enum(), Type: identityV1.OrgUnit_DEPARTMENT.Enum(),
			ParentId: trans.Ptr(unitID),
		},
	}))
	childList, err := svc.List(enttest.NewSystemContext(context.Background()), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, childList.GetItems(), 1)
	childID := childList.GetItems()[0].GetChildren()[0].GetId()

	_, err = svc.Update(opCtx, &identityV1.UpdateOrgUnitRequest{
		Id:         unitID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
		Data:       &identityV1.OrgUnit{ParentId: trans.Ptr(childID)},
	})
	require.Error(t, err, "把父单元挂到自己子单元下应检出层级环")
	require.Contains(t, err.Error(), "circular")

	// 父不存在：validateOrgUnitParent 拒绝。
	_, err = svc.Update(opCtx, &identityV1.UpdateOrgUnitRequest{
		Id:         unitID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"parent_id"}},
		Data:       &identityV1.OrgUnit{ParentId: trans.Ptr(int64(987654))},
	})
	require.Error(t, err, "父部门不存在应被拒绝")

	// 无掩码且显式带 ParentId：同样走归属校验。父指向自己即自环，必须拒绝。
	_, err = svc.Update(opCtx, &identityV1.UpdateOrgUnitRequest{
		Id:   unitID,
		Data: &identityV1.OrgUnit{ParentId: trans.Ptr(unitID)},
	})
	require.Error(t, err, "无掩码把自己挂成父应检出环")
	require.Contains(t, err.Error(), "circular")

	// 无掩码 + 指向另一个存在的根单元：归属校验通过、无环，放行。
	require.NoError(t, svc.orgUnitRepo.Create(opCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{
			Name: trans.Ptr("OrgSvc 兄弟单元"), Code: trans.Ptr("ORGSVC_SIB"),
			Status: identityV1.OrgUnit_ON.Enum(), Type: identityV1.OrgUnit_DEPARTMENT.Enum(),
		},
	}))
	sibList, err := svc.List(enttest.NewSystemContext(context.Background()), &paginationV1.PagingRequest{})
	require.NoError(t, err)
	var sibID int64
	for _, item := range sibList.GetItems() {
		if item.GetCode() == "ORGSVC_SIB" {
			sibID = item.GetId()
		}
	}
	require.NotZero(t, sibID)
	_, err = svc.Update(opCtx, &identityV1.UpdateOrgUnitRequest{
		Id:   unitID,
		Data: &identityV1.OrgUnit{ParentId: trans.Ptr(sibID)},
	})
	require.NoError(t, err, "无掩码且父存在的更新应放行")
}

// TestOrgUnitServiceSqlite_UpdateAndDeleteGuards 验证 Update / Delete 的入参守卫。
func TestOrgUnitServiceSqlite_UpdateAndDeleteGuards(t *testing.T) {
	svc := newOrgUnitServiceForTest(t)
	opCtx := orgUnitGuardOpCtx()

	_, err := svc.Update(opCtx, nil)
	require.Error(t, err, "nil 请求应 BadRequest")
	_, err = svc.Update(opCtx, &identityV1.UpdateOrgUnitRequest{Id: 1})
	require.Error(t, err, "缺 Data 应 BadRequest")
	_, err = svc.Update(enttest.NewSystemContext(context.Background()), &identityV1.UpdateOrgUnitRequest{
		Id:   1,
		Data: &identityV1.OrgUnit{Name: trans.Ptr("x")},
	})
	require.Error(t, err, "缺操作人声明应报错")

	// Delete：不存在的主键（SQLite 方言下 Delete 返回 repo 错误或成功，均不 panic）。
	_, err = svc.Delete(opCtx, &identityV1.DeleteOrgUnitRequest{
		QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: 987654},
	})
	require.NoError(t, err, "按主键删除不存在记录应幂等成功")
}
