#!/usr/bin/env node
/**
 * Claude-first task router for Cursor agents.
 *
 * Usage:
 *   node scripts/model-route.mjs --task "fix login CORS"
 *   node scripts/model-route.mjs --task "..." --json
 *   node scripts/model-route.mjs --classify   # stdin: Task tool JSON
 *
 * Cursor cannot change the parent chat model from the repo. This router:
 *   - recommends a Claude model for the current task
 *   - rewrites Task/subagent models onto the Claude family
 */
import process from "node:process";

export const MODELS = {
  haiku: "claude-haiku-5-5-thinking-high",
  sonnet: "claude-sonnet-5-5-high",
  opus: "claude-opus-5-5-high",
};

const RULES = [
  { id: "trivial", model: MODELS.haiku, re: /\b(typo|rename|format|lint|comment|prettier|whitespace|docs? typo|copy tweak)\b/i },
  { id: "explore", model: MODELS.sonnet, re: /\b(explore|find|where is|search|list files|how does|investigate codebase)\b/i },
  { id: "review", model: MODELS.opus, re: /\b(security|architecture|threat|review|audit|concurrency|race|idempoten)\b/i },
  { id: "plan", model: MODELS.opus, re: /\b(plan|design|schema|adr|trade-?off|spec)\b/i },
  { id: "debug", model: MODELS.sonnet, re: /\b(debug|failing|bug|regression|stack trace|500|cors|failed to fetch)\b/i },
  { id: "verify", model: MODELS.sonnet, re: /\b(harness|verify|test|e2e|typecheck|ci)\b/i },
  { id: "ui", model: MODELS.sonnet, re: /\b(ui|frontend|next\.?js|css|layout|browser)\b/i },
  { id: "api", model: MODELS.sonnet, re: /\b(api|backend|go |postgres|postgis|migration)\b/i },
];

export function isClaudeModel(model) {
  return typeof model === "string" && /^claude[-_]/i.test(model.trim());
}

export function classify(text) {
  const input = String(text ?? "");
  for (const rule of RULES) {
    if (rule.re.test(input)) {
      return { class: rule.id, model: rule.model, reason: `matched ${rule.id}` };
    }
  }
  return { class: "implement", model: MODELS.sonnet, reason: "default implementation" };
}

export function routeTaskInput(input) {
  const blob = [input?.description, input?.prompt, input?.subagent_type].filter(Boolean).join("\n");
  const rec = classify(blob);
  const current = typeof input?.model === "string" ? input.model : "";
  if (isClaudeModel(current)) {
    return { ...rec, model: current, switched: false, reason: "kept requested Claude model" };
  }
  return { ...rec, switched: true, previous: current || null };
}

function readStdin() {
  return new Promise((resolve) => {
    let buf = "";
    process.stdin.setEncoding("utf8");
    process.stdin.on("data", (c) => {
      buf += c;
    });
    process.stdin.on("end", () => resolve(buf));
  });
}

const args = process.argv.slice(2);
const json = args.includes("--json");

if (args.includes("--classify")) {
  const raw = await readStdin();
  let payload = {};
  try {
    payload = raw ? JSON.parse(raw) : {};
  } catch {
    payload = { prompt: raw };
  }
  const input = payload.tool_input ?? payload.input ?? payload;
  const routed = routeTaskInput(input);
  process.stdout.write(JSON.stringify(routed));
} else {
  const taskIdx = args.indexOf("--task");
  const task = taskIdx >= 0 ? args.slice(taskIdx + 1).filter((a) => a !== "--json").join(" ") : args.filter((a) => a !== "--json").join(" ");
  const rec = classify(task);
  if (json) {
    console.log(JSON.stringify(rec, null, 2));
  } else {
    console.log(`${rec.model}  (${rec.class}: ${rec.reason})`);
  }
}
