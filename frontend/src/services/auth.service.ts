/**
 * 认证 API 封装：登录、登出、当前用户（/api/v1/auth/*）。
 * 请求携带 credentials 以收发 Cookie（session_id）。
 */

export interface UserInfo {
  id: string;
  username: string;
  role: string;
}

export interface LoginSuccess {
  user: UserInfo;
  expires_at: string;
}

export interface ApiError {
  code: string;
  message: string;
}

const getBaseUrl = (): string => {
  if (import.meta.env.DEV && import.meta.env.VITE_API_BASE_URL) {
    return import.meta.env.VITE_API_BASE_URL;
  }
  if (import.meta.env.DEV) {
    return ""; // Vite proxy to backend
  }
  return window.location.origin;
};

const apiV1 = () => `${getBaseUrl().replace(/\/$/, "")}/api/v1`;

const defaultFetchOpts: RequestInit = {
  credentials: "include",
  headers: { "Content-Type": "application/json" },
};

/**
 * POST /api/v1/auth/login
 * 成功时后端 Set-Cookie(session_id)，响应 body 含 user 与 expires_at。
 */
export async function login(
  username: string,
  password: string
): Promise<LoginSuccess> {
  const res = await fetch(`${apiV1()}/auth/login`, {
    ...defaultFetchOpts,
    method: "POST",
    body: JSON.stringify({ username, password }),
  });
  const json = (await res.json()) as { data?: LoginSuccess; code?: string; message?: string };
  if (!res.ok) {
    throw {
      code: json.code ?? "UNKNOWN",
      message: json.message ?? "Login failed",
    } as ApiError;
  }
  const data = json.data;
  if (!data?.user) {
    throw { code: "INVALID_RESPONSE", message: "Missing user in response" } as ApiError;
  }
  return data;
}

/**
 * POST /api/v1/auth/logout
 * 需已认证（Cookie）；使当前会话失效。
 */
export async function logout(): Promise<void> {
  const res = await fetch(`${apiV1()}/auth/logout`, {
    ...defaultFetchOpts,
    method: "POST",
  });
  if (res.status === 401) {
    return; // 已过期或未登录，视为已登出
  }
  if (!res.ok) {
    throw new Error(`logout failed: ${res.status}`);
  }
}

/**
 * GET /api/v1/auth/me
 * 需已认证（Cookie）；返回当前用户信息。
 */
export async function me(): Promise<UserInfo | null> {
  const res = await fetch(`${apiV1()}/auth/me`, {
    ...defaultFetchOpts,
    method: "GET",
  });
  if (res.status === 401) {
    return null;
  }
  if (!res.ok) {
    throw new Error(`me failed: ${res.status}`);
  }
  const json = (await res.json()) as { data?: UserInfo };
  return json.data ?? null;
}
