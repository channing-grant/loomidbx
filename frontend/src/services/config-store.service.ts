/**
 * 配置库切换 API：POST /api/v1/config-store/switch。
 */

export interface ConfigStoreSwitchRequest {
  driver: string;
  dsn_or_path: string;
  migrate: boolean;
}

export interface ConfigStoreSwitchResponse {
  data: {
    switched: boolean;
    migrated: boolean;
    restart_required: boolean;
  };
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

/**
 * POST /api/v1/config-store/switch
 * 切换配置存储并可选迁移；成功后需重启服务生效。
 */
export async function switchConfigStore(
  body: ConfigStoreSwitchRequest
): Promise<ConfigStoreSwitchResponse> {
  const res = await fetch(`${apiV1()}/config-store/switch`, {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    const err: ApiErrorBody = await res.json().catch(() => ({ code: "UNKNOWN", message: res.statusText }));
    throw new Error(err.message || err.code || "切换失败");
  }
  return res.json();
}
