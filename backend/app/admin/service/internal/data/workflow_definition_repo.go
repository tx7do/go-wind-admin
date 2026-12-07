package data

import (
	"context"
	"time"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"github.com/tx7do/go-crud/viewer"

	adminV1 "go-wind-admin/api/gen/go/admin/service/v1"
	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/predicate"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowdefinition"
)

// viewerUserIDFromContext 取当前 viewer 的用户 ID（0 视为无用户）。
// workflow 模块的 repo 共用（与 maybeTenantFromViewer 同族，admin 包内已有后者）。
func viewerUserIDFromContext(ctx context.Context) (int64, bool) {
	vc, exist := viewer.FromContext(ctx)
	if !exist || vc == nil {
		return 0, false
	}
	uid := int64(vc.UserID())
	if uid == 0 {
		return 0, false
	}
	return uid, true
}

type WorkflowDefinitionRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *bLogger.Helper

	mapper                    *mapper.CopierMapper[workflowV1.WorkflowDefinition, ent.WorkflowDefinition]
	definitionStatusConverter *mapper.EnumTypeConverter[workflowV1.WorkflowDefinition_DefinitionStatus, workflowdefinition.DefinitionStatus]

	repository *entCrud.Repository[
		ent.WorkflowDefinitionQuery, ent.WorkflowDefinitionSelect,
		ent.WorkflowDefinitionCreate, ent.WorkflowDefinitionCreateBulk,
		ent.WorkflowDefinitionUpdate, ent.WorkflowDefinitionUpdateOne,
		ent.WorkflowDefinitionDelete,
		predicate.WorkflowDefinition,
		workflowV1.WorkflowDefinition, ent.WorkflowDefinition,
	]
}

func NewWorkflowDefinitionRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
) *WorkflowDefinitionRepo {
	repo := &WorkflowDefinitionRepo{
		log:                       ctx.NewLoggerHelper("workflow-definition/repo/core-service"),
		entClient:                 entClient,
		mapper:                    mapper.NewCopierMapper[workflowV1.WorkflowDefinition, ent.WorkflowDefinition](),
		definitionStatusConverter: mapper.NewEnumTypeConverter[workflowV1.WorkflowDefinition_DefinitionStatus, workflowdefinition.DefinitionStatus](workflowV1.WorkflowDefinition_DefinitionStatus_name, workflowV1.WorkflowDefinition_DefinitionStatus_value),
	}

	repo.init()

	return repo
}

func (r *WorkflowDefinitionRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.WorkflowDefinitionQuery, ent.WorkflowDefinitionSelect,
		ent.WorkflowDefinitionCreate, ent.WorkflowDefinitionCreateBulk,
		ent.WorkflowDefinitionUpdate, ent.WorkflowDefinitionUpdateOne,
		ent.WorkflowDefinitionDelete,
		predicate.WorkflowDefinition,
		workflowV1.WorkflowDefinition, ent.WorkflowDefinition,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.definitionStatusConverter.NewConverterPair())
}

// toDTO 在 mapper 之後顯式回填 DefinitionStatus。
// 原因：CopierMapper 對 entity 字符串枚舉（非指針存儲但 API 暴露為指針）→ proto 枚舉指針
// 的映射不可靠，會靜默落 nil。狀態機的啟用校驗（SubmitApply 檢查 ENABLED）依賴該字段，
// 故此處顯式回填，避免已啟用定義被誤判為未啟用。
func (r *WorkflowDefinitionRepo) toDTO(entity *ent.WorkflowDefinition) *workflowV1.WorkflowDefinition {
	dto := r.mapper.ToDTO(entity)
	if dto != nil && entity != nil {
		dto.DefinitionStatus = r.definitionStatusConverter.ToDTO(entity.DefinitionStatus)
	}
	return dto
}

