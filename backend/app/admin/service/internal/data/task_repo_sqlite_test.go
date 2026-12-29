package data

import (
	"context"
	"testing"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	taskV1 "go-wind-admin/api/gen/go/task/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/task"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// newTaskRepoSqlite 在给定 enttest client 上白盒构造 TaskRepo，
// 逐字段复刻 NewTaskRepo 的 mapper/converter 初始化，再调用 init()。
func newTaskRepoSqlite(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *TaskRepo {
	t.Helper()
	repo := &TaskRepo{
		entClient:     entClient,
		log:           bLogger.NewHelper(bLogger.NopLogger()),
		mapper:        mapper.NewCopierMapper[taskV1.Task, ent.Task](),
		typeConverter: mapper.NewEnumTypeConverter[taskV1.Task_Type, task.Type](taskV1.Task_Type_name, taskV1.Task_Type_value),
	}
	repo.init()
	return repo
}

// TestTaskRepoSqlite_Create 通过 repo.Create 写入后直查 SQLite 断言落库
// （含 type 枚举经 converter 的落库值）。
func TestTaskRepoSqlite_Create(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			Type:     taskV1.Task_DELAY.Enum(),
			TypeName: trans.Ptr("sqlite_task_create_name"),
			CronSpec: trans.Ptr("0 */5 * * * *"),
			Enable:   trans.Ptr(true),
			Remark:   trans.Ptr("创建备注"),
		},
	})
	require.NoError(t, err, "repo.Create 应写入 SQLite 成成功")

	rows, err := repo.entClient.Client().Task.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "SQLite 中应有 1 条 task 记录")
	require.Equal(t, "sqlite_task_create_name", *rows[0].TypeName, "type_name 应按请求落库")
	require.Equal(t, "0 */5 * * * *", *rows[0].CronSpec, "cron_spec 应按请求落库")
	require.NotNil(t, rows[0].Enable)
	require.True(t, *rows[0].Enable, "enable 应按请求落库")
	require.Equal(t, "创建备注", *rows[0].Remark, "remark 应按请求落库")
	require.NotNil(t, rows[0].Type, "type 枚举应经 converter 落库")
	require.Equal(t, task.TypeDelay, *rows[0].Type, "type 枚举应落为 DELAY")
}

// TestTaskRepoSqlite_ListContainsFilter 验证 List 的 contains 模糊搜索语义。
func TestTaskRepoSqlite_ListContainsFilter(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, createErr := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName: trans.Ptr("任务-markeruvw-甲"),
		},
	})
	require.NoError(t, createErr)
	_, createErr = repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName: trans.Ptr("任务-无关行-乙"),
		},
	})
	require.NoError(t, createErr)

	filtered, err := repo.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{
						Field:      "type_name",
						Op:         paginationV1.Operator_CONTAINS,
						ValueOneof: &paginationV1.FilterCondition_Value{Value: "markeruvw"},
					},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), filtered.Total, "contains 过滤后 Total 应为 1")
	require.Len(t, filtered.Items, 1, "contains 过滤后只应返回 1 行")
	require.Contains(t, *filtered.Items[0].TypeName, "markeruvw", "命中行应是携带标记的行")

	none, err := repo.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{
						Field:      "type_name",
						Op:         paginationV1.Operator_CONTAINS,
						ValueOneof: &paginationV1.FilterCondition_Value{Value: "no-such-marker-zzz"},
					},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), none.Total, "无命中 contains 应返回 Total=0")
	require.Empty(t, none.Items)

	all, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), all.Total, "无过滤时应返回全部 2 行")
	require.Len(t, all.Items, 2)
}

