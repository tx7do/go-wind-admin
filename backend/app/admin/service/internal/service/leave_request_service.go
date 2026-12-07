package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	demoV1 "go-wind-admin/api/gen/go/demo/service/v1"
	"github.com/tx7do/go-crud/viewer"
	"go-wind-admin/app/admin/service/internal/data"
)

// 请假 demo 的两个常量：业务单据类型 + 自举流程定义代码。
//
// businessType 进审批实例的 business 字段，终结时经 WorkflowEventRegistry
// 回到本服务；definitionCode 的定义由 ensureLeaveDefinition 在租户内自举
// （每租户第一次申请时不存在则创建），不依赖种子 SQL——任何租户开箱即用。
const (
	leaveBusinessType   = "leave"
	leaveDefinitionCode = "leave-demo"

	// tenantManagerRoleCode 租户管理员角色编码（每租户播种必有）。自举定义的
	// 审批人 = 该角色成员：demo 不要求组织架构数据（LEADER 需要），开箱可用。
	tenantManagerRoleCode = "tenant:manager"
)

// LeaveRequestService 工作流示例业务（M4）：请假申请。
//
// 它演示的是业务模块与引擎的三条缝（设计见 docs/workflow_module_design.md §5）：
//  1. **发起**：业务 service 自己调 SubmitApply，businessType/businessId 由
//     服务端填充（proto 上根本没有给客户端这两个字段的口子）；
//  2. **终结回写**：构造期 Register("leave", onInstanceTerminal)——引擎实例
//     终结同步回调，校验单据↔实例关联后回写 status；
//  3. **自举定义**：首次申请时 ensureLeaveDefinition 按租户创建一条"租户管理员
//     审批"定义，租户可在设计器里随意改造它（demo 不钉死流程形状）。
//
// 前端因此只需要看见"申请 → 状态变了"，不需要理解引擎的存在。
type LeaveRequestService struct {
	adminV1.LeaveRequestServiceHTTPServer

	log                  *bLogger.Helper
	repo                 *data.LeaveRequestRepo
	workflowService      *WorkflowService
	workflowInstanceRepo *data.WorkflowInstanceRepo
	definitionRepo       *data.WorkflowDefinitionRepo
	resolverRepo         *data.WorkflowResolverRepo
}

func NewLeaveRequestService(
	ctx *bootstrap.Context,
	repo *data.LeaveRequestRepo,
	workflowService *WorkflowService,
	workflowInstanceRepo *data.WorkflowInstanceRepo,
	definitionRepo *data.WorkflowDefinitionRepo,
	resolverRepo *data.WorkflowResolverRepo,
	eventRegistry *WorkflowEventRegistry,
) *LeaveRequestService {
	svc := &LeaveRequestService{
		log:                  ctx.NewLoggerHelper("leave-request/service/admin-service"),
		repo:                 repo,
		workflowService:      workflowService,
		workflowInstanceRepo: workflowInstanceRepo,
		definitionRepo:       definitionRepo,
		resolverRepo:         resolverRepo,
	}

	// 注册审批终结回调：审批通过/驳回/撤回 → 单据状态同步。
	// 这是 WorkflowEventRegistry 的第一个使用者（M4 demo 的存在意义）。
	if eventRegistry != nil {
		eventRegistry.Register(leaveBusinessType, svc.onInstanceTerminal)
	}

	return svc
}

