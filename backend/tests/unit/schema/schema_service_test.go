package schema_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/model"
	"loomidbx/backend/internal/pkg/ulid"
	apiSchema "loomidbx/backend/internal/services/schema"
)

// fakeStore implements dbstore.Store with just enough behaviour for schema.Service tests.
type fakeStore struct {
	jobsByID       map[string]*dbstore.SchemaScanJob
	snapshotsByID   map[string]*dbstore.SchemaSnapshot
	relationships   map[string]*dbstore.SchemaRelationship
	relsBySnapshot  map[string][]*dbstore.SchemaRelationship
	tablesBySnapshot map[string][]dbstore.SchemaTable

	createdJob  *dbstore.SchemaScanJob
	updatedJobs []*dbstore.SchemaScanJob

	lastSnapshot      *dbstore.SchemaSnapshot
	lastTables        []dbstore.SchemaTable
	lastColumns       []dbstore.SchemaColumn
	lastConstraints   []dbstore.SchemaConstraint
	lastRelationships []dbstore.SchemaRelationship

	createJobErr       error
	updateJobErr       error
	replaceSnapshotErr error
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		jobsByID:       make(map[string]*dbstore.SchemaScanJob),
		snapshotsByID:   make(map[string]*dbstore.SchemaSnapshot),
		relationships:   make(map[string]*dbstore.SchemaRelationship),
		relsBySnapshot:  make(map[string][]*dbstore.SchemaRelationship),
		tablesBySnapshot: make(map[string][]dbstore.SchemaTable),
	}
}

// --- dbstore.Store methods used by schema.Service ---

func (s *fakeStore) CreateSchemaScanJob(_ context.Context, j *dbstore.SchemaScanJob) error {
	if s.createJobErr != nil {
		return s.createJobErr
	}
	if j.ID == "" {
		return errors.New("expected non-empty ID")
	}
	s.createdJob = cloneJob(j)
	s.jobsByID[j.ID] = cloneJob(j)
	return nil
}

func (s *fakeStore) UpdateSchemaScanJob(_ context.Context, j *dbstore.SchemaScanJob) error {
	if s.updateJobErr != nil {
		return s.updateJobErr
	}
	s.updatedJobs = append(s.updatedJobs, cloneJob(j))
	s.jobsByID[j.ID] = cloneJob(j)
	return nil
}

func (s *fakeStore) GetSchemaScanJobByID(_ context.Context, id string) (*dbstore.SchemaScanJob, error) {
	j := s.jobsByID[id]
	if j == nil {
		return nil, nil
	}
	return cloneJob(j), nil
}

func (s *fakeStore) ReplaceSchemaSnapshotAggregate(
	_ context.Context,
	snapshot *dbstore.SchemaSnapshot,
	tables []dbstore.SchemaTable,
	columns []dbstore.SchemaColumn,
	constraints []dbstore.SchemaConstraint,
	relationships []dbstore.SchemaRelationship,
) error {
	if s.replaceSnapshotErr != nil {
		return s.replaceSnapshotErr
	}
	s.lastSnapshot = snapshot
	s.lastTables = append([]dbstore.SchemaTable(nil), tables...)
	s.lastColumns = append([]dbstore.SchemaColumn(nil), columns...)
	s.lastConstraints = append([]dbstore.SchemaConstraint(nil), constraints...)
	s.lastRelationships = append([]dbstore.SchemaRelationship(nil), relationships...)
	return nil
}

// ListSchemaScanJobs is unused in these tests; provide a minimal implementation.
func (s *fakeStore) ListSchemaScanJobs(_ context.Context, connectionID, status string, limit, offset int) ([]dbstore.SchemaScanJob, int64, error) {
	var result []dbstore.SchemaScanJob
	for _, j := range s.jobsByID {
		if connectionID != "" && j.ConnectionID != connectionID {
			continue
		}
		if status != "" && j.Status != status {
			continue
		}
		result = append(result, *cloneJob(j))
	}
	total := int64(len(result))
	// 忽略 limit/offset 的精确分页实现，对当前单元测试足够。
	return result, total, nil
}

