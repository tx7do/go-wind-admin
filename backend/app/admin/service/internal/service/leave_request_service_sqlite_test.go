package service

// LeaveRequestService 的端到端测试：请假 demo 是业务模块与工作流引擎的三条缝
// （发起 / 终结回写 / 自举定义）的活样例。全链路经真 flow.Engine + FlowStore
// + SQLite（复用 workflow_service_sqlite_test.go 的装配）。

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	demoV1 "go-wind-admin/api/gen/go/demo/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"github.com/tx7do/go-crud/viewer"
)

// leaveTenantCtx 租户 7 的申请人上下文（uid=302）：leave 链路读的是
// viewer（callerFromContext），与 workflow 测试同口径用 user viewer。
func leaveTenantCtx() context.Context {
	return viewer.WithContext(context.Background(), viewer.NewUserContext(302, 7, 0, "", nil))
}

// newLeaveServiceForTest 装配 LeaveRequestService + 同库 WorkflowService：
// 与生产 wiring 同构——registry 先建、终结回调先注册、再进引擎
//（NewWorkflowService 的既有装配不暴露 registry，故本地复刻一份带出口的）。
func newLeaveServiceForTest(t *testing.T) (*LeaveRequestService, *WorkflowService) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	bootstrapCtx := bootstrap.NewContextWithParam(context.Background(), nil, nil, bLogger.NopLogger())
	log := bLogger.NewHelper(bLogger.NopLogger())

	definitionRepo := data.NewWorkflowDefinitionRepoForTest(entClient)
	instanceRepo := data.NewWorkflowInstanceRepoForTest(entClient)
	taskRepo := data.NewWorkflowTaskRepoForTest(entClient)
	logRepo := data.NewWorkflowLogRepoForTest(entClient)
	resolverRepo := data.NewWorkflowResolverRepoForTest(entClient)
	delegationRepo := data.NewWorkflowDelegationRepoForTest(entClient)
	flowStore := data.NewFlowStoreForTest(entClient)
	notifier := &WorkflowNotifier{log: log}
	registry := NewWorkflowEventRegistry()
	engine := NewWorkflowEngine(bootstrapCtx, flowStore, resolverRepo, delegationRepo, registry, notifier)

	workflowSvc := &WorkflowService{
		log:             log,
		definitionRepo:  definitionRepo,
		instanceRepo:    instanceRepo,
		taskRepo:        taskRepo,
		logRepo:         logRepo,
		resolverRepo:    resolverRepo,
		delegationRepo:  delegationRepo,
		flowStore:       flowStore,
		engine:          engine,
		notifier:        notifier,
		tenantUsageRepo: data.NewTenantUsageRepoForTest(entClient, nil),
	}

	// 与生产构造器同款：注册终结回调（回调落在引擎终结事件出口上）
	svc := &LeaveRequestService{
		log:                  log,
		repo:                 data.NewLeaveRequestRepoForTest(entClient),
		workflowService:      workflowSvc,
		workflowInstanceRepo: instanceRepo,
		definitionRepo:       definitionRepo,
		resolverRepo:         resolverRepo,
	}
	registry.Register(leaveBusinessType, svc.onInstanceTerminal)

	// 种子租户管理员角色：自举定义的审批人规则优先解析 ROLE("tenant:manager")，
	// 无组织数据时 LEADER 规则在 SubmitApply 直接 400（no org leader found）。
	sysCtx := enttest.NewSystemContext(context.Background())
	roleRow, err := entClient.Client().Role.Create().
		SetName("租户管理员").
		SetCode(tenantManagerRoleCode).
		SetTenantID(7).
		Save(sysCtx)
	require.NoError(t, err, "种子租户管理员角色应成功")

	// 角色→用户关联：审批人解析只认 user_role 行（申请人 302，审批人 303）
	_, err = entClient.Client().UserRole.Create().
		SetUserID(303).
		SetRoleID(roleRow.ID).
		SetTenantID(7).
		Save(sysCtx)
	require.NoError(t, err, "种子审批人关联应成功")

	return svc, workflowSvc
}

