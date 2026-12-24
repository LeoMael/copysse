// Lo suelto del servidor en palabras. Sin React.
import type { LooseItem, LooseKind } from "../bridge/workspaceTypes";

const KIND: Record<LooseKind, string> = { chat: "Conversación", skill: "Skill", account: "Cuenta" };

export const looseKind = (k: LooseKind): string => KIND[k];

/** Su nombre; si no lo lleva, su título (una libre) o qué es: de una con frase no se sabe más. */
export function looseTitle(x: LooseItem): string {
  if (x.label || x.title) return x.label || x.title!;
  return x.mode === "passphrase" ? `${KIND[x.kind]} cifrada` : KIND[x.kind];
}

/** Una cuenta que ya no se puede bajar. */
export const looseExpired = (x: LooseItem, now = Date.now()): boolean => x.expiresAt !== undefined && Date.parse(x.expiresAt) < now;
