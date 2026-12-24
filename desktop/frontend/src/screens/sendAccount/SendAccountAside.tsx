import { AccountChip } from "../../components/account/AccountChip";
import { WizardAside } from "../../components/flow/WizardAside";
import { findOption } from "../../lib/accountChoice";
import { destText } from "../../lib/destinations";
import { baseName } from "../../lib/format";
import { toolName } from "../../lib/tools";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import type { Via } from "../types";
import { METHOD_NAME } from "./sendForm";
import { elsewhereSteps } from "./sendSteps";
import type { SendAccountState } from "./useSendAccount";

const DEST_LABEL = { file: "Archivo", server: "Servidor", ssh: "Equipo de destino" } as const;

/** Lo elegido en Llevar → Cuenta (cuenta, método y destino) y los pasos en el otro equipo. */
export function SendAccountAside({ choice, s, via }: { choice: AccountChoice; s: SendAccountState; via: Via }) {
  const { tool, form, method } = s;
  const option = findOption(choice.groups, choice.value);
  const ssh = via === "ssh";
  const dest = method === "login" ? "Nada: inicia sesión allí" : ssh ? form.host.trim() || null
    : via === "server" ? (s.place ? destText(s.place) : null) : baseName(s.out) || null;
  return (
    <WizardAside nextTitle="En el otro equipo" next={elsewhereSteps(method, via, toolName(tool.id, tool.name), s.send.asks, s.place)} items={[
      { label: "Cuenta", value: option ? <AccountChip option={option} tool={tool} /> : null },
      { label: "Cómo", value: METHOD_NAME[method] },
      { label: method === "login" ? "Archivo" : DEST_LABEL[via], value: dest },
    ]} />
  );
}
