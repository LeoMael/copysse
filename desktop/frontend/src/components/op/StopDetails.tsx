import type { ServerStopInfo } from "../../bridge/sessionTypes";
import { formatRelative, sessionTitle } from "../../lib/format";
import { toolName } from "../../lib/tools";

function Row({ label, value }: { label: string; value: string }) {
  if (!value) return null;
  return (
    <div className="flex gap-2">
      <dt className="w-28 shrink-0 text-muted-foreground">{label}</dt>
      <dd className="min-w-0 break-all">{value}</dd>
    </div>
  );
}

/** Parar algo en el servidor (server_stop y handoff_stop): qué es exactamente lo que se para. */
export function StopDetails({ stop: s }: { stop: ServerStopInfo }) {
  return (
    <dl role="group" aria-label="Qué se para" className="flex flex-col gap-1 text-[0.8125rem]">
      <Row label="Herramienta" value={toolName(s.tool)} />
      <Row label="Conversación" value={s.title ? `«${sessionTitle(s.title)}»` : ""} />
      <Row label="Traspaso" value={s.handoff} />
      <Row label="Lo pasó" value={s.handoff ? (s.here ? "este equipo" : s.from || "otro equipo (no consta cuál)") : ""} />
      <Row label="Carpeta" value={s.cwd} />
      <Row label="Proceso" value={s.pid > 0 ? String(s.pid) : ""} />
      <Row label="Empezó" value={s.started ? formatRelative(s.started) : ""} />
    </dl>
  );
}
