export type ScreenId = "home" | "importFile" | "sendAccount" | "receiveAccount" | "sendChats" | "receiveChats" | "accounts" | "doctor" | "setup";

/** A dónde ir, con lo que ya se sabe (p. ej., la cuenta elegida en Mis cuentas). */
export interface NavTarget {
  screen: ScreenId;
  /** Cambia también la herramienta de la barra superior. */
  tool?: string;
  account?: string;
  /** Archivo ya elegido (p. ej., soltado en Inicio): la pantalla empieza con él. */
  path?: string;
}

export type Navigate = (to: NavTarget) => void;

/** Lo que recibe cada pantalla al abrirse. */
export interface WizardProps {
  /** La herramienta de la barra superior ("" = la primera detectada). */
  tool: string;
  account?: string;
  /** Archivo ya elegido y reconocido. */
  path?: string;
  onNavigate: Navigate;
}
