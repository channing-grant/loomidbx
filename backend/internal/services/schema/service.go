// Package schema 实现 Schema 扫描与快照持久化的领域服务。

package schema

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/model"
	"loomidbx/backend/internal/pkg/ulid"
)

// Service 实现 Schema 扫描任务与快照的持久化逻辑。
// 扫描执行与 SchemaInspector 调用由后续任务（如 T011）在用例层组装。
type Service struct {
	store  dbstore.Store
	logger *Logger
}

// NewService 创建 Schema 持久化服务。
func NewService(store dbstore.Store, logger *Logger) *Service {
	return &Service{
		store:  store,
		logger: logger,
	}
}

// CreateScanJobInput 为创建扫描任务的入参。
type CreateScanJobInput struct {
	ConnectionID   string
	DatasourceType model.DatasourceType
	RequestedBy    string
	Mode           model.SchemaScanMode
	Filter         map[string]any
}

// CreateScanJob 创建一条新的 SchemaScanJob 记录（状态为 pending）。
func (s *Service) CreateScanJob(ctx context.Context, in CreateScanJobInput) (*model.SchemaScanJob, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("schema service not initialized")
	}
	now := time.Now().UTC()

	filterJSON := ""
	if in.Filter != nil {
		raw, err := json.Marshal(in.Filter)
		if err != nil {
			return nil, err
		}
		filterJSON = string(raw)
	}

	jobID := ulid.New()
	dbJob := &dbstore.SchemaScanJob{
		ID:             jobID,
		ConnectionID:   in.ConnectionID,
		DatasourceType: string(in.DatasourceType),
		RequestedBy:    in.RequestedBy,
		RequestedAt:    dbstore.DateTime(now),
		Status:         string(model.SchemaScanStatusPending),
		Mode:           string(in.Mode),
		Filter:         filterJSON,
	}
	if err := s.store.CreateSchemaScanJob(ctx, dbJob); err != nil {
		return nil, err
	}

	return s.toModelJob(dbJob), nil
}

// MarkJobRunning 将任务标记为 running 并记录 startedAt。
func (s *Service) MarkJobRunning(ctx context.Context, jobID string) (*model.SchemaScanJob, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("schema service not initialized")
	}
	dbJob, err := s.store.GetSchemaScanJobByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if dbJob == nil {
		return nil, errors.New("schema scan job not found")
	}
	now := time.Now().UTC()
	started := dbstore.DateTime(now)
	dbJob.StartedAt = &started
	dbJob.Status = string(model.SchemaScanStatusRunning)

	if err := s.store.UpdateSchemaScanJob(ctx, dbJob); err != nil {
		return nil, err
	}

	if s.logger != nil {
		s.logger.RecordScanStart(ctx, dbJob.ConnectionID, dbJob.DatasourceType)
	}
	return s.toModelJob(dbJob), nil
}

// CompleteJobSuccess 在扫描成功时写入/覆盖快照并更新任务状态及统计字段。
func (s *Service) CompleteJobSuccess(
	ctx context.Context,
	jobID string,
	agg *model.SchemaSnapshotAggregate,
) (*model.SchemaScanJob, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("schema service not initialized")
	}
	if agg == nil {
		return nil, errors.New("aggregate is nil")
	}
	dbJob, err := s.store.GetSchemaScanJobByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if dbJob == nil {
		return nil, errors.New("schema scan job not found")
	}

	now := time.Now().UTC()
	completed := dbstore.DateTime(now)
	dbJob.CompletedAt = &completed
	dbJob.Status = string(model.SchemaScanStatusSucceeded)
	dbJob.TablesScanned = len(agg.Tables)
	dbJob.ColumnsScanned = len(agg.Columns)
	dbJob.ErrorCode = nil
	dbJob.ErrorMessage = nil

	// 将快照聚合转换为 dbstore 模型并持久化；保持每个 connection_id 仅保留最新成功快照。
	dbSnapshot, dbTables, dbColumns, dbConstraints, dbRels := toDBAggregate(agg, dbJob.ID)
	dbSnapshot.ConnectionID = dbJob.ConnectionID
	dbSnapshot.DatasourceType = dbJob.DatasourceType
	dbSnapshot.ScanJobID = dbJob.ID
	dbSnapshot.TablesCount = len(agg.Tables)
	dbSnapshot.ColumnsCount = len(agg.Columns)
	dbSnapshot.HasRelationships = len(agg.Relationships) > 0

	if err := s.store.ReplaceSchemaSnapshotAggregate(ctx, dbSnapshot, dbTables, dbColumns, dbConstraints, dbRels); err != nil {
		return nil, err
	}

	// 将快照 ID 回写到任务。
	dbJob.SnapshotID = &dbSnapshot.ID
	if err := s.store.UpdateSchemaScanJob(ctx, dbJob); err != nil {
		return nil, err
	}

	if s.logger != nil {
		duration := time.Duration(0)
		if dbJob.StartedAt != nil {
			duration = now.Sub(dbJob.StartedAt.Time())
		}
		s.logger.RecordScanCompleted(
			ctx,
			dbJob.ConnectionID,
			dbJob.DatasourceType,
			dbJob.TablesScanned,
			dbJob.ColumnsScanned,
			duration,
			"",
		)
	}
	return s.toModelJob(dbJob), nil
}

