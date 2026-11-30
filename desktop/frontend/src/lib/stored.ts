// Lo guardado en el servidor, en palabras del usuario (sin React: se prueba aparte).
import type { StoredChat } from "../bridge/contentTypes";

/** "mael@fedora" → "mael desde fedora" (quién y desde qué equipo). */
export function memberText(label: string): string {
  const at = label.lastIndexOf("@");
  return at < 0 ? label : `${label.slice(0, at)} desde ${label.slice(at + 1)}`;
}

/** "3 versiones" o "1 versión": las que se guardan (el número de la última, rev, identifica pero no empieza en 1). */
export function versionsText(c: Pick<StoredChat, "versions">): string {
  return c.versions === 1 ? "1 versión" : `${c.versions} versiones`;
}
