import { AccountChip } from "../../components/account/AccountChip";
import { WizardAside } from "../../components/flow/WizardAside";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { findOption } from "../../lib/accountChoice";
import { baseName, conversationsText } from "../../lib/format";
import { totalSize } from "./chatsForm";
import { CHATS_NEXT, CHATS_SERVER_NEXT } from "./chatsSteps";
import type { SendChatsState } from "./useSendChats";

interface Props {
  choice: AccountChoice;
  s: SendChatsState;
  /** Dónde en el servidor («vps · personal», «el grupo acme»); sin él, a un archivo. */
  where?: string;
}

/** Lo elegido en Llevar → Conversaciones (cuenta, cuántas y cuánto ocupan, destino) y los pasos allí. */
export function SendChatsAside({ choice, s, where }: Props) {
  const option = findOption(choice.groups, choice.value);
  const n = s.chosen.length;
  return (
    <WizardAside nextTitle="En el otro equipo" next={where ? CHATS_SERVER_NEXT : CHATS_NEXT} items={[
      { label: "Cuenta", value: option && choice.tool ? <AccountChip option={option} tool={choice.tool} /> : null },
      { label: "Conversaciones", value: n > 0 ? <span className="tabular-nums">{conversationsText(n)} · {totalSize(s.chosen)}</span> : null },
      where ? { label: "Servidor", value: where } : { label: "Archivo", value: baseName(s.out) || null },
    ]} />
  );
}
