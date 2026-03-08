/**
 * 连接 API 封装：列表、创建、更新、删除（/api/v1/connections）；列表中不返回明文密码。
 */

export interface ConnectionPayload {
  id: string;
  environment_id: string;
  name: string;
  driver: string;
  host: string;
  port: number;
  username: string;
  password_set: boolean;
  database: string;
  created_at: string;
  updated_at: string;
}

export interface ConnectionListResponse {
  data: ConnectionPayload[];
  total: number;
}

export interface ConnectionCreateInput {
  environment_id: string;
  name: string;
  driver: string;
  host: string;
  port: number;
  username: string;
  password: string;
  database?: string;
}

/** 更新时 password 为空表示保留原凭证 */
export interface ConnectionUpdateInput {
  name: string;
  driver: string;
  host: string;
  port: number;
  username: string;
  password?: string;
  database?: string;
}

export interface ApiErrorBody {
  code: string;
  message: string;
}

const getBaseUrl = (): string => {
  if (import.meta.env.DEV && import.meta.env.VITE_API_BASE_URL) {
    return import.meta.env.VITE_API_BASE_URL;
  }
  if (import.meta.env.DEV) {
    return "";
  }
  return window.location.origin;
};

const apiV1 = () => `${getBaseUrl().replace(/\/$/, "")}/api/v1`;

const defaultFetchOpts: RequestInit = {
  credentials: "include",
  headers: { "Content-Type": "application/json" },
};

/** GET /api/v1/connections?environment_id=&page=1&page_size=20 */
export async function listConnections(
  params: { environment_id?: string; page?: number; page_size?: number } = {}
): Promise<ConnectionListResponse> {
  const page = params.page ?? 1;
  const pageSize = params.page_size ?? 20;
  let url = `${apiV1()}/connections?page=${page}&page_size=${pageSize}`;
  if (params.environment_id) {
    url += `&environment_id=${encodeURIComponent(params.environment_id)}`;
  }
  const res = await fetch(url, { ...defaultFetchOpts, method: "GET" });
  const json = (await res.json()) as
    | ConnectionListResponse
    | { code?: string; message?: string };
  if (!res.ok) {
    throw {
      code: (json as { code?: string }).code ?? "UNKNOWN",
      message: (json as { message?: string }).message ?? "Request failed",
    } as ApiErrorBody;
  }
  return json as ConnectionListResponse;
}

/** POST /api/v1/connections */
export async function createConnection(
  input: ConnectionCreateInput
): Promise<ConnectionPayload> {
  const res = await fetch(`${apiV1()}/connections`, {
    ...defaultFetchOpts,
    method: "POST",
    body: JSON.stringify(input),
  });
  const json = (await res.json()) as {
    data?: ConnectionPayload;
    code?: string;
    message?: string;
  };
  if (!res.ok) {
    throw {
      code: json.code ?? "UNKNOWN",
      message: json.message ?? "Create failed",
    } as ApiErrorBody;
  }
  if (!json.data) {
    throw { code: "INVALID_RESPONSE", message: "Missing data" } as ApiErrorBody;
  }
  return json.data;
}

/** GET /api/v1/connections/:id */
export async function getConnection(id: string): Promise<ConnectionPayload | null> {
  const res = await fetch(`${apiV1()}/connections/${id}`, {
    ...defaultFetchOpts,
    method: "GET",
  });
  if (res.status === 404) return null;
  const json = (await res.json()) as {
    data?: ConnectionPayload;
    code?: string;
    message?: string;
  };
  if (!res.ok) {
    throw {
      code: json.code ?? "UNKNOWN",
      message: json.message ?? "Request failed",
    } as ApiErrorBody;
  }
  return json.data ?? null;
}

/** PUT /api/v1/connections/:id；password 为空则保留原凭证 */
export async function updateConnection(
  id: string,
  input: ConnectionUpdateInput
): Promise<ConnectionPayload> {
  const res = await fetch(`${apiV1()}/connections/${id}`, {
    ...defaultFetchOpts,
    method: "PUT",
    body: JSON.stringify(input),
  });
  const json = (await res.json()) as {
    data?: ConnectionPayload;
    code?: string;
    message?: string;
  };
  if (!res.ok) {
    throw {
      code: json.code ?? "UNKNOWN",
      message: json.message ?? "Update failed",
    } as ApiErrorBody;
  }
  if (!json.data) {
    throw { code: "INVALID_RESPONSE", message: "Missing data" } as ApiErrorBody;
  }
  return json.data;
}

/** DELETE /api/v1/connections/:id */
export async function deleteConnection(id: string): Promise<void> {
  const res = await fetch(`${apiV1()}/connections/${id}`, {
    ...defaultFetchOpts,
    method: "DELETE",
  });
  if (!res.ok) {
    const json = (await res.json()) as ApiErrorBody;
    throw { code: json.code ?? "UNKNOWN", message: json.message ?? "Delete failed" } as ApiErrorBody;
  }
}

/** 测试连接请求体（可选）；不传则使用已存储连接 */
export interface ConnectionTestBody {
  driver?: string;
  host?: string;
  port?: number;
  username?: string;
  password?: string;
  database?: string;
}

export interface ConnectionTestResult {
  ok: boolean;
  message?: string;
}

/** POST /api/v1/connections/:id/test；可选 body，超时约 10 秒 */
export async function testConnection(
  id: string,
  body?: ConnectionTestBody
): Promise<ConnectionTestResult> {
  const res = await fetch(`${apiV1()}/connections/${id}/test`, {
    ...defaultFetchOpts,
    method: "POST",
    body: body ? JSON.stringify(body) : "{}",
  });
  const json = (await res.json()) as {
    data?: ConnectionTestResult;
    code?: string;
    message?: string;
  };
  if (!res.ok) {
    throw {
      code: json.code ?? "UNKNOWN",
      message: json.message ?? "Connection test failed",
    } as ApiErrorBody;
  }
  if (json.data && typeof json.data.ok === "boolean") {
    return json.data;
  }
  return { ok: true, message: "OK" };
}

/** POST /api/v1/connections/test-draft；新建连接前的测试，无需已保存连接 */
export async function testConnectionDraft(
  body: ConnectionTestBody
): Promise<ConnectionTestResult> {
  const res = await fetch(`${apiV1()}/connections/test-draft`, {
    ...defaultFetchOpts,
    method: "POST",
    body: JSON.stringify(body),
  });
  const json = (await res.json()) as {
    data?: ConnectionTestResult;
    code?: string;
    message?: string;
  };
  if (!res.ok) {
    throw {
      code: json.code ?? "UNKNOWN",
      message: json.message ?? "Connection test failed",
    } as ApiErrorBody;
  }
  if (json.data && typeof json.data.ok === "boolean") {
    return json.data;
  }
  return { ok: true, message: "OK" };
}