// TestTaskRepoSqlite_Get 验证按 ID 命中/未命中，
// 以及平台上下文按 type_name 查询被拒绝的分支。
func TestTaskRepoSqlite_Get(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, createErr := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{TypeName: trans.Ptr("sqlite_task_get_name")},
	})
	require.NoError(t, createErr)
	rows, err := repo.entClient.Client().Task.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := rows[0].ID

	// 命中：按 ID
	hit, err := repo.Get(ctx, &taskV1.GetTaskRequest{
		QueryBy: &taskV1.GetTaskRequest_Id{Id: createdID},
	})
	require.NoError(t, err, "按存在的 ID 查询应命中")
	require.Equal(t, createdID, hit.GetId())

	// 未命中：不存在的 ID
	_, err = repo.Get(ctx, &taskV1.GetTaskRequest{
		QueryBy: &taskV1.GetTaskRequest_Id{Id: 9999999},
	})
	require.Error(t, err, "不存在的 ID 查询应返回错误")

	// 平台上下文（无租户）按 type_name 查询应被拒绝
	_, err = repo.Get(ctx, &taskV1.GetTaskRequest{
		QueryBy: &taskV1.GetTaskRequest_TypeName{TypeName: "sqlite_task_get_name"},
	})
	require.Error(t, err, "系统级上下文按 type_name 查询应返回 BadRequest")
}

// TestTaskRepoSqlite_Update 验证 Update 只更新掩码内字段（remark），
// 掩码外字段（type_name/cron_spec）保持原值。
func TestTaskRepoSqlite_Update(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, createErr := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName: trans.Ptr("sqlite_task_update_name"),
			CronSpec: trans.Ptr("0 0 0 * * *"),
			Remark:   trans.Ptr("更新前备注"),
		},
	})
	require.NoError(t, createErr)
	rows, err := repo.entClient.Client().Task.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := rows[0].ID

	_, err = repo.Update(ctx, &taskV1.UpdateTaskRequest{
		Id:         createdID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"remark"}},
		Data: &taskV1.Task{
			Remark: trans.Ptr("更新后备注-sqlite"),
		},
	})
	require.NoError(t, err, "更新 remark 应成功")

	after, err := repo.entClient.Client().Task.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, after, 1)
	require.Equal(t, "更新后备注-sqlite", *after[0].Remark, "掩码内字段应被更新")
	require.Equal(t, "sqlite_task_update_name", *after[0].TypeName, "掩码外字段 type_name 应保持原值")
	require.Equal(t, "0 0 0 * * *", *after[0].CronSpec, "掩码外字段 cron_spec 应保持原值")
}

