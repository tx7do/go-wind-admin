package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-wind-flow/flow"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowlog"
)

// WorkflowService 工作流服务。引擎内核由 go-wind-flow 承担（见
// workflow_engine.go 的装配与 SPI 适配），本文件只做 RPC 契约适配：
// 定义/委托 CRUD 与列表查询直读仓储，状态迁移（提交/审批/撤回）经引擎。
type WorkflowService struct {
	workflowV1.UnimplementedWorkflowServiceServer

	log *bLogger.Helper

	definitionRepo *data.WorkflowDefinitionRepo
	instanceRepo   *data.WorkflowInstanceRepo
	taskRepo       *data.WorkflowTaskRepo
	logRepo        *data.WorkflowLogRepo
	resolverRepo   *data.WorkflowResolverRepo
	delegationRepo *data.WorkflowDelegationRepo

	flowStore *data.FlowStore
	engine    *flow.Engine
	notifier  *WorkflowNotifier

	// 配额闸门（WORKFLOW_INSTANCE，M1.5）：usage 查套餐配额条目，notifier
	// 超限即时通知（QuotaGateNotifier 接口解环，NotificationService 实现）。
	tenantUsageRepo *data.TenantUsageRepo
	quotaNotifier   data.QuotaGateNotifier
}

func NewWorkflowService(
	ctx *bootstrap.Context,
	definitionRepo *data.WorkflowDefinitionRepo,
	instanceRepo *data.WorkflowInstanceRepo,
	taskRepo *data.WorkflowTaskRepo,
	logRepo *data.WorkflowLogRepo,
	resolverRepo *data.WorkflowResolverRepo,
	delegationRepo *data.WorkflowDelegationRepo,
	flowStore *data.FlowStore,
	engine *flow.Engine,
	notifier *WorkflowNotifier,
	tenantUsageRepo *data.TenantUsageRepo,
	quotaNotifier data.QuotaGateNotifier,
) *WorkflowService {
	return &WorkflowService{
		log:             ctx.NewLoggerHelper("workflow/service/core-service"),
		definitionRepo:  definitionRepo,
		instanceRepo:    instanceRepo,
		taskRepo:        taskRepo,
		logRepo:         logRepo,
		resolverRepo:    resolverRepo,
		delegationRepo:  delegationRepo,
		flowStore:       flowStore,
		engine:          engine,
		notifier:        notifier,
		tenantUsageRepo: tenantUsageRepo,
		quotaNotifier:   quotaNotifier,
	}
}

// callerFromContext 从 viewer context 取 (tenantID, userID)，二者任一为 0 即 fail-closed。
func callerFromContext(ctx context.Context) (int64, int64, bool) {
	vc, exist := viewer.FromContext(ctx)
	if !exist || vc == nil {
		return 0, 0, false
	}
	tid := int64(vc.TenantID())
	uid := int64(vc.UserID())
	if uid == 0 {
		return 0, 0, false
	}
	return tid, uid, true
}

// mapFlowError 把引擎哨兵错误映射为 gRPC 业务错误。
func (s *WorkflowService) mapFlowError(err error) error {
	if err == nil {
		return nil
	}
	s.log.Errorf(context.Background(), "workflow engine error: %s", err.Error())
	switch {
	case errors.Is(err, flow.ErrNotFound):
		return adminV1.ErrorNotFound("workflow object not found")
	case errors.Is(err, flow.ErrInvalidState):
		return adminV1.ErrorConflict("invalid workflow state")
	case errors.Is(err, flow.ErrForbidden):
		return adminV1.ErrorForbidden("not your pending task")
	case errors.Is(err, flow.ErrInvalidDefinition),
		errors.Is(err, flow.ErrExpression),
		errors.Is(err, flow.ErrScript):
		return adminV1.ErrorBadRequest("invalid workflow operation: %s", err.Error())
	default:
		return err
	}
}

// ===================== 定义管理 =====================

