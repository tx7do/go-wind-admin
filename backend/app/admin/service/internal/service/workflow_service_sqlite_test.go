package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bootstrap "github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/tx7do/go-crud/viewer"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/plan"
	"go-wind-admin/app/admin/service/internal/data/ent/planquota"
	"go-wind-admin/app/admin/service/internal/data/ent/user"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowtask"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// workflowSimpleDefJSON 最小两节点定义（windjson v2，与 data 侧冒烟样例同构）：
// start → task(审批人 USER 302) → end。
const workflowSimpleDefJSON = `{
	"version": 2,
	"nodes": [
		{"id": "start", "type": "START"},
		{"id": "approve", "type": "TASK", "approvers": [{"type": "USER", "id": 302}]},
		{"id": "end", "type": "END"}
	],
	"edges": [
		{"from": "start", "to": "approve"},
		{"from": "approve", "to": "end"}
	]
}`

// workflowDefWithApprover 生成指定审批人的两节点定义（windjson v2）。
func workflowDefWithApprover(approverID int64) string {
	return fmt.Sprintf(`{
		"version": 2,
		"nodes": [
			{"id": "start", "type": "START"},
			{"id": "approve", "type": "TASK", "approvers": [{"type": "USER", "id": %d}]},
			{"id": "end", "type": "END"}
		],
		"edges": [
			{"from": "start", "to": "approve"},
			{"from": "approve", "to": "end"}
		]
	}`, approverID)
}

// newWorkflowSvcCtx 构造租户用户 viewer 上下文（callerFromContext 的取值口径：
// viewer.TenantID / viewer.UserID）。
func newWorkflowSvcCtx(uid int64, tid int64) context.Context {
	return viewer.WithContext(context.Background(), viewer.NewUserContext(uid, tid, 0, "", nil))
}

// newWorkflowServiceForTest 装配 WorkflowService（与 NewWorkflowService 生产装配
// 同构：六仓 + FlowStore + NewWorkflowEngine + notifier + usageRepo；notifier 的
// 站内信出口不装配——NotifyManyAsync 对 svc==nil 静默跳过）。quotaNotifier 由
// 调用方注入（配额闸门测试用假实现记录调用）。
func newWorkflowServiceForTest(t *testing.T, quotaNotifier data.QuotaGateNotifier) (*WorkflowService, *entCrud.EntClient[*ent.Client]) {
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

	svc := &WorkflowService{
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
		quotaNotifier:   quotaNotifier,
	}
	return svc, entClient
}

// createAndPublishDefinition 建定义（服务端生成版本号）并发布（DRAFT→ENABLED，
// 经引擎校验），返回定义 ID。
func createAndPublishDefinition(t *testing.T, svc *WorkflowService, ctx context.Context, code, nodeConfig string) int64 {
	t.Helper()
	created, err := svc.CreateWorkflowDefinition(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			Code:       trans.Ptr(code),
			NodeConfig: trans.Ptr(nodeConfig),
		},
	})
	require.NoError(t, err, "创建定义应成功")
	require.Equal(t, int32(1), created.GetVersion(), "首版版本号应由服务端生成为 1")

	_, err = svc.UpdateWorkflowDefinition(ctx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         created.GetId(),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"definition_status"}},
		Data:       &workflowV1.WorkflowDefinition{DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum()},
	})
	require.NoError(t, err, "发布定义（DRAFT→ENABLED）应成功")
	return created.GetId()
}

// submitLeave 以指定发起人提交 leave-demo 申请，返回实例 ID。
func submitLeave(t *testing.T, svc *WorkflowService, ctx context.Context, formData string) int64 {
	t.Helper()
	resp, err := svc.SubmitApply(ctx, &workflowV1.SubmitApplyRequest{Code: "leave-demo", FormData: formData})
	require.NoError(t, err, "提交申请应成功")
	require.NotZero(t, resp.GetInstanceId())
	return resp.GetInstanceId()
}

// recordingQuotaNotifier QuotaGateNotifier 替身：记录"超限即时通知"入参。
type recordingQuotaNotifier struct {
	calls []quotaRejectCall
}

type quotaRejectCall struct {
	tenantID  int64
	quotaType string
	limit     int64
	current   int64
}

func (r *recordingQuotaNotifier) NotifyQuotaRejectedAsync(_ context.Context, tenantID int64, quotaType string, limit, current int64) {
	r.calls = append(r.calls, quotaRejectCall{tenantID: tenantID, quotaType: quotaType, limit: limit, current: current})
}

