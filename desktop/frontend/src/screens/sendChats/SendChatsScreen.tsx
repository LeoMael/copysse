import { AccountGate } from "../../components/account/AccountGate";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import type { WizardProps } from "../types";
import { SendChatsWizard } from "./SendChatsWizard";

/** Llevar conversaciones a otro equipo: elegir las conversaciones y, después, qué incluir y dónde guardar. */
export function SendChatsScreen({ tool, account, onNavigate }: WizardProps) {
  const choice = useAccountChoice("export", { tool, account });
  return (
    <Page size="form">
      <PageHeader title="Llevar conversaciones a otro equipo" description="Crea un archivo con tus chats para continuarlos en otro PC." />
      <AccountGate choice={choice} what="llevar conversaciones">
        <SendChatsWizard choice={choice} onNavigate={onNavigate} />
      </AccountGate>
    </Page>
  );
}
