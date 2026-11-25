import { AccountGate } from "../../components/account/AccountGate";
import { ErrorNote } from "../../components/ErrorNote";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import { toolName } from "../../lib/tools";
import type { WizardProps } from "../types";
import { SendAccountForm } from "./SendAccountForm";

/**
 * Llevar mi cuenta a otro equipo: una pantalla con apartados numerados (cuenta, «Copiar mi sesión» ya
 * elegido, destino y frase) y un botón. Preparar el equipo no hace falta para llevar una cuenta: no se avisa.
 */
export function SendAccountScreen({ tool, account, via, onNavigate }: WizardProps) {
  const choice = useAccountChoice("auth", { tool, account });
  const noModes = choice.tool && choice.tool.authModes.length === 0;
  return (
    <Page size="form">
      <PageHeader title="Llevar mi cuenta a otro equipo" description="Para usar tu cuenta en otro PC sin volver a iniciar sesión." />
      <AccountGate choice={choice} what="llevar la cuenta a otro equipo">
        {noModes && choice.tool
          ? <ErrorNote message={`${toolName(choice.tool.id, choice.tool.name)} no permite llevar el inicio de sesión a otro equipo.`} />
          : <SendAccountForm choice={choice} via={via} onNavigate={onNavigate} />}
      </AccountGate>
    </Page>
  );
}
