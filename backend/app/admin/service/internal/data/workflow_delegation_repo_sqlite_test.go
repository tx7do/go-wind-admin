package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// TestWorkflowDelegationRepoSqlite_UpsertCreateAndUpdate Upsert 两分支：
// 无记录建行；同委托人再设改行（租户内 delegator 唯一约束下更新而非插入）。
func TestWorkflowDelegationRepoSqlite_UpsertCreateAndUpdate(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowDelegationRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 首次设置：建行。
	created, err := repo.Upsert(ctx, 5, 301, 301, 302)
	require.NoError(t, err, "首次设置委托应建行")
	require.NotZero(t, created.GetId())
	require.Equal(t, int64(301), created.GetDelegatorUserId())
	require.Equal(t, int64(302), created.GetDelegateUserId())
	require.Equal(t, int64(5), created.GetTenantId())

	// 再次设置：改行不建行。
	updated, err := repo.Upsert(ctx, 5, 301, 301, 303)
	require.NoError(t, err, "重复设置委托应更新原行")
	require.Equal(t, created.GetId(), updated.GetId(), "Upsert 更新分支应复用原行 id")
	require.Equal(t, int64(303), updated.GetDelegateUserId(), "代理人应更新为 303")

	// 其他租户互不影响（各建各的）。
	other, err := repo.Upsert(ctx, 6, 401, 301, 402)
	require.NoError(t, err)
	require.NotEqual(t, created.GetId(), other.GetId())

	cnt, err := entClient.Client().WorkflowDelegation.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, cnt, "重复 Upsert 不应产生新行")
}

// TestWorkflowDelegationRepoSqlite_ListAndResolve List（分页/noPaging）与
// ResolveDelegate（无记录 (0,nil)、有记录返回代理人）。
func TestWorkflowDelegationRepoSqlite_ListAndResolve(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowDelegationRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// 无记录时 (0, nil)。
	delegate, err := repo.ResolveDelegate(ctx, 5, 301)
	require.NoError(t, err, "无委托记录应返回 (0, nil) 而非错误")
	require.Zero(t, delegate)

	_, err = repo.Upsert(ctx, 5, 301, 301, 302)
	require.NoError(t, err)
	_, err = repo.Upsert(ctx, 5, 401, 401, 402)
	require.NoError(t, err)
	// 租户 6 一条，不应计入租户 5 的列表。
	_, err = repo.Upsert(ctx, 6, 401, 401, 403)
	require.NoError(t, err)

	// 全量。
	resp, err := repo.List(ctx, 5, nil)
	require.NoError(t, err)
	require.Equal(t, int64(2), resp.Total)
	require.Len(t, resp.Items, 2)

	// 分页。
	paged, err := repo.List(ctx, 5, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(1))})
	require.NoError(t, err)
	require.Equal(t, int64(2), paged.Total)
	require.Len(t, paged.Items, 1)

	// ResolveDelegate 命中。
	delegate, err = repo.ResolveDelegate(ctx, 5, 301)
	require.NoError(t, err)
	require.Equal(t, int64(302), delegate)

	// 他人无委托。
	delegate, err = repo.ResolveDelegate(ctx, 5, 999)
	require.NoError(t, err)
	require.Zero(t, delegate)
}

// TestWorkflowDelegationRepoSqlite_DeleteByID DeleteByID：本人删自己的委托成功；
// 非委托人删除 → NotFound（谓词含 delegator）。
func TestWorkflowDelegationRepoSqlite_DeleteByID(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWorkflowDelegationRepoForTest(entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Upsert(ctx, 5, 301, 301, 302)
	require.NoError(t, err)

	// 非委托人删除 → NotFound。
	require.Error(t, repo.DeleteByID(ctx, 5, 999, created.GetId()), "非委托人删除应 NotFound")

	// 委托人本人删除成功。
	require.NoError(t, repo.DeleteByID(ctx, 5, 301, created.GetId()), "委托人删除自己的委托应成功")

	cnt, err := entClient.Client().WorkflowDelegation.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, cnt)

	// 再删同 id → NotFound（已不存在）。
	require.Error(t, repo.DeleteByID(ctx, 5, 301, created.GetId()))
}
