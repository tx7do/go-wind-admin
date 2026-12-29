// 跨包（service 层）测试装配：导出免 bootstrap.Context 的 repo 构造器，
// 字段初始化必须与生产 NewXxxRepo 逐字段一致，改生产构造器须同步此处。
//
// 说明：本文件为 workflow 六仓（definition / instance / task / log / resolver /
// delegation）SQLite 测试所需的构造器，与各自 workflow_*_repo.go 的生产构造器
// 逐字段对齐（含 mapper/converter 初始化与 init() 调用），唯一差异是 log 一律
// bLogger.NewHelper(bLogger.NopLogger())；entClient 由调用方传入（测试场景为
// enttest.NewEntClientForTest 的 SQLite 内存库）。
package data

import (
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/mapper"

	workflowV1 "go-wind-admin/api/gen/go/workflow/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowdefinition"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowinstance"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowlog"
	"go-wind-admin/app/admin/service/internal/data/ent/workflowtask"
)

// NewWorkflowDefinitionRepoForTest 逐字段复刻 workflow_definition_repo.go 的
// NewWorkflowDefinitionRepo（log 换 NopLogger），并调用 init()。
func NewWorkflowDefinitionRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *WorkflowDefinitionRepo {
	repo := &WorkflowDefinitionRepo{
		log:                       bLogger.NewHelper(bLogger.NopLogger()),
		entClient:                 entClient,
		mapper:                    mapper.NewCopierMapper[workflowV1.WorkflowDefinition, ent.WorkflowDefinition](),
		definitionStatusConverter: mapper.NewEnumTypeConverter[workflowV1.WorkflowDefinition_DefinitionStatus, workflowdefinition.DefinitionStatus](workflowV1.WorkflowDefinition_DefinitionStatus_name, workflowV1.WorkflowDefinition_DefinitionStatus_value),
	}

	repo.init()

	return repo
}

// NewWorkflowInstanceRepoForTest 逐字段复刻 workflow_instance_repo.go 的
// NewWorkflowInstanceRepo（log 换 NopLogger），并调用 init()。
func NewWorkflowInstanceRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *WorkflowInstanceRepo {
	repo := &WorkflowInstanceRepo{
		log:                     bLogger.NewHelper(bLogger.NopLogger()),
		entClient:               entClient,
		mapper:                  mapper.NewCopierMapper[workflowV1.WorkflowInstance, ent.WorkflowInstance](),
		instanceStatusConverter: mapper.NewEnumTypeConverter[workflowV1.WorkflowInstance_InstanceStatus, workflowinstance.InstanceStatus](workflowV1.WorkflowInstance_InstanceStatus_name, workflowV1.WorkflowInstance_InstanceStatus_value),
	}

	repo.init()

	return repo
}

// NewWorkflowTaskRepoForTest 逐字段复刻 workflow_task_repo.go 的
// NewWorkflowTaskRepo（log 换 NopLogger），并调用 init()。
func NewWorkflowTaskRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *WorkflowTaskRepo {
	repo := &WorkflowTaskRepo{
		log:                 bLogger.NewHelper(bLogger.NopLogger()),
		entClient:           entClient,
		mapper:              mapper.NewCopierMapper[workflowV1.WorkflowTask, ent.WorkflowTask](),
		taskStatusConverter: mapper.NewEnumTypeConverter[workflowV1.WorkflowTask_TaskStatus, workflowtask.TaskStatus](workflowV1.WorkflowTask_TaskStatus_name, workflowV1.WorkflowTask_TaskStatus_value),
	}

	repo.init()

	return repo
}

// NewWorkflowLogRepoForTest 逐字段复刻 workflow_log_repo.go 的
// NewWorkflowLogRepo（log 换 NopLogger），并调用 init()。
func NewWorkflowLogRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *WorkflowLogRepo {
	repo := &WorkflowLogRepo{
		log:                bLogger.NewHelper(bLogger.NopLogger()),
		entClient:          entClient,
		mapper:             mapper.NewCopierMapper[workflowV1.WorkflowLog, ent.WorkflowLog](),
		logActionConverter: mapper.NewEnumTypeConverter[workflowV1.WorkflowLog_LogAction, workflowlog.LogAction](workflowV1.WorkflowLog_LogAction_name, workflowV1.WorkflowLog_LogAction_value),
	}

	repo.init()

	return repo
}

// NewWorkflowResolverRepoForTest 逐字段复刻 workflow_resolver_repo.go 的
// NewWorkflowResolverRepo（log 换 NopLogger；该 repo 无 mapper/converter）。
func NewWorkflowResolverRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *WorkflowResolverRepo {
	return &WorkflowResolverRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
	}
}

// NewWorkflowDelegationRepoForTest 逐字段复刻 workflow_delegation_repo.go 的
// NewWorkflowDelegationRepo（log 换 NopLogger；该 repo 无 mapper/converter）。
func NewWorkflowDelegationRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *WorkflowDelegationRepo {
	return &WorkflowDelegationRepo{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
	}
}

// NewFlowStoreForTest 逐字段复刻 flow_store.go 的 NewFlowStore（log 换 NopLogger）。
// service 层测试需要把 FlowStore 装进引擎（flow.WithStore），而其字段不导出，
// 故在此提供跨包构造器。
func NewFlowStoreForTest(entClient *entCrud.EntClient[*ent.Client]) *FlowStore {
	return &FlowStore{
		log:       bLogger.NewHelper(bLogger.NopLogger()),
		entClient: entClient,
	}
}
