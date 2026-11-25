import { Server as ServerIcon } from "lucide-react";
import { AccountGate } from "../../components/account/AccountGate";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { defaultServer, useServers } from "../../hooks/serverQueries";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import type { WizardProps } from "../types";
import { HubChatsPanel } from "./HubChatsPanel";

/** Conversaciones en tu servidor: sin servidor, cómo prepararlo; con él, la lista con «Subir» y «Traer». */
export function HubChatsScreen({ tool, account, onNavigate }: WizardProps) {
  const servers = useServers();
  const server = defaultServer(servers.data);
  const choice = useAccountChoice("export", { tool, account });
  const description = server
    ? `Súbelas, cifradas, a ${server.name} y tráelas en cualquier equipo para seguir donde lo dejaste.`
    : "Súbelas, cifradas, a tu servidor y tráelas en cualquier equipo para seguir donde lo dejaste.";
  return (
    <Page size="full">
      <PageHeader title="Conversaciones en tu servidor" description={description} />
      <ErrorNote message={servers.error} todo="vuelve a abrir esta pantalla; si sigue, revisa el Diagnóstico." />
      {servers.loading && <div role="status" aria-label="Cargando…"><Skeleton className="h-40" /></div>}
      {servers.data && !server && (
        <EmptyState icon={<ServerIcon />} title="Aún no tienes un servidor preparado."
          action={<Button variant="primary" onClick={() => onNavigate({ screen: "server" })}>Preparar mi servidor</Button>}>
          Con tu propio servidor SSH puedes guardar aquí tus conversaciones, cifradas, y seguirlas en cualquier equipo.
        </EmptyState>
      )}
      {server && (
        <AccountGate choice={choice} what="subir conversaciones al servidor">
          <HubChatsPanel key={`${choice.value?.tool}/${choice.value?.account}`} server={server} choice={choice} />
        </AccountGate>
      )}
    </Page>
  );
}
