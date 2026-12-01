import { Download } from "lucide-react";
import type { ReactNode } from "react";
import type { ServerStatus } from "../../../bridge/sessionTypes";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { StatusDot } from "../../../components/ui/status-dot";
import { copysseTile, statusTiles, updateLabel, type StatusTile } from "./statusText";

function Tile({ tile: t, children }: { tile: StatusTile; children?: ReactNode }) {
  return (
    <Card role="group" aria-label={t.name} className="flex flex-col gap-1 px-4 py-3">
      <p className="text-xs text-muted-foreground">{t.name}</p>
      <p className="flex items-center gap-2 text-sm font-medium"><StatusDot tone={t.tone} />{t.value}</p>
      {t.detail && <p className="text-xs leading-5 text-muted-foreground [overflow-wrap:anywhere]">{t.detail}</p>}
      {children}
    </Card>
  );
}

/** Lo que hay en el servidor, de un vistazo. Si la revisión no llegó a mirarlo, no sale (lo dicen sus avisos). */
export function StatusGrid({ status: s, busy, onUpdate }: { status: ServerStatus; busy: boolean; onUpdate: () => void }) {
  if (!s.copysse.state) return null;
  const label = updateLabel(s);
  return (
    <section aria-label="Qué hay en el servidor" className="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">
      <Tile tile={copysseTile(s)}>
        {label && <div className="pt-1"><Button size="sm" variant="primary" disabled={busy} onClick={onUpdate} aria-label={`${label} copysse en ${s.server}`}><Download aria-hidden="true" /> {label}</Button></div>}
      </Tile>
      {statusTiles(s).map((t) => <Tile key={t.name} tile={t} />)}
    </section>
  );
}
