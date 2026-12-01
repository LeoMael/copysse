import { useState } from "react";
import type { Server } from "../../../bridge/serverTypes";
import { useTeams } from "../../../hooks/serverQueries";
import { destinations, pickDestination, type Destination } from "../../../lib/destinations";

export interface Destinations {
  list: Destination[];
  current: Destination | undefined;
  set: (key: string) => void;
  /** Aún no se sabe qué hay (con servidor tuyo, los grupos no bloquean: pueden llegar después). */
  loading: boolean;
  /** No se pudieron mirar los grupos (tu espacio sigue disponible). */
  teamsError: string | undefined;
}

/**
 * Dónde: tu espacio en `server` o uno de tus grupos. Tu espacio se enseña en cuanto se sabe; los grupos se suman
 * cuando llegan (miran su servidor). Por omisión, el grupo con el que se llegó o tu espacio.
 */
export function useDestinations(server: Server | undefined, team?: string): Destinations {
  const teams = useTeams();
  const [picked, setPicked] = useState<string | null>(null);
  const list = destinations(server, teams.data);
  const waiting = (!server || Boolean(team)) && teams.loading;
  return { list, current: waiting ? undefined : pickDestination(list, picked, team), set: setPicked, loading: waiting, teamsError: teams.error };
}
