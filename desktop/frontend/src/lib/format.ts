// Formato de presentación (sin lógica de negocio).

const UNITS = ["B", "KB", "MB", "GB"];

/** Tamaño legible en unidades de 1000: "512 B", "830 KB", "4.6 MB", "1.2 GB" (KB sin decimal; MB y GB con uno). */
export function formatSize(bytes: number): string {
  let n = bytes;
  let u = 0;
  while (u < UNITS.length - 1 && Number(n.toFixed(u < 2 ? 0 : 1)) >= 1000) {
    n /= 1000;
    u++;
  }
  return `${n.toFixed(u < 2 ? 0 : 1)} ${UNITS[u]}`;
}

/** Título de una conversación para mostrar (las que no lo tienen, «(sin título)»). */
export function sessionTitle(title: string): string {
  return title || "(sin título)";
}

export function baseName(path: string): string {
  return path.split(/[\\/]/).pop() ?? path;
}

/** Concordancia de número: `one` si n es 1 y `many` en otro caso ("1 sesión", "2 sesiones"). */
export function plural(n: number, one: string, many: string): string {
  return n === 1 ? one : many;
}

/** El número con su palabra concordada: "1 cuenta", "3 cuentas". */
export function countText(n: number, one: string, many: string): string {
  return `${n} ${plural(n, one, many)}`;
}

/** "1 conversación" / "4 conversaciones". */
export function conversationsText(n: number): string {
  return countText(n, "conversación", "conversaciones");
}

const REL = new Intl.RelativeTimeFormat("es", { numeric: "auto" });
const STEPS: [Intl.RelativeTimeFormatUnit, number][] = [
  ["year", 31_536_000], ["month", 2_592_000], ["week", 604_800], ["day", 86_400], ["hour", 3_600], ["minute", 60],
];

/** "hace 2 horas", "ayer"… */
export function formatRelative(rfc3339: string, now = Date.now()): string {
  const t = new Date(rfc3339).getTime();
  if (Number.isNaN(t)) return rfc3339;
  const secs = Math.round((t - now) / 1000);
  for (const [unit, size] of STEPS) {
    if (Math.abs(secs) >= size) return REL.format(Math.round(secs / size), unit);
  }
  return "ahora mismo";
}

const DATE = new Intl.DateTimeFormat("es", { dateStyle: "medium", timeStyle: "short" });

/** "26 nov 2026, 10:30" (la hora de este equipo). */
export function formatDate(rfc3339: string): string {
  const d = new Date(rfc3339);
  return Number.isNaN(d.getTime()) ? rfc3339 : DATE.format(d);
}

/** Una enumeración en español: "A", "A o B", "A, B o C" (con `conj` = "y", "A, B y C"). */
export function listText(items: string[], conj: "o" | "y" = "o"): string {
  if (items.length <= 1) return items[0] ?? "";
  return `${items.slice(0, -1).join(", ")} ${conj} ${items[items.length - 1]}`;
}
