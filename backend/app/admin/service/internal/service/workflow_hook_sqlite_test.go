package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
)

// TestWorkflowHookRegistry_RegisterAndFire 注册表契约：注册后按业务类型触发、
// 入参透传、同名覆盖、空类型/零业务 ID/未注册类型静默跳过。
func TestWorkflowHookRegistry_RegisterAndFire(t *testing.T) {
	registry := NewWorkflowEventRegistry()

	type fireRecord struct {
		tenantID   int64
		instanceID int64
		businessID int64
		bizType    string
		status     workflowV1.WorkflowInstance_InstanceStatus
	}
	var fires []fireRecord

	registry.Register("LEAVE_DEMO", func(_ context.Context, tenantID, instanceID, businessID int64, status workflowV1.WorkflowInstance_InstanceStatus) {
		fires = append(fires, fireRecord{tenantID, instanceID, businessID, "LEAVE_DEMO", status})
	})

	// 未注册类型 → 静默跳过。
	registry.Fire(context.Background(), 5, 1, 9001, "NO_SUCH_TYPE", workflowV1.WorkflowInstance_APPROVED)
	require.Empty(t, fires)

	// businessType 为空 → 跳过。
	registry.Fire(context.Background(), 5, 1, 9001, "", workflowV1.WorkflowInstance_APPROVED)
	require.Empty(t, fires)

	// businessID 为 0 → 跳过。
	registry.Fire(context.Background(), 5, 1, 0, "LEAVE_DEMO", workflowV1.WorkflowInstance_APPROVED)
	require.Empty(t, fires)

	// 正常触发：入参透传。
	registry.Fire(context.Background(), 5, 42, 9001, "LEAVE_DEMO", workflowV1.WorkflowInstance_APPROVED)
	require.Len(t, fires, 1)
	require.Equal(t, fireRecord{tenantID: 5, instanceID: 42, businessID: 9001, bizType: "LEAVE_DEMO", status: workflowV1.WorkflowInstance_APPROVED}, fires[0])

	// 同名类型重复注册 → 后者覆盖。
	registry.Register("LEAVE_DEMO", func(_ context.Context, _, _, _ int64, _ workflowV1.WorkflowInstance_InstanceStatus) {
		fires = append(fires, fireRecord{bizType: "REPLACED"})
	})
	registry.Fire(context.Background(), 5, 43, 9002, "LEAVE_DEMO", workflowV1.WorkflowInstance_REJECTED)
	require.Len(t, fires, 2)
	require.Equal(t, "REPLACED", fires[1].bizType, "同名重复注册后应由新钩子接管")
	require.Zero(t, fires[1].instanceID, "新钩子忽略入参（记录零值）")
}

// TestWorkflowNotifierNilGuards 通知器 nil 出口守卫：未装配站内信/订阅出口时
// 各通知入口静默跳过（fire-and-forget 语义）。
func TestWorkflowNotifierNilGuards(t *testing.T) {
	// svc/notificationSvc 均未装配。
	n := &WorkflowNotifier{log: newNopHelper()}

	// 不应 panic；异步 goroutine 内部直接返回。
	n.NotifyManyAsync(context.Background(), []int64{302}, "t", "c")
	n.NotifyApprovalFinishedAsync(context.Background(), 5, 1, workflowV1.WorkflowInstance_APPROVED)

	// 零收件人 → 跳过。
	n.NotifyManyAsync(context.Background(), nil, "t", "c")

	// nil 接收者本身也安全（方法内有 n == nil 守卫）。
	var nilNotifier *WorkflowNotifier
	nilNotifier.NotifyManyAsync(context.Background(), []int64{302}, "t", "c")
	nilNotifier.NotifyApprovalFinishedAsync(context.Background(), 5, 1, workflowV1.WorkflowInstance_APPROVED)
}