func (r *WorkflowDefinitionRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*workflowV1.ListWorkflowDefinitionResponse, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().WorkflowDefinition.Query()
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(workflowdefinition.TenantIDEQ(tid))
	}

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &workflowV1.ListWorkflowDefinitionResponse{Total: 0, Items: nil}, nil
	}

	return &workflowV1.ListWorkflowDefinitionResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *WorkflowDefinitionRepo) Get(ctx context.Context, req *workflowV1.GetWorkflowDefinitionRequest) (*workflowV1.WorkflowDefinition, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	builder := r.entClient.Client().WorkflowDefinition.Query().
		Where(workflowdefinition.IDEQ(req.GetId()))
	if hasTenant {
		builder.Where(workflowdefinition.TenantIDEQ(tid))
	}

	entity, err := builder.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, adminV1.ErrorNotFound("workflow definition not found")
		}
		r.log.Errorf(ctx, "query definition failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query definition failed")
	}

	return r.toDTO(entity), nil
}

// NextVersion 同租户同 code 的下一版本号（最新一行 version+1，空则 1）。
// 定义不可变语义：ENABLED 后内容不可改，改动须新建版本（同名 code 自增
// version）。version 不写库会连锁炸引擎：flowInstanceStore.Save 按
// (tenant, code, version) 精确反查定义（实例携带引擎解析出的版本），NULL
// 版本行必 miss（2026-12-07 种子实录：create 不写 version → 实例落库
// "definition leave-demo v0 not found"）。同 code 并发建定义理论可撞版本
// ——管理面低频操作，不加锁，撞了报错重试即可。
func (r *WorkflowDefinitionRepo) NextVersion(ctx context.Context, tenantID int64, code string) (int32, error) {
	latest, err := r.entClient.Client().WorkflowDefinition.Query().
		Where(
			workflowdefinition.TenantIDEQ(tenantID),
			workflowdefinition.CodeEQ(code),
		).
		Order(ent.Desc(workflowdefinition.FieldID)). // id 单调递增：NULL 版本行也安全
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 1, nil
		}
		r.log.Errorf(ctx, "query latest definition version failed: %s", err.Error())
		return 0, adminV1.ErrorInternalServerError("query definition version failed")
	}
	if latest.Version == nil {
		return 1, nil
	}
	return int32(*latest.Version) + 1, nil
}

func (r *WorkflowDefinitionRepo) Create(ctx context.Context, req *workflowV1.CreateWorkflowDefinitionRequest) (*workflowV1.WorkflowDefinition, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().WorkflowDefinition.Create().
		SetNillableTenantID(req.Data.TenantId).
		SetNillableRemark(req.Data.Remark).
		SetNillableCode(req.Data.Code).
		SetNillableNodeConfig(req.Data.NodeConfig).
		SetNillableFormSchema(req.Data.FormSchema).
		SetNillableDefinitionStatus(r.definitionStatusConverter.ToEntity(req.Data.DefinitionStatus)).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	if req.Data.Version != nil {
		builder.SetVersion(int(*req.Data.Version))
	}

	if req.Data.Id != nil {
		builder.SetID(req.Data.GetId())
	}

	entity, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf(ctx, "insert workflow definition failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("insert workflow definition failed")
	}

	return r.toDTO(entity), nil
}