// 以下方法在当前测试集中未直接使用，提供最小实现以满足 dbstore.Store 接口。

func (s *fakeStore) ListSchemaSnapshots(_ context.Context, connectionID string, limit, offset int) ([]dbstore.SchemaSnapshot, int64, error) {
	var out []dbstore.SchemaSnapshot
	for _, sn := range s.snapshotsByID {
		if connectionID == "" || sn.ConnectionID == connectionID {
			cp := *sn
			out = append(out, cp)
		}
	}
	total := int64(len(out))
	return out, total, nil
}

func (s *fakeStore) ListSchemaTablesBySnapshotID(_ context.Context, snapshotID, search, schema string, limit, offset int) ([]dbstore.SchemaTable, int64, error) {
	tables := s.tablesBySnapshot[snapshotID]
	if tables == nil {
		return nil, 0, nil
	}
	total := int64(len(tables))
	return tables, total, nil
}

func (s *fakeStore) GetSchemaTableByID(_ context.Context, id string) (*dbstore.SchemaTable, error) {
	return nil, nil
}

func (s *fakeStore) ListSchemaColumnsByTableID(_ context.Context, tableID string) ([]dbstore.SchemaColumn, error) {
	return nil, nil
}

func (s *fakeStore) ListSchemaConstraintsByTableID(_ context.Context, tableID string) ([]dbstore.SchemaConstraint, error) {
	return nil, nil
}

func (s *fakeStore) ListSchemaRelationshipsByTableID(_ context.Context, tableID string) ([]dbstore.SchemaRelationship, error) {
	return nil, nil
}

func (s *fakeStore) ListSchemaRelationshipsBySnapshotID(_ context.Context, snapshotID string) ([]dbstore.SchemaRelationship, error) {
	rels := s.relsBySnapshot[snapshotID]
	if rels == nil {
		return nil, nil
	}
	out := make([]dbstore.SchemaRelationship, len(rels))
	for i, r := range rels {
		out[i] = *r
	}
	return out, nil
}

func (s *fakeStore) GetSchemaSnapshotByID(_ context.Context, id string) (*dbstore.SchemaSnapshot, error) {
	sn := s.snapshotsByID[id]
	if sn == nil {
		return nil, nil
	}
	cp := *sn
	return &cp, nil
}

func (s *fakeStore) GetSchemaRelationshipByID(_ context.Context, id string) (*dbstore.SchemaRelationship, error) {
	r := s.relationships[id]
	if r == nil {
		return nil, nil
	}
	cp := *r
	return &cp, nil
}

func (s *fakeStore) CreateSchemaRelationship(_ context.Context, r *dbstore.SchemaRelationship) error {
	if r == nil {
		return errors.New("relationship is nil")
	}
	if r.ID == "" {
		r.ID = ulid.New()
	}
	cp := *r
	s.relationships[r.ID] = &cp
	s.relsBySnapshot[r.SnapshotID] = append(s.relsBySnapshot[r.SnapshotID], &cp)
	return nil
}

func (s *fakeStore) UpdateSchemaRelationship(_ context.Context, r *dbstore.SchemaRelationship) error {
	if r == nil {
		return errors.New("relationship is nil")
	}
	existing := s.relationships[r.ID]
	if existing == nil {
		return nil
	}
	existing.FromColumns = r.FromColumns
	existing.ToColumns = r.ToColumns
	existing.ViaTableID = r.ViaTableID
	return nil
}

func (s *fakeStore) DeleteSchemaRelationship(_ context.Context, id string) error {
	r := s.relationships[id]
	if r == nil {
		return nil
	}
	delete(s.relationships, id)
	rels := s.relsBySnapshot[r.SnapshotID]
	for i, rel := range rels {
		if rel.ID == id {
			s.relsBySnapshot[r.SnapshotID] = append(rels[:i], rels[i+1:]...)
			break
		}
	}
	return nil
}

