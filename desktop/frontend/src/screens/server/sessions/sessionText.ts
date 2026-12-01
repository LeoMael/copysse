// Lo que hay en el servidor, en palabras del usuario (sin React: se prueba aparte).
import type { RemoteChat, RemoteHandoff, RemoteProc, ServerSessions } from "../../../bridge/sessionTypes";
import { countText, formatRelative } from "../../../lib/format";
import type { Status } from "../../../lib/status";
import { memberText } from "../../../lib/stored";

/** No se pudo preguntar cómo está (sin copysse allí o porque falló): «sin sesión» no significa nada. */
export function unknownState(h: RemoteHandoff, s: Pick<ServerSessions, "missing" | "handoffsError">): boolean {
  return h.state === "missing" && (s.missing === "no_copysse" || (s.missing === "" && s.handoffsError !== ""));
}

export function handoffStatus(h: RemoteHandoff, unknown: boolean): Status {
  if (h.error || unknown) return { label: "No se pudo mirar", tone: "warn" };
  if (h.state === "running") return { label: "En marcha", tone: "ok" };
  if (h.state === "stopped") return { label: "Terminó", tone: "muted" };
  return { label: "Sin sesión", tone: "warn" };
}

export const handoffName = (h: RemoteHandoff) => h.project || h.work || "Trabajo";

/** «Lo pasó este equipo» o «lo pasó mael desde otro-portatil». */
export function handoffOrigin(h: RemoteHandoff): string {
  if (h.here) return "Lo pasó este equipo";
  return h.from ? `Lo pasó ${memberText(h.from)}` : "Lo pasó otro equipo (no consta cuál)";
}

export function handoffLine(h: RemoteHandoff): string {
  return [h.startedAt && `empezó ${formatRelative(h.startedAt)}`, h.changes > 0 && countText(h.changes, "archivo cambiado", "archivos cambiados"),
    h.lastActivity && `última actividad ${formatRelative(h.lastActivity)}`].filter(Boolean).join(" · ");
}

export const procLine = (p: RemoteProc) => [p.cwd, p.started && `desde ${formatRelative(p.started)}`, p.pid > 0 && `proceso ${p.pid}`].filter(Boolean).join(" · ");

/** Las que no son de un traspaso (esas salen en su tarjeta): primero las abiertas. */
export function ownChats(list: RemoteChat[]): RemoteChat[] {
  return list.filter((c) => c.handoff === "").sort((a, b) => Number(b.state === "open") - Number(a.state === "open"));
}
