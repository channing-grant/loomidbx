/**
 * Schema 扫描与浏览相关 API 客户端封装。
 *
 * 对应后端 `specs/003-schema-scan/contracts/openapi.yaml` 中的 /schema/* 路由，
 * 统一处理包含 `errorCode` / `message` / `hint` 的错误响应结构。
 */

export interface SchemaApiError extends Error {
  errorCode: string;
  message: string;
  hint?: string | null;
  // 某些错误(如 409)可能附带额外字段，例如 existingJob
  [key: string]: unknown;
}

export type SchemaScanStatus =
  | "pending"
  | "running"
  | "succeeded"
  | "failed"
  | "cancelled";

export type SchemaScanMode = "full" | "filtered";

export interface SchemaScanFilter {
  schemas?: string[];
  tablePrefix?: string;
}

export interface SchemaScanJob {
  id: string;
  connectionId: string;
  datasourceType: "mysql" | "postgres" | "sqlserver" | "oracle";
  requestedBy: string;
  requestedAt: string;
  startedAt: string | null;
  completedAt: string | null;
  status: SchemaScanStatus;
  mode: SchemaScanMode;
  filter: SchemaScanFilter | null;
  tablesScanned: number;
  columnsScanned: number;
  errorCode: string | null;
  errorMessage: string | null;
  snapshotId: string | null;
}

export interface SchemaSnapshotOverview {
  snapshotId: string;
  connectionId: string;
  datasourceType: "mysql" | "postgres" | "sqlserver" | "oracle";
  createdAt: string;
  tablesCount: number;
  columnsCount: number;
  hasRelationships: boolean;
}

export interface TableSummary {
  id: string;
  schemaName: string | null;
  tableName: string;
  rowEstimate: number | null;
  comment: string | null;
}

export interface Column {
  id: string;
  columnName: string;
  ordinalPosition: number;
  dataType: string;
  nativeType: string;
  isNullable: boolean;
  isPrimaryKey: boolean;
  pkConstraintId: string | null;
  isUnique: boolean;
  uniqueConstraintId: string | null;
  isAutoIncrement: boolean;
  defaultValue: string | null;
  comment: string | null;
}

export type ConstraintType = "primary_key" | "unique";

export interface Constraint {
  id: string;
  name: string | null;
  type: ConstraintType;
  columns: string[];
}

export type RelationshipSource = "auto" | "user";

export interface Relationship {
  id: string;
  snapshotId: string;
  source: RelationshipSource;
  fromTableId: string;
  toTableId: string;
  fkConstraintId: string | null;
  fromColumns: string[];
  toColumns: string[];
  viaTableId: string | null;
}

export interface TableDetail {
  id: string;
  snapshotId: string;
  schemaName: string | null;
  tableName: string;
  rowEstimate: number | null;
  comment: string | null;
  columns: Column[];
  compositeConstraints: Constraint[];
  relationships: Relationship[];
}

export interface ErGraphNode {
  tableId: string;
  schemaName: string | null;
  tableName: string;
  rowEstimate: number | null;
  hasOutgoingRelationships: boolean;
  hasIncomingRelationships: boolean;
}

export interface ErGraphEdge {
  relationshipId: string;
  fromTableId: string;
  toTableId: string;
  source: RelationshipSource;
  viaTableId: string | null;
}

export interface ErGraph {
  snapshotId: string;
  connectionId: string;
  nodes: ErGraphNode[];
  edges: ErGraphEdge[];
}

export interface ListRelationshipsParams {
  snapshotId?: string;
  connectionId?: string;
}

export interface ListRelationshipsResponse {
  items: Relationship[];
}

export interface CreateRelationshipBody {
  snapshotId: string;
  fromTableId: string;
  toTableId: string;
  fromColumns: string[];
  toColumns: string[];
  viaTableId?: string | null;
}

export interface UpdateRelationshipBody {
  fromColumns?: string[];
  toColumns?: string[];
  viaTableId?: string | null;
}

export interface ListSchemaScanJobsParams {
  connectionId?: string;
  status?: SchemaScanStatus;
  limit?: number;
  offset?: number;
}

export interface ListSchemaScanJobsResponse {
  items: SchemaScanJob[];
  total: number;
}

export interface ListSchemaSnapshotsParams {
  connectionId?: string;
}