// CompleteJobFailure 在扫描失败或中断时更新任务状态与错误码；不写入新的 SchemaSnapshot。
// 若 errorCode 为 "CONNECTION_FAILED"，调用方应确保其符合规范中对连接中断场景的约定。
func (s *Service) CompleteJobFailure(
	ctx context.Context,
	jobID string,
	errorCode string,
	errorMessage string,
	tablesScanned, columnsScanned int,
) (*model.SchemaScanJob, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("schema service not initialized")
	}
	dbJob, err := s.store.GetSchemaScanJobByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if dbJob == nil {
		return nil, errors.New("schema scan job not found")
	}

	now := time.Now().UTC()
	completed := dbstore.DateTime(now)
	dbJob.CompletedAt = &completed
	dbJob.Status = string(model.SchemaScanStatusFailed)
	dbJob.TablesScanned = tablesScanned
	dbJob.ColumnsScanned = columnsScanned

	if errorCode != "" {
		codeCopy := errorCode
		dbJob.ErrorCode = &codeCopy
	} else {
		dbJob.ErrorCode = nil
	}
	if errorMessage != "" {
		msgCopy := errorMessage
		dbJob.ErrorMessage = &msgCopy
	} else {
		dbJob.ErrorMessage = nil
	}

	// 失败时不写入或覆盖快照，保持「每个连接仅保留最新成功快照」的不变式。
	if err := s.store.UpdateSchemaScanJob(ctx, dbJob); err != nil {
		return nil, err
	}

	if s.logger != nil {
		duration := time.Duration(0)
		if dbJob.StartedAt != nil {
			duration = now.Sub(dbJob.StartedAt.Time())
		}
		s.logger.RecordScanCompleted(
			ctx,
			dbJob.ConnectionID,
			dbJob.DatasourceType,
			dbJob.TablesScanned,
			dbJob.ColumnsScanned,
			duration,
			errorCode,
		)
	}
	return s.toModelJob(dbJob), nil
}

// GetScanJobByID 按 ID 查询扫描任务模型；不存在时返回 (nil, nil)。
func (s *Service) GetScanJobByID(ctx context.Context, jobID string) (*model.SchemaScanJob, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("schema service not initialized")
	}
	dbJob, err := s.store.GetSchemaScanJobByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if dbJob == nil {
		return nil, nil
	}
	return s.toModelJob(dbJob), nil
}

