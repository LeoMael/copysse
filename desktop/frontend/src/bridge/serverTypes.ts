// Tipos del servidor propio (DESKTOP_BRIDGE.md, «Ampliación: servidor propio»). Mismo nombre en Go y en TS.
// Ninguno lleva secretos: las frases de paso van como argumentos sueltos de Start* y la de sudo por op:input.
import type { AuthExportMode } from "./types";

/** Si hay una conexión abierta con el servidor (unknown: no se puede saber en este sistema). */
export type ConnState = "connected" | "closed" | "unknown";

/** Un servidor registrado en este equipo (Servers no se conecta). */
export interface Server {
  name: string;
  /** usuario@equipo o un alias de ~/.ssh/config: con lo que entra copysse. */
  target: string;
  /** 0 = el de ssh. */
  port: number;
  /** La llave privada con la que entra ("" = la que elija ssh). */
  identity: string;
  hubDir: string;
  /** Fijado como el de por defecto: pasa por delante del último usado. */
  default: boolean;
  lastUsed: boolean;
  connection: ConnState;
  /** A dónde lleva según ssh (sin él, no se sabe). */
  resolved?: { user: string; host: string; port: number };
  /** Workspaces (o el grupo) con llave en este equipo. */
  spaces: string[];
  /** "" = tu servidor personal; si no, el usuario de ese grupo (copysse-<grupo>): sale en Servidor → Grupos. */
  team: string;
}

/** Estado de una conversación del servidor frente a este equipo (unknown: no se pudo comparar, solo en lo guardado allí). */
export type SyncStatus = "up_to_date" | "local_only" | "server_only" | "local_newer" | "server_newer" | "diverged" | "unknown";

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
  /** El workspace donde está. */
  space: string;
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
  /** Se subió sin frase de entrega: al instalarla no hace falta. */
  noPassphrase?: boolean;
}

export interface ServerSetupReq {
  /** administrador@equipo (con sudo): solo se usa una vez. */
  admin: string;
  /** "" = el del equipo. */
  name: string;
  /** "" = copysse (con team, siempre copysse-<grupo>). */
  user: string;
  default: boolean;
  /** Prepara el usuario de ese grupo. "" = el tuyo. */
  team: string;
  /** Etiqueta de la llave del miembro ("" = tu usuario de este equipo). */
  member: string;
  /** Llave pública (.pub) de OTRO miembro: este equipo no se registra. */
  memberKey: string;
  /** El miembro cuya llave se quita (y se cortan sus sesiones). */
  removeMember: string;
}

export interface PushReq {
  server: string;
  tool: string;
  account: string;
  /** Vacío = todas las que cambiaron aquí. */
  ids: string[];
  withMemory: boolean;
  /** "" = un workspace tuyo; si no, el grupo (en su servidor de grupo). */
  team: string;
  /** El workspace ("" = el último usado; con team, siempre ""). */
  space: string;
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
  /** "" = un workspace tuyo; si no, el grupo (en su servidor de grupo). */
  team: string;
  /** El workspace ("" = el último usado; con team, siempre ""). */
  space: string;
}

export interface AccountPushReq {
  server: string;
  /** El workspace ("" = el último usado). */
  space: string;
  tool: string;
  account: string;
  mode: AuthExportMode;
  /** 1–168; 0 = 24. */
  ttlHours: number;
  keep: boolean;
  /** Sin frase de entrega (por defecto, false: con frase): va cifrada solo con la llave del workspace, y en uno sin cifrar no se admite (dos confirmaciones de peligro más). */
  noPassphrase?: boolean;
}

export interface AccountPullReq {
  server: string;
  /** El workspace ("" = el último usado). */
  space: string;
  /** "" = la más reciente pendiente. */
  delivery: string;
  /** "" = la de la entrega. */
  tool: string;
  /** "" = la de la entrega si existe aquí; si no, la principal. */
  account: string;
  /**
   * La entrega es sin frase (Delivery.noPassphrase): la frase va "" y `delivery` no puede ir vacío. Tiene que coincidir con la de
   * verdad; si no, es un error.
   */
  noPassphrase?: boolean;
}
