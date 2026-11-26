import { useState } from "react";
import { defaultServer, useServers, useTeams } from "../../hooks/serverQueries";
import { destinations, pickDestination, type Destination } from "../../lib/destinations";

export interface Destinations {
  list: Destination[];
  current: Destination | undefined;
  set: (key: string) => void;
  /** Aún no se sabe si hay servidor (los grupos pueden llegar después: no bloquean). */
  loading: boolean;
  error: string | undefined;
  /** No se pudieron mirar los grupos (tu espacio sigue disponible). */
  teamsError: string | undefined;
}

/**
 * Dónde: tu espacio personal o uno de tus grupos. Tu espacio se enseña en cuanto se sabe; los grupos se suman
 * cuando llegan (miran su servidor). Por omisión, el grupo con el que se llegó o tu espacio.
 */
export function useDestinations(team?: string): Destinations {
  const servers = useServers();
  const teams = useTeams();
  const [picked, setPicked] = useState<string | null>(null);
  const personal = defaultServer(servers.data);
  const list = destinations(personal, teams.data);
  const waiting = servers.loading || (!personal && teams.loading) || (Boolean(team) && teams.loading);
  return {
    list,
    current: waiting ? undefined : pickDestination(list, picked, team),
    set: setPicked,
    loading: waiting,
    error: servers.error,
    teamsError: teams.error,
  };
}
