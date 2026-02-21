/**
 * 前端健康检查交互测试，对应 T015 [US1]。
 * 校验调用健康检查 API 封装后得到 200 与 data.status === "ok"。
 */
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { getHealth } from "../../src/services/health";

describe("health check integration", () => {
  const baseURL = "http://localhost:8080";
  let originalFetch: typeof fetch;

  beforeEach(() => {
    originalFetch = globalThis.fetch;
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
    vi.restoreAllMocks();
  });

  it("returns status ok when backend responds 200 with data.status", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: () => Promise.resolve({ data: { status: "ok" } })
      })
    );

    const result = await getHealth(baseURL);

    expect(result).toEqual({ status: "ok" });
    expect(fetch).toHaveBeenCalledWith(`${baseURL}/api/v1/health`);
  });

  it("throws when backend returns non-2xx", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ ok: false, status: 503 })
    );

    await expect(getHealth(baseURL)).rejects.toThrow(/health check failed: 503/);
  });
});
