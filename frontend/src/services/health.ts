/**
 * 健康检查 API 封装。T019 实现；测试先写（T015）时此处为占位。
 */

export interface HealthStatus {
  status: string;
}

/**
 * 请求后端 GET /api/v1/health，返回解析后的 status。
 * @param baseURL 后端根 URL（如 http://localhost:8080）
 */
export async function getHealth(baseURL: string): Promise<HealthStatus> {
  const url = `${baseURL.replace(/\/$/, "")}/api/v1/health`;
  const res = await fetch(url);
  if (!res.ok) {
    throw new Error(`health check failed: ${res.status}`);
  }
  const json = (await res.json()) as { data?: { status?: string } };
  const status = json?.data?.status ?? "unknown";
  return { status };
}
