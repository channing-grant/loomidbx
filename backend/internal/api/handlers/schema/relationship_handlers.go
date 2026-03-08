package schema

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/response"
	schemaSvc "loomidbx/backend/internal/services/schema"
	"loomidbx/backend/internal/pkg/errcode"
)

// GetRelationships 处理 GET /api/v1/schema/relationships。
// 支持 snapshotId 或 connectionId 查询；connectionId 时取该连接最新快照。
func GetRelationships(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		snapshotID := c.Query("snapshotId")
		connectionID := c.Query("connectionId")
		if snapshotID == "" && connectionID == "" {
			c.JSON(http.StatusBadRequest, NewErrorResponse(errcode.APIBadRequest, "snapshotId or connectionId is required"))
			return
		}
		items, _, err := svc.ListRelationships(c.Request.Context(), snapshotID, connectionID)
		if err != nil {
			response.InternalError(c)
			return
		}
		if items == nil {
			c.JSON(http.StatusNotFound, NewErrorResponse(errcode.SchemaSnapshotNotFound, ""))
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

// GetERGraph 处理 GET /api/v1/schema/graphs/er。
func GetERGraph(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		snapshotID := c.Query("snapshotId")
		connectionID := c.Query("connectionId")
		if snapshotID == "" && connectionID == "" {
			c.JSON(http.StatusBadRequest, NewErrorResponse(errcode.APIBadRequest, "snapshotId or connectionId is required"))
			return
		}
		graph, err := svc.GetERGraph(c.Request.Context(), snapshotID, connectionID)
		if err != nil {
			response.InternalError(c)
			return
		}
		if graph == nil {
			c.JSON(http.StatusNotFound, NewErrorResponse(errcode.SchemaSnapshotNotFound, ""))
			return
		}
		c.JSON(http.StatusOK, graph)
	}
}

// PostManualRelationshipInput 对应 OpenAPI 中 POST /schema/relationships/manual 的请求体。
type PostManualRelationshipInput struct {
	SnapshotID  string   `json:"snapshotId" binding:"required"`
	FromTableID string   `json:"fromTableId" binding:"required"`
	ToTableID   string   `json:"toTableId" binding:"required"`
	FromColumns []string `json:"fromColumns" binding:"required"`
	ToColumns   []string `json:"toColumns" binding:"required"`
	ViaTableID  *string  `json:"viaTableId,omitempty"`
}

// PostManualRelationship 处理 POST /api/v1/schema/relationships/manual。
func PostManualRelationship(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req PostManualRelationshipInput
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, NewErrorResponse(errcode.APIBadRequest, ""))
			return
		}
		rel, err := svc.CreateManualRelationship(c.Request.Context(), schemaSvc.CreateManualRelationshipInput{
			SnapshotID:  req.SnapshotID,
			FromTableID: req.FromTableID,
			ToTableID:   req.ToTableID,
			FromColumns: req.FromColumns,
			ToColumns:   req.ToColumns,
			ViaTableID:  req.ViaTableID,
		})
		if err != nil {
			response.InternalError(c)
			return
		}
		if rel == nil {
			c.JSON(http.StatusNotFound, NewErrorResponse(errcode.SchemaSnapshotNotFound, ""))
			return
		}
		c.JSON(http.StatusCreated, rel)
	}
}

// PutRelationshipInput 对应 OpenAPI 中 PUT /schema/relationships/{relationshipId} 的请求体。
type PutRelationshipInput struct {
	FromColumns []string `json:"fromColumns"`
	ToColumns   []string `json:"toColumns"`
	ViaTableID  *string  `json:"viaTableId,omitempty"`
}

// PutRelationship 处理 PUT /api/v1/schema/relationships/:relationshipId。
// 仅允许 source=user 的关系；自动识别的关系返回 403。
func PutRelationship(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		relationshipID := c.Param("relationshipId")
		if relationshipID == "" {
			c.JSON(http.StatusBadRequest, NewErrorResponse(errcode.APIBadRequest, ""))
			return
		}
		var req PutRelationshipInput
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, NewErrorResponse(errcode.APIBadRequest, ""))
			return
		}
		rel, err := svc.UpdateManualRelationship(c.Request.Context(), relationshipID, req.FromColumns, req.ToColumns, req.ViaTableID)
		if err != nil {
			if err.Error() == errcode.SchemaRelationshipNotEditable {
				c.JSON(http.StatusForbidden, NewErrorResponse(errcode.SchemaRelationshipNotEditable, ""))
				return
			}
			response.InternalError(c)
			return
		}
		if rel == nil {
			c.JSON(http.StatusNotFound, NewErrorResponse(errcode.SchemaRelationshipNotFound, ""))
			return
		}
		c.JSON(http.StatusOK, rel)
	}
}

// DeleteRelationship 处理 DELETE /api/v1/schema/relationships/:relationshipId。
// 仅允许 source=user 的关系；自动识别的关系返回 403。
func DeleteRelationship(svc *schemaSvc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		relationshipID := c.Param("relationshipId")
		if relationshipID == "" {
			c.JSON(http.StatusBadRequest, NewErrorResponse(errcode.APIBadRequest, ""))
			return
		}
		err := svc.DeleteManualRelationship(c.Request.Context(), relationshipID)
		if err != nil {
			if err.Error() == errcode.SchemaRelationshipNotEditable {
				c.JSON(http.StatusForbidden, NewErrorResponse(errcode.SchemaRelationshipNotEditable, ""))
				return
			}
			if err.Error() == errcode.SchemaRelationshipNotFound {
				c.JSON(http.StatusNotFound, NewErrorResponse(errcode.SchemaRelationshipNotFound, ""))
				return
			}
			response.InternalError(c)
			return
		}
		c.Status(http.StatusNoContent)
	}
}
