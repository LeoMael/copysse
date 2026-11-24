import { AccountChip } from "../../components/account/AccountChip";
import { WizardAside } from "../../components/flow/WizardAside";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { findOption } from "../../lib/accountChoice";
import { baseName, conversationsText } from "../../lib/format";
import { totalSize } from "./chatsForm";
import { CHATS_NEXT } from "./chatsSteps";
import type { SendChatsState } from "./useSendChats";

/** Lo elegido en «Llevar conversaciones» (cuenta, cuántas y cuánto ocupan, archivo) y los pasos allí. */
export function SendChatsAside({ choice, s }: { choice: AccountChoice; s: SendChatsState }) {
  const label = findOption(choice.groups, choice.value)?.label;
  const n = s.chosen.length;
  return (
    <WizardAside nextTitle="En el otro equipo" next={CHATS_NEXT} items={[
      { label: "Cuenta", value: label && choice.tool ? <AccountChip label={label} tool={choice.tool} /> : null },
      { label: "Conversaciones", value: n > 0 ? <span className="tabular-nums">{conversationsText(n)} · {totalSize(s.chosen)}</span> : null },
      { label: "Archivo", value: baseName(s.out) || null },
    ]} />
  );
}
