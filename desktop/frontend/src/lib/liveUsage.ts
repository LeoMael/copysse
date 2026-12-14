// Cuándo se pregunta en vivo lo que le queda a una cuenta (Antigravity, que no lo apunta, y Claude y Codex, cuyo dato
// apuntado puede ir atrasado): solo al pulsar
// «Consultar», o solo al abrir Inicio o Cuentas y como mucho cada 5 minutos. Es una preferencia de la interfaz (Ajustes),
// guardada con useStoredChoice: una lista cerrada, nunca datos de cuentas.
export const LIVE_USAGE_MODES = ["manual", "auto"] as const;
export type LiveUsageMode = (typeof LIVE_USAGE_MODES)[number];
export const LIVE_USAGE_KEY = "copysse.liveUsage";
export const LIVE_USAGE_DEFAULT: LiveUsageMode = "manual";
/** En «Automático», cada cuánto como mucho se vuelve a preguntar. */
export const LIVE_USAGE_EVERY_MS = 5 * 60_000;

// «Consultar todas» (Inicio): avisa a cada cuenta que se puede preguntar en vivo para que pregunte ya. Solo en memoria.
const askAllListeners = new Set<() => void>();

/** Pide a todas las cuentas en pantalla que se puedan preguntar en vivo que lo hagan ahora. */
export function askAllLive(): void {
  for (const f of askAllListeners) f();
}

/** Escucha «Consultar todas»; devuelve cómo dejar de escuchar. */
export function onAskAllLive(f: () => void): () => void {
  askAllListeners.add(f);
  return () => { askAllListeners.delete(f); };
}
