package data

import (
	"strings"

	identityV1 "go-wind-admin/api/gen/go/identity/service/v1"
)

// EffectiveModuleCode resolves the effective module code of a stored row: the
// explicit module_code column wins; legacy rows fall back to the built-in
// enum column value.
func EffectiveModuleCode(code *string, legacy string) string {
	if code != nil {
		if trimmed := strings.TrimSpace(*code); trimmed != "" {
			return trimmed
		}
	}
	return strings.TrimSpace(legacy)
}

// RequestModuleCode resolves the effective module code a write request
// carries: an explicit module_code string wins; otherwise the built-in enum
// maps to its name. Empty means "no module specified".
func RequestModuleCode(code *string, module *identityV1.Module) string {
	if code != nil {
		if trimmed := strings.TrimSpace(*code); trimmed != "" {
			return trimmed
		}
	}
	if module != nil && *module != identityV1.Module_MODULE_UNSPECIFIED {
		if name, ok := identityV1.Module_name[int32(*module)]; ok {
			return name
		}
	}
	return ""
}

// BuiltinModuleValue reports whether code names a built-in module and returns
// its proto enum value.
func BuiltinModuleValue(code string) (identityV1.Module, bool) {
	if v, ok := identityV1.Module_value[code]; ok && v != int32(identityV1.Module_MODULE_UNSPECIFIED) {
		return identityV1.Module(v), true
	}
	return identityV1.Module_MODULE_UNSPECIFIED, false
}