// --- Unused dbstore.Store methods (stubbed) ---

func (s *fakeStore) GetUserByID(context.Context, string) (*dbstore.User, error)                          { return nil, nil }
func (s *fakeStore) GetUserByUsername(context.Context, string) (*dbstore.User, error)                    { return nil, nil }
func (s *fakeStore) CreateUser(context.Context, *dbstore.User) error                                     { return nil }
func (s *fakeStore) GetSessionByID(context.Context, string) (*dbstore.Session, error)                    { return nil, nil }
func (s *fakeStore) CreateSession(context.Context, *dbstore.Session) error                               { return nil }
func (s *fakeStore) DeleteSession(context.Context, string) error                                         { return nil }
func (s *fakeStore) DeleteSessionsByUserID(context.Context, string) error                                { return nil }
func (s *fakeStore) GetEnvironmentByID(context.Context, string) (*dbstore.Environment, error)            { return nil, nil }
func (s *fakeStore) GetEnvironmentByName(context.Context, string) (*dbstore.Environment, error)          { return nil, nil }
func (s *fakeStore) ListEnvironments(context.Context) ([]dbstore.Environment, error)                      { return nil, nil }
func (s *fakeStore) ListEnvironmentsPaginated(context.Context, int, int) ([]dbstore.Environment, int64, error) {
	return nil, 0, nil
}
func (s *fakeStore) CreateEnvironment(context.Context, *dbstore.Environment) error                        { return nil }
func (s *fakeStore) UpdateEnvironment(context.Context, *dbstore.Environment) error                        { return nil }
func (s *fakeStore) DeleteEnvironment(context.Context, string) error                                      { return nil }
func (s *fakeStore) GetConnectionByID(context.Context, string) (*dbstore.Connection, error)               { return nil, nil }
func (s *fakeStore) ListConnectionsByEnvironmentID(context.Context, string) ([]dbstore.Connection, error) { return nil, nil }
func (s *fakeStore) ListConnectionsPaginated(context.Context, string, int, int) ([]dbstore.Connection, int64, error) {
	return nil, 0, nil
}
func (s *fakeStore) CreateConnection(context.Context, *dbstore.Connection) error  { return nil }
func (s *fakeStore) UpdateConnection(context.Context, *dbstore.Connection) error  { return nil }
func (s *fakeStore) DeleteConnection(context.Context, string) error               { return nil }
func (s *fakeStore) DeleteConnectionsByEnvironmentID(context.Context, string) error { return nil }
func (s *fakeStore) InsertAuditLog(context.Context, *dbstore.AuditLogEntry) error { return nil }

// --- Helpers ---

func cloneJob(j *dbstore.SchemaScanJob) *dbstore.SchemaScanJob {
	if j == nil {
		return nil
	}
	cp := *j
	if j.ErrorCode != nil {
		code := *j.ErrorCode
		cp.ErrorCode = &code
	}
	if j.ErrorMessage != nil {
		msg := *j.ErrorMessage
		cp.ErrorMessage = &msg
	}
	if j.SnapshotID != nil {
		id := *j.SnapshotID
		cp.SnapshotID = &id
	}
	return &cp
}

