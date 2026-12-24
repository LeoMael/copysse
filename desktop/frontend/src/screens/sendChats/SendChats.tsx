import { AccountGate } from "../../components/account/AccountGate";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import type { SendFlowProps } from "../send/types";
import { SendChatsFile } from "./SendChatsFile";
import { SendChatsServer } from "./SendChatsServer";
import { useSendChats } from "./useSendChats";
import type { AccountChoice } from "../../hooks/useAccountChoice";

/** Lo marcado se conserva al cambiar entre tu servidor y un archivo. */
function SendChatsForm({ choice, ...props }: SendFlowProps & { choice: AccountChoice }) {
  const s = useSendChats(choice, props.chats);
  return props.via === "server" ? <SendChatsServer choice={choice} s={s} {...props} /> : <SendChatsFile choice={choice} s={s} {...props} />;
}

/** Llevar → Conversaciones: cuáles y, según el destino, subirlas (a un workspace, a un grupo o sueltas) o qué incluir en el archivo. */
export function SendChats(props: SendFlowProps) {
  const choice = useAccountChoice(props.via === "server" ? "hub" : "export", { tool: props.tool, account: props.account });
  return (
    <AccountGate choice={choice} what="llevar conversaciones"><SendChatsForm choice={choice} {...props} /></AccountGate>
  );
}
