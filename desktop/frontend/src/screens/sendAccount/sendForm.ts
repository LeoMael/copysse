import type { AuthExportMode } from "../../bridge/types";

/** ¿Vas a seguir usando la herramienta en este equipo? (cambia qué conviene llevar). */
export type Intent = "keep" | "move";
/** Si sigues usándola aquí: iniciar sesión allí (recomendado) o una llave de acceso. */
export type KeepMethod = "login" | "token";

/** Lo elegido en «Llevar mi cuenta». Sin secretos: la frase de paso vive solo en el DOM. */
export interface SendForm {
  intent: Intent | null;
  keepMethod: KeepMethod;
  via: "file" | "ssh";
  /** null = la ruta por defecto (DefaultAuthExportPath). */
  out: string | null;
  host: string;
  remote: string;
}

export const EMPTY_SEND: SendForm = { intent: null, keepMethod: "login", via: "file", out: null, host: "", remote: "" };

/**
 * Qué se exporta según lo elegido. Mover = las credenciales (la sesión deja de valer en uno de los dos
 * equipos); seguir aquí = una llave de acceso, o nada si se inicia sesión en el otro equipo (null).
 */
export function exportMode(form: SendForm, modes: AuthExportMode[]): AuthExportMode | null {
  if (form.intent === "move") return modes.includes("creds") ? "creds" : (modes[0] ?? null);
  if (form.intent === "keep" && form.keepMethod === "token" && modes.includes("token")) return "token";
  return null;
}
