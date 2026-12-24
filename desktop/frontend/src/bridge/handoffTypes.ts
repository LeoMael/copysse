// Tipos de «Pasar el trabajo al servidor» (DESKTOP_BRIDGE.md, «Ampliación: servidor propio, fase 3»). Mismo nombre en
// Go y en TS. Ninguno lleva secretos: la llave de acceso la lee el backend y viaja por la entrada de ssh.
import type { Check, Line } from "./types";

export type HandoffAuth = "auto" | "none" | "login" | "token";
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
  /** Con git, llevar también la historia de la rama; sin ella viaja solo el estado de ahora. */
  history: boolean;
  /** Archivos ignorados que se llevan también (rutas de este equipo dentro del proyecto). Confirmación de peligro. */
  files: string[];
  /** Reemplazar el traspaso del mismo proyecto que sigue allí. Confirmación de peligro. */
  replace: boolean;
}

/** Petición de StartServerRun (`copysse server run`): usar en el servidor una conversación guardada en él. */
export interface ServerRunReq {
  server: string;
  /** El workspace ("" con algo suelto). */
  space: string;
  /** herramienta:id (con @N, otra versión) o el l-… de algo suelto. */
  chat: string;
  /** La cuenta de aquí a la que volverá ("" = la principal). */
  account: string;
  /** La carpeta del proyecto que se lleva ("" con noProject). */
  project: string;
  noProject: boolean;
  remoteAccount: string;
  auth: HandoffAuth;
  /** Reemplazar el trabajo que siga allí. Confirmación de peligro. */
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
  /**
   * Lo que no viaja: los ignorados o sin seguimiento que suelen llevar secretos (.env…), sin los elegidos en files
   * (relativos al proyecto; como mucho 20). Llega también con algún fallo.
   */
  ignored: string[];
  project: string;
  root: string;
  tool: string;
  chat: string;
  title: string;
  snapshot: "git" | "rsync" | "";
  /** La foto git lleva la historia de la rama. */
  history: boolean;
  /**
   * El usuario del servidor no es dedicado o no se sabe: el agente podrá leer todo lo suyo (aviso en warnings y
   * confirmación normal handoff_shared_user).
   */
  sharedUser: boolean;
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
  /** Ya se trajo, pero el servidor se quedó como estaba (carpeta y conversación en claro): volver otra vez trae lo nuevo y lo limpia. */
  kept: boolean;
  /** No se pudo preguntar al servidor. */
  error: string;
}

/** Petición de StartHandoffBack (`handoff back`). */
export interface HandoffBackReq {
  id: string;
  server: string;
  /** Cerrar el agente si sigue en marcha, cuando lleve un rato sin actividad. */
  stop: boolean;
  /** No limpiar el servidor: el trabajo sigue en Servidor → Sesiones y otra vuelta lo trae y lo limpia. */
  keepRemote: boolean;
  /** Dejar la llave instalada en la cuenta del servidor. Confirmación de peligro keep_auth. */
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
  /** refs/copysse/antes-de-volver/ID/N o la carpeta de respaldo. */
  backup: string;
  /** Con git, refs/copysse/escrito/ID/N: lo que escribió esta vuelta (se revisa con git diff --stat backup written). */
  written: string;
  chat: "replaced" | "forked" | "installed" | "returned" | "";
  /** Con forked: lo de aquí sigue entero con este id. */
  forkId: string;
  cleaned: boolean;
  /** Archivos del servidor que no se escribieron aquí (ignorados aquí, .gitignore, con secretos, enlaces o submódulos): con git, en branch, salvo los que suelen llevar secretos, que solo están en sensitiveRef; con el árbol entero, en heldDir. */
  held: string[];
  /** Con el árbol entero, la carpeta (fuera del proyecto) con lo que no se escribió ("" si no hay). */
  heldDir: string;
  /** Con git, refs/copysse/sensibles/ID: la foto de vuelta con lo que suele llevar secretos, que la rama no lleva ("" si no hay). */
  sensitiveRef: string;
  /** El servidor se quedó como estaba: el trabajo sigue en Servidor → Sesiones. */
  kept: boolean;
  /** La llave quedó instalada en la cuenta del servidor. */
  keepAuth: boolean;
  /** Qué pasó con la memoria nueva del proyecto ("" si no trajo memoria). */
  memory: "unchanged" | "installed" | "skipped" | "";
  /** El workspace del que salió y la versión que se guardó en él ("" y 0 si no se guardó). */
  savedSpace: string;
  savedRev: number;
  /** Avisos de la vuelta (p. ej. otras conversaciones de la carpeta de trabajo que se borraron con ella). */
  warnings: Line[];
}

/** Lo que la memoria del proyecto que vuelve añadiría aquí (confirmación de peligro memory; «No» trae lo demás sin ella). */
export interface HandoffMemory {
  /** La carpeta de la memoria del proyecto en este equipo. */
  dir: string;
  /** Líneas nuevas (se cuentan, no se enseñan). */
  lines: number;
  /** Archivos nuevos, relativos a dir. */
  files: string[];
}
