#!/usr/bin/env node
/**
 * 禁止裸控制台/标准输出打印的静态检查，对应 T050。
 * 后端：禁止 fmt.Println、log.Print、log.Printf、log.Println（应使用结构化 logger）。
 * 前端：禁止 console.log、console.info、console.warn、console.debug（应使用 logger 或移除）。
 *
 * 排除：后端 *_test.go、vendor；前端 tests/、node_modules。
 *
 * 用法: node scripts/lint/no-raw-console.mjs
 */

import { readFileSync, readdirSync } from "fs";
import { dirname, join, relative } from "path";
import { fileURLToPath } from "url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const repoRoot = join(__dirname, "..", "..");

const backendForbidden = [
  /\bfmt\.Println\s*\(/,
  /\blog\.Print\s*\(/,
  /\blog\.Printf\s*\(/,
  /\blog\.Println\s*\(/,
];
const frontendForbidden = [
  /\bconsole\.log\s*\(/,
  /\bconsole\.info\s*\(/,
  /\bconsole\.warn\s*\(/,
  /\bconsole\.debug\s*\(/,
];

function* walkDir(dir, base = dir) {
  try {
    for (const name of readdirSync(dir, { withFileTypes: true })) {
      const full = join(dir, name);
      if (name.name === "node_modules" || name.name === "vendor" || name.name === ".git") continue;
      if (name.isDirectory()) {
        yield* walkDir(full, base);
      } else if (name.isFile()) {
        yield relative(base, full);
      }
    }
  } catch (_) {}
}

function checkFile(filePath, patterns, label) {
  const content = readFileSync(filePath, "utf8");
  const lines = content.split("\n");
  const hits = [];
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    for (const re of patterns) {
      if (re.test(line)) hits.push({ line: i + 1, text: line.trim() });
    }
  }
  return hits;
}

function main() {
  let failed = false;

  const backendDir = join(repoRoot, "backend");
  for (const rel of walkDir(backendDir)) {
    if (!rel.endsWith(".go") || rel.endsWith("_test.go")) continue;
    const full = join(backendDir, rel);
    const hits = checkFile(full, backendForbidden, "backend");
    if (hits.length) {
      failed = true;
      console.error(`${rel}: forbidden raw output`);
      hits.forEach((h) => console.error(`  ${h.line}: ${h.text}`));
    }
  }

  const frontendSrc = join(repoRoot, "frontend", "src");
  try {
    for (const rel of walkDir(frontendSrc)) {
      if (!/\.(ts|js|vue|tsx|jsx)$/.test(rel)) continue;
      const full = join(frontendSrc, rel);
      const hits = checkFile(full, frontendForbidden, "frontend");
      if (hits.length) {
        failed = true;
        console.error(`frontend/src/${rel}: forbidden console usage`);
        hits.forEach((h) => console.error(`  ${h.line}: ${h.text}`));
      }
    }
  } catch (_) {
    // no frontend/src
  }

  if (failed) {
    console.error("FAIL: raw console/print usage is not allowed (use structured logger).");
    process.exit(1);
  }
  console.log("No raw console/print usage found.");
  process.exit(0);
}

main();