// TestTaskRepoSqlite_TypeReadView 验证全部 3 个任务类型枚举值经 converter
// 落库后，在一切返回 Task DTO 的读路径（Create/Update 的回显、Get 按主键、
// List）的 DTO 视图如实呈现。
//
// 枚举字段读视图机制注记：实体侧 type 为可空指针枚举列（*task.Type），
// DTO 侧为可选指针字段。mapper 的枚举转换对（经 &srcType/&dstType 取址
// 注册）恰为指针↔指针形态的键，指针对字段能被 copier 直接转换赋值——与
// 值型实体枚举列（如 position.type、notification_channel.type）读侧被
// 丢弃的情形不同。type_name 为普通字符串列、无枚举转换参与，不在本测试
// 范围。本测试将该读视图行为钉死。
func TestTaskRepoSqlite_TypeReadView(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	cases := []struct {
		protoType taskV1.Task_Type
		wantEnt   task.Type
		marker    string
	}{
		{taskV1.Task_PERIODIC, task.TypePeriodic, "sqlite_task_readview_periodic"},
		{taskV1.Task_DELAY, task.TypeDelay, "sqlite_task_readview_delay"},
		{taskV1.Task_WAIT_RESULT, task.TypeWaitResult, "sqlite_task_readview_wait_result"},
	}

	for _, c := range cases {
		// 读路径一：Create 回显的 DTO 应如实呈现类型枚举。
		created, err := repo.Create(ctx, &taskV1.CreateTaskRequest{
			Data: &taskV1.Task{
				Type:     c.protoType.Enum(),
				TypeName: trans.Ptr(c.marker),
			},
		})
		require.NoError(t, err, "类型 %v 创建应成功", c.protoType)
		require.Equal(t, c.protoType, created.GetType(), "Create 回显 DTO 应如实呈现类型 %v", c.protoType)

		rows, err := entClient.Client().Task.Query().
			Where(task.TypeNameEQ(c.marker)).
			All(ctx)
		require.NoError(t, err)
		require.Len(t, rows, 1, "按 type_name 应反查到刚写入的行")
		require.Equal(t, c.wantEnt, *rows[0].Type, "类型 %v 应经转换器如实落库", c.protoType)

		// 读路径二：Get 按主键命中后，DTO 视图应如实呈现类型枚举。
		got, err := repo.Get(ctx, &taskV1.GetTaskRequest{
			QueryBy: &taskV1.GetTaskRequest_Id{Id: rows[0].ID},
		})
		require.NoError(t, err, "按主键读取应命中")
		require.Equal(t, c.protoType, got.GetType(), "读视图应如实呈现类型 %v", c.protoType)

		// 读路径三：List 应含该行（按 type_name 标记匹配），DTO 视图如实呈现类型枚举。
		listed, err := repo.List(ctx, &paginationV1.PagingRequest{})
		require.NoError(t, err)
		var hit *taskV1.Task
		for _, item := range listed.Items {
			if item.GetTypeName() == c.marker {
				hit = item
				break
			}
		}
		require.NotNil(t, hit, "List 应包含标记行 %s", c.marker)
		require.Equal(t, c.protoType, hit.GetType(), "List 读视图应如实呈现类型 %v", c.protoType)
	}

	// 掩码内更新 type 后：实体行、Update 回显 DTO、Get 读视图均应呈现新类型。
	delayRows, err := entClient.Client().Task.Query().
		Where(task.TypeNameEQ("sqlite_task_readview_delay")).
		All(ctx)
	require.NoError(t, err)
	require.Len(t, delayRows, 1)
	updated, err := repo.Update(ctx, &taskV1.UpdateTaskRequest{
		Id:         delayRows[0].ID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"type"}},
		Data: &taskV1.Task{
			Type: taskV1.Task_PERIODIC.Enum(),
		},
	})
	require.NoError(t, err, "掩码内更新 type 应成功")
	require.Equal(t, taskV1.Task_PERIODIC, updated.GetType(), "Update 回显 DTO 应如实呈现更新后的类型 PERIODIC")
	afterRows, err := entClient.Client().Task.Query().
		Where(task.TypeNameEQ("sqlite_task_readview_delay")).
		All(ctx)
	require.NoError(t, err)
	require.Len(t, afterRows, 1)
	require.Equal(t, task.TypePeriodic, *afterRows[0].Type, "更新后实体行应为 PERIODIC")
	gotAfter, err := repo.Get(ctx, &taskV1.GetTaskRequest{
		QueryBy: &taskV1.GetTaskRequest_Id{Id: afterRows[0].ID},
	})
	require.NoError(t, err)
	require.Equal(t, taskV1.Task_PERIODIC, gotAfter.GetType(), "更新后 Get 读视图应呈现 PERIODIC")
}

// TestTaskRepoSqlite_Delete 验证 Delete 后行数归零。
func TestTaskRepoSqlite_Delete(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, createErr := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{TypeName: trans.Ptr("sqlite_task_delete_name")},
	})
	require.NoError(t, createErr)
	rows, err := repo.entClient.Client().Task.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)

	require.NoError(t, repo.Delete(ctx, &taskV1.DeleteTaskRequest{
		QueryBy: &taskV1.DeleteTaskRequest_Id{Id: rows[0].ID},
	}), "Delete 应成功")
	cnt, err := repo.entClient.Client().Task.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt, "Delete 后表内行数应为 0")
}

