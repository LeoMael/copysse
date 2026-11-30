import { useState } from "react";
import { AccountPicker } from "../../components/account/AccountPicker";
import { OpDialog } from "../../components/op/OpDialog";
import { useHubList } from "../../hooks/serverQueries";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import type { Destination } from "../../lib/destinations";
import { onlyHere, pending, sortChats } from "../../lib/hubChats";
import { toolName } from "../../lib/tools";
import { ReceiveChatsDone } from "../receiveChats/ReceiveChatsDone";
import type { Navigate } from "../types";
import { HubChatList } from "./HubChatList";
import { HubChatTabs, type HubTab } from "./HubChatTabs";
import { HubChatsActions } from "./HubChatsActions";
import { HubFailure } from "./HubFailure";
import { ExperimentalNote, NoConsentNote } from "./HubNotes";
import { TeamPushDialog } from "./TeamPushDialog";
import { useHubChatsOps } from "./useHubChatsOps";

interface Props {
  dest: Destination;
  choice: AccountChoice;
  onNavigate: Navigate;
}

/**
 * Lo que hay en el destino (tu espacio o un grupo) frente a una cuenta de este equipo, en dos pestañas («Guardadas
 * allí» y «Solo aquí»), con «Subir» y «Traer» por conversación y para todo lo pendiente. A un grupo, antes de subir se ve qué verá. Al traer, la pantalla
 * de éxito da el comando para continuar cada una (como rama si es de otra persona).
 */
export function HubChatsPanel({ dest, choice, onNavigate }: Props) {
  const tool = choice.tool!;
  const name = toolName(tool.id, tool.name);
  const list = useHubList(dest.server, dest.team, tool.id, choice.account);
  const ops = useHubChatsOps(dest, tool.id, choice.account);
  const [tab, setTab] = useState<HubTab>("stored");
  const { op } = ops;
  if (ops.kind === "pull" && op.state.phase === "done") {
    return <ReceiveChatsDone state={op.state} dryRun={false} onHome={{ label: "Volver a la lista", run: op.reset }} onReal={op.reset} />;
  }
  const all = sortChats(list.data?.chats ?? []);
  const local = all.filter(onlyHere);
  const chats = tab === "local" ? local : all.filter((c) => !onlyHere(c));
  const other: HubTab = tab === "local" ? "stored" : "local";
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
        <HubFailure failed={ops.failed} />
        <HubChatTabs tab={tab} counts={list.data && { stored: all.length - local.length, local: local.length }} onChange={setTab} />
        <HubChatList list={list} chats={chats} tab={tab} otherCount={all.length - chats.length} onOther={() => setTab(other)} toolName={name} busy={busy} pushDisabled={!dest.consent}
          onPush={(c) => ops.push([c.id])} onPull={(c) => ops.pull([c.id])} />
      </div>
      <HubChatsActions pending={pending(all)} where={where} busy={busy || !list.data} pushDisabled={!dest.consent}
        onPushAll={() => ops.push([])} onPullAll={() => ops.pull([])} />
      {ops.sharing && <TeamPushDialog req={ops.sharing} toolName={name} onShare={ops.share} onCancel={ops.closeShare} />}
      <OpDialog title={title} op={op} inlineDone={ops.kind === "pull"} onClosed={ops.closed} />
    </>
  );
}
