import { ArrowDownToLine } from "lucide-react";
import type { HandoffEntry } from "../../bridge/handoffTypes";
import { CopyButton } from "../../components/CopyButton";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Button } from "../../components/ui/button";
import { Card } from "../../components/ui/card";
import { StatusDot } from "../../components/ui/status-dot";
import { formatRelative, sessionTitle } from "../../lib/format";
import { toolName } from "../../lib/tools";
import type { Status } from "../../lib/status";

/** El estado del agente con su tono: en marcha (bien), terminó (revisar) o sin sesión (atención). */
function statusOf(h: HandoffEntry): Status {
  if (h.error) return { label: "Sin conexión", tone: "warn" };
  if (h.state === "running") return { label: "En marcha", tone: "ok" };
  if (h.state === "stopped") return { label: "Terminó", tone: "muted" };
  return { label: "Sin sesión", tone: "warn" };
}

/**
 * Un trabajo que sigue en el servidor (Inicio y Servidor → Sesiones): proyecto, herramienta, estado («en marcha desde hace
 * 2 h · 5 archivos cambiados»), última actividad, el comando para verlo y «Traer de vuelta» (también para uno que ya se
 * trajo pero dejó el servidor como estaba, que así se limpia).
 */
export function HandoffCard({ entry: h, onBack }: { entry: HandoffEntry; onBack: () => void }) {
  const status = statusOf(h);
  return (
    <Card role="group" aria-label={`${h.project} en ${h.server}`} className="flex flex-col gap-3 p-4">
      <div className="flex items-start gap-3">
        <ToolIcon tool={h.tool} name={toolName(h.tool, "")} />
        <div className="flex min-w-0 flex-1 flex-col">
          <p className="text-sm font-semibold leading-5">{h.project} <span className="font-normal text-muted-foreground">en {h.server}</span></p>
          <p className="truncate text-[0.8125rem] text-muted-foreground" title={h.title}>«{sessionTitle(h.title)}»</p>
        </div>
        <span className="flex shrink-0 items-center gap-2 text-[0.8125rem] font-medium"><StatusDot tone={status.tone} />{status.label}</span>
      </div>
      <p className="text-[0.8125rem] leading-5">
        {h.error ? `No se pudo preguntar al servidor: ${h.error}` : h.stateLabel}
        {!h.error && h.lastActivity && <span className="text-muted-foreground"> · última actividad {formatRelative(h.lastActivity)}</span>}
      </p>
      {h.kept && (
        <p className="text-[0.8125rem] leading-5 text-warning-foreground">
          Ya lo trajiste, pero el servidor se quedó como estaba (la carpeta de trabajo y la conversación siguen allí): tráelo otra vez para traer lo nuevo y limpiarlo.
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button size="sm" variant="primary" onClick={onBack} aria-label={`Traer de vuelta ${h.project}`}><ArrowDownToLine aria-hidden="true" /> Traer de vuelta</Button>
        {h.attach && <CopyButton text={h.attach} label="Copiar comando para verlo" />}
      </div>
    </Card>
  );
}