// TestTaskRepoSqlite_CountIsExist 验证 Count（无/有 where 条件）与 IsExist。
func TestTaskRepoSqlite_CountIsExist(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	require.Zero(t, cnt, "空表 Count 应为 0")

	_, err = repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{TypeName: trans.Ptr("sqlite_task_count_a")},
	})
	require.NoError(t, err)
	_, err = repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{TypeName: trans.Ptr("sqlite_task_count_b")},
	})
	require.NoError(t, err)

	cnt, err = repo.Count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 2, cnt, "无过滤 Count 应为 2")

	// 带 where 条件：只统计命中行
	cnt, err = repo.Count(ctx, []func(*sql.Selector){
		func(s *sql.Selector) { s.Where(sql.EQ(task.FieldTypeName, "sqlite_task_count_a")) },
	})
	require.NoError(t, err)
	require.Equal(t, 1, cnt, "带 where 的 Count 应只统计命中行")

	exist, err := repo.IsExist(ctx, 9999999)
	require.NoError(t, err)
	require.False(t, exist, "不存在的 ID 应返回 false")

	rows, err := repo.entClient.Client().Task.Query().All(ctx)
	require.NoError(t, err)
	exist, err = repo.IsExist(ctx, rows[0].ID)
	require.NoError(t, err)
	require.True(t, exist, "已创建的 ID 应返回 true")
}

// TestTaskRepoSqlite_GetByTypeNameInTenantScope 验证具名租户上下文按 type_name
// 查询的命中分支（平台上下文拒绝分支已有专测）。
func TestTaskRepoSqlite_GetByTypeNameInTenantScope(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TenantId: trans.Ptr(int64(31)),
			TypeName: trans.Ptr("sqlite_task_tenant_scope"),
		},
	})
	require.NoError(t, err)

	tenantCtx := newTenantViewerContext(7, 31)
	hit, err := repo.Get(tenantCtx, &taskV1.GetTaskRequest{
		QueryBy: &taskV1.GetTaskRequest_TypeName{TypeName: "sqlite_task_tenant_scope"},
	})
	require.NoError(t, err, "具名租户上下文按 type_name 查询应命中")
	require.Equal(t, "sqlite_task_tenant_scope", hit.GetTypeName())

	// 租户上下文查不存在的 type_name
	_, err = repo.Get(tenantCtx, &taskV1.GetTaskRequest{
		QueryBy: &taskV1.GetTaskRequest_TypeName{TypeName: "no_such_task_type_name"},
	})
	require.Error(t, err, "不存在的 type_name 应返回错误")
}

// TestTaskRepoSqlite_NilGuards 验证各入口的 nil / 空缺参数守卫。
func TestTaskRepoSqlite_NilGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.List(ctx, nil)
	require.Error(t, err, "List(nil) 应返回 BadRequest")
	_, err = repo.Get(ctx, nil)
	require.Error(t, err, "Get(nil) 应返回 BadRequest")
	_, err = repo.Create(ctx, nil)
	require.Error(t, err, "Create(nil) 应返回 BadRequest")
	_, err = repo.Create(ctx, &taskV1.CreateTaskRequest{})
	require.Error(t, err, "Create(无 Data) 应返回 BadRequest")
	_, err = repo.Update(ctx, nil)
	require.Error(t, err, "Update(nil) 应返回 BadRequest")
	_, err = repo.Update(ctx, &taskV1.UpdateTaskRequest{})
	require.Error(t, err, "Update(无 Data) 应返回 BadRequest")
	_, err = repo.Update(ctx, &taskV1.UpdateTaskRequest{Data: &taskV1.Task{TypeName: trans.Ptr("缺ID")}})
	require.Error(t, err, "Update(id=0) 应返回 BadRequest")
	require.Error(t, repo.Delete(ctx, nil), "Delete(nil) 应返回 BadRequest")
}

// TestTaskRepoSqlite_CreateDuplicateTypeNameIsBadRequest 验证 (tenant_id, type_name)
// 唯一约束冲突按用户可纠正的输入错误返回 BadRequest（而非 500）。
func TestTaskRepoSqlite_CreateDuplicateTypeNameIsBadRequest(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	_, err := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TenantId: trans.Ptr(int64(32)),
			TypeName: trans.Ptr("sqlite_task_dup_type_name"),
		},
	})
	require.NoError(t, err)

	_, err = repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TenantId: trans.Ptr(int64(32)),
			TypeName: trans.Ptr("sqlite_task_dup_type_name"),
		},
	})
	require.Error(t, err, "同租户重复 type_name 的创建应失败")
	require.Contains(t, err.Error(), "already exists", "约束冲突应返回可读的重复提示（400 语义）")
}

