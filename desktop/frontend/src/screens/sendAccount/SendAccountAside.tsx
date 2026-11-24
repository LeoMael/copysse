import { AccountChip } from "../../components/account/AccountChip";
import { WizardAside } from "../../components/flow/WizardAside";
import { findOption } from "../../lib/accountChoice";
import { baseName } from "../../lib/format";
import { toolName } from "../../lib/tools";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { METHOD_NAME } from "./sendForm";
import { elsewhereSteps } from "./sendSteps";
import type { SendAccountState } from "./useSendAccount";

/** Lo elegido en «Llevar mi cuenta» (cuenta, método y destino) y los pasos en el otro equipo. */
export function SendAccountAside({ choice, s }: { choice: AccountChoice; s: SendAccountState }) {
  const { tool, form, method } = s;
  const label = findOption(choice.groups, choice.value)?.label;
  const ssh = form.via === "ssh";
  const dest = method === "login" ? "Nada: inicia sesión allí" : ssh ? form.host.trim() || null : baseName(s.out) || null;
  return (
    <WizardAside nextTitle="En el otro equipo" next={elsewhereSteps(method, form.via, toolName(tool.id, tool.name))} items={[
      { label: "Cuenta", value: label ? <AccountChip label={label} tool={tool} /> : null },
      { label: "Cómo", value: METHOD_NAME[method] },
      { label: ssh && method !== "login" ? "Equipo de destino" : "Archivo", value: dest },
    ]} />
  );
}
