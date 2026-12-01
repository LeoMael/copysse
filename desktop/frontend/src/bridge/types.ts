// Tipos del contrato normativo docs/DESKTOP_BRIDGE.md (mismo nombre en Go y en TS); no cambiar sin aprobación del arquitecto.

export type LineKind = "info" | "ok" | "warn" | "danger" | "error";
/** Texto ya saneado: se pinta como texto, nunca como HTML. */
export interface Line {
  kind: LineKind;
  text: string;
}
export type AuthExportMode = "token" | "creds";

export interface Caps {
  sessions: boolean;
  export: boolean;
  import: boolean;
  auth: boolean;
  accounts: boolean;
  credentials: boolean;
  login: boolean; // sabe iniciar sesión sola (StartAccountLogin); sin ella, Gestión → Cuentas no ofrece «Iniciar sesión»
  liveCheck: boolean; // sabe comprobar la sesión contra el servidor (StartLiveCheck)
  hub: boolean; // sus conversaciones pueden ir al servidor propio; sin ella, Servidor → Conversaciones no la ofrece
  handoff: boolean; // se puede pasar su trabajo al servidor (no experimental y sabe reanudar); sin ella, «Pasar el trabajo» no la ofrece
}
export interface Tool {
  id: string;
  /** Nombre para mostrar (si el adaptador no lo da, el id). */
  name: string;
  version: string;
  detected: boolean;
  experimental: boolean;
  caps: Caps;
  authModes: AuthExportMode[]; // modos de llevar el inicio de sesión que admite (el recomendado primero); vacío si ninguno
}

export interface Account {
  tool: string;
  name: string;
  command: string;
  email: string;
  emailSource: "status" | "stored" | "remembered" | ""; // origen del correo; "stored"/"remembered" = vía llave de acceso
  home: string;
  auth: string; // etiqueta para mostrar (solo en "Detalles"); el estado es `loggedIn` (o `sessionClosed`)
  loggedIn: boolean; // la herramienta confirma que hay sesión iniciada (de domain.AuthStatus)
  formatOnly: boolean; // sesión de una llave: solo se comprobó su forma, no contra el servidor (StartLiveCheck sí)
  sessionClosed: boolean; // la sesión copiada («Copiar mi sesión») se cerró aquí: authMode creds && !loggedIn
  sessions: number;
  main: boolean;
  active: boolean;
}

export interface Session {
  id: string;
  title: string;
  cwd: string;
  size: number;
  /** RFC3339 */
  modTime: string;
  running: boolean;
}
export interface SessionList {
  items: Session[];
  warnings: Line[];
}

export interface ExportReq {
  tool: string;
  account: string;
  ids: string[];
  project: string;
  withMemory: boolean;
  withCheckpoints: boolean;
  out: string;
  /** «Es para otra persona»: se tapa lo que copysse reconoce de tus instrucciones, la memoria y los datos de tu cuenta. */
  share: boolean;
}
export interface ImportReq {
  path: string;
  tool: string;
  account: string;
  destCwd: string;
  withMemory: boolean;
  withCheckpoints: boolean;
  force: boolean;
  noRewrite: boolean;
  dryRun: boolean;
}
export interface AddAccountReq {
  tool: string;
  name: string;
  command: string;
  copy: string[];
}

export interface ProvisionItems {
  all: string[];
  defaults: string[];
}

export interface BundleSession {
  id: string;
  title: string;
  size: number;
}
/** Resumen de un paquete .copysse (InspectBundle): no instala nada. */
export interface BundleSummary {
  tool: string;
  /** "" si el paquete no lo lleva (para otra persona o de un grupo). */
  sourceHost: string;
  sourceOS: string;
  createdAt: string;
  sessions: BundleSession[];
  hasMemory: boolean;
  hasCheckpoints: boolean;
  lines: Line[];
}

// Ampliación para el rediseño de UX (docs/UX_DESKTOP.md).
export type CheckLevel = "ok" | "info" | "warn" | "error";
export interface Check {
  id: string;
  tool: string;
  account: string;
  level: CheckLevel;
  title: string;
  detail: string;
  /** "" si no hay arreglo seguro. */
  fixId: string;
  /** Texto del botón del arreglo (p. ej., "Corregir permisos"); "" si no hay arreglo. */
  fixLabel: string;
}
export interface TokenSetup {
  command: string;
  intro: Line[];
  hasToken: boolean;
}

// Importar cualquier archivo y elegir entre reemplazar o agregar (DESKTOP_BRIDGE.md, ampliación).
/** Qué contiene un archivo, mirado por su contenido (DetectFile). No extrae ni descifra nada. */
export type FileKindId = "conversations" | "extensions" | "account" | "unknown";
export interface FileKind {
  kind: FileKindId;
  detail: Line[];
}
export interface ChoiceOption {
  id: string;
  label: string;
  detail: string;
  recommended: boolean;
}

/** Rechazo de cualquier método: mensaje en español y saneado. */
export interface BridgeError { message: string }

export * from "./opTypes";
