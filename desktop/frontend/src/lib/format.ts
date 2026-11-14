// Formato de presentación (sin lógica de negocio).

const UNITS = ["B", "KB", "MB", "GB"];

export function formatSize(bytes: number): string {
  let n = bytes;
  let u = 0;
  while (n >= 1000 && u < UNITS.length - 1) {
    n /= 1000;
    u++;
  }
  return `${u === 0 ? n : n.toFixed(1)} ${UNITS[u]}`;
}

const DATE = new Intl.DateTimeFormat("es", { dateStyle: "medium", timeStyle: "short" });

export function formatDate(rfc3339: string): string {
  const d = new Date(rfc3339);
  return Number.isNaN(d.getTime()) ? rfc3339 : DATE.format(d);
}

export function baseName(path: string): string {
  return path.split(/[\\/]/).pop() ?? path;
}

/** Concordancia de número: `one` si n es 1 y `many` en otro caso ("1 sesión", "2 sesiones"). */
export function plural(n: number, one: string, many: string): string {
  return n === 1 ? one : many;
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