// ListScanJobs 列表查询扫描任务，支持按 connectionID 与状态过滤，并返回总数。
// status 为空字符串时不按状态过滤。
func (s *Service) ListScanJobs(
	ctx context.Context,
	connectionID string,
	status model.SchemaScanStatus,
	limit, offset int,
) ([]model.SchemaScanJob, int64, error) {
	if s == nil || s.store == nil {
		return nil, 0, errors.New("schema service not initialized")
	}
	statusStr := ""
	if status != "" {
		statusStr = string(status)
	}
	dbJobs, total, err := s.store.ListSchemaScanJobs(ctx, connectionID, statusStr, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	result := make([]model.SchemaScanJob, len(dbJobs))
	for i := range dbJobs {
		m := s.toModelJob(&dbJobs[i])
		if m != nil {
			result[i] = *m
		}
	}
	return result, total, nil
}

// FindActiveScanJobForConnection 查找给定连接上最近的一条活动任务（pending 或 running）。
// 若不存在活动任务则返回 (nil, nil)。
func (s *Service) FindActiveScanJobForConnection(ctx context.Context, connectionID string) (*model.SchemaScanJob, error) {
	// 限制查询数量，避免在极端场景下扫描全部历史记录。
	jobs, _, err := s.ListScanJobs(ctx, connectionID, "", 20, 0)
	if err != nil {
		return nil, err
	}
	for i := range jobs {
		switch jobs[i].Status {
		case model.SchemaScanStatusPending, model.SchemaScanStatusRunning:
			jobCopy := jobs[i]
			return &jobCopy, nil
		default:
		}
	}
	return nil, nil
}

// ListSnapshots 返回 Schema 快照列表，可按 connectionID 过滤。
func (s *Service) ListSnapshots(ctx context.Context, connectionID string, limit, offset int) ([]model.SchemaSnapshot, int64, error) {
	if s == nil || s.store == nil {
		return nil, 0, errors.New("schema service not initialized")
	}
	dbSnaps, total, err := s.store.ListSchemaSnapshots(ctx, connectionID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	result := make([]model.SchemaSnapshot, len(dbSnaps))
	for i, sn := range dbSnaps {
		snModel := model.SchemaSnapshot{
			ID:               sn.ID,
			ConnectionID:     sn.ConnectionID,
			DatasourceType:   model.DatasourceType(sn.DatasourceType),
			ScanJobID:        sn.ScanJobID,
			CreatedAt:        sn.CreatedAt.Time(),
			SchemaVersion:    "",
			TablesCount:      sn.TablesCount,
			ColumnsCount:     sn.ColumnsCount,
			HasRelationships: sn.HasRelationships,
		}
		if sn.SchemaVersion != nil {
			snModel.SchemaVersion = *sn.SchemaVersion
		}
		result[i] = snModel
	}
	return result, total, nil
}

// ListTablesInSnapshot 返回指定快照下的表列表，支持 search/schema 过滤。
func (s *Service) ListTablesInSnapshot(
	ctx context.Context,
	snapshotID, search, schema string,
	limit, offset int,
) ([]model.Table, int64, error) {
	if s == nil || s.store == nil {
		return nil, 0, errors.New("schema service not initialized")
	}
	dbTables, total, err := s.store.ListSchemaTablesBySnapshotID(ctx, snapshotID, search, schema, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	result := make([]model.Table, len(dbTables))
	for i, t := range dbTables {
		result[i] = model.Table{
			ID:          t.ID,
			SnapshotID:  t.SnapshotID,
			SchemaName:  t.SchemaName,
			TableName:   t.TableName,
			RowEstimate: t.RowEstimate,
			Comment:     t.Comment,
		}
	}
	return result, total, nil
}

// TableDetail 聚合表详情视图所需的全部数据。
type TableDetail struct {
	Table         model.Table
	Columns       []model.Column
	Constraints   []model.Constraint
	Relationships []model.Relationship
}

// GetTableDetail 返回单个表的详情，包括列、多列约束与相关关系。
func (s *Service) GetTableDetail(ctx context.Context, tableID string) (*TableDetail, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("schema service not initialized")
	}
	dbTable, err := s.store.GetSchemaTableByID(ctx, tableID)
	if err != nil {
		return nil, err
	}
	if dbTable == nil {
		return nil, nil
	}

	dbCols, err := s.store.ListSchemaColumnsByTableID(ctx, tableID)
	if err != nil {
		return nil, err
	}
	dbCons, err := s.store.ListSchemaConstraintsByTableID(ctx, tableID)
	if err != nil {
		return nil, err
	}
	dbRels, err := s.store.ListSchemaRelationshipsByTableID(ctx, tableID)
	if err != nil {
		return nil, err
	}

	table := model.Table{
		ID:          dbTable.ID,
		SnapshotID:  dbTable.SnapshotID,
		SchemaName:  dbTable.SchemaName,
		TableName:   dbTable.TableName,
		RowEstimate: dbTable.RowEstimate,
		Comment:     dbTable.Comment,
	}

	cols := make([]model.Column, len(dbCols))
	for i, c := range dbCols {
		cols[i] = model.Column{
			ID:                 c.ID,
			TableID:            c.TableID,
			ColumnName:         c.ColumnName,
			OrdinalPosition:    c.OrdinalPosition,
			DataType:           c.DataType,
			NativeType:         c.NativeType,
			IsNullable:         c.IsNullable,
			IsPrimaryKey:       c.IsPrimaryKey,
			PKConstraintID:     c.PKConstraintID,
			IsUnique:           c.IsUnique,
			UniqueConstraintID: c.UniqueConstraintID,
			IsAutoIncrement:    c.IsAutoIncrement,
			DefaultValue:       c.DefaultValue,
			Comment:            c.Comment,
		}
	}

	cons := make([]model.Constraint, len(dbCons))
	for i, c := range dbCons {
		var cols []string
		if c.Columns != "" {
			_ = json.Unmarshal([]byte(c.Columns), &cols)
		}
		cons[i] = model.Constraint{
			ID:      c.ID,
			TableID: c.TableID,
			Name:    c.Name,
			Type:    c.Type,
			Columns: cols,
		}
	}

	rels := make([]model.Relationship, len(dbRels))
	for i, r := range dbRels {
		var fromCols, toCols []string
		if r.FromColumns != "" {
			_ = json.Unmarshal([]byte(r.FromColumns), &fromCols)
		}
		if r.ToColumns != "" {
			_ = json.Unmarshal([]byte(r.ToColumns), &toCols)
		}
		rels[i] = model.Relationship{
			ID:             r.ID,
			SnapshotID:     r.SnapshotID,
			Source:         model.RelationshipSource(r.Source),
			FromTableID:    r.FromTableID,
			ToTableID:      r.ToTableID,
			FKConstraintID: r.FKConstraintID,
			FromColumns:    fromCols,
			ToColumns:      toCols,
			ViaTableID:     r.ViaTableID,
		}
	}

	return &TableDetail{
		Table:         table,
		Columns:       cols,
		Constraints:   cons,
		Relationships: rels,
	}, nil
}

// resolveSnapshotID 根据 snapshotId 或 connectionId 解析出有效的快照 ID。
// 若 snapshotId 非空则直接按 ID 查询；若 connectionId 非空则取该连接最新快照。
// 两者都为空或找不到快照时返回 ("", nil) 或 ("", err)。
func (s *Service) resolveSnapshotID(ctx context.Context, snapshotID, connectionID string) (string, *model.SchemaSnapshot, error) {
	if s == nil || s.store == nil {
		return "", nil, errors.New("schema service not initialized")
	}
	if snapshotID != "" {
		dbSnap, err := s.store.GetSchemaSnapshotByID(ctx, snapshotID)
		if err != nil {
			return "", nil, err
		}
		if dbSnap == nil {
			return "", nil, nil
		}
		sn := model.SchemaSnapshot{
			ID:               dbSnap.ID,
			ConnectionID:     dbSnap.ConnectionID,
			DatasourceType:   model.DatasourceType(dbSnap.DatasourceType),
			ScanJobID:        dbSnap.ScanJobID,
			CreatedAt:        dbSnap.CreatedAt.Time(),
			TablesCount:      dbSnap.TablesCount,
			ColumnsCount:     dbSnap.ColumnsCount,
			HasRelationships: dbSnap.HasRelationships,
		}
		if dbSnap.SchemaVersion != nil {
			sn.SchemaVersion = *dbSnap.SchemaVersion
		}
		return dbSnap.ID, &sn, nil
	}
	if connectionID != "" {
		snaps, _, err := s.store.ListSchemaSnapshots(ctx, connectionID, 1, 0)
		if err != nil {
			return "", nil, err
		}
		if len(snaps) == 0 {
			return "", nil, nil
		}
		sn := snaps[0]
		snModel := model.SchemaSnapshot{
			ID:               sn.ID,
			ConnectionID:     sn.ConnectionID,
			DatasourceType:   model.DatasourceType(sn.DatasourceType),
			ScanJobID:        sn.ScanJobID,
			CreatedAt:        sn.CreatedAt.Time(),
			TablesCount:      sn.TablesCount,
			ColumnsCount:     sn.ColumnsCount,
			HasRelationships: sn.HasRelationships,
		}
		if sn.SchemaVersion != nil {
			snModel.SchemaVersion = *sn.SchemaVersion
		}
		return sn.ID, &snModel, nil
	}
	return "", nil, errors.New("snapshotId or connectionId is required")
}

// ListRelationships 返回指定快照下的关系列表（RelationshipListView）。
// snapshotID 或 connectionID 二选一；connectionID 时取该连接最新快照。
func (s *Service) ListRelationships(ctx context.Context, snapshotID, connectionID string) ([]model.Relationship, string, error) {
	resolvedID, _, err := s.resolveSnapshotID(ctx, snapshotID, connectionID)
	if err != nil {
		return nil, "", err
	}
	if resolvedID == "" {
		return nil, "", nil
	}
	dbRels, err := s.store.ListSchemaRelationshipsBySnapshotID(ctx, resolvedID)
	if err != nil {
		return nil, "", err
	}
	result := make([]model.Relationship, len(dbRels))
	for i, r := range dbRels {
		var fromCols, toCols []string
		if r.FromColumns != "" {
			_ = json.Unmarshal([]byte(r.FromColumns), &fromCols)
		}
		if r.ToColumns != "" {
			_ = json.Unmarshal([]byte(r.ToColumns), &toCols)
		}
		result[i] = model.Relationship{
			ID:             r.ID,
			SnapshotID:     r.SnapshotID,
			Source:         model.RelationshipSource(r.Source),
			FromTableID:    r.FromTableID,
			ToTableID:      r.ToTableID,
			FKConstraintID: r.FKConstraintID,
			FromColumns:    fromCols,
			ToColumns:      toCols,
			ViaTableID:     r.ViaTableID,
		}
	}
	return result, resolvedID, nil
}

// GetERGraph 返回指定快照的 ER 图投影（节点 + 边），供前端 v-network-graph 消费。
func (s *Service) GetERGraph(ctx context.Context, snapshotID, connectionID string) (*model.ErGraph, error) {
	resolvedID, sn, err := s.resolveSnapshotID(ctx, snapshotID, connectionID)
	if err != nil {
		return nil, err
	}
	if resolvedID == "" || sn == nil {
		return nil, nil
	}
	dbRels, err := s.store.ListSchemaRelationshipsBySnapshotID(ctx, resolvedID)
	if err != nil {
		return nil, err
	}
	dbTables, _, err := s.store.ListSchemaTablesBySnapshotID(ctx, resolvedID, "", "", 1000, 0)
	if err != nil {
		return nil, err
	}
	fromCount := make(map[string]int)
	toCount := make(map[string]int)
	for _, r := range dbRels {
		fromCount[r.FromTableID]++
		toCount[r.ToTableID]++
	}
	nodes := make([]model.ErGraphNode, len(dbTables))
	for i, t := range dbTables {
		nodes[i] = model.ErGraphNode{
			TableID:                 t.ID,
			SchemaName:              t.SchemaName,
			TableName:               t.TableName,
			RowEstimate:             t.RowEstimate,
			HasOutgoingRelationships: fromCount[t.ID] > 0,
			HasIncomingRelationships: toCount[t.ID] > 0,
		}
	}
	edges := make([]model.ErGraphEdge, len(dbRels))
	for i, r := range dbRels {
		edges[i] = model.ErGraphEdge{
			RelationshipID: r.ID,
			FromTableID:    r.FromTableID,
			ToTableID:      r.ToTableID,
			Source:         model.RelationshipSource(r.Source),
			ViaTableID:     r.ViaTableID,
		}
	}
	return &model.ErGraph{
		SnapshotID:   resolvedID,
		ConnectionID: sn.ConnectionID,
		Nodes:        nodes,
		Edges:        edges,
	}, nil
}

// CreateManualRelationshipInput 为创建手动关系的入参。
type CreateManualRelationshipInput struct {
	SnapshotID   string
	FromTableID  string
	ToTableID    string
	FromColumns  []string
	ToColumns    []string
	ViaTableID   *string
}

// CreateManualRelationship 创建一条 source=user 的手动关系。
func (s *Service) CreateManualRelationship(ctx context.Context, in CreateManualRelationshipInput) (*model.Relationship, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("schema service not initialized")
	}
	if in.SnapshotID == "" || in.FromTableID == "" || in.ToTableID == "" {
		return nil, errors.New("snapshotId, fromTableId and toTableId are required")
	}
	if len(in.FromColumns) == 0 || len(in.ToColumns) == 0 {
		return nil, errors.New("fromColumns and toColumns are required")
	}
	snap, err := s.store.GetSchemaSnapshotByID(ctx, in.SnapshotID)
	if err != nil {
		return nil, err
	}
	if snap == nil {
		return nil, nil
	}
	fromJSON, _ := json.Marshal(in.FromColumns)
	toJSON, _ := json.Marshal(in.ToColumns)
	dbRel := &dbstore.SchemaRelationship{
		SnapshotID:     in.SnapshotID,
		Source:         string(model.RelationshipSourceUser),
		FromTableID:    in.FromTableID,
		ToTableID:      in.ToTableID,
		FromColumns:    string(fromJSON),
		ToColumns:      string(toJSON),
		ViaTableID:     in.ViaTableID,
	}
	if err := s.store.CreateSchemaRelationship(ctx, dbRel); err != nil {
		return nil, err
	}
	return dbRelToModel(dbRel), nil
}

// UpdateManualRelationship 更新手动关系（仅 source=user 可更新）。
func (s *Service) UpdateManualRelationship(ctx context.Context, relationshipID string, fromColumns, toColumns []string, viaTableID *string) (*model.Relationship, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("schema service not initialized")
	}
	dbRel, err := s.store.GetSchemaRelationshipByID(ctx, relationshipID)
	if err != nil {
		return nil, err
	}
	if dbRel == nil {
		return nil, nil
	}
	if dbRel.Source != string(model.RelationshipSourceUser) {
		return nil, errors.New(errcode.SchemaRelationshipNotEditable)
	}
	if len(fromColumns) > 0 {
		fromJSON, _ := json.Marshal(fromColumns)
		dbRel.FromColumns = string(fromJSON)
	}
	if len(toColumns) > 0 {
		toJSON, _ := json.Marshal(toColumns)
		dbRel.ToColumns = string(toJSON)
	}
	if viaTableID != nil {
		dbRel.ViaTableID = viaTableID
	}
	if err := s.store.UpdateSchemaRelationship(ctx, dbRel); err != nil {
		return nil, err
	}
	return dbRelToModel(dbRel), nil
}

