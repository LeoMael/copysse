// Cuándo se pregunta en vivo lo que le queda a una cuenta que no lo apunta en disco (Antigravity): solo al pulsar
// «Consultar», o solo al abrir Inicio o Cuentas y como mucho cada 5 minutos. Es una preferencia de la interfaz (Ajustes),
// guardada con useStoredChoice: una lista cerrada, nunca datos de cuentas.
export const LIVE_USAGE_MODES = ["manual", "auto"] as const;
export type LiveUsageMode = (typeof LIVE_USAGE_MODES)[number];
export const LIVE_USAGE_KEY = "copysse.liveUsage";
export const LIVE_USAGE_DEFAULT: LiveUsageMode = "manual";
/** En «Automático», cada cuánto como mucho se vuelve a preguntar. */
export const LIVE_USAGE_EVERY_MS = 5 * 60_000;
