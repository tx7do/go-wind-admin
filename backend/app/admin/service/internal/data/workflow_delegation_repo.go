package data

import (
	"context"
	"time"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowdelegation"
)

type WorkflowDelegationRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper
}

func NewWorkflowDelegationRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
) *WorkflowDelegationRepo {
	return &WorkflowDelegationRepo{
		log:       ctx.NewLoggerHelper("workflow-delegation/repo/core-service"),
		entClient: entClient,
	}
}

func delegationToDTO(e *ent.WorkflowDelegation) *workflowV1.WorkflowDelegation {
	if e == nil {
		return nil
	}
	dto := &workflowV1.WorkflowDelegation{}
	if e.DelegatorUserID != nil {
		dto.DelegatorUserId = e.DelegatorUserID
	}
	if e.DelegateUserID != nil {
		dto.DelegateUserId = e.DelegateUserID
	}
	dto.TenantId = e.TenantID
	dto.Id = trans.Ptr(e.ID)
	dto.CreatedAt = timeutil.TimeToTimestamppb(e.CreatedAt)
	return dto
}

// Upsert 创建或更新委托记录（按 delegator_user_id 租户内唯一）。
func (r *WorkflowDelegationRepo) Upsert(
	ctx context.Context, tid, uid, delegatorUserID, delegateUserID int64,
) (*workflowV1.WorkflowDelegation, error) {
	existing, err := r.entClient.Client().WorkflowDelegation.Query().
		Where(
			workflowdelegation.TenantIDEQ(tid),
			workflowdelegation.DelegatorUserIDEQ(delegatorUserID),
		).
		Order(ent.Desc(workflowdelegation.FieldID)).
		First(ctx)
	if err == nil {
		now := time.Now()
		entity, uerr := existing.Update().
			SetDelegateUserID(delegateUserID).
			SetUpdatedBy(uid).
			SetUpdatedAt(now).
			Save(ctx)
		if uerr != nil {
			r.log.Errorf(ctx, "update workflow delegation failed: %s", uerr.Error())
			return nil, adminV1.ErrorInternalServerError("upsert workflow delegation failed")
		}
		return delegationToDTO(entity), nil
	}
	if !ent.IsNotFound(err) {
		r.log.Errorf(ctx, "query existing workflow delegation failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("upsert workflow delegation failed")
	}

	builder := r.entClient.Client().WorkflowDelegation.Create().
		SetTenantID(tid).
		SetCreatedBy(uid).
		SetCreatedAt(time.Now()).
		SetDelegatorUserID(delegatorUserID).
		SetDelegateUserID(delegateUserID)
	entity, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "upsert workflow delegation failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("upsert workflow delegation failed")
	}
	return delegationToDTO(entity), nil
}

func (r *WorkflowDelegationRepo) List(
	ctx context.Context, tid int64, paging *paginationV1.PagingRequest,
) (*workflowV1.ListWorkflowDelegationResponse, error) {
	query := r.entClient.Client().WorkflowDelegation.Query().
		Where(workflowdelegation.TenantIDEQ(tid))

	total, err := query.Clone().Count(ctx)
	if err != nil {
		r.log.Errorf(ctx, "count workflow delegations failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("count workflow delegations failed")
	}
	// noPaging（或不传分页参数）= 不限页；否则按 page/pageSize 切片
	if paging != nil && !paging.GetNoPaging() {
		page := paging.GetPage()
		pageSize := paging.GetPageSize()
		if page < 1 {
			page = 1
		}
		if pageSize > 0 {
			query = query.Offset((int(page) - 1) * int(pageSize)).Limit(int(pageSize))
		}
	}
	entities, err := query.Order(ent.Desc(workflowdelegation.FieldID)).All(ctx)
	if err != nil {
		r.log.Errorf(ctx, "list workflow delegations failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("list workflow delegations failed")
	}

	items := make([]*workflowV1.WorkflowDelegation, 0, len(entities))
	for _, e := range entities {
		items = append(items, delegationToDTO(e))
	}
	return &workflowV1.ListWorkflowDelegationResponse{Items: items, Total: int64(total)}, nil
}

func (r *WorkflowDelegationRepo) DeleteByID(
	ctx context.Context, tid, uid, id int64,
) error {
	n, err := r.entClient.Client().WorkflowDelegation.Delete().
		Where(
			workflowdelegation.IDEQ(id),
			workflowdelegation.TenantIDEQ(tid),
			workflowdelegation.DelegatorUserIDEQ(uid),
		).
		Exec(ctx)
	if err != nil {
		r.log.Errorf(ctx, "delete workflow delegation failed: %s", err.Error())
		return adminV1.ErrorInternalServerError("delete workflow delegation failed")
	}
	if n == 0 {
		return adminV1.ErrorNotFound("workflow delegation not found")
	}
	return nil
}

// ResolveDelegate 返回 delegatorUserID 当前生效的代理人 ID。
// 无委托记录时返回 (0, nil)。
func (r *WorkflowDelegationRepo) ResolveDelegate(
	ctx context.Context, tid, delegatorUserID int64,
) (int64, error) {
	entity, err := r.entClient.Client().WorkflowDelegation.Query().
		Where(
			workflowdelegation.TenantIDEQ(tid),
			workflowdelegation.DelegatorUserIDEQ(delegatorUserID),
		).
		Order(ent.Desc(workflowdelegation.FieldID)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		r.log.Errorf(ctx, "query workflow delegation failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("query workflow delegation failed")
	}
	if entity.DelegateUserID == nil {
		return 0, nil
	}
	return *entity.DelegateUserID, nil
}