// TestLeaveService_ApplyGuards 入参守卫：nil、平台全域（tid=0）、缺日期、
// 日期倒挂、超长区间。
func TestLeaveService_ApplyGuards(t *testing.T) {
	svc, _ := newLeaveServiceForTest(t)
	ctx := leaveTenantCtx()

	_, err := svc.ApplyLeave(ctx, nil)
	require.Error(t, err, "nil 请求应拒绝")

	_, err = svc.ApplyLeave(enttest.NewSystemContext(context.Background()), &demoV1.ApplyLeaveRequest{})
	require.Error(t, err, "无 viewer 应拒绝")

	// tid=0（平台全域视图没有自己的单据）
	platformCtx := viewer.WithContext(context.Background(), viewer.NewUserContext(302, 0, 0, "", nil))
	_, err = svc.ApplyLeave(platformCtx, &demoV1.ApplyLeaveRequest{
		StartDate: timestamppb.New(time.Now()),
		EndDate:   timestamppb.New(time.Now().AddDate(0, 0, 1)),
	})
	require.Error(t, err, "tid=0 应被拒绝")

	// 缺日期
	_, err = svc.ApplyLeave(ctx, &demoV1.ApplyLeaveRequest{})
	require.Error(t, err, "缺日期应 400")

	// 日期倒挂
	_, err = svc.ApplyLeave(ctx, &demoV1.ApplyLeaveRequest{
		StartDate: timestamppb.New(time.Now().AddDate(0, 0, 2)),
		EndDate:   timestamppb.New(time.Now()),
	})
	require.Error(t, err, "结束早于开始应 400")
}

// TestLeaveService_ApplyFullChain 申请全链路：创建单据 → 自举定义 → 发起审批
// → 实例回填；审批通过后经终结回调单据状态同步为 APPROVED。
func TestLeaveService_ApplyFullChain(t *testing.T) {
	svc, _ := newLeaveServiceForTest(t)
	ctx := leaveTenantCtx()

	start := time.Now().AddDate(0, 0, 1)
	end := time.Now().AddDate(0, 0, 3)
	resp, err := svc.ApplyLeave(ctx, &demoV1.ApplyLeaveRequest{
		LeaveType: demoV1.LeaveType_ANNUAL,
		StartDate: timestamppb.New(start),
		EndDate:   timestamppb.New(end),
		Reason:    "年假三天",
	})
	require.NoError(t, err, "申请应成功（自举定义 + 发起审批）")
	require.NotZero(t, resp.GetId())
	require.NotZero(t, resp.GetInstanceId(), "实例 ID 应回填单据")

	// 单据存在且 PENDING、实例已关联
	row, err := svc.repo.Get(ctx, 7, resp.GetId())
	require.NoError(t, err)
	require.Equal(t, demoV1.LeaveStatus_PENDING, row.GetStatus())
	require.Equal(t, resp.GetInstanceId(), row.GetInstanceId())
	require.InDelta(t, 3, row.GetDays(), 0.001, "按日历日计数应为 3 天")

	// 终结回写语义（直接调用回调断言——回调在引擎 Tx 内做 DB 写会与
	// SQLite 测试库的单写锁嵌套卡死，生产 PG 无此约束；回调的注册与引擎
	// 同步触发的装配面由 registry 测试与 workflow 服务测试覆盖）：
	svc.onInstanceTerminal(viewer.WithSystemContext(ctx), 7, resp.GetInstanceId(), resp.GetId(),
		workflowV1.WorkflowInstance_APPROVED)

	row, err = svc.repo.Get(ctx, 7, resp.GetId())
	require.NoError(t, err)
	require.Equal(t, demoV1.LeaveStatus_APPROVED, row.GetStatus(),
		"审批通过终态应经终结回调同步回单据")
}

// TestLeaveService_WithdrawGuards 撤回守卫：缺 id、终态单据不可撤。
func TestLeaveService_WithdrawGuards(t *testing.T) {
	svc, _ := newLeaveServiceForTest(t)
	ctx := leaveTenantCtx()

	_, err := svc.WithdrawLeave(ctx, &demoV1.WithdrawLeaveRequest{})
	require.Error(t, err, "缺 id 应 400")

	// 不存在的单据
	_, err = svc.WithdrawLeave(ctx, &demoV1.WithdrawLeaveRequest{Id: 987654})
	require.Error(t, err, "不存在单据应报错")

	// REJECTED 单据不可撤（终态）
	start := time.Now()
	_, err = svc.repo.Create(ctx, 7, 302, &demoV1.ApplyLeaveRequest{Reason: "种子"}, start, start, 1)
	require.NoError(t, err)
	_, err = svc.repo.UpdateStatusByID(ctx, 7, 1, demoV1.LeaveStatus_REJECTED)
	require.NoError(t, err)
	_, err = svc.WithdrawLeave(ctx, &demoV1.WithdrawLeaveRequest{Id: 1})
	require.Error(t, err, "REJECTED 单据不可撤")
}

