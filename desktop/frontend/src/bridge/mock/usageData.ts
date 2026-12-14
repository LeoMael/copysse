// Límites de uso simulados (AccountsUsage y AccountUsageProbe). Pistas: «clientes» casi sin semana; «trabajo» de Claude,
// sin dato; la principal de Codex con un dato viejo ya renovado; Antigravity se pregunta en vivo (la cuenta 2 falla).
// Claude y Codex también se pueden preguntar en vivo (probeUsage): lo apuntado puede ir atrasado.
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
  "claude/personal": { state: "ok", live: false, canProbe: true, readAt: at(-4 * 60_000), plan: "", error: "",
    windows: [win("5h", 23, 2.5 * HOUR), win("week", 48, 31 * HOUR)] },
  "claude/clientes": { state: "ok", live: false, canProbe: true, readAt: at(-2 * HOUR), plan: "", error: "",
    windows: [win("5h", 64, 1.2 * HOUR), win("week", 93, 3 * 24 * HOUR), win("week", 100, 3 * 24 * HOUR, "Opus")] },
  "codex/principal": { state: "ok", live: false, canProbe: true, readAt: at(-12 * 24 * HOUR), plan: "plus", error: "",
    windows: [win("5h", 1, -11 * 24 * HOUR), win("week", 36, -9 * 24 * HOUR)] },
};

export function usageOf(accounts: Account[]): AccountUsage[] {
  return accounts.map((a) => {
    const known = DATA[`${a.tool}/${a.name}`];
    if (known) return { tool: a.tool, name: a.name, ...known };
    const live = a.tool === "agy";
    const state = a.tool === "claude" || a.tool === "codex" ? "no_data" : live ? "live" : "unsupported";
    return { tool: a.tool, name: a.name, state, live, canProbe: live || state === "no_data", readAt: "", plan: "", windows: [], error: "" };
  });
}

/**
 * Lo que diría la herramienta al preguntarle en vivo. Claude: «clientes» ya gastó toda la ventana de 5 h (lo apuntado
 * aún decía que le quedaba); «trabajo», con la sesión caducada. Codex: lo de ahora. agy (`/usage`): por grupo de modelos.
 */
export function probeUsage(tool: string, name: string): AccountUsage {
  const now = new Date().toISOString();
  if (tool === "claude") {
    if (name === "trabajo") throw { message: "La sesión guardada de Claude caducó: abre claude en esa cuenta (basta con abrirlo) y vuelve a consultar." };
    const windows = name === "clientes"
      ? [win("5h", 100, 1.2 * HOUR), win("week", 97, 3 * 24 * HOUR), win("week", 100, 3 * 24 * HOUR, "Opus")]
      : [win("5h", 31, 2.4 * HOUR), win("week", 50, 31 * HOUR)];
    return { tool, name, state: "ok", live: true, canProbe: true, readAt: now, plan: "", error: "", windows };
  }
  if (tool === "codex") {
    return { tool, name, state: "ok", live: true, canProbe: true, readAt: now, plan: "plus", error: "",
      windows: [win("5h", 12, 3 * HOUR), win("week", 40, 4 * 24 * HOUR)] };
  }
  if (tool !== "agy") throw { message: "Esta herramienta no se puede consultar en vivo." };
  if (name === "2") throw { message: "Antigravity 1.5.16 no sabe decir lo que queda: hace falta la 1.5.21 o posterior" };
  return { tool, name, state: "ok", live: true, canProbe: true, readAt: now, plan: "", error: "",
    windows: [win("5h", 22, 4 * HOUR, "Gemini"), win("week", 38, 5 * 24 * HOUR, "Gemini"),
      win("5h", 0, null, "Claude y GPT"), win("week", 35, 4 * 24 * HOUR, "Claude y GPT")] };
}
