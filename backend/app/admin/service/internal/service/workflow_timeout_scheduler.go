package service

import (
	"context"
	"time"

	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-wind-flow/flow"

	authenticationV1 "go-wind-admin/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-admin/api/gen/go/internal_message/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/pkg/middleware/auth"
	"go-wind-admin/pkg/task"
)

// WorkflowTimeoutScheduler 工作流待办超时催办与自动升级。
//
// 扫描全部 PENDING 待办任务，按创建时间判定超时等级：
//   - 催办阈值（默认 24h）：向审批人发送催办站内信
//   - 升级阈值（默认 72h）：将待办转办给审批人的组织负责人（上级），并通知双方
//
// 催办/升级各执行一次：任务的 reminded_at / escalated_at 非空即跳过，
// 避免重复催办、以及升级转办后按新审批人沿组织树连环上转。
// 调度由任务系统周期任务保证多实例下每小时只执行一次（注册见 wiring，
// 任务类型 WORKFLOW_TIMEOUT_SCAN；asynq periodic 每小时整点）。
//
// 同一时点顺带驱动 go-wind-flow 引擎的两条宿主 cron 链路（windjson 定义格式
// 不产定时器节点，常态为空扫描，为 BPMN 导入等未来定义形态保留）：
//   - ResumeDueTimers：到期的定时器/边界令牌续跑；
//   - CheckDueTasks：到期任务广播与 auto_approve/auto_reject 动作。
type WorkflowTimeoutScheduler struct {
	log                 *bLogger.Helper
	taskRepo            *data.WorkflowTaskRepo
	instanceRepo        *data.WorkflowInstanceRepo
	resolverRepo        *data.WorkflowResolverRepo
	logRepo             *data.WorkflowLogRepo
	notificationService *InternalMessageService
	flowStore           *data.FlowStore
	engine              *flow.Engine
}

func NewWorkflowTimeoutScheduler(
	ctx *bootstrap.Context,
	taskRepo *data.WorkflowTaskRepo,
	instanceRepo *data.WorkflowInstanceRepo,
	resolverRepo *data.WorkflowResolverRepo,
	logRepo *data.WorkflowLogRepo,
	notificationService *InternalMessageService,
	flowStore *data.FlowStore,
	engine *flow.Engine,
) *WorkflowTimeoutScheduler {
	return &WorkflowTimeoutScheduler{
		log:                 ctx.NewLoggerHelper("workflow-timeout/scheduler/core-service"),
		taskRepo:            taskRepo,
		instanceRepo:        instanceRepo,
		resolverRepo:        resolverRepo,
		logRepo:             logRepo,
		notificationService: notificationService,
		flowStore:           flowStore,
		engine:              engine,
	}
}

const (
	reminderThreshold   = 24 * time.Hour
	escalationThreshold = 72 * time.Hour
)

// AsyncTimeoutScan 任务系统入口：执行一次超时扫描（wiring 里注册为
// workflow_timeout_scan 周期任务，每小时整点）。
func (s *WorkflowTimeoutScheduler) AsyncTimeoutScan(taskType string, _ *task.WorkflowTimeoutScanTaskData) error {
	s.log.Infof(context.Background(), "workflow timeout scan triggered [%s]", taskType)
	s.scanTimeouts(time.Now())
	return nil
}

func (s *WorkflowTimeoutScheduler) scanTimeouts(now time.Time) {
	defer func() {
		if r := recover(); r != nil {
			s.log.Errorf(context.Background(), "workflow timeout scan panic: %v", r)
		}
	}()

	// SystemContext：跨租户全量扫描（六表挂 TenantID mixin，其 TenantPrivacy
	// 策略强制 viewer——裸 background 会被拒）。与 AsyncDeliverySweep 等系统级
	// 任务的既有口径一致。
	ctx := viewer.WithSystemContext(context.Background())
	// 机器身份：sendNotify 经 InternalMessageService.sendMessage 落站内信，
	// 其从 auth ctx 推导发送者——系统扫描无请求 claims，缺身份会让催办/升级
	// 通知每次都在 auth.FromContext 处发送失败（且 reminded_at/escalated_at
	// 已落列，永不重试）。注入机器身份对齐 ai_agent_task.go 的 scheduled
	// agent 口径。
	ctx = auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:   0,
		Username: trans.Ptr("system:workflow-timeout"),
		Roles:    []string{"machine"},
	})
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	tasks, err := s.taskRepo.ListAllPendingWithAge(ctx)
	if err != nil {
		s.log.Errorf(ctx, "scan list pending failed: %s", err.Error())
		return
	}

	for _, task := range tasks {
		age := now.Sub(task.CreatedAt)

		if age >= escalationThreshold {
			// 已升级过的不再处理：升级通知已覆盖双方，也不重复催办。
			if task.EscalatedAt == nil {
				s.escalateTask(ctx, task)
			}
		} else if age >= reminderThreshold && task.RemindedAt == nil {
			s.remindTask(ctx, task)
		}
	}

	s.driveEngineTimers(ctx, now)
}

