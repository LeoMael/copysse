import { AccountPicker } from "../../components/account/AccountPicker";
import { OpDialog } from "../../components/op/OpDialog";
import { useHubList } from "../../hooks/serverQueries";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import type { Destination } from "../../lib/destinations";
import { pending, sortChats } from "../../lib/hubChats";
import { toolName } from "../../lib/tools";
import { ReceiveChatsDone } from "../receiveChats/ReceiveChatsDone";
import type { Navigate } from "../types";
import { HubChatList } from "./HubChatList";
import { HubChatsActions } from "./HubChatsActions";
import { ExperimentalNote, NoConsentNote } from "./HubNotes";
import { TeamPushDialog } from "./TeamPushDialog";
import { useHubChatsOps } from "./useHubChatsOps";

interface Props {
  dest: Destination;
  choice: AccountChoice;
  onNavigate: Navigate;
}

/**
 * Lo que hay en el destino (tu espacio o un grupo) frente a una cuenta de este equipo, con «Subir» y «Traer»
 * por conversación y para todo lo pendiente. A un grupo, antes de subir se ve qué verá. Al traer, la pantalla
 * de éxito da el comando para continuar cada una (como rama si es de otra persona).
 */
export function HubChatsPanel({ dest, choice, onNavigate }: Props) {
  const tool = choice.tool!;
  const name = toolName(tool.id, tool.name);
  const list = useHubList(dest.server, dest.team, tool.id, choice.account);
  const ops = useHubChatsOps(dest, tool.id, choice.account);
  const { op } = ops;
  if (ops.kind === "pull" && op.state.phase === "done") {
    return <ReceiveChatsDone state={op.state} dryRun={false} onHome={{ label: "Volver a la lista", run: op.reset }} onReal={op.reset} />;
  }
  const chats = sortChats(list.data?.chats ?? []);
  const busy = op.state.phase !== "idle";
  const where = dest.team ? `el grupo ${dest.team}` : dest.server;
  const title = ops.kind === "pull" ? (dest.team ? `Traer del grupo ${dest.team}` : `Traer de ${dest.server}`)
    : dest.team ? `Subir al grupo ${dest.team}` : `Subir a ${dest.server}`;
  return (
    <>
      <div className="flex flex-col gap-4">
        <AccountPicker groups={choice.groups} value={choice.value} onChange={choice.set} label="Cuenta de este equipo" className="max-w-md"
          hint={`Las conversaciones de esta cuenta, frente a las que hay en ${dest.team ? where : "tu servidor"}.`} />
        {tool.experimental && <ExperimentalNote toolName={name} />}
        {!dest.consent && <NoConsentNote team={dest.team} onGo={() => onNavigate({ screen: "team" })} />}
        <HubChatList list={list} chats={chats} toolName={name} busy={busy} pushDisabled={!dest.consent}
          onPush={(c) => ops.push([c.id])} onPull={(c) => ops.pull([c.id])} />
      </div>
      <HubChatsActions pending={pending(chats)} where={where} busy={busy || !list.data} pushDisabled={!dest.consent}
        onPushAll={() => ops.push([])} onPullAll={() => ops.pull([])} />
      {ops.sharing && <TeamPushDialog req={ops.sharing} toolName={name} onShare={ops.share} onCancel={ops.closeShare} />}
      <OpDialog title={title} op={op} inlineDone={ops.kind === "pull"} />
    </>
  );
}
