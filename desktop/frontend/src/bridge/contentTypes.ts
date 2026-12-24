// Tipos de lo que hay en tu servidor (DESKTOP_BRIDGE.md, «Ampliación: lo que hay en tu servidor»). Mismo nombre en Go y en TS.
import type { HandoffEntry } from "./handoffTypes";
import type { RemoteExt } from "./extTypes";
import type { Delivery, SyncStatus } from "./serverTypes";

/** «Trabajando allí»: los traspasos de este equipo con el servidor. Con error, no se pudieron leer. */
export interface ServerWork {
  handoffs: HandoffEntry[];
  /** "" = se pudo leer. */
  error: string;
}

/** Una conversación guardada en el servidor, con su estado respecto a este equipo. */
export interface StoredChat {
  tool: string;
  id: string;
  title: string;
  project: string;
  /** nombre@equipo que la creó (declarado). */
  author: string;
  /** nombre@equipo que subió la última versión (declarado). */
  by: string;
  /** De qué conversación es rama ("" = de ninguna). */
  parent: string;
  /** La última versión (crece, pero no empieza en 1: cuántas hay lo dice versions). */
  rev: number;
  /** Cuántas versiones se guardan. */
  versions: number;
  /** Lo que ocupa la última, cifrada. */
  size: number;
  /** Lo que ocupan todas, cifradas. */
  storedSize: number;
  pushedAt: string;
  status: SyncStatus;
  statusLabel: string;
  /** Por qué no se puede traer ("" = se puede). */
  note: string;
  /** La cuenta de este equipo donde está ("" = no está aquí). */
  localAccount: string;
  /** Su herramienta sabe enseñar los mensajes (ServerChatShow). */
  canRead: boolean;
  /** Se puede borrar del servidor desde este equipo; si no, keepNote dice por qué. */
  canRemove: boolean;
  keepNote: string;
}

/** Lo guardado en un workspace tuyo o en un grupo. Con error, no se pudo leer. */
export interface StoredSpace {
  server: string;
  /** "" = un workspace tuyo. */
  team: string;
  /** El workspace ("" en un grupo). */
  space: string;
  /** Sin cifrar: quien administre el servidor lo puede leer. */
  plain: boolean;
  /** Va con frase y aquí no está abierto (StartWorkspaceOpen). */
  locked: boolean;
  /** Lo que ocupan todas las versiones, cifradas. */
  size: number;
  chats: StoredChat[];
  /** "" = se pudo leer. */
  error: string;
}

/** Las cuentas subidas (entregas) a tus workspaces. */
export interface ServerAccounts {
  deliveries: Delivery[];
  /** "" = se pudo leer. */
  error: string;
}

/** Las skills subidas a tus workspaces. */
export interface ServerSkills {
  size: number;
  exts: RemoteExt[];
  /** "" = se pudo leer. */
  error: string;
}

/** Lo que hay en el servidor (server show), con el error de cada bloque en su sitio. */
export interface ServerContent {
  /** El servidor personal ("" si solo hay grupos). */
  server: string;
  target: string;
  working: ServerWork;
  spaces: StoredSpace[];
  /** De tus workspaces (vacíos si solo hay grupos). */
  accounts: ServerAccounts;
  skills: ServerSkills;
}

export interface ChatVersion {
  n: number;
  pushedAt: string;
  by: string;
  size: number;
  toolVersion: string;
  withMemory: boolean;
}

/** Las versiones guardadas de una conversación, la última primero. */
export interface ChatVersions {
  chat: StoredChat;
  versions: ChatVersion[];
}

/** Una conversación guardada en un espacio. */
export interface StoredChatRef {
  server: string;
  /** "" = un workspace tuyo. */
  team: string;
  /** El workspace ("" en un grupo; en una petición, el último usado). */
  space: string;
  tool: string;
  id: string;
}

export interface ChatRemoveReq {
  server: string;
  /** "" = un workspace tuyo. */
  team: string;
  /** El workspace ("" en un grupo; en una petición, el último usado). */
  space: string;
  /** Cada una, «id» o «herramienta:id». */
  ids: string[];
}

/** Lo que acompaña a las confirmaciones de peligro server_chat_rm y server_ext_rm. */
export interface ChatRemoveInfo {
  titles: string[];
  /** Las que no están en este equipo: la del servidor puede ser la única copia (las que no se pudieron comparar, en la vista previa). */
  onlyCopy: string[];
  /** Las que tienen allí partes que aquí no están. */
  newer: string[];
  /** Bytes que se liberan en el servidor. */
  freed: number;
}
