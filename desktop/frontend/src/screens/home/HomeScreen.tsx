import type { ReactNode } from "react";
import { Button } from "../../components/ui/button";
import { StatusDot } from "../../components/ui/status-dot";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { useAllAccounts } from "../../hooks/queries";
import { useServers } from "../../hooks/serverQueries";
import { ImportAnyFile } from "../importFile/ImportAnyFile";
import type { WizardProps } from "../types";
import { DeviceStatus } from "./DeviceStatus";
import { HomeAccounts } from "./HomeAccounts";
import { HomeHandoffs } from "./HomeHandoffs";
import { accountsStatus } from "./homeSummary";
import { MoveTasks } from "./MoveTasks";

function Section({ title, aside, children }: { title: string; aside?: ReactNode; children: ReactNode }) {
  return (
    <section aria-label={title} className="@container flex flex-col gap-3">
      <div className="flex min-h-8 flex-wrap items-center justify-between gap-x-4 gap-y-1">
        <h2 className="text-[13px] font-semibold text-muted-foreground">{title}</h2>
        {aside}
      </div>
      {children}
    </section>
  );
}

/** Cabecera de «Tus cuentas»: si alguna pide algo y «Ver todas (N)». */
function AccountsHeader({ onAll }: { onAll: () => void }) {
  const accounts = useAllAccounts().data;
  if (!accounts?.length) return null;
  const status = accountsStatus(accounts);
  return (
    <div className="flex items-center gap-4 text-[13px]">
      {status.tone === "warn" && <span className="inline-flex items-center gap-2 font-medium text-warning-foreground"><StatusDot tone="warn" />{status.label}</span>}
      <Button size="sm" variant="link" onClick={onAll}>Ver todas ({accounts.length})</Button>
    </div>
  );
}

/** Con algún servidor (tuyo o de un grupo), el acceso a todo lo que hay en él. */
function ServerContentLink({ onGo }: { onGo: () => void }) {
  if (!useServers().data?.length) return null;
  return <Button size="sm" variant="link" onClick={onGo}>Ver lo que hay en tu servidor</Button>;
}

/**
 * Inicio: «¿Qué quieres hacer?». Arriba, si lo hay, el trabajo que sigue en tu servidor; después lo frecuente
 * (llevar y traer entre equipos) y soltar un archivo; debajo, tus cuentas y cómo está este equipo. No hay
 * herramienta elegida: cada tarea elige luego la cuenta.
 */
export function HomeScreen({ onNavigate }: WizardProps) {
  return (
    <Page size="full">
      <PageHeader title="¿Qué quieres hacer?" description="Lleva tu cuenta o tus conversaciones a otro equipo, o tráelas a este." />
      <div className="flex flex-col gap-8">
        <HomeHandoffs onNavigate={onNavigate} />
        <Section title="Entre equipos">
          <MoveTasks onNavigate={onNavigate} />
          <section aria-label="Importar archivo"><ImportAnyFile onNavigate={onNavigate} /></section>
        </Section>
        <Section title="Tus cuentas" aside={<AccountsHeader onAll={() => onNavigate({ screen: "accounts" })} />}>
          <HomeAccounts onNavigate={onNavigate} />
        </Section>
        <Section title="Este equipo" aside={<ServerContentLink onGo={() => onNavigate({ screen: "serverContent" })} />}>
          <DeviceStatus onNavigate={onNavigate} />
        </Section>
      </div>
    </Page>
  );
}
