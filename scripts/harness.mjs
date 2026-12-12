#!/usr/bin/env node
/**
 * GroomyGaadi Unified Full-Stack Verification Harness
 *
 * Modes:
 *   --fast   Go vet + Go PostGIS integration tests + monorepo typecheck + UI unit tests
 *   --full   (default) Everything in --fast + Next.js production builds (web, mechanic, ops)
 *   --e2e    Live smoke & contract checks against running local servers (:8080, :3000/:3001/:3002)
 *
 * Flags:
 *   --strict Fail instead of skipping when local servers are unreachable in --e2e mode
 *   --json   Print a machine-readable JSON summary at the end
 */

import { spawn } from "node:child_process";
import path from "node:path";
import process from "node:process";
import { performance } from "node:perf_hooks";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const ROOT = path.resolve(__dirname, "..");

const DEFAULT_TEST_DB_URL =
  "postgres://postgres:gg_dev_only@localhost:55432/postgres?sslmode=disable";

const args = new Set(process.argv.slice(2));
const strict = args.has("--strict");
const jsonOutput = args.has("--json");

let mode = "full";
if (args.has("--e2e")) mode = "e2e";
else if (args.has("--fast")) mode = "fast";
else if (args.has("--full")) mode = "full";

const useColor = process.stdout.isTTY && !process.env.NO_COLOR;
const c = {
  reset: useColor ? "\x1b[0m" : "",
  bold: useColor ? "\x1b[1m" : "",
  dim: useColor ? "\x1b[2m" : "",
  green: useColor ? "\x1b[32m" : "",
  red: useColor ? "\x1b[31m" : "",
  yellow: useColor ? "\x1b[33m" : "",
  cyan: useColor ? "\x1b[36m" : "",
};

const fmtMs = (ms) =>
  ms >= 1000 ? `${(ms / 1000).toFixed(2)}s` : `${Math.round(ms)}ms`;

/**
 * Runs a shell command as a verification gate, streaming output on failure (or when verbose).
 */
function runCommandGate(name, cmd, cmdArgs, options = {}) {
  const start = performance.now();
  const cwd = options.cwd ?? ROOT;
  const env = {
    ...process.env,
    TEST_DATABASE_URL: process.env.TEST_DATABASE_URL || DEFAULT_TEST_DB_URL,
    ...(options.env ?? {}),
  };

  if (!jsonOutput) {
    process.stdout.write(`${c.cyan}▸${c.reset} ${c.bold}${name}${c.reset} ... `);
  }

  return new Promise((resolve) => {
    const child = spawn(cmd, cmdArgs, {
      cwd,
      env,
      stdio: ["ignore", "pipe", "pipe"],
    });

    let stdout = "";
    let stderr = "";
    child.stdout.on("data", (chunk) => {
      stdout += chunk.toString();
    });
    child.stderr.on("data", (chunk) => {
      stderr += chunk.toString();
    });

    child.on("error", (err) => {
      const durationMs = performance.now() - start;
      if (!jsonOutput) {
        console.log(`${c.red}FAIL${c.reset} ${c.dim}(${fmtMs(durationMs)})${c.reset}`);
        console.error(err.message);
      }
      resolve({ name, status: "FAIL", durationMs, exitCode: 1, detail: err.message });
    });

    child.on("close", (code) => {
      const durationMs = performance.now() - start;
      const ok = code === 0;
      if (!jsonOutput) {
        const badge = ok ? `${c.green}PASS${c.reset}` : `${c.red}FAIL${c.reset}`;
        console.log(`${badge} ${c.dim}(${fmtMs(durationMs)})${c.reset}`);
        if (!ok) {
          const combined = `${stdout}\n${stderr}`.trim();
          if (combined) {
            console.error(`\n${c.dim}--- ${name} output ---${c.reset}\n${combined}\n${c.dim}--- end ---${c.reset}\n`);
          }
        }
      }
      resolve({
        name,
        status: ok ? "PASS" : "FAIL",
        durationMs,
        exitCode: code ?? 1,
      });
    });
  });
}

async function fetchWithTimeout(url, init = {}, timeoutMs = 4000) {
  return fetch(url, {
    ...init,
    signal: AbortSignal.timeout(timeoutMs),
  });
}

