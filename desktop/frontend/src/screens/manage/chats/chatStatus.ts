// El estado de una conversación de este equipo en palabras del usuario (Inicio y Gestión). Sin React.
import type { LocalChat } from "../../../bridge/chatTypes";
import type { BadgeTone } from "../../../components/ui/badge";
import { statusTone } from "../../../lib/hubChats";

export interface ChatStatus {
  label: string;
  tone: BadgeTone;
}

/** Los estados por los que se filtra. */
export type ChatStatusId = "open" | "handoff" | "up_to_date" | "local_newer" | "local_only";

export const STATUS_NAMES: Record<ChatStatusId, string> = {
  open: "Abiertas ahora", handoff: "Trabajando en el servidor", up_to_date: "Al día con el servidor", local_newer: "Cambiaron aquí", local_only: "Solo aquí",
};

/** Lo que se sabe sin conectarse: lo que cambió allí se ve en Servidor → Conversaciones. */
export function statusId(c: LocalChat): ChatStatusId {
  if (c.state === "open") return "open";
  if (c.handoff) return "handoff";
  if (!c.hub) return "local_only";
  return c.hub.status === "up_to_date" ? "up_to_date" : "local_newer";
}

/** Abierta ahora · trabajando en el servidor · lo que se sepa de su copia allí · solo aquí. */
export function chatStatus(c: LocalChat): ChatStatus {
  if (c.state === "open") return { label: "Abierta ahora", tone: "warn" };
  if (c.handoff) return { label: c.handoff.server ? `Trabajando en ${c.handoff.server}` : "Llegó de otro equipo", tone: "accent" };
  if (c.hub) return { label: c.hub.statusLabel, tone: statusTone(c.hub.status) };
  return { label: "Solo aquí", tone: "neutral" };
}
