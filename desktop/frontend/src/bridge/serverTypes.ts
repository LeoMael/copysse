// Tipos del servidor propio (DESKTOP_BRIDGE.md, «Ampliación: servidor propio»). Mismo nombre en Go y en TS.
// Ninguno lleva secretos: las frases de paso van como argumentos sueltos de Start* y la de sudo por op:input.
import type { AuthExportMode } from "./types";

/** Un servidor registrado en este equipo (Servers no se conecta). */
export interface Server {
  name: string;
  /** usuario@equipo con el que entra copysse (el usuario dedicado). */
  target: string;
  hubDir: string;
  default: boolean;
  /** Espacios con llave en este equipo. */
  spaces: string[];
}

/** Estado de una conversación del servidor frente a este equipo. */
export type SyncStatus = "up_to_date" | "local_only" | "server_only" | "local_newer" | "server_newer" | "diverged";

export interface HubChat {
  tool: string;
  id: string;
  title: string;
  /** "" si solo está aquí. */
  project: string;
  status: SyncStatus;
  /** El estado en palabras del usuario («Más nueva en el servidor»); nunca «fork» ni «rev». */
  statusLabel: string;
  size: number;
  /** nombre@equipo que subió la última versión ("" si solo está aquí). */
  by: string;
}

export interface HubList {
  server: string;
  space: string;
  chats: HubChat[];
}

export type DeliveryState = "pending" | "consumed" | "expired";

/** Una entrega de cuenta del registro (nunca el secreto). */
export interface Delivery {
  id: string;
  tool: string;
  account: string;
  mode: AuthExportMode;
  /** nombre@equipo que la subió. */
  from: string;
  createdAt: string;
  expiresAt: string;
  keep: boolean;
  state: DeliveryState;
  /** Equipos que la instalaron, separados por comas. */
  usedBy: string;
}

export interface ServerSetupReq {
  /** administrador@equipo (con sudo): solo se usa una vez. */
  admin: string;
  /** "" = el del equipo. */
  name: string;
  /** "" = copysse. */
  user: string;
  default: boolean;
}

export interface PushReq {
  server: string;
  tool: string;
  account: string;
  /** Vacío = todas las que cambiaron aquí. */
  ids: string[];
  withMemory: boolean;
}

export interface PullReq {
  server: string;
  /** "" = todas. */
  tool: string;
  account: string;
  /** Vacío = todas las nuevas en el servidor. */
  ids: string[];
  /** "" = la carpeta que dice la conversación (se confirma). */
  cwd: string;
}

export interface AccountPushReq {
  server: string;
  tool: string;
  account: string;
  mode: AuthExportMode;
  /** 1–168; 0 = 24. */
  ttlHours: number;
  keep: boolean;
}

export interface AccountPullReq {
  server: string;
  /** "" = la más reciente pendiente. */
  delivery: string;
  /** "" = la de la entrega. */
  tool: string;
  /** "" = la de la entrega si existe aquí; si no, la principal. */
  account: string;
}
