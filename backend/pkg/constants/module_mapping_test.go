package constants

import (
	"testing"

	"github.com/stretchr/testify/assert"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
)

// TestServiceTagToBusinessModuleExactMapping 钉死服务 tag → 业务模块映射表的
// 全量内容。该表驱动 sys_apis.business_module 回填，是租户套餐模块白名单
// （模块白名单过滤）的判定来源：任何一个条目漂移都会导致对应服务的 API
// 在租户侧被误放行或误拒绝，因此任何改动都必须是有意识的、显式更新本测试的改动。
func TestServiceTagToBusinessModuleExactMapping(t *testing.T) {
	expected := map[string]identityV1.Module{
		"AdminPortalService":    identityV1.Module_DASHBOARD,
		"DashboardService":      identityV1.Module_DASHBOARD,
		"AuthenticationService": identityV1.Module_DASHBOARD,

		"UserService":        identityV1.Module_OPM,
		"OrgUnitService":     identityV1.Module_OPM,
		"PositionService":    identityV1.Module_OPM,
		"UserProfileService": identityV1.Module_OPM,
		"RoleService":        identityV1.Module_OPM,

		"MenuService":            identityV1.Module_PERMISSION,
		"ApiService":             identityV1.Module_PERMISSION,
		"PermissionService":      identityV1.Module_PERMISSION,
		"PermissionGroupService": identityV1.Module_PERMISSION,

		"DictTypeService":      identityV1.Module_DICT,
		"DictEntryService":     identityV1.Module_DICT,
		"LanguageService":      identityV1.Module_SYSTEM,
		"FileService":          identityV1.Module_FILE,
		"FileTransferService":  identityV1.Module_FILE,
		"TaskService":          identityV1.Module_TASK,
		"TaskMonitorService":   identityV1.Module_TASK,
		"MyTenantUsageService": identityV1.Module_TENANT,
		"LoginPolicyService":   identityV1.Module_SYSTEM,
		"ConfigService":        identityV1.Module_SYSTEM,
		"AccessKeyService":     identityV1.Module_SYSTEM,

		"AiProviderService":      identityV1.Module_AI,
		"AiConversationService":  identityV1.Module_AI,
		"AiMessageService":       identityV1.Module_AI,
		"AiChatService":          identityV1.Module_AI,
		"AiUsageLogService":      identityV1.Module_AI,
		"AiKnowledgeBaseService": identityV1.Module_AI,
		"AiQueryService":         identityV1.Module_AI,
		"AiAgentService":         identityV1.Module_AI,
		"AiContentService":       identityV1.Module_AI,

		"PrintTemplateService": identityV1.Module_PRINT,

		// 请假 demo（M4 示例业务）跟着 WORKFLOW 模块走套餐白名单。
		"WorkflowService":     identityV1.Module_WORKFLOW,
		"LeaveRequestService": identityV1.Module_WORKFLOW,

		"TenantService":    identityV1.Module_TENANT,
		"PlanService":      identityV1.Module_TENANT,
		"PlanQuotaService": identityV1.Module_TENANT,

		"ApiAuditLogService":         identityV1.Module_LOG,
		"LoginAuditLogService":       identityV1.Module_LOG,
		"OperationAuditLogService":   identityV1.Module_LOG,
		"DataAccessAuditLogService":  identityV1.Module_LOG,
		"PermissionAuditLogService":  identityV1.Module_LOG,
		"PolicyEvaluationLogService": identityV1.Module_LOG,
		"RedisCacheMonitorService":   identityV1.Module_LOG,
		"ServerMonitorService":       identityV1.Module_SYSTEM,
		"MonitorAlertService":        identityV1.Module_SYSTEM,
		// 渠道租户化（2026-12-06）：租户管理员自配 WEBHOOK/EXT 渠道，跟着站内信
		// 模块走套餐白名单（渠道是订阅的弹药库，与偏好服务同一口径）。
		"NotificationChannelService":  identityV1.Module_INTERNAL_MESSAGE,
		"NotificationService":         identityV1.Module_SYSTEM,
		"NotificationRuleService":     identityV1.Module_SYSTEM,
		"NotificationTemplateService": identityV1.Module_SYSTEM,
		"OnlineSessionService":        identityV1.Module_SYSTEM,

		"InternalMessageService":          identityV1.Module_INTERNAL_MESSAGE,
		"InternalMessageCategoryService":  identityV1.Module_INTERNAL_MESSAGE,
		"InternalMessageRecipientService": identityV1.Module_INTERNAL_MESSAGE,
		"NotificationPreferenceService":   identityV1.Module_INTERNAL_MESSAGE,
	}
	assert.Equal(t, expected, ServiceTagToBusinessModule,
		"ServiceTagToBusinessModule 内容漂移；如为有意变更请同步更新本测试")
}