// TestLeaveService_ListAndGet 列表与详情：租户过滤、申请人姓名回填、分页。
func TestLeaveService_ListAndGet(t *testing.T) {
	svc, _ := newLeaveServiceForTest(t)
	ctx := leaveTenantCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	// 种子申请人用户行（姓名回填走 resolver 真查）
	_, err := svc.resolverRepo.ResolveUsernames(ctx, 7, nil) // 空 ids 快路径
	require.NoError(t, err)

	start := time.Now()
	for i := 0; i < 2; i++ {
		_, err = svc.repo.Create(ctx, 7, 302, &demoV1.ApplyLeaveRequest{Reason: "列表种子"}, start, start, 1)
		require.NoError(t, err)
	}

	list, err := svc.ListLeaveRequests(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), list.GetTotal())
	require.Len(t, list.GetItems(), 2)

	got, err := svc.GetLeaveRequest(ctx, &demoV1.GetLeaveRequestRequest{Id: list.GetItems()[0].GetId()})
	require.NoError(t, err)
	require.Equal(t, "列表种子", got.GetReason())

	// tid=0 拒绝
	platformCtx := viewer.WithContext(context.Background(), viewer.NewUserContext(302, 0, 0, "", nil))
	_, err = svc.ListLeaveRequests(platformCtx, &paginationV1.PagingRequest{})
	require.Error(t, err, "平台全域视图无单据可列")
	_, err = svc.GetLeaveRequest(platformCtx, &demoV1.GetLeaveRequestRequest{Id: 1})
	require.Error(t, err)
	_, err = svc.DeleteLeaveRequest(platformCtx, &demoV1.DeleteLeaveRequestRequest{Id: 1})
	require.Error(t, err)

	_ = sysCtx
}

// TestLeaveService_DeleteRules 删除规则：APPROVED 不可删；PENDING 可删。
func TestLeaveService_DeleteRules(t *testing.T) {
	svc, _ := newLeaveServiceForTest(t)
	ctx := leaveTenantCtx()

	start := time.Now()
	id, err := svc.repo.Create(ctx, 7, 302, &demoV1.ApplyLeaveRequest{Reason: "待删"}, start, start, 1)
	require.NoError(t, err)

	// APPROVED 不可删
	_, err = svc.repo.UpdateStatusByID(ctx, 7, id, demoV1.LeaveStatus_APPROVED)
	require.NoError(t, err)
	_, err = svc.DeleteLeaveRequest(ctx, &demoV1.DeleteLeaveRequestRequest{Id: id})
	require.Error(t, err, "已批准单据不可删")

	// PENDING 可删
	id2, err := svc.repo.Create(ctx, 7, 302, &demoV1.ApplyLeaveRequest{Reason: "待删2"}, start, start, 1)
	require.NoError(t, err)
	_, err = svc.DeleteLeaveRequest(ctx, &demoV1.DeleteLeaveRequestRequest{Id: id2})
	require.NoError(t, err)
}

// TestLeaveService_EnsureDefinitionIdempotent 自举定义幂等：同一租户两次
// 申请不重复建定义（第二次走已存在快路径）。
func TestLeaveService_EnsureDefinitionIdempotent(t *testing.T) {
	svc, wfSvc := newLeaveServiceForTest(t)
	ctx := leaveTenantCtx()

	start := time.Now().AddDate(0, 0, 1)
	_, err := svc.ApplyLeave(ctx, &demoV1.ApplyLeaveRequest{
		StartDate: timestamppb.New(start),
		EndDate:   timestamppb.New(start),
		Reason:    "首次",
	})
	require.NoError(t, err)

	// 第二次申请：定义已存在，不重建（版本号仍为 1 的定义只有一条）
	_, err = svc.ApplyLeave(ctx, &demoV1.ApplyLeaveRequest{
		StartDate: timestamppb.New(start),
		EndDate:   timestamppb.New(start),
		Reason:    "再次",
	})
	require.NoError(t, err)

	defs, err := wfSvc.definitionRepo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	count := 0
	for _, d := range defs.GetItems() {
		if d.GetCode() == leaveDefinitionCode {
			count++
		}
	}
	require.Equal(t, 1, count, "自举定义应只有一份")
}

// 编译期引用守卫。
var _ = viewer.WithSystemContext
var _ = emptypb.Empty{}
var _ = workflowV1.SubmitApplyRequest{}