// UpdateStatus 切換定義狀態（啟用/禁用）。服務層已校驗 update_mask 僅含 definition_status。
func (r *WorkflowDefinitionRepo) UpdateStatus(ctx context.Context, id int64, newStatus *workflowV1.WorkflowDefinition_DefinitionStatus) error {
	if id == 0 || newStatus == nil {
		return adminV1.ErrorBadRequest("invalid parameter")
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	builder := r.entClient.Client().WorkflowDefinition.Update()
	builder.Where(workflowdefinition.IDEQ(id))
	if hasTenant {
		builder.Where(workflowdefinition.TenantIDEQ(tid))
	}
	builder.SetNillableDefinitionStatus(r.definitionStatusConverter.ToEntity(newStatus))
	builder.SetUpdatedAt(time.Now())
	if hasUser {
		builder.SetUpdatedBy(callerUserID)
	}

	if _, err := builder.Save(ctx); err != nil {
		r.log.Errorf(ctx, "update definition status failed: %s", err.Error())
		return adminV1.ErrorInternalServerError("update definition status failed")
	}
	return nil
}

// Update 按 update_mask 更新定义（BFF 已校验：内容字段仅 DRAFT 态；状态切换
// 已过发布门禁）。supported：definition_status / node_config / form_schema / remark。
func (r *WorkflowDefinitionRepo) Update(ctx context.Context, req *workflowV1.UpdateWorkflowDefinitionRequest) error {
	if req == nil || req.Data == nil || req.GetId() == 0 {
		return adminV1.ErrorBadRequest("invalid parameter")
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	builder := r.entClient.Client().WorkflowDefinition.Update()
	builder.Where(workflowdefinition.IDEQ(req.GetId()))
	if hasTenant {
		builder.Where(workflowdefinition.TenantIDEQ(tid))
	}

	for _, p := range req.GetUpdateMask().GetPaths() {
		switch p {
		case "definition_status":
			builder.SetNillableDefinitionStatus(r.definitionStatusConverter.ToEntity(req.Data.DefinitionStatus))
		case "node_config":
			builder.SetNillableNodeConfig(req.Data.NodeConfig)
		case "form_schema":
			builder.SetNillableFormSchema(req.Data.FormSchema)
		case "remark":
			builder.SetNillableRemark(req.Data.Remark)
		}
	}
	builder.SetUpdatedAt(time.Now())
	if hasUser {
		builder.SetUpdatedBy(callerUserID)
	}

	if _, err := builder.Save(ctx); err != nil {
		r.log.Errorf(ctx, "update workflow definition failed: %s", err.Error())
		return adminV1.ErrorInternalServerError("update workflow definition failed")
	}
	return nil
}

// GetByCodeVersion 供 SubmitApply 按流程代碼+版本查詢定義。version<=0（前端
// “默認最新”）解析為**最新已啟用**版本——草稿/禁用不可發起，若按全量最新取，
// 新建草稿版本會擋住舊的啟用版（2026-12-06 走查實錄：version=0 直接
// VersionEQ(0) 永遠 not found）。顯式指定版本時按精確版本查，狀態門禁由
// service 層校驗（報 "definition not enabled"）。返回完整 DTO，服務層讀取
// DefinitionStatus（經 toDTO 回填，可靠）與 NodeConfig（JSON 文本）。
func (r *WorkflowDefinitionRepo) GetByCodeVersion(ctx context.Context, code string, version int32) (*workflowV1.WorkflowDefinition, error) {
	if code == "" {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	if !hasTenant {
		return nil, adminV1.ErrorForbidden("missing viewer context")
	}

	builder := r.entClient.Client().WorkflowDefinition.Query().
		Where(
			workflowdefinition.CodeEQ(code),
			workflowdefinition.TenantIDEQ(tid),
		)
	if version > 0 {
		builder = builder.Where(workflowdefinition.VersionEQ(int(version)))
	} else {
		builder = builder.
			Where(workflowdefinition.DefinitionStatusEQ(workflowdefinition.DefinitionStatusEnabled)).
			Order(ent.Desc(workflowdefinition.FieldVersion)).
			Limit(1)
	}

	var entity *ent.WorkflowDefinition
	var err error
	if version > 0 {
		entity, err = builder.Only(ctx)
	} else {
		entity, err = builder.First(ctx)
	}
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, adminV1.ErrorNotFound("workflow definition not found")
		}
		r.log.Errorf(ctx, "query definition by code/version failed: %s", err.Error())
		return nil, adminV1.ErrorInternalServerError("query definition failed")
	}

	return r.toDTO(entity), nil
}