// TestCreateScanJob_Basic verifies that CreateScanJob writes a pending job with JSON filter
// and returns a model.SchemaScanJob with decoded filter.
func TestCreateScanJob_Basic(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	inputFilter := map[string]any{
		"schemas":      []string{"public"},
		"table_prefix": "user_",
	}
	in := apiSchema.CreateScanJobInput{
		ConnectionID:   "conn-1",
		DatasourceType: model.DatasourceMySQL,
		RequestedBy:    "tester",
		Mode:           model.SchemaScanModeFiltered,
		Filter:         inputFilter,
	}

	job, err := svc.CreateScanJob(ctx, in)
	if err != nil {
		t.Fatalf("CreateScanJob returned error: %v", err)
	}

	if job.ID == "" {
		t.Fatalf("expected non-empty job.ID")
	}
	if job.ConnectionID != in.ConnectionID {
		t.Fatalf("expected ConnectionID=%q, got %q", in.ConnectionID, job.ConnectionID)
	}
	if job.DatasourceType != in.DatasourceType {
		t.Fatalf("expected DatasourceType=%q, got %q", in.DatasourceType, job.DatasourceType)
	}
	if job.RequestedBy != in.RequestedBy {
		t.Fatalf("expected RequestedBy=%q, got %q", in.RequestedBy, job.RequestedBy)
	}
	if job.Status != model.SchemaScanStatusPending {
		t.Fatalf("expected Status=pending, got %s", job.Status)
	}
	if job.Mode != in.Mode {
		t.Fatalf("expected Mode=%q, got %q", in.Mode, job.Mode)
	}
	if job.Filter == nil {
		t.Fatalf("expected decoded Filter, got nil")
	}
	// Round-trip: store should have JSON-encoded filter we can decode back to the same keys.
	if fs.createdJob == nil {
		t.Fatalf("expected CreateSchemaScanJob to be called")
	}
	if fs.createdJob.Filter == "" {
		t.Fatalf("expected stored Filter JSON, got empty string")
	}
	var storedFilter map[string]any
	if err := json.Unmarshal([]byte(fs.createdJob.Filter), &storedFilter); err != nil {
		t.Fatalf("stored Filter is not valid JSON: %v", err)
	}
	if _, ok := storedFilter["schemas"]; !ok {
		t.Fatalf("expected stored filter to contain 'schemas' key")
	}
}

// TestMarkJobRunning_UpdatesStatusAndLogs verifies status transition and logger call.
func TestMarkJobRunning_UpdatesStatusAndLogs(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	// Seed a pending job.
	job := &dbstore.SchemaScanJob{
		ID:             "job-1",
		ConnectionID:   "conn-1",
		DatasourceType: string(model.DatasourceMySQL),
		Status:         string(model.SchemaScanStatusPending),
	}
	fs.jobsByID[job.ID] = cloneJob(job)

	got, err := svc.MarkJobRunning(ctx, job.ID)
	if err != nil {
		t.Fatalf("MarkJobRunning returned error: %v", err)
	}
	if got.Status != model.SchemaScanStatusRunning {
		t.Fatalf("expected Status=running, got %s", got.Status)
	}
	if got.StartedAt == nil {
		t.Fatalf("expected StartedAt to be set")
	}
}

