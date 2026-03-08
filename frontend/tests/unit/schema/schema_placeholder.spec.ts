import { describe, it, expect } from "vitest";
import SchemaPlaceholder from "@/components/schema/SchemaPlaceholder.vue";

describe("SchemaPlaceholder (Schema browser)", () => {
  it("exports a Vue component", () => {
    expect(SchemaPlaceholder).toBeTruthy();
  });
});