// TestTaskRepoSqlite_CreateWithTaskOptionsAndExplicitID 验证 TaskOptions 透传与
// 显式 ID 创建。
func TestTaskRepoSqlite_CreateWithTaskOptionsAndExplicitID(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			Id:          trans.Ptr(int64(930001)),
			TypeName:    trans.Ptr("sqlite_task_explicit_id"),
			TaskOptions: &taskV1.TaskOption{MaxRetry: trans.Ptr(uint32(3))},
		},
	})
	require.NoError(t, err, "显式 ID 创建应成功")
	require.Equal(t, int64(930001), created.GetId(), "Create 回显应携带显式 ID")

	row, err := entClient.Client().Task.Get(ctx, 930001)
	require.NoError(t, err)
	require.Equal(t, "sqlite_task_explicit_id", *row.TypeName)
	require.NotNil(t, row.TaskOptions, "TaskOptions 应落库")
}

// TestTaskRepoSqlite_UpdateAllowMissingCreates 验证 allowMissing 的 upsert 语义
// （与服务层契约一致：svc.Update 先把 Data.Id 置为 req Id）。
func TestTaskRepoSqlite_UpdateAllowMissingCreates(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Update(ctx, &taskV1.UpdateTaskRequest{
		Id:           int64(930002),
		AllowMissing: trans.Ptr(true),
		Data: &taskV1.Task{
			Id:       trans.Ptr(int64(930002)),
			TypeName: trans.Ptr("sqlite_task_upsert"),
			Remark:   trans.Ptr("upsert 备注"),
		},
	})
	require.NoError(t, err, "allowMissing 且目标不存在时应转为创建")
	require.Equal(t, int64(930002), created.GetId())

	row, err := entClient.Client().Task.Get(ctx, 930002)
	require.NoError(t, err)
	require.Equal(t, "sqlite_task_upsert", *row.TypeName)
}

// TestTaskRepoSqlite_DeleteNotFound 验证删除不存在任务的 NotFound 分支。
func TestTaskRepoSqlite_DeleteNotFound(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newTaskRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	err := repo.Delete(ctx, &taskV1.DeleteTaskRequest{
		QueryBy: &taskV1.DeleteTaskRequest_Id{Id: 9999999},
	})
	require.Error(t, err, "删除不存在的任务应返回 NotFound")
	require.Contains(t, err.Error(), "not found", "应返回 not found 语义")
}

// TestDefaultTaskName 钉死任务名回退规则：name 空缺/空白时回退 type_name，
// 两者皆缺时保持原 name。
func TestDefaultTaskName(t *testing.T) {
	name := trans.Ptr("显式任务名")
	typeName := trans.Ptr("type_name_回退")

	require.Same(t, name, defaultTaskName(name, typeName), "name 非空时优先 name")
	require.Same(t, typeName, defaultTaskName(nil, typeName), "name 缺失时回退 type_name")
	require.Same(t, typeName, defaultTaskName(trans.Ptr("   "), typeName), "name 纯空白视同缺失回退 type_name")
	require.Nil(t, defaultTaskName(nil, nil), "两者皆缺时返回原 name（nil）")
	blank := trans.Ptr("  ")
	require.Same(t, blank, defaultTaskName(blank, nil), "两者皆空白时返回原 name 指针")
}

// TestNewTaskRepo 覆盖生产构造器：经 bootstrap 测试上下文真实装配（log 换
// NopLogger），并以一次零依赖读操作验证装配可用。
func TestNewTaskRepo(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := NewTaskRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err, "生产构造器装配的 repo 应可读库")
	require.Zero(t, cnt, "空库 Count 应为 0")
}
