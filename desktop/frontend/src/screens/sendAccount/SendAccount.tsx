import { AccountGate } from "../../components/account/AccountGate";
import { ErrorNote } from "../../components/ErrorNote";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import { toolName } from "../../lib/tools";
import type { SendFlowProps } from "../send/types";
import { SendAccountForm } from "./SendAccountForm";

/**
 * Llevar → Cuenta: con qué cuenta, «Copiar mi sesión» ya elegido, y la frase o el equipo según el destino. Preparar el
 * equipo no hace falta para llevar una cuenta: no se avisa.
 */
export function SendAccount(props: SendFlowProps) {
  const choice = useAccountChoice("auth", { tool: props.tool, account: props.account });
  const noModes = choice.tool && choice.tool.authModes.length === 0;
  return (
    <AccountGate choice={choice} what="llevar la cuenta a otro equipo">
      {noModes && choice.tool
        ? <ErrorNote message={`${toolName(choice.tool.id, choice.tool.name)} no permite llevar el inicio de sesión a otro equipo.`} />
        : <SendAccountForm choice={choice} {...props} />}
    </AccountGate>
  );
}
