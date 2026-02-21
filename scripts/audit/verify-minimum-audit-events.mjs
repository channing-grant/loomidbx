#!/usr/bin/env node
/**
 * 最小审计事件验收脚本，对应 T054、SC-007。
 * 通过运行后端单元测试（TestMinimumAuditEvents）校验本阶段最小审计事件覆盖，
 * 并运行 logger 脱敏测试作为「审计内容不得包含字段值或 SQL 返回内容」的检查。
 *
 * 要求覆盖事件：服务启动、服务停止、配置加载、迁移开始、迁移成功、迁移失败（含错误码）。
 *
 * 用法: node scripts/audit/verify-minimum-audit-events.mjs
 * 需在仓库根目录执行或确保 backend 可被 go test 找到。
 *
 * 输出格式便于填写 specs/001-stage1-skeleton/checklists/requirements.md 中 SC-007 验收项。
 */

import { spawnSync } from "child_process";
import { fileURLToPath } from "url";
import { dirname, join } from "path";

const __dirname = dirname(fileURLToPath(import.meta.url));
const repoRoot = join(__dirname, "..", "..");
const backendDir = join(repoRoot, "backend");

const EVENT_LABELS = [
  { key: "服务启动", type: "SERVICE_START" },
  { key: "服务停止", type: "SERVICE_STOP" },
  { key: "配置加载变更", type: "CONFIG_LOAD" },
  { key: "迁移执行开始", type: "MIGRATION_START" },
  { key: "迁移执行成功", type: "MIGRATION_SUCCESS" },
  { key: "迁移执行失败（如有失败场景）", type: "MIGRATION_FAILED" },
];

function runGoTest(args, name) {
  const r = spawnSync("go", ["test", "-v", "-count=1", ...args], {
    cwd: backendDir,
    encoding: "utf8",
    shell: true,
  });
  return { ...r, name };
}

function parseMissingEvent(stdout) {
  const m = (stdout || "").match(/expected minimum audit event (\w+) to be recorded/);
  return m ? m[1] : null;
}

const startWall = Date.now();
const startIso = new Date().toISOString();

console.log("Verifying minimum audit events (SC-007 / T054)...\n");

// 1) 最小审计事件覆盖测试
const auditResult = runGoTest(
  ["./tests/unit/audit/...", "-run", "TestMinimumAuditEvents"],
  "minimum audit events"
);

const auditPass = auditResult.status === 0;
const missingEventType = auditPass ? null : parseMissingEvent(auditResult.stdout);

if (!auditPass) {
  if (auditResult.stderr) process.stderr.write(auditResult.stderr);
  if (auditResult.stdout) process.stdout.write(auditResult.stdout);
}

// 2) 审计内容检查：不得包含字段值或 SQL 返回内容（logger 脱敏测试）
const redactResult = runGoTest(
  ["./tests/unit/logger/...", "-run", "TestSafeKV_Redacts"],
  "audit content redaction"
);
const redactPass = redactResult.status === 0;
if (!redactPass) {
  if (redactResult.stderr) process.stderr.write(redactResult.stderr);
  if (redactResult.stdout) process.stdout.write(redactResult.stdout);
}

const endWall = Date.now();
const durationMs = endWall - startWall;
const durationSec = (durationMs / 1000).toFixed(2);

// ---------- 输出便于填写 checklist ----------
console.log("--- SC-007 验收输出（可据此填写 requirements.md） ---\n");
console.log("执行时间:");
console.log(`  开始: ${startIso}`);
console.log(`  耗时: ${durationSec} 秒\n`);

console.log("已覆盖事件:");
for (const { key, type } of EVENT_LABELS) {
  const covered =
    auditPass ||
    (missingEventType ? type !== missingEventType : false);
  console.log(`  - [${covered ? "x" : " "}] ${key}`);
}
console.log("");

console.log("审计内容检查（不得包含字段值或 SQL 返回内容）:", redactPass ? "通过" : "不通过");
console.log("结果:", auditPass && redactPass ? "通过" : "不通过");
console.log("");

if (auditPass && redactPass) {
  console.log("Minimum audit events verification passed (SC-007).");
  process.exit(0);
} else {
  console.error("FAIL: minimum audit events or audit content check did not pass.");
  process.exit(1);
}