// DeleteManualRelationship 删除手动关系（仅 source=user 可删除）。
func (s *Service) DeleteManualRelationship(ctx context.Context, relationshipID string) error {
	if s == nil || s.store == nil {
		return errors.New("schema service not initialized")
	}
	dbRel, err := s.store.GetSchemaRelationshipByID(ctx, relationshipID)
	if err != nil {
		return err
	}
	if dbRel == nil {
		return errors.New(errcode.SchemaRelationshipNotFound)
	}
	if dbRel.Source != string(model.RelationshipSourceUser) {
		return errors.New(errcode.SchemaRelationshipNotEditable)
	}
	return s.store.DeleteSchemaRelationship(ctx, relationshipID)
}

func dbRelToModel(r *dbstore.SchemaRelationship) *model.Relationship {
	if r == nil {
		return nil
	}
	var fromCols, toCols []string
	if r.FromColumns != "" {
		_ = json.Unmarshal([]byte(r.FromColumns), &fromCols)
	}
	if r.ToColumns != "" {
		_ = json.Unmarshal([]byte(r.ToColumns), &toCols)
	}
	return &model.Relationship{
		ID:             r.ID,
		SnapshotID:     r.SnapshotID,
		Source:         model.RelationshipSource(r.Source),
		FromTableID:    r.FromTableID,
		ToTableID:      r.ToTableID,
		FKConstraintID: r.FKConstraintID,
		FromColumns:    fromCols,
		ToColumns:      toCols,
		ViaTableID:     r.ViaTableID,
	}
}

