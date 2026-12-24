import type { ServerContent, StoredChat, StoredSpace } from "../../../bridge/contentTypes";
import { ErrorNote } from "../../../components/ErrorNote";
import { Card } from "../../../components/ui/card";
import { useTools } from "../../../hooks/queries";
import type { Query } from "../../../hooks/useQuery";
import { conversationsText, formatSize } from "../../../lib/format";
import { toolNameIn } from "../../../lib/tools";
import { ChatsSkeleton } from "./ChatsSkeleton";
import { HubEmpty } from "./HubEmpty";
import { StoredChatRow } from "./StoredChatRow";
import type { ServerChatsOps } from "./useServerChatsOps";

interface Props {
  content: Query<ServerContent>;
  /** Lo del sitio elegido (un workspace o un grupo); undefined mientras llega. */
  space: StoredSpace | undefined;
  /** Cuántas solo están aquí (para llevar a ellas si allí no hay nada). */
  localCount: number;
  onLocal: () => void;
  busy: boolean;
  /** No se puede subir (un grupo sin tu consentimiento). */
  pushDisabled: boolean;
  ops: ServerChatsOps;
  onVersions: (c: StoredChat) => void;
  onShow: (c: StoredChat) => void;
  onRun: (c: StoredChat) => void;
}

/** «Guardadas allí»: solo lo que de verdad está en el servidor, cuánto ocupa y sus acciones; si no se pudo leer, lo dice. */
export function StoredChats({ content, space, localCount, onLocal, busy, pushDisabled, ops, onVersions, onShow, onRun }: Props) {
  const tools = useTools().data;
  if (content.error) return <ErrorNote message={content.error} todo="comprueba en Estado que el servidor responde y pulsa «Volver a mirar»." />;
  if (!space) return content.data ? null : <ChatsSkeleton />;
  const { team, chats, error } = space;
  const name = team ? `Grupo ${team}` : space.space;
  if (error) return <ErrorNote message={`No se pudo leer: ${error}`} todo={team ? "revisa el grupo en Grupos." : "comprueba en Estado que el servidor responde."} />;
  if (chats.length === 0) return <HubEmpty tab="stored" otherCount={localCount} onOther={onLocal} />;
  return (
    <section aria-label={name} className="flex flex-col gap-2 fill:min-h-0">
      <p className="text-[0.8125rem] text-muted-foreground">{name}: {conversationsText(chats.length)} · {formatSize(space.size)}{space.plain && " · sin cifrar"}</p>
      <Card className="relative fill:min-h-24 fill:overflow-y-auto">
        <ul aria-label="Guardadas allí" className="divide-y divide-border">
          {chats.map((c) => (
            <StoredChatRow key={`${c.tool}/${c.id}`} chat={c} toolName={toolNameIn(tools, c.tool)} busy={busy} pushDisabled={pushDisabled}
              onPush={() => ops.pushStored(c)} onPull={() => ops.pullStored(c)} onRemove={team && !c.canRemove ? undefined : () => ops.remove(c)} locked={team !== "" && !c.canRemove}
              onRun={team ? undefined : () => onRun(c)} onVersions={() => onVersions(c)} onShow={() => onShow(c)} />
          ))}
        </ul>
      </Card>
    </section>
  );
}
