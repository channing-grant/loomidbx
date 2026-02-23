// Package environments 的 service 实现 Environment CRUD 与名称全局唯一校验。
// 冲突返回 errcode.EnvNameConflict；删除前先删其下连接。

package environments

import (
	"context"
	"errors"
	"time"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/errcode"
)

// Service 提供环境的 CRUD；创建/更新时校验 name 全局唯一，冲突返回 errcode.EnvNameConflict。
type Service struct {
	store    dbstore.Store
	recorder audit.Recorder
}

// NewService 创建环境服务。
func NewService(store dbstore.Store, recorder audit.Recorder) *Service {
	return &Service{store: store, recorder: recorder}
}

// Payload 环境对外 payload（API 与调用方使用）。
type Payload struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toPayload(e *dbstore.Environment) *Payload {
	if e == nil {
		return nil
	}
	return &Payload{
		ID:        e.ID,
		Name:      e.Name,
		CreatedAt: e.CreatedAt.Time(),
		UpdatedAt: e.UpdatedAt.Time(),
	}
}

// Create 创建环境；name 全局唯一，冲突返回 errcode.EnvNameConflict。
func (s *Service) Create(ctx context.Context, name, requestID string, userID *string) (*Payload, error) {
	existing, err := s.store.GetEnvironmentByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		s.record(ctx, audit.ENVIRONMENT_CREATE, "failed", errcode.EnvNameConflict, requestID, userID)
		return nil, errors.New(errcode.EnvNameConflict)
	}
	now := time.Now().UTC()
	e := &dbstore.Environment{
		Name:      name,
		CreatedAt: dbstore.DateTime(now),
		UpdatedAt: dbstore.DateTime(now),
	}
	if err := s.store.CreateEnvironment(ctx, e); err != nil {
		return nil, err
	}
	s.record(ctx, audit.ENVIRONMENT_CREATE, "success", "", requestID, userID)
	return toPayload(e), nil
}

// ListPaginated 分页列出环境；page 从 1 开始，pageSize 建议 1–100。
func (s *Service) ListPaginated(ctx context.Context, page, pageSize int) ([]Payload, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	list, total, err := s.store.ListEnvironmentsPaginated(ctx, offset, pageSize)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Payload, len(list))
	for i := range list {
		out[i] = *toPayload(&list[i])
	}
	return out, total, nil
}

// GetByID 按 ID 获取环境；不存在时返回 (nil, nil)。
func (s *Service) GetByID(ctx context.Context, id string) (*Payload, error) {
	e, err := s.store.GetEnvironmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toPayload(e), nil
}

// Update 更新环境；name 不可与其它环境重名，冲突返回 errcode.EnvNameConflict。
func (s *Service) Update(ctx context.Context, id, name, requestID string, userID *string) (*Payload, error) {
	e, err := s.store.GetEnvironmentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, errors.New(errcode.EnvNotFound)
	}
	other, err := s.store.GetEnvironmentByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if other != nil && other.ID != id {
		s.record(ctx, audit.ENVIRONMENT_UPDATE, "failed", errcode.EnvNameConflict, requestID, userID)
		return nil, errors.New(errcode.EnvNameConflict)
	}
	e.Name = name
	e.UpdatedAt = dbstore.DateTime(time.Now().UTC())
	if err := s.store.UpdateEnvironment(ctx, e); err != nil {
		return nil, err
	}
	s.record(ctx, audit.ENVIRONMENT_UPDATE, "success", "", requestID, userID)
	return toPayload(e), nil
}

// Delete 硬删除环境；先级联删除其下连接，再删除环境。
func (s *Service) Delete(ctx context.Context, id, requestID string, userID *string) error {
	e, err := s.store.GetEnvironmentByID(ctx, id)
	if err != nil {
		return err
	}
	if e == nil {
		return errors.New(errcode.EnvNotFound)
	}
	_ = s.store.DeleteConnectionsByEnvironmentID(ctx, id)
	if err := s.store.DeleteEnvironment(ctx, id); err != nil {
		return err
	}
	s.record(ctx, audit.ENVIRONMENT_DELETE, "success", "", requestID, userID)
	return nil
}

func (s *Service) record(ctx context.Context, typ audit.EventType, result, errorCode, requestID string, userID *string) {
	if s.recorder == nil {
		return
	}
	s.recorder.Record(ctx, audit.Event{
		Type:      typ,
		Module:    "environments",
		Result:    result,
		ErrorCode: errorCode,
		UserID:    userID,
		RequestID: requestID,
		At:        time.Now().UTC(),
	})
}
