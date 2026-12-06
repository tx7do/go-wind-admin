package data

import (
	"context"
	"time"

	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowinstance"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowlog"
)

type WorkflowLogRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper

	mapper             *mapper.CopierMapper[workflowV1.WorkflowLog, ent.WorkflowLog]
	logActionConverter *mapper.EnumTypeConverter[workflowV1.WorkflowLog_LogAction, workflowlog.LogAction]
}

func NewWorkflowLogRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
) *WorkflowLogRepo {
	repo := &WorkflowLogRepo{
		log:                ctx.NewLoggerHelper("workflow-log/repo/core-service"),
		entClient:          entClient,
		mapper:             mapper.NewCopierMapper[workflowV1.WorkflowLog, ent.WorkflowLog](),
		logActionConverter: mapper.NewEnumTypeConverter[workflowV1.WorkflowLog_LogAction, workflowlog.LogAction](workflowV1.WorkflowLog_LogAction_name, workflowV1.WorkflowLog_LogAction_value),
	}

	repo.init()

	return repo
}

func (r *WorkflowLogRepo) init() {
	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
	r.mapper.AppendConverters(r.logActionConverter.NewConverterPair())
}

func (r *WorkflowLogRepo) Create(
	ctx context.Context,
	tenantID int64,
	creatorUserID int64,
	instanceID int64,
	nodeID string,
	action *workflowV1.WorkflowLog_LogAction,
	comment string,
) (int64, error) {
	builder := r.entClient.Client().WorkflowLog.Create().
		SetInstanceID(instanceID).
		SetNodeID(nodeID).
		SetNillableLogAction(r.logActionConverter.ToEntity(action)).
		SetNillableComment(&comment).
		SetTenantID(tenantID).
		SetCreatedBy(creatorUserID).
		SetCreatedAt(time.Now())

	entity, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "insert workflow log failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("insert workflow log failed")
	}
	return entity.ID, nil
}

// CreateWithTx 事务内写日志。builder 源自 tx。
func (r *WorkflowLogRepo) CreateWithTx(
	ctx context.Context, tx *ent.Tx,
	tenantID int64, creatorUserID int64, instanceID int64, nodeID string,
	action *workflowV1.WorkflowLog_LogAction, comment string,
) (int64, error) {
	builder := tx.WorkflowLog.Create().
		SetInstanceID(instanceID).
		SetNodeID(nodeID).
		SetNillableLogAction(r.logActionConverter.ToEntity(action)).
		SetNillableComment(&comment).
		SetTenantID(tenantID).
		SetCreatedBy(creatorUserID).
		SetCreatedAt(time.Now())

	entity, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "insert workflow log failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("insert workflow log failed")
	}
	return entity.ID, nil
}

// ListByActor “已办”列表。按操作者+租户查询日志，WithInstance 取实例 ID。
// pageSize>0 时分页并返回真实总数。
func (r *WorkflowLogRepo) ListByActor(ctx context.Context, tenantID int64, actorUserID int64, page, pageSize int32) ([]*workflowV1.MyTaskItem, int, error) {
	query := r.entClient.Client().WorkflowLog.Query().
		Where(
			workflowlog.CreatedByEQ(actorUserID),
			workflowlog.TenantIDEQ(tenantID),
		)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count logs by actor failed: %s", err.Error())
		return nil, 0, adminV1.ErrorInternalServerError("count logs failed")
	}
	if pageSize > 0 {
		if page < 1 {
			page = 1
		}
		query = query.Offset((int(page) - 1) * int(pageSize)).Limit(int(pageSize))
	}
	entities, err := query.Order(ent.Desc(workflowlog.FieldID)).WithInstance().All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "list logs by actor failed: %s", err.Error())
		return nil, 0, adminV1.ErrorInternalServerError("list logs failed")
	}

	items := make([]*workflowV1.MyTaskItem, 0, len(entities))
	for _, e := range entities {
		inst := e.Edges.Instance
		if inst == nil {
			continue
		}
		item := &workflowV1.MyTaskItem{}
		item.InstanceId = trans.Ptr(inst.ID)
		if e.CreatedAt != nil {
			item.CreatedAt = timeutil.TimeToTimestamppb(e.CreatedAt)
		}
		label := logActionLabel(e.LogAction)
		if label != "" {
			item.StatusLabel = trans.Ptr(label)
		}
		// 枚举形式供新客户端本地化渲染（status_label 保留兼容旧客户端）
		item.AuditAction = r.logActionConverter.ToDTO(e.LogAction)
		items = append(items, item)
	}
	return items, total, nil
}

// ListByInstance 审批历史。经 instance→logs 边遍历（WithLogs）取该实例的全部日志。
func (r *WorkflowLogRepo) ListByInstance(ctx context.Context, tenantID int64, instanceID int64) ([]*workflowV1.WorkflowLog, error) {
	instance, err := r.entClient.Client().WorkflowInstance.Query().
		Where(
			workflowinstance.IDEQ(instanceID),
			workflowinstance.TenantIDEQ(tenantID),
		).
		WithLogs().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, adminV1.ErrorNotFound("workflow instance not found")
		}
		r.log.Errorf(ctx, "query instance for logs failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query instance failed")
	}

	logs := instance.Edges.Logs
	if logs == nil {
		return []*workflowV1.WorkflowLog{}, nil
	}
	items := make([]*workflowV1.WorkflowLog, 0, len(logs))
	for _, lg := range logs {
		items = append(items, r.mapper.ToDTO(lg))
	}
	return items, nil
}

func logActionLabel(a *workflowlog.LogAction) string {
	if a == nil {
		return ""
	}
	switch *a {
	case workflowlog.LogActionSubmit:
		return "已提交"
	case workflowlog.LogActionApprove:
		return "已审批通过"
	case workflowlog.LogActionReject:
		return "已审批驳回"
	case workflowlog.LogActionForward:
		return "已转办"
	case workflowlog.LogActionWithdraw:
		return "已撤回"
	}
	return ""
}
