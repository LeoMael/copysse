// En qué punto está la conexión con un servidor (sin React).
import type { ServerSummary } from "../../bridge/workspaceTypes";
import { asksPassword } from "../../lib/server";
import type { BadgeTone } from "../ui/badge";

export interface LinkState {
  kind: "checking" | "connected" | "available" | "password" | "offline" | "closed";
  label: string;
  tone: BadgeTone;
}

const STATE: Record<LinkState["kind"], Omit<LinkState, "kind">> = {
  checking: { label: "Conectando…", tone: "neutral" },
  connected: { label: "Conectado", tone: "ok" },
  available: { label: "Disponible", tone: "ok" },
  password: { label: "Pide contraseña", tone: "warn" },
  offline: { label: "Sin conexión", tone: "danger" },
  closed: { label: "Desconectado", tone: "neutral" },
};

/** Según el último intento (el resumen). «Disponible»: respondió, pero ssh no mantiene la conexión abierta (Windows). */
export function linkState({ data, error }: { data: ServerSummary | undefined; error: string | undefined }, closed: boolean): LinkState {
  const kind = closed ? "closed" : error ? (asksPassword(error) ? "password" : "offline") : !data ? "checking" : data.connection === "connected" ? "connected" : "available";
  return { kind, ...STATE[kind] };
}