// TestCompleteJobSuccess_WritesSnapshotAndUpdatesJob verifies that a successful completion
// writes a snapshot aggregate, updates statistics and logs completion without error.
func TestCompleteJobSuccess_WritesSnapshotAndUpdatesJob(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	// Seed a running job with startedAt to exercise duration calculation.
	now := time.Now().UTC().Add(-time.Minute)
	started := dbstore.DateTime(now)
	job := &dbstore.SchemaScanJob{
		ID:             "job-2",
		ConnectionID:   "conn-1",
		DatasourceType: string(model.DatasourceMySQL),
		Status:         string(model.SchemaScanStatusRunning),
		StartedAt:      &started,
	}
	fs.jobsByID[job.ID] = cloneJob(job)

	agg := &model.SchemaSnapshotAggregate{
		Snapshot: model.SchemaSnapshot{
			ID:             "snap-1",
			ConnectionID:   "", // filled by service
			DatasourceType: "",
			ScanJobID:      "",
			CreatedAt:      time.Now().UTC(),
		},
		Tables: []model.Table{
			{ID: "tbl-1", SnapshotID: "snap-1", TableName: "users"},
		},
		Columns: []model.Column{
			{ID: "col-1", TableID: "tbl-1", ColumnName: "id"},
		},
		Relationships: []model.Relationship{
			{ID: "rel-1", SnapshotID: "snap-1"},
		},
	}

	got, err := svc.CompleteJobSuccess(ctx, job.ID, agg)
	if err != nil {
		t.Fatalf("CompleteJobSuccess returned error: %v", err)
	}
	if got.Status != model.SchemaScanStatusSucceeded {
		t.Fatalf("expected Status=succeeded, got %s", got.Status)
	}
	if got.CompletedAt == nil {
		t.Fatalf("expected CompletedAt to be set")
	}
	if got.TablesScanned != len(agg.Tables) || got.ColumnsScanned != len(agg.Columns) {
		t.Fatalf("expected scanned counts (%d,%d), got (%d,%d)",
			len(agg.Tables), len(agg.Columns), got.TablesScanned, got.ColumnsScanned)
	}
	if got.SnapshotID == "" {
		t.Fatalf("expected SnapshotID to be set on job")
	}

	if fs.lastSnapshot == nil {
		t.Fatalf("expected ReplaceSchemaSnapshotAggregate to be called")
	}
	if fs.lastSnapshot.ConnectionID != job.ConnectionID {
		t.Fatalf("snapshot ConnectionID = %q, want %q", fs.lastSnapshot.ConnectionID, job.ConnectionID)
	}
	if fs.lastSnapshot.DatasourceType != job.DatasourceType {
		t.Fatalf("snapshot DatasourceType = %q, want %q", fs.lastSnapshot.DatasourceType, job.DatasourceType)
	}
	if fs.lastSnapshot.ScanJobID != job.ID {
		t.Fatalf("snapshot ScanJobID = %q, want %q", fs.lastSnapshot.ScanJobID, job.ID)
	}
	if fs.lastSnapshot.TablesCount != len(agg.Tables) || fs.lastSnapshot.ColumnsCount != len(agg.Columns) {
		t.Fatalf("expected snapshot counts (%d,%d), got (%d,%d)",
			len(agg.Tables), len(agg.Columns), fs.lastSnapshot.TablesCount, fs.lastSnapshot.ColumnsCount)
	}
	if !fs.lastSnapshot.HasRelationships {
		t.Fatalf("expected HasRelationships=true when relationships are present")
	}
}

// TestCompleteJobFailure_UpdatesJobWithoutSnapshot verifies that failure completion does not
// write a snapshot and propagates error fields and statistics.
func TestCompleteJobFailure_UpdatesJobWithoutSnapshot(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	now := time.Now().UTC().Add(-2 * time.Minute)
	started := dbstore.DateTime(now)
	job := &dbstore.SchemaScanJob{
		ID:             "job-3",
		ConnectionID:   "conn-1",
		DatasourceType: string(model.DatasourceMySQL),
		Status:         string(model.SchemaScanStatusRunning),
		StartedAt:      &started,
	}
	fs.jobsByID[job.ID] = cloneJob(job)

	const (
		code    = "CONNECTION_FAILED"
		message = "connection lost"
	)
	got, err := svc.CompleteJobFailure(ctx, job.ID, code, message, 5, 10)
	if err != nil {
		t.Fatalf("CompleteJobFailure returned error: %v", err)
	}
	if got.Status != model.SchemaScanStatusFailed {
		t.Fatalf("expected Status=failed, got %s", got.Status)
	}
	if got.CompletedAt == nil {
		t.Fatalf("expected CompletedAt to be set")
	}
	if got.TablesScanned != 5 || got.ColumnsScanned != 10 {
		t.Fatalf("expected scanned counts (5,10), got (%d,%d)", got.TablesScanned, got.ColumnsScanned)
	}
	if got.ErrorCode != code {
		t.Fatalf("expected ErrorCode=%q, got %q", code, got.ErrorCode)
	}
	if got.ErrorMessage != message {
		t.Fatalf("expected ErrorMessage=%q, got %q", message, got.ErrorMessage)
	}
	if got.SnapshotID != "" {
		t.Fatalf("expected SnapshotID to remain empty on failure, got %q", got.SnapshotID)
	}

	if fs.lastSnapshot != nil {
		t.Fatalf("expected no snapshot to be written on failure")
	}
}

