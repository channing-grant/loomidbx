import { describe, expect, it } from "vitest";

describe("stage1 app bootstrap", () => {
  it("runs in jsdom and passes after stage 2", () => {
    expect(typeof window).toBe("object");
    expect(true).toBe(true);
  });
});
