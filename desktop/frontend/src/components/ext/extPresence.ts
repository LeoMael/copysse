// En qué otras cuentas está una extensión y si es igual (sale de la matriz). Sin React: se prueba aparte.
import type { ExtColumn, ExtItem, ExtMatrix, ExtRef } from "../../bridge/extTypes";
import { listText } from "../../lib/format";

export interface Presence { same: ExtColumn[]; differs: ExtColumn[]; missing: ExtColumn[] }

const sameColumn = (c: ExtColumn, r: ExtRef) => c.tool === r.tool && (r.scope === "machine" ? c.scope === "machine" : c.scope !== "machine" && c.account === r.account);

/** null: no entra en la comparación (solo se muestra) o aún no se sabe. */
export function presenceOf(x: ExtItem, m: ExtMatrix | undefined): Presence | null {
  const row = m?.rows.find((r) => r.key === x.key && r.origin === x.origin && r.project === x.project);
  if (!m || !row || !x.hash) return null;
  const out: Presence = { same: [], differs: [], missing: [] };
  m.columns.forEach((col, i) => {
    if (sameColumn(col, x)) return;
    const item = row.cells[i]?.item;
    (!item ? out.missing : item.hash === x.hash ? out.same : out.differs).push(col);
  });
  return out;
}

/** «Igual en Codex · distinta en Claude Code (trabajo) · falta en 2 cuentas». */
export function presenceText(p: Presence, place: (c: ExtColumn) => string): string {
  if (p.same.length + p.differs.length === 0) return "Solo está aquí";
  const names = (cols: ExtColumn[]) => listText(cols.map(place), "y");
  return [
    p.same.length > 0 && `Igual en ${names(p.same)}`,
    p.differs.length > 0 && `Distinta en ${names(p.differs)}`,
    p.missing.length > 0 && `Falta en ${p.missing.length === 1 ? place(p.missing[0]!) : `${p.missing.length} sitios más`}`,
  ].filter(Boolean).join(" · ");
}
