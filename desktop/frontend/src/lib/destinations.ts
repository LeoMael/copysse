// Dónde se sube y de dónde se trae dentro del servidor: un workspace tuyo, un grupo o suelto. Sin React.
import type { Server } from "../bridge/serverTypes";
import type { TeamEntry } from "../bridge/teamTypes";
import type { Workspace } from "../bridge/workspaceTypes";

export interface Destination {
  /** "space:<nombre>", "team:<grupo>" o "loose". */
  key: string;
  kind: "space" | "team" | "loose";
  /** «personal», «Grupo acme» o «Suelto». */
  label: string;
  /** El servidor en este equipo (el tuyo o el del grupo). */
  server: string;
  /** "" = no es un grupo. */
  team: string;
  /** El workspace ("" en un grupo y en lo suelto). */
  space: string;
  /** Este equipo dio su consentimiento para compartir con el grupo (en lo tuyo, siempre). */
  consent: boolean;
  /** Un workspace sin cifrar. */
  plain: boolean;
  /** Va con frase y aquí aún no se abrió. */
  locked: boolean;
  /** Aquí se vio con frase y ahora sale sin cifrar: no se usa. */
  downgraded: boolean;
}

const BASE = { team: "", space: "", consent: true, plain: false, locked: false, downgraded: false };

type SpaceState = Pick<Workspace, "name" | "encrypted" | "open" | "downgraded">;

/** Los workspaces de los que hay llave en este equipo: lo que se sabe sin conectar. */
export const knownSpaces = (s: Server): SpaceState[] => s.spaces.map((name) => ({ name, encrypted: true, open: true, downgraded: false }));

interface Input {
  server: Server | undefined;
  spaces: SpaceState[];
  teams: TeamEntry[] | undefined;
  /** También «Suelto». */
  loose: boolean;
}

/** Tus workspaces, los grupos a los que ya te uniste aquí y, si se pide, lo suelto. */
export function destinations({ server, spaces, teams, loose }: Input): Destination[] {
  const out: Destination[] = server ? spaces.map((s) => ({ ...BASE, key: `space:${s.name}`, kind: "space", label: s.name, server: server.name, space: s.name,
    plain: !s.encrypted, locked: s.encrypted && !s.open, downgraded: s.downgraded })) : [];
  if (server && loose) out.push({ ...BASE, key: "loose", kind: "loose", label: "Suelto", server: server.name });
  for (const t of teams ?? []) {
    if (t.joined) out.push({ ...BASE, key: `team:${t.team}`, kind: "team", label: `Grupo ${t.team}`, server: t.server, team: t.team, consent: t.consent });
  }
  return out;
}

/** El elegido; si no, el grupo o el workspace con el que se llegó; si no, el último usado (o el primero). */
export function pickDestination(list: Destination[], picked: string | null, wanted: { team?: string; space?: string; last?: string }): Destination | undefined {
  const space = (name: string | undefined) => list.find((d) => name && d.space === name);
  return list.find((d) => d.key === picked) ?? list.find((d) => wanted.team && d.team === wanted.team) ?? space(wanted.space) ?? space(wanted.last) ?? list[0];
}

/** Por qué aún no se puede usar ("" = se puede). */
export function destMissing(d: Destination | undefined): string {
  if (!d) return "Elige en qué workspace.";
  if (d.locked) return `Abre antes «${d.space}» con tu frase.`;
  if (d.downgraded) return `«${d.space}» no se puede usar: elige otro.`;
  return d.consent ? "" : `Falta tu consentimiento en el grupo ${d.team}.`;
}

/** Con quién, en una frase: «vps · notas», «el grupo acme» o «vps · suelto». */
export function destText(d: Destination): string {
  if (d.team) return `el grupo ${d.team}`;
  return `${d.server} · ${d.kind === "loose" ? "suelto" : d.space}`;
}
