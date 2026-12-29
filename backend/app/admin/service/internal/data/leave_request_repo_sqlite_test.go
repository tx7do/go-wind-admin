package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	demoV1 "go-wind-admin/api/gen/go/demo/service/v1"
	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/leaverequest"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

func newLeaveRequestRepoSqlite(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *LeaveRequestRepo {
	t.Helper()
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	return NewLeaveRequestRepo(bctx, entClient)
}

func TestLeaveRequestRepoSqlite_LifecycleAndGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newLeaveRequestRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// nil request guard
	_, err := repo.Create(ctx, 1, 10, nil, time.Now(), time.Now(), 1)
	require.Error(t, err)

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	id, err := repo.Create(ctx, 1, 10, &demoV1.ApplyLeaveRequest{
		LeaveType: demoV1.LeaveType_ANNUAL,
		Reason:    "family trip",
	}, start, end, 3)
	require.NoError(t, err)
	require.Greater(t, id, int64(0))

	// Get success + cross-tenant isolation
	got, err := repo.Get(ctx, 1, id)
	require.NoError(t, err)
	require.Equal(t, id, got.GetId())
	require.Equal(t, int64(1), got.GetTenantId())
	require.Equal(t, demoV1.LeaveType_ANNUAL, got.GetLeaveType())
	require.Equal(t, demoV1.LeaveStatus_PENDING, got.GetStatus())
	require.Equal(t, "family trip", got.GetReason())
	require.Equal(t, float64(3), got.GetDays())
	require.Equal(t, int64(10), got.GetCreatedBy())

	_, err = repo.Get(ctx, 2, id)
	require.Error(t, err)

	// SetInstanceID + GetByInstance
	require.NoError(t, repo.SetInstanceID(ctx, 1, id, 9001))
	byInst, err := repo.GetByInstance(ctx, 1, 9001)
	require.NoError(t, err)
	require.NotNil(t, byInst)
	require.Equal(t, id, byInst.GetId())
	require.Equal(t, int64(9001), byInst.GetInstanceId())

	missingInst, err := repo.GetByInstance(ctx, 1, 99999)
	require.NoError(t, err)
	require.Nil(t, missingInst)

	// Wrong tenant cannot see instance
	crossInst, err := repo.GetByInstance(ctx, 2, 9001)
	require.NoError(t, err)
	require.Nil(t, crossInst)

	// UpdateStatusByInstance: PENDING -> APPROVED, second call is idempotent (0 rows)
	n, err := repo.UpdateStatusByInstance(ctx, 1, 9001, demoV1.LeaveStatus_APPROVED)
	require.NoError(t, err)
	require.Equal(t, 1, n)

	n, err = repo.UpdateStatusByInstance(ctx, 1, 9001, demoV1.LeaveStatus_REJECTED)
	require.NoError(t, err)
	require.Equal(t, 0, n)

	// UpdateStatusByID on non-PENDING row returns false
	updated, err := repo.UpdateStatusByID(ctx, 1, id, demoV1.LeaveStatus_REJECTED)
	require.NoError(t, err)
	require.False(t, updated)

	// Fresh PENDING row updated via UpdateStatusByID
	id2, err := repo.Create(ctx, 1, 10, &demoV1.ApplyLeaveRequest{
		LeaveType: demoV1.LeaveType_SICK,
		Reason:    "flu",
	}, start, end, 1)
	require.NoError(t, err)

	updated, err = repo.UpdateStatusByID(ctx, 1, id2, demoV1.LeaveStatus_REJECTED)
	require.NoError(t, err)
	require.True(t, updated)

	got2, err := repo.Get(ctx, 1, id2)
	require.NoError(t, err)
	require.Equal(t, demoV1.LeaveStatus_REJECTED, got2.GetStatus())

	// Delete: wrong tenant deletes nothing, right tenant deletes row
	deleted, err := repo.Delete(ctx, 2, id2)
	require.NoError(t, err)
	require.False(t, deleted)

	deleted, err = repo.Delete(ctx, 1, id2)
	require.NoError(t, err)
	require.True(t, deleted)

	_, err = repo.Get(ctx, 1, id2)
	require.Error(t, err)

	// Verify DB row for id stayed APPROVED
	row, err := entClient.Client().LeaveRequest.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, leaverequest.StatusApproved, *row.Status)
}

func TestLeaveRequestRepoSqlite_ListAndApplicantNameFilter(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newLeaveRequestRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	u1, err := entClient.Client().User.Create().
		SetTenantID(1).
		SetUsername("alice_leave").
		SetNickname("Alice Wonderland").
		Save(ctx)
	require.NoError(t, err)
	u2, err := entClient.Client().User.Create().
		SetTenantID(1).
		SetUsername("bob_leave").
		SetNickname("Bob Builder").
		Save(ctx)
	require.NoError(t, err)

	start := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	_, err = repo.Create(ctx, 1, u1.ID, &demoV1.ApplyLeaveRequest{
		LeaveType: demoV1.LeaveType_ANNUAL,
		Reason:    "alice trip",
	}, start, start, 1)
	require.NoError(t, err)
	_, err = repo.Create(ctx, 1, u2.ID, &demoV1.ApplyLeaveRequest{
		LeaveType: demoV1.LeaveType_PERSONAL,
		Reason:    "bob errand",
	}, start, start, 1)
	require.NoError(t, err)
	// Another tenant row should never appear in tenant 1 list
	_, err = repo.Create(ctx, 2, u1.ID, &demoV1.ApplyLeaveRequest{
		LeaveType: demoV1.LeaveType_ANNUAL,
		Reason:    "other tenant",
	}, start, start, 1)
	require.NoError(t, err)

	// List all for tenant 1
	items, total, err := repo.List(ctx, 1, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), total)
	require.Len(t, items, 2)

	// Filter by applicantName matching nickname (contains)
	items, total, err = repo.List(ctx, 1, &paginationV1.PagingRequest{
		Page:          trans.Ptr(uint32(1)),
		PageSize:      trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"applicantName":"Wonder"}`},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	require.Equal(t, u1.ID, items[0].GetCreatedBy())

	// Filter by applicantName matching zero users -> explicit empty list
	items, total, err = repo.List(ctx, 1, &paginationV1.PagingRequest{
		Page:          trans.Ptr(uint32(1)),
		PageSize:      trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"applicantName":"nobody_xyz"}`},
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), total)
	require.Empty(t, items)

	// takeQueryKey edge cases
	require.Equal(t, "", takeQueryKey(nil, "applicantName"))
	require.Equal(t, "", takeQueryKey(&paginationV1.PagingRequest{}, "applicantName"))
	require.Equal(t, "", takeQueryKey(&paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: "not-json"},
	}, "applicantName"))
	require.Equal(t, "", takeQueryKey(&paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"other":"v"}`},
	}, "applicantName"))
}