export interface ListSchemaSnapshotsResponse {
  items: SchemaSnapshotOverview[];
}

export interface ListTablesInSnapshotParams {
  search?: string;
  schema?: string;
  limit?: number;
  offset?: number;
}

export interface ListTablesInSnapshotResponse {
  items: TableSummary[];
  total: number;
  permissionLimited: boolean;
}

export interface TriggerSchemaScanBody {
  connectionId: string;
  mode?: SchemaScanMode;
  filter?: SchemaScanFilter;
}

/**
 * 根据当前环境推导后端 /api 根路径。
 * - 开发模式且设置了 VITE_API_BASE_URL: 使用该值
 * - 开发模式未设置: 认为前端与后端同源(dev 反向代理)
 * - 生产模式: 使用 window.location.origin
 */
const getBaseUrl = (): string => {
  if (import.meta.env.DEV && import.meta.env.VITE_API_BASE_URL) {
    return import.meta.env.VITE_API_BASE_URL;
  }
  if (import.meta.env.DEV) {
    return "";
  }
  return window.location.origin;
};

// 当前后端实现将 Schema API 挂载在 /api/v1 分组下。
const apiBase = () => `${getBaseUrl().replace(/\/$/, "")}/api/v1`;

const defaultFetchOpts: RequestInit = {
  credentials: "include",
  headers: { "Content-Type": "application/json" },
};

function buildQuery(params: Record<string, string | number | undefined>): string {
  const searchParams = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value === undefined || value === null) return;
    searchParams.set(key, String(value));
  });
  const s = searchParams.toString();
  return s ? `?${s}` : "";
}

async function parseJsonSafe(res: Response): Promise<unknown> {
  try {
    return await res.json();
  } catch {
    return null;
  }
}

async function handleSchemaResponse<T>(res: Response): Promise<T> {
  const json = (await parseJsonSafe(res)) as
    | (Partial<SchemaApiError> & { [key: string]: unknown })
    | null;

  if (!res.ok) {
    const error = new Error(
      (json && typeof json.message === "string" && json.message) ||
        `Schema API request failed with status ${res.status}`
    ) as SchemaApiError;
    error.errorCode =
      (json && typeof json.errorCode === "string" && json.errorCode) || "UNKNOWN";
    error.message = error.message || "Schema API request failed";
    if (json && "hint" in json) {
      error.hint =
        typeof (json as { hint?: unknown }).hint === "string"
          ? (json as { hint?: string }).hint
          : null;
    }
    if (json && typeof json === "object") {
      Object.entries(json).forEach(([key, value]) => {
        if (!(key in error)) {
          (error as Record<string, unknown>)[key] = value;
        }
      });
    }
    throw error;
  }

  return (json as T) ?? ({} as T);
}

/**
 * POST /api/schema/scan
 *
 * 触发一次 Schema 扫描任务。成功时返回 SchemaScanJob；
 * 若返回 409，则抛出 SchemaApiError，可能包含 existingJob 字段。
 */
export async function triggerSchemaScan(
  body: TriggerSchemaScanBody
): Promise<SchemaScanJob> {
  const res = await fetch(`${apiBase()}/schema/scan`, {
    ...defaultFetchOpts,
    method: "POST",
    body: JSON.stringify(body),
  });
  return handleSchemaResponse<SchemaScanJob>(res);
}

/**
 * GET /api/schema/scan/jobs
 */
export async function listSchemaScanJobs(
  params: ListSchemaScanJobsParams = {}
): Promise<ListSchemaScanJobsResponse> {
  const query = buildQuery({
    connectionId: params.connectionId,
    status: params.status,
    limit: params.limit ?? 50,
    offset: params.offset ?? 0,
  });
  const res = await fetch(`${apiBase()}/schema/scan/jobs${query}`, {
    ...defaultFetchOpts,
    method: "GET",
  });
  return handleSchemaResponse<ListSchemaScanJobsResponse>(res);
}

/**
 * GET /api/schema/scan/jobs/{jobId}
 */
export async function getSchemaScanJob(jobId: string): Promise<SchemaScanJob> {
  const res = await fetch(`${apiBase()}/schema/scan/jobs/${encodeURIComponent(jobId)}`, {
    ...defaultFetchOpts,
    method: "GET",
  });
  return handleSchemaResponse<SchemaScanJob>(res);
}

