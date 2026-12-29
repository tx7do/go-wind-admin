package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// TestPlanModuleRepoSqlite_CustomModuleCodeRoundTrip 自定义业务模块码（ERP）的
// 读写 round-trip：创建后 Get/List 原样透传（不坍缩为 UNSPECIFIED），module_code
// 列优先于旧枚举列，自定义码不写 legacy 枚举列；只给内置枚举时 module_code 同步
// 双写枚举名。白名单集合按生效 code 返回（issue #29）。
func TestPlanModuleRepoSqlite_CustomModuleCodeRoundTrip(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newPlanModuleRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	parent, err := entClient.Client().Plan.Create().
		SetNillableName(trans.Ptr("sqlite_pm_custom_code")).
		Save(ctx)
	require.NoError(t, err)

	require.NoError(t, repo.Create(ctx, &identityV1.CreatePlanModuleRequest{
		Data: &identityV1.PlanModule{
			PlanId:     &parent.ID,
			ModuleCode: trans.Ptr("ERP"),
		},
	}))

	rows, err := entClient.Client().PlanModule.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.NotNil(t, rows[0].ModuleCode)
	require.Equal(t, "ERP", *rows[0].ModuleCode)
	require.Nil(t, rows[0].Module, "自定义码不写内置枚举列")

	got, err := repo.Get(ctx, &identityV1.GetPlanModuleRequest{
		QueryBy: &identityV1.GetPlanModuleRequest_Id{Id: rows[0].ID},
	})
	require.NoError(t, err)
	require.NotNil(t, got.ModuleCode)
	require.Equal(t, "ERP", *got.ModuleCode)
	require.Nil(t, got.Module, "自定义码读侧枚举留空（不坍缩为 UNSPECIFIED 非空值）")

	listed, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listed.Items, 1)
	require.NotNil(t, listed.Items[0].ModuleCode)
	require.Equal(t, "ERP", *listed.Items[0].ModuleCode)

	codes, err := repo.ListModuleCodesByPlanId(ctx, parent.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]bool{"ERP": true}, codes)

	// 枚举兜底写入：module_code 同步双写枚举名，白名单集合同时反映
	require.NoError(t, repo.Create(ctx, &identityV1.CreatePlanModuleRequest{
		Data: &identityV1.PlanModule{PlanId: &parent.ID, Module: identityV1.Module_DASHBOARD.Enum()},
	}))
	codes, err = repo.ListModuleCodesByPlanId(ctx, parent.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]bool{"ERP": true, "DASHBOARD": true}, codes)
}
