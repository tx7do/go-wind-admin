package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/tx7do/go-crud/viewer"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowdefinition"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newTenantViewerContext 构造租户用户 viewer 上下文（uid/tid 由调用方指定），
// 满足 TenantPrivacy 行级租户谓词与 viewerUserIDFromContext 的取值口径。
func newTenantViewerContext(uid int64, tid int64) context.Context {
	return viewer.WithContext(context.Background(), viewer.NewUserContext(uid, tid, 0, "", nil))
}

// TestWorkflowDefinitionRepoSqlite_CRUDChain 全链路：Create → Get → List（分页）→
// Update（update mask 行为）→ UpdateStatus → 枚举读写往返。
func TestWorkflowDefinitionRepoSqlite_CRUDChain(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowDefinitionRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// nil/空请求守卫。
	_, err := repo.List(ctx, nil)
	require.Error(t, err, "List(nil) 应返回 BadRequest")
	_, err = repo.Get(ctx, nil)
	require.Error(t, err, "Get(nil) 应返回 BadRequest")
	_, err = repo.Create(ctx, nil)
	require.Error(t, err, "Create(nil) 应返回 BadRequest")
	_, err = repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{})
	require.Error(t, err, "Create(无 Data) 应返回 BadRequest")
	require.Error(t, repo.Update(ctx, nil), "Update(nil) 应返回 BadRequest")
	require.Error(t, repo.Update(ctx, &workflowV1.UpdateWorkflowDefinitionRequest{}), "Update(无 id) 应返回 BadRequest")
	require.Error(t, repo.UpdateStatus(ctx, 0, workflowV1.WorkflowDefinition_ENABLED.Enum()), "UpdateStatus(id=0) 应返回 BadRequest")
	require.Error(t, repo.UpdateStatus(ctx, 1, nil), "UpdateStatus(nil 状态) 应返回 BadRequest")

	// Create：带枚举状态与版本号，读回断言枚举往返。
	created, err := repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			TenantId:         trans.Ptr(int64(5)),
			Code:             trans.Ptr("leave-demo"),
			Version:          trans.Ptr(int32(1)),
			NodeConfig:       trans.Ptr(`{"version":2,"nodes":[],"edges":[]}`),
			FormSchema:       trans.Ptr(`{"fields":[]}`),
			DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum(),
			Remark:           trans.Ptr("初始化版本"),
		},
	})
	require.NoError(t, err, "创建定义应成功")
	require.NotZero(t, created.GetId())
	require.Equal(t, "leave-demo", created.GetCode())
	require.Equal(t, int32(1), created.GetVersion())
	require.NotNil(t, created.DefinitionStatus, "枚举经 converter 读回不应为 nil")
	require.Equal(t, workflowV1.WorkflowDefinition_ENABLED, *created.DefinitionStatus, "枚举读写往返应保持 ENABLED")

	id := created.GetId()

	// Get：命中 + 状态回填。
	got, err := repo.Get(ctx, &workflowV1.GetWorkflowDefinitionRequest{QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: id}})
	require.NoError(t, err, "按 id 查询已存在定义应命中")
	require.Equal(t, id, got.GetId())
	require.Equal(t, workflowV1.WorkflowDefinition_ENABLED, got.GetDefinitionStatus())

	// Get：不存在 id → NotFound。
	_, err = repo.Get(ctx, &workflowV1.GetWorkflowDefinitionRequest{QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: 9999999}})
	require.Error(t, err, "按不存在 id 查询应返回错误")

	// List：分页 + 总数。
	_, err = repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			TenantId: trans.Ptr(int64(5)),
			Code:     trans.Ptr("leave-demo"),
			Version:  trans.Ptr(int32(2)),
		},
	})
	require.NoError(t, err, "创建第二个版本应成功")

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(1))})
	require.NoError(t, err, "分页 List 应成功")
	require.Equal(t, int64(2), listResp.Total, "总数应为 2")
	require.Len(t, listResp.Items, 1, "pageSize=1 应只返回一行")

	listAll, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listAll.Items, 2)

	// Update：按 update mask 更新 remark / node_config，掩码外字段不动。
	require.NoError(t, repo.Update(ctx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         id,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"node_config", "remark"}},
		Data: &workflowV1.WorkflowDefinition{
			NodeConfig: trans.Ptr(`{"version":2,"nodes":[{"id":"start","type":"START"}],"edges":[]}`),
			Remark:     trans.Ptr("更新后的备注"),
		},
	}), "掩码内字段更新应成功")

	after, err := repo.Get(ctx, &workflowV1.GetWorkflowDefinitionRequest{QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: id}})
	require.NoError(t, err)
	require.Equal(t, "更新后的备注", after.GetRemark(), "掩码内 remark 应被更新")
	require.Contains(t, after.GetNodeConfig(), "start", "掩码内 node_config 应被更新")
	require.Equal(t, int32(1), after.GetVersion(), "掩码外 version 不应被改动")

	// 租户 viewer 上下文盖入 updated_by（viewerUserIDFromContext 口径）。
	opCtx := newTenantViewerContext(7, 5)
	require.NoError(t, repo.UpdateStatus(opCtx, id, workflowV1.WorkflowDefinition_DISABLED.Enum()), "UpdateStatus 应成功")

	afterStatus, err := repo.Get(opCtx, &workflowV1.GetWorkflowDefinitionRequest{QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: id}})
	require.NoError(t, err)
	require.Equal(t, workflowV1.WorkflowDefinition_DISABLED, afterStatus.GetDefinitionStatus(), "UpdateStatus 后应处于 DISABLED")

	row, err := entClient.Client().WorkflowDefinition.Query().
		Where(workflowdefinition.IDEQ(id)).
		Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, row.UpdatedBy, "租户 viewer 携带用户时 updated_by 应被盖入")
	require.Equal(t, int64(7), *row.UpdatedBy)
}

