export type ScreenId = "home" | "sendAccount" | "receiveAccount" | "sendChats" | "receiveChats" | "accounts" | "doctor";

/** A dónde ir, con lo que ya se sabe (p. ej., la cuenta elegida en Mis cuentas). */
export interface NavTarget {
  screen: ScreenId;
  tool?: string;
  account?: string;
}

export type Navigate = (to: NavTarget) => void;

/** Lo que cada asistente recibe al abrirse. */
export interface WizardProps {
  tool: string;
  account?: string;
  onNavigate: Navigate;
}