// ApplyLeave 提交请假申请：创建单据 → 发起审批 → 回填实例 ID。
//
// 失败语义与 trade 参照一致：SubmitApply 失败时单据行**保留**并标 REJECTED——
// 一次申请意图（含失败）都是可查的事实，删行会让"我明明提交过"变成罗生门；
// 报错原文原样上抛（配额超限/定义未启用这类是配置事实，不是系统故障）。
func (s *LeaveRequestService) ApplyLeave(ctx context.Context, req *demoV1.ApplyLeaveRequest) (*demoV1.ApplyLeaveResponse, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	tid, uid, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	// 请假是租户业务：平台全域视图（tid=0）没有自己的单据，先选租户。
	if tid <= 0 {
		return nil, adminV1.ErrorForbidden("leave requires a tenant context: select a tenant (X-Tenant-Id) first")
	}

	start, end := req.GetStartDate().AsTime(), req.GetEndDate().AsTime()
	if start.IsZero() || end.IsZero() {
		return nil, adminV1.ErrorBadRequest("start_date and end_date are required")
	}
	// 归一到日期（去时分秒），含首尾按日历日计数。
	startDay := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
	endDay := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location())
	if endDay.Before(startDay) {
		return nil, adminV1.ErrorBadRequest("end date before start date")
	}
	days := endDay.Sub(startDay).Hours()/24 + 1
	if days <= 0 || days > 366 {
		return nil, adminV1.ErrorBadRequest("invalid date range")
	}

	rowID, err := s.repo.Create(ctx, tid, uid, req, startDay, endDay, days)
	if err != nil {
		return nil, err
	}

	// 审批表单即单据快照：审批人在待办详情里看到的就是这些字段。
	form, _ := json.Marshal(map[string]any{
		"business":   "请假申请",
		"leaveType":  req.GetLeaveType().String(),
		"startDate":  startDay.Format("2006-01-02"),
		"endDate":    endDay.Format("2006-01-02"),
		"days":       days,
		"reason":     req.GetReason(),
		"requestId":  rowID,
	})

	if err := s.ensureLeaveDefinition(ctx, tid, uid); err != nil {
		s.log.Errorf(ctx, "ensure leave definition failed for tenant [%d]: %s", tid, err.Error())
	}

	resp, err := s.workflowService.SubmitApply(ctx, &workflowV1.SubmitApplyRequest{
		Code:         leaveDefinitionCode,
		Version:      1,
		FormData:     string(form),
		BusinessType: trans.Ptr(leaveBusinessType),
		BusinessId:   trans.Ptr(rowID),
	})
	if err != nil {
		// 单据留痕：标 REJECTED（引擎没接住这次发起）。
		if _, uErr := s.repo.UpdateStatusByID(ctx, tid, rowID, demoV1.LeaveStatus_REJECTED); uErr != nil {
			s.log.Errorf(ctx, "mark leave request [%d] rejected after submit failure failed: %s", rowID, uErr.Error())
		}
		return nil, err
	}

	if err := s.repo.SetInstanceID(ctx, tid, rowID, resp.GetInstanceId()); err != nil {
		return nil, err
	}

	// 终态对账：自审自动通过这类"发起即终结"的路径里，引擎终结事件在
	// SubmitApply 内部就跑完了（早于上面的 SetInstanceID），终结回调按
	// instance_id 查不到单据而跳过——这里是对账的唯一写回窗口。
	// 常规人工审批路径实例仍 PENDING，这一步什么都不做，回写交给回调。
	s.reconcileTerminal(ctx, tid, rowID, resp.GetInstanceId())

	s.log.Infof(ctx, "leave request [%d] applied by user [%d], workflow instance [%d]", rowID, uid, resp.GetInstanceId())
	return &demoV1.ApplyLeaveResponse{Id: rowID, InstanceId: resp.GetInstanceId()}, nil
}

// reconcileTerminal 发起后对账：实例已终结就把终态写回单据（幂等，只在
// PENDING 单据上生效——与终结回调写同一条 UPDATE 语义，双路各自抢到都安全）。
func (s *LeaveRequestService) reconcileTerminal(ctx context.Context, tenantID, rowID, instanceID int64) {
	instStatus, err := s.workflowInstanceRepo.GetStatus(ctx, instanceID, tenantID)
	if err != nil {
		s.log.Errorf(ctx, "leave reconcile: query instance [%d] status failed: %s", instanceID, err.Error())
		return
	}
	newStatus, ok := leaveStatusOf(instStatus)
	if !ok {
		return // 实例仍在审批中：回写交给终结回调
	}
	updated, err := s.repo.UpdateStatusByID(ctx, tenantID, rowID, newStatus)
	if err != nil {
		s.log.Errorf(ctx, "leave reconcile: write back request [%d] status [%s] failed: %s", rowID, newStatus.String(), err.Error())
		return
	}
	if updated {
		s.log.Infof(ctx, "leave reconcile: request [%d] → %s (instance [%d] settled during submit)", rowID, newStatus.String(), instanceID)
	}
}

