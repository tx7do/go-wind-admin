package data

import (
	"context"
	"time"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	demoV1 "go-wind-admin/api/gen/go/demo/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/leaverequest"
)

// LeaveRequestRepo 工作流示例业务单据仓储（M4 demo）。
//
// 刻意不走 entCrud.Repository 那套通用机械（query JSON 解析/update_mask）：
// 这个模块的意义是让人一屏读完"业务单据 ↔ 工作流引擎"的接线，每个方法都
// 显式带租户谓词——审批终结回调跑在引擎事件线程上没有 viewer，租户隔离
// 不能依赖隐式注入（TenantPrivacy 只在有 viewer 的请求路径生效）。
type LeaveRequestRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper

	statusConverter    *mapper.EnumTypeConverter[demoV1.LeaveStatus, leaverequest.Status]
	leaveTypeConverter *mapper.EnumTypeConverter[demoV1.LeaveType, leaverequest.LeaveType]
}

func NewLeaveRequestRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *LeaveRequestRepo {
	return &LeaveRequestRepo{
		log:       ctx.NewLoggerHelper("leave-request/repo/admin-service"),
		entClient: entClient,
		statusConverter: mapper.NewEnumTypeConverter[demoV1.LeaveStatus, leaverequest.Status](
			demoV1.LeaveStatus_name, demoV1.LeaveStatus_value,
		),
		leaveTypeConverter: mapper.NewEnumTypeConverter[demoV1.LeaveType, leaverequest.LeaveType](
			demoV1.LeaveType_name, demoV1.LeaveType_value,
		),
	}
}

// Create 落一条 PENDING 申请单。tenantID/createdBy 由 service 显式传入
// （ApplyLeave 在请求 ctx 上，Privacy 也会兜一道；显式传是为了读代码时
// 不必去查 mixin 行为）。start/end 已由 service 归一为日期零点。
func (r *LeaveRequestRepo) Create(ctx context.Context, tenantID, createdBy int64, in *demoV1.ApplyLeaveRequest, start, end time.Time, days float64) (int64, error) {
	if in == nil {
		return 0, adminV1.ErrorBadRequest("invalid parameter")
	}

	leaveType := in.GetLeaveType()
	builder := r.entClient.Client().LeaveRequest.Create().
		SetTenantID(tenantID).
		SetNillableLeaveType(r.leaveTypeConverter.ToEntity(&leaveType)).
		SetStartDate(start).
		SetEndDate(end).
		SetDays(days).
		SetReason(in.GetReason()).
		SetNillableStatus(r.statusConverter.ToEntity(demoV1.LeaveStatus_PENDING.Enum())).
		SetCreatedBy(createdBy).
		SetCreatedAt(time.Now())

	entity, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "insert leave request failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("insert leave request failed")
	}
	return entity.ID, nil
}

// SetInstanceID 申请成功后回填审批实例 ID（带租户谓词，幂等）。
func (r *LeaveRequestRepo) SetInstanceID(ctx context.Context, tenantID, id, instanceID int64) error {
	err := r.entClient.Client().LeaveRequest.Update().
		Where(leaverequest.TenantIDEQ(tenantID), leaverequest.IDEQ(id)).
		SetInstanceID(instanceID).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
	if err != nil {
		r.log.Errorf(ctx, "set leave request [%d] instance [%d] failed: %s", id, instanceID, err.Error())
		return adminV1.ErrorInternalServerError("update leave request failed")
	}
	return nil
}

// UpdateStatusByInstance 审批终结回调的回写口：按 (tenantID, instanceID) 定位，
// 且只更新仍处 PENDING 的行——天然幂等（引擎重放/并发终结不会覆盖已有结论）。
// 返回受影响行数；0 行 = 单据已被处理过或关联不匹配（防伪造的兜底闸）。
func (r *LeaveRequestRepo) UpdateStatusByInstance(ctx context.Context, tenantID, instanceID int64, status demoV1.LeaveStatus) (int, error) {
	n, err := r.entClient.Client().LeaveRequest.Update().
		Where(
			leaverequest.TenantIDEQ(tenantID),
			leaverequest.InstanceIDEQ(instanceID),
			leaverequest.StatusEQ(leaverequest.StatusPending),
		).
		SetNillableStatus(r.statusConverter.ToEntity(status.Enum())).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "write back leave request status by instance [%d] failed: %s", instanceID, err.Error())
		return 0, adminV1.ErrorInternalServerError("update leave request status failed")
	}
	return n, nil
}