func (s *WorkflowService) CreateWorkflowDefinition(ctx context.Context, req *workflowV1.CreateWorkflowDefinitionRequest) (*workflowV1.WorkflowDefinition, error) {
	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	// 平台全域视图建定义会落 tenant 0——定义提交按租户隔离解析（tid>0），
	// tenant 0 的定义永远无法被发起，属于死数据。明确拒之。
	if tid == 0 {
		return nil, adminV1.ErrorForbidden("definitions require a tenant context: select a tenant (X-Tenant-Id) first")
	}

	// 强制落 DRAFT，忽略客户端传入的 definition_status。
	if req.Data != nil {
		req.Data.DefinitionStatus = workflowV1.WorkflowDefinition_DRAFT.Enum()
		req.Data.TenantId = trans.Ptr(tid)
		req.Data.CreatedBy = trans.Ptr(uid)
		// 版本号服务端定（同名 code 自增）——不写库会连锁炸引擎实例保存
		//（flowInstanceStore.Save 按 (tenant, code, version) 精确反查定义）。
		ver, verr := s.definitionRepo.NextVersion(ctx, tid, req.Data.GetCode())
		if verr != nil {
			return nil, verr
		}
		req.Data.Version = trans.Ptr(ver)
	}

	return s.definitionRepo.Create(ctx, req)
}

func (s *WorkflowService) ListWorkflowDefinition(ctx context.Context, req *paginationV1.PagingRequest) (*workflowV1.ListWorkflowDefinitionResponse, error) {
	return s.definitionRepo.List(ctx, req)
}

func (s *WorkflowService) GetWorkflowDefinition(ctx context.Context, req *workflowV1.GetWorkflowDefinitionRequest) (*workflowV1.WorkflowDefinition, error) {
	return s.definitionRepo.Get(ctx, req)
}

