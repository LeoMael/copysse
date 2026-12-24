import type { LocalChat } from "../../../bridge/chatTypes";
import type { StoredChat, StoredSpace } from "../../../bridge/contentTypes";
import type { RemoteChat, RemoteHandoff } from "../../../bridge/sessionTypes";
import { Callout } from "../../../components/Callout";
import { ChatDialog } from "../../../components/chat/ChatDialog";
import { ChatReader } from "../../../components/chat/ChatReader";
import { Facts, type Fact } from "../../../components/chat/Facts";
import { ErrorNote } from "../../../components/ErrorNote";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Skeleton } from "../../../components/ui/skeleton";
import { useChats } from "../../../hooks/chatQueries";
import { useServerContent } from "../../../hooks/serverQueries";
import { formatDate, formatRelative, formatSize, sessionTitle } from "../../../lib/format";
import { toolName } from "../../../lib/tools";
import { handoffName, handoffOrigin, handoffStatus, procLine } from "./sessionText";

/** Lo que se mira: un traspaso o una conversación que está allí. */
export type Seen = { kind: "handoff"; handoff: RemoteHandoff; unknown: boolean } | { kind: "chat"; chat: RemoteChat };

function facts(seen: Seen): Fact[] {
  if (seen.kind === "handoff") {
    const h = seen.handoff;
    return [["Estado", handoffStatus(h, seen.unknown).label], ["Proyecto", handoffName(h)], ["Origen", handoffOrigin(h)], ["Empezó", h.startedAt && formatRelative(h.startedAt)],
      ["Última actividad", h.lastActivity && formatRelative(h.lastActivity)], ["Archivos cambiados", h.changes > 0 && h.changes]];
  }
  const c = seen.chat;
  return [["Estado", c.state === "open" ? "Abierta sin copysse" : "Cerrada"], ["Carpeta allí", c.cwd], ["Último uso", c.lastUsed && formatRelative(c.lastUsed)], ["Creada", c.created && formatDate(c.created)],
    ["Mensajes", c.messages > 0 && c.messages], ["Tamaño", formatSize(c.size)], ["Proceso", c.open && procLine(c.open)]];
}

/** Una copia guardada y en qué workspace. */
type Kept = { space: string; chat: StoredChat };

/** El chat que se puede leer desde aquí: la copia de este equipo, la guardada en un workspace o, si no hay, por qué. */
function Copy({ server, local, stored, tool }: { server: string; local: LocalChat | undefined; stored: Kept | undefined; tool: string }) {
  if (local?.canRead) {
    return <>
      <p className="text-[0.8125rem] text-muted-foreground">Esta es la copia de este equipo, tal como estaba al pasarla: lo que escribe ahora el agente se ve con «Entrar» o al traerla.</p>
      <ChatReader source={{ kind: "local", ref: { tool: local.tool, account: local.account, id: local.id } }} agent={tool} />
    </>;
  }
  if (stored?.chat.canRead) {
    return <>
      <p className="text-[0.8125rem] text-muted-foreground">Esta es la última copia guardada en {stored.space} ({formatRelative(stored.chat.pushedAt)}): lo de después no está.</p>
      <ChatReader source={{ kind: "server", req: { server, team: "", space: stored.space, tool: stored.chat.tool, id: stored.chat.id, rev: 0 } }} agent={tool} />
    </>;
  }
  return (
    <Callout title="El chat no se puede leer desde aquí">
      copysse lee las conversaciones de este equipo y las guardadas en tus workspaces; esta solo está abierta en el servidor. Para leerla, entra en el servidor
      o súbela a un workspace desde allí.
    </Callout>
  );
}

/** La copia más reciente entre tus workspaces de ese servidor. */
function newestCopy(spaces: StoredSpace[], server: string, tool: string, id: string): Kept | undefined {
  return spaces.filter((s) => s.server === server && s.team === "")
    .flatMap((s) => s.chats.filter((c) => c.tool === tool && c.id === id).map((chat) => ({ space: s.space, chat })))
    .sort((a, b) => b.chat.pushedAt.localeCompare(a.chat.pushedAt))[0];
}

/** «Ver» lo que hay en el servidor: sus datos y, si hay una copia que se pueda leer desde aquí, el chat. */
export function RemoteChatViewer({ seen, server, onClose }: { seen: Seen; server: string; onClose: () => void }) {
  const { tool, id, title } = seen.kind === "handoff" ? { tool: seen.handoff.tool, id: seen.handoff.chat, title: seen.handoff.title || handoffName(seen.handoff) } : seen.chat;
  const name = toolName(tool);
  const chats = useChats();
  const local = seen.kind === "handoff" && seen.handoff.here ? chats.data?.chats.find((c) => c.tool === tool && c.id === id) : undefined;
  const content = useServerContent(chats.loading || local ? null : server);
  const stored = newestCopy(content.data?.spaces ?? [], server, tool, id);
  const loading = chats.loading || content.loading;
  return (
    <ChatDialog title={sessionTitle(title)} description={`${name} en ${server}`} icon={<ToolIcon tool={tool} name={name} size="lg" />} tall={Boolean(local?.canRead || stored?.chat.canRead)} onClose={onClose}>
      <Facts label="Datos" items={facts(seen)} />
      <ErrorNote message={content.error} todo="comprueba en Estado que el servidor responde." />
      {loading ? <div role="status" aria-label="Buscando una copia del chat…"><Skeleton className="h-40" /></div>
        : !content.error && <Copy server={server} local={local} stored={stored} tool={name} />}
    </ChatDialog>
  );
}
