// Límites de uso simulados (AccountsUsage). Pistas: «clientes» casi sin semana; «trabajo» de Claude, sin dato;
// la principal de Codex con un dato viejo ya renovado; Antigravity no lo apunta en disco.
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
  "claude/personal": { state: "ok", readAt: at(-4 * 60_000), plan: "", error: "",
    windows: [win("5h", 23, 2.5 * HOUR), win("week", 48, 31 * HOUR)] },
  "claude/clientes": { state: "ok", readAt: at(-2 * HOUR), plan: "", error: "",
    windows: [win("5h", 64, 1.2 * HOUR), win("week", 93, 3 * 24 * HOUR), win("week", 100, 3 * 24 * HOUR, "Opus")] },
  "codex/principal": { state: "ok", readAt: at(-12 * 24 * HOUR), plan: "plus", error: "",
    windows: [win("5h", 1, -11 * 24 * HOUR), win("week", 36, -9 * 24 * HOUR)] },
};

export function usageOf(accounts: Account[]): AccountUsage[] {
  return accounts.map((a) => {
    const known = DATA[`${a.tool}/${a.name}`];
    if (known) return { tool: a.tool, name: a.name, ...known };
    const state = a.tool === "claude" || a.tool === "codex" ? "no_data" : "unsupported";
    return { tool: a.tool, name: a.name, state, readAt: "", plan: "", windows: [], error: "" };
  });
}
