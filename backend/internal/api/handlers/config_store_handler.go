// Package handlers 的 config_store_handler 实现 POST /config-store/switch（配置库切换与可选迁移）。

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/errcode"
)

// ConfigStoreSwitchRequest 请求体（openapi）。
type ConfigStoreSwitchRequest struct {
	Driver     string `json:"driver" binding:"required"`
	DSNOrPath  string `json:"dsn_or_path"`
	Migrate    bool   `json:"migrate"`
}

// ConfigStoreSwitchResponse 响应体（openapi + restart_required）。
type ConfigStoreSwitchResponse struct {
	Data struct {
		Switched        bool `json:"switched"`
		Migrated        bool `json:"migrated"`
		RestartRequired bool `json:"restart_required"`
	} `json:"data"`
}

// ConfigStoreSwitch 处理 POST /api/v1/config-store/switch；需认证。仅支持 driver=sqlite；切换后需重启生效。
// migrationsDir 为迁移脚本目录（如 "migrations"），用于目标库首次打开时执行 schema 迁移。
func ConfigStoreSwitch(store dbstore.Store, configPath, migrationsDir string, recorder audit.Recorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req ConfigStoreSwitchRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
			return
		}
		if req.Driver != "sqlite" {
			response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
			return
		}
		path := req.DSNOrPath
		if path == "" {
			response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
			return
		}
		ctx := c.Request.Context()
		userID, _ := middleware.GetUserID(c)
		var uid *string
		if userID != "" {
			uid = &userID
		}

		if req.Migrate {
			if recorder != nil {
				recorder.Record(ctx, audit.Event{
					Type:    audit.CONFIG_STORE_MIGRATION_START,
					Module:  "dbstore",
					Result:  "success",
					Message: "config store migration started",
					UserID:  uid,
				})
			}
		}

		target, err := dbstore.OpenSQLite(path)
		if err != nil {
			if req.Migrate && recorder != nil {
				recorder.Record(ctx, audit.Event{
					Type:      audit.CONFIG_STORE_MIGRATION_FAILED,
					Module:    "dbstore",
					Result:    "failed",
					ErrorCode: errcode.StorageInitFailed,
					Message:   "target store init failed",
					UserID:    uid,
				})
			}
			response.ErrorByCode(c, http.StatusBadRequest, errcode.StorageInitFailed)
			return
		}
		defer target.Close()

		// 确保目标库 schema 已应用（含 source/migrated_at 等），便于迁移写入
		if migrationsDir != "" {
			migrator := dbstore.NewMigrator(nil, nil)
			if err := migrator.RunWithPath(ctx, path, migrationsDir); err != nil {
				if req.Migrate && recorder != nil {
					recorder.Record(ctx, audit.Event{
						Type:      audit.CONFIG_STORE_MIGRATION_FAILED,
						Module:    "dbstore",
						Result:    "failed",
						ErrorCode: errcode.StorageMigrationFailed,
						Message:   "target schema migration failed",
						UserID:    uid,
					})
				}
				response.ErrorByCode(c, http.StatusInternalServerError, errcode.StorageMigrationFailed)
				return
			}
		}

		if req.Migrate {
			if err := dbstore.MigrateEnvironmentsAndConnections(ctx, store, target); err != nil {
				if recorder != nil {
					recorder.Record(ctx, audit.Event{
						Type:      audit.CONFIG_STORE_MIGRATION_FAILED,
						Module:    "dbstore",
						Result:    "failed",
						ErrorCode: errcode.StorageMigrationFailed,
						Message:   "data migration failed",
						UserID:    uid,
					})
				}
				response.ErrorByCode(c, http.StatusInternalServerError, errcode.StorageMigrationFailed)
				return
			}
			if recorder != nil {
				recorder.Record(ctx, audit.Event{
					Type:    audit.CONFIG_STORE_MIGRATION_SUCCESS,
					Module:  "dbstore",
					Result:  "success",
					Message: "config store migration completed",
					UserID:  uid,
				})
			}
		}

		cfg, err := config.Load(configPath)
		if err != nil {
			response.ErrorByCode(c, http.StatusInternalServerError, errcode.StartupConfigLoadFail)
			return
		}
		cfg.Storage.Driver = req.Driver
		cfg.Storage.DSNOrPath = path
		if err := config.SaveToPath(configPath, cfg); err != nil {
			response.ErrorByCode(c, http.StatusInternalServerError, errcode.StorageInitFailed)
			return
		}

		if recorder != nil {
			recorder.Record(ctx, audit.Event{
				Type:    audit.CONFIG_STORE_SWITCH,
				Module:  "dbstore",
				Result:  "success",
				Message: "config store switched; restart required",
				UserID:  uid,
			})
		}

		var payload ConfigStoreSwitchResponse
		payload.Data.Switched = true
		payload.Data.Migrated = req.Migrate
		payload.Data.RestartRequired = true
		c.JSON(http.StatusOK, payload)
	}
}