// seedActiveUser 落一名指定状态用户（转办/加签/委托目标校验用）。
func seedActiveUser(t *testing.T, entClient *entCrud.EntClient[*ent.Client], ctx context.Context, tid int64, uid int64, username string, status user.Status) {
	t.Helper()
	_, err := entClient.Client().User.Create().
		SetID(uid).
		SetTenantID(tid).
		SetUsername(username).
		SetStatus(status).
		Save(ctx)
	require.NoError(t, err)
}

// TestWorkflowServiceSqlite_CreateDefinitionContract 定义 CRUD 契约适配：
// 版本号服务端生成、状态/租户/操作人服务端盖入、无租户上下文拒绝。
func TestWorkflowServiceSqlite_CreateDefinitionContract(t *testing.T) {
	svc, entClient := newWorkflowServiceForTest(t, nil)
	opCtx := newWorkflowSvcCtx(301, 5)

	// 缺 viewer → Forbidden。
	_, err := svc.CreateWorkflowDefinition(context.Background(), &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{Code: trans.Ptr("x")},
	})
	require.Error(t, err, "缺 viewer 上下文应拒绝")

	// 平台全域视图（tid=0）→ Forbidden（tenant 0 定义是死数据）。
	_, err = svc.CreateWorkflowDefinition(newWorkflowSvcCtx(1, 0), &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{Code: trans.Ptr("x")},
	})
	require.Error(t, err, "平台全域视图建定义应拒绝")

	// 正常创建：版本号/状态/租户/创建人全部服务端盖入（客户端越权传值被忽略）。
	created, err := svc.CreateWorkflowDefinition(opCtx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			Code:             trans.Ptr("leave-demo"),
			NodeConfig:       trans.Ptr(workflowSimpleDefJSON),
			DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum(), // 越权传 ENABLED
			Version:          trans.Ptr(int32(99)),                         // 越权传版本号
		},
	})
	require.NoError(t, err)
	require.Equal(t, int32(1), created.GetVersion(), "版本号应由服务端生成（首个为 1）")
	require.Equal(t, workflowV1.WorkflowDefinition_DRAFT, created.GetDefinitionStatus(), "definition_status 应被强制 DRAFT")
	require.Equal(t, int64(5), created.GetTenantId())
	require.Equal(t, int64(301), created.GetCreatedBy())

	// 同 code 再建 → 版本号自增 2（同名 code 自增版本语义）。
	second, err := svc.CreateWorkflowDefinition(opCtx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{Code: trans.Ptr("leave-demo"), NodeConfig: trans.Ptr(workflowSimpleDefJSON)},
	})
	require.NoError(t, err)
	require.Equal(t, int32(2), second.GetVersion(), "同名 code 的下一版本应由服务端自增为 2")

	// List / Get 直读仓储的契约透传。
	listResp, err := svc.ListWorkflowDefinition(opCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), listResp.Total)

	got, err := svc.GetWorkflowDefinition(opCtx, &workflowV1.GetWorkflowDefinitionRequest{
		QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, "leave-demo", got.GetCode())

	_, err = svc.ListWorkflowDefinition(context.Background(), nil)
	require.Error(t, err, "repo 层 List(nil) 守卫应透出")

	// 定义行落库形态：version 必须写库（引擎按 (tenant, code, version) 精确反查）。
	rows, err := entClient.Client().WorkflowDefinition.Query().All(enttest.NewSystemContext(context.Background()))
	require.NoError(t, err)
	require.Len(t, rows, 2)
	for _, r := range rows {
		require.NotNil(t, r.Version, "服务端生成的版本号必须写库")
		require.NotNil(t, r.Code)
	}
}

