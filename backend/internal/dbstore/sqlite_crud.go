package dbstore

import (
	"context"
	"errors"

	"loomidbx/backend/internal/pkg/ulid"

	"gorm.io/gorm"
)

// 确保 SQLiteStore 实现 Store 接口。
var _ Store = (*SQLiteStore)(nil)

// GetUserByID 按主键查询用户。
func (s *SQLiteStore) GetUserByID(ctx context.Context, id string) (*User, error) {
	var u User
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// GetUserByUsername 按用户名查询用户。
func (s *SQLiteStore) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var u User
	err := s.db.WithContext(ctx).Where("username = ?", username).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

// CreateUser 插入用户；ID 由调用方或此处生成 ULID 后填充。
func (s *SQLiteStore) CreateUser(ctx context.Context, u *User) error {
	if u.ID == "" {
		u.ID = ulid.New()
	}
	return s.db.WithContext(ctx).Create(u).Error
}

// GetSessionByID 按会话 ID 查询。
func (s *SQLiteStore) GetSessionByID(ctx context.Context, id string) (*Session, error) {
	var sess Session
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&sess).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sess, nil
}

// CreateSession 插入会话；ID 若为空则生成 ULID。
func (s *SQLiteStore) CreateSession(ctx context.Context, sess *Session) error {
	if sess.ID == "" {
		sess.ID = ulid.New()
	}
	return s.db.WithContext(ctx).Create(sess).Error
}

// DeleteSession 按 ID 删除会话。
func (s *SQLiteStore) DeleteSession(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&Session{}).Error
}

// DeleteSessionsByUserID 删除某用户的全部会话。
func (s *SQLiteStore) DeleteSessionsByUserID(ctx context.Context, userID string) error {
	return s.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&Session{}).Error
}

// GetEnvironmentByID 按主键查询环境。
func (s *SQLiteStore) GetEnvironmentByID(ctx context.Context, id string) (*Environment, error) {
	var e Environment
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&e).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &e, nil
}

// GetEnvironmentByName 按名称查询环境。
func (s *SQLiteStore) GetEnvironmentByName(ctx context.Context, name string) (*Environment, error) {
	var e Environment
	err := s.db.WithContext(ctx).Where("name = ?", name).First(&e).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &e, nil
}

// ListEnvironments 列出全部环境（按 ULID 即创建时间序）。
func (s *SQLiteStore) ListEnvironments(ctx context.Context) ([]Environment, error) {
	var list []Environment
	err := s.db.WithContext(ctx).Order("id").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// ListEnvironmentsPaginated 分页列出环境；返回本页数据与总数。
func (s *SQLiteStore) ListEnvironmentsPaginated(ctx context.Context, offset, limit int) ([]Environment, int64, error) {
	var total int64
	if err := s.db.WithContext(ctx).Model(&Environment{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []Environment
	err := s.db.WithContext(ctx).Order("id").Offset(offset).Limit(limit).Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CreateEnvironment 插入环境；ID 若为空则生成 ULID；Source 为空时默认为 "local"。
func (s *SQLiteStore) CreateEnvironment(ctx context.Context, e *Environment) error {
	if e.ID == "" {
		e.ID = ulid.New()
	}
	if e.Source == "" {
		e.Source = "local"
	}
	return s.db.WithContext(ctx).Create(e).Error
}

// UpdateEnvironment 更新环境。
func (s *SQLiteStore) UpdateEnvironment(ctx context.Context, e *Environment) error {
	return s.db.WithContext(ctx).Model(e).Updates(map[string]interface{}{
		"name":       e.Name,
		"updated_at": e.UpdatedAt,
	}).Error
}

// DeleteEnvironment 删除环境（级联由 FK 处理）。
func (s *SQLiteStore) DeleteEnvironment(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&Environment{}).Error
}

// GetConnectionByID 按主键查询连接。
func (s *SQLiteStore) GetConnectionByID(ctx context.Context, id string) (*Connection, error) {
	var c Connection
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

// ListConnectionsByEnvironmentID 按环境 ID 列出连接。
func (s *SQLiteStore) ListConnectionsByEnvironmentID(ctx context.Context, environmentID string) ([]Connection, error) {
	var list []Connection
	err := s.db.WithContext(ctx).Where("environment_id = ?", environmentID).Order("id").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// ListConnectionsPaginated 分页列出连接；environmentID 为空时不过滤环境；返回本页数据与总数。
func (s *SQLiteStore) ListConnectionsPaginated(ctx context.Context, environmentID string, offset, limit int) ([]Connection, int64, error) {
	base := s.db.WithContext(ctx).Model(&Connection{})
	if environmentID != "" {
		base = base.Where("environment_id = ?", environmentID)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []Connection
	err := base.Order("id").Offset(offset).Limit(limit).Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CreateConnection 插入连接；ID 若为空则生成 ULID；Source 为空时默认为 "local"。
func (s *SQLiteStore) CreateConnection(ctx context.Context, c *Connection) error {
	if c.ID == "" {
		c.ID = ulid.New()
	}
	if c.Source == "" {
		c.Source = "local"
	}
	return s.db.WithContext(ctx).Create(c).Error
}

// UpdateConnection 更新连接。
func (s *SQLiteStore) UpdateConnection(ctx context.Context, c *Connection) error {
	return s.db.WithContext(ctx).Model(c).Updates(map[string]interface{}{
		"environment_id": c.EnvironmentID,
		"name":           c.Name,
		"driver":         c.Driver,
		"host":           c.Host,
		"port":           c.Port,
		"username":       c.Username,
		"password_enc":   c.PasswordEnc,
		"database":       c.Database,
		"updated_at":     c.UpdatedAt,
	}).Error
}

// DeleteConnection 删除连接。
func (s *SQLiteStore) DeleteConnection(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&Connection{}).Error
}

// DeleteConnectionsByEnvironmentID 删除某环境下的全部连接。
func (s *SQLiteStore) DeleteConnectionsByEnvironmentID(ctx context.Context, environmentID string) error {
	return s.db.WithContext(ctx).Where("environment_id = ?", environmentID).Delete(&Connection{}).Error
}

// InsertAuditLog 插入一条审计日志（仅追加）；ID 若为空则生成 ULID。
func (s *SQLiteStore) InsertAuditLog(ctx context.Context, e *AuditLogEntry) error {
	if e.ID == "" {
		e.ID = ulid.New()
	}
	return s.db.WithContext(ctx).Create(e).Error
}
