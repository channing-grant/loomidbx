package schema

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	schemaSvc "loomidbx/backend/internal/services/schema"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/model"
)

// PostSchemaScanInput 对应 OpenAPI 中 /schema/scan 的请求体。
type PostSchemaScanInput struct {
	ConnectionID string                 `json:"connectionId" binding:"required"`
	Mode         string                 `json:"mode"`
	Filter       map[string]interface{} `json:"filter"`
}

// SchemaScanJobListResponse 为任务列表响应。
type SchemaScanJobListResponse struct {
	Items []model.SchemaScanJob `json:"items"`
	Total int64                 `json:"total"`
}

// SchemaSnapshotOverviewResponse 为 /schema/snapshots 的列表项。
type SchemaSnapshotOverviewResponse struct {
	SnapshotID       string                `json:"snapshotId"`
	ConnectionID     string                `json:"connectionId"`
	DatasourceType   model.DatasourceType  `json:"datasourceType"`
	CreatedAt        string                `json:"createdAt"`
	TablesCount      int                   `json:"tablesCount"`
	ColumnsCount     int                   `json:"columnsCount"`
	HasRelationships bool                  `json:"hasRelationships"`
}

// TableSummaryResponse 为 /schema/snapshots/{snapshotId}/tables 的表摘要。
type TableSummaryResponse struct {
	ID          string  `json:"id"`
	SchemaName  *string `json:"schemaName,omitempty"`
	TableName   string  `json:"tableName"`
	RowEstimate *int64  `json:"rowEstimate,omitempty"`
	Comment     *string `json:"comment,omitempty"`
}

// TableDetailResponse 为 /schema/tables/{tableId} 的返回结构。
type TableDetailResponse struct {
	ID                    string               `json:"id"`
	SnapshotID            string               `json:"snapshotId"`
	SchemaName            *string              `json:"schemaName,omitempty"`
	TableName             string               `json:"tableName"`
	RowEstimate           *int64               `json:"rowEstimate,omitempty"`
	Comment               *string              `json:"comment,omitempty"`
	Columns               []model.Column       `json:"columns"`
	CompositeConstraints  []model.Constraint   `json:"compositeConstraints"`
	Relationships         []model.Relationship `json:"relationships"`
}

// PostSchemaScan 处理 POST /api/v1/schema/scan。
// 行为：
//   - 若同一连接上已有 pending/running 任务，返回 409 + ErrorResponse + existingJob。
//   - 否则创建新的扫描任务，异步启动扫描并返回 202 + SchemaScanJob。
func PostSchemaScan(usecase *schemaSvc.ScanUsecase) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req PostSchemaScanInput
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
			return
		}

		userID, _ := middleware.GetUserID(c)
		in := schemaSvc.TriggerScanInput{
			ConnectionID: req.ConnectionID,
			RequestedBy:  userID,
			Mode:         model.SchemaScanMode(req.Mode),
			Filter:       req.Filter,
		}

		job, err := usecase.TriggerScan(c.Request.Context(), in)
		if err != nil {
			if conflict, ok := err.(*schemaSvc.ScanJobConflictError); ok && conflict.ExistingJob != nil {
				// 对齐 OpenAPI：409 时在 ErrorResponse 外额外附带 existingJob。
				payload := struct {
					ErrorResponse
					ExistingJob *model.SchemaScanJob `json:"existingJob"`
				}{
					ErrorResponse: NewErrorResponse(errcode.SchemaTimeout, "schema scan already running for this connection"),
					ExistingJob:   conflict.ExistingJob,
				}
				c.JSON(http.StatusConflict, payload)
				return
			}

			// 已知 errcode 直接映射为 400，其余视为内部错误。
			if err.Error() == errcode.ConnNotFound {
				resp := NewErrorResponse(errcode.ConnNotFound, "")
				c.JSON(http.StatusNotFound, resp)
				return
			}
			if err.Error() == errcode.SchemaUnsupportedDatasourceType {
				resp := NewErrorResponse(errcode.SchemaUnsupportedDatasourceType, "")
				c.JSON(http.StatusBadRequest, resp)
				return
			}

			response.InternalError(c)
			return
		}

		c.JSON(http.StatusAccepted, job)
	}
}

