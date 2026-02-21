#!/usr/bin/env node
/**
 * 前后端独立启动验收脚本，对应 T016 [US1]。
 * 假定已通过 `npm run dev` 启动前后端，本脚本轮询后端健康端点与前端根路径直至就绪或超时。
 *
 * 用法: node scripts/verify-standalone-startup.mjs
 * 环境变量: BACKEND_URL（默认 http://localhost:8080）、FRONTEND_URL（默认 http://localhost:5173）、
 *           POLL_TIMEOUT_MS（总轮询超时，默认 120000）
 */

const BACKEND_URL = process.env.BACKEND_URL || "http://localhost:8080";
const FRONTEND_URL = process.env.FRONTEND_URL || "http://localhost:5173";
const POLL_TIMEOUT_MS = Number(process.env.POLL_TIMEOUT_MS) || 120_000;
const POLL_INTERVAL_MS = 1500;

const healthPath = `${BACKEND_URL.replace(/\/$/, "")}/api/v1/health`;

async function fetchOk(url, opts = {}) {
  const res = await fetch(url, { ...opts, signal: AbortSignal.timeout(5000) });
  return res.ok ? res : null;
}

async function pollBackendHealth() {
  const deadline = Date.now() + POLL_TIMEOUT_MS;
  while (Date.now() < deadline) {
    try {
      const res = await fetchOk(healthPath);
      if (!res) continue;
      const json = await res.json();
      const status = json?.data?.status ?? json?.status;
      if (status === "ok") return true;
    } catch (_) {}
    await new Promise((r) => setTimeout(r, POLL_INTERVAL_MS));
  }
  return false;
}

async function pollFrontend() {
  const deadline = Date.now() + POLL_TIMEOUT_MS;
  while (Date.now() < deadline) {
    try {
      const res = await fetchOk(FRONTEND_URL);
      if (res) return true;
    } catch (_) {}
    await new Promise((r) => setTimeout(r, POLL_INTERVAL_MS));
  }
  return false;
}

async function main() {
  console.log("Verifying backend health at", healthPath);
  const backendOk = await pollBackendHealth();
  if (!backendOk) {
    console.error("FAIL: backend health check did not return 200 with status ok within timeout");
    process.exit(1);
  }
  console.log("Backend health OK.");

  console.log("Verifying frontend at", FRONTEND_URL);
  const frontendOk = await pollFrontend();
  if (!frontendOk) {
    console.error("FAIL: frontend did not respond with 2xx within timeout");
    process.exit(1);
  }
  console.log("Frontend OK.");

  console.log("Standalone startup verification passed.");
  process.exit(0);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
