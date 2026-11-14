import type { Session } from "../bridge/types";

/** Filtro de texto de la tabla (solo presentación). */
export function filterSessions(items: Session[], query: string): Session[] {
  const q = query.trim().toLowerCase();
  if (!q) return items;
  return items.filter((s) => [s.title, s.cwd, s.id].some((v) => v.toLowerCase().includes(q)));
}