// WithdrawLeave 撤回申请。终态（WITHDRAWN）不在这里写：引擎撤回会走实例终结
// 事件 → onInstanceTerminal 回调统一回写，两条写路径只留一条。
func (s *LeaveRequestService) WithdrawLeave(ctx context.Context, req *demoV1.WithdrawLeaveRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	tid, _, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	if tid <= 0 {
		return nil, adminV1.ErrorForbidden("leave requires a tenant context: select a tenant (X-Tenant-Id) first")
	}

	row, err := s.repo.Get(ctx, tid, req.GetId())
	if err != nil {
		return nil, err
	}
	if row.GetStatus() != demoV1.LeaveStatus_PENDING {
		return nil, adminV1.ErrorBadRequest("only pending leave request can be withdrawn")
	}
	if row.InstanceId == nil || row.GetInstanceId() == 0 {
		return nil, adminV1.ErrorBadRequest("leave request has no workflow instance to withdraw")
	}

	// 撤回权在引擎侧校验（只有发起人本人能撤），这里透传。
	_, err = s.workflowService.WithdrawApply(ctx, &workflowV1.WithdrawApplyRequest{
		InstanceId: row.GetInstanceId(),
	})
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
func (s *LeaveRequestService) ListLeaveRequests(ctx context.Context, req *paginationV1.PagingRequest) (*demoV1.ListLeaveRequestsResponse, error) {
	tid, _, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	if tid <= 0 {
		return nil, adminV1.ErrorForbidden("leave requires a tenant context: select a tenant (X-Tenant-Id) first")
	}

	// demo 只支持状态过滤：query JSON 的其它键一律忽略（lesson：通用筛选
	// 的 JSON 协议属于 entCrud 机械，demo 不引入它）。
	var status *demoV1.LeaveStatus
	if q := req.GetQuery(); q != "" {
		var parsed struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal([]byte(q), &parsed); err == nil && parsed.Status != "" {
			if v, valid := demoV1.LeaveStatus_value[parsed.Status]; valid {
				status = demoV1.LeaveStatus(v).Enum()
			}
		}
	}

	items, total, err := s.repo.List(ctx, tid, status, req)
	if err != nil {
		return nil, err
	}

	// 申请人姓名回填：resolver 批量解析（失败仅缺姓名，不影响列表）。
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		if it.GetCreatedBy() != 0 {
			ids = append(ids, it.GetCreatedBy())
		}
	}
	if names, nErr := s.resolverRepo.ResolveUsernames(ctx, tid, ids); nErr == nil {
		for _, it := range items {
			if name, ok := names[it.GetCreatedBy()]; ok {
				it.ApplicantName = trans.Ptr(name)
			}
		}
	}

	return &demoV1.ListLeaveRequestsResponse{Items: items, Total: total}, nil
}

func (s *LeaveRequestService) GetLeaveRequest(ctx context.Context, req *demoV1.GetLeaveRequestRequest) (*demoV1.LeaveRequest, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	tid, _, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	if tid <= 0 {
		return nil, adminV1.ErrorForbidden("leave requires a tenant context: select a tenant (X-Tenant-Id) first")
	}

	row, err := s.repo.Get(ctx, tid, req.GetId())
	if err != nil {
		return nil, err
	}
	if names, nErr := s.resolverRepo.ResolveUsernames(ctx, tid, []int64{row.GetCreatedBy()}); nErr == nil {
		if name, ok := names[row.GetCreatedBy()]; ok {
			row.ApplicantName = trans.Ptr(name)
		}
	}
	return row, nil
}

