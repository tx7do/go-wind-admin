package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-admin/app/admin/service/internal/data/enttest"
)

func TestRepoConstructorsAndNilGuards(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	ctx := enttest.NewSystemContext(context.Background())

	permApiRepo := NewPermissionApiRepo(bctx, entClient)
	require.NotNil(t, permApiRepo)
	apiRepo := NewApiRepo(bctx, entClient, permApiRepo)
	require.NotNil(t, apiRepo)
	apiRepoNoBind := NewApiRepoWithoutBindings(bctx, entClient)
	require.NotNil(t, apiRepoNoBind)

	permMenuRepo := NewPermissionMenuRepo(bctx, entClient)
	require.NotNil(t, permMenuRepo)
	menuRepo := NewMenuRepo(bctx, entClient, permMenuRepo)
	require.NotNil(t, menuRepo)

	rolePermRepo := NewRolePermissionRepo(bctx, entClient)
	require.NotNil(t, rolePermRepo)
	roleFieldPermRepo := NewRoleFieldPermissionRepo(bctx, entClient)
	require.NotNil(t, roleFieldPermRepo)
	roleOrgUnitRepo := NewRoleOrgUnitRepo(bctx, entClient)
	require.NotNil(t, roleOrgUnitRepo)
	userOrgUnitRepo := NewUserOrgUnitRepo(bctx, entClient)
	require.NotNil(t, userOrgUnitRepo)

	permRepo := NewPermissionRepo(bctx, entClient, permApiRepo, permMenuRepo, rolePermRepo)
	require.NotNil(t, permRepo)
	roleMetaRepo := NewRoleMetadataRepo(bctx, entClient)
	require.NotNil(t, roleMetaRepo)
	roleRepo := NewRoleRepo(bctx, entClient, rolePermRepo, roleOrgUnitRepo, permRepo, roleMetaRepo, roleFieldPermRepo)
	require.NotNil(t, roleRepo)

	orgUnitRepo := NewOrgUnitRepo(bctx, entClient, userOrgUnitRepo, roleOrgUnitRepo)
	require.NotNil(t, orgUnitRepo)

	memRoleRepo := NewMembershipRoleRepo(bctx, entClient)
	memPosRepo := NewMembershipPositionRepo(bctx, entClient)
	memOrgRepo := NewMembershipOrgUnitRepo(bctx, entClient)
	memRepo := NewMembershipRepo(bctx, entClient, memRoleRepo, memPosRepo, memOrgRepo)
	require.NotNil(t, memRepo)

	userRoleRepo := NewUserRoleRepo(bctx, entClient)
	userPosRepo := NewUserPositionRepo(bctx, entClient)
	uRepo := NewUserRepo(bctx, entClient, userRoleRepo, userOrgUnitRepo, userPosRepo, memRepo)
	require.NotNil(t, uRepo)

	dashRepo := NewDashboardRepo(bctx, entClient)
	require.NotNil(t, dashRepo)
	biDashRepo := NewBiDashboardRepo(bctx, entClient)
	require.NotNil(t, biDashRepo)

	// Nil / empty-slice guard checks across repos
	_, err := orgUnitRepo.List(ctx, nil)
	require.Error(t, err)
	_, err = orgUnitRepo.Get(ctx, nil)
	require.Error(t, err)
	require.Error(t, orgUnitRepo.Create(ctx, nil))
	require.Error(t, orgUnitRepo.Update(ctx, nil))
	require.Error(t, orgUnitRepo.Delete(ctx, nil))

	_, err = apiRepo.List(ctx, nil)
	require.Error(t, err)
	_, err = apiRepo.Get(ctx, nil)
	require.Error(t, err)
	require.Error(t, apiRepo.Create(ctx, nil))
	require.Error(t, apiRepo.Update(ctx, nil))
	require.Error(t, apiRepo.Delete(ctx, nil))
	_, err = apiRepo.GetApiByEndpoint(ctx, "", "GET")
	require.Error(t, err)

	_, err = permRepo.List(ctx, nil, nil)
	require.Error(t, err)
	_, err = permRepo.Get(ctx, nil)
	require.Error(t, err)
	require.Error(t, permRepo.Create(ctx, nil))
	require.Error(t, permRepo.Update(ctx, nil))
	require.Error(t, permRepo.Delete(ctx, nil))

	_, err = roleRepo.List(ctx, nil)
	require.Error(t, err)
	_, err = roleRepo.Get(ctx, nil)
	require.Error(t, err)
	require.Error(t, roleRepo.Create(ctx, nil))
	require.Error(t, roleRepo.Update(ctx, nil))
	require.Error(t, roleRepo.Delete(ctx, nil))

	// Empty-slice idempotent deletes
	require.NoError(t, userOrgUnitRepo.CleanRelationsByUserIDs(ctx, nil, nil))
	require.NoError(t, userOrgUnitRepo.CleanRelationsByOrgUnitIDs(ctx, nil, nil))
	require.NoError(t, permApiRepo.DeleteByEndpoints(ctx, entClient.Client(), "", ""))
	require.NoError(t, permApiRepo.DeleteByPermissionIDsOnClient(ctx, entClient.Client(), nil))
	require.NoError(t, permMenuRepo.DeleteByFullPaths(ctx, entClient.Client(), nil))
	require.NoError(t, permMenuRepo.DeleteByPermissionIDsOnClient(ctx, entClient.Client(), nil))
}
