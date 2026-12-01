import { ArrowDownToLine, Eye, LogIn, Square } from "lucide-react";
import type { RemoteHandoff } from "../../../bridge/sessionTypes";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { StatusDot } from "../../../components/ui/status-dot";
import { sessionTitle } from "../../../lib/format";
import { toolName } from "../../../lib/tools";
import { handoffLine, handoffName, handoffOrigin, handoffStatus } from "./sessionText";

interface Props {
  handoff: RemoteHandoff;
  server: string;
  /** No se pudo preguntar cómo está. */
  unknown: boolean;
  busy: boolean;
  onEnter: () => void;
  onShow: () => void;
  onStop: () => void;
  onBack: () => void;
}

function Notes({ handoff: h }: Pick<Props, "handoff">) {
  return (
    <>
      {h.error && <p className="text-[0.8125rem] leading-5 text-warning-foreground">{h.unreadable ? "Su estado no se puede leer en el servidor, así que nada suyo se borra ni se para" : "No se pudo mirar"}: {h.error}{h.unreadable && ". Si lo hizo una versión más nueva, actualiza copysse allí; si ya no lo usas, borra ese archivo en el servidor (es solo su estado)."}</p>}
      {h.returned && !h.kept && <p className="text-[0.8125rem] leading-5 text-warning-foreground">Ya lo trajiste, pero falta limpiar el servidor: tráelo otra vez para terminar.</p>}
      {h.kept && <p className="text-[0.8125rem] leading-5 text-warning-foreground">
        Ya lo trajiste, pero el servidor se quedó como estaba (la carpeta de trabajo y la conversación siguen allí): tráelo otra vez para traer lo nuevo y limpiarlo.
      </p>}
      {!h.here && <p className="text-xs leading-5 text-muted-foreground">Solo se puede traer desde el equipo que lo pasó.</p>}
    </>
  );
}

/** Un trabajo que está en el servidor, lo pasara el equipo que lo pasara: cómo está y qué se puede hacer desde aquí. */
export function RemoteHandoffCard({ handoff: h, server, unknown, busy, onEnter, onShow, onStop, onBack }: Props) {
  const name = handoffName(h);
  const status = handoffStatus(h, unknown);
  const line = handoffLine(h);
  return (
    <Card role="group" aria-label={`${name} en ${server}`} className="flex h-full flex-col gap-3 p-4">
      <div className="flex items-start gap-3">
        <ToolIcon tool={h.tool} name={toolName(h.tool)} />
        <div className="flex min-w-0 flex-1 flex-col">
          <p className="truncate text-sm font-semibold leading-5">{name} <span className="font-normal text-muted-foreground">en {server}</span></p>
          <p className="truncate text-[0.8125rem] text-muted-foreground" title={h.title}>{h.title ? `«${sessionTitle(h.title)}»` : toolName(h.tool)}</p>
        </div>
        <span className="flex shrink-0 items-center gap-2 text-[0.8125rem] font-medium"><StatusDot tone={status.tone} />{status.label}</span>
      </div>
      {line && <p className="text-[0.8125rem] leading-5">{line.charAt(0).toUpperCase() + line.slice(1)}</p>}
      <div><Badge tone={h.here ? "neutral" : "accent"}>{handoffOrigin(h)}</Badge></div>
      <Notes handoff={h} />
      <div className="mt-auto flex flex-wrap gap-2">
        {h.here && <Button size="sm" variant="primary" onClick={onBack} aria-label={`Traer de vuelta ${name}`}><ArrowDownToLine aria-hidden="true" /> Traer de vuelta</Button>}
        {h.attach && <Button size="sm" onClick={onEnter} aria-label={`Entrar en ${name}`}><LogIn aria-hidden="true" /> Entrar…</Button>}
        <Button size="sm" onClick={onShow} aria-label={`Ver ${name}`}><Eye aria-hidden="true" /> Ver</Button>
        {h.state === "running" && <Button size="sm" variant="ghost" className={h.here ? undefined : "text-danger hover:bg-danger-soft"} disabled={busy} onClick={onStop} aria-label={`Parar ${name}`}>
          <Square aria-hidden="true" /> Parar…</Button>}
      </div>
    </Card>
  );
}
