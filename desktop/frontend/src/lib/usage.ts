// Qué se enseña de los límites de uso de una cuenta (Gestión → Cuentas e Inicio): lo que queda, con qué color y cuándo
// se renueva. El dato es lo último que apuntó la herramienta; si la ventana ya se renovó, lo gastado no cuenta.
import type { AccountUsage, UsageWindow } from "../bridge/usageTypes";
import type { StatusTone } from "./status";

/** Los límites de una cuenta en la lista de AccountsUsage. */
export function findUsage(list: AccountUsage[] | undefined, tool: string, name: string): AccountUsage | undefined {
  return list?.find((u) => u.tool === tool && u.name === name);
}

/** «5 h», «Semana» o «Semana · Opus». */
export function windowLabel(w: UsageWindow): string {
  const base = w.kind === "5h" ? "5 h" : w.kind === "week" ? "Semana" : w.minutes > 0 ? `${w.minutes} min` : "Límite";
  return w.scope ? `${base} · ${w.scope}` : base;
}

/** Lo que queda, de 0 a 100 y sin decimales: si ya se renovó, todo. */
export function leftOf(w: UsageWindow): number {
  return w.renewed ? 100 : Math.max(0, Math.min(100, Math.floor(w.leftPercent)));
}

/** Verde con margen, ámbar por debajo del 30 % y rojo por debajo del 10 %. */
export function usageTone(left: number): Exclude<StatusTone, "muted"> {
  if (left < 10) return "danger";
  if (left < 30) return "warn";
  return "ok";
}

const HM = new Intl.DateTimeFormat("es", { hour: "2-digit", minute: "2-digit" });
const DAY = new Intl.DateTimeFormat("es", { weekday: "short", day: "numeric" });

/** «Se renueva a las 18:29» (hoy), «Se renueva mañana a las 9:00», «Se renueva lun 21 a las 9:00» o «Ya se renovó». */
export function resetText(w: UsageWindow, now = Date.now()): string {
  if (w.renewed) return "Ya se renovó";
  const t = new Date(w.resetsAt);
  if (!w.resetsAt || Number.isNaN(t.getTime())) return w.usedPercent === 0 ? "Sin empezar a gastar" : "";
  const day = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
  const days = Math.round((day(t) - day(new Date(now))) / 86_400_000);
  const hm = HM.format(t);
  if (days <= 0) return `Se renueva a las ${hm}`;
  if (days === 1) return `Se renueva mañana a las ${hm}`;
  return `Se renueva ${DAY.format(t).replace(".", "")} a las ${hm}`;
}

/** La frase entera para un lector de pantalla: «5 h: queda el 52 %. Se renueva a las 18:29.». */
export function windowSentence(w: UsageWindow, now = Date.now()): string {
  const reset = resetText(w, now);
  return `${windowLabel(w)}: queda el ${leftOf(w)} %.${reset ? ` ${reset}.` : ""}`;
}

/** Lo más justo de la cuenta (lo que menos le queda); null sin dato. */
export function tightest(u: AccountUsage | undefined): number | null {
  if (!u || u.state !== "ok" || u.windows.length === 0) return null;
  return Math.min(...u.windows.map(leftOf));
}
