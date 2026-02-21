import { spawn } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const rootDir = path.resolve(__dirname, "..");

function runCommand(name, command, args, cwd, useShell = false) {
  const child = spawn(command, args, {
    cwd,
    stdio: "inherit",
    // 仅在前端等需要 .cmd 解析时使用 shell；后端直接子进程以便 Ctrl+C 能正确终止
    shell: useShell
  });

  child.on("exit", (code) => {
    if (code !== 0) {
      console.error(`[${name}] exited with code ${code ?? "unknown"}`);
      process.exitCode = code ?? 1;
      stopAll();
    }
  });

  child.on("error", (err) => {
    console.error(`[${name}] failed to start: ${err.message}`);
    process.exitCode = 1;
    stopAll();
  });

  return child;
}

const isWin = process.platform === "win32";
const children = [
  runCommand("frontend", "npm", ["run", "dev"], path.join(rootDir, "frontend"), isWin),
  runCommand("backend", "go", ["run", "./cmd/server"], path.join(rootDir, "backend"), false)
];

let stopping = false;
function stopAll() {
  if (stopping) return;
  stopping = true;
  for (const child of children) {
    if (!child.killed) {
      child.kill("SIGTERM");
    }
  }
}

process.on("SIGINT", stopAll);
process.on("SIGTERM", stopAll);
