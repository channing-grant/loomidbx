// Package handlers 的 environment_handler 实现 GET/POST /environments、GET/PUT/DELETE /environments/{id}。

package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/environments"
	"loomidbx/backend/internal/pkg/errcode"
)

const defaultPageSize = 20
const maxPageSize = 100

// EnvironmentListResponse 列表响应（openapi EnvironmentListPayload）。
type EnvironmentListResponse struct {
	Data  []environments.Payload `json:"data"`
	Total int64                  `json:"total"`
}

// EnvironmentInput 创建/更新请求体。
type EnvironmentInput struct {
	Name string `json:"name" binding:"required"`
}

// GetEnvironments 处理 GET /api/v1/environments；分页，需认证。
func GetEnvironments(svc *environments.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(defaultPageSize)))
		if page < 1 {
			page = 1
		}
		if pageSize < 1 || pageSize > maxPageSize {
			pageSize = defaultPageSize
		}
		userID, _ := middleware.GetUserID(c)
		var uid *string
		if userID != "" {
			uid = &userID
		}
		list, total, err := svc.ListPaginated(c.Request.Context(), page, pageSize)
		if err != nil {
			response.InternalError(c)
			return
		}
		_ = uid
		c.JSON(http.StatusOK, EnvironmentListResponse{Data: list, Total: total})
	}
}

// PostEnvironments 处理 POST /api/v1/environments；名称唯一，冲突 409。
func PostEnvironments(svc *environments.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req EnvironmentInput
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
			return
		}
		requestID, _ := c.Get("request_id")
		reqIDStr, _ := requestID.(string)
		userID, _ := middleware.GetUserID(c)
		var uid *string
		if userID != "" {
			uid = &userID
		}
		created, err := svc.Create(c.Request.Context(), req.Name, reqIDStr, uid)
		if err != nil {
			if err.Error() == errcode.EnvNameConflict {
				response.ErrorByCode(c, http.StatusConflict, errcode.EnvNameConflict)
				return
			}
			response.InternalError(c)
			return
		}
		response.Success(c, http.StatusCreated, created)
	}
}

// GetEnvironmentByID 处理 GET /api/v1/environments/:id。
func GetEnvironmentByID(svc *environments.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		env, err := svc.GetByID(c.Request.Context(), id)
		if err != nil {
			response.InternalError(c)
			return
		}
		if env == nil {
			response.ErrorByCode(c, http.StatusNotFound, errcode.EnvNotFound)
			return
		}
		response.Success(c, http.StatusOK, env)
	}
}

// PutEnvironment 处理 PUT /api/v1/environments/:id；名称不可与其它环境重名。
func PutEnvironment(svc *environments.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req EnvironmentInput
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
			return
		}
		requestID, _ := c.Get("request_id")
		reqIDStr, _ := requestID.(string)
		userID, _ := middleware.GetUserID(c)
		var uid *string
		if userID != "" {
			uid = &userID
		}
		updated, err := svc.Update(c.Request.Context(), id, req.Name, reqIDStr, uid)
		if err != nil {
			if err.Error() == errcode.EnvNotFound {
				response.ErrorByCode(c, http.StatusNotFound, errcode.EnvNotFound)
				return
			}
			if err.Error() == errcode.EnvNameConflict {
				response.ErrorByCode(c, http.StatusConflict, errcode.EnvNameConflict)
				return
			}
			response.InternalError(c)
			return
		}
		response.Success(c, http.StatusOK, updated)
	}
}

// DeleteEnvironment 处理 DELETE /api/v1/environments/:id；硬删除，级联删除其下连接。
func DeleteEnvironment(svc *environments.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		requestID, _ := c.Get("request_id")
		reqIDStr, _ := requestID.(string)
		userID, _ := middleware.GetUserID(c)
		var uid *string
		if userID != "" {
			uid = &userID
		}
		err := svc.Delete(c.Request.Context(), id, reqIDStr, uid)
		if err != nil {
			if err.Error() == errcode.EnvNotFound {
				response.ErrorByCode(c, http.StatusNotFound, errcode.EnvNotFound)
				return
			}
			response.InternalError(c)
			return
		}
		c.Status(http.StatusNoContent)
	}
}