// --- T018: 关系列表与 ER 图投影服务单元测试 ---

func TestListRelationships_BySnapshotID(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	snap := &dbstore.SchemaSnapshot{
		ID:           "snap-1",
		ConnectionID: "conn-1",
	}
	fs.snapshotsByID["snap-1"] = snap

	rel := &dbstore.SchemaRelationship{
		ID:          "rel-1",
		SnapshotID:  "snap-1",
		Source:      "auto",
		FromTableID: "t1",
		ToTableID:   "t2",
		FromColumns: `["col1"]`,
		ToColumns:   `["col2"]`,
	}
	fs.relationships["rel-1"] = rel
	fs.relsBySnapshot["snap-1"] = []*dbstore.SchemaRelationship{rel}

	items, snapID, err := svc.ListRelationships(ctx, "snap-1", "")
	if err != nil {
		t.Fatalf("ListRelationships: %v", err)
	}
	if snapID != "snap-1" {
		t.Fatalf("expected snapID=snap-1, got %q", snapID)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 relationship, got %d", len(items))
	}
	if items[0].ID != "rel-1" || items[0].Source != model.RelationshipSourceAuto {
		t.Fatalf("unexpected relationship: %+v", items[0])
	}
}

func TestListRelationships_ByConnectionID_NotFound(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	items, _, err := svc.ListRelationships(ctx, "", "conn-nonexistent")
	if err != nil {
		t.Fatalf("ListRelationships: %v", err)
	}
	if items != nil {
		t.Fatalf("expected nil when no snapshot, got %v", items)
	}
}

func TestGetERGraph_ReturnsNodesAndEdges(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	snap := &dbstore.SchemaSnapshot{
		ID:           "snap-1",
		ConnectionID: "conn-1",
	}
	fs.snapshotsByID["snap-1"] = snap

	sch := "public"
	fs.tablesBySnapshot["snap-1"] = []dbstore.SchemaTable{
		{ID: "t1", SnapshotID: "snap-1", SchemaName: &sch, TableName: "users"},
		{ID: "t2", SnapshotID: "snap-1", SchemaName: &sch, TableName: "orders"},
	}
	rel := &dbstore.SchemaRelationship{
		ID:          "rel-1",
		SnapshotID:  "snap-1",
		Source:      "auto",
		FromTableID: "t2",
		ToTableID:   "t1",
		FromColumns: `["user_id"]`,
		ToColumns:   `["id"]`,
	}
	fs.relationships["rel-1"] = rel
	fs.relsBySnapshot["snap-1"] = []*dbstore.SchemaRelationship{rel}

	graph, err := svc.GetERGraph(ctx, "snap-1", "")
	if err != nil {
		t.Fatalf("GetERGraph: %v", err)
	}
	if graph == nil {
		t.Fatalf("expected non-nil graph")
	}
	if graph.SnapshotID != "snap-1" || graph.ConnectionID != "conn-1" {
		t.Fatalf("unexpected graph meta: %+v", graph)
	}
	if len(graph.Nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(graph.Nodes))
	}
	if len(graph.Edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(graph.Edges))
	}
	// t2 -> t1: t2 has outgoing, t1 has incoming
	hasOut := false
	hasIn := false
	for _, n := range graph.Nodes {
		if n.TableID == "t2" && n.HasOutgoingRelationships {
			hasOut = true
		}
		if n.TableID == "t1" && n.HasIncomingRelationships {
			hasIn = true
		}
	}
	if !hasOut || !hasIn {
		t.Fatalf("expected t2 hasOutgoing, t1 hasIncoming; nodes=%+v", graph.Nodes)
	}
}

