export type ScreenId = "home" | "importFile" | "sendAccount" | "receiveAccount" | "sendChats" | "receiveChats" | "accounts" | "doctor";

/** A dónde ir, con lo que ya se sabe (p. ej., la cuenta elegida en Mis cuentas). */
export interface NavTarget {
  screen: ScreenId;
  tool?: string;
  account?: string;
  /** Archivo ya elegido (p. ej., desde "Importar archivo"): el asistente empieza con él. */
  path?: string;
}

export type Navigate = (to: NavTarget) => void;

/** Lo que cada asistente recibe al abrirse. */
export interface WizardProps {
  tool: string;
  account?: string;
  /** Archivo ya elegido y reconocido: el asistente salta el paso de elegirlo. */
  path?: string;
  onNavigate: Navigate;
}