// UpdateStatusByID 按 ID 改状态（SubmitApply 失败留痕：PENDING → REJECTED）。
// 带 PENDING 守卫：终态不该被任何路径改写。
func (r *LeaveRequestRepo) UpdateStatusByID(ctx context.Context, tenantID, id int64, status demoV1.LeaveStatus) (bool, error) {
	n, err := r.entClient.Client().LeaveRequest.Update().
		Where(
			leaverequest.TenantIDEQ(tenantID),
			leaverequest.IDEQ(id),
			leaverequest.StatusEQ(leaverequest.StatusPending),
		).
		SetNillableStatus(r.statusConverter.ToEntity(status.Enum())).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "update leave request [%d] status failed: %s", id, err.Error())
		return false, adminV1.ErrorInternalServerError("update leave request status failed")
	}
	return n > 0, nil
}

// GetByInstance 供回调核对"单据 ↔ 实例"关联（防伪造 business 字段）。
func (r *LeaveRequestRepo) GetByInstance(ctx context.Context, tenantID, instanceID int64) (*demoV1.LeaveRequest, error) {
	entity, err := r.entClient.Client().LeaveRequest.Query().
		Where(leaverequest.TenantIDEQ(tenantID), leaverequest.InstanceIDEQ(instanceID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		r.log.Errorf(ctx, "query leave request by instance [%d] failed: %s", instanceID, err.Error())
		return nil, adminV1.ErrorInternalServerError("query leave request failed")
	}
	return r.toDTO(entity), nil
}

// Get 按 ID 取（租户谓词显式；无行返回 NotFound）。
func (r *LeaveRequestRepo) Get(ctx context.Context, tenantID, id int64) (*demoV1.LeaveRequest, error) {
	entity, err := r.entClient.Client().LeaveRequest.Query().
		Where(leaverequest.TenantIDEQ(tenantID), leaverequest.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, adminV1.ErrorNotFound("leave request not found")
		}
		r.log.Errorf(ctx, "query leave request [%d] failed: %s", id, err.Error())
		return nil, adminV1.ErrorInternalServerError("query leave request failed")
	}
	return r.toDTO(entity), nil
}

// List 分页列表（status 可选过滤；query JSON 里的其它键刻意忽略——demo 页面
// 只需要状态筛选，通用筛选交给各业务模块自己的 repo）。
func (r *LeaveRequestRepo) List(ctx context.Context, tenantID int64, status *demoV1.LeaveStatus, req *paginationV1.PagingRequest) ([]*demoV1.LeaveRequest, int64, error) {
	page, pageSize := req.GetPage(), req.GetPageSize()
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	builder := r.entClient.Client().LeaveRequest.Query().
		Where(leaverequest.TenantIDEQ(tenantID))
	if status != nil {
		builder.Where(leaverequest.StatusEQ(*r.statusConverter.ToEntity(status)))
	}

	total, err := builder.Clone().Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count leave requests failed: %s", err.Error())
		return nil, 0, adminV1.ErrorInternalServerError("count leave requests failed")
	}

	entities, err := builder.
		Order(ent.Desc(leaverequest.FieldCreatedAt)).
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "list leave requests failed: %s", err.Error())
		return nil, 0, adminV1.ErrorInternalServerError("list leave requests failed")
	}

	dtos := make([]*demoV1.LeaveRequest, 0, len(entities))
	for _, entity := range entities {
		dtos = append(dtos, r.toDTO(entity))
	}
	return dtos, int64(total), nil
}

// Delete 按 ID 删（租户谓词防跨租户删除；返回是否真的删了行）。
func (r *LeaveRequestRepo) Delete(ctx context.Context, tenantID, id int64) (bool, error) {
	n, err := r.entClient.Client().LeaveRequest.Delete().
		Where(leaverequest.TenantIDEQ(tenantID), leaverequest.IDEQ(id)).
		Exec(ctx)
	if err != nil {
		r.log.Errorf(ctx, "delete leave request [%d] failed: %s", id, err.Error())
		return false, adminV1.ErrorInternalServerError("delete leave request failed")
	}
	return n > 0, nil
}

func (r *LeaveRequestRepo) toDTO(entity *ent.LeaveRequest) *demoV1.LeaveRequest {
	dto := &demoV1.LeaveRequest{
		Id:         trans.Ptr(entity.ID),
		TenantId:   entity.TenantID,
		StartDate:  timeutil.TimeToTimestamppb(&entity.StartDate),
		EndDate:    timeutil.TimeToTimestamppb(&entity.EndDate),
		Days:       trans.Ptr(entity.Days),
		Reason:     trans.Ptr(entity.Reason),
		InstanceId: entity.InstanceID,
		CreatedBy:  entity.CreatedBy,
		CreatedAt:  timeutil.TimeToTimestamppb(entity.CreatedAt),
		Remark:     entity.Remark,
	}
	if entity.LeaveType != nil {
		dto.LeaveType = r.leaveTypeConverter.ToDTO(entity.LeaveType)
	}
	if entity.Status != nil {
		dto.Status = r.statusConverter.ToDTO(entity.Status)
	}
	return dto
}
