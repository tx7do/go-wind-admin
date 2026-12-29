package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/tx7do/go-wind-flow/flow"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	internalMessageV1 "go-wind-admin/api/gen/go/internal_message/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/userorgunit"
	"go-wind-admin/app/admin/service/internal/data/ent/userposition"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newNopHelper 静默日志助手（测试装配统一入口）。
func newNopHelper() *bLogger.Helper { return bLogger.NewHelper(bLogger.NopLogger()) }

// newEngineSpiFixture 装配 SPI 适配测试所需件：resolver/delegation repo + 身份适配器。
func newEngineSpiFixture(t *testing.T) (*workflowIdentityProvider, *ent.Client) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	return &workflowIdentityProvider{
		resolver:   data.NewWorkflowResolverRepoForTest(entClient),
		delegation: data.NewWorkflowDelegationRepoForTest(entClient),
		log:        newNopHelper(),
	}, entClient.Client()
}

// TestWorkflowEngineSqlite_ResolveApproversRules 各审批人规则的对位解析：
// USER/STARTER 直取、LEADER/POSITION/ROLE 走 resolver、未知规则 fail-closed、
// 申请人剔除与"剔除后保留申请人"兜底。
func TestWorkflowEngineSqlite_ResolveApproversRules(t *testing.T) {
	fixture, client := newEngineSpiFixture(t)
	ctx := enttest.NewSystemContext(context.Background())
	const tid = int64(5)

	// LEADER 链路种子：301 → org（负责人 999）。
	org, err := client.OrgUnit.Create().
		SetTenantID(tid).
		SetName("spi-org").
		SetLeaderID(999).
		Save(ctx)
	require.NoError(t, err)
	_, err = client.UserOrgUnit.Create().
		SetTenantID(tid).
		SetUserID(301).
		SetOrgUnitID(org.ID).
		SetStatus(userorgunit.StatusActive).
		Save(ctx)
	require.NoError(t, err)

	// POSITION 链路种子：职位 7 持有人 701/702（702 LEAVE 状态被剔除）。
	_, err = client.UserPosition.Create().SetTenantID(tid).SetPositionID(7).SetUserID(701).SetStatus(userposition.StatusActive).Save(ctx)
	require.NoError(t, err)
	_, err = client.UserPosition.Create().SetTenantID(tid).SetPositionID(7).SetUserID(702).SetStatus(userposition.StatusLeave).Save(ctx)
	require.NoError(t, err)

	// ROLE 链路种子：角色 9 成员 801/802。
	_, err = client.UserRole.Create().SetTenantID(tid).SetRoleID(9).SetUserID(801).Save(ctx)
	require.NoError(t, err)
	_, err = client.UserRole.Create().SetTenantID(tid).SetRoleID(9).SetUserID(802).Save(ctx)
	require.NoError(t, err)

	newReq := func(rules []flow.ApproverRule, starter string) flow.ResolveRequest {
		return flow.ResolveRequest{
			TenantID:  data.FlowIDOf(tid),
			StarterID: starter,
			Rules:     rules,
		}
	}

	// USER 规则：直取。
	ids, err := fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverUser, Value: data.FlowIDOf(302)}}, data.FlowIDOf(301)))
	require.NoError(t, err)
	require.Equal(t, []string{data.FlowIDOf(302)}, ids)

	// STARTER 规则：取发起人；发起人被剔除后保留（自动通过分支）。
	ids, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverStarter}}, data.FlowIDOf(301)))
	require.NoError(t, err)
	require.Equal(t, []string{data.FlowIDOf(301)}, ids, "解析结果仅申请人时保留（监听器代其自动通过）")

	// USER 规则含申请人：剔除申请人。
	ids, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{
		{Kind: flow.ApproverUser, Value: data.FlowIDOf(302)},
		{Kind: flow.ApproverUser, Value: data.FlowIDOf(301)},
	}, data.FlowIDOf(301)))
	require.NoError(t, err)
	require.Equal(t, []string{data.FlowIDOf(302)}, ids, "申请人应从办理人中剔除")

	// 去重：重复解析结果合并。
	ids, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{
		{Kind: flow.ApproverUser, Value: data.FlowIDOf(302)},
		{Kind: flow.ApproverUser, Value: data.FlowIDOf(302)},
	}, data.FlowIDOf(301)))
	require.NoError(t, err)
	require.Len(t, ids, 1)

	// LEADER 规则：主组织负责人。
	ids, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverLeader}}, data.FlowIDOf(301)))
	require.NoError(t, err)
	require.Equal(t, []string{data.FlowIDOf(999)}, ids)

	// LEADER 规则：无组织归属 → 报错（提交时即失败，避免流程挂起）。
	_, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverLeader}}, data.FlowIDOf(777)))
	require.Error(t, err)

	// POSITION 规则：缺职位 ID → 报错；持有人剔除非在职。
	_, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverPosition, Value: ""}}, data.FlowIDOf(301)))
	require.Error(t, err, "POSITION 缺 id 应报错")

	ids, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverPosition, Value: data.FlowIDOf(7)}}, data.FlowIDOf(301)))
	require.NoError(t, err)
	require.Equal(t, []string{data.FlowIDOf(701)}, ids, "非在职持有人应被剔除")

	// ROLE 规则：成员列表；缺角色 ID → 报错；空成员 → 报错。
	_, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverRole, Value: ""}}, data.FlowIDOf(301)))
	require.Error(t, err, "ROLE 缺 id 应报错")

	ids, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverRole, Value: data.FlowIDOf(9)}}, data.FlowIDOf(301)))
	require.NoError(t, err)
	require.Len(t, ids, 2)

	_, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverRole, Value: data.FlowIDOf(99999)}}, data.FlowIDOf(301)))
	require.Error(t, err, "无成员角色应报错")

	// 未知规则 → fail-closed。
	_, err = fixture.ResolveApprovers(ctx, newReq([]flow.ApproverRule{{Kind: flow.ApproverExpr, Value: "true"}}, data.FlowIDOf(301)))
	require.Error(t, err, "EXPR 等未支持规则应拒绝")
}

