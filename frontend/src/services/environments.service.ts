/**
 * 环境 API 封装：列表、创建、更新、删除（/api/v1/environments）。
 */

export interface EnvironmentPayload {
  id: string;
  name: string;
  created_at: string;
  updated_at: string;
}

export interface EnvironmentListResponse {
  data: EnvironmentPayload[];
  total: number;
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

async function handleResponse<T>(res: Response): Promise<T> {
  const json = (await res.json()) as { data?: T; code?: string; message?: string };
  if (!res.ok) {
    throw {
      code: json.code ?? "UNKNOWN",
      message: json.message ?? "Request failed",
    } as ApiErrorBody;
  }
  return json as T;
}

/** GET /api/v1/environments?page=1&page_size=20 */
export async function listEnvironments(
  page = 1,
  pageSize = 20
): Promise<EnvironmentListResponse> {
  const res = await fetch(
    `${apiV1()}/environments?page=${page}&page_size=${pageSize}`,
    { ...defaultFetchOpts, method: "GET" }
  );
  return handleResponse<EnvironmentListResponse>(res);
}

/** POST /api/v1/environments */
export async function createEnvironment(name: string): Promise<EnvironmentPayload> {
  const res = await fetch(`${apiV1()}/environments`, {
    ...defaultFetchOpts,
    method: "POST",
    body: JSON.stringify({ name }),
  });
  const json = (await res.json()) as { data?: EnvironmentPayload; code?: string; message?: string };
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

/** GET /api/v1/environments/:id */
export async function getEnvironment(id: string): Promise<EnvironmentPayload | null> {
  const res = await fetch(`${apiV1()}/environments/${id}`, {
    ...defaultFetchOpts,
    method: "GET",
  });
  if (res.status === 404) return null;
  const json = (await res.json()) as { data?: EnvironmentPayload; code?: string; message?: string };
  if (!res.ok) {
    throw {
      code: json.code ?? "UNKNOWN",
      message: json.message ?? "Request failed",
    } as ApiErrorBody;
  }
  return json.data ?? null;
}

/** PUT /api/v1/environments/:id */
export async function updateEnvironment(
  id: string,
  name: string
): Promise<EnvironmentPayload> {
  const res = await fetch(`${apiV1()}/environments/${id}`, {
    ...defaultFetchOpts,
    method: "PUT",
    body: JSON.stringify({ name }),
  });
  const json = (await res.json()) as { data?: EnvironmentPayload; code?: string; message?: string };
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

/** DELETE /api/v1/environments/:id */
export async function deleteEnvironment(id: string): Promise<void> {
  const res = await fetch(`${apiV1()}/environments/${id}`, {
    ...defaultFetchOpts,
    method: "DELETE",
  });
  if (!res.ok) {
    const json = (await res.json()) as ApiErrorBody;
    throw { code: json.code ?? "UNKNOWN", message: json.message ?? "Delete failed" } as ApiErrorBody;
  }
}