async function runE2EGate(name, fn) {
  const start = performance.now();
  if (!jsonOutput) {
    process.stdout.write(`${c.cyan}▸${c.reset} ${c.bold}${name}${c.reset} ... `);
  }
  try {
    const result = await fn();
    const durationMs = performance.now() - start;
    const status = result?.status ?? "PASS";
    const detail = result?.detail ?? "";
    if (!jsonOutput) {
      const badge =
        status === "PASS"
          ? `${c.green}PASS${c.reset}`
          : status === "SKIP"
            ? `${c.yellow}SKIP${c.reset}`
            : `${c.red}FAIL${c.reset}`;
      console.log(
        `${badge} ${c.dim}(${fmtMs(durationMs)})${c.reset}${detail ? ` ${c.dim}— ${detail}${c.reset}` : ""}`,
      );
    }
    return { name, status, durationMs, detail };
  } catch (err) {
    const durationMs = performance.now() - start;
    const detail = err instanceof Error ? err.message : String(err);
    if (!jsonOutput) {
      console.log(`${c.red}FAIL${c.reset} ${c.dim}(${fmtMs(durationMs)})${c.reset} — ${detail}`);
    }
    return { name, status: "FAIL", durationMs, detail };
  }
}

async function runE2ESuite() {
  const apiOrigin = (process.env.API_ORIGIN || "http://localhost:8080").replace(/\/$/, "");
  const webOrigins = [
    { name: "Customer Web (:3000)", base: "http://localhost:3000", routes: ["/", "/services"] },
    { name: "Mechanic App (:3001)", base: "http://localhost:3001", routes: ["/"] },
    { name: "Ops Control (:3002)", base: "http://localhost:3002", routes: ["/"] },
  ];

  const results = [];

  // Probe API health first.
  let apiReachable = false;
  results.push(
    await runE2EGate(`API healthz (${apiOrigin}/healthz)`, async () => {
      try {
        const res = await fetchWithTimeout(`${apiOrigin}/healthz`);
        if (res.status !== 200) {
          throw new Error(`HTTP ${res.status}, expected 200`);
        }
        apiReachable = true;
        return { status: "PASS", detail: "HTTP 200" };
      } catch (err) {
        if (!strict) {
          return {
            status: "SKIP",
            detail: `API not running on ${apiOrigin} (start with 'make api' or pass --strict)`,
          };
        }
        throw err;
      }
    }),
  );

  if (apiReachable) {
    results.push(
      await runE2EGate("API Origin/CORS policy (:3000, :3001, :3002 + reject evil)", async () => {
        const payload = JSON.stringify({ location: { lat: 12.9165, lng: 77.6101 } });
        for (const origin of ["http://localhost:3000", "http://localhost:3001", "http://localhost:3002"]) {
          const res = await fetchWithTimeout(`${apiOrigin}/v1/public/serviceability/check`, {
            method: "POST",
            headers: { "Content-Type": "application/json", Origin: origin },
            body: payload,
          });
          if (res.status !== 200) {
            throw new Error(`Origin ${origin} got HTTP ${res.status}, expected 200`);
          }
        }
        const evil = await fetchWithTimeout(`${apiOrigin}/v1/public/serviceability/check`, {
          method: "POST",
          headers: { "Content-Type": "application/json", Origin: "https://evil.example" },
          body: payload,
        });
        if (evil.status !== 403) {
          throw new Error(`Disallowed origin got HTTP ${evil.status}, expected 403`);
        }
        return { status: "PASS", detail: "3 allowed origins OK, evil origin 403" };
      }),
    );

    results.push(
      await runE2EGate("API Public catalogue (/v1/public/categories & /services)", async () => {
        const [catsRes, svcsRes] = await Promise.all([
          fetchWithTimeout(`${apiOrigin}/v1/public/categories`),
          fetchWithTimeout(`${apiOrigin}/v1/public/services`),
        ]);
        if (catsRes.status !== 200 || svcsRes.status !== 200) {
          throw new Error(`categories=${catsRes.status}, services=${svcsRes.status}`);
        }
        const cats = await catsRes.json();
        const svcs = await svcsRes.json();
        const catCount = Array.isArray(cats.items) ? cats.items.length : 0;
        const svcCount = Array.isArray(svcs.items) ? svcs.items.length : 0;
        if (catCount === 0 || svcCount === 0) {
          throw new Error(`expected seeded items, got categories=${catCount}, services=${svcCount}`);
        }
        return { status: "PASS", detail: `${catCount} categories, ${svcCount} services` };
      }),
    );

    results.push(
      await runE2EGate("API Serviceability check (/v1/public/serviceability/check)", async () => {
        const res = await fetchWithTimeout(`${apiOrigin}/v1/public/serviceability/check`, {
          method: "POST",
          headers: { "Content-Type": "application/json", Origin: "http://localhost:3000" },
          body: JSON.stringify({ location: { lat: 12.9165, lng: 77.6101 } }),
        });
        if (res.status !== 200) {
          throw new Error(`HTTP ${res.status}`);
        }
        const data = await res.json();
        if (data.serviceable !== true || data.zone?.code !== "BLR-SOUTH-01") {
          throw new Error(`unexpected payload: ${JSON.stringify(data)}`);
        }
        return { status: "PASS", detail: `zone ${data.zone.code}` };
      }),
    );
  } else {
    for (const skipped of [
      "API Origin/CORS policy (:3000, :3001, :3002 + reject evil)",
      "API Public catalogue (/v1/public/categories & /services)",
      "API Serviceability check (/v1/public/serviceability/check)",
    ]) {
      results.push(
        await runE2EGate(skipped, async () => ({
          status: strict ? "FAIL" : "SKIP",
          detail: "API unavailable",
        })),
      );
    }
  }

  for (const app of webOrigins) {
    results.push(
      await runE2EGate(`Frontend routes — ${app.name}`, async () => {
        const statuses = [];
        for (const route of app.routes) {
          try {
            const res = await fetchWithTimeout(`${app.base}${route}`, { redirect: "manual" });
            if (res.status !== 200 && res.status !== 307) {
              throw new Error(`${route} returned HTTP ${res.status}, expected 200 or 307`);
            }
            statuses.push(`${route}:${res.status}`);
          } catch (err) {
            if (!strict && err?.cause?.code === "ECONNREFUSED") {
              return {
                status: "SKIP",
                detail: `Not running on ${app.base} (pass --strict to fail)`,
              };
            }
            if (!strict && err instanceof TypeError) {
              return {
                status: "SKIP",
                detail: `Unreachable at ${app.base} (pass --strict to fail)`,
              };
            }
            throw err;
          }
        }
        return { status: "PASS", detail: statuses.join(", ") };
      }),
    );
  }

  return results;
}

