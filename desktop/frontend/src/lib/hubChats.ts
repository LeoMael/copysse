// Qué se puede hacer con cada conversación del servidor según su estado (sin React: se prueba aparte).
import type { HubChat, SyncStatus } from "../bridge/serverTypes";

/** El tono de la insignia de cada estado (los de Badge). */
export type ChatTone = "ok" | "neutral" | "accent" | "warn";

const PUSH: SyncStatus[] = ["local_only", "local_newer", "diverged"];
const PULL: SyncStatus[] = ["server_only", "server_newer", "diverged"];

/** Hay algo de aquí que subir (si se separaron, lo de aquí se guarda como copia aparte). */
export const canPush = (c: { status: SyncStatus }) => PUSH.includes(c.status);
/** Hay algo del servidor que traer. */
export const canPull = (c: { status: SyncStatus }) => PULL.includes(c.status);

const TONE: Record<SyncStatus, ChatTone> = {
  up_to_date: "ok",
  local_only: "neutral",
  server_only: "accent",
  local_newer: "accent",
  server_newer: "accent",
  diverged: "warn",
  unknown: "warn",
};

export const statusTone = (s: SyncStatus): ChatTone => TONE[s];

export interface Pending {
  push: number;
  /** De las de subir, las que solo están en este equipo. */
  localOnly: number;
  pull: number;
}

/** Cuántas hay para subir y para traer (la barra de acciones). */
export function pending(chats: HubChat[]): Pending {
  return { push: chats.filter(canPush).length, localOnly: chats.filter(onlyHere).length, pull: chats.filter(canPull).length };
}

/** Primero lo que pide algo (traer, luego subir), después lo que está al día; dentro, como llega. */
export function sortChats(chats: HubChat[]): HubChat[] {
  const rank = (c: HubChat) => (canPull(c) ? 0 : canPush(c) ? 1 : 2);
  return [...chats].sort((a, b) => rank(a) - rank(b));
}

/** Solo está en este equipo: no se subió (o se borró del servidor). Lo demás está de verdad guardado allí. */
export const onlyHere = (c: HubChat) => c.status === "local_only";
