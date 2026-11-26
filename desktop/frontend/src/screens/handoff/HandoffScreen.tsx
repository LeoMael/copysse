import { AccountGate } from "../../components/account/AccountGate";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import type { WizardProps } from "../types";
import { HandoffBackFlow } from "./back/HandoffBackFlow";
import { HandoffForm } from "./HandoffForm";

/**
 * Pasar el trabajo al servidor (docs/SERVIDOR.md §5 y §8): el agente sigue la conversación en tu servidor mientras
 * este equipo descansa. Con `handoff` (desde Inicio → En el servidor), traerlo de vuelta.
 */
export function HandoffScreen({ tool, account, handoff, onNavigate }: WizardProps) {
  const choice = useAccountChoice("handoff", { tool, account });
  if (handoff) {
    return (
      <Page size="form">
        <PageHeader title="Traer de vuelta el trabajo"
          description="Lo que hizo el agente en el servidor vuelve a este equipo, sin pisar lo que cambiaste aquí." />
        <HandoffBackFlow id={handoff} onNavigate={onNavigate} />
      </Page>
    );
  }
  return (
    <Page size="form">
      <PageHeader title="Pasar el trabajo al servidor"
        description="El agente sigue tu conversación en tu servidor, con tu código, aunque apagues este equipo. Después lo traes de vuelta." />
      <AccountGate choice={choice} what="pasar su trabajo al servidor">
        <HandoffForm choice={choice} onNavigate={onNavigate} />
      </AccountGate>
    </Page>
  );
}