async function runStaticAndIntegrationSuite(includeBuilds) {
  const apiDir = path.join(ROOT, "services", "api");
  const gates = [
    ["Go vet (services/api)", "go", ["vet", "./..."], { cwd: apiDir }],
    ["Go integration tests (services/api)", "go", ["test", "./...", "-count=1"], { cwd: apiDir }],
    ["Monorepo TypeScript check", "pnpm", ["-r", "--if-present", "typecheck"], { cwd: ROOT }],
    ["UI unit tests (@groomygaadi/ui)", "pnpm", ["--filter", "@groomygaadi/ui", "test"], { cwd: ROOT }],
  ];

  if (includeBuilds) {
    gates.push(
      ["Next.js build (@groomygaadi/web)", "pnpm", ["--filter", "@groomygaadi/web", "build"], { cwd: ROOT }],
      ["Next.js build (@groomygaadi/mechanic)", "pnpm", ["--filter", "@groomygaadi/mechanic", "build"], { cwd: ROOT }],
      ["Next.js build (@groomygaadi/ops)", "pnpm", ["--filter", "@groomygaadi/ops", "build"], { cwd: ROOT }],
    );
  }

  const results = [];
  for (const [name, cmd, cmdArgs, opts] of gates) {
    results.push(await runCommandGate(name, cmd, cmdArgs, opts));
  }
  return results;
}

async function main() {
  const totalStart = performance.now();

  if (!jsonOutput) {
    console.log(
      `\n${c.bold}GroomyGaadi Full-Stack Verification Harness${c.reset} ${c.dim}[mode=${mode}${strict ? ", strict" : ""}]${c.reset}\n`,
    );
  }

  const results =
    mode === "e2e"
      ? await runE2ESuite()
      : await runStaticAndIntegrationSuite(mode === "full");

  const totalDurationMs = performance.now() - totalStart;
  const passed = results.filter((r) => r.status === "PASS").length;
  const skipped = results.filter((r) => r.status === "SKIP").length;
  const failed = results.filter((r) => r.status === "FAIL").length;
  const exitCode = failed > 0 ? 1 : 0;

  if (jsonOutput) {
    console.log(
      JSON.stringify(
        {
          mode,
          strict,
          ok: exitCode === 0,
          passed,
          skipped,
          failed,
          totalDurationMs: Math.round(totalDurationMs),
          gates: results.map((r) => ({
            ...r,
            durationMs: Math.round(r.durationMs),
          })),
        },
        null,
        2,
      ),
    );
  } else {
    const summaryColor = failed > 0 ? c.red : skipped > 0 ? c.yellow : c.green;
    console.log(
      `\n${c.bold}Summary:${c.reset} ${summaryColor}${passed} passed, ${skipped} skipped, ${failed} failed${c.reset} ${c.dim}(${fmtMs(totalDurationMs)})${c.reset}\n`,
    );
  }

  process.exit(exitCode);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
