import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Segment, Segmented } from "../../components/ui/segmented";
import { Skeleton } from "../../components/ui/skeleton";
import { defaultServer, personalServers, useServers } from "../../hooks/serverQueries";
import { NoServer } from "../server/NoServer";
import type { WizardProps } from "../types";
import { ServerContentView } from "./ServerContentView";

const TITLE = "En tu servidor";

/**
 * En tu servidor: todo lo tuyo que hay allí, en dos bloques («Trabajando allí» y «Guardado allí»). Con varios servidores
 * tuyos se elige cuál; solo con grupos, lo de los grupos. Sin nada, cómo empezar.
 */
export function ServerContentScreen({ onNavigate }: WizardProps) {
  const servers = useServers();
  const [picked, setPicked] = useState<string | null>(null);
  const own = personalServers(servers.data) ?? [];
  const server = own.find((s) => s.name === picked) ?? defaultServer(servers.data);
  if (servers.loading || servers.error || servers.data?.length === 0) {
    return (
      <Page size="full">
        <PageHeader title={TITLE} />
        <ErrorNote message={servers.error} todo="vuelve a abrir esta pantalla; si sigue, revisa el Diagnóstico." />
        {servers.loading && <div role="status" aria-label="Cargando…" className="flex flex-col gap-3"><Skeleton className="h-24" /><Skeleton className="h-40" /></div>}
        {servers.data?.length === 0 && <NoServer onNavigate={onNavigate} />}
      </Page>
    );
  }
  const picker = own.length > 1 && (
    <Segmented label="Servidor">
      {own.map((s) => <Segment key={s.name} active={s.name === server?.name} onClick={() => setPicked(s.name)}>{s.name}</Segment>)}
    </Segmented>
  );
  return (
    <Page size="full">
      <ServerContentView key={server?.name ?? ""} title={TITLE} server={server?.name ?? ""} picker={picker} onNavigate={onNavigate} />
    </Page>
  );
}