func (s *Service) toModelJob(j *dbstore.SchemaScanJob) *model.SchemaScanJob {
	if j == nil {
		return nil
	}
	var startedAt, completedAt *time.Time
	if j.StartedAt != nil {
		t := j.StartedAt.Time()
		startedAt = &t
	}
	if j.CompletedAt != nil {
		t := j.CompletedAt.Time()
		completedAt = &t
	}

	filter := map[string]any(nil)
	if j.Filter != "" {
		_ = json.Unmarshal([]byte(j.Filter), &filter)
	}

	job := &model.SchemaScanJob{
		ID:             j.ID,
		ConnectionID:   j.ConnectionID,
		DatasourceType: model.DatasourceType(j.DatasourceType),
		RequestedBy:    j.RequestedBy,
		RequestedAt:    j.RequestedAt.Time(),
		StartedAt:      startedAt,
		CompletedAt:    completedAt,
		Status:         model.SchemaScanStatus(j.Status),
		Mode:           model.SchemaScanMode(j.Mode),
		Filter:         filter,
		TablesScanned:  j.TablesScanned,
		ColumnsScanned: j.ColumnsScanned,
		ErrorCode:      "",
		ErrorMessage:   "",
		SnapshotID:     "",
	}
	if j.ErrorCode != nil {
		job.ErrorCode = *j.ErrorCode
	}
	if j.ErrorMessage != nil {
		job.ErrorMessage = *j.ErrorMessage
	}
	if j.SnapshotID != nil {
		job.SnapshotID = *j.SnapshotID
	}
	return job
}

