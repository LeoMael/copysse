import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Skeleton } from "../../components/ui/skeleton";
import { useTeams } from "../../hooks/serverQueries";
import type { Navigate } from "../types";
import { TeamCreateForm } from "./TeamCreateForm";
import { TeamJoinForm } from "./TeamJoinForm";

interface Props {
  /** Crear un grupo; si no, unirse a uno. */
  create: boolean;
  /** El grupo ya registrado aquí al que unirse. */
  team?: string;
  onNavigate: Navigate;
}

/** Los asistentes «Crear un grupo» y «Unirme a un grupo», que ocupan Servidor mientras duran. */
export function TeamFlow({ create, team, onNavigate }: Props) {
  const teams = useTeams();
  const back = () => onNavigate({ screen: "server", tab: "groups" });
  const form = { teams: teams.data ?? [], onCancel: back, onDone: back, onNavigate };
  const waiting = Boolean(team) && teams.loading;
  return (
    <Page size="form">
      <PageHeader back={{ label: "Servidor · Grupos", run: back }} title={create ? "Crear un grupo" : "Unirme a un grupo"} description={create
        ? "Para pasaros conversaciones entre personas, cifradas, por vuestro servidor SSH."
        : "Con el nombre y la frase que te dio quien lo creó, y tu llave ya añadida por quien administra el servidor."} />
      {waiting ? <div role="status" aria-label="Mirando tus grupos…"><Skeleton className="h-40" /></div>
        : create ? <TeamCreateForm {...form} />
        : <TeamJoinForm {...form} initial={teams.data?.find((t) => t.team === team)} />}
    </Page>
  );
}