func (s *LeaveRequestService) DeleteLeaveRequest(ctx context.Context, req *demoV1.DeleteLeaveRequestRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, adminV1.ErrorBadRequest("id is required")
	}

	tid, _, ok := callerFromContext(ctx)
	if !ok {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}
	if tid <= 0 {
		return nil, adminV1.ErrorForbidden("leave requires a tenant context: select a tenant (X-Tenant-Id) first")
	}

	row, err := s.repo.Get(ctx, tid, req.GetId())
	if err != nil {
		return nil, err
	}
	// APPROVED 单据是已达成的事实（可能已被扣假/同步到下游），不可删；
	// PENDING/REJECTED/WITHDRAWN 都是可清理的痕迹。
	if row.GetStatus() == demoV1.LeaveStatus_APPROVED {
		return nil, adminV1.ErrorBadRequest("approved leave request cannot be deleted")
	}

	if _, err := s.repo.Delete(ctx, tid, req.GetId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// onInstanceTerminal 审批终结回调（WorkflowEventRegistry，引擎同步调用）。
//
// 三道校验后回写，任何一道不过只记日志、不上抛——回调失败不影响状态机结果
// （workflow_hook.go 的约定），单据侧的痕迹（PENDING 卡住）就是排障入口：
//  1. 单据存在且属于当事租户（GetByInstance 显式租户谓词，引擎线程无 viewer）；
//  2. 单据的 instance_id 与回调的 instanceID 一致（防伪造 business 字段）；
//  3. 单据仍处 PENDING（幂等：引擎重放/并发终结不会覆盖已有结论）。
func (s *LeaveRequestService) onInstanceTerminal(ctx context.Context, tenantID, instanceID, businessID int64, status workflowV1.WorkflowInstance_InstanceStatus) {
	// 引擎事件线程的 ctx 无 viewer：本仓带租户列的表读侧走 TenantPrivacy，
	// 没有 viewer 会 fail-closed。回调是可信系统路径，包 SystemContext。
	sysCtx := viewer.WithSystemContext(ctx)

	row, err := s.repo.GetByInstance(sysCtx, tenantID, instanceID)
	if err != nil {
		s.log.Errorf(sysCtx, "leave terminal hook: query request by instance [%d] failed: %s", instanceID, err.Error())
		return
	}
	if row == nil {
		// 常见于"发起即终结"（自审自动通过）：引擎终结事件先于 SetInstanceID，
		// 单据此刻还没绑上 instance_id——发起方对账（reconcileTerminal）是
		// 那条路径的写回窗口，这里不报错。
		s.log.Infof(sysCtx, "leave terminal hook: no request bound to instance [%d] yet (tenant %d), reconcile path will write back", instanceID, tenantID)
		return
	}
	if row.GetId() != businessID {
		s.log.Errorf(sysCtx, "leave terminal hook: business mismatch, instance [%d] bound to request [%d] but callback claims [%d], skip (forged or stale)",
			instanceID, row.GetId(), businessID)
		return
	}

	newStatus, ok := leaveStatusOf(status)
	if !ok {
		s.log.Warnf(sysCtx, "leave terminal hook: instance [%d] terminal status [%s] has no leave status mapping, skip",
			instanceID, status.String())
		return
	}

	n, err := s.repo.UpdateStatusByInstance(sysCtx, tenantID, instanceID, newStatus)
	if err != nil {
		s.log.Errorf(sysCtx, "leave terminal hook: write back request [%d] status [%s] failed: %s", row.GetId(), newStatus.String(), err.Error())
		return
	}
	if n == 0 {
		s.log.Infof(sysCtx, "leave terminal hook: request [%d] already settled (not PENDING), skip", row.GetId())
		return
	}
	s.log.Infof(sysCtx, "leave terminal hook: request [%d] → %s (instance [%d])", row.GetId(), newStatus.String(), instanceID)
}

// leaveStatusOf 实例终态 → 单据状态。SUSPENDED 等非终态不会到这里
// （监听器只对 APPROVED/REJECTED/ABORTED/WITHDRAWN 触发终结回调）。
func leaveStatusOf(status workflowV1.WorkflowInstance_InstanceStatus) (demoV1.LeaveStatus, bool) {
	switch status {
	case workflowV1.WorkflowInstance_APPROVED:
		return demoV1.LeaveStatus_APPROVED, true
	case workflowV1.WorkflowInstance_REJECTED:
		return demoV1.LeaveStatus_REJECTED, true
	case workflowV1.WorkflowInstance_WITHDRAWN:
		return demoV1.LeaveStatus_WITHDRAWN, true
	}
	return demoV1.LeaveStatus_PENDING, false
}

// ensureLeaveDefinition 自举"请假审批"流程定义（每租户一次）。
//
// 为什么不走 CreateWorkflowDefinition 服务入口：它强制落 DRAFT（发布门禁），
// 而 demo 要的是"第一次申请就能跑通"——这里直接走 repo 建一条 ENABLED 定义
// （repo 不过状态门禁，管理面的发布流程属于人工配置语义，自举是系统语义）。
// 并发首提撞唯一键时告警忽略：SubmitApply 的 GetByCodeVersion 会给出准确结论。
//
// 审批人默认 = 租户管理员角色（tenant:manager）：demo 不要求组织架构数据
// （LEADER 需要）；角色按编码换算成 ID 焊进 node_config（admin 的 ROLE 规则
// 按角色 ID 解析，见 workflow_engine.go ApproverRole 分支）。角色缺失时回落
// LEADER（有组织架构的租户仍可用）。两种都解析不出 = 提交时报"无审批人"，
// fail-visible，管理员在设计器里改节点即可。
func (s *LeaveRequestService) ensureLeaveDefinition(ctx context.Context, tid, uid int64) error {
	if _, err := s.definitionRepo.GetByCodeVersion(ctx, leaveDefinitionCode, 1); err == nil {
		return nil // 已有（任意状态）——不覆盖，管理员改过的形状是决定不是缺失
	}

	rule := map[string]any{"kind": "LEADER"}
	if roleID, rErr := s.resolverRepo.ResolveRoleIDByCode(ctx, tid, tenantManagerRoleCode); rErr == nil && roleID > 0 {
		rule = map[string]any{"kind": "ROLE", "value": fmt.Sprintf("%d", roleID)}
	}

	nodeConfig := map[string]any{
		"version": 1,
		"key":     leaveDefinitionCode,
		"name":    "请假申请",
		"nodes": []any{
			map[string]any{"id": "start", "type": "startEvent", "name": "提交", "ui": map[string]any{"x": 100, "y": 200}},
			map[string]any{
				"id": "approve", "type": "userTask", "name": "审批",
				"approver": map[string]any{"rules": []any{rule}, "strategy": "ANY"},
				"ui":       map[string]any{"x": 300, "y": 200},
			},
			map[string]any{"id": "end", "type": "endEvent", "ui": map[string]any{"x": 600, "y": 200}},
		},
		"edges": []any{
			map[string]any{"id": "f1", "source": "start", "target": "approve"},
			map[string]any{"id": "f2", "source": "approve", "target": "end"},
		},
	}
	nodeJSON, _ := json.Marshal(nodeConfig)

	// form_schema 描述申请表单字段：审批中心 GetApplyForm 可用它渲染通用申请
	// 表单（demo 页有自己的结构化表单，这里只是把形状登记出来供参照）。
	formSchema := `[
  {"key":"leaveType","label":"请假类型","type":"select","options":["PERSONAL","ANNUAL","SICK","COMPENSATORY"],"required":true},
  {"key":"startDate","label":"开始日期","type":"date","required":true},
  {"key":"endDate","label":"结束日期","type":"date","required":true},
  {"key":"reason","label":"请假事由","type":"textarea","required":true}
]`

	_, err := s.definitionRepo.Create(ctx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{
			Code:             trans.Ptr(leaveDefinitionCode),
			Version:          trans.Ptr(int32(1)),
			NodeConfig:       trans.Ptr(string(nodeJSON)),
			FormSchema:       trans.Ptr(formSchema),
			DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum(),
			TenantId:         trans.Ptr(tid),
			CreatedBy:        trans.Ptr(uid),
			Remark:           trans.Ptr("LEAVE demo 自举定义：首次请假申请时自动创建（租户管理员审批，可在设计器改造）"),
		},
	})
	if err != nil {
		return err
	}
	s.log.Infof(ctx, "bootstrapped leave-demo definition v1 for tenant [%d]", tid)
	return nil
}
