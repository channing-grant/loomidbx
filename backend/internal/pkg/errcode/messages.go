package errcode

// messages 为错误码与人类可读文案的映射表。
var messages = map[string]string{
	StartupPortInUse:       "Port already in use",
	StartupConfigLoadFail:  "Failed to load config",
	StorageInitFailed:      "Failed to initialize storage",
	StorageMigrationFailed: "Database migration failed",
	APIBadRequest:          "Bad request",
	APIInternal:            "Internal server error",
	APINotImplement:        "Not implemented",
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
