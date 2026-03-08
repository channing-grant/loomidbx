// Package connections 的 service 实现 Connection CRUD；密码加密存储，响应与列表中不返回明文（返回 password_set）。

package connections

import (
	"context"
	"errors"
	"time"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/crypto"
	"loomidbx/backend/internal/pkg/errcode"
)

// Service 提供连接的 CRUD；密码以 pkg/crypto 加密存储，响应不含明文。
// 可选 ConnectionTester 用于测试连接；为 nil 时使用 DefaultDialer。
type Service struct {
	store  dbstore.Store
	recorder audit.Recorder
	tester   ConnectionTester
}

// NewService 创建连接服务。tester 为 nil 时使用 DefaultDialer。
func NewService(store dbstore.Store, recorder audit.Recorder, tester ConnectionTester) *Service {
	if tester == nil {
		tester = NewDefaultDialer()
	}
	return &Service{store: store, recorder: recorder, tester: tester}
}

// CreateInput 创建连接入参。
type CreateInput struct {
	EnvironmentID string
	Name         string
	Driver       string
	Host         string
	Port         int
	Username     string
	Password     string
	Database     string
}

// UpdateInput 更新连接入参；Password 为空表示保留原凭证。
type UpdateInput struct {
	Name     string
	Driver   string
	Host     string
	Port     int
	Username string
	Password string // 空则保留原密码
	Database string
}

