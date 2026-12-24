import { Eraser, MessagesSquare, Trash2 } from "lucide-react";
import { useState } from "react";
import type { LocalChat } from "../../../bridge/chatTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { LineList } from "../../../components/LineList";
import { OpDialog } from "../../../components/op/OpDialog";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { SplitView } from "../../../components/shell/SplitView";
import { Button } from "../../../components/ui/button";
import { Skeleton } from "../../../components/ui/skeleton";
import { useChats, useChatTrash } from "../../../hooks/chatQueries";
import { useTools } from "../../../hooks/queries";
import { lastUsedServer, useServers } from "../../../hooks/serverQueries";
import { conversationsText, formatSize } from "../../../lib/format";
import { toolNameIn } from "../../../lib/tools";
import type { ScreenProps } from "../../types";
import { canHandoff, sendOptions, type Act } from "./chatActions";
import { chatKey, commonAccount } from "./chatRows";
import { ChatTable } from "./ChatTable";
import { ChatToolbar } from "./ChatToolbar";
import { ChatViewer } from "./ChatViewer";
import { ContinueDialog } from "./ContinueDialog";
import { goTo } from "./goTo";
import { OpenProcesses } from "./OpenProcesses";
import { PruneDialog } from "./PruneDialog";
import { SelectionBar } from "./SelectionBar";
import { TrashPanel } from "./TrashPanel";
import { useChatFilter } from "./useChatFilter";
import { CHAT_OP_TITLE, useChatOps, type ChatOps } from "./useChatOps";

type Nav = ScreenProps["onNavigate"];

/** El diálogo abierto: ver una, continuarla o limpiar. */
type Open = { kind: "show" | "continue"; chat: LocalChat } | { kind: "prune" } | null;

interface ListProps extends Pick<ScreenProps, "tool" | "account" | "onNavigate"> {
  ops: ChatOps;
  trashCount: number;
  onTrash: () => void;
}

/** «Ver» con lo que se puede hacer con ella. */
function Viewer({ chat, act, onClose }: { chat: LocalChat; act: Act; onClose: () => void }) {
  const tools = useTools().data;
  const server = lastUsedServer(useServers().data);
  return <ChatViewer chat={chat} toolName={toolNameIn(tools, chat.tool)} send={sendOptions(chat.tool, tools, server !== undefined)}
    handoff={canHandoff(chat, tools, server)} act={act} onClose={onClose} />;
}

/** Cada acción de una fila o del visor: abre su diálogo, arranca su operación o va a su pantalla. */
function actor(ops: ChatOps, onNavigate: Nav, setOpen: (o: Open) => void): Act {
  return (action, chat) => {
    if (action === "show" || action === "continue") return setOpen({ kind: action, chat });
    setOpen(null);
    if (action === "remove") ops.remove([chat]);
    else onNavigate(goTo(action, chat));
  };
}

function ChatsList({ tool, account, ops, trashCount, onTrash, onNavigate }: ListProps) {
  const list = useChats();
  const f = useChatFilter(list.data, tool ? { account: account ? `${tool}/${account}` : tool } : {});
  const [open, setOpen] = useState<Open>(null);
  const act = actor(ops, onNavigate, setOpen);
  const close = () => setOpen(null);
  const busy = ops.op.state.phase !== "idle";
  const all = list.data?.chats ?? [];
  const seen = new Set(f.visible.map(chatKey));
  const send = (via: "server" | "file") => {
    const from = commonAccount(f.chosen);
    if (from) onNavigate({ screen: "send", what: "chats", via, ...from, chats: f.chosen.map((c) => c.id) });
  };
  return (
    <div className="@container flex flex-col gap-4 fill:min-h-0 fill:flex-1">
      <PanelBar text={list.data ? `${conversationsText(all.length)} · ${formatSize(list.data.size)} en este equipo. Lo que lleva ≈ es aproximado: «Ver» da los datos exactos.` : "Las conversaciones de este equipo."}>
        <ReloadButton query={list} label="Volver a mirar" />
        <Button disabled={busy || all.length === 0} onClick={() => setOpen({ kind: "prune" })}><Eraser aria-hidden="true" /> Limpiar las que no uso…</Button>
        <Button onClick={onTrash}><Trash2 aria-hidden="true" /> Papelera ({trashCount})</Button>
      </PanelBar>
      <ErrorNote message={list.error} todo="pulsa «Volver a mirar»; si sigue, mira el diagnóstico en Este equipo." />
      {list.data && <LineList lines={list.data.warnings} label="Avisos" />}
      {list.loading && <div role="status" aria-label="Cargando conversaciones…" className="flex flex-col gap-2"><Skeleton className="h-16" /><Skeleton className="h-72" /></div>}
      {list.data && all.length === 0 && <EmptyState icon={<MessagesSquare />} title="Aún no hay conversaciones en este equipo.">Cuando uses Claude Code, Codex o Antigravity, aparecerán aquí.</EmptyState>}
      {all.length > 0 && <ChatToolbar chats={all} filter={f.filter} patch={f.patch} />}
      <SplitView empty="Pulsa «Ver» en una conversación para leerla aquí." className="gap-4">
        {all.length > 0 && f.visible.length === 0 && <EmptyState title="Ninguna conversación con estos filtros." action={<Button onClick={f.clear}>Quitar los filtros</Button>} />}
        {f.visible.length > 0 && <ChatTable key={JSON.stringify(f.applied)} chats={f.visible} selected={f.selected} onSelect={f.select} busy={busy}
          current={open?.kind === "show" ? chatKey(open.chat) : ""} act={act} />}
        {list.data && <OpenProcesses processes={list.data.processes} />}
        <SelectionBar chosen={f.chosen} hidden={f.chosen.filter((c) => !seen.has(chatKey(c))).length} busy={busy} onSend={send} onRemove={ops.remove} onClear={() => f.select([])} />
        {open?.kind === "show" && <Viewer key={chatKey(open.chat)} chat={open.chat} act={act} onClose={close} />}
      </SplitView>
      {open?.kind === "continue" && <ContinueDialog chat={open.chat} onBack={() => act("back", open.chat)} onClose={close} />}
      {open?.kind === "prune" && <PruneDialog chats={all} account={f.filter.account} project={f.filter.project} onClose={close} onSubmit={(req) => { close(); ops.prune(req); }} />}
    </div>
  );
}

/** Gestión → Conversaciones: las de este equipo, con sus acciones, y la papelera. */
export function ManageChats({ tool, account, onNavigate }: ScreenProps) {
  const [trashOpen, setTrashOpen] = useState(false);
  const trash = useChatTrash();
  const ops = useChatOps();
  return (
    <>
      {trashOpen
        ? <TrashPanel trash={trash} busy={ops.op.state.phase !== "idle"} onRestore={ops.restore} onRecover={ops.recover} onEmpty={ops.empty} onBack={() => setTrashOpen(false)} />
        : <ChatsList tool={tool} account={account} ops={ops} trashCount={trash.data?.entries.length ?? 0} onTrash={() => setTrashOpen(true)} onNavigate={onNavigate} />}
      <OpDialog title={CHAT_OP_TITLE[ops.kind]} op={ops.op} />
    </>
  );
}