// UpdateWorkflowDefinition 允许两类更新：
//  1. definition_status 切换（任意态）：DRAFT→ENABLED 前经引擎校验
//     （flow.ValidateDefinition 是发布唯一裁判，零副作用）；
//  2. 草稿内容编辑（DRAFT 态独占）：node_config / form_schema / remark——
//     设计器画布保存走此路径；ENABLED 定义不可变，改内容须新建版本。
func (s *WorkflowService) UpdateWorkflowDefinition(ctx context.Context, req *workflowV1.UpdateWorkflowDefinitionRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}
	tid, _, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}

	mask := req.GetUpdateMask()
	paths := mask.GetPaths()
	if len(paths) == 0 {
		return nil, adminV1.ErrorBadRequest("update mask required")
	}
	for _, p := range paths {
		switch p {
		case "definition_status", "node_config", "form_schema", "remark":
			// 合法路径，继续
		default:
			return nil, adminV1.ErrorBadRequest("field %q is not updatable", p)
		}
	}

	contentEdit := false
	for _, p := range paths {
		if p == "node_config" || p == "form_schema" || p == "remark" {
			contentEdit = true
		}
	}
	if contentEdit {
		// 内容编辑仅 DRAFT 态可用；同时混带状态切换的请求一并拒绝（分开两次调用）。
		for _, p := range paths {
			if p == "definition_status" {
				return nil, adminV1.ErrorBadRequest("split status change and content edit into separate calls")
			}
		}
		row, rowErr := s.definitionRepo.Get(ctx, &workflowV1.GetWorkflowDefinitionRequest{
			QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: req.GetId()},
		})
		if rowErr != nil {
			return nil, rowErr
		}
		if row.DefinitionStatus == nil || *row.DefinitionStatus != workflowV1.WorkflowDefinition_DRAFT {
			return nil, adminV1.ErrorBadRequest("only DRAFT definitions can be edited; create a new version instead")
		}
	}

	// DRAFT → ENABLED 发布门禁：引擎是唯一裁判。解析（按格式嗅探）+ 全量校验，
	// 零副作用——失败原样透出（错误带节点 ID，设计器据此定位画布元素）。
	statusChange := false
	for _, p := range paths {
		if p == "definition_status" {
			statusChange = true
		}
	}
	if statusChange {
		row, rowErr := s.definitionRepo.Get(ctx, &workflowV1.GetWorkflowDefinitionRequest{
			QueryBy: &workflowV1.GetWorkflowDefinitionRequest_Id{Id: req.GetId()},
		})
		if rowErr != nil {
			return nil, rowErr
		}
		targetStatus := req.Data.GetDefinitionStatus()
		if row.GetDefinitionStatus() == workflowV1.WorkflowDefinition_ENABLED &&
			targetStatus == workflowV1.WorkflowDefinition_DRAFT {
			return nil, adminV1.ErrorBadRequest("ENABLED definition cannot revert to DRAFT; create a new version instead")
		}
		if targetStatus == workflowV1.WorkflowDefinition_ENABLED {
			if row.NodeConfig == nil || *row.NodeConfig == "" {
				return nil, adminV1.ErrorBadRequest("definition has no content to publish")
			}
			def, parseErr := s.flowStore.ParseDefinitionRow(tid, row.GetCode(), int(row.GetVersion()), *row.NodeConfig)
			if parseErr != nil {
				return nil, adminV1.ErrorBadRequest("invalid definition: %s", parseErr.Error())
			}
			if verr := flow.ValidateDefinition(def); verr != nil {
				return nil, adminV1.ErrorBadRequest("invalid definition: %s", verr.Error())
			}
		}
	}

	if err := s.definitionRepo.Update(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// ===================== 申请提交 =====================

func (s *WorkflowService) SubmitApply(ctx context.Context, req *workflowV1.SubmitApplyRequest) (*workflowV1.SubmitApplyResponse, error) {
	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	// 平台全域视图（tid=0）无法按租户解析定义（定义按租户隔离），明确拒之
	// 而不是让定义查询报出莫名的 "missing viewer context"。
	if tid == 0 {
		return nil, adminV1.ErrorForbidden("approval requires a tenant context: select a tenant (X-Tenant-Id) first")
	}

	// 配额闸门（WORKFLOW_INSTANCE，M1.5）：每租户当月审批实例数上限。
	// fail-open 同 quota_enforcer 口径：无套餐/无配额条目/计量失败 → 放行；
	// 拒绝只在“配额明确存在且已用满”时发生。超限即时通知（双层冷却）。
	if s.tenantUsageRepo != nil && tid > 0 {
		usage, guErr := s.tenantUsageRepo.GetUsage(ctx, tid)
		if guErr == nil {
			if limit, ok := quotaLimitFromUsages(usage.GetQuotas(), identityV1.PlanQuota_WORKFLOW_INSTANCE); ok {
				current := s.countInstancesInMonth(ctx, tid)
				if int64(current) >= limit {
					if s.quotaNotifier != nil {
						s.quotaNotifier.NotifyQuotaRejectedAsync(ctx, tid, "WORKFLOW_INSTANCE", limit, int64(current))
					}
					return nil, quotaExceededError("WORKFLOW_INSTANCE", limit, int64(current))
				}
			}
		}
		// GetUsage 失败 → fail-open 放行
	}

	// 1. 取定义，校验 ENABLED（定义状态门禁在业务侧，引擎只认已存在的定义）。
	def, err := s.definitionRepo.GetByCodeVersion(ctx, req.GetCode(), req.GetVersion())
	if err != nil {
		return nil, err
	}
	if def.DefinitionStatus == nil || *def.DefinitionStatus != workflowV1.WorkflowDefinition_ENABLED {
		return nil, adminV1.ErrorBadRequest("definition not enabled")
	}

	// 2. 表单数据 → 实例变量（网关条件与动态办理人共享该命名空间）。
	vars, err := decodeFormVars(req.GetFormData())
	if err != nil {
		return nil, adminV1.ErrorBadRequest("form data is not valid json")
	}

	// 3. 引擎启动实例：实例/令牌/任务/日志一次事务落库，推进到首个阻塞点。
	// Version 传**已解析**的最新版本（req 版本号缺省=0 表示"默认最新"，已在
	// GetByCodeVersion 解析；若把 0 直传引擎，实例会携带 v0，Save 按
	// (tenant, code, v0) 精确反查定义必 miss）。
	var instanceID int64
	err = s.flowStore.WithTx(ctx, func(ctx context.Context) error {
		inst, _, err := s.engine.Start(ctx, flow.StartRequest{
			TenantID:     data.FlowIDOf(tid),
			Key:          req.GetCode(),
			Version:      int(def.GetVersion()),
			BusinessKey:  data.FlowIDOf(req.GetBusinessId()),
			BusinessType: req.GetBusinessType(),
			StarterID:    data.FlowIDOf(uid),
			Variables:    vars,
		})
		if err != nil {
			return err
		}
		instanceID = data.FromFlowIDOrZero(inst.ID)
		return nil
	})
	if err != nil {
		return nil, s.mapFlowError(err)
	}

	return &workflowV1.SubmitApplyResponse{InstanceId: instanceID}, nil
}

// decodeFormVars 表单 JSON → 实例变量环境。
func decodeFormVars(formData string) (flow.Vars, error) {
	if formData == "" {
		return flow.Vars{}, nil
	}
	m := map[string]any{}
	if err := json.Unmarshal([]byte(formData), &m); err != nil {
		return nil, err
	}
	return flow.Vars(m), nil
}

// countInstancesInMonth 当月（自然月 1 号 0 点起）该租户发起的审批实例数。
// WORKFLOW_INSTANCE 配额的计量口径：月度累计（提交即计，含已终结——与
// API_CALL 按活表计数的“滚动口径”不同，配额语义是“每月可发起量”）。
func (s *WorkflowService) countInstancesInMonth(ctx context.Context, tenantID int64) int {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	count, err := s.instanceRepo.CountByTenantSince(ctx, tenantID, monthStart)
	if err != nil {
		// 计量失败按 0 处理：配合 GetUsage 成功的前置，这里不会误拒
		//（limit>0 时 count=0 未达上限放行）——失败语义与 fail-open 一致。
		s.log.Errorf(ctx, "count monthly workflow instances failed: %s", err.Error())
		return 0
	}
	return count
}

// ===================== 审批 =====================

func (s *WorkflowService) AuditTask(ctx context.Context, req *workflowV1.AuditTaskRequest) (*emptypb.Empty, error) {
	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}

	switch req.GetAction() {
	case workflowV1.AuditAction_APPROVE, workflowV1.AuditAction_REJECT:
		outcome := flow.OutcomeApprove
		if req.GetAction() == workflowV1.AuditAction_REJECT {
			outcome = flow.OutcomeReject
		}
		err := s.flowStore.WithTx(ctx, func(ctx context.Context) error {
			return s.engine.CompleteTask(ctx, flow.CompleteTaskRequest{
				TaskID:  data.FlowIDOf(req.GetTaskId()),
				ActorID: data.FlowIDOf(uid),
				Outcome: outcome,
				Comment: req.GetComment(),
			})
		})
		return &emptypb.Empty{}, s.mapFlowError(err)

	case workflowV1.AuditAction_FORWARD:
		forwardTo := req.GetForwardTo()
		if forwardTo == 0 || int64(forwardTo) == uid {
			return nil, adminV1.ErrorBadRequest("invalid forward target")
		}
		active, err := s.resolverRepo.UserIsActive(ctx, tid, int64(forwardTo))
		if err != nil {
			return nil, err
		}
		if !active {
			return nil, adminV1.ErrorBadRequest("forward target user is unavailable")
		}
		// 取任务状态供日志（assignee/待办校验引擎会再做一次，这里先给出文案）。
		assignee, pending, fwInstanceID, nodeID, err := s.taskRepo.GetState(ctx, req.GetTaskId(), tid)
		if err != nil {
			return nil, err
		}
		if assignee != uid || !pending {
			return nil, adminV1.ErrorForbidden("not your pending task")
		}
		err = s.flowStore.WithTx(ctx, func(ctx context.Context) error {
			if ferr := s.engine.ForwardTask(ctx, data.FlowIDOf(req.GetTaskId()), data.FlowIDOf(uid), data.FlowIDOf(int64(forwardTo))); ferr != nil {
				return ferr
			}
			return s.flowStore.AppendAuditLog(ctx, tid, uid, fwInstanceID, nodeID, workflowlog.LogActionForward, "")
		})
		if err != nil {
			return nil, s.mapFlowError(err)
		}
		s.notifier.NotifyManyAsync(ctx, []int64{int64(forwardTo)}, "您有被转办的任务", "请登录系统查看待审批事项")
		return &emptypb.Empty{}, nil

	case workflowV1.AuditAction_ADD_APPROVER:
		additional := req.GetAdditionalApprover()
		if additional == 0 || int64(additional) == uid {
			return nil, adminV1.ErrorBadRequest("invalid additional approver")
		}
		active, err := s.resolverRepo.UserIsActive(ctx, tid, int64(additional))
		if err != nil {
			return nil, err
		}
		if !active {
			return nil, adminV1.ErrorBadRequest("additional approver user is unavailable")
		}
		_, pending, instanceID, nodeID, err := s.taskRepo.GetState(ctx, req.GetTaskId(), tid)
		if err != nil {
			return nil, err
		}
		if !pending {
			return nil, adminV1.ErrorForbidden("not your pending task")
		}
		var newAssignees []int64
		err = s.flowStore.WithTx(ctx, func(ctx context.Context) error {
			created, aerr := s.engine.AddTaskApprovers(
				ctx, data.FlowIDOf(req.GetTaskId()), data.FlowIDOf(uid),
				[]string{data.FlowIDOf(int64(additional))},
			)
			if aerr != nil {
				return aerr
			}
			// 加签日志（FORWARD 动作 + 固定文案）。
			if lerr := s.flowStore.AppendAuditLog(ctx, tid, uid, instanceID, nodeID, workflowlog.LogActionForward, "加签：新增审批人"); lerr != nil {
				return lerr
			}
			for _, t := range created {
				if uid2 := data.FromFlowIDOrZero(t.Assignee); uid2 != 0 {
					newAssignees = append(newAssignees, uid2)
				}
			}
			return nil
		})
		if err != nil {
			return nil, s.mapFlowError(err)
		}
		if len(newAssignees) > 0 {
			s.notifier.NotifyManyAsync(ctx, newAssignees, "您有被加签的任务", "请登录系统查看待审批事项")
		}
		return &emptypb.Empty{}, nil

	default:
		return nil, adminV1.ErrorBadRequest("invalid audit action")
	}
}

