import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Skeleton } from "../../components/ui/skeleton";
import { personalServers, useServers } from "../../hooks/serverQueries";
import type { WizardProps } from "../types";
import { ServerOverview } from "./ServerOverview";
import { ServerSetupForm } from "./ServerSetupForm";

/**
 * Mi servidor. Sin servidor, el asistente «Preparar mi servidor»; con él, su estado y lo que se puede hacer.
 * Mientras se prepara (o al ver el éxito) la pantalla se queda en el asistente aunque ya haya servidor.
 */
export function ServerScreen({ onNavigate }: WizardProps) {
  const servers = useServers();
  const [setup, setSetup] = useState<boolean | null>(null);
  const list = personalServers(servers.data) ?? [];
  if (servers.error || servers.loading) {
    return (
      <Page size="full">
        <PageHeader title="Mi servidor" />
        <ErrorNote message={servers.error} todo="vuelve a abrir esta pantalla; si sigue, revisa el Diagnóstico." />
        {servers.loading && <div role="status" aria-label="Cargando…" className="flex flex-col gap-3"><Skeleton className="h-24" /><Skeleton className="h-40" /></div>}
      </Page>
    );
  }
  if (setup ?? list.length === 0) {
    return (
      <Page size="form">
        <PageHeader title="Preparar mi servidor"
          description="Para guardar tus conversaciones y tu cuenta, cifradas, en tu propio servidor SSH. copysse no tiene nube: solo habla con él por ssh." />
        <ServerSetupForm onStart={() => setSetup(true)} onCancel={list.length > 0 ? () => setSetup(false) : undefined}
          onDone={() => setSetup(false)} onNavigate={onNavigate} />
      </Page>
    );
  }
  return (
    <Page size="full">
      <ServerOverview servers={list} onAdd={() => setSetup(true)} onNavigate={onNavigate} />
    </Page>
  );
}
