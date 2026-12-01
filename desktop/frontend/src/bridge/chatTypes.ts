// Tipos de Gestión → Conversaciones (conversaciones de este equipo). Mismo nombre en Go (internal/desktop/dto_chats.go) y en TS.
// El texto del chat ya llega como texto plano saneado: se pinta como texto, nunca como HTML.
import type { SyncStatus } from "./serverTypes";
import type { Line } from "./types";

/** open: abierta ahora (no se puede borrar) · handed_off: con un traspaso · idle: nada de lo anterior. */
export type ChatState = "open" | "handed_off" | "idle";
/** "" = used. De mayor a menor. */
export type ChatSort = "" | "used" | "size" | "created";
/** Campos de LocalChat que no son exactos. */
export type ChatApprox = "messages" | "last_used" | "created" | "size";

/** Nombra una conversación de este equipo sin ambigüedad. */
export interface ChatRef { tool: string; account: string; id: string }

/** Qué conversaciones se listan (o se limpian). */
export interface ChatListReq {
  /** "" = todas las herramientas. */
  tool: string;
  /** "" = todas las cuentas. */
  account: string;
  /** "" = todos los proyectos. */
  project: string;
  /** Solo las abiertas ahora. */
  open: boolean;
  sort: ChatSort;
  /** Sin usar desde hace al menos tantos días (0 = todas). */
  olderThanDays: number;
}

/** pid 0 = no se sabe con certeza; started "" = no se sabe. */
export interface OpenChat { pid: number; cwd: string; started: string }

/** server "" = llegó a este equipo. */
export interface ChatHandoff { id: string; server: string }

/** La copia del servidor según este equipo, sin conectarse: status es up_to_date o local_newer. */
export interface ChatHub {
  server: string;
  /** "" = tu espacio personal. */
  team: string;
  status: SyncStatus;
  statusLabel: string;
}

/** Una conversación de este equipo con su estado. */
export interface LocalChat extends ChatRef {
  title: string;
  /** Nombre de la carpeta del proyecto (la ruta entera, en cwd). */
  project: string;
  cwd: string;
  lastUsed: string;
  /** "" = no se sabe. */
  created: string;
  /** Todo lo que ocupa (registro y restos). */
  size: number;
  messages: number;
  state: ChatState;
  archived: boolean;
  approx: ChatApprox[];
  open: OpenChat | null;
  handoff: ChatHandoff | null;
  /** null = según este equipo, no se subió. */
  hub: ChatHub | null;
  /** Su herramienta sabe enseñar el chat (ChatShow). */
  canRead: boolean;
  /** Su herramienta sabe borrarla (aparte de que esté abierta o traspasada). */
  canRemove: boolean;
  /** La orden para continuarla en una terminal, para copiar ("" = está abierta o no se puede). */
  resume: string;
}

/** Un agente abierto cuya conversación no se sabe. */
export interface AgentProcess { tool: string; pid: number; cwd: string; started: string }

export interface ChatList {
  chats: LocalChat[];
  processes: AgentProcess[];
  size: number;
  warnings: Line[];
}

export interface ChatFile { path: string; size: number; dir: boolean }

/** Los datos exactos de una conversación (lee su registro entero). */
export interface ChatInfo {
  chat: LocalChat;
  versions: string[];
  models: string[];
  branch: string;
  log: string;
  logSize: number;
  badLines: number;
  /** Lo que le pertenece (vacío si la herramienta no lo dice). */
  files: ChatFile[];
  /** Lo que no se toca al borrarla (está tras un enlace). */
  skipped: string[];
  warnings: Line[];
}

export type MessageRole = "user" | "assistant" | "system" | "tool";
/** tool_use y tool_result van plegados. */
export type MessageKind = "text" | "thinking" | "tool_use" | "tool_result" | "system";

export interface ChatMessage {
  /** Posición en la conversación, desde 1. */
  n: number;
  role: MessageRole;
  /** "" = no se sabe. */
  at: string;
  kind: MessageKind;
  /** Texto plano saneado, con saltos de línea. */
  text: string;
  toolName: string;
  /** El texto es solo el principio. */
  truncated: boolean;
  /** De un subagente. */
  sidechain: boolean;
}

/** Una página de mensajes. */
export interface ChatPage {
  messages: ChatMessage[];
  /** -1: no se leyó hasta el final. */
  total: number;
  more: boolean;
  /** Con more, dónde empieza la página siguiente (0 si no hay más). */
  next: number;
  badLines: number;
}

/** Una página del chat de una conversación de este equipo. */
export interface ChatTranscript {
  chat: LocalChat;
  page: ChatPage;
  warnings: Line[];
}

/** Una conversación en la papelera (30 días). */
export interface TrashedChat {
  /** El id de la papelera (el que restaura StartTrashRestore). */
  id: string;
  tool: string;
  account: string;
  chat: string;
  title: string;
  project: string;
  cwd: string;
  lastUsed: string;
  trashedAt: string;
  /** "" = no caduca (no se sabe desde cuándo está). */
  expiresAt: string;
  size: number;
  /** Qué le falta o con qué choca ("" = está entera): se recupera con StartTrashRecover y no caduca sola. */
  problem: string;
}

export interface ChatTrash {
  entries: TrashedChat[];
  size: number;
  /** Las que ya caducaron (mirar la papelera no las borra). */
  expired: number;
  /** Las que no se pueden leer: solo se borran al vaciar. */
  broken: number;
  warnings: Line[];
}

/** Lo que acompaña a la confirmación de peligro trash_empty (conversaciones o skills). */
export interface TrashEmptyInfo { titles: string[]; size: number }
