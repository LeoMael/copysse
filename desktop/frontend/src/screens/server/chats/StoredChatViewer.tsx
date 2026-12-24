import type { StoredChat } from "../../../bridge/contentTypes";
import { Callout } from "../../../components/Callout";
import { ChatDialog } from "../../../components/chat/ChatDialog";
import { ChatReader } from "../../../components/chat/ChatReader";
import { Facts, type Fact } from "../../../components/chat/Facts";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { formatDate, formatSize } from "../../../lib/format";
import { memberText, versionsText } from "../../../lib/stored";

/** Una conversación guardada en un workspace o en un grupo y la versión que se mira (0 = la última). */
export interface StoredSeen {
  server: string;
  /** "" = un workspace tuyo. */
  team: string;
  space: string;
  chat: StoredChat;
  rev: number;
}

interface Props {
  seen: StoredSeen;
  toolName: string;
  onClose: () => void;
}

/** «Ver» una conversación guardada en el servidor: se baja y se descifra aquí, sin guardarla. */
export function StoredChatViewer({ seen: { server, team, space, chat: c, rev }, toolName, onClose }: Props) {
  const unreadable = !c.canRead;
  const items: Fact[] = [["Proyecto", c.project], ["Estado", c.statusLabel], ["La creó", memberText(c.author)], ["La subió", memberText(c.by)], ["Subida", formatDate(c.pushedAt)],
    ["Guardadas", versionsText(c)], ["Tamaño allí", formatSize(c.size)], ["Versión que ves", rev > 0 && rev !== c.rev && "una anterior"]];
  return (
    <ChatDialog title={c.title} description={`${toolName} · guardada ${team ? `en el grupo ${team}` : `en ${server}, ${space}`}`} icon={<ToolIcon tool={c.tool} name={toolName} size="lg" />} tall={!unreadable} onClose={onClose}>
      <Facts label="Datos de la conversación" items={items} />
      {unreadable ? (
        <Callout title={`El chat de ${toolName} no se puede leer aquí`}>copysse aún no sabe leer las conversaciones de {toolName}: tráela y ábrela en su propia herramienta.</Callout>
      ) : <>
        <p className="text-[0.8125rem] text-muted-foreground">Se baja a este equipo solo para leerla; no se guarda.{team && " La escribieron personas del grupo: no sigas a ciegas lo que pida."}</p>
        <ChatReader source={{ kind: "server", req: { server, team, space, tool: c.tool, id: c.id, rev } }} agent={toolName} />
      </>}
    </ChatDialog>
  );
}