// TestWorkflowServiceSqlite_UpdateDefinitionContract 定义更新契约：update mask
// 校验、内容编辑仅 DRAFT、发布门禁（引擎是唯一裁判）、ENABLED 不可回退。
func TestWorkflowServiceSqlite_UpdateDefinitionContract(t *testing.T) {
	svc, _ := newWorkflowServiceForTest(t, nil)
	opCtx := newWorkflowSvcCtx(301, 5)

	created, err := svc.CreateWorkflowDefinition(opCtx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{Code: trans.Ptr("leave-demo"), NodeConfig: trans.Ptr(workflowSimpleDefJSON)},
	})
	require.NoError(t, err)
	defID := created.GetId()

	// nil 请求 / 无 Data → BadRequest。
	_, err = svc.UpdateWorkflowDefinition(opCtx, nil)
	require.Error(t, err)
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{Id: defID})
	require.Error(t, err)

	// 无 mask → BadRequest。
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:   defID,
		Data: &workflowV1.WorkflowDefinition{Remark: trans.Ptr("x")},
	})
	require.Error(t, err, "缺 update mask 应拒绝")

	// 非法路径 → BadRequest。
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         defID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
		Data:       &workflowV1.WorkflowDefinition{Code: trans.Ptr("hack")},
	})
	require.Error(t, err, "code 不在可更新路径中")

	// 内容编辑 + 状态切换混带 → BadRequest（要求分开调用）。
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         defID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"node_config", "definition_status"}},
		Data: &workflowV1.WorkflowDefinition{
			NodeConfig:       trans.Ptr(workflowSimpleDefJSON),
			DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum(),
		},
	})
	require.Error(t, err, "内容编辑与状态切换应分开调用")

	// 缺 viewer → Forbidden。
	_, err = svc.UpdateWorkflowDefinition(context.Background(), &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         defID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"remark"}},
		Data:       &workflowV1.WorkflowDefinition{Remark: trans.Ptr("x")},
	})
	require.Error(t, err)

	// DRAFT 态内容编辑 → 成功。
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         defID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"node_config", "remark"}},
		Data: &workflowV1.WorkflowDefinition{
			NodeConfig: trans.Ptr(workflowDefWithApprover(303)),
			Remark:     trans.Ptr("改成 303 审批"),
		},
	})
	require.NoError(t, err, "DRAFT 态内容编辑应成功")

	// 缺内容发布 → BadRequest（definition has no content to publish）。
	emptyDef, err := svc.CreateWorkflowDefinition(opCtx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{Code: trans.Ptr("empty-def")},
	})
	require.NoError(t, err)
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         emptyDef.GetId(),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"definition_status"}},
		Data:       &workflowV1.WorkflowDefinition{DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum()},
	})
	require.Error(t, err, "无内容发布应拒绝")

	// 非法定义内容发布 → BadRequest（引擎校验是唯一裁判；孤立 TASK 无 END 可达）。
	badDef, err := svc.CreateWorkflowDefinition(opCtx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			Code:       trans.Ptr("bad-def"),
			NodeConfig: trans.Ptr(`{"version":2,"nodes":[{"id":"orphan","type":"TASK","approvers":[{"type":"USER","id":302}]}],"edges":[]}`),
		},
	})
	require.NoError(t, err)
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         badDef.GetId(),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"definition_status"}},
		Data:       &workflowV1.WorkflowDefinition{DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum()},
	})
	require.Error(t, err, "孤立无终点的定义应被引擎校验拒绝")

	// 合法发布 → 成功。
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         defID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"definition_status"}},
		Data:       &workflowV1.WorkflowDefinition{DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum()},
	})
	require.NoError(t, err, "合法两节点定义应可发布")

	// ENABLED 后内容编辑 → BadRequest（定义不可变，改动须新建版本）。
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         defID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"remark"}},
		Data:       &workflowV1.WorkflowDefinition{Remark: trans.Ptr("ENABLED 后改内容")},
	})
	require.Error(t, err, "ENABLED 定义不可编辑内容")

	// ENABLED → DRAFT 回退 → BadRequest。
	_, err = svc.UpdateWorkflowDefinition(opCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         defID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"definition_status"}},
		Data:       &workflowV1.WorkflowDefinition{DefinitionStatus: workflowV1.WorkflowDefinition_DRAFT.Enum()},
	})
	require.Error(t, err, "ENABLED 不可回退 DRAFT")
}