// TestWorkflowEngineSqlite_ResolveDelegate 委托叠加：无委托原样透传；有委托换代理人。
func TestWorkflowEngineSqlite_ResolveDelegate(t *testing.T) {
	fixture, client := newEngineSpiFixture(t)
	ctx := enttest.NewSystemContext(context.Background())

	// 无委托 → 原样透传。
	out, err := fixture.ResolveDelegate(ctx, data.FlowIDOf(5), data.FlowIDOf(305))
	require.NoError(t, err)
	require.Equal(t, data.FlowIDOf(305), out)

	// 落委托：305 → 306。
	_, err = client.WorkflowDelegation.Create().
		SetTenantID(5).
		SetDelegatorUserID(305).
		SetDelegateUserID(306).
		Save(ctx)
	require.NoError(t, err)

	out, err = fixture.ResolveDelegate(ctx, data.FlowIDOf(5), data.FlowIDOf(305))
	require.NoError(t, err)
	require.Equal(t, data.FlowIDOf(306), out, "有委托时应解析为代理人")

	// 他人不受影响。
	out, err = fixture.ResolveDelegate(ctx, data.FlowIDOf(5), data.FlowIDOf(301))
	require.NoError(t, err)
	require.Equal(t, data.FlowIDOf(301), out)
}

// TestWorkflowEngineSqlite_ResolveGroupsForUser 无候选组体系：恒空。
func TestWorkflowEngineSqlite_ResolveGroupsForUser(t *testing.T) {
	fixture, _ := newEngineSpiFixture(t)
	groups, err := fixture.ResolveGroupsForUser(context.Background(), "5", "301")
	require.NoError(t, err)
	require.Nil(t, groups)
}