// GetSchemaScanJobs 处理 GET /api/v1/schema/scan/jobs。
// 支持按 connectionId 与 status 过滤，并提供分页。
func GetSchemaScanJobs(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		connectionID := c.Query("connectionId")
		statusStr := c.Query("status")
		var status model.SchemaScanStatus
		if statusStr != "" {
			status = model.SchemaScanStatus(statusStr)
		}

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
		if limit <= 0 {
			limit = 50
		}
		if limit > 200 {
			limit = 200
		}
		if offset < 0 {
			offset = 0
		}

		items, total, err := svc.ListScanJobs(c.Request.Context(), connectionID, status, limit, offset)
		if err != nil {
			response.InternalError(c)
			return
		}
		c.JSON(http.StatusOK, SchemaScanJobListResponse{
			Items: items,
			Total: total,
		})
	}
}

// GetSchemaScanJob 处理 GET /api/v1/schema/scan/jobs/{jobId}。
func GetSchemaScanJob(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		jobID := c.Param("jobId")
		job, err := svc.GetScanJobByID(c.Request.Context(), jobID)
		if err != nil {
			response.InternalError(c)
			return
		}
		if job == nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.JSON(http.StatusOK, job)
	}
}

// GetSchemaSnapshots 处理 GET /api/v1/schema/snapshots。
func GetSchemaSnapshots(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		connectionID := c.Query("connectionId")
		// 简化实现：目前不对 snapshots 做分页，返回全部记录。
		items, _, err := svc.ListSnapshots(c.Request.Context(), connectionID, 1000, 0)
		if err != nil {
			response.InternalError(c)
			return
		}
		out := make([]SchemaSnapshotOverviewResponse, len(items))
		for i, sn := range items {
			out[i] = SchemaSnapshotOverviewResponse{
				SnapshotID:       sn.ID,
				ConnectionID:     sn.ConnectionID,
				DatasourceType:   sn.DatasourceType,
				CreatedAt:        sn.CreatedAt.Format(time.RFC3339Nano),
				TablesCount:      sn.TablesCount,
				ColumnsCount:     sn.ColumnsCount,
				HasRelationships: sn.HasRelationships,
			}
		}
		c.JSON(http.StatusOK, gin.H{"items": out})
	}
}

// GetTablesInSnapshot 处理 GET /api/v1/schema/snapshots/{snapshotId}/tables。
func GetTablesInSnapshot(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		snapshotID := c.Param("snapshotId")
		search := c.Query("search")
		schema := c.Query("schema")
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
		if limit <= 0 {
			limit = 50
		}
		if limit > 200 {
			limit = 200
		}
		if offset < 0 {
			offset = 0
		}

		tables, total, err := svc.ListTablesInSnapshot(c.Request.Context(), snapshotID, search, schema, limit, offset)
		if err != nil {
			response.InternalError(c)
			return
		}
		out := make([]TableSummaryResponse, len(tables))
		for i, t := range tables {
			out[i] = TableSummaryResponse{
				ID:          t.ID,
				SchemaName:  t.SchemaName,
				TableName:   t.TableName,
				RowEstimate: t.RowEstimate,
				Comment:     t.Comment,
			}
		}
		// 当前阶段未实现权限裁剪，permissionLimited 固定为 false。
		c.JSON(http.StatusOK, gin.H{
			"items":            out,
			"total":            total,
			"permissionLimited": false,
		})
	}
}

// GetTableDetail 处理 GET /api/v1/schema/tables/{tableId}。
func GetTableDetail(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		tableID := c.Param("tableId")
		detail, err := svc.GetTableDetail(c.Request.Context(), tableID)
		if err != nil {
			response.InternalError(c)
			return
		}
		if detail == nil {
			c.Status(http.StatusNotFound)
			return
		}
		resp := TableDetailResponse{
			ID:                   detail.Table.ID,
			SnapshotID:           detail.Table.SnapshotID,
			SchemaName:           detail.Table.SchemaName,
			TableName:            detail.Table.TableName,
			RowEstimate:          detail.Table.RowEstimate,
			Comment:              detail.Table.Comment,
			Columns:              detail.Columns,
			CompositeConstraints: detail.Constraints,
			Relationships:        detail.Relationships,
		}
		c.JSON(http.StatusOK, resp)
	}
}

