/**
 * 阶段 1 跨故事回归测试入口，对应 T041。
 * 汇总本阶段关键集成校验：健康检查 API 封装等。
 */
import { describe, expect, it, vi } from "vitest";
import { getHealth } from "../../src/services/health";

describe("stage1 smoke", () => {
  it("health check returns status ok when backend responds 200", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: () => Promise.resolve({ data: { status: "ok" } })
      })
    );

    const result = await getHealth("http://localhost:8080");
    expect(result).toEqual({ status: "ok" });
  });
});
