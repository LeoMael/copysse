/**
 * Las seis pantallas del menú y Ajustes (aparte, abajo del todo). Lo demás son pestañas (tab) o acciones (handoff, flow)
 * dentro de ellas.
 */
export type ScreenId = "home" | "manage" | "send" | "receive" | "server" | "device" | "settings";

export type ManageTab = "chats" | "skills" | "accounts";
export type ReceiveTab = "server" | "file";
export type ServerTab = "summary" | "spaces" | "sessions" | "chats" | "skills" | "accounts" | "status" | "groups";
export type TabId = ManageTab | ReceiveTab | ServerTab;

/** Qué se lleva o se trae. */
export type What = "chats" | "skills" | "account";
/** A dónde se lleva: tu servidor, un archivo u otro equipo por SSH. */
export type Via = "server" | "file" | "ssh";

/** Los asistentes de Servidor, que ocupan la pantalla entera mientras duran. */
export type ServerFlow = "connect" | "setup" | "createTeam" | "joinTeam";

/** `handoff` para pasar un trabajo nuevo (cualquier otro valor es el id de uno que se trae de vuelta). */
export const NEW_HANDOFF = "new";

/** A dónde ir, con lo que ya se sabe (p. ej., la cuenta elegida en Gestión → Cuentas). */
export interface NavTarget {
  screen: ScreenId;
  /** Pestaña con la que se abre (Gestión, Traer y Servidor). Sin ella, la primera. */
  tab?: TabId;
  /** Herramienta y cuenta con las que empieza la pantalla (p. ej., «Llevar a otro equipo» en una cuenta). */
  tool?: string;
  account?: string;
  /** Archivo ya elegido (p. ej., soltado en Inicio): Traer empieza con él. */
  path?: string;
  /** Qué se lleva o se trae (Llevar y Traer). Sin él, conversaciones. */
  what?: What;
  /** A dónde se lleva (Llevar). Sin él, tu servidor si lo hay y, si no, un archivo. */
  via?: Via;
  /** El grupo o el workspace ya elegido (p. ej., «Ver conversaciones» de un grupo). */
  team?: string;
  space?: string;
  /** Servidor → pasar un trabajo (NEW_HANDOFF) o traer de vuelta ese. */
  handoff?: string;
  /** Servidor → un asistente: conectar o preparar un servidor, crear un grupo o unirse a uno. */
  flow?: ServerFlow;
  /** Conversaciones ya marcadas (ids de `tool`/`account`). */
  chats?: string[];
  /** Skills ya marcadas (sus referencias). */
  exts?: string[];
  /** Traer → De mi servidor: de cuál (sin él, el último usado) y la entrega de cuenta ya elegida. */
  fromServer?: string;
  delivery?: string;
}

export type Navigate = (to: NavTarget) => void;

/**
 * Lo que recibe cada pantalla al abrirse: el destino (menos la propia pantalla) y cómo ir a otra. No hay una
 * herramienta global: cada pantalla elige una cuenta (y con ella su herramienta). `tool`/`account` solo son el valor
 * inicial; sin ellos, la principal de la primera herramienta detectada.
 */
export interface ScreenProps extends Omit<NavTarget, "screen"> {
  onNavigate: Navigate;
}