// Payload 连接对外 payload（不含明文密码，含 password_set）。
type Payload struct {
	ID            string    `json:"id"`
	EnvironmentID string    `json:"environment_id"`
	Name         string    `json:"name"`
	Driver       string    `json:"driver"`
	Host         string    `json:"host"`
	Port         int       `json:"port"`
	Username     string    `json:"username"`
	PasswordSet  bool      `json:"password_set"`
	Database     string    `json:"database"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func toPayload(c *dbstore.Connection) *Payload {
	if c == nil {
		return nil
	}
	return &Payload{
		ID:            c.ID,
		EnvironmentID: c.EnvironmentID,
		Name:          c.Name,
		Driver:        c.Driver,
		Host:          c.Host,
		Port:          c.Port,
		Username:      c.Username,
		PasswordSet:   c.PasswordEnc != "",
		Database:      c.Database,
		CreatedAt:     c.CreatedAt.Time(),
		UpdatedAt:     c.UpdatedAt.Time(),
	}
}

// Create 创建连接；校验 environment_id 存在，密码加密存储。
func (s *Service) Create(ctx context.Context, in CreateInput, requestID string, userID *string) (*Payload, error) {
	env, err := s.store.GetEnvironmentByID(ctx, in.EnvironmentID)
	if err != nil {
		return nil, err
	}
	if env == nil {
		s.record(ctx, audit.CONNECTION_CREATE, "failed", errcode.EnvNotFound, requestID, userID)
		return nil, errors.New(errcode.EnvNotFound)
	}
	enc, err := crypto.EncryptConnectionPassword(in.Password)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	c := &dbstore.Connection{
		EnvironmentID: in.EnvironmentID,
		Name:          in.Name,
		Driver:        in.Driver,
		Host:          in.Host,
		Port:          in.Port,
		Username:      in.Username,
		PasswordEnc:   enc,
		Database:      in.Database,
		CreatedAt:     dbstore.DateTime(now),
		UpdatedAt:     dbstore.DateTime(now),
	}
	if err := s.store.CreateConnection(ctx, c); err != nil {
		return nil, err
	}
	s.record(ctx, audit.CONNECTION_CREATE, "success", "", requestID, userID)
	return toPayload(c), nil
}

// ListPaginated 分页列出连接；environmentID 为空时不过滤；返回 payload 不含明文密码。
func (s *Service) ListPaginated(ctx context.Context, environmentID string, page, pageSize int) ([]Payload, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	list, total, err := s.store.ListConnectionsPaginated(ctx, environmentID, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Payload, len(list))
	for i := range list {
		out[i] = *toPayload(&list[i])
	}
	return out, total, nil
}

// GetByID 按 ID 获取连接；不存在返回 (nil, nil)；不返回明文密码。
func (s *Service) GetByID(ctx context.Context, id string) (*Payload, error) {
	c, err := s.store.GetConnectionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toPayload(c), nil
}

// Update 更新连接；未传密码时保留原凭证。
func (s *Service) Update(ctx context.Context, id string, in UpdateInput, requestID string, userID *string) (*Payload, error) {
	c, err := s.store.GetConnectionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errors.New(errcode.ConnNotFound)
	}
	c.Name = in.Name
	c.Driver = in.Driver
	c.Host = in.Host
	c.Port = in.Port
	c.Username = in.Username
	c.Database = in.Database
	if in.Password != "" {
		enc, err := crypto.EncryptConnectionPassword(in.Password)
		if err != nil {
			return nil, err
		}
		c.PasswordEnc = enc
	}
	c.UpdatedAt = dbstore.DateTime(time.Now().UTC())
	if err := s.store.UpdateConnection(ctx, c); err != nil {
		return nil, err
	}
	s.record(ctx, audit.CONNECTION_UPDATE, "success", "", requestID, userID)
	return toPayload(c), nil
}

// Delete 删除连接。
func (s *Service) Delete(ctx context.Context, id, requestID string, userID *string) error {
	c, err := s.store.GetConnectionByID(ctx, id)
	if err != nil {
		return err
	}
	if c == nil {
		return errors.New(errcode.ConnNotFound)
	}
	if err := s.store.DeleteConnection(ctx, id); err != nil {
		return err
	}
	s.record(ctx, audit.CONNECTION_DELETE, "success", "", requestID, userID)
	return nil
}

// TestConnectionDraft 使用请求体中的连接信息测试连通性（无需已保存连接）；ctx 应由调用方设置超时（如 10 秒）。
// 用于新建连接前的预检。成功返回 (result, nil)；失败返回 (nil, error)。
func (s *Service) TestConnectionDraft(ctx context.Context, in TestConnectionInput) (*TestConnectionResult, error) {
	if in.Driver == "" || in.Host == "" || in.Port < 1 || in.Port > 65535 || in.Username == "" || in.Password == "" || in.Database == "" {
		return nil, &TestConnectionError{Code: errcode.APIBadRequest, Message: "driver, host, port, username, password, database are required"}
	}
	if err := s.tester.Test(ctx, in.Driver, in.Host, in.Port, in.Username, in.Password, in.Database); err != nil {
		code, msg := SanitizeConnectionError(err)
		return nil, &TestConnectionError{Code: code, Message: msg}
	}
	return &TestConnectionResult{OK: true, Message: "Connected successfully"}, nil
}

// TestConnection 使用已存储连接或请求体中的连接信息测试连通性；ctx 应由调用方设置超时（如 10 秒）。
// 成功返回 (result, nil)；失败返回 (nil, error)，error 为 ConnTestFailed 时 message 已脱敏。
func (s *Service) TestConnection(ctx context.Context, id string, override *TestConnectionInput) (*TestConnectionResult, error) {
	var driver, host, username, password, database string
	var port int

	if override != nil && override.Driver != "" && override.Host != "" && override.Port >= 1 && override.Port <= 65535 && override.Username != "" && override.Password != "" {
		driver = override.Driver
		host = override.Host
		port = override.Port
		username = override.Username
		password = override.Password
		database = override.Database
	} else {
		c, err := s.store.GetConnectionByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if c == nil {
			return nil, errors.New(errcode.ConnNotFound)
		}
		driver = c.Driver
		host = c.Host
		port = c.Port
		username = c.Username
		database = c.Database
		if c.PasswordEnc == "" {
			_, msg := SanitizeConnectionError(errors.New("password not set"))
			return nil, &TestConnectionError{Code: errcode.ConnTestFailed, Message: msg}
		}
		password, err = crypto.DecryptConnectionPassword(c.PasswordEnc)
		if err != nil {
			return nil, err
		}
	}

	if err := s.tester.Test(ctx, driver, host, port, username, password, database); err != nil {
		code, msg := SanitizeConnectionError(err)
		return nil, &TestConnectionError{Code: code, Message: msg}
	}
	return &TestConnectionResult{OK: true, Message: "Connected successfully"}, nil
}

// TestConnectionError 表示测试连接失败，带脱敏的 code 与 message。
type TestConnectionError struct {
	Code    string
	Message string
}

func (e *TestConnectionError) Error() string {
	return e.Message
}

func (s *Service) record(ctx context.Context, typ audit.EventType, result, errorCode, requestID string, userID *string) {
	if s.recorder == nil {
		return
	}
	s.recorder.Record(ctx, audit.Event{
		Type:      typ,
		Module:    "connections",
		Result:    result,
		ErrorCode: errorCode,
		UserID:    userID,
		RequestID: requestID,
		At:        time.Now().UTC(),
	})
}