// ===================== 撤回 =====================

// WithdrawApply 申请人撤回自己的进行中申请。引擎终结实例（WITHDRAWN）并
// 级联取消全部待办/令牌；对原待办人的通知在终结前取列表后补发。
func (s *WorkflowService) WithdrawApply(ctx context.Context, req *workflowV1.WithdrawApplyRequest) (*emptypb.Empty, error) {
	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	instanceID := req.GetInstanceId()
	if instanceID == 0 {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 仅申请人本人可撤回（引擎校验 StarterID）；仅进行中实例可撤回（引擎校验 Live）。
	pendingAssignees, err := s.taskRepo.ListPendingAssigneesByInstance(ctx, tid, instanceID)
	if err != nil {
		return nil, err
	}

	err = s.flowStore.WithTx(ctx, func(ctx context.Context) error {
		if werr := s.engine.Withdraw(ctx, data.FlowIDOf(instanceID), data.FlowIDOf(uid)); werr != nil {
			return werr
		}
		// WITHDRAW 日志（引擎的 process.ended 事件在 History 适配层不落日志）。
		return s.flowStore.AppendAuditLog(ctx, tid, uid, instanceID, "", workflowlog.LogActionWithdraw, "")
	})
	if err != nil {
		return nil, s.mapFlowError(err)
	}

	s.notifier.NotifyManyAsync(ctx, pendingAssignees, "待审批申请已被撤回", "申请人已撤回该申请，无需继续处理")
	return &emptypb.Empty{}, nil
}

// GetApplyForm 获取申请表单定义（提交页动态渲染用）。仅 ENABLED 定义可取；
// form_schema 为空串表示该流程无表单定义，客户端回退自由 JSON 输入。
func (s *WorkflowService) GetApplyForm(ctx context.Context, req *workflowV1.GetApplyFormRequest) (*workflowV1.GetApplyFormResponse, error) {
	_, _, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	if req.GetCode() == "" || req.GetVersion() == 0 {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}
	def, err := s.definitionRepo.GetByCodeVersion(ctx, req.GetCode(), req.GetVersion())
	if err != nil {
		return nil, err
	}
	if def.DefinitionStatus == nil || *def.DefinitionStatus != workflowV1.WorkflowDefinition_ENABLED {
		return nil, adminV1.ErrorBadRequest("definition not enabled")
	}
	return &workflowV1.GetApplyFormResponse{FormSchema: def.GetFormSchema()}, nil
}

// ===================== 列表 / 详情 =====================

func (s *WorkflowService) GetMyTasks(ctx context.Context, req *workflowV1.GetMyTasksRequest) (*workflowV1.GetMyTasksResponse, error) {
	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}

	var items []*workflowV1.MyTaskItem
	var total int
	var err error
	switch req.GetListType() {
	case workflowV1.ListType_PENDING:
		items, total, err = s.taskRepo.ListPendingByAssignee(ctx, tid, uid, req.GetPage(), req.GetPageSize())
	case workflowV1.ListType_DONE:
		items, total, err = s.logRepo.ListByActor(ctx, tid, uid, req.GetPage(), req.GetPageSize())
	case workflowV1.ListType_SUBMITTED:
		items, total, err = s.instanceRepo.ListByCreator(ctx, tid, uid, req.GetPage(), req.GetPageSize())
	default:
		return nil, adminV1.ErrorBadRequest("invalid list type")
	}
	if err != nil {
		return nil, err
	}
	return &workflowV1.GetMyTasksResponse{Items: items, Total: int64(total)}, nil
}