// driveEngineTimers 驱动 go-wind-flow 引擎的定时器链路（令牌续跑 + 任务到期广播）。
// 扫描失败仅记日志，不影响催办/升级结果。
func (s *WorkflowTimeoutScheduler) driveEngineTimers(ctx context.Context, now time.Time) {
	err := s.flowStore.WithTx(ctx, func(ctx context.Context) error {
		if _, err := s.engine.ResumeDueTimers(ctx, now); err != nil {
			return err
		}
		if _, err := s.engine.CheckDueTasks(ctx, now); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		s.log.Errorf(ctx, "drive engine timers failed: %s", err.Error())
	}
}

func (s *WorkflowTimeoutScheduler) remindTask(ctx context.Context, task data.PendingTaskInfo) {
	// 催办：向审批人发送站内信提醒。
	s.sendNotify(ctx, []int64{task.Assignee}, "您有待审批任务超时未处理", "请尽快登录系统处理待审批事项，超时未处理将自动升级至您的上级。")
	if err := s.taskRepo.MarkReminded(ctx, task.TaskID, task.TenantID); err != nil {
		s.log.Errorf(ctx, "mark reminded for task %d failed: %s", task.TaskID, err.Error())
	}
}

func (s *WorkflowTimeoutScheduler) escalateTask(ctx context.Context, task data.PendingTaskInfo) {
	// 升级：将待办转办给审批人的组织负责人。
	leaderID, err := s.resolverRepo.ResolveOrgLeader(ctx, task.TenantID, task.Assignee)
	if err != nil {
		s.log.Errorf(ctx, "escalation resolve leader for assignee %d failed: %s", task.Assignee, err.Error())
		// 无上级可升级：发催办但不转办。记 reminded_at 防止每小时重发。
		s.sendNotify(ctx, []int64{task.Assignee}, "您有待审批任务严重超时", "该任务已超时较久但仍未处理，且系统无法找到您的上级进行升级，请立即处理。")
		s.markReminded(ctx, task)
		return
	}
	if leaderID == task.Assignee {
		// 审批人即自己的上级：无法升级，仅催办。记 reminded_at 防止每小时重发。
		s.sendNotify(ctx, []int64{task.Assignee}, "您有待审批任务严重超时", "该任务已超时较久，请立即处理。")
		s.markReminded(ctx, task)
		return
	}

	// 转办任务给上级。
	if err := s.taskRepo.UpdateAssignee(ctx, task.TaskID, task.TenantID, leaderID); err != nil {
		s.log.Errorf(ctx, "escalation reassign task %d to leader %d failed: %s", task.TaskID, leaderID, err.Error())
		return
	}

	// 转办成功后记 escalated_at：后续扫描对该待办不再升级、不再催办。
	if err := s.taskRepo.MarkEscalated(ctx, task.TaskID, task.TenantID); err != nil {
		s.log.Errorf(ctx, "mark escalated for task %d failed: %s", task.TaskID, err.Error())
	}

	// 写转办日志。
	if _, err := s.logRepo.Create(ctx, task.TenantID, 0, task.InstanceID, task.NodeID, workflowV1.WorkflowLog_FORWARD.Enum(), "超时自动升级转办"); err != nil {
		s.log.Errorf(ctx, "escalation log forward failed: %s", err.Error())
	}

	// 通知上级有新待办，通知原审批人任务已升级。
	s.sendNotify(ctx, []int64{leaderID}, "您有被转办的任务（超时升级）", "因原审批人超时未处理，该任务已自动转办给您，请登录系统处理。")
	s.sendNotify(ctx, []int64{task.Assignee}, "您的待审批任务已自动升级", "因您超时未处理，该任务已自动转办给您的上级。")
}

func (s *WorkflowTimeoutScheduler) markReminded(ctx context.Context, task data.PendingTaskInfo) {
	if err := s.taskRepo.MarkReminded(ctx, task.TaskID, task.TenantID); err != nil {
		s.log.Errorf(ctx, "mark reminded for task %d failed: %s", task.TaskID, err.Error())
	}
}

func (s *WorkflowTimeoutScheduler) sendNotify(ctx context.Context, recipients []int64, title, content string) {
	if len(recipients) == 0 {
		return
	}
	notifyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, err := s.notificationService.sendMessage(notifyCtx, &internalMessageV1.SendMessageRequest{
		Type:          internalMessageV1.InternalMessage_NOTIFICATION,
		TargetUserIds: recipients,
		Title:         trans.Ptr(title),
		Content:       content,
	})
	if err != nil {
		s.log.Errorf(notifyCtx, "timeout notify send failed: %s", err.Error())
	}
}
