package dbstore

import (
	"context"
	"encoding/json"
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

// CreateSchemaScanJob 插入新的 Schema 扫描任务；ID 为空时生成 ULID。
func (s *SQLiteStore) CreateSchemaScanJob(ctx context.Context, j *SchemaScanJob) error {
	if j == nil {
		return errors.New("job is nil")
	}
	if j.ID == "" {
		j.ID = ulid.New()
	}
	return s.db.WithContext(ctx).Create(j).Error
}

// UpdateSchemaScanJob 更新 Schema 扫描任务记录。
func (s *SQLiteStore) UpdateSchemaScanJob(ctx context.Context, j *SchemaScanJob) error {
	if j == nil {
		return errors.New("job is nil")
	}
	return s.db.WithContext(ctx).Model(j).Where("id = ?", j.ID).Updates(map[string]any{
		"connection_id":   j.ConnectionID,
		"datasource_type": j.DatasourceType,
		"requested_by":    j.RequestedBy,
		"requested_at":    j.RequestedAt,
		"started_at":      j.StartedAt,
		"completed_at":    j.CompletedAt,
		"status":          j.Status,
		"mode":            j.Mode,
		"filter":          j.Filter,
		"tables_scanned":  j.TablesScanned,
		"columns_scanned": j.ColumnsScanned,
		"error_code":      j.ErrorCode,
		"error_message":   j.ErrorMessage,
		"snapshot_id":     j.SnapshotID,
	}).Error
}

// GetSchemaScanJobByID 按主键查询 Schema 扫描任务；不存在返回 (nil, nil)。
func (s *SQLiteStore) GetSchemaScanJobByID(ctx context.Context, id string) (*SchemaScanJob, error) {
	var job SchemaScanJob
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&job).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &job, nil
}

