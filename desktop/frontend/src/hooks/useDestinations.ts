import { useState } from "react";
import type { Server } from "../bridge/serverTypes";
import { destinations, knownSpaces, pickDestination, type Destination } from "../lib/destinations";
import { useTeams } from "./serverQueries";
import { useWorkspaces } from "./spaceQueries";

export interface Destinations {
  list: Destination[];
  current: Destination | undefined;
  set: (key: string) => void;
  /** Tu servidor, si hay uno ("" = solo grupos): en él se crean y se abren los workspaces. */
  server: string;
  /** Aún no se sabe qué hay (con workspaces, los grupos no bloquean: pueden llegar después). */
  loading: boolean;
  /** No se pudieron mirar los workspaces: se ofrecen los que ya abriste en este equipo. */
  spacesError: string | undefined;
  /** No se pudieron mirar los grupos (lo tuyo sigue disponible). */
  teamsError: string | undefined;
}

export interface DestOptions {
  /** Con qué grupo o workspace se llegó. */
  team?: string;
  space?: string;
  /** También los grupos (por omisión, sí) y lo suelto (por omisión, no). */
  teams?: boolean;
  loose?: boolean;
  /** Con false no se mira nada. */
  enabled?: boolean;
}

/**
 * Dónde dentro del servidor: un workspace, un grupo o suelto. Por omisión, con lo que se llegó o el último workspace usado; lo
 * que se elige aquí manda hasta salir de la pantalla.
 */
export function useDestinations(server: Server | undefined, { team, space, teams: withTeams = true, loose = false, enabled = true }: DestOptions = {}): Destinations {
  const spaces = useWorkspaces(enabled ? server?.name : null);
  const teams = useTeams(enabled && withTeams);
  const [picked, setPicked] = useState<string | null>(null);
  const known = spaces.data?.workspaces ?? (spaces.error && server ? knownSpaces(server) : []);
  const list = destinations({ server, spaces: known, teams: withTeams ? teams.data : undefined, loose });
  const waiting = spaces.loading || ((!server || Boolean(team)) && teams.loading);
  const current = waiting ? undefined : pickDestination(list, picked, { team, space, last: spaces.data?.last });
  return { list, current, set: setPicked, server: server?.name ?? "", loading: waiting, spacesError: spaces.error, teamsError: teams.error };
}
