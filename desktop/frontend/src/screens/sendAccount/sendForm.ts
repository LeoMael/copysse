import type { AuthExportMode } from "../../bridge/types";

/**
 * Cómo llevar la cuenta. «creds» = Copiar mi sesión (recomendado: sin navegador ni email en ningún equipo);
 * avanzadas, con navegador: «token» = una llave de acceso (se autoriza aquí) y «login» = iniciar sesión allí.
 */
export type Method = "creds" | "token" | "login";

/** Lo elegido en Llevar → Cuenta. Sin secretos: la frase de paso vive solo en el DOM. */
export interface SendForm {
  /** null = el recomendado (methodOf). */
  method: Method | null;
  /** null = la ruta por defecto (DefaultAuthExportPath). */
  out: string | null;
  host: string;
  remote: string;
  /** Caducidad de la entrega por el servidor, en horas (1–168). */
  ttl: number;
  /** Proteger la entrega por el servidor con una frase (encendida por defecto; en un archivo la frase va siempre). */
  phrase: boolean;
  /** Suelta en el servidor, su nombre (opcional). */
  label: string;
}

export const EMPTY_SEND: SendForm = { method: null, out: null, host: "", remote: "", ttl: 24, phrase: true, label: "" };

/** Aviso honesto y breve de «Copiar mi sesión» (aquí y en la pantalla de éxito). */
export const SHARED_NOTE = "Los dos equipos comparten la sesión: si uno se queda fuera, copysse te lo dirá en Gestión → Cuentas y la vuelves a copiar.";

/**
 * El método elegido o, si no se ha tocado (o la herramienta de la cuenta nueva no lo tiene), el
 * recomendado: Copiar mi sesión (o el primero que haya). «login» vale con cualquier herramienta.
 */
export function methodOf(form: SendForm, modes: AuthExportMode[]): Method {
  if (form.method === "login" || (form.method && modes.includes(form.method))) return form.method;
  if (modes.includes("creds")) return "creds";
  return modes[0] ?? "login";
}

/** Qué se exporta según lo elegido: las credenciales, una llave de acceso o nada si se inicia sesión allí (null). */
export function exportMode(form: SendForm, modes: AuthExportMode[]): AuthExportMode | null {
  const m = methodOf(form, modes);
  return m === "login" ? null : m;
}

/** Nombre corto de cada método, para el resumen del apartado plegado. */
export const METHOD_NAME: Record<Method, string> = {
  creds: "Copiar mi sesión",
  token: "Llave de acceso",
  login: "Iniciar sesión en el otro equipo",
};
