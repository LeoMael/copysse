import type { Check } from "../bridge/types";
import { countText } from "./format";
import type { Status } from "./status";

// Presentación de las comprobaciones de Diagnóstico (agrupar y contar; las decisiones las toma el backend).

export function isProblem(c: Check): boolean {
  return c.level === "warn" || c.level === "error";
}

export function problemSummary(checks: Check[]): string {
  const n = checks.filter(isProblem).length;
  if (n === 0) return "Todo bien";
  return countText(n, "aviso", "avisos");
}

/** Diagnóstico en pocas palabras: «Todo bien» o «3 avisos», con su tono. */
export function checksStatus(checks: Check[]): Status {
  return { label: problemSummary(checks), tone: checks.some(isProblem) ? "warn" : "ok" };
}

/** Agrupa por herramienta conservando el orden en que llegan ("" = copysse en general). */
export function byTool(checks: Check[]): [string, Check[]][] {
  const groups = new Map<string, Check[]>();
  for (const c of checks) groups.set(c.tool, [...(groups.get(c.tool) ?? []), c]);
  return [...groups.entries()];
}