// TestWorkflowServiceSqlite_SubmitAuditApproveChain 状态机全链路（经真引擎 +
// SQLite 存储）：提交 → 待办产生 → 审批通过 → 实例终结 + 日志落行。
func TestWorkflowServiceSqlite_SubmitAuditApproveChain(t *testing.T) {
	svc, _ := newWorkflowServiceForTest(t, nil)
	starterCtx := newWorkflowSvcCtx(301, 5)
	approverCtx := newWorkflowSvcCtx(302, 5)

	createAndPublishDefinition(t, svc, starterCtx, "leave-demo", workflowSimpleDefJSON)

	// 提交（version=0 默认解析最新已启用；表单数据进实例变量）。
	resp, err := svc.SubmitApply(starterCtx, &workflowV1.SubmitApplyRequest{
		Code:         "leave-demo",
		FormData:     `{"days":3}`,
		BusinessType: trans.Ptr("LEAVE_DEMO"),
		BusinessId:   trans.Ptr(int64(9001)),
	})
	require.NoError(t, err, "提交申请应成功")
	require.NotZero(t, resp.GetInstanceId())
	instanceID := resp.GetInstanceId()

	// 待办产生：302 名下恰一条 PENDING。
	pending, err := svc.GetMyTasks(approverCtx, &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType_PENDING})
	require.NoError(t, err)
	require.Equal(t, int64(1), pending.GetTotal())
	require.Len(t, pending.GetItems(), 1)
	require.Equal(t, instanceID, pending.GetItems()[0].GetInstanceId())
	taskID := pending.GetItems()[0].GetTaskId()
	require.NotZero(t, taskID)

	// 日志：SUBMIT 一行（引擎 process.started 事件）。
	logs, err := svc.logRepo.ListByInstance(approverCtx, 5, instanceID)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	require.Equal(t, workflowV1.WorkflowLog_SUBMIT, logs[0].GetLogAction())

	// 实例状态：PENDING；发起人视角"我的申请"1 条。
	status, err := svc.instanceRepo.GetStatus(approverCtx, instanceID, 5)
	require.NoError(t, err)
	require.Equal(t, workflowV1.WorkflowInstance_PENDING, status)

	submitted, err := svc.GetMyTasks(starterCtx, &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType_SUBMITTED})
	require.NoError(t, err)
	require.Equal(t, int64(1), submitted.GetTotal())
	require.Len(t, submitted.GetItems(), 1)

	// 任务详情视图（审批前）：审批人可读任务 + 历史 + 表单数据。
	detail, err := svc.GetTask(approverCtx, &workflowV1.GetTaskRequest{
		QueryBy: &workflowV1.GetTaskRequest_Id{Id: taskID},
	})
	require.NoError(t, err, "审批人按任务 ID 查详情应成功")
	require.NotNil(t, detail.GetTask())
	require.Contains(t, detail.GetFormData(), `"days"`)
	require.Len(t, detail.GetLogs(), 1)

	// 非待办人按任务 ID 查详情 → NotFound（三重谓词含 assignee）。
	_, err = svc.GetTask(newWorkflowSvcCtx(999, 5), &workflowV1.GetTaskRequest{
		QueryBy: &workflowV1.GetTaskRequest_Id{Id: taskID},
	})
	require.Error(t, err)

	// 实例视图：发起人（参与者）可查历史 + 表单。
	instView, err := svc.GetTask(starterCtx, &workflowV1.GetTaskRequest{
		QueryBy: &workflowV1.GetTaskRequest_InstanceId{InstanceId: instanceID},
	})
	require.NoError(t, err, "发起人按实例查申请进展应成功")
	require.Nil(t, instView.GetTask(), "实例视图不带任务行")
	require.Contains(t, instView.GetFormData(), `"days"`)
	require.Len(t, instView.GetLogs(), 1)

	// 实例视图：非参与者 → Forbidden。
	_, err = svc.GetTask(newWorkflowSvcCtx(999, 5), &workflowV1.GetTaskRequest{
		QueryBy: &workflowV1.GetTaskRequest_InstanceId{InstanceId: instanceID},
	})
	require.Error(t, err, "非参与者按实例查询应被拒")

	// 审批通过。
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{
		TaskId:  taskID,
		Action:  workflowV1.AuditAction_APPROVE,
		Comment: "同意",
	})
	require.NoError(t, err, "审批通过应成功")

	// 实例 APPROVED + 任务 APPROVED + 日志 SUBMIT/APPROVE 两行。
	status, err = svc.instanceRepo.GetStatus(approverCtx, instanceID, 5)
	require.NoError(t, err)
	require.Equal(t, workflowV1.WorkflowInstance_APPROVED, status)

	statuses, err := svc.taskRepo.ListNodeTaskStatuses(approverCtx, 5, instanceID, "approve")
	require.NoError(t, err)
	require.Equal(t, []workflowtask.TaskStatus{workflowtask.TaskStatusApproved}, statuses)

	logs, err = svc.logRepo.ListByInstance(approverCtx, 5, instanceID)
	require.NoError(t, err)
	require.Len(t, logs, 2)
	require.Equal(t, workflowV1.WorkflowLog_APPROVE, logs[1].GetLogAction())
	require.Equal(t, "同意", logs[1].GetComment())

	// 已办列表：302 视角 1 条，带实例 ID。
	done, err := svc.GetMyTasks(approverCtx, &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType_DONE})
	require.NoError(t, err)
	require.Equal(t, int64(1), done.GetTotal())
	require.Len(t, done.GetItems(), 1)
	require.Equal(t, instanceID, done.GetItems()[0].GetInstanceId())
}

