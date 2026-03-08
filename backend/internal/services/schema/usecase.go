package schema

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/microsoft/go-mssqldb"
	go_ora "github.com/sijms/go-ora/v2"

	dbSchemaInspector "loomidbx/backend/internal/db/schema_inspector"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/model"
)

// ScanUsecase 组装连接解析、SchemaInspector 调用与任务持久化，作为扫描用例入口。
type ScanUsecase struct {
	resolver          *ConnectionResolver
	service           *Service
	logger            *Logger
	maxDurationSecond int
}

// NewScanUsecase 创建扫描用例。
// maxDurationSecond 为单次扫描允许的最大持续时间（秒），通常来源于配置 cfg.Schema.Scan.MaxDurationSeconds。
func NewScanUsecase(
	resolver *ConnectionResolver,
	service *Service,
	logger *Logger,
	maxDurationSecond int,
) *ScanUsecase {
	if maxDurationSecond <= 0 {
		maxDurationSecond = 120
	}
	return &ScanUsecase{
		resolver:          resolver,
		service:           service,
		logger:            logger,
		maxDurationSecond: maxDurationSecond,
	}
}

// TriggerScanInput 为触发扫描的输入。
type TriggerScanInput struct {
	ConnectionID string
	RequestedBy  string
	Mode         model.SchemaScanMode
	Filter       map[string]any
}

// ScanJobConflictError 表示同一连接上已存在活动扫描任务（pending/running）。
// 调用方可据此返回 409 并在响应中附带 ExistingJob。
type ScanJobConflictError struct {
	ExistingJob *model.SchemaScanJob
}

func (e *ScanJobConflictError) Error() string {
	if e == nil || e.ExistingJob == nil {
		return "schema scan job conflict"
	}
	return fmt.Sprintf("schema scan job %s already %s for connection %s",
		e.ExistingJob.ID, e.ExistingJob.Status, e.ExistingJob.ConnectionID)
}

// TriggerScan 创建扫描任务并在后台启动实际扫描流程。
// 返回新建或已存在的 SchemaScanJob；若返回 *ScanJobConflictError，则表示应当返回 409。
func (u *ScanUsecase) TriggerScan(ctx context.Context, in TriggerScanInput) (*model.SchemaScanJob, error) {
	if u == nil || u.service == nil || u.resolver == nil {
		return nil, errors.New("schema scan usecase not initialized")
	}
	if in.ConnectionID == "" {
		return nil, errors.New("connectionID is required")
	}
	if in.Mode == "" {
		in.Mode = model.SchemaScanModeFull
	}

	// 1) 检查是否已有活动任务，若有则返回冲突错误。
	existing, err := u.service.FindActiveScanJobForConnection(ctx, in.ConnectionID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, &ScanJobConflictError{ExistingJob: existing}
	}

	// 2) 解析连接与数据源类型；不支持的类型或不存在的连接直接返回错误。
	handle, err := u.resolver.Resolve(ctx, in.ConnectionID)
	if err != nil {
		return nil, err
	}

	// 3) 创建 pending 任务记录。
	job, err := u.service.CreateScanJob(ctx, CreateScanJobInput{
		ConnectionID:   handle.ConnectionID,
		DatasourceType: handle.DatasourceType,
		RequestedBy:    in.RequestedBy,
		Mode:           in.Mode,
		Filter:         in.Filter,
	})
	if err != nil {
		return nil, err
	}

	// 4) 在后台启动实际扫描流程，避免阻塞 HTTP 请求。
	go u.runScan(job.ID, *handle, in)

	return job, nil
}

