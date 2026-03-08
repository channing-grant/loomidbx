package schema

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/logger"
)

const moduleSchemaScan = "SchemaScan"

// Logger 封装 Schema 扫描相关的运行日志与审计记录。
// 符合章程：模块=SchemaScan，记录连接 ID、数据源类型、表/列数统计、耗时、错误码；
// 任务/安全审计记录谁何时对哪连接发起扫描及结果，不记录表/列名等敏感信息。
type Logger struct {
	log     *slog.Logger
	auditor audit.Recorder
}

// NewLogger 创建带 SchemaScan 模块字段的日志器与审计封装。
func NewLogger(base *slog.Logger, recorder audit.Recorder) *Logger {
	if base == nil {
		base = slog.Default()
	}
	return &Logger{
		log:     logger.WithModule(base, moduleSchemaScan),
		auditor: recorder,
	}
}

// RecordScanStart 记录一次扫描的开始事件（不含表/列统计）。
func (l *Logger) RecordScanStart(ctx context.Context, connectionID, datasourceType string) {
	if l == nil {
		return
	}
	log := logger.FromContext(ctx, l.log).With(
		"connection_id", connectionID,
		"datasource_type", datasourceType,
	)
	log.Info("schema scan started")

	if l.auditor != nil {
		l.auditor.Record(ctx, audit.Event{
			Type:    audit.SCHEMA_SCAN,
			Module:  moduleSchemaScan,
			Result:  "started",
			Message: fmt.Sprintf("schema scan started for connection %s", connectionID),
		})
	}
}

// RecordScanCompleted 记录一次扫描完成事件（成功或失败），包含表/列数量、耗时与错误码。
func (l *Logger) RecordScanCompleted(
	ctx context.Context,
	connectionID, datasourceType string,
	tablesCount, columnsCount int,
	duration time.Duration,
	errorCode string,
) {
	if l == nil {
		return
	}
	fields := []any{
		"connection_id", connectionID,
		"datasource_type", datasourceType,
		"tables_scanned", tablesCount,
		"columns_scanned", columnsCount,
		"duration_ms", duration.Milliseconds(),
	}
	if errorCode != "" {
		fields = append(fields, logger.SafeKV("error_code", errorCode))
	}
	log := logger.FromContext(ctx, l.log).With(fields...)
	if errorCode == "" {
		log.Info("schema scan completed")
	} else {
		log.Warn("schema scan failed")
	}

	if l.auditor != nil {
		result := "success"
		msg := fmt.Sprintf("schema scan completed for connection %s (tables=%d, columns=%d)", connectionID, tablesCount, columnsCount)
		if errorCode != "" {
			result = "failed"
			// 使用统一错误码映射的人类信息，避免泄露底层错误细节。
			msg = fmt.Sprintf("schema scan failed for connection %s: %s", connectionID, errcode.Message(errorCode))
		}
		l.auditor.Record(ctx, audit.Event{
			Type:      audit.SCHEMA_SCAN,
			Module:    moduleSchemaScan,
			Result:    result,
			ErrorCode: errorCode,
			Message:   msg,
		})
	}
}