/**
 * GET /api/schema/snapshots
 */
export async function listSchemaSnapshots(
  params: ListSchemaSnapshotsParams = {}
): Promise<ListSchemaSnapshotsResponse> {
  const query = buildQuery({
    connectionId: params.connectionId,
  });
  const res = await fetch(`${apiBase()}/schema/snapshots${query}`, {
    ...defaultFetchOpts,
    method: "GET",
  });
  return handleSchemaResponse<ListSchemaSnapshotsResponse>(res);
}

/**
 * GET /api/schema/snapshots/{snapshotId}/tables
 */
export async function listTablesInSnapshot(
  snapshotId: string,
  params: ListTablesInSnapshotParams = {}
): Promise<ListTablesInSnapshotResponse> {
  const query = buildQuery({
    search: params.search,
    schema: params.schema,
    limit: params.limit ?? 50,
    offset: params.offset ?? 0,
  });
  const res = await fetch(
    `${apiBase()}/schema/snapshots/${encodeURIComponent(snapshotId)}/tables${query}`,
    {
      ...defaultFetchOpts,
      method: "GET",
    }
  );
  return handleSchemaResponse<ListTablesInSnapshotResponse>(res);
}

/**
 * GET /api/schema/tables/{tableId}
 */
export async function getTableDetail(tableId: string): Promise<TableDetail> {
  const res = await fetch(
    `${apiBase()}/schema/tables/${encodeURIComponent(tableId)}`,
    {
      ...defaultFetchOpts,
      method: "GET",
    }
  );
  return handleSchemaResponse<TableDetail>(res);
}

/**
 * GET /api/schema/relationships
 *
 * 按 snapshotId 或 connectionId 获取表间关系列表。
 */
export async function listRelationships(
  params: ListRelationshipsParams
): Promise<ListRelationshipsResponse> {
  const query = buildQuery({
    snapshotId: params.snapshotId,
    connectionId: params.connectionId,
  });
  const res = await fetch(`${apiBase()}/schema/relationships${query}`, {
    ...defaultFetchOpts,
    method: "GET",
  });
  return handleSchemaResponse<ListRelationshipsResponse>(res);
}

/**
 * GET /api/schema/graphs/er
 *
 * 获取 ER 图节点与边数据，供 v-network-graph 等组件消费。
 */
export async function getErGraph(
  params: ListRelationshipsParams
): Promise<ErGraph> {
  const query = buildQuery({
    snapshotId: params.snapshotId,
    connectionId: params.connectionId,
  });
  const res = await fetch(`${apiBase()}/schema/graphs/er${query}`, {
    ...defaultFetchOpts,
    method: "GET",
  });
  return handleSchemaResponse<ErGraph>(res);
}

/**
 * POST /api/schema/relationships/manual
 *
 * 添加用户指定的表关系。
 */
export async function createRelationship(
  body: CreateRelationshipBody
): Promise<Relationship> {
  const res = await fetch(`${apiBase()}/schema/relationships/manual`, {
    ...defaultFetchOpts,
    method: "POST",
    body: JSON.stringify(body),
  });
  return handleSchemaResponse<Relationship>(res);
}

/**
 * PUT /api/schema/relationships/{relationshipId}
 *
 * 更新用户指定的表关系（仅 source=user 可更新）。
 */
export async function updateRelationship(
  relationshipId: string,
  body: UpdateRelationshipBody
): Promise<Relationship> {
  const res = await fetch(
    `${apiBase()}/schema/relationships/${encodeURIComponent(relationshipId)}`,
    {
      ...defaultFetchOpts,
      method: "PUT",
      body: JSON.stringify(body),
    }
  );
  return handleSchemaResponse<Relationship>(res);
}

/**
 * DELETE /api/schema/relationships/{relationshipId}
 *
 * 删除用户指定的表关系（仅 source=user 可删除）。
 */
export async function deleteRelationship(
  relationshipId: string
): Promise<void> {
  const res = await fetch(
    `${apiBase()}/schema/relationships/${encodeURIComponent(relationshipId)}`,
    {
      ...defaultFetchOpts,
      method: "DELETE",
    }
  );
  if (!res.ok) {
    await handleSchemaResponse<unknown>(res);
    return;
  }
  // 204 No Content: 无响应体，直接返回
}

