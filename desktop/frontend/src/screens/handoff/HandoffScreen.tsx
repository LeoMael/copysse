import { AccountGate } from "../../components/account/AccountGate";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import { NEW_HANDOFF, type ScreenProps } from "../types";
import { HandoffBackFlow } from "./back/HandoffBackFlow";
import { HandoffForm } from "./HandoffForm";

/**
 * Pasar el trabajo al servidor (docs/SERVIDOR.md §5 y §8): el agente sigue la conversación en tu servidor mientras
 * este equipo descansa. Con el id de uno en `handoff`, traerlo de vuelta. Es una acción de Servidor, no del menú.
 */
export function HandoffScreen({ tool, account, handoff, chats, onNavigate }: ScreenProps) {
  const choice = useAccountChoice("handoff", { tool, account });
  const back = { label: "Servidor · Sesiones", run: () => onNavigate({ screen: "server", tab: "sessions" }) };
  if (handoff && handoff !== NEW_HANDOFF) {
    return (
      <Page size="form">
        <PageHeader title="Traer de vuelta el trabajo" back={back}
          description="Lo que hizo el agente en el servidor vuelve a este equipo, sin pisar lo que cambiaste aquí." />
        <HandoffBackFlow id={handoff} onNavigate={onNavigate} />
      </Page>
    );
  }
  return (
    <Page size="form">
      <PageHeader title="Pasar el trabajo al servidor" back={back}
        description="El agente sigue tu conversación en tu servidor, con tu código, aunque apagues este equipo. Después lo traes de vuelta." />
      <AccountGate choice={choice} what="pasar su trabajo al servidor">
        <HandoffForm choice={choice} chat={chats?.[0]} onNavigate={onNavigate} />
      </AccountGate>
    </Page>
  );
}