// TestWorkflowDefinitionRepoSqlite_NextVersion 版本号自增口径：空表返回 1；
// 最新行 version=2 返回 3；最新行 version 为 NULL（历史脏数据）返回 1。
func TestWorkflowDefinitionRepoSqlite_NextVersion(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowDefinitionRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 空表 → 1。
	ver, err := repo.NextVersion(ctx, 5, "leave-demo")
	require.NoError(t, err)
	require.Equal(t, int32(1), ver, "同租户同 code 无历史时下一版本应为 1")

	// 写入 v1/v2 → 3。
	_, err = repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{TenantId: trans.Ptr(int64(5)), Code: trans.Ptr("leave-demo"), Version: trans.Ptr(int32(1))},
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{TenantId: trans.Ptr(int64(5)), Code: trans.Ptr("leave-demo"), Version: trans.Ptr(int32(2))},
	})
	require.NoError(t, err)

	ver, err = repo.NextVersion(ctx, 5, "leave-demo")
	require.NoError(t, err)
	require.Equal(t, int32(3), ver, "最新版本 2 的下一版本应为 3")

	// NULL 版本行：NextVersion 应按 1 处理（NULL 行为历史脏数据兜底）。
	_, err = repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{TenantId: trans.Ptr(int64(5)), Code: trans.Ptr("leave-demo")},
	})
	require.NoError(t, err)
	ver, err = repo.NextVersion(ctx, 5, "leave-demo")
	require.NoError(t, err)
	require.Equal(t, int32(1), ver, "最新行为 NULL 版本时下一版本应回落为 1")

	// 其他租户互不影响。
	ver, err = repo.NextVersion(ctx, 6, "leave-demo")
	require.NoError(t, err)
	require.Equal(t, int32(1), ver, "其他租户应从 1 起算")
}

