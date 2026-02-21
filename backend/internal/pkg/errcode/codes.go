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
)