// TestWorkflowServiceSqlite_SubmitRejectAndWithdraw 驳回与撤回路径：
// 驳回 → REJECTED；申请人撤回 → WITHDRAWN + 待办全取消 + WITHDRAW 日志。
func TestWorkflowServiceSqlite_SubmitRejectAndWithdraw(t *testing.T) {
	svc, _ := newWorkflowServiceForTest(t, nil)
	starterCtx := newWorkflowSvcCtx(301, 5)
	approverCtx := newWorkflowSvcCtx(302, 5)

	createAndPublishDefinition(t, svc, starterCtx, "leave-demo", workflowSimpleDefJSON)

	// —— 驳回路径 ——
	rejInstance := submitLeave(t, svc, starterCtx, "")
	pending, err := svc.GetMyTasks(approverCtx, &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType_PENDING})
	require.NoError(t, err)
	require.Len(t, pending.GetItems(), 1)

	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{
		TaskId: pending.GetItems()[0].GetTaskId(),
		Action: workflowV1.AuditAction_REJECT,
	})
	require.NoError(t, err, "驳回应成功")

	status, err := svc.instanceRepo.GetStatus(approverCtx, rejInstance, 5)
	require.NoError(t, err)
	require.Equal(t, workflowV1.WorkflowInstance_REJECTED, status)

	// —— 撤回路径 ——
	wdInstance := submitLeave(t, svc, starterCtx, "")

	// 非申请人撤回 → 引擎 ErrForbidden → 403。
	_, err = svc.WithdrawApply(newWorkflowSvcCtx(999, 5), &workflowV1.WithdrawApplyRequest{InstanceId: wdInstance})
	require.Error(t, err, "非申请人撤回应被拒绝")

	// 申请人撤回 → WITHDRAWN + 待办取消 + WITHDRAW 日志。
	_, err = svc.WithdrawApply(starterCtx, &workflowV1.WithdrawApplyRequest{InstanceId: wdInstance})
	require.NoError(t, err, "申请人撤回应成功")

	status, err = svc.instanceRepo.GetStatus(starterCtx, wdInstance, 5)
	require.NoError(t, err)
	require.Equal(t, workflowV1.WorkflowInstance_WITHDRAWN, status)

	hasPending, err := svc.taskRepo.HasPendingByInstance(starterCtx, 5, wdInstance)
	require.NoError(t, err)
	require.False(t, hasPending, "撤回后待办应全部取消")

	logs, err := svc.logRepo.ListByInstance(starterCtx, 5, wdInstance)
	require.NoError(t, err)
	require.NotEmpty(t, logs)
	require.Equal(t, workflowV1.WorkflowLog_WITHDRAW, logs[len(logs)-1].GetLogAction(), "撤回应补 WITHDRAW 日志行")

	// 幂等性：再次撤回已终结实例 → 引擎 ErrInvalidState。
	_, err = svc.WithdrawApply(starterCtx, &workflowV1.WithdrawApplyRequest{InstanceId: wdInstance})
	require.Error(t, err, "重复撤回已终结实例应失败")
}

// TestWorkflowServiceSqlite_SubmitGuards 提交守卫与表单定义查询。
func TestWorkflowServiceSqlite_SubmitGuards(t *testing.T) {
	svc, _ := newWorkflowServiceForTest(t, nil)
	starterCtx := newWorkflowSvcCtx(301, 5)

	// 草稿定义（未发布）→ definition not enabled。
	_, err := svc.CreateWorkflowDefinition(starterCtx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{Code: trans.Ptr("draft-flow"), NodeConfig: trans.Ptr(workflowSimpleDefJSON)},
	})
	require.NoError(t, err)

	_, err = svc.SubmitApply(starterCtx, &workflowV1.SubmitApplyRequest{Code: "draft-flow"})
	require.Error(t, err, "草稿定义不可发起")

	// 未知道具 → NotFound。
	_, err = svc.SubmitApply(starterCtx, &workflowV1.SubmitApplyRequest{Code: "no-such-flow"})
	require.Error(t, err)

	// 平台全域视图 → Forbidden。
	_, err = svc.SubmitApply(newWorkflowSvcCtx(301, 0), &workflowV1.SubmitApplyRequest{Code: "x"})
	require.Error(t, err, "平台全域视图提交应拒绝")

	// 缺 viewer → Forbidden。
	_, err = svc.SubmitApply(context.Background(), &workflowV1.SubmitApplyRequest{Code: "x"})
	require.Error(t, err)

	// 已发布定义 + 非法表单 JSON → BadRequest。
	createAndPublishDefinition(t, svc, starterCtx, "leave-demo", workflowSimpleDefJSON)
	_, err = svc.SubmitApply(starterCtx, &workflowV1.SubmitApplyRequest{Code: "leave-demo", FormData: "not-json"})
	require.Error(t, err, "非法表单 JSON 应拒绝")

	// GetApplyForm：空参拒绝、缺 viewer 拒绝、不存在版本拒绝。
	_, err = svc.GetApplyForm(starterCtx, &workflowV1.GetApplyFormRequest{})
	require.Error(t, err)
	_, err = svc.GetApplyForm(context.Background(), &workflowV1.GetApplyFormRequest{Code: "leave-demo", Version: 1})
	require.Error(t, err)
	_, err = svc.GetApplyForm(starterCtx, &workflowV1.GetApplyFormRequest{Code: "leave-demo", Version: 99})
	require.Error(t, err)

	// 已启用定义可取表单定义（未设 form_schema 回空串）。
	form, err := svc.GetApplyForm(starterCtx, &workflowV1.GetApplyFormRequest{Code: "leave-demo", Version: 1})
	require.NoError(t, err)
	require.Empty(t, form.GetFormSchema(), "未设 form_schema 的定义回空串")
}

