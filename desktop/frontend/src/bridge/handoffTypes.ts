// Tipos de «Pasar el trabajo al servidor» (DESKTOP_BRIDGE.md, «Ampliación: servidor propio, fase 3»). Mismo nombre en
// Go y en TS. Ninguno lleva secretos: la llave de acceso la lee el backend y viaja por la entrada de ssh.
import type { Check, Line } from "./types";

export type HandoffAuth = "auto" | "none" | "token";
export type HandoffSnapshot = "" | "git" | "rsync";

/** Petición de HandoffPreview y StartHandoff (`copysse handoff SERVIDOR [ID]`). */
export interface HandoffReq {
  /** "" = el único o el de por defecto. */
  server: string;
  tool: string;
  account: string;
  /** La carpeta del proyecto (obligatoria: la app no tiene carpeta actual). */
  project: string;
  /** La conversación ("" = la más reciente del proyecto). */
  chat: string;
  /** La cuenta del servidor ("" = la principal). */
  remoteAccount: string;
  auth: HandoffAuth;
  /** "" = git si hay repositorio; si no, el árbol entero. */
  snapshot: HandoffSnapshot;
  /** Archivos ignorados que se llevan también (rutas de este equipo dentro del proyecto). Confirmación de peligro. */
  files: string[];
  /** Reemplazar el traspaso del mismo proyecto que sigue allí. Confirmación de peligro. */
  replace: boolean;
}

/** Lo que haría StartHandoff (handoff --dry-run). Con algún fallo, solo las comprobaciones. */
export interface HandoffPlan {
  ready: boolean;
  /** Ya hay un traspaso de este proyecto en el servidor (se puede reemplazar). */
  busy: boolean;
  /** Falta copysse allí o es más antiguo: StartInstallCopysse. */
  needsCopysse: boolean;
  checks: Check[];
  /** Los que suelen llevar secretos (.env…) y no se llevan si no se eligen en files (relativos al proyecto). */
  ignored: string[];
  project: string;
  root: string;
  tool: string;
  chat: string;
  title: string;
  snapshot: "git" | "rsync" | "";
  changes: number;
  files: string[];
  /** Lo que viajará: "token" (tu llave de acceso) o "none". */
  auth: "none" | "token" | "";
  remoteAccount: string;
  workDir: string;
  /** La vista previa dibujada por el backend, sin pistas de la terminal. */
  lines: Line[];
  warnings: Line[];
}

export type HandoffState = "running" | "stopped" | "missing";

/** Un traspaso en marcha (handoff status). */
export interface HandoffEntry {
  id: string;
  server: string;
  project: string;
  /** La carpeta del proyecto en este equipo. */
  root: string;
  tool: string;
  chat: string;
  title: string;
  state: HandoffState;
  /** «en marcha desde hace 2 h · 5 archivos cambiados». */
  stateLabel: string;
  /** Con stopped; -1 = no se sabe. */
  exitCode: number;
  startedAt: string;
  /** "" = no se sabe. */
  lastActivity: string;
  changes: number;
  chatSize: number;
  auth: "none" | "token" | "";
  snapshot: "git" | "rsync" | "";
  /** La orden para ver el agente (ssh -t … tmux attach), lista para copiar. */
  attach: string;
  attachArgv: string[];
  /** Ya volvió; falta limpiar el servidor. */
  returned: boolean;
  /** No se pudo preguntar al servidor. */
  error: string;
}

/** Petición de StartHandoffBack (`handoff back`). */
export interface HandoffBackReq {
  id: string;
  server: string;
  /** Cerrar el agente si sigue en marcha, cuando lleve un rato sin actividad. */
  stop: boolean;
  /** No limpiar el servidor. */
  keepRemote: boolean;
  /** Dejar la llave instalada en la cuenta del servidor. */
  keepAuth: boolean;
}

/** op:done de StartHandoff: el traspaso hecho y cómo ver el agente. */
export interface HandoffStarted {
  id: string;
  server: string;
  project: string;
  title: string;
  workDir: string;
  auth: string;
  attach: string;
  attachArgv: string[];
}

/** op:done de StartHandoffBack, también con conflictos: lo del servidor ya está aquí. */
export interface HandoffReturn {
  id: string;
  server: string;
  project: string;
  /** La carpeta del proyecto en este equipo. */
  root: string;
  snapshot: "git" | "rsync" | "";
  applied: number;
  /** Cambiaron en los dos lados: con marcas (git) o con la versión del servidor en <archivo>.servidor (rsync). */
  conflicts: string[];
  /** copysse/vuelta-ID: la historia del servidor (git). */
  branch: string;
  /** refs/copysse/antes-de-volver/ID o la carpeta de respaldo. */
  backup: string;
  chat: "replaced" | "forked" | "installed" | "returned" | "";
  /** Con forked: lo de aquí sigue entero con este id. */
  forkId: string;
  cleaned: boolean;
}
