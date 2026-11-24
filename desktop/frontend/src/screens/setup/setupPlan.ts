// Lectura del plan de «Preparar este equipo» (SetupPlan): qué falta y qué se puede hacer desde aquí.
import type { SetupItem } from "../../bridge/setupTypes";
import { plural } from "../../lib/format";
import type { Status } from "../../lib/status";

/** El equipo está listo: no falta nada, ni siquiera algo bloqueado (todo needed = false). */
export function setupReady(items: SetupItem[]): boolean {
  return items.every((s) => !s.needed);
}

/** Lo que falta preparar en este equipo y se puede hacer desde aquí (needed y no blocked). */
export function pendingSetup(items: SetupItem[]): SetupItem[] {
  return items.filter((s) => s.needed && !s.blocked);
}

/** Estado en pocas palabras, para Inicio: «Listo», «Falta 1 paso» o «Hecho lo posible» (queda algo bloqueado). */
export function setupStatus(items: SetupItem[]): Status {
  if (setupReady(items)) return { label: "Listo", tone: "ok" };
  const n = pendingSetup(items).length;
  if (n === 0) return { label: "Hecho lo posible", tone: "muted" };
  return { label: `${plural(n, "Falta", "Faltan")} ${n} ${plural(n, "paso", "pasos")}`, tone: "warn" };
}
