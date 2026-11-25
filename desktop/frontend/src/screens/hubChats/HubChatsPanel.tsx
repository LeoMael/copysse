import { useState } from "react";
import type { Server } from "../../bridge/serverTypes";
import { AccountPicker } from "../../components/account/AccountPicker";
import { OpDialog } from "../../components/op/OpDialog";
import { useHubList } from "../../hooks/serverQueries";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { useOperation } from "../../hooks/useOperation";
import { pending, sortChats } from "../../lib/hubChats";
import { toolName } from "../../lib/tools";
import { ReceiveChatsDone } from "../receiveChats/ReceiveChatsDone";
import { HubChatList } from "./HubChatList";
import { HubChatsActions } from "./HubChatsActions";

/**
 * Lo que hay en el servidor frente a una cuenta de este equipo, con «Subir» y «Traer» por conversación y
 * para todo lo pendiente. Al traer, la pantalla de éxito da el comando para continuar cada una.
 */
export function HubChatsPanel({ server, choice }: { server: Server; choice: AccountChoice }) {
  const tool = choice.tool!;
  const list = useHubList(server.name, tool.id, choice.account);
  const op = useOperation();
  const [kind, setKind] = useState<"push" | "pull">("push");
  const base = { server: server.name, tool: tool.id, account: choice.account };
  const push = (ids: string[]) => { setKind("push"); void op.run((b) => b.StartPush({ ...base, ids, withMemory: false })); };
  const pull = (ids: string[]) => { setKind("pull"); void op.run((b) => b.StartPull({ ...base, ids, cwd: "" })); };
  if (kind === "pull" && op.state.phase === "done") {
    return <ReceiveChatsDone state={op.state} dryRun={false} onHome={{ label: "Volver a la lista", run: op.reset }} onReal={op.reset} />;
  }
  const chats = sortChats(list.data?.chats ?? []);
  const busy = op.state.phase !== "idle";
  return (
    <>
      <div className="flex flex-col gap-4">
        <AccountPicker groups={choice.groups} value={choice.value} onChange={choice.set} label="Cuenta de este equipo" className="max-w-md"
          hint="Las conversaciones de esta cuenta, frente a las que hay en tu servidor." />
        <HubChatList list={list} chats={chats} toolName={toolName(tool.id, tool.name)} busy={busy}
          onPush={(c) => push([c.id])} onPull={(c) => pull([c.id])} />
      </div>
      <HubChatsActions pending={pending(chats)} server={server.name} busy={busy || !list.data} onPushAll={() => push([])} onPullAll={() => pull([])} />
      <OpDialog title={kind === "pull" ? `Traer de ${server.name}` : `Subir a ${server.name}`} op={op} inlineDone={kind === "pull"} />
    </>
  );
}
