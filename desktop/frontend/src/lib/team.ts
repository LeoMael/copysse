// Los grupos sin React (se prueba aparte): nombres válidos como en el backend, el nombre del servidor del grupo
// y su estado en pocas palabras.
import type { TeamEntry } from "../bridge/teamTypes";
import type { Status } from "./status";
import { suggestedName } from "./server";

/** Un grupo: minúsculas, dígitos y '-', hasta 24 (cabe en copysse-<grupo>), y que no sea tu espacio. */
const TEAM_RE = /^[a-z0-9-]{1,24}$/;
/** La etiqueta de la llave de un miembro en el servidor. */
const LABEL_RE = /^[a-z0-9][a-z0-9-]{0,31}$/;
/** Tu nombre en el grupo: letras, dígitos, espacios, '.', '_' o '-', sin blancos en los extremos. */
const MEMBER_RE = /^[\p{L}\p{N}._-](?:[\p{L}\p{N} ._-]{0,30}[\p{L}\p{N}._-])?$/u;

export const validTeamName = (s: string) => TEAM_RE.test(s) && s !== "personal";
export const validMemberLabel = (s: string) => LABEL_RE.test(s);
/** "" vale: es tu usuario de este equipo. */
export const validMemberName = (s: string) => s === "" || MEMBER_RE.test(s);

/** El usuario del grupo en el servidor. */
export const teamUser = (team: string) => `copysse-${team}`;

/** Cómo se llama aquí el servidor del grupo: <equipo>-<grupo> (como teamServerName en el backend). */
export function teamServerName(host: string, team: string): string {
  const max = 32 - team.length - 1;
  const base = suggestedName(host);
  return `${base.length > max ? base.slice(0, max).replace(/-+$/, "") : base}-${team}`;
}

/** El estado del grupo en este equipo, en pocas palabras. */
export function teamStatus(t: TeamEntry): Status {
  if (t.error) return { label: "No se pudo leer", tone: "warn" };
  if (!t.joined) return { label: "Aún no te has unido", tone: "muted" };
  if (!t.consent) return { label: "Falta tu consentimiento", tone: "warn" };
  return { label: "Compartiendo", tone: "ok" };
}
