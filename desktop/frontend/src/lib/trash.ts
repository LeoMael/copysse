import { formatRelative } from "./format";

/** Cuándo se borra algo de una papelera: lo barre la app al abrirse, con al menos un día de margen; lo incompleto, nunca. */
export function trashExpiry(e: { expiresAt: string; problem: string }, now = Date.now()): string {
  if (e.problem || !e.expiresAt) return "no caduca sola";
  return Date.parse(e.expiresAt) > now ? `caduca ${formatRelative(e.expiresAt)}` : "ya caducó: se borra al abrir la app otro día";
}

export const TRASH_RULE = "Se guarda 30 días; pasado ese plazo, se borra al abrir la app, con al menos un día de margen.";
