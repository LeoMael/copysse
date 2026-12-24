// Tipos de Servidor → Sesiones, Estado y ver un chat guardado, y del nombre de este equipo. Mismo nombre en Go
// (internal/desktop/dto_sessions.go) y en TS. Lo que dice el servidor es declarado y llega saneado.
import type { ChatPage } from "./chatTypes";
import type { ChatVersion, StoredChat } from "./contentTypes";
import type { Check } from "./types";

export type CopysseState = "missing" | "current" | "newer" | "outdated" | "unknown";

/** El copysse del servidor respecto al de aquí. */
export interface CopysseThere {
  /** "" = no está. */
  path: string;
  version: string;
  here: string;
  state: CopysseState;
  /** Conviene instalarlo o actualizarlo (missing, outdated o unknown): StartCopysseUpdate. */
  needsUpdate: boolean;
  /** Por qué ("" si está al día o es más nuevo). */
  warning: string;
}

/** Un traspaso que hay en el servidor, lo pasara el equipo que lo pasara. */
export interface RemoteHandoff {
  id: string;
  tool: string;
  chat: string;
  account: string;
  /** El nombre de la carpeta de trabajo de allí. */
  work: string;
  /** El proyecto y el título, si lo pasó este equipo ("" si no). */
  project: string;
  title: string;
  state: "running" | "stopped" | "missing";
  changes: number;
  startedAt: string;
  lastActivity: string;
  /** Lo pasó este equipo: solo entonces se trae de vuelta desde aquí (StartHandoffBack). */
  here: boolean;
  /** De qué equipo dice venir ("" = no consta). */
  from: string;
  /** La orden para entrar ("" = no está en tmux). */
  attach: string;
  attachArgv: string[];
  /** No se pudo mirar ("" = se pudo). */
  error: string;
  /** Solo los de este equipo: ya se trajo, pero el servidor se quedó como estaba. */
  kept: boolean;
  /** Solo los de este equipo: ya se trajo y falta limpiar el servidor. */
  returned: boolean;
  /** Su estado no se puede leer en el servidor: nada suyo se borra ni se para. */
  unreadable: boolean;
}

/** Un proceso del agente en el servidor. ref lo nombra tal como se vio (para pararlo); "" = no se puede parar desde aquí. */
export interface RemoteProc { tool: string; pid: number; cwd: string; started: string; ref: string }

/** Una conversación que está en el servidor. */
export interface RemoteChat {
  tool: string;
  account: string;
  id: string;
  title: string;
  project: string;
  cwd: string;
  lastUsed: string;
  created: string;
  size: number;
  messages: number;
  state: "open" | "handed_off" | "idle";
  /** null si no está abierta. */
  open: RemoteProc | null;
  /** El traspaso del que es ("" = de ninguno). */
  handoff: string;
  /** Lo que se pasa a StartServerSessionStop y StartServerSessionRemove («herramienta:cuenta:id»: puede estar en dos cuentas). */
  ref: string;
}

/** Lo que hay abierto en el servidor. Lo que no se pudo mirar lleva su error y lo demás llega igual. */
export interface ServerSessions {
  server: string;
  target: string;
  copysse: CopysseThere;
  /** no_copysse u old_copysse: conviene instalarlo o actualizarlo para verlo todo ("" = no hace falta). */
  missing: "" | "no_copysse" | "old_copysse";
  handoffs: RemoteHandoff[];
  sessions: RemoteChat[];
  processes: RemoteProc[];
  /** Había más de lo que se admite. */
  truncated: boolean;
  handoffsError: string;
  sessionsError: string;
}

/** Una orden para copiar en una terminal. */
export interface AttachCommand { command: string; argv: string[] }

/** El estado del servidor, con una conexión y sin cambiar nada. */
export interface ServerStatus {
  server: string;
  target: string;
  user: string;
  /** La cuenta es la dedicada que preparó copysse (false también si no se sabe). */
  dedicated: boolean;
  /** Es root o puede hacerse root. */
  canRoot: boolean;
  copysse: CopysseThere;
  /** Su versión ("" = no está). */
  claude: string;
  codex: string;
  tmux: string;
  git: string;
  /** Bytes libres (-1 si no se sabe). */
  free: number;
  /** Ninguna comprobación falla. */
  ok: boolean;
  checks: Check[];
}

/** Qué se lee de una conversación guardada en el servidor. */
export interface ServerChatReq {
  server: string;
  /** "" = un workspace tuyo. */
  team: string;
  /** El workspace ("" en un grupo). */
  space: string;
  tool: string;
  id: string;
  /** La versión (0 = la última). */
  rev: number;
  /** El primer mensaje (negativo: los últimos -from). */
  from: number;
  /** 0 = 200. */
  limit: number;
}

/** Una página de una conversación guardada en el servidor (se baja y se descifra en una carpeta temporal que se borra). */
export interface ServerChatTranscript { chat: StoredChat; version: ChatVersion; page: ChatPage }

/** Lo que se va a parar en el servidor (acompaña a server_stop y handoff_stop). */
export interface ServerStopInfo {
  /** El traspaso ("" = es un proceso suelto) y de qué equipo dice venir. */
  handoff: string;
  from: string;
  here: boolean;
  tool: string;
  /** La conversación que tiene abierta, si se sabe. */
  title: string;
  pid: number;
  started: string;
  cwd: string;
}

/**
 * La entrega de cuenta que se confirma (acompaña a no_delivery_passphrase, keep_no_passphrase y unverified_delivery). `from` y
 * `createdAt` son lo que dice el registro: sin frase no se pueden comprobar.
 */
export interface DeliveryInfo { id: string; from: string; createdAt: string; server: string; tool: string; account: string; mode: "token" | "creds"; expiresAt: string; keep: boolean }

/** El nombre fijo de este equipo y los que tuvo antes. */
export interface DeviceInfo { name: string; aliases: string[]; createdAt: string }
