import { useState } from "react";
import type { StoredChat } from "../../../bridge/contentTypes";
import { AccountPicker } from "../../../components/account/AccountPicker";
import { OpDialog } from "../../../components/op/OpDialog";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { SplitView } from "../../../components/shell/SplitView";
import { WorkspacePicker } from "../../../components/workspace/WorkspacePicker";
import { useTools } from "../../../hooks/queries";
import { useHubList, useServerContent } from "../../../hooks/serverQueries";
import type { AccountChoice } from "../../../hooks/useAccountChoice";
import type { Destinations } from "../../../hooks/useDestinations";
import { destText, type Destination } from "../../../lib/destinations";
import { sessionTitle } from "../../../lib/format";
import { onlyHere, pending } from "../../../lib/hubChats";
import { toolName, toolNameIn } from "../../../lib/tools";
import { RunDialog } from "../../../components/workspace/RunDialog";
import { HandoffDone } from "../../handoff/HandoffDone";
import { ReceiveChatsDone } from "../../receiveChats/ReceiveChatsDone";
import type { Navigate } from "../../types";
import { ChatVersionsDialog } from "./ChatVersionsDialog";
import { HubChatTabs, type HubTab } from "./HubChatTabs";
import { HubChatsActions } from "./HubChatsActions";
import { HubFailure } from "./HubFailure";
import { ExperimentalNote, NoConsentNote } from "./HubNotes";
import { LocalChats } from "./LocalChats";
import { StoredChats } from "./StoredChats";
import { StoredChatViewer } from "./StoredChatViewer";
import { TeamPushDialog } from "./TeamPushDialog";
import { useServerChatsOps, type ChatsOp } from "./useServerChatsOps";

interface Props {
  /** El servidor personal elegido ("" = solo hay grupos). */
  home: string;
  dest: Destinations;
  current: Destination;
  choice: AccountChoice;
  onNavigate: Navigate;
}

function opTitle(kind: ChatsOp, { team, server }: Destination): string {
  if (kind === "remove") return "Borrar del servidor";
  if (kind === "run") return `Usar en ${server}`;
  if (kind === "pull") return team ? `Traer del grupo ${team}` : `Traer de ${server}`;
  return team ? `Subir al grupo ${team}` : `Subir a ${server}`;
}

/** Lo que se mira de una guardada: sus versiones o, con `rev`, el chat (0 = la última). */
type Looking = { chat: StoredChat; rev?: number } | null;

function Look({ looking, at: { server, team, space }, set }: { looking: Looking; at: Destination; set: (l: Looking) => void }) {
  const tools = useTools().data;
  if (!looking) return null;
  const { chat, rev } = looking;
  const close = () => set(null);
  if (rev !== undefined) return <StoredChatViewer key={`${chat.tool}/${chat.id}/${rev}`} seen={{ server, team, space, chat, rev }} toolName={toolNameIn(tools, chat.tool)} onClose={close} />;
  return <ChatVersionsDialog chat={{ server, team, space, tool: chat.tool, id: chat.id }} onShow={(n) => set({ chat, rev: n })} onClose={close} />;
}

const HINT: Partial<Record<ChatsOp, string>> = {
  remove: "Lo de este equipo no se tocó. Pulsa «Volver a mirar» para ver lo que sigue en el servidor.",
  run: "No se arrancó nada. Si le falta copysse o es antiguo, súbelo en Servidor → Estado.",
};

/**
 * Lo guardado en el destino (de todas las herramientas, con sus versiones) y, frente a una cuenta de este equipo, lo que
 * solo está aquí: subir, traer y borrar por conversación, y todo lo pendiente de una vez. A un grupo, antes de subir se
 * ve qué verá. Al traer, el éxito da el comando para continuar cada una.
 */
export function ServerChatsPanel({ home, dest, current, choice, onNavigate }: Props) {
  const tool = choice.tool!;
  const name = toolName(tool.id, tool.name);
  const { server, team, consent } = current;
  const content = useServerContent(home);
  const hub = useHubList(current, tool.id, choice.account);
  const ops = useServerChatsOps(current, tool.id, choice.account);
  const [tab, setTab] = useState<HubTab>("stored");
  const [looking, setLooking] = useState<Looking>(null);
  const [running, setRunning] = useState<StoredChat | null>(null);
  const { op, kind } = ops;
  if (kind === "pull" && op.state.phase === "done") {
    return <ReceiveChatsDone state={op.state} dryRun={false} onHome={{ label: "Volver a la lista", run: op.reset }} onReal={op.reset} />;
  }
  if (kind === "run" && op.state.phase === "done") return <HandoffDone started={op.state.handoff} result={op.state.result} onNavigate={onNavigate} />;
  const space = content.data?.spaces.find((s) => s.server === server && s.team === team && s.space === current.space);
  const local = hub.data?.chats.filter(onlyHere);
  const busy = op.state.phase !== "idle";
  return (
    <>
      <div className="flex flex-col gap-4 fill:min-h-0 fill:flex-1">
        <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-3">
          <WorkspacePicker dest={dest} />
          <AccountPicker groups={choice.groups} value={choice.value} onChange={choice.set} label="Cuenta de este equipo" className="min-w-0 w-full max-w-sm" />
        </div>
        {tool.experimental && <ExperimentalNote toolName={name} />}
        {!consent && <NoConsentNote team={team} onGo={() => onNavigate({ screen: "server", tab: "groups" })} />}
        <HubFailure failed={ops.failed} />
        <div className="flex flex-wrap items-center justify-between gap-3">
          <HubChatTabs tab={tab} counts={{ stored: space?.chats.length, local: local?.length }} onChange={setTab} />
          <ReloadButton label="Volver a mirar" query={{ fetching: content.fetching || hub.fetching, reload: () => { content.reload(); hub.reload(); } }} />
        </div>
        <SplitView empty="Pulsa «Ver» en una conversación para leerla aquí.">
          {tab === "stored"
            ? <StoredChats content={content} space={space} localCount={local?.length ?? 0} onLocal={() => setTab("local")} busy={busy} pushDisabled={!consent}
              ops={ops} onVersions={(chat) => setLooking({ chat })} onShow={(chat) => setLooking({ chat, rev: 0 })} onRun={setRunning} />
            : <LocalChats list={hub} chats={local ?? []} onStored={() => setTab("stored")} toolName={name} busy={busy} pushDisabled={!consent}
              onPush={(c) => ops.push([c.id])} />}
          <Look looking={looking} at={current} set={setLooking} />
        </SplitView>
      </div>
      <HubChatsActions pending={pending(hub.data?.chats ?? [])} where={destText(current)} busy={busy || !hub.data} pushDisabled={!consent}
        onPushAll={() => ops.push([])} onPullAll={ops.pullAll} />
      {ops.sharing && <TeamPushDialog req={ops.sharing} toolName={name} onShare={ops.share} onCancel={ops.closeShare} />}
      {running && <RunDialog server={server} space={current.space} chat={`${running.tool}:${running.id}`} title={sessionTitle(running.title)} account={running.localAccount}
        onRun={(req) => { setRunning(null); ops.run(req); }} onClose={() => setRunning(null)} />}
      <OpDialog title={opTitle(kind, current)} op={op} inlineDone={kind === "pull" || kind === "run"} onClosed={ops.closed} errorHint={HINT[kind]} />
    </>
  );
}