// TestWorkflowDefinitionRepoSqlite_GetByCodeVersion 按 code+version 查询：
// 精确版本命中/未命中；version=0 解析为最新已启用版本（草稿不挡道）；
// 空 code / 缺租户 viewer 的守卫。
func TestWorkflowDefinitionRepoSqlite_GetByCodeVersion(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowDefinitionRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 空 code 守卫。
	_, err := repo.GetByCodeVersion(ctx, "", 1)
	require.Error(t, err, "空 code 应返回 BadRequest")

	// 缺租户 viewer → Forbidden（fail-closed）。
	_, err = repo.GetByCodeVersion(ctx, "leave-demo", 1)
	require.Error(t, err, "缺租户 viewer 应拒绝")

	tid := int64(5)
	// v1 ENABLED、v2 DRAFT：version=0 应解析为 v1（最新已启用），不被草稿挡住。
	_, err = repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			TenantId: trans.Ptr(tid), Code: trans.Ptr("leave-demo"), Version: trans.Ptr(int32(1)),
			DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum(),
			NodeConfig:       trans.Ptr(`{"version":2,"nodes":[],"edges":[]}`),
		},
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			TenantId: trans.Ptr(tid), Code: trans.Ptr("leave-demo"), Version: trans.Ptr(int32(2)),
			DefinitionStatus: workflowV1.WorkflowDefinition_DRAFT.Enum(),
		},
	})
	require.NoError(t, err)

	opCtx := newTenantViewerContext(7, tid)

	// 精确版本命中（含 DRAFT 状态如实返回，状态门禁在 service 层）。
	got, err := repo.GetByCodeVersion(opCtx, "leave-demo", 2)
	require.NoError(t, err, "精确版本查询应命中")
	require.Equal(t, int32(2), got.GetVersion())
	require.Equal(t, workflowV1.WorkflowDefinition_DRAFT, got.GetDefinitionStatus())

	// 精确版本不存在 → NotFound。
	_, err = repo.GetByCodeVersion(opCtx, "leave-demo", 9)
	require.Error(t, err, "查询不存在的精确版本应返回错误")

	// version=0 → 最新已启用（v1），草稿 v2 不挡道。
	latest, err := repo.GetByCodeVersion(opCtx, "leave-demo", 0)
	require.NoError(t, err, "version=0 应解析为最新已启用版本")
	require.Equal(t, int32(1), latest.GetVersion())
	require.Equal(t, workflowV1.WorkflowDefinition_ENABLED, latest.GetDefinitionStatus())

	// 只有草稿的 code，version=0 → NotFound。
	_, err = repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			TenantId: trans.Ptr(tid), Code: trans.Ptr("draft-only"), Version: trans.Ptr(int32(1)),
			DefinitionStatus: workflowV1.WorkflowDefinition_DRAFT.Enum(),
		},
	})
	require.NoError(t, err)
	_, err = repo.GetByCodeVersion(opCtx, "draft-only", 0)
	require.Error(t, err, "无已启用版本时 version=0 查询应返回错误")
}

// TestWorkflowDefinitionRepoSqlite_TenantIsolation 租户 viewer 视角下 List/Get
// 只见本租户定义（行级租户谓词）；跨租户批量更新按 0 行命中处理。
func TestWorkflowDefinitionRepoSqlite_TenantIsolation(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowDefinitionRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 两个租户各一条定义（显式 ENABLED，便于断言跨租户更新不命中）。
	for _, tid := range []int64{5, 6} {
		_, err := repo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
			Data: &workflowV1.WorkflowDefinition{
				TenantId: trans.Ptr(tid), Code: trans.Ptr("leave-demo"), Version: trans.Ptr(int32(1)),
				DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum(),
			},
		})
		require.NoError(t, err)
	}

	opCtx := newTenantViewerContext(7, 5)
	listResp, err := repo.List(opCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.Total, "租户 viewer 只应看到本租户定义")

	rows, err := entClient.Client().WorkflowDefinition.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 2)

	var tid5ID, tid6ID int64
	for _, r := range rows {
		if r.TenantID != nil && *r.TenantID == 6 {
			tid6ID = r.ID
		} else {
			tid5ID = r.ID
		}
	}

	// 命中本租户行。
	got, err := repo.Get(opCtx, &workflowV1.GetWorkflowDefinitionRequest{QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: tid5ID}})
	require.NoError(t, err, "本租户行应可读")
	require.Equal(t, int64(5), got.GetTenantId())

	// 租户 6 的行在租户 5 视角不可读。
	_, err = repo.Get(opCtx, &workflowV1.GetWorkflowDefinitionRequest{QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: tid6ID}})
	require.Error(t, err, "租户 5 视角读租户 6 定义应失败")

	// UpdateStatus 跨租户：租户谓词 0 行命中但不报错（批量 Update 语义）。
	require.NoError(t, repo.UpdateStatus(opCtx, tid6ID, workflowV1.WorkflowDefinition_DISABLED.Enum()), "跨租户批量更新按 0 行命中处理")

	row, err := entClient.Client().WorkflowDefinition.Query().Where(workflowdefinition.IDEQ(tid6ID)).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, row.DefinitionStatus)
	require.Equal(t, workflowdefinition.DefinitionStatusEnabled, *row.DefinitionStatus, "跨租户更新不得命中他租户行，状态应保持 ENABLED")
}
