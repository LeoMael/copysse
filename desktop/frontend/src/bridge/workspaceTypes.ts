// Tipos de los workspaces, lo suelto y el resumen del servidor (internal/desktop/dto_workspaces.go). Mismo nombre en Go y en TS.
// Lo que dice el servidor es declarado y llega saneado. Ninguno lleva secretos: las frases van como argumentos sueltos de Start*.
import type { ExtRef } from "./extTypes";
import type { ConnState } from "./serverTypes";
import type { AuthExportMode } from "./types";

/** Un workspace del servidor. */
export interface Workspace {
  name: string;
  /** personal: el de antes de la v0.5.0. */
  kind: "personal" | "workspace";
  encrypted: boolean;
  /** Se puede leer en este equipo (uno sin cifrar, siempre). */
  open: boolean;
  /** Aquí se vio con frase y ahora sale sin cifrar: no se usa hasta aclararlo. */
  downgraded: boolean;
  /** Ya se aceptó subir a él sin cifrar. */
  plainOk: boolean;
  lastUsed: boolean;
  createdAt: string;
  objects: number;
  /** Lo que ocupa, en bytes. */
  size: number;
  accounts: number;
  /** Cuántas hay dentro (solo si se pidió contar y se puede leer aquí). */
  chats?: number;
  skills?: number;
  /** Por qué no se pudo contar lo de dentro ("" = se pudo). */
  error: string;
}

export interface LooseTotal { items: number; size: number }

export interface WorkspaceList {
  server: string;
  /** El último usado en este equipo ("" = ninguno). */
  last: string;
  workspaces: Workspace[];
  /** null: no se pudo mirar. */
  loose: LooseTotal | null;
}

export type LooseKind = "chat" | "skill" | "account";

/** Algo suelto. Con frase, solo se sabe lo que el servidor ve (tipo, nombre, tamaño y fechas). */
export interface LooseItem {
  id: string;
  kind: LooseKind;
  mode: "passphrase" | "plain";
  label: string;
  size: number;
  createdAt: string;
  expiresAt?: string;
  tool?: string;
  title?: string;
  project?: string;
  by?: string;
}

export interface LoosePushReq {
  server: string;
  kind: LooseKind;
  /** Sin cifrar (nunca una cuenta): confirmación de peligro loose_plain. */
  plain: boolean;
  /** Nombre opcional, visible en el servidor; solo con una cosa. */
  label: string;
  tool: string;
  account: string;
  /** Conversaciones. */
  ids: string[];
  withMemory: boolean;
  /** Skills. */
  refs: ExtRef[];
  withSecrets: boolean;
  /** De una cuenta. */
  mode: AuthExportMode;
  ttlHours: number;
  keep: boolean;
}

export interface LoosePullReq {
  server: string;
  id: string;
  /** "" = la suya. */
  tool: string;
  account: string;
  cwd: string;
  replace: boolean;
  allowPlugin: boolean;
}

/** El resumen del servidor. Lo que no se pudo mirar es null y su motivo está en errors (workspaces, loose, sessions, status). */
export interface ServerSummary {
  server: string;
  connection: ConnState;
  workspaces: Workspace[];
  loose: LooseTotal | null;
  teams: { team: string; server: string }[];
  sessions: { handoffs: number; open: number; processes: number; missing: string } | null;
  status: { copysseState: string; user: string; dedicated: boolean; canRoot: boolean } | null;
  /** expired null: no se sabe. */
  accounts: { pending: number; expired: number | null };
  errors: Record<string, string>;
}

/** Workspaces, lo suelto y el resumen (DESKTOP_BRIDGE.md, «Ampliación: conectar y workspaces»). */
export interface WorkspaceMethods {
  /** Todo lo del servidor de un vistazo ("" = el último usado), con una conexión. */
  ServerSummary(server: string): Promise<ServerSummary>;
  /** Con items, cuenta también lo de dentro de los que se pueden leer aquí. */
  Workspaces(server: string, items: boolean): Promise<WorkspaceList>;
  /** Crea uno: con frase nueva o sin cifrar (passphrase "", op:confirm de peligro plain_space). */
  StartWorkspaceNew(server: string, name: string, encrypted: boolean, passphrase: string): Promise<string>;
  /** Lo abre en este equipo con su frase. */
  StartWorkspaceOpen(server: string, name: string, passphrase: string): Promise<string>;
  /** Crea uno cuya frase es un código de recuperación, guardado en path (un archivo nuevo): no cruza el puente. */
  StartWorkspaceNewRecovery(server: string, name: string, path: string): Promise<string>;
  /** Un código para abrirlo en otro equipo: llega solo en op:done.secretCode, vale una vez y dura 10 minutos. */
  StartWorkspacePair(server: string, name: string): Promise<string>;
  /** Lo abre con el código que dio otro equipo. */
  StartWorkspaceOpenCode(server: string, name: string, code: string): Promise<string>;
  /** Lo borra del servidor con todo lo de dentro: op:confirm de peligro space_rm. */
  StartWorkspaceRemove(server: string, name: string): Promise<string>;
  /** Lo que hay suelto, lo más nuevo primero. */
  LooseList(server: string): Promise<LooseItem[]>;
  /** Sube sueltas conversaciones, skills o una cuenta: con su frase o libres (op:confirm de peligro loose_plain). */
  StartLoosePush(req: LoosePushReq, passphrase: string): Promise<string>;
  StartLoosePull(req: LoosePullReq, passphrase: string): Promise<string>;
  /** op:confirm de peligro loose_rm. */
  StartLooseRemove(server: string, ids: string[]): Promise<string>;
}
