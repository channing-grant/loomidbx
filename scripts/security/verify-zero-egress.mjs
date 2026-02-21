#!/usr/bin/env node
/**
 * 默认零出网验收脚本，对应 T051、SC-006。
 * 校验配置与代码中默认不允许外网出站（allow_external_egress 默认 false）。
 *
 * 检查项：
 *   1. backend/configs/dev.yaml 中 security.allow_external_egress 为 false 或不存在（默认关闭）
 *   2. backend/internal/pkg/config 默认值 AllowExternalEgress 为 false
 *
 * 用法: node scripts/security/verify-zero-egress.mjs
 */

import { readFileSync } from "fs";
import { fileURLToPath } from "url";
import { dirname, join } from "path";

const __dirname = dirname(fileURLToPath(import.meta.url));
const repoRoot = join(__dirname, "..", "..");

function checkDevYaml() {
  const path = join(repoRoot, "backend", "configs", "dev.yaml");
  const raw = readFileSync(path, "utf8");
  // 若存在 allow_external_egress，必须为 false
  const match = raw.match(/allow_external_egress\s*:\s*(true|false)/);
  if (match && match[1] === "true") {
    console.error("FAIL: backend/configs/dev.yaml has allow_external_egress: true (must be false for default zero egress)");
    return false;
  }
  return true;
}

function checkConfigDefault() {
  const path = join(repoRoot, "backend", "internal", "pkg", "config", "config.go");
  const raw = readFileSync(path, "utf8");
  if (!raw.includes("AllowExternalEgress: false")) {
    console.error("FAIL: backend Default() or config struct must set AllowExternalEgress: false");
    return false;
  }
  return true;
}

function main() {
  console.log("Verifying default zero egress (SC-006)...");
  const a = checkDevYaml();
  const b = checkConfigDefault();
  if (!a || !b) {
    process.exit(1);
  }
  console.log("Default zero egress verification passed.");
  process.exit(0);
}

main();
