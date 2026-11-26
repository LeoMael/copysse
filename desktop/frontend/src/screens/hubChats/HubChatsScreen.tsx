import { Server as ServerIcon } from "lucide-react";
import { AccountGate } from "../../components/account/AccountGate";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import type { WizardProps } from "../types";
import { DestinationPicker } from "./DestinationPicker";
import { HubChatsPanel } from "./HubChatsPanel";
import { useDestinations } from "./useDestinations";

function NoServer({ onNavigate }: Pick<WizardProps, "onNavigate">) {
  return (
    <EmptyState icon={<ServerIcon />} title="Aún no tienes un servidor preparado."
      action={<>
        <Button variant="primary" onClick={() => onNavigate({ screen: "server" })}>Preparar mi servidor</Button>
        <Button onClick={() => onNavigate({ screen: "team" })}>Unirme a un grupo</Button>
      </>}>
      Con tu propio servidor SSH puedes guardar aquí tus conversaciones, cifradas, y seguirlas en cualquier equipo. Si tu equipo de trabajo
      ya tiene un grupo, únete a él.
    </EmptyState>
  );
}

/**
 * Conversaciones en tu servidor: sin servidor ni grupo, cómo empezar; con ellos, «Dónde» (tu espacio o un grupo) y la
 * lista con «Subir» y «Traer».
 */
export function HubChatsScreen({ tool, account, team, onNavigate }: WizardProps) {
  const dest = useDestinations(team);
  const choice = useAccountChoice("hub", { tool, account });
  const current = dest.current;
  const description = current?.team
    ? `Comparte conversaciones con el grupo ${current.team} y trae las suyas para seguirlas aquí.`
    : "Súbelas, cifradas, a tu servidor y tráelas en cualquier equipo para seguir donde lo dejaste.";
  return (
    <Page size="full">
      <PageHeader title="Conversaciones en tu servidor" description={description} />
      <div className="flex flex-col gap-4">
        <ErrorNote message={dest.error} todo="vuelve a abrir esta pantalla; si sigue, revisa el Diagnóstico." />
        {dest.loading && <div role="status" aria-label="Cargando…"><Skeleton className="h-40" /></div>}
        {!dest.loading && !dest.error && dest.list.length === 0 && <NoServer onNavigate={onNavigate} />}
        <DestinationPicker dest={dest} />
        {dest.teamsError && <ErrorNote message={`No se pudieron mirar tus grupos: ${dest.teamsError}`} todo="revisa el grupo en Grupo." />}
        {current && (
          <AccountGate choice={choice} what="subir conversaciones al servidor">
            <HubChatsPanel key={`${current.key}/${choice.value?.tool}/${choice.value?.account}`} dest={current} choice={choice} onNavigate={onNavigate} />
          </AccountGate>
        )}
      </div>
    </Page>
  );
}
