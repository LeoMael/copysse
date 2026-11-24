export type ScreenId = "home" | "importFile" | "sendAccount" | "receiveAccount" | "sendChats" | "receiveChats" | "accounts" | "doctor" | "setup";

/** A dónde ir, con lo que ya se sabe (p. ej., la cuenta elegida en Mis cuentas). */
export interface NavTarget {
  screen: ScreenId;
  /** Herramienta y cuenta con las que empieza la pantalla (p. ej., «Llevar a otro equipo» en una tarjeta). */
  tool?: string;
  account?: string;
  /** Archivo ya elegido (p. ej., soltado en Inicio): la pantalla empieza con él. */
  path?: string;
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
  onNavigate: Navigate;
}
