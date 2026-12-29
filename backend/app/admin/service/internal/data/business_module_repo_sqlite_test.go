package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	entCrud "github.com/tx7do/go-crud/entgo"

	"go-wind-admin/app/admin/service/internal/data/ent"
	"go-wind-admin/app/admin/service/internal/data/ent/businessmodule"
	"go-wind-admin/app/admin/service/internal/data/enttest"
	"go-wind-admin/pkg/constants"
)

func TestPlanModuleRepoSqlite_BusinessModulesSeedAndList(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := NewPlanModuleRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// Initially empty
	items, err := repo.ListBusinessModules(ctx)
	require.NoError(t, err)
	require.Empty(t, items)

	// Seed defaults
	require.NoError(t, repo.SeedDefaultBusinessModules(ctx))

	items, err = repo.ListBusinessModules(ctx)
	require.NoError(t, err)
	require.Len(t, items, len(constants.DefaultBusinessModules))

	// Ordered by sort_order ASC, id ASC
	for i := 1; i < len(items); i++ {
		require.LessOrEqual(t, items[i-1].GetSort(), items[i].GetSort())
	}

	// Admin rename on an existing row must survive re-seed (fill-missing semantics)
	firstCode := items[0].GetCode()
	_, err = entClient.Client().BusinessModule.Update().
		Where(businessmodule.CodeEQ(firstCode)).
		SetName("Custom Renamed").
		Save(ctx)
	require.NoError(t, err)

	// Delete one row and re-seed: deleted row restored, renamed row preserved
	secondCode := items[1].GetCode()
	_, err = entClient.Client().BusinessModule.Delete().
		Where(businessmodule.CodeEQ(secondCode)).
		Exec(ctx)
	require.NoError(t, err)

	require.NoError(t, repo.SeedDefaultBusinessModules(ctx))

	after, err := repo.ListBusinessModules(ctx)
	require.NoError(t, err)
	require.Len(t, after, len(constants.DefaultBusinessModules))

	byCode := map[string]string{}
	for _, m := range after {
		byCode[m.GetCode()] = m.GetName()
	}
	require.Equal(t, "Custom Renamed", byCode[firstCode])
	_, restored := byCode[secondCode]
	require.True(t, restored)
	require.NotNil(t, entClient.Client())
	_ = (*entCrud.EntClient[*ent.Client])(nil)
}
