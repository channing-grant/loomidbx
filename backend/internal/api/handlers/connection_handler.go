// Package handlers 的 connection_handler 实现 GET/POST /connections、GET/PUT/DELETE /connections/{id}。
// 可选 environment_id、分页，POST 校验 environment_id 存在

package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/connections"
	"loomidbx/backend/internal/pkg/errcode"
)

// ConnectionListResponse 列表响应（openapi ConnectionListPayload）。
type ConnectionListResponse struct {
	Data  []connections.Payload `json:"data"`
	Total int64                 `json:"total"`
}

// ConnectionCreateInput 创建连接请求体（openapi ConnectionInput）。
type ConnectionCreateInput struct {
	EnvironmentID string `json:"environment_id" binding:"required"`
	Name          string `json:"name" binding:"required"`
	Driver        string `json:"driver" binding:"required"`
	Host          string `json:"host" binding:"required"`
	Port          int    `json:"port" binding:"required,min=1,max=65535"`
	Username      string `json:"username" binding:"required"`
	Password      string `json:"password" binding:"required"`
	Database      string `json:"database" binding:"required"`
}

// ConnectionUpdateInput 更新连接请求体；Password 为空表示保留原凭证。
type ConnectionUpdateInput struct {
	Name     string `json:"name"`
	Driver   string `json:"driver"`
	Host     string `json:"host"`
	Port     int    `json:"port" binding:"omitempty,min=1,max=65535"`
	Username string `json:"username"`
	Password string `json:"password"` // 空则保留
	Database string `json:"database" binding:"required"`
}

// ConnectionTestBodyInput 可选请求体（openapi POST /connections/{id}/test）；若提供则用其测试，否则用已存储连接。
type ConnectionTestBodyInput struct {
	Driver   string `json:"driver"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Database string `json:"database"`
}

// ConnectionTestDraftInput 新建连接前的测试请求体；所有字段必填。
type ConnectionTestDraftInput struct {
	Driver   string `json:"driver" binding:"required"`
	Host     string `json:"host" binding:"required"`
	Port     int    `json:"port" binding:"required,min=1,max=65535"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Database string `json:"database" binding:"required"`
}

// GetConnections 处理 GET /api/v1/connections；可选 environment_id，分页。
func GetConnections(svc *connections.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		environmentID := c.Query("environment_id")
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(defaultPageSize)))
		if page < 1 {
			page = 1
		}
		if pageSize < 1 || pageSize > maxPageSize {
			pageSize = defaultPageSize
		}
		list, total, err := svc.ListPaginated(c.Request.Context(), environmentID, page, pageSize)
		if err != nil {
			response.InternalError(c)
			return
		}
		c.JSON(http.StatusOK, ConnectionListResponse{Data: list, Total: total})
	}
}

// PostConnections 处理 POST /api/v1/connections；校验 environment_id 存在。
func PostConnections(svc *connections.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req ConnectionCreateInput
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
		created, err := svc.Create(c.Request.Context(), connections.CreateInput{
			EnvironmentID: req.EnvironmentID,
			Name:          req.Name,
			Driver:        req.Driver,
			Host:          req.Host,
			Port:          req.Port,
			Username:      req.Username,
			Password:      req.Password,
			Database:      req.Database,
		}, reqIDStr, uid)
		if err != nil {
			if err.Error() == errcode.EnvNotFound {
				response.ErrorByCode(c, http.StatusNotFound, errcode.EnvNotFound)
				return
			}
			response.InternalError(c)
			return
		}
		response.Success(c, http.StatusCreated, created)
	}
}

// GetConnectionByID 处理 GET /api/v1/connections/:id；不返回明文密码。
func GetConnectionByID(svc *connections.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		conn, err := svc.GetByID(c.Request.Context(), id)
		if err != nil {
			response.InternalError(c)
			return
		}
		if conn == nil {
			response.ErrorByCode(c, http.StatusNotFound, errcode.ConnNotFound)
			return
		}
		response.Success(c, http.StatusOK, conn)
	}
}

// PutConnection 处理 PUT /api/v1/connections/:id；未传密码保留原凭证。
func PutConnection(svc *connections.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req ConnectionUpdateInput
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
		updated, err := svc.Update(c.Request.Context(), id, connections.UpdateInput{
			Name:     req.Name,
			Driver:   req.Driver,
			Host:     req.Host,
			Port:     req.Port,
			Username: req.Username,
			Password: req.Password,
			Database: req.Database,
		}, reqIDStr, uid)
		if err != nil {
			if err.Error() == errcode.ConnNotFound {
				response.ErrorByCode(c, http.StatusNotFound, errcode.ConnNotFound)
				return
			}
			response.InternalError(c)
			return
		}
		response.Success(c, http.StatusOK, updated)
	}
}

// DeleteConnection 处理 DELETE /api/v1/connections/:id。
func DeleteConnection(svc *connections.Service) gin.HandlerFunc {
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
			if err.Error() == errcode.ConnNotFound {
				response.ErrorByCode(c, http.StatusNotFound, errcode.ConnNotFound)
				return
			}
			response.InternalError(c)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// PostConnectionTestDraft 处理 POST /api/v1/connections/test-draft；用于新建连接前的测试，无需已保存连接。
func PostConnectionTestDraft(svc *connections.Service, timeoutSeconds int) gin.HandlerFunc {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 10
	}
	timeout := time.Duration(timeoutSeconds) * time.Second
	return func(c *gin.Context) {
		var req ConnectionTestDraftInput
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		in := connections.TestConnectionInput{
			Driver:   req.Driver,
			Host:     req.Host,
			Port:     req.Port,
			Username: req.Username,
			Password: req.Password,
			Database: req.Database,
		}
		result, err := svc.TestConnectionDraft(ctx, in)
		if err != nil {
			var connErr *connections.TestConnectionError
			if errors.As(err, &connErr) {
				response.Error(c, http.StatusBadRequest, connErr.Code, connErr.Message)
				return
			}
			response.InternalError(c)
			return
		}
		response.Success(c, http.StatusOK, result)
	}
}

// PostConnectionTest 处理 POST /api/v1/connections/:id/test；可选 body，超时由 timeoutSeconds 控制（建议 10）。
func PostConnectionTest(svc *connections.Service, timeoutSeconds int) gin.HandlerFunc {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 10
	}
	timeout := time.Duration(timeoutSeconds) * time.Second
	return func(c *gin.Context) {
		id := c.Param("id")
		var body ConnectionTestBodyInput
		_ = c.ShouldBindJSON(&body)

		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		var override *connections.TestConnectionInput
		if body.Driver != "" && body.Host != "" && body.Port >= 1 && body.Port <= 65535 && body.Username != "" && body.Password != "" {
			override = &connections.TestConnectionInput{
				Driver:   body.Driver,
				Host:     body.Host,
				Port:     body.Port,
				Username: body.Username,
				Password: body.Password,
				Database: body.Database,
			}
		}

		result, err := svc.TestConnection(ctx, id, override)
		if err != nil {
			if err.Error() == errcode.ConnNotFound {
				response.ErrorByCode(c, http.StatusNotFound, errcode.ConnNotFound)
				return
			}
			var connErr *connections.TestConnectionError
			if errors.As(err, &connErr) {
				response.Error(c, http.StatusInternalServerError, connErr.Code, connErr.Message)
				return
			}
			response.InternalError(c)
			return
		}
		response.Success(c, http.StatusOK, result)
	}
}
