import { MessageSquareShare, User, UsersRound } from "lucide-react";
import type { StoredSpace } from "../../bridge/contentTypes";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { Button } from "../../components/ui/button";
import { Card } from "../../components/ui/card";
import { useTools } from "../../hooks/queries";
import { conversationsText, formatSize } from "../../lib/format";
import { toolName } from "../../lib/tools";
import type { StoredActions } from "./StoredBlock";
import { StoredChatRow } from "./StoredChatRow";

/** Un espacio de «Guardado allí» (el personal o un grupo): cuántas conversaciones y cuánto ocupan, o por qué no se pudo leer. */
export function StoredSpaceSection({ space, busy, onPull, onRemove, onVersions, onNavigate }: { space: StoredSpace } & StoredActions) {
  const tools = useTools().data ?? [];
  const { server, team, chats, error } = space;
  const name = team ? `Grupo ${team}` : "Tu espacio personal";
  const Icon = team ? UsersRound : User;
  return (
    <section aria-label={name} className="flex flex-col gap-2">
      <h3 className="flex flex-wrap items-center gap-x-2 text-[13px] font-semibold">
        <Icon className="size-3.5 text-muted-foreground" aria-hidden="true" /> {name}
        {!error && <span className="font-normal text-muted-foreground">{conversationsText(chats.length)}{chats.length > 0 && ` · ${formatSize(space.size)}`}</span>}
      </h3>
      {error && <ErrorNote message={`No se pudo leer: ${error}`} todo={team ? "revisa el grupo en Grupo." : "comprueba en Mi servidor que el servidor responde."} />}
      {!error && chats.length === 0 && (
        <EmptyState icon={<MessageSquareShare />} title={team ? "Aún no hay conversaciones en el grupo." : "Aún no hay nada guardado allí."}
          action={<Button onClick={() => onNavigate({ screen: "hubChats", ...(team ? { team } : {}) })}>Subir conversaciones</Button>} />
      )}
      {chats.length > 0 && (
        <Card>
          <ul aria-label={`Guardado en ${name}`} className="divide-y divide-border">
            {chats.map((c) => (
              <StoredChatRow key={`${c.tool}/${c.id}`} chat={c} toolName={toolName(c.tool, tools.find((t) => t.id === c.tool)?.name ?? "")} busy={busy}
                onPull={() => onPull(space, c)} onRemove={() => onRemove(space, c)} onVersions={() => onVersions({ server, team, tool: c.tool, id: c.id })} />
            ))}
          </ul>
        </Card>
      )}
    </section>
  );
}