func (s *WorkflowService) GetTask(ctx context.Context, req *workflowV1.GetTaskRequest) (*workflowV1.GetTaskResponse, error) {
	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}

	// 实例视图：已办/我的申请行没有 taskId——发起人或参与过审批的用户按实例
	// 查申请进展（task 为空，历史+表单照常）。待办人视图：仅 assignee 本人
	// 且任务 PENDING（防御性重校验，保持原语义）。
	if iid := req.GetInstanceId(); iid > 0 {
		creator, _, _, err := s.instanceRepo.GetMeta(ctx, iid, tid)
		if err != nil {
			return nil, err
		}
		participant := creator == uid
		logs, lerr := s.logRepo.ListByInstance(ctx, tid, iid)
		if lerr != nil {
			return nil, lerr
		}
		if !participant {
			for _, lg := range logs {
				if lg.GetCreatedBy() == uid {
					participant = true
					break
				}
			}
		}
		if !participant {
			return nil, adminV1.ErrorForbidden("not a participant of this instance")
		}
		formData, ferr := s.instanceRepo.GetFormData(ctx, iid, tid)
		if ferr != nil {
			return nil, ferr
		}
		return &workflowV1.GetTaskResponse{
			Logs:     logs,
			FormData: trans.Ptr(formData),
		}, nil
	}

	// 防御性重校验：仅 assignee 本人且任务 PENDING 可查看详情。
	task, instanceID, err := s.taskRepo.GetDetailByAssignee(ctx, req.GetId(), tid, uid)
	if err != nil {
		return nil, err
	}

	// 审批历史。
	logs, err := s.logRepo.ListByInstance(ctx, tid, instanceID)
	if err != nil {
		return nil, err
	}

	// 申请表单数据（审批人查看申请内容）。
	formData, err := s.instanceRepo.GetFormData(ctx, instanceID, tid)
	if err != nil {
		return nil, err
	}

	return &workflowV1.GetTaskResponse{Task: task, Logs: logs, FormData: trans.Ptr(formData)}, nil
}