// TestWorkflowServiceSqlite_AuditTaskForwardAndAddApprover 转办与加签：
// 目标校验（0/自己/不在职）、转办改指派 + FORWARD 日志、加签产新待办 + 加签日志。
func TestWorkflowServiceSqlite_AuditTaskForwardAndAddApprover(t *testing.T) {
	svc, entClient := newWorkflowServiceForTest(t, nil)
	ctx := enttest.NewSystemContext(context.Background())
	starterCtx := newWorkflowSvcCtx(301, 5)
	approverCtx := newWorkflowSvcCtx(302, 5)

	// 转办/加签目标：309/310 在职、311 禁用。
	seedActiveUser(t, entClient, ctx, 5, 309, "forward-target", user.StatusNormal)
	seedActiveUser(t, entClient, ctx, 5, 310, "additional-approver", user.StatusNormal)
	seedActiveUser(t, entClient, ctx, 5, 311, "disabled-user", user.StatusDisabled)

	createAndPublishDefinition(t, svc, starterCtx, "leave-demo", workflowSimpleDefJSON)
	instanceID := submitLeave(t, svc, starterCtx, "")
	pending, err := svc.GetMyTasks(approverCtx, &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType_PENDING})
	require.NoError(t, err)
	require.Len(t, pending.GetItems(), 1)
	taskID := pending.GetItems()[0].GetTaskId()

	// —— FORWARD ——
	// 目标 0 / 自己 → BadRequest。
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_FORWARD, ForwardTo: 0})
	require.Error(t, err)
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_FORWARD, ForwardTo: 302})
	require.Error(t, err, "转办给自己应拒绝")

	// 目标不在职 → BadRequest。
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_FORWARD, ForwardTo: 311})
	require.Error(t, err, "转办给禁用用户应拒绝")

	// 非待办人转办 → Forbidden（GetState 后 assignee 校验）。
	_, err = svc.AuditTask(starterCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_FORWARD, ForwardTo: 309})
	require.Error(t, err, "非待办人转办应被拒")

	// 正常转办 → 指派改 309 + FORWARD 日志。
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_FORWARD, ForwardTo: 309})
	require.NoError(t, err, "转办应成功")

	assignee, isPending, gotInst, _, err := svc.taskRepo.GetState(approverCtx, taskID, 5)
	require.NoError(t, err)
	require.Equal(t, int64(309), assignee, "转办后指派人应为 309")
	require.True(t, isPending, "转办不改任务状态")
	require.Equal(t, instanceID, gotInst)

	logs, err := svc.logRepo.ListByInstance(approverCtx, 5, instanceID)
	require.NoError(t, err)
	require.Len(t, logs, 2)
	require.Equal(t, workflowV1.WorkflowLog_FORWARD, logs[1].GetLogAction(), "转办应补 FORWARD 日志")

	// —— ADD_APPROVER ——
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_ADD_APPROVER, AdditionalApprover: 0})
	require.Error(t, err)
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_ADD_APPROVER, AdditionalApprover: 302})
	require.Error(t, err, "加签给自己应拒绝")
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_ADD_APPROVER, AdditionalApprover: 311})
	require.Error(t, err, "加签给禁用用户应拒绝")

	// 正常加签 → 310 名下多一条待办 + 加签日志（FORWARD 动作 + 固定文案）。
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction_ADD_APPROVER, AdditionalApprover: 310})
	require.NoError(t, err, "加签应成功")

	addPending, err := svc.GetMyTasks(newWorkflowSvcCtx(310, 5), &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType_PENDING})
	require.NoError(t, err)
	require.Equal(t, int64(1), addPending.GetTotal(), "加签人应有一条新待办")
	require.Len(t, addPending.GetItems(), 1)
	require.Equal(t, instanceID, addPending.GetItems()[0].GetInstanceId())

	logs, err = svc.logRepo.ListByInstance(approverCtx, 5, instanceID)
	require.NoError(t, err)
	require.Len(t, logs, 3)
	require.Equal(t, workflowV1.WorkflowLog_FORWARD, logs[2].GetLogAction(), "加签走 FORWARD 动作记日志")
	require.Contains(t, logs[2].GetComment(), "加签")

	// 非法动作 → BadRequest。
	_, err = svc.AuditTask(approverCtx, &workflowV1.AuditTaskRequest{TaskId: taskID, Action: workflowV1.AuditAction(99)})
	require.Error(t, err)
}

