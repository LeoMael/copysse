import type { BridgeError } from "./types";

const FALLBACK = "Error desconocido.";

/** Normaliza un rechazo del puente a { message }. Wails v2 rechaza los errores de Go con una cadena. */
export function toBridgeError(e: unknown): BridgeError {
  if (typeof e === "string") return { message: e || FALLBACK };
  if (e && typeof e === "object" && "message" in e) {
    const m = (e as { message: unknown }).message;
    if (typeof m === "string" && m) return { message: m };
  }
  return { message: FALLBACK };
}

export function errorMessage(e: unknown): string {
  return toBridgeError(e).message;
}
