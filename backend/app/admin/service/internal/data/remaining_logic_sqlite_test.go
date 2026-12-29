package data

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	bLogger "github.com/tx7do/kratos-bootstrap/logger"

	"go-wind-admin/app/admin/service/internal/data/ent/notificationchannel"
	"go-wind-admin/app/admin/service/internal/data/enttest"
)

func TestValidateLoginPolicyValue_AllBranches(t *testing.T) {
	require.Error(t, ValidateLoginPolicyValue("IP", ""))
	require.NoError(t, ValidateLoginPolicyValue("IP", "192.168.1.1"))
	require.Error(t, ValidateLoginPolicyValue("IP", "not-an-ip"))
	require.NoError(t, ValidateLoginPolicyValue("IP", "10.0.0.0/8"))
	require.Error(t, ValidateLoginPolicyValue("IP", "10.0.0.0/99"))

	require.NoError(t, ValidateLoginPolicyValue("TIME", "09:00-18:00"))
	require.Error(t, ValidateLoginPolicyValue("TIME", "09:00"))
	require.Error(t, ValidateLoginPolicyValue("TIME", "bad-18:00"))
	require.Error(t, ValidateLoginPolicyValue("TIME", "09:00-09:00"))

	require.NoError(t, ValidateLoginPolicyValue("DEVICE", "macbook-pro"))
	require.Error(t, ValidateLoginPolicyValue("DEVICE", strings.Repeat("a", 129)))

	require.NoError(t, ValidateLoginPolicyValue("REGION", "CN"))
	require.Error(t, ValidateLoginPolicyValue("REGION", strings.Repeat("R", 33)))

	require.Error(t, ValidateLoginPolicyValue("UNKNOWN", "abc"))
}

func TestCaches_MfaTotpReplayAndVCodeThrottle(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())

	mfaCache := NewMfaChallengeCache(bctx, rdb)
	ctx := context.Background()
	require.True(t, mfaCache.TryAcquireUsedTotpCode(ctx, 1, "123456"))
	require.False(t, mfaCache.TryAcquireUsedTotpCode(ctx, 1, "123456"))
	require.True(t, mfaCache.TryAcquireUsedTotpCode(ctx, 1, "654321"))

	vcodeCache := NewVCodeCache(bctx, rdb)
	require.True(t, vcodeCache.Throttle("reset", "a@b.com", time.Minute))
	require.False(t, vcodeCache.Throttle("reset", "a@b.com", time.Minute))

	// Fail-open when Redis is unavailable
	_ = rdb.Close()
	require.True(t, mfaCache.TryAcquireUsedTotpCode(ctx, 1, "999999"))
	require.True(t, vcodeCache.Throttle("reset", "c@d.com", time.Minute))
}

func TestNotificationChannelRepo_SettingsAndSmsLookups(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	repo := NewNotificationChannelRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// Empty types / not found branches
	_, _, err := repo.GetFirstEnabledSettingsRaw(ctx, nil)
	require.Error(t, err)
	_, _, err = repo.GetFirstEnabledSettingsRaw(ctx, []string{"EMAIL"})
	require.Error(t, err)
	_, _, _, err = repo.GetSettingsRaw(ctx, 99999)
	require.Error(t, err)
	_, err = repo.GetFirstEnabledSmsChannel(ctx)
	require.Error(t, err)
	_, err = repo.GetDecryptedSmsAccount(ctx, 99999)
	require.Error(t, err)

	// Seed enabled EMAIL (settings raw) + enabled SMS channel
	emailRow, err := entClient.Client().NotificationChannel.Create().
		SetName("email-raw").
		SetType(notificationchannel.TypeEmail).
		SetStatus(notificationchannel.StatusOn).
		SetSettings(`{"host":"smtp.example.com"}`).
		Save(ctx)
	require.NoError(t, err)

	typeName, raw, enabled, err := repo.GetSettingsRaw(ctx, emailRow.ID)
	require.NoError(t, err)
	require.Equal(t, string(notificationchannel.TypeEmail), typeName)
	require.Equal(t, `{"host":"smtp.example.com"}`, raw)
	require.True(t, enabled)

	typeName, raw, err = repo.GetFirstEnabledSettingsRaw(ctx, []string{"EMAIL"})
	require.NoError(t, err)
	require.Equal(t, string(notificationchannel.TypeEmail), typeName)
	require.Equal(t, `{"host":"smtp.example.com"}`, raw)

	// Wrong type rejected by GetDecryptedSmsAccount
	_, err = repo.GetDecryptedSmsAccount(ctx, emailRow.ID)
	require.Error(t, err)

	smsRow, err := entClient.Client().NotificationChannel.Create().
		SetName("sms-primary").
		SetType(notificationchannel.TypeSms).
		SetStatus(notificationchannel.StatusOn).
		SetSmsProvider(notificationchannel.SmsProviderAliyun).
		SetSmsAccessKeyID("ak-1").
		SetSmsAccessSecret("plain-secret").
		SetSmsSignName("MySign").
		SetSmsTemplateCode("SMS_123").
		Save(ctx)
	require.NoError(t, err)

	sms1, err := repo.GetFirstEnabledSmsChannel(ctx)
	require.NoError(t, err)
	require.Equal(t, smsRow.ID, sms1.ID)
	require.Equal(t, "ak-1", sms1.AccessKeyID)
	require.Equal(t, "plain-secret", sms1.AccessSecret)

	sms2, err := repo.GetDecryptedSmsAccount(ctx, smsRow.ID)
	require.NoError(t, err)
	require.Equal(t, smsRow.ID, sms2.ID)
	require.Equal(t, "MySign", sms2.SignName)
}

func TestRemainingZeroPctRepoHelpers(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Project: "test", AppId: "admin"}, &conf.Bootstrap{}, bLogger.NopLogger())
	ctx := enttest.NewSystemContext(context.Background())

	// ScriptRepo Count & IsExist
	scriptRepo := NewScriptRepo(bctx, entClient)
	scnt, err := scriptRepo.Count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, int64(0), scnt.GetCount())
	sexist, err := scriptRepo.IsExist(ctx, 99999)
	require.NoError(t, err)
	require.False(t, sexist)

	// PlanModuleRepo IsExist
	pmRepo := NewPlanModuleRepo(bctx, entClient)
	pmExist, err := pmRepo.IsExist(ctx, 99999)
	require.NoError(t, err)
	require.False(t, pmExist)

	// PrintTemplateRepo CountByTenant
	ptRepo := NewPrintTemplateRepo(bctx, entClient)
	ptCnt, err := ptRepo.CountByTenant(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, int64(0), ptCnt)

	// AiMessageRepo Count
	amRepo := NewAiMessageRepo(bctx, entClient)
	amCnt, err := amRepo.Count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, int64(0), amCnt.GetCount())

	// NotificationRuleRepo GetForDispatch (not found -> 404)
	nrRepo := NewNotificationRuleRepo(bctx, entClient)
	_, err = nrRepo.GetForDispatch(ctx, 99999)
	require.Error(t, err)

	// UserOrgUnitRepo / UserPositionRepo CleanRelationsBy*
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	uouRepo := NewUserOrgUnitRepo(bctx, entClient)
	require.NoError(t, uouRepo.CleanRelationsByOrgUnitID(ctx, tx, 999))
	upRepo := NewUserPositionRepo(bctx, entClient)
	require.NoError(t, upRepo.CleanRelationsByPositionID(ctx, tx, 999))
	require.NoError(t, tx.Commit())

	// serverMonitorRepo u64Ptr helper
	require.Equal(t, int64(7), *u64Ptr(7))
}