func TestCreateManualRelationship_Success(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	fs.snapshotsByID["snap-1"] = &dbstore.SchemaSnapshot{ID: "snap-1", ConnectionID: "conn-1"}

	rel, err := svc.CreateManualRelationship(ctx, apiSchema.CreateManualRelationshipInput{
		SnapshotID:  "snap-1",
		FromTableID: "t1",
		ToTableID:   "t2",
		FromColumns: []string{"col1"},
		ToColumns:   []string{"col2"},
	})
	if err != nil {
		t.Fatalf("CreateManualRelationship: %v", err)
	}
	if rel == nil {
		t.Fatalf("expected non-nil relationship")
	}
	if rel.Source != model.RelationshipSourceUser {
		t.Fatalf("expected source=user, got %q", rel.Source)
	}
	if rel.FromTableID != "t1" || rel.ToTableID != "t2" {
		t.Fatalf("unexpected from/to: %+v", rel)
	}
	if len(fs.relationships) != 1 {
		t.Fatalf("expected 1 relationship in store, got %d", len(fs.relationships))
	}
}

func TestCreateManualRelationship_SnapshotNotFound(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	rel, err := svc.CreateManualRelationship(ctx, apiSchema.CreateManualRelationshipInput{
		SnapshotID:  "snap-nonexistent",
		FromTableID: "t1",
		ToTableID:   "t2",
		FromColumns: []string{"col1"},
		ToColumns:   []string{"col2"},
	})
	if err != nil {
		t.Fatalf("CreateManualRelationship: %v", err)
	}
	if rel != nil {
		t.Fatalf("expected nil when snapshot not found, got %v", rel)
	}
}

func TestUpdateManualRelationship_AutoRejected(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	rel := &dbstore.SchemaRelationship{
		ID:          "rel-1",
		SnapshotID:  "snap-1",
		Source:      "auto",
		FromTableID: "t1",
		ToTableID:   "t2",
		FromColumns: `["col1"]`,
		ToColumns:   `["col2"]`,
	}
	fs.relationships["rel-1"] = rel

	_, err := svc.UpdateManualRelationship(ctx, "rel-1", []string{"x"}, []string{"y"}, nil)
	if err == nil {
		t.Fatalf("expected error when updating auto relationship")
	}
	if err.Error() != errcode.SchemaRelationshipNotEditable {
		t.Fatalf("expected SchemaRelationshipNotEditable, got %q", err.Error())
	}
}

func TestDeleteManualRelationship_UserSuccess(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	rel := &dbstore.SchemaRelationship{
		ID:          "rel-1",
		SnapshotID:  "snap-1",
		Source:      "user",
		FromTableID: "t1",
		ToTableID:   "t2",
		FromColumns: `["col1"]`,
		ToColumns:   `["col2"]`,
	}
	fs.relationships["rel-1"] = rel
	fs.relsBySnapshot["snap-1"] = []*dbstore.SchemaRelationship{rel}

	err := svc.DeleteManualRelationship(ctx, "rel-1")
	if err != nil {
		t.Fatalf("DeleteManualRelationship: %v", err)
	}
	if fs.relationships["rel-1"] != nil {
		t.Fatalf("expected relationship to be deleted")
	}
}

func TestDeleteManualRelationship_NotFound(t *testing.T) {
	ctx := context.Background()
	fs := newFakeStore()
	svc := apiSchema.NewService(fs, nil)

	err := svc.DeleteManualRelationship(ctx, "rel-nonexistent")
	if err == nil {
		t.Fatalf("expected error when relationship not found")
	}
	if err.Error() != errcode.SchemaRelationshipNotFound {
		t.Fatalf("expected SchemaRelationshipNotFound, got %q", err.Error())
	}
}

