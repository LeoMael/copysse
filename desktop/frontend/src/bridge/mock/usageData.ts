// Límites de uso simulados (AccountsUsage y AccountUsageProbe). Pistas: «clientes» casi sin semana; «trabajo» de Claude,
// sin dato; la principal de Codex con un dato viejo ya renovado; Antigravity se pregunta en vivo (la cuenta 2 falla).
import type { Account } from "../types";
import type { AccountUsage, UsageWindow } from "../usageTypes";

const HOUR = 3_600_000;

function at(fromNowMs: number): string {
  return new Date(Date.now() + fromNowMs).toISOString();
}

function win(kind: UsageWindow["kind"], used: number, resetsInMs: number | null, scope = ""): UsageWindow {
  const renewed = resetsInMs !== null && resetsInMs <= 0;
  return { kind, scope, minutes: kind === "5h" ? 300 : 10_080, usedPercent: used, leftPercent: Math.max(0, 100 - used),
    resetsAt: resetsInMs === null ? "" : at(resetsInMs), renewed };
}

const DATA: Record<string, Omit<AccountUsage, "tool" | "name">> = {
  "claude/personal": { state: "ok", live: false, readAt: at(-4 * 60_000), plan: "", error: "",
    windows: [win("5h", 23, 2.5 * HOUR), win("week", 48, 31 * HOUR)] },
  "claude/clientes": { state: "ok", live: false, readAt: at(-2 * HOUR), plan: "", error: "",
    windows: [win("5h", 64, 1.2 * HOUR), win("week", 93, 3 * 24 * HOUR), win("week", 100, 3 * 24 * HOUR, "Opus")] },
  "codex/principal": { state: "ok", live: false, readAt: at(-12 * 24 * HOUR), plan: "plus", error: "",
    windows: [win("5h", 1, -11 * 24 * HOUR), win("week", 36, -9 * 24 * HOUR)] },
};

export function usageOf(accounts: Account[]): AccountUsage[] {
  return accounts.map((a) => {
    const known = DATA[`${a.tool}/${a.name}`];
    if (known) return { tool: a.tool, name: a.name, ...known };
    const live = a.tool === "agy";
    const state = a.tool === "claude" || a.tool === "codex" ? "no_data" : live ? "live" : "unsupported";
    return { tool: a.tool, name: a.name, state, live, readAt: "", plan: "", windows: [], error: "" };
  });
}

/** Lo que diría agy al preguntarle (`/usage`): por grupo de modelos, lo que queda. */
export function probeUsage(tool: string, name: string): AccountUsage {
  if (tool !== "agy") throw { message: "Esta herramienta no se puede consultar en vivo." };
  if (name === "2") throw { message: "Antigravity 1.5.16 no sabe decir lo que queda: hace falta la 1.5.21 o posterior" };
  return { tool, name, state: "ok", live: true, readAt: new Date().toISOString(), plan: "", error: "",
    windows: [win("5h", 22, 4 * HOUR, "Gemini"), win("week", 38, 5 * 24 * HOUR, "Gemini"),
      win("5h", 0, null, "Claude y GPT"), win("week", 35, 4 * 24 * HOUR, "Claude y GPT")] };
}