// TestWorkflowServiceSqlite_QuotaGate WORKFLOW_INSTANCE 配额闸门：限额明确且用满
// 才拒绝并即时通知；无套餐/无配额条目 fail-open 放行。
func TestWorkflowServiceSqlite_QuotaGate(t *testing.T) {
	rec := &recordingQuotaNotifier{}
	svc, entClient := newWorkflowServiceForTest(t, rec)
	ctx := enttest.NewSystemContext(context.Background())
	starterCtx := newWorkflowSvcCtx(301, 5)

	// 种套餐 + WORKFLOW_INSTANCE 配额（限额 1）+ 挂套餐的租户。
	planRow, err := entClient.Client().Plan.Create().
		SetName("配额测试套餐").
		SetVersion(plan.VersionFree).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().PlanQuota.Create().
		SetPlanID(planRow.ID).
		SetQuotaType(planquota.QuotaTypeWorkflowInstance).
		SetQuotaValue(1).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().Tenant.Create().
		SetID(5).
		SetName("配额测试租户").
		SetCode("quota-tenant").
		SetPlanID(planRow.ID).
		Save(ctx)
	require.NoError(t, err)

	createAndPublishDefinition(t, svc, starterCtx, "leave-demo", workflowSimpleDefJSON)

	// 第 1 单：配额 0/1 → 放行。
	first := submitLeave(t, svc, starterCtx, "")
	require.NotZero(t, first)

	// 第 2 单：当月已 1/1 → 拒绝 + 即时通知。
	_, err = svc.SubmitApply(starterCtx, &workflowV1.SubmitApplyRequest{Code: "leave-demo"})
	require.Error(t, err, "配额用满后提交应被拒绝")
	require.Contains(t, err.Error(), "WORKFLOW_INSTANCE", "拒绝错误应带配额类型")
	require.Len(t, rec.calls, 1, "超限应即时通知一次")
	require.Equal(t, int64(5), rec.calls[0].tenantID)
	require.Equal(t, "WORKFLOW_INSTANCE", rec.calls[0].quotaType)
	require.Equal(t, int64(1), rec.calls[0].limit)
	require.Equal(t, int64(1), rec.calls[0].current)

	// 无套餐租户 fail-open：不设配额直接放行。
	otherCtx := newWorkflowSvcCtx(401, 6)
	createAndPublishDefinition(t, svc, otherCtx, "other-tenant-flow", workflowDefWithApprover(402))
	resp, err := svc.SubmitApply(otherCtx, &workflowV1.SubmitApplyRequest{Code: "other-tenant-flow"})
	require.NoError(t, err, "无配额条目应 fail-open 放行")
	require.NotZero(t, resp.GetInstanceId())

	require.Len(t, rec.calls, 1, "放行路径不应触发通知")

	// 断言配额条目经 GetUsage 映射正确（WORKFLOW_INSTANCE 不再落 UNSPECIFIED）。
	usage, err := svc.tenantUsageRepo.GetUsage(starterCtx, 5)
	require.NoError(t, err)
	found := false
	for _, q := range usage.GetQuotas() {
		if q.GetQuotaType() == identityV1.PlanQuota_WORKFLOW_INSTANCE {
			found = true
			require.Equal(t, uint64(1), q.GetQuotaValue())
		}
	}
	require.True(t, found, "GetUsage 应映射出 WORKFLOW_INSTANCE 配额条目")
}

