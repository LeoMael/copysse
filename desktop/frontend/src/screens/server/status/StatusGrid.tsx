import { Download } from "lucide-react";
import type { ReactNode } from "react";
import type { ServerStatus } from "../../../bridge/sessionTypes";
import { Button } from "../../../components/ui/button";
import { StatusDot } from "../../../components/ui/status-dot";
import { copysseTile, statusTiles, updateLabel, type StatusTile } from "./statusText";

// Una celda de la franja: crece para llenar su fila, así la última nunca deja huecos.
function Tile({ tile: t, children }: { tile: StatusTile; children?: ReactNode }) {
  return (
    <div role="group" aria-label={t.name} className="flex min-w-0 flex-[1_1_11rem] flex-col gap-1 bg-surface px-4 py-3">
      <p className="text-xs text-muted-foreground">{t.name}</p>
      <p className="flex items-center gap-2 text-sm font-medium"><StatusDot tone={t.tone} />{t.value}</p>
      {t.detail && <p className="text-xs leading-5 text-muted-foreground [overflow-wrap:anywhere]">{t.detail}</p>}
      {children}
    </div>
  );
}

/**
 * Lo que hay en el servidor, de un vistazo: una franja de celdas separadas por una línea (una sola caja), que llena el
 * ancho sea cual sea el número de celdas. Si la revisión no llegó a mirarlo, no sale (lo dicen sus avisos).
 */
export function StatusGrid({ status: s, busy, onUpdate }: { status: ServerStatus; busy: boolean; onUpdate: () => void }) {
  if (!s.copysse.state) return null;
  const label = updateLabel(s);
  return (
    <section aria-label="Qué hay en el servidor" className="flex flex-wrap gap-px overflow-hidden rounded-lg border border-border bg-border shadow-xs">
      <Tile tile={copysseTile(s)}>
        {label && <div className="pt-1"><Button size="sm" variant="primary" disabled={busy} onClick={onUpdate} aria-label={`${label} copysse en ${s.server}`}><Download aria-hidden="true" /> {label}</Button></div>}
      </Tile>
      {statusTiles(s).map((t) => <Tile key={t.name} tile={t} />)}
    </section>
  );
}
