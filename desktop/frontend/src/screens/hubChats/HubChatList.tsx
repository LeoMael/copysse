import type { HubChat, HubList } from "../../bridge/serverTypes";
import { ErrorNote } from "../../components/ErrorNote";
import { Card } from "../../components/ui/card";
import { Skeleton } from "../../components/ui/skeleton";
import type { Query } from "../../hooks/useQuery";
import { HubChatRow } from "./HubChatRow";
import { HubEmpty } from "./HubEmpty";
import type { HubTab } from "./HubChatTabs";

interface Props {
  list: Query<HubList>;
  chats: HubChat[];
  /** Lo que no se enseña: cuántas hay en la otra pestaña. */
  tab: HubTab;
  otherCount: number;
  onOther: () => void;
  toolName: string;
  onPush: (c: HubChat) => void;
  onPull: (c: HubChat) => void;
  busy: boolean;
  /** No se puede subir (un grupo sin tu consentimiento): «Subir» sale desactivado. */
  pushDisabled?: boolean;
}

/** La lista de conversaciones del servidor y de esta cuenta: esqueleto mientras carga, el error en llano o el vacío explicado. */
export function HubChatList({ list, chats, tab, otherCount, onOther, toolName, onPush, onPull, busy, pushDisabled = false }: Props) {
  if (list.error) return <ErrorNote message={list.error} todo="comprueba en Mi servidor que el servidor responde y vuelve a intentarlo." />;
  if (list.loading) {
    return <div role="status" aria-label="Mirando el servidor…" className="flex flex-col gap-2"><Skeleton className="h-14" /><Skeleton className="h-14" /><Skeleton className="h-14" /></div>;
  }
  if (chats.length === 0) return <HubEmpty tab={tab} otherCount={otherCount} onOther={onOther} />;
  return (
    <Card>
      <ul aria-label={tab === "stored" ? "Guardadas allí" : "Solo aquí"} className="divide-y divide-border">
        {chats.map((c) => <HubChatRow key={`${c.tool}/${c.id}`} chat={c} toolName={toolName} onPush={() => onPush(c)} onPull={() => onPull(c)} busy={busy}
          pushDisabled={pushDisabled} />)}
      </ul>
    </Card>
  );
}
