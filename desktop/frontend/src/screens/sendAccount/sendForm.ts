import type { AuthExportMode } from "../../bridge/types";

/**
 * Cómo llevar la cuenta. «creds» = Copiar mi sesión (recomendado: sin navegador ni email en ningún equipo);
 * avanzadas, con navegador: «token» = una llave de acceso (se autoriza aquí) y «login» = iniciar sesión allí.
 */
export type Method = "creds" | "token" | "login";

/** Lo elegido en «Llevar mi cuenta». Sin secretos: la frase de paso vive solo en el DOM. */
export interface SendForm {
  /** null = el recomendado (methodOf). */
  method: Method | null;
  via: "file" | "ssh";
  /** null = la ruta por defecto (DefaultAuthExportPath). */
  out: string | null;
  host: string;
  remote: string;
}

export const EMPTY_SEND: SendForm = { method: null, via: "file", out: null, host: "", remote: "" };

/** El método elegido o, si no se ha tocado, el recomendado: Copiar mi sesión (o el primero que haya). */
export function methodOf(form: SendForm, modes: AuthExportMode[]): Method {
  if (form.method) return form.method;
  if (modes.includes("creds")) return "creds";
  return modes[0] ?? "login";
}

/** Qué se exporta según lo elegido: las credenciales, una llave de acceso o nada si se inicia sesión allí (null). */
export function exportMode(form: SendForm, modes: AuthExportMode[]): AuthExportMode | null {
  const m = methodOf(form, modes);
  return m !== "login" && modes.includes(m) ? m : null;
}
