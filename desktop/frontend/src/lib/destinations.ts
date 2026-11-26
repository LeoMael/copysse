// A dónde se suben (y de dónde se traen) las conversaciones: tu espacio personal o un grupo. Sin React.
import type { Server } from "../bridge/serverTypes";
import type { TeamEntry } from "../bridge/teamTypes";

export interface Destination {
  /** "personal" o "team:<grupo>". */
  key: string;
  /** «Mi espacio» o «Grupo acme». */
  label: string;
  /** El servidor en este equipo (el personal o el del grupo). */
  server: string;
  /** "" = tu espacio personal. */
  team: string;
  /** Este equipo dio su consentimiento para compartir con el grupo (en tu espacio, siempre). */
  consent: boolean;
}

/** Tu espacio (si tienes servidor personal) y los grupos a los que ya te uniste aquí. */
export function destinations(personal: Server | undefined, teams: TeamEntry[] | undefined): Destination[] {
  const out: Destination[] = personal ? [{ key: "personal", label: "Mi espacio", server: personal.name, team: "", consent: true }] : [];
  for (const t of teams ?? []) {
    if (t.joined) out.push({ key: `team:${t.team}`, label: `Grupo ${t.team}`, server: t.server, team: t.team, consent: t.consent });
  }
  return out;
}

/** El elegido; si no, el grupo con el que se llegó; si no, tu espacio (o el primero). */
export function pickDestination(list: Destination[], picked: string | null, team: string | undefined): Destination | undefined {
  return list.find((d) => d.key === picked) ?? list.find((d) => team && d.team === team) ?? list[0];
}
