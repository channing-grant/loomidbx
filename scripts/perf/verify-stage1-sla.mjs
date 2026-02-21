#!/usr/bin/env node
/**
 * 阶段 1 性能验收脚本，对应 T040。
 * 假定已通过 `npm run dev` 启动前后端；校验启动 SLA 与健康端点响应时间。
 *
 * 指标：
 *   - 前后端就绪总耗时：硬阈值 ≤ 5 分钟，目标 ≤ 2 分钟
 *   - GET /api/v1/health 单次响应时间：≤ 3 秒
 *
 * 用法: node scripts/perf/verify-stage1-sla.mjs
 * 环境变量: BACKEND_URL（默认 http://localhost:8080）、FRONTEND_URL（默认 http://localhost:5173）、
 *           POLL_TIMEOUT_MS（轮询超时，默认 300000 即 5 分钟）
 */

const BACKEND_URL = process.env.BACKEND_URL || "http://localhost:8080";
const FRONTEND_URL = process.env.FRONTEND_URL || "http://localhost:5173";
const POLL_TIMEOUT_MS = Number(process.env.POLL_TIMEOUT_MS) || 300_000; // 5 min
const POLL_INTERVAL_MS = 1500;

const HARD_THRESHOLD_SEC = 5 * 60;   // 5 分钟硬阈值
const TARGET_SEC = 2 * 60;           // 2 分钟目标
const HEALTH_MAX_SEC = 3;             // 健康接口 ≤ 3 秒

const healthPath = `${BACKEND_URL.replace(/\/$/, "")}/api/v1/health`;
const PROGRESS_INTERVAL_MS = 5000; // 每 5 秒输出一次进度，避免“无响应”错觉

async function fetchOk(url, opts = {}) {
  const res = await fetch(url, { ...opts, signal: AbortSignal.timeout(5000) });
  return res.ok ? res : null;
}

async function waitBackendReady() {
  const deadline = Date.now() + POLL_TIMEOUT_MS;
  let lastProgress = 0;
  while (Date.now() < deadline) {
    const elapsed = Math.round((Date.now() - (deadline - POLL_TIMEOUT_MS)) / 1000);
    if (elapsed - lastProgress >= 5) {
      console.log(`Waiting for backend at ${healthPath}... ${elapsed}s (timeout ${POLL_TIMEOUT_MS / 1000}s)`);
      lastProgress = elapsed;
    }
    try {
      const res = await fetch(healthPath);
      if (!res.ok) continue;
      const json = await res.json();
      const status = json?.data?.status ?? json?.status;
      if (status === "ok") return true;
    } catch (_) {}
    await new Promise((r) => setTimeout(r, POLL_INTERVAL_MS));
  }
  return false;
}

async function waitFrontendReady() {
  const deadline = Date.now() + POLL_TIMEOUT_MS;
  let lastProgress = 0;
  while (Date.now() < deadline) {
    const elapsed = Math.round((Date.now() - (deadline - POLL_TIMEOUT_MS)) / 1000);
    if (elapsed - lastProgress >= 5) {
      console.log(`Waiting for frontend at ${FRONTEND_URL}... ${elapsed}s (timeout ${POLL_TIMEOUT_MS / 1000}s)`);
      lastProgress = elapsed;
    }
    try {
      const res = await fetchOk(FRONTEND_URL);
      if (res) return true;
    } catch (_) {}
    await new Promise((r) => setTimeout(r, POLL_INTERVAL_MS));
  }
  return false;
}

async function measureHealthLatency() {
  const start = performance.now();
  await fetch(healthPath);
  return (performance.now() - start) / 1000;
}

async function main() {
  console.log("Verifying Stage1 SLA (backend + frontend must be running, e.g. npm run dev)...\n");
  const startTime = Date.now();

  if (!(await waitBackendReady())) {
    console.error("FAIL: backend health did not become ready within timeout.");
    console.error("  Ensure backend is running (e.g. run 'npm run dev' in another terminal).");
    process.exit(1);
  }
  if (!(await waitFrontendReady())) {
    console.error("FAIL: frontend did not become ready within timeout.");
    console.error("  Ensure frontend is running (e.g. run 'npm run dev' in another terminal).");
    process.exit(1);
  }

  const elapsedSec = (Date.now() - startTime) / 1000;
  const healthLatencySec = await measureHealthLatency();

  const hardOk = elapsedSec <= HARD_THRESHOLD_SEC;
  const targetOk = elapsedSec <= TARGET_SEC;
  const healthOk = healthLatencySec <= HEALTH_MAX_SEC;

  console.log("Stage1 SLA verification:");
  console.log(`  Time to ready: ${elapsedSec.toFixed(2)}s (hard ≤${HARD_THRESHOLD_SEC}s: ${hardOk ? "PASS" : "FAIL"}, target ≤${TARGET_SEC}s: ${targetOk ? "PASS" : "FAIL"})`);
  console.log(`  Health latency: ${healthLatencySec.toFixed(2)}s (≤${HEALTH_MAX_SEC}s: ${healthOk ? "PASS" : "FAIL"})`);

  if (!hardOk || !healthOk) {
    console.error("FAIL: hard threshold or health SLA not met");
    process.exit(1);
  }
  console.log("Stage1 SLA verification passed.");
  process.exit(0);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
