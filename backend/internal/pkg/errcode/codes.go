// Package errcode 定义机器可读错误码及英文映射（messages.go）。
// 分段：STARTUP（启动）、STORAGE（存储/迁移）、API（请求）。
package errcode

const (
	///////////////////////
	// 启动与基础设施类错误（STARTUP）。
	///////////////////////

	// StartupPortInUse 表示配置的服务器端口已被占用。
	StartupPortInUse = "STARTUP_PORT_IN_USE"

	// StartupConfigLoadFail 表示运行时配置加载失败。
	StartupConfigLoadFail = "STARTUP_CONFIG_LOAD_FAILED"

	///////////////////////
	// 存储与迁移类错误。
	///////////////////////

	// StorageInitFailed 表示存储初始化失败。
	StorageInitFailed = "STORAGE_INIT_FAILED"

	// StorageMigrationFailed 表示数据库迁移失败。
	StorageMigrationFailed = "STORAGE_MIGRATION_FAILED"

	///////////////////////
	// API 与请求类错误。
	///////////////////////

	// APIBadRequest 表示客户端请求体或参数无效。
	APIBadRequest = "API_BAD_REQUEST"

	// APIInternal 表示未分类的服务端内部错误。
	APIInternal = "API_INTERNAL_ERROR"

	// APINotImplement 表示接口或操作未实现。
	APINotImplement = "API_NOT_IMPLEMENTED"

	///////////////////////
	// 认证与会话
	///////////////////////

	// AuthInvalidCredentials 表示用户名或密码错误。
	AuthInvalidCredentials = "AUTH_INVALID_CREDENTIALS"

	// AuthRateLimitExceeded 表示登录失败次数超限，需等待后重试。
	AuthRateLimitExceeded = "AUTH_RATE_LIMIT_EXCEEDED"

	// AuthSessionExpired 表示会话已过期或不存在。
	AuthSessionExpired = "AUTH_SESSION_EXPIRED"

	// AuthUnauthorized 表示未提供有效会话或令牌。
	AuthUnauthorized = "AUTH_UNAUTHORIZED"

	///////////////////////
	// 环境与连接
	///////////////////////

	// EnvNameConflict 表示环境名称与已有环境重复。
	EnvNameConflict = "ENV_NAME_CONFLICT"

	// EnvNotFound 表示指定环境不存在。
	EnvNotFound = "ENV_NOT_FOUND"

	// ConnNotFound 表示指定连接不存在。
	ConnNotFound = "CONN_NOT_FOUND"

	// ConnTestFailed 表示连接测试失败（可理解信息，不暴露敏感数据）。
	ConnTestFailed = "CONN_TEST_FAILED"

	///////////////////////
	// 配置库切换与迁移
	///////////////////////

	// ConfigStoreSwitchFailed 表示配置库切换失败。
	ConfigStoreSwitchFailed = "CONFIG_STORE_SWITCH_FAILED"

	// ConfigStoreMigrationFailed 表示配置库迁移失败。
	ConfigStoreMigrationFailed = "CONFIG_STORE_MIGRATION_FAILED"
)
