export type ScreenId = "home" | "importFile" | "sendAccount" | "receiveAccount" | "sendChats" | "receiveChats" | "accounts" | "doctor" | "setup"
  | "server" | "serverContent" | "hubChats" | "team" | "handoff";

/** A dónde ir, con lo que ya se sabe (p. ej., la cuenta elegida en Mis cuentas). */
export interface NavTarget {
  screen: ScreenId;
  /** Herramienta y cuenta con las que empieza la pantalla (p. ej., «Llevar a otro equipo» en una tarjeta). */
  tool?: string;
  account?: string;
  /** Archivo ya elegido (p. ej., soltado en Inicio): la pantalla empieza con él. */
  path?: string;
  /** De dónde viene lo que se trae o a dónde se lleva (p. ej., «Traer mi cuenta → Desde mi servidor»). */
  via?: "server";
  /** El grupo ya elegido (p. ej., «Ver conversaciones» en Grupo abre Conversaciones en tu servidor en ese grupo). */
  team?: string;
  /** Un trabajo en el servidor (Inicio → En el servidor → «Traer de vuelta» abre Pasar el trabajo para traerlo). */
  handoff?: string;
}

export type Navigate = (to: NavTarget) => void;

/**
 * Lo que recibe cada pantalla al abrirse. No hay una herramienta global: cada pantalla elige una cuenta
 * (y con ella su herramienta). `tool`/`account` solo son el valor inicial; sin ellos, la principal de la
 * primera herramienta detectada.
 */
export interface WizardProps {
  tool?: string;
  account?: string;
  /** Archivo ya elegido y reconocido. */
  path?: string;
  /** Empezar por el servidor propio (Llevar o Traer mi cuenta). */
  via?: "server";
  /** Empezar en ese grupo (Conversaciones en tu servidor). */
  team?: string;
  /** Traer de vuelta ese trabajo del servidor (Pasar el trabajo). */
  handoff?: string;
  onNavigate: Navigate;
}
