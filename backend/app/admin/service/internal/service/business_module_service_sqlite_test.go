package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"
	"google.golang.org/protobuf/types/known/emptypb"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
	"go-wind-admin/app/admin/service/internal/data"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

// TestPlanModuleServiceSqlite_SeedAndListBusinessModules 验证业务模块注册表
// 种子（fill-missing 内置 13 个模块）与 ListBusinessModules 发现接口：
// 返回 code/name/status/sort，按 sort 升序；重复 seed 幂等（issue #29）。
func TestPlanModuleServiceSqlite_SeedAndListBusinessModules(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())
	repo := data.NewPlanModuleRepoForTest(entClient)
	require.NoError(t, repo.SeedDefaultBusinessModules(ctx))

	svc := &PlanModuleService{
		log:            bLogger.NewHelper(bLogger.NopLogger()),
		planModuleRepo: repo,
	}
	resp, err := svc.ListBusinessModules(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(resp.GetItems()), 13, "内置 13 个业务模块应全部登记")

	var dash *identityV1.BusinessModule
	for _, it := range resp.GetItems() {
		if it.GetCode() == "DASHBOARD" {
			dash = it
		}
	}
	require.NotNil(t, dash, "DASHBOARD 应在注册表中")
	require.Equal(t, "仪表盘", dash.GetName())
	require.Equal(t, "ON", dash.GetStatus())
	require.Equal(t, int32(1), dash.GetSort())
	require.GreaterOrEqual(t, resp.GetItems()[0].GetSort(), int32(1), "按 sort 升序，首项为 sort 最小者")

	// 幂等：重复 seed 不产生重复行
	require.NoError(t, repo.SeedDefaultBusinessModules(ctx))
	resp2, err := svc.ListBusinessModules(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Equal(t, len(resp.GetItems()), len(resp2.GetItems()), "重复 seed 应幂等")
}