// toDBAggregate 将抽象模型聚合转换为 dbstore 模型集合；不修改原始 agg。
func toDBAggregate(
	agg *model.SchemaSnapshotAggregate,
	scanJobID string,
) (*dbstore.SchemaSnapshot, []dbstore.SchemaTable, []dbstore.SchemaColumn, []dbstore.SchemaConstraint, []dbstore.SchemaRelationship) {
	sn := agg.Snapshot

	var schemaVersion *string
	if sn.SchemaVersion != "" {
		v := sn.SchemaVersion
		schemaVersion = &v
	}

	dbSnapshot := &dbstore.SchemaSnapshot{
		ID:               sn.ID,
		ConnectionID:     sn.ConnectionID,
		DatasourceType:   string(sn.DatasourceType),
		ScanJobID:        scanJobID,
		CreatedAt:        dbstore.DateTime(sn.CreatedAt),
		SchemaVersion:    schemaVersion,
		TablesCount:      sn.TablesCount,
		ColumnsCount:     sn.ColumnsCount,
		HasRelationships: sn.HasRelationships,
	}

	dbTables := make([]dbstore.SchemaTable, len(agg.Tables))
	for i, t := range agg.Tables {
		dbTables[i] = dbstore.SchemaTable{
			ID:          t.ID,
			SnapshotID:  t.SnapshotID,
			SchemaName:  t.SchemaName,
			TableName:   t.TableName,
			RowEstimate: t.RowEstimate,
			Comment:     t.Comment,
		}
	}

	dbColumns := make([]dbstore.SchemaColumn, len(agg.Columns))
	for i, c := range agg.Columns {
		dbColumns[i] = dbstore.SchemaColumn{
			ID:                 c.ID,
			TableID:            c.TableID,
			ColumnName:         c.ColumnName,
			OrdinalPosition:    c.OrdinalPosition,
			DataType:           c.DataType,
			NativeType:         c.NativeType,
			IsNullable:         c.IsNullable,
			IsPrimaryKey:       c.IsPrimaryKey,
			PKConstraintID:     c.PKConstraintID,
			IsUnique:           c.IsUnique,
			UniqueConstraintID: c.UniqueConstraintID,
			IsAutoIncrement:    c.IsAutoIncrement,
			DefaultValue:       c.DefaultValue,
			Comment:            c.Comment,
		}
	}

	dbConstraints := make([]dbstore.SchemaConstraint, len(agg.Constraints))
	for i, cons := range agg.Constraints {
		colsJSON, _ := json.Marshal(cons.Columns)
		dbConstraints[i] = dbstore.SchemaConstraint{
			ID:      cons.ID,
			TableID: cons.TableID,
			Name:    cons.Name,
			Type:    cons.Type,
			Columns: string(colsJSON),
		}
	}

	dbRels := make([]dbstore.SchemaRelationship, len(agg.Relationships))
	for i, r := range agg.Relationships {
		fromJSON, _ := json.Marshal(r.FromColumns)
		toJSON, _ := json.Marshal(r.ToColumns)
		dbRels[i] = dbstore.SchemaRelationship{
			ID:             r.ID,
			SnapshotID:     r.SnapshotID,
			Source:         string(r.Source),
			FromTableID:    r.FromTableID,
			ToTableID:      r.ToTableID,
			FKConstraintID: r.FKConstraintID,
			FromColumns:    string(fromJSON),
			ToColumns:      string(toJSON),
			ViaTableID:     r.ViaTableID,
		}
	}

	return dbSnapshot, dbTables, dbColumns, dbConstraints, dbRels
}