// TestServiceTagToBusinessModuleReverseMapping 双向一致性：由正向映射推导
// 反向映射（模块 → 服务 tag 集合），必须与预期完全一致。防止只看正向表时
// 某模块的登记被悄悄增删。
func TestServiceTagToBusinessModuleReverseMapping(t *testing.T) {
	expected := map[identityV1.Module][]string{
		identityV1.Module_DASHBOARD:        {"AdminPortalService", "DashboardService", "AuthenticationService"},
		identityV1.Module_OPM:              {"UserService", "OrgUnitService", "PositionService", "UserProfileService", "RoleService"},
		identityV1.Module_PERMISSION:       {"MenuService", "ApiService", "PermissionService", "PermissionGroupService"},
		identityV1.Module_DICT:             {"DictTypeService", "DictEntryService"},
		identityV1.Module_SYSTEM:           {"LanguageService", "LoginPolicyService", "ConfigService", "AccessKeyService", "ServerMonitorService", "MonitorAlertService", "NotificationService", "NotificationRuleService", "NotificationTemplateService", "OnlineSessionService"},
		identityV1.Module_FILE:             {"FileService", "FileTransferService"},
		identityV1.Module_TASK:             {"TaskService", "TaskMonitorService"},
		identityV1.Module_TENANT:           {"TenantService", "PlanService", "PlanQuotaService", "MyTenantUsageService"},
		identityV1.Module_LOG:              {"ApiAuditLogService", "LoginAuditLogService", "OperationAuditLogService", "DataAccessAuditLogService", "PermissionAuditLogService", "PolicyEvaluationLogService", "RedisCacheMonitorService"},
		identityV1.Module_INTERNAL_MESSAGE: {"InternalMessageService", "InternalMessageCategoryService", "InternalMessageRecipientService", "NotificationPreferenceService", "NotificationChannelService"},
		identityV1.Module_AI:               {"AiProviderService", "AiConversationService", "AiMessageService", "AiChatService", "AiUsageLogService", "AiKnowledgeBaseService", "AiQueryService", "AiAgentService", "AiContentService"},
		identityV1.Module_PRINT:            {"PrintTemplateService"},
		identityV1.Module_WORKFLOW:         {"WorkflowService", "LeaveRequestService"},
	}

	actual := make(map[identityV1.Module][]string)
	for tag, module := range ServiceTagToBusinessModule {
		actual[module] = append(actual[module], tag)
	}
	assert.Len(t, actual, len(expected), "反向映射的模块数量与预期不符")
	for module, expectedTags := range expected {
		assert.Contains(t, actual, module, "模块 %v 应有登记的服务", module)
		assert.ElementsMatch(t, expectedTags, actual[module],
			"模块 %v 登记的服务集合与预期不符", module)
	}
}

// TestServiceTagToBusinessModuleValuesValid 映射值合法性：每个 tag 必须映射到
// 一个有定义且非 UNSPECIFIED 的模块。UNSPECIFIED 会让该服务的全部 API 被
// 租户白名单当作"不在任何白名单内"而拒绝（fail-closed），等于整块业务
// 对租户不可用——必须显式登记。
func TestServiceTagToBusinessModuleValuesValid(t *testing.T) {
	for tag, module := range ServiceTagToBusinessModule {
		assert.NotEmpty(t, tag, "映射键不允许为空串")
		name, defined := identityV1.Module_name[int32(module)]
		assert.True(t, defined, "tag %q 映射到未定义模块值 %d", tag, module)
		assert.NotEqual(t, "MODULE_UNSPECIFIED", name,
			"tag %q 映射到 UNSPECIFIED（等于未登记，租户侧将被 fail-closed 拒绝）", tag)
	}
}

// TestServiceTagToBusinessModuleCoversAllDefinedModules 覆盖完备性：每个已定义的
// 非 UNSPECIFIED 模块都必须有至少一个服务 tag 登记。模块枚举新增值而映射表
// 未同步登记，是租户白名单误伤整模块的典型来源，此测试让它当场暴露。
func TestServiceTagToBusinessModuleCoversAllDefinedModules(t *testing.T) {
	registered := make(map[identityV1.Module]bool)
	for _, module := range ServiceTagToBusinessModule {
		registered[module] = true
	}
	for value, name := range identityV1.Module_name {
		if name == "MODULE_UNSPECIFIED" {
			continue
		}
		assert.True(t, registered[identityV1.Module(value)],
			"模块 %s(%d) 已在枚举中定义但映射表无任何服务登记；若为新增模块请在 ServiceTagToBusinessModule 显式登记各服务", name, value)
	}
}