// ListSchemaScanJobs 列表查询 Schema 扫描任务；支持按 connection_id 与 status 过滤，返回分页数据与总数。
// 结果按 requested_at 倒序排列，便于首先看到最新任务。
func (s *SQLiteStore) ListSchemaScanJobs(ctx context.Context, connectionID, status string, limit, offset int) ([]SchemaScanJob, int64, error) {
	base := s.db.WithContext(ctx).Model(&SchemaScanJob{})
	if connectionID != "" {
		base = base.Where("connection_id = ?", connectionID)
	}
	if status != "" {
		base = base.Where("status = ?", status)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []SchemaScanJob
	if err := base.Order("requested_at DESC").Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListSchemaSnapshots 列出 Schema 快照，支持按 connection_id 过滤。
// 结果按 created_at 倒序排列。
func (s *SQLiteStore) ListSchemaSnapshots(ctx context.Context, connectionID string, limit, offset int) ([]SchemaSnapshot, int64, error) {
	base := s.db.WithContext(ctx).Model(&SchemaSnapshot{})
	if connectionID != "" {
		base = base.Where("connection_id = ?", connectionID)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SchemaSnapshot
	if err := base.Order("created_at DESC").Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListSchemaTablesBySnapshotID 列出指定快照下的表列表，支持按表名模糊搜索与 schema 过滤。
func (s *SQLiteStore) ListSchemaTablesBySnapshotID(ctx context.Context, snapshotID, search, schema string, limit, offset int) ([]SchemaTable, int64, error) {
	base := s.db.WithContext(ctx).Model(&SchemaTable{}).Where("snapshot_id = ?", snapshotID)
	if search != "" {
		base = base.Where("table_name LIKE ?", "%"+search+"%")
	}
	if schema != "" {
		base = base.Where("schema_name = ?", schema)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SchemaTable
	if err := base.Order("table_name ASC").Offset(offset).Limit(limit).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetSchemaTableByID 按 ID 查询单个表记录；不存在返回 (nil, nil)。
func (s *SQLiteStore) GetSchemaTableByID(ctx context.Context, id string) (*SchemaTable, error) {
	var t SchemaTable
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

// ListSchemaColumnsByTableID 列出指定表下的全部列，按 ordinal_position 升序。
func (s *SQLiteStore) ListSchemaColumnsByTableID(ctx context.Context, tableID string) ([]SchemaColumn, error) {
	var cols []SchemaColumn
	if err := s.db.WithContext(ctx).
		Where("table_id = ?", tableID).
		Order("ordinal_position ASC").
		Find(&cols).Error; err != nil {
		return nil, err
	}
	return cols, nil
}

// ListSchemaConstraintsByTableID 列出指定表下的全部多列约束。
func (s *SQLiteStore) ListSchemaConstraintsByTableID(ctx context.Context, tableID string) ([]SchemaConstraint, error) {
	var list []SchemaConstraint
	if err := s.db.WithContext(ctx).Where("table_id = ?", tableID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListSchemaRelationshipsByTableID 列出与指定表相关的全部关系（作为源表或目标表）。
func (s *SQLiteStore) ListSchemaRelationshipsByTableID(ctx context.Context, tableID string) ([]SchemaRelationship, error) {
	var list []SchemaRelationship
	if err := s.db.WithContext(ctx).
		Where("from_table_id = ? OR to_table_id = ?", tableID, tableID).
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListSchemaRelationshipsBySnapshotID 列出指定快照下的全部关系。
func (s *SQLiteStore) ListSchemaRelationshipsBySnapshotID(ctx context.Context, snapshotID string) ([]SchemaRelationship, error) {
	var list []SchemaRelationship
	if err := s.db.WithContext(ctx).
		Where("snapshot_id = ?", snapshotID).
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// GetSchemaSnapshotByID 按 ID 查询单个快照；不存在返回 (nil, nil)。
func (s *SQLiteStore) GetSchemaSnapshotByID(ctx context.Context, id string) (*SchemaSnapshot, error) {
	var sn SchemaSnapshot
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&sn).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &sn, nil
}

// GetSchemaRelationshipByID 按 ID 查询单个关系；不存在返回 (nil, nil)。
func (s *SQLiteStore) GetSchemaRelationshipByID(ctx context.Context, id string) (*SchemaRelationship, error) {
	var r SchemaRelationship
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&r).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

// CreateSchemaRelationship 插入一条关系记录；ID 为空时生成 ULID。
func (s *SQLiteStore) CreateSchemaRelationship(ctx context.Context, r *SchemaRelationship) error {
	if r == nil {
		return errors.New("relationship is nil")
	}
	if r.ID == "" {
		r.ID = ulid.New()
	}
	return s.db.WithContext(ctx).Create(r).Error
}

// UpdateSchemaRelationship 更新关系记录（from_columns、to_columns 等可变字段）。
func (s *SQLiteStore) UpdateSchemaRelationship(ctx context.Context, r *SchemaRelationship) error {
	if r == nil {
		return errors.New("relationship is nil")
	}
	return s.db.WithContext(ctx).Model(r).Where("id = ?", r.ID).Updates(map[string]any{
		"from_columns": r.FromColumns,
		"to_columns":   r.ToColumns,
		"via_table_id": r.ViaTableID,
	}).Error
}

// DeleteSchemaRelationship 按 ID 删除关系记录。
func (s *SQLiteStore) DeleteSchemaRelationship(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&SchemaRelationship{}).Error
}

// ReplaceSchemaSnapshotAggregate 在事务中将某连接的 Schema 快照整体替换为给定聚合。
func (s *SQLiteStore) ReplaceSchemaSnapshotAggregate(
	ctx context.Context,
	snapshot *SchemaSnapshot,
	tables []SchemaTable,
	columns []SchemaColumn,
	constraints []SchemaConstraint,
	relationships []SchemaRelationship,
) error {
	if snapshot == nil {
		return errors.New("snapshot is nil")
	}
	if snapshot.ID == "" {
		snapshot.ID = ulid.New()
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 查找并删除该连接已存在的快照及其子对象。
		var existing SchemaSnapshot
		err := tx.Where("connection_id = ?", snapshot.ConnectionID).First(&existing).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err == nil && existing.ID != "" {
			if err := tx.Where("snapshot_id = ?", existing.ID).Delete(&SchemaRelationship{}).Error; err != nil {
				return err
			}
			// schema_constraints 无 snapshot_id 列，需通过 table_id 关联 schema_tables 删除
			if err := tx.Where("table_id IN (SELECT id FROM schema_tables WHERE snapshot_id = ?)", existing.ID).
				Delete(&SchemaConstraint{}).Error; err != nil {
				return err
			}
			// 先删列，再删表。
			if err := tx.Where("table_id IN (SELECT id FROM schema_tables WHERE snapshot_id = ?)", existing.ID).
				Delete(&SchemaColumn{}).Error; err != nil {
				return err
			}
			if err := tx.Where("snapshot_id = ?", existing.ID).Delete(&SchemaTable{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id = ?", existing.ID).Delete(&SchemaSnapshot{}).Error; err != nil {
				return err
			}
		}

		// 插入新的快照及其子对象。
		if err := tx.Create(snapshot).Error; err != nil {
			return err
		}

		if len(tables) > 0 {
			if err := tx.Create(&tables).Error; err != nil {
				return err
			}
		}
		if len(columns) > 0 {
			if err := tx.Create(&columns).Error; err != nil {
				return err
			}
		}
		if len(constraints) > 0 {
			if err := tx.Create(&constraints).Error; err != nil {
				return err
			}
		}
		if len(relationships) > 0 {
			if err := tx.Create(&relationships).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// marshalStringSlice 帮助函数：将字符串切片编码为 JSON 文本。
func marshalStringSlice(v []string) (string, error) {
	if len(v) == 0 {
		return "[]", nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