// runScan 在独立协程中执行实际扫描逻辑：打开连接、调用 SchemaInspector、落库并更新任务状态。
func (u *ScanUsecase) runScan(jobID string, handle ConnectionHandle, in TriggerScanInput) {
	// 使用独立的 context 与统一超时控制，避免受 HTTP 请求生命周期影响。
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(u.maxDurationSecond)*time.Second)
	defer cancel()

	// 标记任务为 running。
	job, err := u.service.MarkJobRunning(ctx, jobID)
	if err != nil {
		// 若无法标记为 running，则直接结束任务为失败。
		_, _ = u.service.CompleteJobFailure(ctx, jobID, errcode.SchemaConnectionFailed, errcode.Message(errcode.SchemaConnectionFailed), 0, 0)
		return
	}

	inspector, err := newInspectorFor(handle.DatasourceType)
	if err != nil {
		_, _ = u.service.CompleteJobFailure(ctx, jobID, errcode.SchemaUnsupportedDatasourceType, errcode.Message(errcode.SchemaUnsupportedDatasourceType), 0, 0)
		return
	}

	dsn, err := buildScanDSN(handle)
	if err != nil {
		_, _ = u.service.CompleteJobFailure(ctx, jobID, errcode.SchemaConnectionFailed, errcode.Message(errcode.SchemaConnectionFailed), 0, 0)
		return
	}

	db, err := sql.Open(handle.Driver, dsn)
	if err != nil {
		_, _ = u.service.CompleteJobFailure(ctx, jobID, errcode.SchemaConnectionFailed, errcode.Message(errcode.SchemaConnectionFailed), 0, 0)
		return
	}
	defer db.Close()

	// 仅需少量连接即可完成扫描。
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(2)

	opts := dbSchemaInspector.InspectOptions{
		ConnectionID:   handle.ConnectionID,
		DatasourceType: handle.DatasourceType,
		Mode:           in.Mode,
		Filter:         in.Filter,
	}

	agg, err := inspector.Inspect(ctx, db, opts)
	if err != nil {
		code := classifyScanError(err, ctx)
		_, _ = u.service.CompleteJobFailure(ctx, jobID, code, errcode.Message(code), job.TablesScanned, job.ColumnsScanned)
		return
	}

	// 将 CreatedAt / ConnectionID / DatasourceType 等补齐，确保与持久化层预期对齐。
	now := time.Now().UTC()
	agg.Snapshot.CreatedAt = now
	if agg.Snapshot.ConnectionID == "" {
		agg.Snapshot.ConnectionID = handle.ConnectionID
	}
	if agg.Snapshot.DatasourceType == "" {
		agg.Snapshot.DatasourceType = handle.DatasourceType
	}

	if _, err := u.service.CompleteJobSuccess(ctx, jobID, agg); err != nil {
		tablesScanned, columnsScanned := len(agg.Tables), len(agg.Columns)
		_, _ = u.service.CompleteJobFailure(ctx, jobID, errcode.SchemaPersistenceFailed, err.Error(), tablesScanned, columnsScanned)
	}
}

// newInspectorFor 根据数据源类型创建对应的 SchemaInspector 实例。
func newInspectorFor(t model.DatasourceType) (dbSchemaInspector.SchemaInspector, error) {
	switch t {
	case model.DatasourceMySQL:
		return dbSchemaInspector.NewMySQLInspector(), nil
	case model.DatasourcePostgres:
		return dbSchemaInspector.NewPostgresInspector(), nil
	case model.DatasourceSQLServer:
		return dbSchemaInspector.NewSQLServerInspector(), nil
	case model.DatasourceOracle:
		return dbSchemaInspector.NewOracleInspector(), nil
	default:
		return nil, fmt.Errorf("schema inspector not implemented for datasource type %q", t)
	}
}

// buildScanDSN 构造用于 Schema 扫描的只读数据库连接串。
// 实现与 connections 包中的拨测逻辑保持一致，避免在日志或错误信息中泄露敏感凭据。
func buildScanDSN(handle ConnectionHandle) (string, error) {
	addr := fmt.Sprintf("%s:%d", handle.Host, handle.Port)
	dbName := handle.Database
	if dbName == "" {
		dbName = "test"
	}
	switch handle.Driver {
	case "mysql":
		// 使用 DSN 格式，避免密码出现在可读错误中由驱动直接返回。
		return fmt.Sprintf("%s:%s@tcp(%s)/%s?timeout=9s", handle.Username, handle.Password, addr, dbName), nil
	case "postgres", "postgresql":
		return fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable&connect_timeout=9", handle.Username, handle.Password, addr, dbName), nil
	case "sqlserver":
		// sqlserver://user:pass@host:port?database=db
		return fmt.Sprintf("sqlserver://%s:%s@%s?database=%s&connection+timeout=9&encrypt=disable", handle.Username, handle.Password, addr, dbName), nil
	case "oracle":
		// go-ora 使用 BuildUrl(server, port, serviceName, user, password, nil)。
		return go_ora.BuildUrl(handle.Host, handle.Port, dbName, handle.Username, handle.Password, nil), nil
	default:
		return "", fmt.Errorf("unsupported driver %q for schema scan", handle.Driver)
	}
}

// classifyScanError 将底层错误与 context 状态归类为统一错误码。
func classifyScanError(err error, ctx context.Context) string {
	if errors.Is(err, context.DeadlineExceeded) || ctx.Err() == context.DeadlineExceeded {
		return errcode.SchemaTimeout
	}
	// 未来可在此补充更精细的权限错误判断逻辑。
	return errcode.SchemaConnectionFailed
}

