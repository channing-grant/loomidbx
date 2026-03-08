package errcode

// messages 为错误码与人类可读文案的映射表。
// messages 为错误码与 i18n key 的英文默认文案；i18n 可按 key 覆盖。
var messages = map[string]string{
	StartupPortInUse:       "Port already in use",
	StartupConfigLoadFail:  "Failed to load config",
	StorageInitFailed:      "Failed to initialize storage",
	StorageMigrationFailed: "Database migration failed",
	APIBadRequest:          "Bad request",
	APIInternal:            "Internal server error",
	APINotImplement:        "Not implemented",

	AuthInvalidCredentials: "Invalid username or password",
	AuthRateLimitExceeded:  "Too many failed attempts; try again later",
	AuthSessionExpired:     "Session expired or invalid",
	AuthUnauthorized:       "Unauthorized",

	EnvNameConflict: "Environment name already exists",
	EnvNotFound:     "Environment not found",
	ConnNotFound:    "Connection not found",
	ConnTestFailed:  "Connection test failed",

	SchemaConnectionFailed:           "Connection failed while scanning schema",
	SchemaTimeout:                    "Schema scan timed out",
	SchemaPermissionDenied:           "Permission denied for schema scan",
	SchemaUnsupportedDatasourceType:  "Unsupported datasource type",
	SchemaPersistenceFailed:          "Failed to persist schema snapshot",
	SchemaSnapshotNotFound:           "Schema snapshot not found",
	SchemaRelationshipNotFound:       "Schema relationship not found",
	SchemaRelationshipNotEditable:   "Cannot modify or delete auto-detected relationship; only user-added relationships can be edited",

	ConfigStoreSwitchFailed:    "Config store switch failed",
	ConfigStoreMigrationFailed: "Config store migration failed",
}

// Message 根据机器可读错误码返回人类可读文案。
//
// 输入：
//   - code: 为机器可读错误码。
//
// 输出：
//   - 映射后的文案，未注册的 code 返回 "Unknown error"。
func Message(code string) string {
	if msg, ok := messages[code]; ok {
		return msg
	}
	return "Unknown error"
}