// TestWorkflowEngineSqlite_ListenerAutoApproveCascade 自审自动通过沿图级联：
// 首节点办理人=申请人 → 代其通过；下一节点办理人非申请人 → 留待办。
func TestWorkflowEngineSqlite_ListenerAutoApproveCascade(t *testing.T) {
	svc, entClient := newWorkflowServiceForTest(t, nil)
	starterCtx := newWorkflowSvcCtx(301, 5)

	// 定义：start → task(申请人 301 本人) → task(302) → end。
	// （windjson 审批人仅支持 USER/LEADER/POSITION/ROLE；自审用 USER=申请人表达。）
	selfFirst := `{
		"version": 2,
		"nodes": [
			{"id": "start", "type": "START"},
			{"id": "self", "type": "TASK", "approvers": [{"type": "USER", "id": 301}]},
			{"id": "approve", "type": "TASK", "approvers": [{"type": "USER", "id": 302}]},
			{"id": "end", "type": "END"}
		],
		"edges": [
			{"from": "start", "to": "self"},
			{"from": "self", "to": "approve"},
			{"from": "approve", "to": "end"}
		]
	}`

	created, err := svc.CreateWorkflowDefinition(starterCtx, &workflowV1.CreateWorkflowDefinitionRequest{
		Data: &workflowV1.WorkflowDefinition{Code: trans.Ptr("self-flow"), NodeConfig: trans.Ptr(selfFirst)},
	})
	require.NoError(t, err)
	_, err = svc.UpdateWorkflowDefinition(starterCtx, &workflowV1.UpdateWorkflowDefinitionRequest{
		Id:         created.GetId(),
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"definition_status"}},
		Data:       &workflowV1.WorkflowDefinition{DefinitionStatus: workflowV1.WorkflowDefinition_ENABLED.Enum()},
	})
	require.NoError(t, err)

	resp, err := svc.SubmitApply(starterCtx, &workflowV1.SubmitApplyRequest{Code: "self-flow"})
	require.NoError(t, err, "自审定义提交应成功（首节点自动通过不阻塞）")
	instanceID := resp.GetInstanceId()

	// 首节点已被监听器代通过：301 名下无待办；302 名下恰一条待办。
	selfTasks, err := svc.taskRepo.ListPendingAssigneesByInstance(starterCtx, 5, instanceID)
	require.NoError(t, err)
	require.Equal(t, []int64{302}, selfTasks, "自审节点应已自动通过，仅剩 302 的待办")

	// 自动通过留下了审批日志（SUBMIT + 自审 APPROVE）。
	logs, err := svc.logRepo.ListByInstance(starterCtx, 5, instanceID)
	require.NoError(t, err)
	require.Len(t, logs, 2)
	require.Equal(t, workflowV1.WorkflowLog_APPROVE, logs[1].GetLogAction())
	require.Equal(t, int64(301), logs[1].GetCreatedBy(), "自动通过以申请人身份落日志")

	_ = entClient
}

// TestWorkflowEngineSqlite_MapFlowError 引擎哨兵错误 → gRPC 业务错误的映射表。
func TestWorkflowEngineSqlite_MapFlowError(t *testing.T) {
	svc, _ := newWorkflowServiceForTest(t, nil)

	require.Nil(t, svc.mapFlowError(nil), "nil 错误映射仍为 nil")

	require.True(t, adminV1.IsNotFound(svc.mapFlowError(flow.ErrNotFound)), "ErrNotFound → 404")
	require.True(t, adminV1.IsConflict(svc.mapFlowError(flow.ErrInvalidState)), "ErrInvalidState → 409")
	require.True(t, adminV1.IsForbidden(svc.mapFlowError(flow.ErrForbidden)), "ErrForbidden → 403")
	require.True(t, adminV1.IsBadRequest(svc.mapFlowError(flow.ErrInvalidDefinition)), "ErrInvalidDefinition → 400")
	require.True(t, adminV1.IsBadRequest(svc.mapFlowError(flow.ErrExpression)), "ErrExpression → 400")
	require.True(t, adminV1.IsBadRequest(svc.mapFlowError(flow.ErrScript)), "ErrScript → 400")

	unknown := context.DeadlineExceeded
	require.Equal(t, unknown, svc.mapFlowError(unknown), "未知错误原样透出")
}

// TestWorkflowEngineSqlite_DecodeFormVarsAndNotifyMessage 纯函数：表单 JSON →
// 引擎变量；站内信请求构造。
func TestWorkflowEngineSqlite_DecodeFormVarsAndNotifyMessage(t *testing.T) {
	// 空表单 → 空变量。
	vars, err := decodeFormVars("")
	require.NoError(t, err)
	require.Empty(t, vars)

	// 合法 JSON。
	vars, err = decodeFormVars(`{"days":3,"urgent":true}`)
	require.NoError(t, err)
	require.Equal(t, float64(3), vars["days"])
	require.Equal(t, true, vars["urgent"])

	// 非法 JSON。
	_, err = decodeFormVars("{bad json")
	require.Error(t, err)

	// 通知请求构造。
	msg := newNotifyMessage([]int64{302, 303}, "标题", "内容")
	require.Equal(t, internalMessageV1.InternalMessage_NOTIFICATION, msg.GetType())
	require.Equal(t, []int64{302, 303}, msg.GetTargetUserIds())
	require.Equal(t, "标题", msg.GetTitle())
	require.Equal(t, "内容", msg.GetContent())
}