// ===================== 审批委托 =====================

func (s *WorkflowService) SetWorkflowDelegation(
	ctx context.Context, req *workflowV1.SetWorkflowDelegationRequest,
) (*workflowV1.WorkflowDelegation, error) {
	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	data := req.GetData()
	if data == nil {
		return nil, adminV1.ErrorBadRequest("missing delegation data")
	}
	delegator := data.GetDelegatorUserId()
	delegate := data.GetDelegateUserId()
	if delegator == 0 || delegate == 0 {
		return nil, adminV1.ErrorBadRequest("delegator and delegate user id required")
	}
	if delegator == delegate {
		return nil, adminV1.ErrorBadRequest("cannot delegate to self")
	}
	// 仅允许设置自己的委托。
	if delegator != uid {
		return nil, adminV1.ErrorForbidden("can only set delegation for yourself")
	}
	// 被委托人必须在职。
	active, err := s.resolverRepo.UserIsActive(ctx, tid, delegate)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, adminV1.ErrorBadRequest("delegate user is not active")
	}
	return s.delegationRepo.Upsert(ctx, tid, uid, delegator, delegate)
}

func (s *WorkflowService) ListWorkflowDelegation(
	ctx context.Context, req *paginationV1.PagingRequest,
) (*workflowV1.ListWorkflowDelegationResponse, error) {
	tid, _, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	return s.delegationRepo.List(ctx, tid, req)
}

func (s *WorkflowService) DeleteWorkflowDelegation(
	ctx context.Context, req *workflowV1.DeleteWorkflowDelegationRequest,
) (*emptypb.Empty, error) {
	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	if err := s.delegationRepo.DeleteByID(ctx, tid, uid, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