// TestWorkflowServiceSqlite_DelegationContract 委托 CRUD 契约与委托代办生效：
// 守卫（自委托/代他人设/目标不在职）、Upsert、列表、删除、任务解析时代理人顶替。
func TestWorkflowServiceSqlite_DelegationContract(t *testing.T) {
	svc, entClient := newWorkflowServiceForTest(t, nil)
	ctx := enttest.NewSystemContext(context.Background())
	delegatorCtx := newWorkflowSvcCtx(305, 5)

	seedActiveUser(t, entClient, ctx, 5, 305, "delegator", user.StatusNormal)
	seedActiveUser(t, entClient, ctx, 5, 306, "delegate", user.StatusNormal)

	// —— SetWorkflowDelegation 守卫 ——
	_, err := svc.SetWorkflowDelegation(delegatorCtx, &workflowV1.SetWorkflowDelegationRequest{})
	require.Error(t, err, "缺 data 应拒绝")

	_, err = svc.SetWorkflowDelegation(delegatorCtx, &workflowV1.SetWorkflowDelegationRequest{
		Data: &workflowV1.WorkflowDelegation{DelegatorUserId: trans.Ptr(int64(305))},
	})
	require.Error(t, err, "缺代理人应拒绝")

	_, err = svc.SetWorkflowDelegation(delegatorCtx, &workflowV1.SetWorkflowDelegationRequest{
		Data: &workflowV1.WorkflowDelegation{DelegatorUserId: trans.Ptr(int64(305)), DelegateUserId: trans.Ptr(int64(305))},
	})
	require.Error(t, err, "自委托应拒绝")

	_, err = svc.SetWorkflowDelegation(delegatorCtx, &workflowV1.SetWorkflowDelegationRequest{
		Data: &workflowV1.WorkflowDelegation{DelegatorUserId: trans.Ptr(int64(999)), DelegateUserId: trans.Ptr(int64(306))},
	})
	require.Error(t, err, "代他人设委托应拒绝")

	_, err = svc.SetWorkflowDelegation(delegatorCtx, &workflowV1.SetWorkflowDelegationRequest{
		Data: &workflowV1.WorkflowDelegation{DelegatorUserId: trans.Ptr(int64(305)), DelegateUserId: trans.Ptr(int64(88888))},
	})
	require.Error(t, err, "被委托人不存在应拒绝")

	// —— 正常设置（Upsert 建行）——
	set1, err := svc.SetWorkflowDelegation(delegatorCtx, &workflowV1.SetWorkflowDelegationRequest{
		Data: &workflowV1.WorkflowDelegation{DelegatorUserId: trans.Ptr(int64(305)), DelegateUserId: trans.Ptr(int64(306))},
	})
	require.NoError(t, err, "设置委托应成功")
	require.Equal(t, int64(306), set1.GetDelegateUserId())
	require.Equal(t, int64(5), set1.GetTenantId())

	// 委托生效：305 是审批人时，任务落给代理人 306。
	starterCtx := newWorkflowSvcCtx(301, 5)
	createAndPublishDefinition(t, svc, starterCtx, "delegated-flow", workflowDefWithApprover(305))
	resp, err := svc.SubmitApply(starterCtx, &workflowV1.SubmitApplyRequest{Code: "delegated-flow"})
	require.NoError(t, err)
	instanceID := resp.GetInstanceId()

	delegatePending, err := svc.GetMyTasks(newWorkflowSvcCtx(306, 5), &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType_PENDING})
	require.NoError(t, err)
	require.Equal(t, int64(1), delegatePending.GetTotal(), "代理人 306 应顶替收到待办")
	require.Len(t, delegatePending.GetItems(), 1)
	require.Equal(t, instanceID, delegatePending.GetItems()[0].GetInstanceId())

	origPending, err := svc.GetMyTasks(delegatorCtx, &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType_PENDING})
	require.NoError(t, err)
	require.Zero(t, origPending.GetTotal(), "委托人 305 不应再直接持有待办")

	// —— List / Delete 契约 ——
	listResp, err := svc.ListWorkflowDelegation(delegatorCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.Total)

	_, err = svc.DeleteWorkflowDelegation(newWorkflowSvcCtx(999, 5), &workflowV1.DeleteWorkflowDelegationRequest{Id: set1.GetId()})
	require.Error(t, err, "非委托人删除应 NotFound")

	_, err = svc.DeleteWorkflowDelegation(delegatorCtx, &workflowV1.DeleteWorkflowDelegationRequest{Id: set1.GetId()})
	require.NoError(t, err, "委托人删除自己的委托应成功")

	listResp, err = svc.ListWorkflowDelegation(delegatorCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Zero(t, listResp.Total)
}

// TestWorkflowServiceSqlite_GetMyTasksInvalidListType 非法列表类型 → BadRequest。
func TestWorkflowServiceSqlite_GetMyTasksInvalidListType(t *testing.T) {
	svc, _ := newWorkflowServiceForTest(t, nil)
	opCtx := newWorkflowSvcCtx(301, 5)

	_, err := svc.GetMyTasks(opCtx, &workflowV1.GetMyTasksRequest{ListType: workflowV1.ListType(99)})
	require.Error(t, err, "非法列表类型应拒绝")

	_, err = svc.GetMyTasks(context.Background(), &workflowV1.GetMyTasksRequest{})
	require.Error(t, err, "缺 viewer 应拒绝")

	// GetTask 缺查询键 → NotFound（taskRepo 查 id=0）。
	_, err = svc.GetTask(opCtx, &workflowV1.GetTaskRequest{})
	require.Error(t, err)
}
