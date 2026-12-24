// Tipos de Gestión → Skills (skills, commands, agents, reglas, MCP y plugins) y de las subidas a tu espacio personal. Mismo
// nombre en Go (internal/desktop/dto_ext.go) y en TS. Ningún tipo lleva valores secretos; el contenido es texto plano saneado.
import type { SyncStatus } from "./serverTypes";
import type { Line } from "./types";

export type ExtKind = "skill" | "command" | "agent" | "rule" | "mcp" | "plugin" | "marketplace" | "hook";
/** Solo se borra lo de origen user. */
export type ExtOrigin = "user" | "project" | "plugin" | "synced" | "builtin" | "managed";
/** machine: la comparten todas las cuentas de la herramienta en este equipo. */
export type ExtScope = "account" | "machine" | "project";
/** Estado de una extensión en una columna de la matriz (info: solo se muestra). */
export type ExtCellState = "same" | "differs" | "missing" | "info";

/** Nombra una extensión de este equipo. ExtItem lo cumple: se puede pasar la fila tal cual. */
export interface ExtRef {
  tool: string;
  /** "" = es del equipo (scope machine). */
  account: string;
  scope: ExtScope;
  kind: ExtKind;
  name: string;
  origin: ExtOrigin;
  /** La carpeta del proyecto si es de un proyecto ("" si no). */
  project: string;
}

/** Una extensión de este equipo. */
export interface ExtItem extends ExtRef {
  /** «tipo:nombre» normalizado. */
  key: string;
  version: string;
  description: string;
  path: string;
  size: number;
  /** Dos con el mismo hash son iguales ("" = no aplica). */
  hash: string;
  runsCode: boolean;
  /** Es también un plugin o lleva uno dentro: puede ejecutar código al abrir una sesión, sin usarla. No se instala sin allowPlugin. */
  plugin: boolean;
  /** Lleva o puede llevar secretos. */
  hasSecrets: boolean;
  /** Se puede copiar a otra cuenta y subir (StartExtCopy, StartExtPush). */
  copyable: boolean;
  /** Se puede borrar (StartExtRemove): solo lo tuyo. */
  removable: boolean;
  favorite: boolean;
  warnings: Line[];
}

/** Una cuenta que se miró. */
export interface ExtAccount { tool: string; account: string }

/** Las extensiones de todas las herramientas y cuentas; las del equipo, una sola vez (account ""). */
export interface ExtInventory { items: ExtItem[]; accounts: ExtAccount[]; warnings: Line[] }

/** Una cuenta o, con scope machine, lo que comparten todas las de la herramienta. */
export interface ExtColumn { tool: string; account: string; scope: ExtScope }
/** item es null si state es missing. */
export interface ExtCell { state: ExtCellState; item: ExtItem | null }
export interface ExtMatrixRow {
  key: string;
  kind: ExtKind;
  name: string;
  origin: ExtOrigin;
  scope: ExtScope; project: string;
  /** En el orden de ExtMatrix.columns. */
  cells: ExtCell[];
}
export interface ExtMatrix { columns: ExtColumn[]; rows: ExtMatrixRow[]; warnings: Line[] }

export interface ExtFile { path: string; size: number; executable: boolean; binary: boolean }
/** El contenido de un archivo: texto plano saneado y con los posibles secretos tapados (redacted). */
export interface ExtContent { path: string; text: string; binary: boolean; truncated: boolean; redacted: boolean }

/** Los datos, los archivos y el contenido de una extensión. */
export interface ExtDetail {
  item: ExtItem;
  files: ExtFile[];
  /** null = solo se muestra (no hay archivos que leer). */
  content: ExtContent | null;
  /** Qué ejecuta. */
  code: string[];
  /** En ExtRemoteShow, lo que dice el servidor de ella (null en ExtShow). */
  remote: RemoteExt | null;
  warnings: Line[];
}

export interface ExtCopyReq {
  /** De una sola cuenta (las del equipo, de cualquiera de su herramienta). */
  refs: ExtRef[];
  toTool: string;
  /** "" = la principal. */
  toAccount: string;
  /** Reemplaza (con respaldo) lo que ya hay con ese nombre y otro contenido. */
  replace: boolean;
  /** Copia también los valores secretos (confirmación de peligro with_secrets). */
  withSecrets: boolean;
  /** Instala también las que son plugins (confirmación de peligro ext_plugin). */
  allowPlugin: boolean;
}

export interface ExtExportReq {
  refs: ExtRef[];
  /** Con él hace falta una frase de paso: los valores van cifrados con ella. */
  withSecrets: boolean;
  /** "" = DefaultExtExportPath. */
  out: string;
}

export type { ExtTrash, TrashedExt } from "./extTrashTypes";

/** Una favorita: por tipo y nombre, en cualquier cuenta y herramienta. */
export interface ExtFavorite { kind: ExtKind; name: string; key: string }

/** Una extensión de un workspace, con su estado respecto a este equipo. */
export interface RemoteExt {
  /** El workspace donde está. */
  space: string;
  tool: string;
  kind: ExtKind;
  name: string;
  /** «herramienta:tipo:nombre». */
  key: string;
  /** «herramienta:tipo:nombre@versión»: la que se ve. Es lo que se pasa a StartExtPull, ExtRemoteShow y StartExtRemoteRemove. */
  ref: string;
  description: string;
  status: SyncStatus;
  statusLabel: string;
  /** Por qué no se pudo comparar ("" = se pudo). */
  note: string;
  /** La cuenta de este equipo donde está ("" = no está aquí o es del equipo: lo dice scope). */
  account: string;
  scope: ExtScope | "";
  /** Del contenido de la última versión. */
  bytes: number;
  files: number;
  runsCode: boolean;
  plugin: boolean;
  withSecrets: boolean;
  /** La última versión, cuántas se guardan y lo que ocupan, cifradas. */
  rev: number;
  versions: number;
  size: number;
  storedSize: number;
  author: string; by: string; pushedAt: string;
  favorite: boolean;
}
export interface RemoteExtList { server: string; size: number; exts: RemoteExt[] }

export interface ExtPushReq {
  server: string;
  /** El workspace ("" = el último usado). */
  space: string;
  refs: ExtRef[];
  /** Las favoritas que tenga la cuenta fromTool/fromAccount (entonces refs va vacío). */
  fav: boolean;
  fromTool: string;
  fromAccount: string;
  /** Sube también las que se separaron: la del servidor queda como versión anterior. */
  replace: boolean;
  /** Sube también las que llevan posibles secretos (confirmación de peligro with_secrets). */
  withSecrets: boolean;
}

export interface ExtPullReq {
  server: string;
  /** El workspace ("" = el último usado). */
  space: string;
  /** RemoteExt.ref. Vacío con fav o all. */
  refs: string[];
  fav: boolean;
  all: boolean;
  /** "" = la herramienta de cada una. */
  toTool: string;
  /** "" = la principal. */
  toAccount: string;
  /** Reemplaza, con respaldo, lo que aquí es distinto. */
  replace: boolean;
  /** Instala también las que son plugins (confirmación de peligro ext_plugin). */
  allowPlugin: boolean;
}

/** space "" = el último usado; refs: RemoteExt.ref (con la versión que se vio). */
export interface ExtRemoteRemoveReq { server: string; space: string; refs: string[] }

/** Lo que ejecuta una extensión (acompaña a las confirmaciones runs_code y ext_plugin). */
export interface ExtCode { key: string; detail: string }
